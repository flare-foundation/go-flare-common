package csp

import (
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/flare-foundation/go-flare-common/pkg/signing"
)

// proposalHash is what a proposer signs for a proposal's encoding: keccak256 of
// the encoding under the CSPProposal domain, bound to chainID. An Envelope and
// a ConfirmedAttempt share the domain; their encodings are disjoint, so the
// hash of one never stands for the other.
func proposalHash(encoded []byte, chainID uint64) (common.Hash, error) {
	h, err := signing.NewPayload(signing.CSPProposal, chainID, [32]byte(crypto.Keccak256Hash(encoded))).Hash()
	if err != nil {
		return common.Hash{}, fmt.Errorf("hashing proposal: %w", err)
	}
	return h, nil
}

// pack is a proposal package: the encoding followed by the proposer's
// [R || S || V] signature.
func pack(encoded, signature []byte) ([]byte, error) {
	if len(signature) != ProposerSigLen {
		return nil, fmt.Errorf("signature must be %d bytes, got %d", ProposerSigLen, len(signature))
	}
	return append(encoded, signature...), nil
}

// signedBy recovers the signer of a proposal hash and requires it to be the
// proposer the proposal names.
func signedBy(hash common.Hash, signature []byte, proposer common.Address) (common.Address, error) {
	signer, err := signatureSigner(hash[:], signature)
	if err != nil {
		return common.Address{}, fmt.Errorf("recovering the proposer signature: %w", err)
	}
	if signer != proposer {
		return common.Address{}, fmt.Errorf("proposal signed by %s but names %s as its proposer", signer, proposer)
	}
	return signer, nil
}
