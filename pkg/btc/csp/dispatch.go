package csp

import (
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/flare-foundation/go-flare-common/pkg/tee/op"
)

// OpCommandOf is the command the channel dispatches an attempt of an
// instruction under (CspSettlement.opCommandOf): a payment is op.Pay at attempt
// 0 and op.Reissue after; a nullified operation is op.Consolidate, its
// transaction being one; every other kind keeps its own command at every
// attempt. A payment is matched before the flag is read: its payments are
// voided one by one, never the instruction.
//
// nullified is the record's flag as the channel reads it when it dispatches.
func OpCommandOf(kind uint8, nullified bool, attempt uint32) (op.Command, error) {
	switch {
	case kind > KindEscrowReclaim:
		return "", fmt.Errorf("instruction kind %d is not one the channel defines", kind)
	case kind == KindPayment && attempt == 0:
		return op.Pay, nil
	case kind == KindPayment:
		return op.Reissue, nil
	case nullified || kind == KindConsolidation:
		return op.Consolidate, nil
	case kind == KindEscrowCreate:
		return op.EscrowCreate, nil
	default:
		return op.EscrowReclaim, nil
	}
}

// instructionIDArgs is InstructionId.compute's preimage: (opType, opCommand,
// sourceId, accountAddress, id, attempt).
var instructionIDArgs = abi.Arguments{
	{Type: abiType("bytes32")}, {Type: abiType("bytes32")}, {Type: abiType("bytes32")},
	{Type: abiType("string")}, {Type: abiType("uint64")}, {Type: abiType("uint64")},
}

// InstructionID is the id the channel dispatches an instruction attempt under,
// and the one a TEE proxy answers for:
// keccak256(abi.encode(opType, opCommand, sourceId, accountAddress, id,
// attempt)). On a CSP account id is the instruction's sequence position, for
// every kind; opType is the source's (getSourceConfig) and opCommand is
// OpCommandOf's, both as their bytes32.
func InstructionID(opType, opCommand common.Hash, sourceID [32]byte, accountAddress string, id, attempt uint64) common.Hash {
	packed, err := instructionIDArgs.Pack(opType, opCommand, sourceID, accountAddress, id, attempt)
	if err != nil {
		// Three bytes32, a string and two uint64 always pack.
		panic("packing instruction id: " + err.Error())
	}
	return crypto.Keccak256Hash(packed)
}
