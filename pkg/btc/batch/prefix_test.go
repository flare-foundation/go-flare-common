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
		{PkScript: P2AScript(), Value: FeeBumpValue(MinDustRelayFeeSatPerKvB)},
		{PkScript: NonceScript(nonce), Value: 0},
	}
}

// parsed returns what ParseOutputs reads from outputs, failing the test if it refuses them.
func parsed(t *testing.T, outputs []Output) *Outputs {
	t.Helper()
	o, err := ParseOutputs(outputs, nil)
	require.NoError(t, err)
	return o
}

// prefixBreak is a way of breaking the batch prefix that ParseOutputs accepts.
type prefixBreak struct {
	edit   func([]Output) []Output
	anchor []byte // the anchor script to check against, if not prefixAnchorScript
	want   error  // the error besides ErrPrefix the break is refused with, if any
}

// prefixBreaks are the ways of breaking the batch prefix that ParseOutputs accepts and
// CheckPrefixLayout and CheckPrefix both refuse.
func prefixBreaks() map[string]prefixBreak {
	return map[string]prefixBreak{
		"another anchor script": {edit: func(o []Output) []Output { o[0].PkScript = prefixOtherScript; return o }},
		"more than the anchor value": {edit: func(o []Output) []Output {
			o[0].Value = account.MinAnchorValueSat + 1
			return o
		}},
		"less than the anchor value": {edit: func(o []Output) []Output {
			o[0].Value = account.MinAnchorValueSat - 1
			return o
		}},
		"no fee-bump output":     {edit: func(o []Output) []Output { o[1].PkScript = prefixOtherScript; return o }, want: ErrFeeBumpOutput},
		"another nonce":          {edit: func(o []Output) []Output { o[2].PkScript = NonceScript(8); return o }},
		"an empty anchor script": {edit: func(o []Output) []Output { return o }, anchor: []byte{}},
	}
}

// TestCheckPrefixLayout checks that CheckPrefixLayout accepts the batch prefix whatever the
// fee-bump output holds, and refuses each prefixBreaks case with ErrPrefix and its error.
func TestCheckPrefixLayout(t *testing.T) {
	for _, v := range []int64{0, FeeBumpValue(MinDustRelayFeeSatPerKvB), FeeBumpValue(MinDustRelayFeeSatPerKvB) + 1, 1_000_000} {
		outputs := prefixFor(7)
		outputs[1].Value = v
		require.NoError(t, parsed(t, outputs).CheckPrefixLayout(prefixAnchorScript, 7), "fee-bump value %d", v)
	}

	for name, c := range prefixBreaks() {
		anchor := prefixAnchorScript
		if c.anchor != nil {
			anchor = c.anchor
		}
		err := parsed(t, c.edit(prefixFor(7))).CheckPrefixLayout(anchor, 7)
		require.ErrorIs(t, err, ErrPrefix, name)
		if c.want != nil {
			require.ErrorIs(t, err, c.want, name)
		}
	}
}

// TestCheckPrefix checks that CheckPrefix accepts the batch prefix, a fee-bump output below
// FeeBumpValue(rate) included, and refuses each prefixBreaks case and a fee-bump output above
// FeeBumpValue(rate) with ErrPrefix and, where CheckFeeBump refused the fee-bump output, its
// error. A rate below the minimum is refused with ErrDustRelayFeeTooLow, not ErrPrefix.
func TestCheckPrefix(t *testing.T) {
	require.NoError(t, parsed(t, prefixFor(7)).CheckPrefix(prefixAnchorScript, 7, MinDustRelayFeeSatPerKvB))
	lowFeeBump := prefixFor(7)
	lowFeeBump[1].Value = 0
	require.NoError(t, parsed(t, lowFeeBump).CheckPrefix(prefixAnchorScript, 7, MinDustRelayFeeSatPerKvB))

	breaks := prefixBreaks()
	breaks["a fee-bump value above the cap"] = prefixBreak{edit: func(o []Output) []Output { o[1].Value = FeeBumpValue(MinDustRelayFeeSatPerKvB) + 1; return o }, want: ErrFeeBumpOutput}
	for name, c := range breaks {
		anchor := prefixAnchorScript
		if c.anchor != nil {
			anchor = c.anchor
		}
		err := parsed(t, c.edit(prefixFor(7))).CheckPrefix(anchor, 7, MinDustRelayFeeSatPerKvB)
		require.ErrorIs(t, err, ErrPrefix, name)
		if c.want != nil {
			require.ErrorIs(t, err, c.want, name)
		}
	}

	// A rate below the minimum is the caller's error, not the outputs'.
	err := parsed(t, prefixFor(7)).CheckPrefix(prefixAnchorScript, 7, MinDustRelayFeeSatPerKvB-1)
	require.ErrorIs(t, err, ErrDustRelayFeeTooLow)
	require.NotErrorIs(t, err, ErrPrefix)
}

// TestParseNonceErrors checks that ParseOutputs refuses outputs too few to hold the prefix, or
// whose output [2] is not a canonical nonce OP_RETURN, and reads the nonce of one that is.
func TestParseNonceErrors(t *testing.T) {
	t.Run("too few outputs", func(t *testing.T) {
		_, err := ParseOutputs(prefixFor(1)[:2], nil)
		require.ErrorIs(t, err, ErrTooFewOutputs)
	})
	t.Run("output[2] not OP_RETURN", func(t *testing.T) {
		outs := []Output{out(pkScript(1), 0), out(pkScript(2), 0), out(pkScript(3), 0)}
		_, err := ParseOutputs(outs, nil)
		require.ErrorIs(t, err, ErrNonceOpReturn)
	})
	t.Run("wrong prefix", func(t *testing.T) {
		bad, err := txscript.NullDataScript(append([]byte{0x00, 0x00, 0x00, 0x00}, make([]byte, 8)...))
		require.NoError(t, err)
		outs := []Output{out(pkScript(1), 0), out(pkScript(2), 0), out(bad, 0)}
		_, err = ParseOutputs(outs, nil)
		require.ErrorIs(t, err, ErrNonceOpReturn)
	})
	t.Run("wrong length", func(t *testing.T) {
		short, err := txscript.NullDataScript(flrPrefix)
		require.NoError(t, err)
		outs := []Output{out(pkScript(1), 0), out(pkScript(2), 0), out(short, 0)}
		_, err = ParseOutputs(outs, nil)
		require.ErrorIs(t, err, ErrNonceOpReturn)
	})
	t.Run("valid nonce round-trips", func(t *testing.T) {
		require.Equal(t, uint64(0xDEADBEEF), parsed(t, prefixFor(0xDEADBEEF)).Nonce)
	})
}

// TestCheckFeeBump checks that a fee-bump output passes when it pays P2AScript with a value in
// [0, FeeBumpValue(MinDustRelayFeeSatPerKvB)], and is refused for another script, a value outside
// that range, or a rate below the minimum.
func TestCheckFeeBump(t *testing.T) {
	for _, v := range []int64{0, 1, FeeBumpValue(MinDustRelayFeeSatPerKvB)} {
		require.NoError(t, CheckFeeBump(out(P2AScript(), v), MinDustRelayFeeSatPerKvB), "value %d", v)
	}
	for name, o := range map[string]Output{
		"another script":   out(pkScript(0x02), FeeBumpValue(MinDustRelayFeeSatPerKvB)),
		"above the cap":    out(P2AScript(), FeeBumpValue(MinDustRelayFeeSatPerKvB)+1),
		"a negative value": out(P2AScript(), -1),
	} {
		require.ErrorIs(t, CheckFeeBump(o, MinDustRelayFeeSatPerKvB), ErrFeeBumpOutput, name)
	}

	err := CheckFeeBump(out(P2AScript(), 0), MinDustRelayFeeSatPerKvB-1)
	require.ErrorIs(t, err, ErrDustRelayFeeTooLow, "a rate below the minimum")
}

// TestParseNonceScript checks that ParseNonceScript reads the nonce NonceScript writes and refuses
// a script that is not a canonical nonce OP_RETURN.
func TestParseNonceScript(t *testing.T) {
	for _, n := range []uint64{0, 7, 0xDEADBEEF, 1<<64 - 1} {
		got, err := ParseNonceScript(NonceScript(n))
		require.NoError(t, err)
		require.Equal(t, n, got)
	}
	for name, script := range map[string][]byte{
		"not an OP_RETURN": pkScript(0x01),
		"a reference":      opReturn(t, refA),
		"empty":            nil,
	} {
		_, err := ParseNonceScript(script)
		require.ErrorIs(t, err, ErrNonceOpReturn, name)
	}
}
