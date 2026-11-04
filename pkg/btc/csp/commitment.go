package csp

import (
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/walletpayments"
)

// BtcProposalCommitment is what a CSP proposal commits to on Bitcoin: the contract's
// IBtcAccounts.BtcProposalCommitment, as generated from the struct ABI. The proposer passes it with
// the envelope's fee reference in calldata to finalizeProposal(proof, commitment, feeReference),
// and the contract checks the pair against the attested chainCommitmentHash
// (Envelope.ChainCommitmentHash), reverting with CommitmentMismatch if they differ.
type BtcProposalCommitment walletpayments.IBtcAccountsBtcProposalCommitment

// chainCommitmentArgs is (BtcProposalCommitment, BtcFeeReference), the pair the contract hashes
// into a proposal's chainCommitmentHash.
var chainCommitmentArgs = abi.Arguments{walletpayments.BtcProposalCommitmentArgument, walletpayments.BtcFeeReferenceArgument}

// Commitment returns the commitment the envelope proposes. Txid and NextAnchorTxid are the
// transaction's txid and NextAnchorVout is 0: the successor anchor is the transaction's output 0,
// where the batch format places it.
func (e Envelope) Commitment() BtcProposalCommitment {
	txid := e.TxID()
	return BtcProposalCommitment{
		AnchorIndex:    e.AnchorIndex,
		Nonce:          e.Nonce,
		Txid:           txid,
		NextAnchorTxid: txid,
		NextAnchorVout: 0,
	}
}

// ChainCommitmentHash returns the attested response's chainCommitmentHash for the envelope:
// keccak256(abi.encode(Commitment, FeeReference)), a preimage of eight static words.
func (e Envelope) ChainCommitmentHash() common.Hash {
	return chainCommitmentHash(e.Commitment(), e.FeeReference)
}

// chainCommitmentHash returns keccak256(abi.encode(c, f)), the chainCommitmentHash of a proposal
// that commits to c under the fee reference f.
func chainCommitmentHash(c BtcProposalCommitment, f FeeReference) common.Hash {
	packed, err := chainCommitmentArgs.Pack(
		walletpayments.IBtcAccountsBtcProposalCommitment(c),
		walletpayments.IBtcParamsBtcFeeReference(f),
	)
	if err != nil {
		// Every field is a static type, so encoding cannot fail on any value.
		panic("encoding the chain commitment: " + err.Error())
	}
	return crypto.Keccak256Hash(packed)
}
