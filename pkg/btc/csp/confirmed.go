package csp

import (
	"bytes"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/flare-foundation/go-flare-common/pkg/abicoder"
	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/tee"
	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/walletpayments"
)

// ConfirmedAttemptTag is keccak256("BtcConfirmedAttempt"): the Tag every ConfirmedAttempt carries
// and the first word of its encoding.
var ConfirmedAttemptTag = crypto.Keccak256Hash([]byte("BtcConfirmedAttempt"))

// ConfirmedAttemptScore returns the score a confirmed-attempt proposal is attested with, 2^96 - 1,
// the largest value a score holds. The channel ranks a confirmed-attempt proposal above every
// ordinary proposal regardless of score, and the maximum agrees with that ranking. Each call returns
// a new value.
func ConfirmedAttemptScore() *big.Int {
	return new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 96), big.NewInt(1))
}

// confirmedAttemptWords is the encoding's length in words: ten static fields.
const confirmedAttemptWords = 10

// ConfirmedAttemptLen is the byte length of an encoded ConfirmedAttempt.
const ConfirmedAttemptLen = confirmedAttemptWords * 32

// ErrConfirmedAttempt is returned by SplitPackage for the package of a confirmed-attempt proposal,
// which carries no transaction. SplitConfirmedAttemptPackage reads such a package.
var ErrConfirmedAttempt = errors.New("the package is a confirmed-attempt proposal, not a transaction envelope")

// ConfirmedAttempt is the confirmed-attempt proposal, TeeStructs.BtcConfirmedAttempt as generated
// from the struct ABI. It proposes no transaction: it states that attempt ConfirmedAttempt of the
// instruction at SequencePosition, settled before a reissue opened Attempt, is on Bitcoin as Txid.
// Its encoding is ten static words opening with ConfirmedAttemptTag, so Decode refuses it and
// SplitPackage reports ErrConfirmedAttempt for its package.
//
//   - Tag is always ConfirmedAttemptTag.
//   - Attempt is the open attempt the eligibility pointer names, the one the reissue opened.
//   - ConfirmedAttempt is the earlier, settled attempt whose transaction is on Bitcoin.
//   - Txid is that attempt's transaction id as the channel recorded it at the attempt's settlement,
//     in internal byte order.
type ConfirmedAttempt tee.TeeStructsBtcConfirmedAttempt

// confirmedAttemptArgument is the generated BtcConfirmedAttempt's ABI type.
var confirmedAttemptArgument = tee.StructArg[tee.BtcConfirmedAttempt]

// Validate returns an error unless Tag is ConfirmedAttemptTag, SequencePosition is nonzero,
// ConfirmedAttempt is less than Attempt, and Txid and ProposerAddress are nonzero. Encode calls it.
func (c ConfirmedAttempt) Validate() error {
	if c.Tag != ConfirmedAttemptTag {
		return errors.New(`tag is not keccak256("BtcConfirmedAttempt")`)
	}
	if c.SequencePosition == 0 {
		return errors.New("sequence position 0 names no instruction; positions start at 1")
	}
	if c.Attempt == 0 {
		return errors.New("attempt 0 is never open behind a reissue")
	}
	if c.ConfirmedAttempt >= c.Attempt {
		return fmt.Errorf("confirmed attempt %d does not precede the open attempt %d", c.ConfirmedAttempt, c.Attempt)
	}
	if c.Txid == ([32]byte{}) {
		return errors.New("txid is zero")
	}
	if c.ProposerAddress == (common.Address{}) {
		return errors.New("proposer address is zero")
	}
	return nil
}

// Encode validates the proposal and returns its canonical encoding, abi.encode(BtcConfirmedAttempt):
// ten static words, ConfirmedAttemptTag first.
func (c ConfirmedAttempt) Encode() ([]byte, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	packed, err := abicoder.Encode(confirmedAttemptArgument, tee.TeeStructsBtcConfirmedAttempt(c))
	if err != nil {
		return nil, fmt.Errorf("encoding confirmed attempt: %w", err)
	}
	return packed, nil
}

// Hash returns the hash the proposer signs: keccak256 of the encoding under the signing.CSPProposal
// domain, bound to chainID, as Envelope.Hash. An Envelope's encoding opens with the offset word
// 0x20 and a ConfirmedAttempt's with ConfirmedAttemptTag, so neither hash can stand for the other.
func (c ConfirmedAttempt) Hash(chainID uint64) (common.Hash, error) {
	encoded, err := c.Encode()
	if err != nil {
		return common.Hash{}, err
	}
	return proposalHash(encoded, chainID)
}

// Package returns the proposal package as the DAL stores it: the encoding followed by the
// proposer's ProposerSigLen-byte [R || S || V] signature over Hash. Its keccak256 is the packageHash
// the request names.
func (c ConfirmedAttempt) Package(signature []byte) ([]byte, error) {
	encoded, err := c.Encode()
	if err != nil {
		return nil, err
	}
	return pack(encoded, signature)
}

// Commitment returns what the proposal commits to on the channel: ConfirmedAttempt and Txid.
func (c ConfirmedAttempt) Commitment() BtcConfirmedAttemptCommitment {
	return BtcConfirmedAttemptCommitment{ConfirmedAttempt: c.ConfirmedAttempt, Txid: c.Txid}
}

// ChainCommitmentHash returns the attested response's chainCommitmentHash for the proposal: the
// hash of its commitment (BtcConfirmedAttemptCommitment.Hash).
func (c ConfirmedAttempt) ChainCommitmentHash() common.Hash {
	return c.Commitment().Hash()
}

// decodeConfirmedAttempt parses a confirmed-attempt proposal from its ABI encoding. Like Decode, it
// accepts only the canonical encoding of a valid proposal.
func decodeConfirmedAttempt(b []byte) (ConfirmedAttempt, error) {
	if len(b) != ConfirmedAttemptLen {
		return ConfirmedAttempt{}, fmt.Errorf("a confirmed attempt is %d bytes, got %d", ConfirmedAttemptLen, len(b))
	}
	if !bytes.Equal(b[:32], ConfirmedAttemptTag[:]) {
		return ConfirmedAttempt{}, errors.New("the bytes do not open with the confirmed-attempt tag")
	}
	raw, err := abicoder.Decode[tee.TeeStructsBtcConfirmedAttempt](confirmedAttemptArgument, b)
	if err != nil {
		return ConfirmedAttempt{}, fmt.Errorf("decoding confirmed attempt: %w", err)
	}
	out := ConfirmedAttempt(raw)
	// Encode validates; the comparison rejects any encoding but the canonical one.
	round, err := out.Encode()
	if err != nil {
		return ConfirmedAttempt{}, err
	}
	if !bytes.Equal(round, b) {
		return ConfirmedAttempt{}, errors.New("confirmed attempt is not canonical: byte mismatch on re-encode")
	}
	return out, nil
}

// IsConfirmedAttemptPackage reports whether raw has the shape of a signed confirmed-attempt
// package: ConfirmedAttemptLen+ProposerSigLen bytes opening with ConfirmedAttemptTag. It does not
// validate the proposal; SplitConfirmedAttemptPackage does.
func IsConfirmedAttemptPackage(raw []byte) bool {
	return len(raw) == ConfirmedAttemptLen+ProposerSigLen && bytes.Equal(raw[:32], ConfirmedAttemptTag[:])
}

// SplitConfirmedAttemptPackage separates a signed confirmed-attempt package into the proposal and
// the proposer's signature. The package must be exactly ConfirmedAttemptLen+ProposerSigLen bytes
// and the proposal canonical. It does not check the signature; Signer does.
func SplitConfirmedAttemptPackage(raw []byte) (ConfirmedAttempt, []byte, error) {
	if len(raw) != ConfirmedAttemptLen+ProposerSigLen {
		return ConfirmedAttempt{}, nil, fmt.Errorf("a confirmed-attempt package is %d bytes, got %d",
			ConfirmedAttemptLen+ProposerSigLen, len(raw))
	}
	c, err := decodeConfirmedAttempt(raw[:ConfirmedAttemptLen])
	if err != nil {
		return ConfirmedAttempt{}, nil, err
	}
	return c, raw[ConfirmedAttemptLen:], nil
}

// Signer recovers the address that signed Hash(chainID) with signature and returns an error unless
// it is ProposerAddress.
func (c ConfirmedAttempt) Signer(signature []byte, chainID uint64) (common.Address, error) {
	h, err := c.Hash(chainID)
	if err != nil {
		return common.Address{}, err
	}
	return signedBy(h, signature, c.ProposerAddress)
}

// BtcConfirmedAttemptCommitment is what a confirmed-attempt proposal commits to on the channel, the
// settled attempt and its txid: the contract's IBtcAccounts.BtcConfirmedAttemptCommitment, as
// generated from the struct ABI. The proposer passes it in calldata to finalizeConfirmedAttempt, and
// the contract checks it against the attested chainCommitmentHash (Hash).
type BtcConfirmedAttemptCommitment walletpayments.IBtcAccountsBtcConfirmedAttemptCommitment

// Hash returns keccak256(abi.encode(commitment)), the value the attested response carries as
// chainCommitmentHash.
func (c BtcConfirmedAttemptCommitment) Hash() common.Hash {
	packed, err := abicoder.Encode(walletpayments.BtcConfirmedAttemptCommitmentArgument, walletpayments.IBtcAccountsBtcConfirmedAttemptCommitment(c))
	if err != nil {
		// Both fields are static types, so encoding cannot fail on any value.
		panic("encoding BtcConfirmedAttemptCommitment: " + err.Error())
	}
	return crypto.Keccak256Hash(packed)
}
