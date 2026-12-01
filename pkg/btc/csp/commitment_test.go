package csp_test

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/btcsuite/btcd/txscript"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// chainCommitmentHash returns the chain commitment hash of c under r.
func chainCommitmentHash(t *testing.T, c csp.BtcProposalCommitment, r csp.BlockReference) common.Hash {
	t.Helper()
	h, err := csp.ChainCommitmentHashOf(c, r)
	require.NoError(t, err)
	return h
}

// TestChainCommitmentPreimageIsNineStaticWords checks the chain commitment hash against keccak256 of
// abi.encode(BtcProposalCommitment, BtcBlockReference) written out word by word.
func TestChainCommitmentPreimageIsNineStaticWords(t *testing.T) {
	c := csp.BtcProposalCommitment{
		AnchorIndex:    1,
		Nonce:          2,
		Txid:           [32]byte{0xaa},
		NextAnchorTxid: [32]byte{0xbb},
		NextAnchorVout: 3,
	}
	r := csp.BlockReference{BlockHash: [32]byte{0xcc}, Height: 4, MedianTimePast: 6, RateSatPerKvB: 5}
	preimage, err := hex.DecodeString("" +
		"0000000000000000000000000000000000000000000000000000000000000001" + // anchorIndex
		"0000000000000000000000000000000000000000000000000000000000000002" + // nonce
		"0000000000000000000000000000000000000000000000000000000000000003" + // nextAnchorVout
		"aa00000000000000000000000000000000000000000000000000000000000000" + // txid
		"bb00000000000000000000000000000000000000000000000000000000000000" + // nextAnchorTxid
		"cc00000000000000000000000000000000000000000000000000000000000000" + // blockReference.blockHash
		"0000000000000000000000000000000000000000000000000000000000000004" + // blockReference.height
		"0000000000000000000000000000000000000000000000000000000000000006" + // blockReference.medianTimePast
		"0000000000000000000000000000000000000000000000000000000000000005") //  blockReference.rateSatPerKvB
	require.NoError(t, err)
	assert.Equal(t, crypto.Keccak256Hash(preimage), chainCommitmentHash(t, c, r))
}

// TestChainCommitmentIsSensitiveToEveryField checks that changing any one field of the commitment
// or the block reference changes the chain commitment hash.
func TestChainCommitmentIsSensitiveToEveryField(t *testing.T) {
	type pair struct {
		c csp.BtcProposalCommitment
		r csp.BlockReference
	}
	base := pair{
		csp.BtcProposalCommitment{AnchorIndex: 1, Nonce: 2, Txid: [32]byte{3}, NextAnchorTxid: [32]byte{4}, NextAnchorVout: 5},
		csp.BlockReference{BlockHash: [32]byte{6}, Height: 7, MedianTimePast: 9, RateSatPerKvB: 8},
	}
	seen := map[common.Hash]string{chainCommitmentHash(t, base.c, base.r): "base"}
	for name, m := range map[string]func(*pair){
		"anchorIndex":                   func(p *pair) { p.c.AnchorIndex++ },
		"nonce":                         func(p *pair) { p.c.Nonce++ },
		"txid":                          func(p *pair) { p.c.Txid[31] ^= 1 },
		"nextAnchorTxid":                func(p *pair) { p.c.NextAnchorTxid[31] ^= 1 },
		"nextAnchorVout":                func(p *pair) { p.c.NextAnchorVout++ },
		"blockReference.blockHash":      func(p *pair) { p.r.BlockHash[31] ^= 1 },
		"blockReference.height":         func(p *pair) { p.r.Height++ },
		"blockReference.medianTimePast": func(p *pair) { p.r.MedianTimePast++ },
		"blockReference.rateSatPerKvB":  func(p *pair) { p.r.RateSatPerKvB++ },
	} {
		v := base
		m(&v)
		h := chainCommitmentHash(t, v.c, v.r)
		if other, dup := seen[h]; dup {
			t.Fatalf("changing %s collides with %s", name, other)
		}
		seen[h] = name
	}
}

// TestCommitmentIsReadFromTheTransaction checks that Commitment takes the anchor index from input 0,
// the nonce from output [2] and the txid from the transaction, and that ChainCommitmentHash hashes
// it with the block reference.
func TestCommitmentIsReadFromTheTransaction(t *testing.T) {
	e := sample()
	c, err := e.Commitment()
	require.NoError(t, err)
	txid := e.TxID()
	assert.Equal(t, csp.BtcProposalCommitment{
		AnchorIndex: 1, Nonce: testNonce, NextAnchorVout: 0, Txid: txid, NextAnchorTxid: txid,
	}, c)

	h, err := e.ChainCommitmentHash()
	require.NoError(t, err)
	assert.Equal(t, chainCommitmentHash(t, c, e.BlockReference), h)

	other := e
	other.BlockReference.MedianTimePast++
	h2, err := other.ChainCommitmentHash()
	require.NoError(t, err)
	assert.NotEqual(t, h, h2, "the block reference is not committed to")
}

// TestCommitmentRefusals checks that Commitment and ChainCommitmentHash refuse an envelope without an
// anchor at input 0 or a nonce at output [2].
func TestCommitmentRefusals(t *testing.T) {
	cases := map[string]struct {
		mutate func(*csp.Envelope)
		reason string
	}{
		"no inputs":                 {func(e *csp.Envelope) { e.Inputs = nil }, "no input 0"},
		"input 0 on chain 1":        {func(e *csp.Envelope) { e.Inputs[0].Chain = 1 }, "input 0 is at (1, 1)"},
		"input 0 above the anchors": {func(e *csp.Envelope) { e.Inputs[0].Index = account.MaxAnchors }, "input 0 is at (0, 32)"},
		"unparseable transaction":   {func(e *csp.Envelope) { e.RawUnsignedTx = []byte{0x03} }, "decoding unsigned transaction"},
		"no nonce output": {func(e *csp.Envelope) {
			tx, err := e.Tx()
			require.NoError(t, err)
			tx.TxOut[2].PkScript = []byte{txscript.OP_RETURN}
			var buf bytes.Buffer
			require.NoError(t, tx.SerializeNoWitness(&buf))
			e.RawUnsignedTx = buf.Bytes()
		}, "reading the nonce"},
	}
	for name, c := range cases {
		e := sample()
		c.mutate(&e)
		_, err := e.Commitment()
		assert.ErrorContains(t, err, c.reason, "%s: Commitment", name)
		_, err = e.ChainCommitmentHash()
		assert.ErrorContains(t, err, c.reason, "%s: ChainCommitmentHash", name)
	}
}
