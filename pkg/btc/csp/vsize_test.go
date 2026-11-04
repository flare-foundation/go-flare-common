package csp_test

import (
	"testing"

	"github.com/btcsuite/btcd/wire"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
)

// judgedTx returns a two-input transaction with outputs sized as a P2WSH anchor, a P2A and a nonce
// OP_RETURN.
func judgedTx() *wire.MsgTx {
	tx := wire.NewMsgTx(3)
	tx.AddTxIn(&wire.TxIn{})
	tx.AddTxIn(&wire.TxIn{})
	tx.AddTxOut(&wire.TxOut{PkScript: make([]byte, 34)}) // P2WSH
	tx.AddTxOut(&wire.TxOut{PkScript: make([]byte, 4)})  // P2A
	tx.AddTxOut(&wire.TxOut{PkScript: make([]byte, 14)}) // nonce OP_RETURN
	return tx
}

// TestJudgedVsize checks JudgedVsize against 2-of-3 weights computed by hand, including rounding up
// to whole vbytes, and InputWeight's 2-of-3 value.
func TestJudgedVsize(t *testing.T) {
	tx := judgedTx()
	// 2-of-3: 42 + 2×(171+146+102) + (43+13+23)×4 = 42 + 838 + 316 = 1196 WU → 299 vB
	got, err := csp.JudgedVsize(tx, 2, 3)
	require.NoError(t, err)
	assert.Equal(t, int64(299), got)

	// An empty output adds 36 WU: 1232 WU → 308 vB.
	tx.AddTxOut(&wire.TxOut{})
	got, err = csp.JudgedVsize(tx, 2, 3)
	require.NoError(t, err)
	assert.Equal(t, int64(308), got)

	// A weight that is not a whole number of vbytes rounds up: one 2-of-3
	// input and no output is 42 + 419 = 461 WU → 116 vB, not 115.
	one := wire.NewMsgTx(3)
	one.AddTxIn(&wire.TxIn{})
	got, err = csp.JudgedVsize(one, 2, 3)
	require.NoError(t, err)
	assert.Equal(t, int64(116), got)

	assert.Equal(t, int64(171+73*2+34*3), csp.InputWeight(2, 3))
}

// TestJudgedVsizeRefusesAnImpossibleSignerSet checks that JudgedVsize refuses a threshold of zero
// or above n, and an empty signer set.
func TestJudgedVsizeRefusesAnImpossibleSignerSet(t *testing.T) {
	for _, kn := range [][2]int{{0, 3}, {4, 3}, {1, 0}} {
		_, err := csp.JudgedVsize(judgedTx(), kn[0], kn[1])
		assert.Error(t, err, "%d-of-%d", kn[0], kn[1])
	}
}

// TestEnvelopeJudgedVsize checks that Envelope.JudgedVsize judges the envelope's transaction under
// its threshold and key count, and fails on a transaction that does not parse.
func TestEnvelopeJudgedVsize(t *testing.T) {
	env := envelopeOf(t, judgedTx())
	env.Threshold = 2
	env.PublicKeys = make([][]byte, 3)
	got, err := env.JudgedVsize()
	require.NoError(t, err)
	assert.Equal(t, int64(299), got)

	env.RawUnsignedTx = []byte{0x00}
	_, err = env.JudgedVsize()
	assert.Error(t, err)
}
