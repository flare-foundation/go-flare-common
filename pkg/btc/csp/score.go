package csp

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/flare-foundation/go-flare-common/pkg/btc/feeref"
)

// Score is a proposal's rank as the channel compares it: the score of the attested CspProposalCheck
// response (ICspProposals.Leader.score, ProposalLeading, ProposalContended). The ABI carries it as
// a uint256 and the channel accepts it up to ICspProposals.MAX_PROPOSAL_SCORE, 96 bits. The packing
// of terms into it is the rule the source's ruleVersion names; ScoreWith packs RuleVersion1.
//
// A Score is comparable and can key a map. Big and ScoreFromBig convert to and from the *big.Int a
// binding carries.
type Score struct {
	hi uint32
	lo uint64
}

// scoreBits is the width of the scores the channel accepts (ICspProposals.MAX_PROPOSAL_SCORE).
const scoreBits = 96

// RuleVersion1 is the score ruleVersion this package implements; ScoreWith is its packing.
const RuleVersion1 uint8 = 1

// ErrRuleVersion is returned by ScoreWith when ScoreParams.RuleVersion is not RuleVersion1.
var ErrRuleVersion = errors.New("unsupported score ruleVersion")

// The field caps, shift and offset of RuleVersion1's packing (ScoreWith).
const (
	maxPaymentsDelivered = uint64(0xFFFF)
	maxImprovement       = int64(0xFFFF)
	maxFeeTerm           = uint64(feeref.MaxFeeTerm)

	// shiftPayments places the payment count above the improvement term in
	// the top 32 bits.
	shiftPayments = 16

	// improvementOffset is added to inputsConsumed minus the charged change outputs so the term
	// is non-negative: a valid batch charges at most maxChangeOutputs, a uint8.
	improvementOffset = int64(255)
)

// MaxScore is the largest score the channel accepts, 2^96 - 1 (ICspProposals.MAX_PROPOSAL_SCORE).
// A confirmed-attempt proposal, which enters no contest, is attested with it.
var MaxScore = Score{hi: 0xFFFFFFFF, lo: ^uint64(0)}

// FeeScoreBits is the number of low score bits that depend on the proposal's reference block: the
// fee term (bits 0–31) and the zero bits 32–63. Outscores compares a proposal that supersedes the
// leader's block with the leader only above these bits.
const FeeScoreBits = 64

// ErrScoreRange is returned by ScoreFromBig for a value that is negative or above 96 bits, which
// the channel refuses (ScoreTooLarge).
var ErrScoreRange = errors.New("score does not fit the channel's 96 bits")

// ScoreFromBig converts a score as a binding carries it. It returns an error for nil and
// ErrScoreRange for a value that does not fit 96 bits; it never truncates.
func ScoreFromBig(b *big.Int) (Score, error) {
	if b == nil {
		return Score{}, errors.New("no score")
	}
	if b.Sign() < 0 || b.BitLen() > scoreBits {
		return Score{}, fmt.Errorf("%w: %s", ErrScoreRange, b)
	}
	lo := new(big.Int).And(b, new(big.Int).SetUint64(^uint64(0))).Uint64()
	hi := new(big.Int).Rsh(b, 64).Uint64()
	return Score{hi: uint32(hi), lo: lo}, nil
}

// ScoreFromUint64 returns v as a score; its top 32 bits are zero.
func ScoreFromUint64(v uint64) Score { return Score{lo: v} }

// Big returns the score as a *big.Int, the form a binding carries.
func (s Score) Big() *big.Int {
	b := new(big.Int).SetUint64(uint64(s.hi))
	b.Lsh(b, 64)
	return b.Or(b, new(big.Int).SetUint64(s.lo))
}

// Cmp compares two scores as the channel does: -1, 0 or +1 as s is lower,
// equal or higher.
func (s Score) Cmp(o Score) int {
	switch {
	case s.hi != o.hi:
		if s.hi < o.hi {
			return -1
		}
		return 1
	case s.lo != o.lo:
		if s.lo < o.lo {
			return -1
		}
		return 1
	}
	return 0
}

// AboveFee returns the score's bits above FeeScoreBits: the payments and improvement terms, which do
// not depend on the reference block.
func (s Score) AboveFee() uint32 { return s.hi }

// Outscores reports whether s takes the lead from leader as CspProposals._contest decides it.
// requestBlock and leaderRequestBlock are the Flare blocks of the two proposals' attestation
// requests (the attested requestBlockNumber). When both name a reference block at the same height
// (supersedes is false), s must be higher, or equal and requested in an earlier block. When s's
// block supersedes the leader's stale block, s wins if its AboveFee is not lower than the leader's.
func (s Score) Outscores(leader Score, supersedes bool, requestBlock, leaderRequestBlock uint64) bool {
	if supersedes {
		return s.AboveFee() >= leader.AboveFee()
	}
	c := s.Cmp(leader)
	return c > 0 || (c == 0 && requestBlock < leaderRequestBlock)
}

// String returns the score in decimal, as the chain's events print it.
func (s Score) String() string { return s.Big().String() }

// MarshalText encodes the score as its decimal string.
func (s Score) MarshalText() ([]byte, error) { return []byte(s.String()), nil }

// ScoreParams are the score parameters the chain holds for an account (getBtcParams). The field
// layout and offset are fixed by the rule version.
type ScoreParams struct {
	// RuleVersion is the source's ruleVersion. ScoreWith accepts only RuleVersion1.
	RuleVersion uint8
	// FeeTargetBIPS is the fee rate the fee term prefers, in basis points of
	// the proposal's reference rate R.
	FeeTargetBIPS uint16
	// FreeChangeOutputs is how many change outputs cost nothing in the improvement term
	// (scoreFreeChangeOutputs). Zero charges every change output.
	FreeChangeOutputs uint8
}

// ScoreWith packs a proposal's score under RuleVersion1 from the counts read off its transaction
// and a fee term computed with FeeTerm:
//
//	paymentsDelivered     the envelope's PaymentCount
//	inputsConsumed        the inputs after the anchor
//	changeOutputsCreated  the outputs paying the account's change script
//	feeTerm               FeeTerm over the fee, the judged vsize and the
//	                      envelope's reference rate R
//
// The packing (96 bits), with change = changeOutputsCreated and free = p.FreeChangeOutputs:
//
//	bits 95..80  paymentsDelivered                                   capped at 65535
//	bits 79..64  inputsConsumed − max(0, change − free) + 255        clamped to [0, 65535]
//	bits 63..32  zero
//	bits 31..00  0xFFFFFFFF − min(feeTerm, 0xFFFFFFFF)               nearer the target, higher
//
// Scores therefore order by payments, then improvement, then fee. It returns ErrRuleVersion if
// p.RuleVersion is not RuleVersion1.
func ScoreWith(p ScoreParams, paymentsDelivered uint64, inputsConsumed, changeOutputsCreated int64, feeTerm uint64) (Score, error) {
	if p.RuleVersion != RuleVersion1 {
		return Score{}, fmt.Errorf("%w: %d (this package implements rule %d)", ErrRuleVersion, p.RuleVersion, RuleVersion1)
	}
	payments := min(paymentsDelivered, maxPaymentsDelivered)
	charged := max(changeOutputsCreated-int64(p.FreeChangeOutputs), 0)
	improvement := min(max(inputsConsumed-charged+improvementOffset, 0), maxImprovement)
	// Clamped so the subtraction below cannot wrap into bits 32–63; feeref.FeeTerm never exceeds
	// maxFeeTerm.
	fee := min(feeTerm, maxFeeTerm)
	return Score{
		hi: uint32(payments)<<shiftPayments | uint32(improvement),
		lo: maxFeeTerm - fee,
	}, nil
}

// FeeTerm returns RuleVersion1's fee term for a proposal paying feePaid sat at a judged vsize of
// vsize vbytes (JudgedVsize), against the reference rate R = referenceRate (sat/kvB) its envelope
// names: the distance of floor(feePaid × 1000 / vsize) from the target R × FeeTargetBIPS / 10000,
// as a ratio in basis points (feeref.FeeTerm).
func (p ScoreParams) FeeTerm(feePaid, vsize, referenceRate uint64) uint64 {
	return feeref.FeeTerm(feeref.Rate(feePaid, vsize), referenceRate, p.FeeTargetBIPS)
}
