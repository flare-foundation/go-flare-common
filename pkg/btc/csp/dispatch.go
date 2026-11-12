package csp

import (
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/flare-foundation/go-flare-common/pkg/tee/op"
)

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
	{Type: abiType("bytes32")}, {Type: abiType("bytes32")}, {Type: abiType("bytes32")},
	{Type: abiType("string")}, {Type: abiType("uint64")}, {Type: abiType("uint64")},
}

// InstructionID returns the id under which the channel dispatches an instruction attempt:
// keccak256(abi.encode(opType, opCommand, sourceId, accountAddress, id, attempt)). On a CSP
// account id is the instruction's sequence position for every kind; opType is the source's
// (getSourceConfig) and opCommand is OpCommandOf's result, both as bytes32.
func InstructionID(opType, opCommand common.Hash, sourceID [32]byte, accountAddress string, id, attempt uint64) common.Hash {
	packed, err := instructionIDArgs.Pack(opType, opCommand, sourceID, accountAddress, id, attempt)
	if err != nil {
		// Three bytes32, a string and two uint64 always pack.
		panic("packing instruction id: " + err.Error())
	}
	return crypto.Keccak256Hash(packed)
}
