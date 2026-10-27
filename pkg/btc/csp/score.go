package csp

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/flare-foundation/go-flare-common/pkg/btc/feeref"
)

// Score is a proposal's rank as the channel compares it: the attested
// CspProposalCheck response's score, a uint96 (ICspProposals.Leader.score,
// ProposalLeading, ProposalContended). The contract compares it whole with
// '>'; how the terms are packed into it is the rule the source's ruleVersion
// names, and ScoreWith is ruleVersion 1.
//
// The proposer ranks its own candidates by it and every verifier attests it,
// so the two must compute one number from one proposal, or the machines
// disagree on the ranking and no proposal reaches threshold. That is why it
// lives here, once.
//
// It is held as its top 32 and low 64 bits, so it compares and keys maps by
// value; Big converts at a binding.
type Score struct {
	hi uint32
	lo uint64
}

// scoreBits is the width of the channel's score.
const scoreBits = 96

// RuleVersion1 is the score rule this package implements; ScoreWith is its
// packing.
const RuleVersion1 uint8 = 1

// ErrRuleVersion is returned for a source ruleVersion this package does not
// implement: a score packed under one rule must never be compared under
// another.
var ErrRuleVersion = errors.New("unsupported score ruleVersion")

// The field widths and offsets of ruleVersion 1's packing. How the
// improvement term is offset and bounded is part of the rule, not a parameter
// (IBtcParams): the offset has to hold whatever change allowance an owner
// sets, which a governance number could not guarantee.
const (
	maxPaymentsDelivered = uint64(0xFFFF)
	maxImprovement       = int64(0xFFFF)
	maxFeeTerm           = uint64(feeref.MaxFeeTerm)

	// shiftPayments places the payment count above the improvement term in
	// the top 32 bits.
	shiftPayments = 16

	// improvementOffset is added to inputsConsumed − charged change so the
	// term is never negative: the change a valid batch charges is at most
	// maxChangeOutputs, a uint8, and a consolidation creates fewer outputs
	// than it spends. In a 16-bit field it never saturates either — the TRUC
	// size bound keeps a batch far below 65 280 inputs — so the packed term
	// orders proposals exactly as the unbounded one would.
	improvementOffset = int64(255)
)

// MaxScore is the largest score 96 bits hold: the score a confirmed-attempt
// proposal is attested with (ConfirmedAttemptScore).
var MaxScore = Score{hi: 0xFFFFFFFF, lo: ^uint64(0)}

// FeeScoreBits is how many low bits of the score are measured against the
// proposal's own fee reference block: the fee term (bits 0–31) and the zero
// bits 32–63 — BtcAccounts.FEE_SCORE_BITS. A proposal that supersedes a stale
// leader's block is compared with the leader above them only (Outscores).
const FeeScoreBits = 64

// ErrScoreRange is returned for a value that is negative or wider than the
// channel's uint96, which no score the channel holds can be.
var ErrScoreRange = errors.New("score does not fit the channel's uint96")

// ScoreFromBig reads a score as a binding carries it. A value that does not
// fit a uint96 is refused rather than truncated.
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

// ScoreFromUint64 is the score v, whose top 32 bits are zero.
func ScoreFromUint64(v uint64) Score { return Score{lo: v} }

// Big is the score as a binding carries it.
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

// AboveFee is the score above its FeeScoreBits — payments and pool
// improvement, the terms that mean the same whichever block a proposal names.
func (s Score) AboveFee() uint32 { return s.hi }

// Outscores reports whether s takes the lead from leader as the channel
// decides it (CspProposals._contest): strictly higher as packed while both
// name one fee reference block; against a leader whose block has gone stale
// (supersedes), not lower above FeeScoreBits — the newer block wins a tie.
// Equal scores on one block never displace, which is what makes "first
// submitted" a free tie-break.
func (s Score) Outscores(leader Score, supersedes bool) bool {
	if supersedes {
		return s.AboveFee() >= leader.AboveFee()
	}
	return s.Cmp(leader) > 0
}

// String is the score in decimal, as the chain's events print it.
func (s Score) String() string { return s.Big().String() }

// MarshalText makes a score log and serialize as its decimal.
func (s Score) MarshalText() ([]byte, error) { return []byte(s.String()), nil }

// ScoreParams are the parts of the score the chain holds for the account
// (getBtcParams). Everything else — the lexicographic order, the field
// widths, the offset — is the rule ruleVersion 1 names.
type ScoreParams struct {
	// RuleVersion is the source's ruleVersion. Rule 1 is the only rule;
	// ScoreWith refuses any other (ErrRuleVersion).
	RuleVersion uint8
	// FeeTargetBIPS is the fee rate the fee term prefers, in basis points of
	// the proposal's reference rate R.
	FeeTargetBIPS uint16
	// FreeChangeOutputs is how many change outputs cost nothing in the
	// improvement term (scoreFreeChangeOutputs). Zero charges every change
	// output. A wallet that splits its change along a denomination ladder
	// sets it to the usual depth of that split, so the split that keeps the
	// pool healthy is not penalized by the term that rewards pool health.
	FreeChangeOutputs uint8
}

// ScoreWith packs a proposal's rank under ruleVersion 1 from the counts read
// off its transaction and a fee term already computed (FeeTerm):
//
//	paymentsDelivered     the envelope's PaymentCount
//	inputsConsumed        the inputs after the anchor
//	changeOutputsCreated  the outputs paying the account's change script
//	feeTerm               FeeTerm over the fee, the judged vsize and the
//	                      envelope's reference rate R
//
// The packing (96 bits):
//
//	bits 95..80  paymentsDelivered                                   capped at 65535
//	bits 79..64  inputsConsumed − max(0, change − free) + 255        bounded to [0, 65535]
//	bits 63..32  zero
//	bits 31..00  0xFFFFFFFF − feeTerm                                nearer the target, higher
//
// The order is lexicographic: more payments, then the batch that leaves the
// healthier coin set, then the fee nearer the target. Bits 32–63 are zero: fee
// terms are comparable only at one block, and the channel keeps a contest at
// one block rather than ranking blocks (FeeReferenceMismatch), comparing a
// rival on a newer block than a stale leader's above FeeScoreBits only
// (Outscores). The bounds of the improvement field bind for no batch a
// verifier admits; they keep the function total, so a count outside that
// domain cannot spill into the field above.
//
// It refuses any ruleVersion but RuleVersion1 (ErrRuleVersion): the packing IS
// the rule, so scoring under a rule this package does not implement would rank
// a proposal by a number no verifier attests. Past the version it is a pure
// function of the values every party reads off one proposal — no clocks, no
// node state — so every computation of it agrees.
func ScoreWith(p ScoreParams, paymentsDelivered uint64, inputsConsumed, changeOutputsCreated int64, feeTerm uint64) (Score, error) {
	if p.RuleVersion != RuleVersion1 {
		return Score{}, fmt.Errorf("%w: %d (this package implements rule %d)", ErrRuleVersion, p.RuleVersion, RuleVersion1)
	}
	payments := min(paymentsDelivered, maxPaymentsDelivered)
	charged := max(changeOutputsCreated-int64(p.FreeChangeOutputs), 0)
	improvement := min(max(inputsConsumed-charged+improvementOffset, 0), maxImprovement)
	// Clamped so the subtraction below cannot wrap into the field above it;
	// feeref.FeeTerm never exceeds the field.
	fee := min(feeTerm, maxFeeTerm)
	return Score{
		hi: uint32(payments)<<shiftPayments | uint32(improvement),
		lo: maxFeeTerm - fee,
	}, nil
}

// FeeTerm is ruleVersion 1's fee term for a proposal paying feePaid at vsize
// judged vbytes (JudgedVsize) against the reference rate R (sat/kvB) its
// envelope names: the distance of floor(feePaid × 1000 / vsize) from the
// target R × FeeTargetBIPS / 10000, as a ratio in basis points
// (feeref.FeeTerm).
func (p ScoreParams) FeeTerm(feePaid, vsize, referenceRate uint64) uint64 {
	return feeref.FeeTerm(feeref.Rate(feePaid, vsize), referenceRate, p.FeeTargetBIPS)
}
