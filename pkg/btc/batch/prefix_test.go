package batch

import (
	"bytes"
	"testing"

	"github.com/btcsuite/btcd/txscript"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
)

// prefixAnchorScript and prefixOtherScript stand for the anchor's script and any other script.
var (
	prefixAnchorScript = bytes.Repeat([]byte{0xa0}, 34)
	prefixOtherScript  = bytes.Repeat([]byte{0xc0}, 34)
)

// prefixFor returns the batch prefix for prefixAnchorScript and nonce.
func prefixFor(nonce uint64) []Output {
	return []Output{
		{PkScript: prefixAnchorScript, Value: account.MinAnchorValueSat},
		{PkScript: P2AScript(), Value: P2AValue(MinDustRelayFeeSatPerKvB)},
		{PkScript: NonceScript(nonce), Value: 0},
	}
}

// prefixBreak is a way of breaking the batch prefix.
type prefixBreak struct {
	edit   func([]Output) []Output
	anchor []byte // the anchor script to check against, if not prefixAnchorScript
	want   error  // the error besides ErrPrefix the break is refused with, if any
}

// prefixBreaks are the ways of breaking the batch prefix that CheckPrefixLayout and CheckPrefix
// both refuse.
func prefixBreaks() map[string]prefixBreak {
	return map[string]prefixBreak{
		"fewer than three outputs": {edit: func(o []Output) []Output { return o[:2] }, want: ErrTooFewOutputs},
		"another anchor script":    {edit: func(o []Output) []Output { o[0].PkScript = prefixOtherScript; return o }},
		"more than the anchor value": {edit: func(o []Output) []Output {
			o[0].Value = account.MinAnchorValueSat + 1
			return o
		}},
		"less than the anchor value": {edit: func(o []Output) []Output {
			o[0].Value = account.MinAnchorValueSat - 1
			return o
		}},
		"no fee-bump output":     {edit: func(o []Output) []Output { o[1].PkScript = prefixOtherScript; return o }, want: ErrFeeBumpOutput},
		"no nonce OP_RETURN":     {edit: func(o []Output) []Output { o[2].PkScript = prefixOtherScript; return o }, want: ErrNonceOpReturn},
		"another nonce":          {edit: func(o []Output) []Output { o[2].PkScript = NonceScript(8); return o }},
		"an empty anchor script": {edit: func(o []Output) []Output { return o }, anchor: []byte{}},
	}
}

// TestCheckPrefixLayout checks that CheckPrefixLayout accepts the batch prefix whatever the
// fee-bump output holds, and refuses each prefixBreaks case with ErrPrefix and its error.
func TestCheckPrefixLayout(t *testing.T) {
	for _, v := range []int64{0, P2AValue(MinDustRelayFeeSatPerKvB), P2AValue(MinDustRelayFeeSatPerKvB) + 1, 1_000_000} {
		outputs := prefixFor(7)
		outputs[1].Value = v
		require.NoError(t, CheckPrefixLayout(outputs, prefixAnchorScript, 7), "fee-bump value %d", v)
	}

	for name, c := range prefixBreaks() {
		anchor := prefixAnchorScript
		if c.anchor != nil {
			anchor = c.anchor
		}
		err := CheckPrefixLayout(c.edit(prefixFor(7)), anchor, 7)
		require.ErrorIs(t, err, ErrPrefix, name)
		if c.want != nil {
			require.ErrorIs(t, err, c.want, name)
		}
	}
}

// TestCheckPrefix checks that CheckPrefix accepts the batch prefix, a fee-bump output below
// P2AValue(rate) included, and refuses each prefixBreaks case and a fee-bump output above
// P2AValue(rate) with ErrPrefix and, where CheckFeeBump or ParseNonce refused the outputs, their
// error.
func TestCheckPrefix(t *testing.T) {
	require.NoError(t, CheckPrefix(prefixFor(7), prefixAnchorScript, 7, MinDustRelayFeeSatPerKvB))
	lowFeeBump := prefixFor(7)
	lowFeeBump[1].Value = 0
	require.NoError(t, CheckPrefix(lowFeeBump, prefixAnchorScript, 7, MinDustRelayFeeSatPerKvB))

	breaks := prefixBreaks()
	breaks["a fee-bump value above the cap"] = prefixBreak{edit: func(o []Output) []Output { o[1].Value = P2AValue(MinDustRelayFeeSatPerKvB) + 1; return o }, want: ErrFeeBumpOutput}
	for name, c := range breaks {
		anchor := prefixAnchorScript
		if c.anchor != nil {
			anchor = c.anchor
		}
		err := CheckPrefix(c.edit(prefixFor(7)), anchor, 7, MinDustRelayFeeSatPerKvB)
		require.ErrorIs(t, err, ErrPrefix, name)
		if c.want != nil {
			require.ErrorIs(t, err, c.want, name)
		}
	}
}

func TestParseNonceErrors(t *testing.T) {
	t.Run("too few outputs", func(t *testing.T) {
		_, err := ParseNonce([]Output{out(pkScript(0x01), 0)})
		require.ErrorIs(t, err, ErrTooFewOutputs)
	})
	t.Run("output[2] not OP_RETURN", func(t *testing.T) {
		outs := []Output{out(pkScript(1), 0), out(pkScript(2), 0), out(pkScript(3), 0)}
		_, err := ParseNonce(outs)
		require.ErrorIs(t, err, ErrNonceOpReturn)
	})
	t.Run("wrong prefix", func(t *testing.T) {
		bad, err := txscript.NullDataScript(append([]byte{0x00, 0x00, 0x00, 0x00}, make([]byte, 8)...))
		require.NoError(t, err)
		outs := []Output{out(pkScript(1), 0), out(pkScript(2), 0), out(bad, 0)}
		_, err = ParseNonce(outs)
		require.ErrorIs(t, err, ErrNonceOpReturn)
	})
	t.Run("wrong length", func(t *testing.T) {
		short, err := txscript.NullDataScript(flrPrefix)
		require.NoError(t, err)
		outs := []Output{out(pkScript(1), 0), out(pkScript(2), 0), out(short, 0)}
		_, err = ParseNonce(outs)
		require.ErrorIs(t, err, ErrNonceOpReturn)
	})
	t.Run("valid nonce round-trips", func(t *testing.T) {
		n, err := ParseNonce(prefixFor(0xDEADBEEF))
		require.NoError(t, err)
		require.Equal(t, uint64(0xDEADBEEF), n)
	})
}

// TestCheckFeeBump checks that output [1] passes when it pays P2AScript with a value in
// [0, P2AValue(MinDustRelayFeeSatPerKvB)], and is refused for another script, a value outside
// that range, or fewer than three outputs.
func TestCheckFeeBump(t *testing.T) {
	withFeeBump := func(script []byte, v int64) []Output {
		return []Output{out(pkScript(0x01), 1000), out(script, v), out(NonceScript(1), 0)}
	}
	for _, v := range []int64{0, 1, P2AValue(MinDustRelayFeeSatPerKvB)} {
		require.NoError(t, CheckFeeBump(withFeeBump(P2AScript(), v), MinDustRelayFeeSatPerKvB), "value %d", v)
	}
	for name, c := range map[string]struct {
		outs []Output
		want error
	}{
		"another script": {withFeeBump(pkScript(0x02), P2AValue(MinDustRelayFeeSatPerKvB)), ErrFeeBumpOutput},
		"above P2AValue(MinDustRelayFeeSatPerKvB)": {withFeeBump(P2AScript(), P2AValue(MinDustRelayFeeSatPerKvB)+1), ErrFeeBumpOutput},
		"a negative value":                         {withFeeBump(P2AScript(), -1), ErrFeeBumpOutput},
		"fewer than three outputs":                 {withFeeBump(P2AScript(), P2AValue(MinDustRelayFeeSatPerKvB))[:2], ErrTooFewOutputs},
	} {
		require.ErrorIs(t, CheckFeeBump(c.outs, MinDustRelayFeeSatPerKvB), c.want, name)
	}
}
