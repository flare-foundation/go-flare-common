package batch

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
)

func nonceScript(t *testing.T, nonce uint64) []byte {
	t.Helper()
	payload := make([]byte, 0, noncePayloadLen)
	payload = append(payload, flrPrefix...)
	payload = binary.BigEndian.AppendUint64(payload, nonce)
	s, err := txscript.NullDataScript(payload)
	require.NoError(t, err)
	return s
}

func opReturn(t *testing.T, data []byte) []byte {
	t.Helper()
	s, err := txscript.NullDataScript(data)
	require.NoError(t, err)
	return s
}

// pkScript returns a P2WSH-shaped script, OP_0 followed by a push of 32 tag bytes.
func pkScript(tag byte) []byte {
	s := make([]byte, 34)
	s[0] = txscript.OP_0
	s[1] = 0x20
	for i := 2; i < len(s); i++ {
		s[i] = tag
	}
	return s
}

func out(script []byte, v int64) Output { return Output{PkScript: script, Value: v} }

// prefix returns the three prefix outputs [anchor, P2A, nonce OP_RETURN] for nonce.
func prefix(t *testing.T, nonce uint64) []Output {
	t.Helper()
	return []Output{
		out(pkScript(0x01), 1000),     // [0] anchor
		out(pkScript(0x02), 330),      // [1] P2A
		out(nonceScript(t, nonce), 0), // [2] nonce OP_RETURN
	}
}

var (
	refA = []byte{0xa0, 0xa1, 0xa2}
	refB = []byte{0xb0, 0xb1, 0xb2}
	refC = []byte{0xc0, 0xc1, 0xc2}
)

func TestParseHappyPath(t *testing.T) {
	recipA := pkScript(0xAA)
	recipC := pkScript(0xCC)
	change := pkScript(0xFF)

	outs := append(prefix(t, 5),
		out(opReturn(t, refA), 0), // group 0
		out(recipA, 1000),         //   payment
		out(opReturn(t, refB), 0), // group 1, no value output
		out(opReturn(t, refC), 0), // group 2, the last
		out(recipC, 500),          //   payment
		out(change, 250),          //   change, parsed into the last group
	)

	b, err := Parse(outs, nil)
	require.NoError(t, err)
	require.Equal(t, uint64(5), b.Nonce)
	require.Len(t, b.Groups, 3)

	require.Equal(t, refA, b.Groups[0].Reference)
	require.Len(t, b.Groups[0].Outputs, 1)

	require.Equal(t, refB, b.Groups[1].Reference)
	require.Empty(t, b.Groups[1].Outputs) // K=0

	require.Equal(t, refC, b.Groups[2].Reference)
	require.Len(t, b.Groups[2].Outputs, 2) // payment and change
}

func TestParseValueBeforeGroupRejected(t *testing.T) {
	outs := append(prefix(t, 1), out(pkScript(0xAA), 500))
	_, err := Parse(outs, nil)
	require.ErrorIs(t, err, ErrValueBeforeGroup)
}

func TestParseEmptyBatch(t *testing.T) {
	b, err := Parse(prefix(t, 2), nil)
	require.NoError(t, err)
	require.Equal(t, uint64(2), b.Nonce)
	require.Empty(t, b.Groups)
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
		n, err := ParseNonce(prefix(t, 0xDEADBEEF))
		require.NoError(t, err)
		require.Equal(t, uint64(0xDEADBEEF), n)
	})
}

// TestCheckFeeBump checks that output [1] passes when it pays P2AScript with a value in
// [0, P2AValue(MinDustRelayFeeSatPerKvB)], and is refused for another script, a value outside that range, or fewer than
// three outputs.
func TestCheckFeeBump(t *testing.T) {
	withFeeBump := func(script []byte, v int64) []Output {
		return []Output{out(pkScript(0x01), 1000), out(script, v), out(nonceScript(t, 1), 0)}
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

func TestFromMsgTx(t *testing.T) {
	tx := wire.NewMsgTx(wire.TxVersion)
	tx.AddTxIn(wire.NewTxIn(&wire.OutPoint{}, nil, nil))
	tx.AddTxOut(wire.NewTxOut(1000, pkScript(0x01)))
	tx.AddTxOut(wire.NewTxOut(330, pkScript(0x02)))
	tx.AddTxOut(wire.NewTxOut(0, nonceScript(t, 9)))
	tx.AddTxOut(wire.NewTxOut(0, opReturn(t, refA)))
	tx.AddTxOut(wire.NewTxOut(1000, pkScript(0xAA)))

	b, err := Parse(FromMsgTx(tx), nil)
	require.NoError(t, err)
	require.Equal(t, uint64(9), b.Nonce)
	require.Len(t, b.Groups, 1)
	require.Equal(t, refA, b.Groups[0].Reference)
	require.Len(t, b.Groups[0].Outputs, 1)
}

func TestParseWithChangeSeparatesChange(t *testing.T) {
	recipA := pkScript(0xAA)
	change := pkScript(0xFF)

	outs := append(prefix(t, 7),
		out(opReturn(t, refA), 0),
		out(recipA, 1000),
		out(change, 250),
		out(change, 400),
	)

	b, err := Parse(outs, change)
	require.NoError(t, err)
	require.Len(t, b.Groups, 1)
	require.Len(t, b.Groups[0].Outputs, 1) // the recipient only
	require.Len(t, b.Change, 2)
	require.Equal(t, int64(250), b.Change[0].Value)
	require.Equal(t, int64(400), b.Change[1].Value)
}

// TestParseWithChangeLeavesAK0GroupEmpty checks that a K=0 group followed by change holds the
// change when Parse has no change script, and is empty when it has one.
func TestParseWithChangeLeavesAK0GroupEmpty(t *testing.T) {
	change := pkScript(0xFF)
	outs := append(prefix(t, 8),
		out(opReturn(t, refA), 0),
		out(change, 900),
	)

	blind, err := Parse(outs, nil)
	require.NoError(t, err)
	require.Len(t, blind.Groups[0].Outputs, 1) // the change
	require.Empty(t, blind.Change)

	aware, err := Parse(outs, change)
	require.NoError(t, err)
	require.Empty(t, aware.Groups[0].Outputs)
	require.Len(t, aware.Change, 1)
}

// TestNonCanonicalOpReturnIsRefused checks that Parse refuses a reference OP_RETURN, and
// ParseNonce a nonce OP_RETURN, that does not push exactly one minimally encoded payload.
func TestNonCanonicalOpReturnIsRefused(t *testing.T) {
	ref := make([]byte, 32)
	ref[0] = 0xa0
	nonce := append(append([]byte{}, flrPrefix...), make([]byte, 8)...)
	cases := map[string][]byte{
		"two pushes":         append(append([]byte{txscript.OP_RETURN, 2}, ref[:2]...), append([]byte{30}, ref[2:]...)...),
		"a non-push opcode":  append([]byte{txscript.OP_RETURN, txscript.OP_DUP, 32}, ref...),
		"a non-minimal push": append([]byte{txscript.OP_RETURN, txscript.OP_PUSHDATA1, 32}, ref...),
		"no push":            {txscript.OP_RETURN},
	}
	for name, script := range cases {
		t.Run(name, func(t *testing.T) {
			outs := append(prefix(t, 1), out(script, 0))
			_, err := Parse(outs, nil)
			require.ErrorIs(t, err, ErrOpReturnNotCanonical)
		})
	}

	// A nonce payload split into two pushes around a non-push opcode.
	split := append(append([]byte{txscript.OP_RETURN, 4}, nonce[:4]...), append([]byte{txscript.OP_DUP, 8}, nonce[4:]...)...)
	outs := prefix(t, 0)
	outs[nonceOutputIndex] = out(split, 0)
	_, err := ParseNonce(outs)
	require.ErrorIs(t, err, ErrNonceOpReturn)
}

// TestScriptBuilders checks that P2AScript is BIP-433's pay-to-anchor script, that NonceScript
// and ReferenceScript build the NullDataScript forms, and that Parse reads a batch built with them.
func TestScriptBuilders(t *testing.T) {
	require.Equal(t, []byte{0x51, 0x02, 0x4e, 0x73}, P2AScript(), "BIP-433's pay-to-anchor")
	require.Equal(t, nonceScript(t, 42), NonceScript(42))

	ref := [32]byte{0xaa, 0xbb}
	require.Equal(t, opReturn(t, ref[:]), ReferenceScript(ref))

	outs := []Output{
		out(pkScript(0x01), 1000),
		out(P2AScript(), P2AValue(MinDustRelayFeeSatPerKvB)),
		out(NonceScript(42), 0),
		out(ReferenceScript(ref), 0),
		out(pkScript(0xAA), 1000),
	}
	b, err := Parse(outs, nil)
	require.NoError(t, err)
	require.Equal(t, uint64(42), b.Nonce)
	require.Len(t, b.Groups, 1)
	require.Equal(t, ref[:], b.Groups[0].Reference)
}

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
