package csp

import (
	"encoding/hex"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The chain commitment is `abi.encode(BtcProposalCommitment, BtcFeeReference)`
// of eight STATIC types, so the preimage is exactly eight 32-byte words: the
// commitment's five in the CONTRACT's declaration order, in which
// nextAnchorVout sits third so that it shares a storage slot with anchorIndex
// and nonce, then the fee reference's three. The hash is checked against those
// words written out by hand, because the value has to match what Solidity
// computes — a disagreement would surface only as `CommitmentMismatch` on a
// proposal that is in fact correct.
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

// A chain commitment that differs in ANY field must hash differently —
// otherwise the binding would admit a proposal that named a different
// transaction or fee reference.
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

// An envelope's chain commitment covers the fee reference the envelope names.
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
