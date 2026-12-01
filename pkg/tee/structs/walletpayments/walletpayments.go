//go:generate  abigen --abi=walletpayments.abi --pkg=walletpayments --type=WalletPayments --out=autogen.go
package walletpayments

import (
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/flare-foundation/go-flare-common/pkg/abicoder"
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

var MessageArguments map[op.Command]abi.Argument

var CspMessageArgument abi.Argument
var BtcProposalCommitmentArgument abi.Argument
var BtcBlockReferenceArgument abi.Argument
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

// accountHashArgs is (bytes32 sourceId, string accountAddress), the values
// WalletAccounts.toAccountHash encodes.
var accountHashArgs = abi.Arguments{
	{Type: abicoder.MustNewType("bytes32")},
	{Type: abicoder.MustNewType("string")},
}

// AccountHash returns the key under which the contracts identify the wallet account
// (sourceID, accountAddress): keccak256(abi.encode(sourceId, accountAddress)), as
// WalletAccounts.toAccountHash computes it.
func AccountHash(sourceID [32]byte, accountAddress string) (common.Hash, error) {
	packed, err := accountHashArgs.Pack(sourceID, accountAddress)
	if err != nil {
		return common.Hash{}, fmt.Errorf("encoding the account key: %w", err)
	}
	return crypto.Keccak256Hash(packed), nil
}
