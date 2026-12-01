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
// IBtcAccounts.BtcProposalCommitment, as generated from the struct ABI.
type BtcProposalCommitment walletpayments.IBtcAccountsBtcProposalCommitment

// chainCommitmentArgs is (BtcProposalCommitment, BtcBlockReference), the pair the contract hashes
// into a proposal's chainCommitmentHash.
var chainCommitmentArgs = abi.Arguments{walletpayments.BtcProposalCommitmentArgument, walletpayments.BtcBlockReferenceArgument}

// Commitment returns how the envelope's transaction advances its lane of the account's anchor
// chain: the lane, the nonce the transaction consumes on it, the transaction's txid, and the next
// anchor, which is the transaction's output 0.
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
	outputs, err := batch.ParseOutputs(batch.FromMsgTx(tx), nil)
	if err != nil {
		return BtcProposalCommitment{}, fmt.Errorf("reading the nonce: %w", err)
	}
	nonce := outputs.Nonce
	txID := tx.TxHash()
	return BtcProposalCommitment{
		AnchorIndex:    anchor.Index,
		Nonce:          nonce,
		Txid:           txID,
		NextAnchorTxid: txID,
		NextAnchorVout: 0,
	}, nil
}

// ChainCommitmentHash returns the attested response's chainCommitmentHash for the envelope:
// keccak256(abi.encode(Commitment, BlockReference)), nine static words.
func (e Envelope) ChainCommitmentHash() (common.Hash, error) {
	c, err := e.Commitment()
	if err != nil {
		return common.Hash{}, err
	}
	return chainCommitmentHash(c, e.BlockReference)
}

// chainCommitmentHash returns keccak256(abi.encode(c, r)), the chainCommitmentHash of a proposal
// that commits to c under the block reference r.
func chainCommitmentHash(c BtcProposalCommitment, r BlockReference) (common.Hash, error) {
	packed, err := chainCommitmentArgs.Pack(
		walletpayments.IBtcAccountsBtcProposalCommitment(c),
		walletpayments.IBtcParamsBtcBlockReference(r),
	)
	if err != nil {
		return common.Hash{}, fmt.Errorf("encoding the chain commitment: %w", err)
	}
	return crypto.Keccak256Hash(packed), nil
}
