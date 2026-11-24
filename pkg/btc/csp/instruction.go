package csp

import (
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/flare-foundation/go-flare-common/pkg/abicoder"
	"github.com/flare-foundation/go-flare-common/pkg/tee/op"
	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/walletpayments"
)

// The kinds of a CSP instruction, numbered as the contract's ICspInstructions.InstructionKind.
// OpCommandOf maps a kind to the command its attempts are dispatched under.
const (
	KindPayment uint8 = iota
	KindConsolidation
	KindEscrowCreate
)

// Instruction is the CspInstructionMessage that CSP settlement dispatches through the
// FlareTeeManager diamond when a leader settles, carried in the TEE instruction's OriginalMessage.
// Its fields are the contract's, as generated from the struct ABI. PackageHash is the keccak256 of
// the winning proposal package, and Proposer its signer.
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

// BindPackage checks that proposal package bytes are the ones the instruction
// decided on, and returns the envelope: raw must hash to PackageHash, its signature over
// Hash(chainID) must recover to Proposer, the envelope's AccountIndex and ChainCommitmentHash
// must equal the instruction's, and its keys must derive the account SourceId and AccountHash
// name (NamesAccount).
func (i Instruction) BindPackage(raw []byte, chainID uint64) (Envelope, error) {
	if h := crypto.Keccak256Hash(raw); h != common.Hash(i.PackageHash) {
		return Envelope{}, fmt.Errorf("package hash %s does not match the finalized package hash %s",
			h, common.Hash(i.PackageHash))
	}
	e, sig, err := SplitPackage(raw)
	if err != nil {
		return Envelope{}, fmt.Errorf("decoding the proposal package: %w", err)
	}
	// A matching package hash implies the rest agree; checking them reports a mismatch by name.
	signer, err := e.Signer(sig, chainID)
	if err != nil {
		return Envelope{}, err
	}
	if signer != i.Proposer {
		return Envelope{}, fmt.Errorf("package signed by %s, but the instruction's proposer is %s", signer, i.Proposer)
	}
	if e.AccountIndex != i.AccountIndex {
		return Envelope{}, fmt.Errorf("envelope names account index %d, the instruction %d", e.AccountIndex, i.AccountIndex)
	}
	h, err := e.ChainCommitmentHash()
	if err != nil {
		return Envelope{}, err
	}
	if h != common.Hash(i.ChainCommitmentHash) {
		return Envelope{}, fmt.Errorf("the envelope's chain commitment hash %s does not match the instruction's %s",
			h, common.Hash(i.ChainCommitmentHash))
	}
	named, err := e.NamesAccount(i.SourceId, i.AccountHash)
	if err != nil {
		return Envelope{}, err
	}
	if !named {
		return Envelope{}, fmt.Errorf("the envelope's keys do not derive the account %s the instruction names",
			common.Hash(i.AccountHash))
	}
	return e, nil
}

// KeyIDsFor returns the key IDs the machine teeID holds for the wallet, in TeeIdKeyIdPairs order.
// It returns an empty slice if teeID is not one of the wallet's signers.
func (i Instruction) KeyIDsFor(teeID common.Address) []uint64 {
	out := make([]uint64, 0, 1)
	for _, p := range i.TeeIdKeyIdPairs {
		if p.TeeId == teeID {
			out = append(out, p.KeyId)
		}
	}
	return out
}

// OpCommandOf returns the command under which the channel dispatches an attempt of an instruction
// (CspSettlement.opCommandOf). A payment is op.Pay at attempt 0 and op.Reissue at later attempts,
// whatever nullified is. A nullified escrow create, and every consolidation, is op.Consolidate; an
// escrow create is op.EscrowCreate at every attempt.
//
// nullified is the instruction record's flag as the channel reads it at dispatch. It returns an
// error for a kind above KindEscrowCreate.
func OpCommandOf(kind uint8, nullified bool, attempt uint32) (op.Command, error) {
	switch {
	case kind > KindEscrowCreate:
		return "", fmt.Errorf("instruction kind %d is not one the channel defines", kind)
	case kind == KindPayment && attempt == 0:
		return op.Pay, nil
	case kind == KindPayment:
		return op.Reissue, nil
	case nullified || kind == KindConsolidation:
		return op.Consolidate, nil
	default:
		return op.EscrowCreate, nil
	}
}

// SignedKindOf returns the kind of transaction signed under a command for an attempt, the inverse
// of OpCommandOf: a payment under op.Pay at attempt 0 and op.Reissue at later attempts, an escrow
// create under op.EscrowCreate, and a consolidation under op.Consolidate, which is also how a
// nullified escrow create is signed. It returns an error for op.Pay or op.Reissue at the other
// attempts and for any other command.
func SignedKindOf(command op.Command, attempt uint32) (uint8, error) {
	switch command {
	case op.Pay, op.Reissue:
		want := op.Reissue
		if attempt == 0 {
			want = op.Pay
		}
		if command != want {
			return 0, fmt.Errorf("%s does not dispatch attempt %d of a payment, which is dispatched under %s",
				command, attempt, want)
		}
		return KindPayment, nil
	case op.EscrowCreate:
		return KindEscrowCreate, nil
	case op.Consolidate:
		return KindConsolidation, nil
	default:
		return 0, fmt.Errorf("%s is not a command a CSP proposal is signed under", command)
	}
}

// instructionIDArgs is InstructionId.compute's preimage: (opType, opCommand,
// sourceId, accountAddress, id, attempt).
var instructionIDArgs = abi.Arguments{
	{Type: abicoder.MustNewType("bytes32")},
	{Type: abicoder.MustNewType("bytes32")},
	{Type: abicoder.MustNewType("bytes32")},
	{Type: abicoder.MustNewType("string")},
	{Type: abicoder.MustNewType("uint64")},
	{Type: abicoder.MustNewType("uint64")},
}

// InstructionID returns the id under which the channel dispatches an instruction attempt:
// keccak256(abi.encode(opType, opCommand, sourceId, accountAddress, id, attempt)). On a CSP
// account id is the instruction's sequence position for every kind; opType is the source's
// (getSourceConfig) and opCommand is OpCommandOf's result, both as bytes32.
func InstructionID(
	opType, opCommand common.Hash, sourceID [32]byte, accountAddress string, id, attempt uint64,
) (common.Hash, error) {
	packed, err := instructionIDArgs.Pack(opType, opCommand, sourceID, accountAddress, id, attempt)
	if err != nil {
		return common.Hash{}, fmt.Errorf("encoding the instruction id: %w", err)
	}
	return crypto.Keccak256Hash(packed), nil
}
