package csp

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/flare-foundation/go-flare-common/pkg/signing"
)

// ProposerSigLen is the length of a proposer's [R || S || V] signature.
const ProposerSigLen = 65

// ErrUnsignedPackage is returned by SplitPackage and EnvelopeHash when a package's length is not a
// whole number of 32-byte words plus ProposerSigLen (splitSignature).
var ErrUnsignedPackage = errors.New("the proposal package carries no proposer signature")

// proposalHash returns the hash a proposer signs for a proposal's encoding: keccak256 of encoded
// under the signing.CSPProposal domain, bound to chainID. Envelope and ConfirmedAttempt share it;
// their encodings differ in the first word.
func proposalHash(encoded []byte, chainID uint64) (common.Hash, error) {
	h, err := signing.NewPayload(signing.CSPProposal, chainID, [32]byte(crypto.Keccak256Hash(encoded))).Hash()
	if err != nil {
		return common.Hash{}, fmt.Errorf("hashing proposal: %w", err)
	}
	return h, nil
}

// pack returns a proposal package, encoded followed by the proposer's [R || S || V] signature. It
// returns an error unless signature is ProposerSigLen bytes.
func pack(encoded, signature []byte) ([]byte, error) {
	if len(signature) != ProposerSigLen {
		return nil, fmt.Errorf("signature must be %d bytes, got %d", ProposerSigLen, len(signature))
	}
	return append(encoded, signature...), nil
}

// EnvelopeHash returns the attested envelopeHash of a proposal package: the keccak256 of the
// package without its trailing ProposerSigLen-byte signature, for an envelope and a
// confirmed-attempt proposal alike. One proposal under two signatures has one envelope hash. It
// returns ErrUnsignedPackage if the length is not a whole number of 32-byte words plus
// ProposerSigLen, and does not decode the package.
func EnvelopeHash(raw []byte) (common.Hash, error) {
	encoded, _, err := splitSignature(raw)
	if err != nil {
		return common.Hash{}, err
	}
	return crypto.Keccak256Hash(encoded), nil
}

// splitSignature separates a proposal package into the proposal's encoding and the trailing
// ProposerSigLen-byte signature. It returns ErrUnsignedPackage if the length is not a whole
// number of 32-byte words plus ProposerSigLen.
func splitSignature(raw []byte) (encoded, signature []byte, err error) {
	n := len(raw) - ProposerSigLen
	if n < 0 || n%32 != 0 {
		return nil, nil, ErrUnsignedPackage
	}
	return raw[:n], raw[n:], nil
}

// recoverProposer recovers the address whose ProposerSigLen-byte signature signs the EIP-191 text
// hash of a proposal hash. It refuses a non-canonical signature (a zero scalar, a high S, or a V
// other than 0 or 1), so each proposal has one valid signature per signer.
func recoverProposer(hash common.Hash, signature []byte) (common.Address, error) {
	if len(signature) != ProposerSigLen {
		return common.Address{}, fmt.Errorf("signature must be %d bytes, got %d", ProposerSigLen, len(signature))
	}
	r, s := new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:64])
	if !crypto.ValidateSignatureValues(signature[64], r, s, true) {
		return common.Address{}, errors.New("signature is not canonical")
	}
	pub, err := crypto.SigToPub(accounts.TextHash(hash[:]), signature)
	if err != nil {
		return common.Address{}, fmt.Errorf("recovering the proposer: %w", err)
	}
	return crypto.PubkeyToAddress(*pub), nil
}
