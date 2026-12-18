package csp

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/btcsuite/btcd/btcutil"
)

// The sizes the batching rule measures with, in vbytes, and the channel's cap on payments.
const (
	// TrucMaxVSize is the BIP-431 cap on a TRUC (nVersion 3) transaction's virtual size.
	TrucMaxVSize int64 = 10_000
	// PaymentGroupVSize is one more payment's size as the fill rule counts it: its reference
	// OP_RETURN and one value output.
	PaymentGroupVSize int64 = 73
	// ChangeOutputVSize is one P2WSH change output's size: 8 value + 1 script length + 34 script.
	ChangeOutputVSize int64 = 43
	// MaxPaymentsPerInstruction is the channel's MAX_PAYMENTS_PER_INSTRUCTION: finalizeProposal
	// refuses a first attempt carrying more payments.
	MaxPaymentsPerInstruction uint32 = 200
)

// Refusals of CheckFillRule. Each comes wrapped with the numbers it was judged on.
var (
	// ErrTooManyPayments is returned for a batch carrying more than MaxPaymentsPerInstruction
	// payments.
	ErrTooManyPayments = errors.New("more payments than an instruction may carry")
	// ErrNotFull is returned for a batch that is not full and stops before the queue's end.
	ErrNotFull = errors.New("the batch is not full and stops before the queue's end")
	// ErrDeadlineNotReached is returned for a batch that is not full, takes the queue to its end,
	// and whose instruction has not waited out the batch deadline.
	ErrDeadlineNotReached = errors.New("the batch is not full and the batch deadline has not passed")
)

// FillBranch is the branch of the fill rule a batch satisfies.
type FillBranch uint8

const (
	// FillNone means the batch satisfies neither branch.
	FillNone FillBranch = iota
	// FillFull means the batch is full of payments.
	FillFull
	// FillDeadline means the batch takes the queue to its end and the batch deadline has passed.
	FillDeadline
)

// SweptNeed returns what a transaction needs of its funding before a further input counts as
// swept: what it pays out (the amounts of its payments not nullified, or an escrow create's
// escrowed amount) plus its actual fee (the miner fee plus the P2A output's value). It saturates
// at math.MaxUint64 rather than wrap.
func SweptNeed(paidSat, actualFeeSat uint64) uint64 {
	if actualFeeSat > math.MaxUint64-paidSat {
		return math.MaxUint64
	}
	return paidSat + actualFeeSat
}

// SweptInputs returns how many funding inputs a transaction consumes beyond its need (SweptNeed).
// The anchor is not a funding input. The expired escrow coins it spends (escrowValues) are always
// required and cover the need first, each counted at most btcutil.MaxSatoshi; then the smallest
// prefix of the other funding inputs (fundingValues) by value descending covers what is left.
// Every other funding input is swept.
func SweptInputs(fundingValues, escrowValues []uint64, need uint64) int {
	covered := uint64(0)
	for _, v := range escrowValues {
		covered += min(v, uint64(btcutil.MaxSatoshi))
	}
	vals := append([]uint64(nil), fundingValues...)
	sort.Slice(vals, func(i, j int) bool { return vals[i] > vals[j] })
	required := 0
	for _, v := range vals {
		if covered >= need {
			break
		}
		covered += v
		required++
	}
	return len(vals) - required
}

// PerInputVSize returns one k-of-n input's size as the fill rule counts it: InputWeight(k, n) / 4,
// truncated. It returns an error unless 1 <= k <= n.
func PerInputVSize(k, n int) (int64, error) {
	if k < 1 || n < k {
		return 0, fmt.Errorf("a %d-of-%d signer set", k, n)
	}
	return InputWeight(k, n) / 4, nil
}

// LeanVSize returns a batch's size without the proposer's discretionary housekeeping:
//
//	leanVSize = judgedVSize − swept · PerInputVSize(k, n) − max(changeOutputs − 1, 0) · ChangeOutputVSize
//
// judgedVSize is the transaction's JudgedVSize, swept its SweptInputs and changeOutputs the number
// of outputs paying the wallet's change script. Sweeping spare coins in and splitting change are
// allowed, but must not make a batch count as full. It returns an error unless 1 <= k <= n.
func LeanVSize(judgedVSize int64, swept, changeOutputs, k, n int) (int64, error) {
	perInput, err := PerInputVSize(k, n)
	if err != nil {
		return 0, err
	}
	extraChange := int64(max(changeOutputs-1, 0))
	return judgedVSize - int64(swept)*perInput - extraChange*ChangeOutputVSize, nil
}

// FillFacts are the facts the fill rule judges a first attempt's payment batch by.
type FillFacts struct {
	// PaymentCount is the number of payments the batch carries.
	PaymentCount uint32
	// LeanVSize is the batch's LeanVSize.
	LeanVSize int64
	// K and N are the account's threshold and signer count.
	K, N int
	// To is the end of the batch's payment range, its first payment id plus PaymentCount, and
	// QueueEnd the account's queue end, the id after the last payment queued.
	To, QueueEnd uint64
	// Now is the time the batch is judged at, and EmittedAt the time the channel emitted the
	// instruction, both in Unix seconds. A proposer may pass a later EmittedAt to be stricter.
	Now, EmittedAt uint64
	// BatchDeadlineSeconds is the account's batchDeadlineSeconds (getBtcParams).
	BatchDeadlineSeconds uint64
}

// CheckFillRule judges a first attempt's payment batch by the fill rule:
//
//	paymentCount <= MaxPaymentsPerInstruction
//	AND (  paymentCount == MaxPaymentsPerInstruction                   // full: the channel's cap
//	    OR leanVSize + PaymentGroupVSize + PerInputVSize(k, n) > TrucMaxVSize   // full: TRUC's cap
//	    OR (  to == queueEnd                                           // takes the queue to its end
//	       AND now − emittedAt >= batchDeadlineSeconds ) )             // and the deadline passed
//
// It returns the branch satisfied, or FillNone with ErrTooManyPayments, ErrNotFull or
// ErrDeadlineNotReached, wrapped with the numbers, or with an error for an invalid (k, n). The wait
// is compared with the deadline rather than the deadline added to EmittedAt, so no value of either
// can wrap. A reissue is not judged by it: its payments are fixed by the channel.
func CheckFillRule(f FillFacts) (FillBranch, error) {
	if f.PaymentCount > MaxPaymentsPerInstruction {
		return FillNone, fmt.Errorf("%w: %d payments, at most %d", ErrTooManyPayments, f.PaymentCount, MaxPaymentsPerInstruction)
	}
	if f.PaymentCount == MaxPaymentsPerInstruction {
		return FillFull, nil
	}
	perInput, err := PerInputVSize(f.K, f.N)
	if err != nil {
		return FillNone, err
	}
	if f.LeanVSize+PaymentGroupVSize+perInput > TrucMaxVSize {
		return FillFull, nil
	}
	if f.To != f.QueueEnd {
		return FillNone, fmt.Errorf("%w: %d vB lean leaves room for another payment, and the batch stops at %d while the queue runs to %d",
			ErrNotFull, f.LeanVSize, f.To, f.QueueEnd)
	}
	if f.Now < f.EmittedAt || f.Now-f.EmittedAt < f.BatchDeadlineSeconds {
		return FillNone, fmt.Errorf("%w: the instruction has waited %ds of the %ds deadline",
			ErrDeadlineNotReached, f.Now-min(f.Now, f.EmittedAt), f.BatchDeadlineSeconds)
	}
	return FillDeadline, nil
}
