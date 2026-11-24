package walletpayments_test

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/abicoder"
	"github.com/flare-foundation/go-flare-common/pkg/tee/op"
	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/walletpayments"
)

var pairs = []walletpayments.TeeIdKeyIdPair{{TeeId: common.Address{1}, KeyId: 2}}

// roundTrips checks that v encodes under arg and decodes back into T unchanged.
// abicoder fails the decode unless T has the argument's shape.
func roundTrips[T any](t *testing.T, arg abi.Argument, v T) {
	t.Helper()
	b, err := abicoder.Encode(arg, v)
	require.NoError(t, err)
	got, err := abicoder.Decode[T](arg, b)
	require.NoError(t, err)
	assert.Equal(t, v, got)
}

// TestMessageArguments checks that each command of the account-based model maps
// to the argument of the struct emitted with it, and that a struct of another
// shape does not decode under the payment argument.
func TestMessageArguments(t *testing.T) {
	require.Len(t, walletpayments.MessageArguments, 3)

	payment := walletpayments.IPaymentsPaymentInstructionMessage{
		WalletId: [32]byte{1}, TeeIdKeyIdPairs: pairs, RecipientAddress: "r",
		TokenId: []byte{}, Amount: big.NewInt(10), MaxFee: big.NewInt(1), FeeSchedule: []byte{}, PaymentId: 3,
	}
	roundTrips(t, walletpayments.MessageArguments[op.Pay], payment)
	roundTrips(t, walletpayments.MessageArguments[op.Reissue], payment)

	// A struct of another shape must not decode.
	b, err := abicoder.Encode(walletpayments.MessageArguments[op.Pay], payment)
	require.NoError(t, err)
	_, err = abicoder.Decode[walletpayments.IXrpEscrowsXrpEscrowCreateMessage](walletpayments.MessageArguments[op.Pay], b)
	require.Error(t, err)

	roundTrips(t, walletpayments.MessageArguments[op.EscrowCreate], walletpayments.IXrpEscrowsXrpEscrowCreateMessage{
		WalletId: [32]byte{1}, TeeIdKeyIdPairs: pairs, Destination: "d", TokenId: []byte{},
		Amount: big.NewInt(10), MaxFee: big.NewInt(1), CancelAfter: 100, PaymentId: 3,
	})
}

// TestBtcProposalCommitmentArgument checks that a BtcProposalCommitment
// round-trips through BtcProposalCommitmentArgument.
func TestBtcProposalCommitmentArgument(t *testing.T) {
	roundTrips(t, walletpayments.BtcProposalCommitmentArgument, walletpayments.IBtcAccountsBtcProposalCommitment{
		AnchorIndex: 1, Nonce: 2, NextAnchorVout: 3, Txid: [32]byte{4}, NextAnchorTxid: [32]byte{5},
	})
}

// TestBtcConfirmedAttemptCommitmentArgument checks that a
// BtcConfirmedAttemptCommitment round-trips through
// BtcConfirmedAttemptCommitmentArgument.
func TestBtcConfirmedAttemptCommitmentArgument(t *testing.T) {
	roundTrips(t, walletpayments.BtcConfirmedAttemptCommitmentArgument, walletpayments.IBtcAccountsBtcConfirmedAttemptCommitment{
		ConfirmedAttempt: 1, Txid: [32]byte{2},
	})
}

// TestBtcBlockReferenceArgument checks that a BtcBlockReference round-trips through
// BtcBlockReferenceArgument.
func TestBtcBlockReferenceArgument(t *testing.T) {
	roundTrips(t, walletpayments.BtcBlockReferenceArgument, walletpayments.IBtcParamsBtcBlockReference{
		BlockHash: [32]byte{1}, Height: 900_123, MedianTimePast: 1_750_000_000, RateSatPerKvB: 3_456,
	})
}

// TestCspMessageArgument checks that a CspInstructionMessage round-trips through
// CspMessageArgument.
func TestCspMessageArgument(t *testing.T) {
	roundTrips(t, walletpayments.CspMessageArgument, walletpayments.ICspSettlementCspInstructionMessage{
		TeeIdKeyIdPairs: pairs, WalletId: [32]byte{1}, SequencePosition: 4, Attempt: 1,
		PackageHash: [32]byte{5}, ChainCommitmentHash: [32]byte{6}, Proposer: common.Address{7},
	})
}

// TestAccountHash checks AccountHash, keccak256(abi.encode(bytes32, string)) as
// WalletAccounts.toAccountHash computes it, against a vector computed with
//
//	cast keccak $(cast abi-encode "f(bytes32,string)" \
//	  0x4254430000000000000000000000000000000000000000000000000000000000 bcrt1qanchor)
func TestAccountHash(t *testing.T) {
	var source [32]byte
	copy(source[:], "BTC")
	want := common.HexToHash("0x310e3b504099b279d5502b9e89f0691ed9a56286e3e799185ca5d9a5c4b76524")
	got, err := walletpayments.AccountHash(source, "bcrt1qanchor")
	require.NoError(t, err)
	assert.Equal(t, want, got)
}
