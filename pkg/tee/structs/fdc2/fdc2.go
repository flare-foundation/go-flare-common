//go:generate  abigen --abi=fdc2.abi --pkg=fdc2 --type=Fdc2 --out=autogen.go
package fdc2

import (
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/flare-foundation/go-flare-common/pkg/contracts"
	"github.com/flare-foundation/go-flare-common/pkg/tee/op"
)

const (
	reqStruct   string = "RequestBodyStruct"
	resStruct   string = "ResponseBodyStruct"
	proofStruct string = "ProofStruct"
)

var opCommands = []op.Command{
	op.Prove,
}

// i-th method correspond to a method in TeeDataConnectorStruct interface whose
// input is the type of message emitted with i-th element of opCommands.
var methods = []string{
	"fdc2AttestationRequestStruct",
}

var MessageArguments map[op.Command]abi.Argument

type AttestationType string

const (
	AvailabilityCheck            AttestationType = "TeeAvailabilityCheck"
	WalletPaymentStatus          AttestationType = "WalletPaymentStatus"
	NativeNonceAccountConfigured AttestationType = "NativeNonceAccountConfigured"
	// WalletSettlement proves that a range of an account's instructions settled
	// on the source chain; on a CSP account the range is count sequence positions
	// starting at firstSequencePosition. The response reports what the confirmed transactions cost the wallet (on
	// Bitcoin, the miner fee plus the 330-sat P2A output), what the confirmed
	// attempts were authorised to spend, and every position that took more than
	// one attempt. The contract's verifyWalletSettlement uses it to advance the
	// account's confirmed position.
	WalletSettlement     AttestationType = "WalletSettlement"
	BtcAccountConfigured AttestationType = "BtcAccountConfigured"
	// CspProposalCheck is the CSP proposal predicate: data providers use it to
	// decide, before any signature exists, which of several competing
	// transactions fills a batch. The response reports the proposal's proposer,
	// score, payment count and chainCommitmentHash.
	CspProposalCheck AttestationType = "CspProposalCheck"
	// WalletDeposit proves that one output of a confirmed transaction paid
	// receivingAddress in the asset tokenId names (empty for the chain's native
	// asset, the only asset accepted). It is the deposit counterpart of
	// WalletPaymentStatus: it proves a payment a protocol-managed wallet
	// received rather than one it made. Bitcoin has no destination tag, so on
	// Bitcoin receivingAddress is an address the wallet derives at a reserved
	// index, and that index identifies whom to credit.
	//
	// When inputIndex names an input, the response also carries that input's
	// prevout address and the distinct sighash bytes on its signatures;
	// 0xFFFFFFFF leaves those fields empty (on XRPL both indices are 0). Only
	// SIGHASH_ALL commits a signer to the outputs, so a consumer that needs the
	// input address to have approved this transaction must require exactly
	// [0x01], and must treat an empty set (no parsable signature) as a failure.
	// 0x00 is a valid sighash byte under BIP-341, not a sentinel.
	WalletDeposit AttestationType = "WalletDeposit"
	// BtcWalletAddress proves the Bitcoin address that (walletId, accountIndex,
	// derivationIndex) derives to. It is the only attestation type that reads
	// wallet keys from a registry. The address is returned as a string, so the
	// contract that stores it can tell depositors where to pay and WalletDeposit
	// requests can name it directly.
	BtcWalletAddress AttestationType = "BtcWalletAddress"
	// WalletOperationStatus proves the outcome of one operation of a wallet
	// account (a consolidation or an escrow create on Bitcoin, an escrow on
	// XRPL), named by its operation id: the sequence
	// position on a Bitcoin CSP account, the payment id on XRPL. The response
	// reports the operation's kind, escrowed asset and amount, whether it was
	// nullified, its transaction and exact fee, and, for an escrow create given
	// the transaction that spent the escrow, how the escrow ended (rescued by
	// the counterparty or reclaimed by the wallet).
	WalletOperationStatus AttestationType = "WalletOperationStatus"
	// BtcBlockReference proves what a Bitcoin block named by its hash
	// determines: its height, its median time past (BIP-113) and the reference
	// fee rate R, in sat/kvB, over the window of blocks ending at it. They are
	// the values a CSP proposal's fee and timelocks are judged against
	// (pkg/btc/feeref). Anyone may request it to refresh the source's block
	// reference on the WalletPayments diamond (recordBtcBlockReference).
	BtcBlockReference AttestationType = "BtcBlockReference"
)

// IWalletOperationStatus.OperationKind values, the Kind of a WalletOperationStatus response: the
// operation's instruction kind less one, a payment being no operation.
const (
	OperationKindConsolidation uint8 = 0
	OperationKindEscrowCreate  uint8 = 1
)

// IWalletOperationStatus.OperationResolution values, the Resolution of a WalletOperationStatus
// response: how an escrow ended.
const (
	// ResolutionNone is the resolution when the request names no resolving transaction.
	ResolutionNone uint8 = 0
	// ResolutionEscrowRescued is an escrow the counterparty took with the preimage: Bitcoin's hash
	// path, XRPL's EscrowFinish.
	ResolutionEscrowRescued uint8 = 1
	// ResolutionEscrowReclaimed is an escrow that went back to the wallet after expiry: Bitcoin's
	// timeout path, taken by a later instruction of the account, or XRPL's EscrowCancel.
	ResolutionEscrowReclaimed uint8 = 2
)

var attestationTypes = []AttestationType{
	AvailabilityCheck,
	WalletPaymentStatus,
	NativeNonceAccountConfigured,
	WalletSettlement,
	BtcAccountConfigured,
	CspProposalCheck,
	WalletDeposit,
	BtcWalletAddress,
	WalletOperationStatus,
	BtcBlockReference,
}

// i-th method correspond to a method in TeeDataConnectorStruct interface whose
// input is the proof type of i-th attestation type.
var attestationTypeMethods = []string{
	"availabilityCheck",
	"walletPaymentStatus",
	"nativeNonceAccountConfigured",
	"walletSettlement",
	"btcAccountConfigured",
	"cspProposalCheck",
	"walletDeposit",
	"btcWalletAddress",
	"walletOperationStatus",
	"btcBlockReference",
}

type AttestationArguments struct {
	Request  abi.Argument
	Response abi.Argument
	Proof    abi.Argument
}

var RequestHeaderArg abi.Argument
var ResponseHeaderArg abi.Argument
var AttestationRequestArg abi.Argument

var AttestationTypeArguments map[AttestationType]AttestationArguments

func init() {
	fdc2ABI := contracts.MustABI(Fdc2MetaData)

	if len(methods) != len(opCommands) {
		panic("methods, opCommands miss match")
	}

	MessageArguments = make(map[op.Command]abi.Argument)
	for j := range opCommands {
		MessageArguments[opCommands[j]] = contracts.MustMethod(fdc2ABI, methods[j]).Inputs[0]
	}

	if len(attestationTypes) != len(attestationTypeMethods) {
		panic("attestationTypes, attestationTypeMethods miss match")
	}

	AttestationTypeArguments = make(map[AttestationType]AttestationArguments)

	for j := range attestationTypes {
		name := attestationTypeMethods[j]
		AttestationTypeArguments[attestationTypes[j]] = AttestationArguments{
			Request:  contracts.MustMethod(fdc2ABI, name+reqStruct).Inputs[0],
			Response: contracts.MustMethod(fdc2ABI, name+resStruct).Inputs[0],
			Proof:    contracts.MustMethod(fdc2ABI, name+proofStruct).Inputs[0],
		}
	}

	RequestHeaderArg = contracts.MustMethod(fdc2ABI, "fdc2RequestHeaderStruct").Inputs[0]
	ResponseHeaderArg = contracts.MustMethod(fdc2ABI, "fdc2ResponseHeaderStruct").Inputs[0]
	AttestationRequestArg = contracts.MustMethod(fdc2ABI, "fdc2AttestationRequestStruct").Inputs[0]
}
