package csp

import (
	"errors"
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/batch"
	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/walletpayments"
)

// BtcProposalCommitment is what a CSP proposal commits to on Bitcoin: the contract's
// IBtcAccounts.BtcProposalCommitment, as generated from the struct ABI. The proposer passes it with
// the envelope's block reference in calldata to finalizeProposal(proof, commitment, blockReference),
// and the contract checks the pair against the attested chainCommitmentHash
// (Envelope.ChainCommitmentHash), reverting with CommitmentMismatch if they differ.
type BtcProposalCommitment walletpayments.IBtcAccountsBtcProposalCommitment

// chainCommitmentArgs is (BtcProposalCommitment, BtcBlockReference), the pair the contract hashes
// into a proposal's chainCommitmentHash.
var chainCommitmentArgs = abi.Arguments{walletpayments.BtcProposalCommitmentArgument, walletpayments.BtcBlockReferenceArgument}

// Commitment returns the commitment the envelope proposes. AnchorIndex is Inputs[0].Index, since
// input 0 spends the lane's anchor, the k-of-n at that external index. Nonce is read from output
// [2] (batch.ParseNonce). Txid and NextAnchorTxid are the transaction's txid and NextAnchorVout is
// 0, the successor anchor. It returns an error if the transaction does not parse, Inputs[0] is not
// on the external chain below account.MaxAnchors, or output [2] is not a nonce.
func (e Envelope) Commitment() (BtcProposalCommitment, error) {
	if len(e.Inputs) == 0 {
		return BtcProposalCommitment{}, errors.New("envelope has no input 0 to spend an anchor")
	}
	anchor := e.Inputs[0]
	if account.Chain(anchor.Chain) != account.External || anchor.Index >= account.MaxAnchors {
		return BtcProposalCommitment{}, fmt.Errorf("input 0 is at (%d, %d); an anchor is on the external chain below index %d",
			anchor.Chain, anchor.Index, account.MaxAnchors)
	}
	tx, err := e.Tx()
	if err != nil {
		return BtcProposalCommitment{}, err
	}
	nonce, err := batch.ParseNonce(batch.FromMsgTx(tx))
	if err != nil {
		return BtcProposalCommitment{}, fmt.Errorf("reading the nonce: %w", err)
	}
	txid := tx.TxHash()
	return BtcProposalCommitment{
		AnchorIndex:    anchor.Index,
		Nonce:          nonce,
		Txid:           txid,
		NextAnchorTxid: txid,
		NextAnchorVout: 0,
	}, nil
}

// ChainCommitmentHash returns the attested response's chainCommitmentHash for the envelope:
// keccak256(abi.encode(Commitment, BlockReference)), nine static words. It returns Commitment's
// error.
func (e Envelope) ChainCommitmentHash() (common.Hash, error) {
	c, err := e.Commitment()
	if err != nil {
		return common.Hash{}, err
	}
	return chainCommitmentHash(c, e.BlockReference), nil
}

// chainCommitmentHash returns keccak256(abi.encode(c, r)), the chainCommitmentHash of a proposal
// that commits to c under the block reference r.
func chainCommitmentHash(c BtcProposalCommitment, r BlockReference) common.Hash {
	packed, err := chainCommitmentArgs.Pack(
		walletpayments.IBtcAccountsBtcProposalCommitment(c),
		walletpayments.IBtcParamsBtcBlockReference(r),
	)
	if err != nil {
		// Every field is a static type, so encoding cannot fail on any value.
		panic("encoding the chain commitment: " + err.Error())
	}
	return crypto.Keccak256Hash(packed)
}
