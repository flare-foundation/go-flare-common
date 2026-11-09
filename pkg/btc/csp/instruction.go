package csp

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/flare-foundation/go-flare-common/pkg/abicoder"
	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/walletpayments"
)

// Instruction is the CspInstructionMessage that CSP settlement dispatches through the
// FlareTeeManager diamond when a leader settles, carried in the TEE instruction's OriginalMessage.
// Its fields are the contract's, as generated from the struct ABI. PackageHash is the keccak256 of
// the winning proposal package, which is stored in the DAL (BindPackage). ChainCommitmentHash
// commits to the proposal's chain-specific facts, which a signer reads from the envelope.
// TeeIdKeyIdPairs says which machine holds which of the wallet's keys (KeysFor).
type Instruction walletpayments.ICspSettlementCspInstructionMessage

// Encode returns the instruction's ABI encoding as the contract dispatches it.
func (i Instruction) Encode() ([]byte, error) {
	b, err := abicoder.Encode(walletpayments.CspMessageArgument, walletpayments.ICspSettlementCspInstructionMessage(i))
	if err != nil {
		return nil, fmt.Errorf("encoding instruction: %w", err)
	}
	return b, nil
}

// DecodeInstruction parses a dispatched instruction from its ABI encoding.
func DecodeInstruction(b []byte) (Instruction, error) {
	m, err := abicoder.Decode[walletpayments.ICspSettlementCspInstructionMessage](walletpayments.CspMessageArgument, b)
	if err != nil {
		return Instruction{}, fmt.Errorf("decoding instruction: %w", err)
	}
	return Instruction(m), nil
}

// ProposerSigLen is the length of a proposer's [R || S || V] signature, which ends a proposal
// package. V is the recovery id as go-ethereum's crypto.Sign writes it, 0 or 1, not 27 or 28.
const ProposerSigLen = 65

// ErrUnsignedPackage is returned by SplitPackage when a package's length is not a whole number of
// 32-byte words plus ProposerSigLen.
var ErrUnsignedPackage = errors.New("the proposal package carries no proposer signature")

// SplitPackage separates a proposal package into the envelope and the proposer's signature, which
// follows the envelope's encoding. It returns ErrConfirmedAttempt for the package of a
// confirmed-attempt proposal (see SplitConfirmedAttemptPackage), ErrUnsignedPackage if the length
// is not a whole number of 32-byte words plus ProposerSigLen, and Decode's error if the envelope is
// not canonical. It does not check the signature; Envelope.Signer does.
func SplitPackage(raw []byte) (Envelope, []byte, error) {
	if IsConfirmedAttemptPackage(raw) {
		return Envelope{}, nil, ErrConfirmedAttempt
	}
	if len(raw) < ProposerSigLen || (len(raw)-ProposerSigLen)%32 != 0 {
		return Envelope{}, nil, ErrUnsignedPackage
	}
	env, err := Decode(raw[:len(raw)-ProposerSigLen])
	if err != nil {
		return Envelope{}, nil, err
	}
	return env, raw[len(raw)-ProposerSigLen:], nil
}

// BindPackage checks that proposal package bytes fetched from the DAL are the ones the instruction
// decided on, and returns the envelope. The keccak256 of raw, signature included, must equal
// PackageHash; the package must split into a canonical envelope signed by its ProposerAddress over
// Hash(chainID); the envelope's wallet id, account index, sequence position, attempt, source id
// and account hash, and its ChainCommitmentHash, must equal the instruction's.
//
// BindPackage does not check that AccountHash is the hash of the address PublicKeys derive at
// AccountIndex. A caller that needs that computes it with AccountHashOf, which requires the
// network's address encoding.
func (i Instruction) BindPackage(raw []byte, chainID uint64) (Envelope, error) {
	if h := crypto.Keccak256Hash(raw); h != common.Hash(i.PackageHash) {
		return Envelope{}, fmt.Errorf("package hash %s does not match the finalized package hash %s",
			h, common.Hash(i.PackageHash))
	}
	e, sig, err := SplitPackage(raw)
	if err != nil {
		return Envelope{}, fmt.Errorf("decoding the proposal package: %w", err)
	}
	if err := i.bindIdentity(e, sig, chainID); err != nil {
		return Envelope{}, err
	}
	if h := e.ChainCommitmentHash(); h != common.Hash(i.ChainCommitmentHash) {
		return Envelope{}, fmt.Errorf("the envelope's chain commitment hash %s does not match the instruction's %s",
			h, common.Hash(i.ChainCommitmentHash))
	}
	return e, nil
}

// bindIdentity checks that sig is the envelope's proposer signature and that the envelope names the
// instruction's wallet, account, sequence position, attempt and source.
func (i Instruction) bindIdentity(e Envelope, sig []byte, chainID uint64) error {
	if _, err := e.Signer(sig, chainID); err != nil {
		return err
	}
	// A matching package hash implies these agree; checking them reports a mismatch by name.
	if e.WalletId != i.WalletId || e.AccountIndex != i.AccountIndex ||
		e.SequencePosition != i.SequencePosition || e.Attempt != i.Attempt {
		return errors.New("envelope identity does not match the instruction")
	}
	if e.SourceId != i.SourceId {
		return errors.New("envelope names a different source than the instruction")
	}
	if e.AccountHash != i.AccountHash {
		return errors.New("envelope names a different account than the instruction")
	}
	return nil
}

// KeysFor returns the key ids the machine teeID holds for the wallet, in TeeIdKeyIdPairs order. It
// returns an empty slice if teeID is not one of the wallet's signers.
func (i Instruction) KeysFor(teeID common.Address) []uint64 {
	out := make([]uint64, 0, 1)
	for _, p := range i.TeeIdKeyIdPairs {
		if p.TeeId == teeID {
			out = append(out, p.KeyId)
		}
	}
	return out
}

// signatureSigner recovers the address whose ProposerSigLen-byte signature signs the EIP-191 text
// hash of hash. It refuses a non-canonical signature (a zero scalar, a high S, or a V other than
// 0 or 1), so each proposal has one valid signature per signer.
func signatureSigner(hash, signature []byte) (common.Address, error) {
	if len(signature) != ProposerSigLen {
		return common.Address{}, fmt.Errorf("signature must be %d bytes, got %d", ProposerSigLen, len(signature))
	}
	r, s := new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:64])
	if !crypto.ValidateSignatureValues(signature[64], r, s, true) {
		return common.Address{}, errors.New("signature is not canonical")
	}
	pub, err := crypto.SigToPub(accounts.TextHash(hash), signature)
	if err != nil {
		return common.Address{}, err
	}
	return crypto.PubkeyToAddress(*pub), nil
}
