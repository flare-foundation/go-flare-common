//go:generate  abigen --abi=walletpayments.abi --pkg=walletpayments --type=WalletPayments --out=autogen.go
package walletpayments

import (
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/flare-foundation/go-flare-common/pkg/tee/op"
)

var opCommands = []op.Command{
	op.Pay,
	op.Reissue,
	op.EscrowCreate,
}

// methods holds, for the i-th entry of opCommands, the struct-ABI method whose
// sole input is the message emitted with that command: PaymentInstructionMessage
// for a payment and its reissue, XrpEscrowCreateMessage for an XRPL escrow.
var methods = []string{
	"paymentInstructionMessageStruct",
	"paymentInstructionMessageStruct",
	"xrpEscrowCreateMessageStruct",
}

// MessageArguments maps each command of the account-based payment model to the
// ABI argument of the message emitted with it.
var MessageArguments map[op.Command]abi.Argument

// CspMessageArgument is the ABI argument of the CspInstructionMessage that CSP
// settlement emits with every command it dispatches. It is not in
// MessageArguments, where the same commands map to account-based messages.
var CspMessageArgument abi.Argument

// BtcProposalCommitmentArgument is the ABI argument of the BtcProposalCommitment
// a Bitcoin CSP proposal commits to. The proposal's chainCommitmentHash is
// keccak256(abi.encode(commitment, blockReference)), with blockReference encoded
// as BtcBlockReferenceArgument.
var BtcProposalCommitmentArgument abi.Argument

// BtcBlockReferenceArgument is the ABI argument of the BtcBlockReference a
// Bitcoin CSP proposal names: the block its fee and timelocks are judged
// against, that block's median time past and its reference fee rate.
var BtcBlockReferenceArgument abi.Argument

// BtcConfirmedAttemptCommitmentArgument is the ABI argument of the
// BtcConfirmedAttemptCommitment a confirmed-attempt proposal commits to. The
// proposal's chainCommitmentHash is keccak256(abi.encode(commitment)).
var BtcConfirmedAttemptCommitmentArgument abi.Argument

func init() {
	paymentsABI, err := WalletPaymentsMetaData.GetAbi()
	if err != nil {
		panic(fmt.Sprintf("error getting the WalletPayments abi: %v", err))
	}

	if len(methods) != len(opCommands) {
		panic("methods and opCommands disagree in length")
	}

	MessageArguments = make(map[op.Command]abi.Argument)
	for j := range opCommands {
		MessageArguments[opCommands[j]] = structArgument(paymentsABI, methods[j])
	}

	CspMessageArgument = structArgument(paymentsABI, "cspInstructionMessageStruct")
	BtcProposalCommitmentArgument = structArgument(paymentsABI, "btcProposalCommitmentStruct")
	BtcBlockReferenceArgument = structArgument(paymentsABI, "btcBlockReferenceStruct")
	BtcConfirmedAttemptCommitmentArgument = structArgument(paymentsABI, "btcConfirmedAttemptCommitmentStruct")
}

// structArgument returns the first input of method name in a. It panics if a
// has no such method.
func structArgument(a *abi.ABI, name string) abi.Argument {
	method, ok := a.Methods[name]
	if !ok {
		panic(fmt.Sprintf("missing method %s", name))
	}
	return method.Inputs[0]
}
