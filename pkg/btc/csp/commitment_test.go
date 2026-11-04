package csp

import (
	"encoding/hex"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestChainCommitmentPreimageIsEightStaticWords checks chainCommitmentHash against keccak256 of
// abi.encode(BtcProposalCommitment, BtcFeeReference) written out as eight words: the commitment's
// five in the contract's declaration order (nextAnchorVout third), then the fee reference's three.
func TestChainCommitmentPreimageIsEightStaticWords(t *testing.T) {
	c := BtcProposalCommitment{
		AnchorIndex:    1,
		Nonce:          2,
		Txid:           [32]byte{0xaa},
		NextAnchorTxid: [32]byte{0xbb},
		NextAnchorVout: 3,
	}
	f := FeeReference{BlockHash: [32]byte{0xcc}, Height: 4, RateSatPerKvB: 5}
	preimage, err := hex.DecodeString("" +
		"0000000000000000000000000000000000000000000000000000000000000001" + // anchorIndex
		"0000000000000000000000000000000000000000000000000000000000000002" + // nonce
		"0000000000000000000000000000000000000000000000000000000000000003" + // nextAnchorVout
		"aa00000000000000000000000000000000000000000000000000000000000000" + // txid, left-aligned
		"bb00000000000000000000000000000000000000000000000000000000000000" + // nextAnchorTxid
		"cc00000000000000000000000000000000000000000000000000000000000000" + // feeReference.blockHash
		"0000000000000000000000000000000000000000000000000000000000000004" + // feeReference.height
		"0000000000000000000000000000000000000000000000000000000000000005") //  feeReference.rateSatPerKvB
	require.NoError(t, err)
	assert.Equal(t, crypto.Keccak256Hash(preimage), chainCommitmentHash(c, f))
}

// TestChainCommitmentIsSensitiveToEveryField checks that changing any one field of the commitment
// or the fee reference gives a distinct chainCommitmentHash.
func TestChainCommitmentIsSensitiveToEveryField(t *testing.T) {
	type pair struct {
		c BtcProposalCommitment
		f FeeReference
	}
	base := pair{
		BtcProposalCommitment{AnchorIndex: 1, Nonce: 2, Txid: [32]byte{3}, NextAnchorTxid: [32]byte{4}, NextAnchorVout: 5},
		FeeReference{BlockHash: [32]byte{6}, Height: 7, RateSatPerKvB: 8},
	}
	seen := map[common.Hash]string{chainCommitmentHash(base.c, base.f): "base"}
	for name, m := range map[string]func(*pair){
		"anchorIndex":                func(p *pair) { p.c.AnchorIndex++ },
		"nonce":                      func(p *pair) { p.c.Nonce++ },
		"txid":                       func(p *pair) { p.c.Txid[31] ^= 1 },
		"nextAnchorTxid":             func(p *pair) { p.c.NextAnchorTxid[31] ^= 1 },
		"nextAnchorVout":             func(p *pair) { p.c.NextAnchorVout++ },
		"feeReference.blockHash":     func(p *pair) { p.f.BlockHash[31] ^= 1 },
		"feeReference.height":        func(p *pair) { p.f.Height++ },
		"feeReference.rateSatPerKvB": func(p *pair) { p.f.RateSatPerKvB++ },
	} {
		v := base
		m(&v)
		h := chainCommitmentHash(v.c, v.f)
		if other, dup := seen[h]; dup {
			t.Fatalf("changing %s collides with %s", name, other)
		}
		seen[h] = name
	}
}

// TestEnvelopeChainCommitmentCoversItsFeeReference checks that an envelope's ChainCommitmentHash
// changes with its fee reference.
func TestEnvelopeChainCommitmentCoversItsFeeReference(t *testing.T) {
	e := Envelope{
		AnchorIndex:  1,
		Nonce:        2,
		FeeReference: FeeReference{BlockHash: [32]byte{0xcc}, Height: 4, RateSatPerKvB: 5},
	}
	other := e
	other.FeeReference.Height++
	assert.NotEqual(t, e.ChainCommitmentHash(), other.ChainCommitmentHash())
}
