package batch

import (
	"testing"

	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/stretchr/testify/require"
)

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

var (
	refA = []byte{0xa0, 0xa1, 0xa2}
	refB = []byte{0xb0, 0xb1, 0xb2}
	refC = []byte{0xc0, 0xc1, 0xc2}
)

func TestParseHappyPath(t *testing.T) {
	recipA := pkScript(0xAA)
	recipC := pkScript(0xCC)
	change := pkScript(0xFF)

	outs := append(prefixFor(5),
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
	require.Empty(t, b.Groups[1].Outputs) // no value output

	require.Equal(t, refC, b.Groups[2].Reference)
	require.Len(t, b.Groups[2].Outputs, 2) // payment and change
}

func TestParseValueBeforeGroupRejected(t *testing.T) {
	outs := append(prefixFor(1), out(pkScript(0xAA), 500))
	_, err := Parse(outs, nil)
	require.ErrorIs(t, err, ErrValueBeforeGroup)
}

func TestParseEmptyBatch(t *testing.T) {
	b, err := Parse(prefixFor(2), nil)
	require.NoError(t, err)
	require.Equal(t, uint64(2), b.Nonce)
	require.Empty(t, b.Groups)
}

func TestFromMsgTx(t *testing.T) {
	tx := wire.NewMsgTx(wire.TxVersion)
	tx.AddTxIn(wire.NewTxIn(&wire.OutPoint{}, nil, nil))
	for _, o := range prefixFor(9) {
		tx.AddTxOut(wire.NewTxOut(o.Value, o.PkScript))
	}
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

	outs := append(prefixFor(7),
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

// TestParseWithChangeLeavesAGroupWithoutPaymentsEmpty checks that a group with no payment output,
// followed by change, holds the change when Parse has no change script, and is empty when it has
// one.
func TestParseWithChangeLeavesAGroupWithoutPaymentsEmpty(t *testing.T) {
	change := pkScript(0xFF)
	outs := append(prefixFor(8),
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
			outs := append(prefixFor(1), out(script, 0))
			_, err := Parse(outs, nil)
			require.ErrorIs(t, err, ErrOpReturnNotCanonical)
		})
	}

	// A nonce payload split into two pushes around a non-push opcode.
	split := append(append([]byte{txscript.OP_RETURN, 4}, nonce[:4]...), append([]byte{txscript.OP_DUP, 8}, nonce[4:]...)...)
	outs := prefixFor(0)
	outs[nonceOutputIndex] = out(split, 0)
	_, err := ParseNonce(outs)
	require.ErrorIs(t, err, ErrNonceOpReturn)
}
