package csp

import (
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/walletpayments"
)

// BtcProposalCommitment is what a CSP proposal commits to on Bitcoin: the
// contract's IBtcAccounts.BtcProposalCommitment, as generated from the struct
// ABI.
//
// The attested type `CspProposalCheck` is chain-neutral: it carries who proposed,
// the score, the payment count and ONE `chainCommitmentHash`. The Bitcoin facts —
// this commitment and the fee reference the envelope names — travel separately,
// in calldata to `finalizeProposal(proof, commitment, feeReference)`, and the
// diamond binds them to the proof by that hash (Envelope.ChainCommitmentHash) —
// `CommitmentMismatch` if they disagree. Nothing is trusted that was not trusted
// when these fields sat inside the response body; they are bound by hash instead
// of by inclusion, which is what lets a second CSP chain reuse the arbitration
// without registering a type of its own.
//
// THE PROPOSER AND THE VERIFIER MUST PRODUCE THE SAME BYTES, which is why this
// lives here rather than in either of them: the proposer builds the struct for
// calldata, the verifier hashes it into the response, and a disagreement would
// surface as `CommitmentMismatch` on a proposal that is in fact correct. The
// field order is the contract's, and it is the order `abi.encode` hashes.
type BtcProposalCommitment walletpayments.IBtcAccountsBtcProposalCommitment

// chainCommitmentArgs is (BtcProposalCommitment, BtcFeeReference), the pair the
// diamond hashes into a proposal's chainCommitmentHash.
var chainCommitmentArgs = abi.Arguments{walletpayments.BtcProposalCommitmentArgument, walletpayments.BtcFeeReferenceArgument}

// Commitment is the commitment the envelope proposes. The successor anchor is
// the transaction's own output[0] — the batch grammar puts it there and every
// consumer parses it there.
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

// ChainCommitmentHash is the attested response's chainCommitmentHash for the
// envelope: keccak256(abi.encode(Commitment, FeeReference)), eight static
// words.
func (e Envelope) ChainCommitmentHash() common.Hash {
	return chainCommitmentHash(e.Commitment(), e.FeeReference)
}

// chainCommitmentHash is keccak256(abi.encode(c, f)), the chainCommitmentHash
// of a proposal that commits to c under the fee reference f.
func chainCommitmentHash(c BtcProposalCommitment, f FeeReference) common.Hash {
	packed, err := chainCommitmentArgs.Pack(
		walletpayments.IBtcAccountsBtcProposalCommitment(c),
		walletpayments.IBtcParamsBtcFeeReference(f),
	)
	if err != nil {
		// Every field is a static type, so encoding cannot fail on any value; a
		// failure here is a programming error.
		panic("encoding the chain commitment: " + err.Error())
	}
	return crypto.Keccak256Hash(packed)
}
