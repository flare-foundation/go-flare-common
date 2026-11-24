// Package feeref computes the fee reference rate R of a CSP proposal over the window of Bitcoin
// blocks ending at its reference block, and the acceptable fee-rate range and score fee term
// derived from R. LoadWindow and LoadReference read the window from a bitcoind client.
//
// R is the lower median of the window's per-block vsize-weighted median rates (BlockMedian),
// raised to a floor (Reference). All arithmetic is on integers with floor division, and rates
// are in satoshis per 1000 virtual bytes (sat/kvB). A result that does not fit in a uint64
// saturates at math.MaxUint64.
package feeref

import (
	"cmp"
	"errors"
	"math"
	"math/bits"
	"slices"
)

// BIPS is the denominator of every basis-point parameter.
const BIPS = 10000

// MaxFeeTerm is the largest fee term: the term of a zero rate and the cap on any other. The
// score packs the term into 32 bits.
const MaxFeeTerm = math.MaxUint32

// TxSample is one non-coinbase transaction of a block.
type TxSample struct {
	Fee   uint64 // satoshis
	Vsize uint64 // virtual bytes
}

// Block is one block of the window: its hash, height and non-coinbase transactions.
type Block struct {
	Hash   [32]byte // internal byte order
	Height uint32
	Txs    []TxSample
}

// MaxTxVsize is the largest virtual size a transaction can have: the 4,000,000-weight consensus
// block limit divided by the witness scale factor.
const MaxTxVsize = 1_000_000

// The bounds within which the contract admits a source's fee parameters
// (BtcParams.setSourceParams). They live here once, so every holder of the governed values — an
// admission check, the proposer, LoadWindow — bounds them identically, and TestContractConstants
// pins each to the contracts' own constant.
const (
	// MaxFeeReferenceWindowBlocks bounds feeReferenceWindowBlocks, the window R is measured over:
	// the contracts' MAX_FEE_REFERENCE_BLOCKS.
	MaxFeeReferenceWindowBlocks = 144
	// MaxBlockReferenceAgeBlocks bounds blockReferenceMaxAgeBlocks, how far a leader's reference
	// block may trail a rival's before the rival supersedes it: MAX_BLOCK_REFERENCE_AGE_BLOCKS.
	MaxBlockReferenceAgeBlocks = 144
	// MaxFeeEstimateTargetBlocks bounds feeEstimateTargetBlocks, the target of the verifier's own
	// node fee estimate (Top): MAX_FEE_ESTIMATE_TARGET_BLOCKS.
	MaxFeeEstimateTargetBlocks = 1008
)

// ErrZeroVsize is returned for a transaction sample with zero vsize.
var ErrZeroVsize = errors.New("transaction with zero vsize")

// ErrVsizeTooLarge is returned for a transaction sample with vsize above MaxTxVsize.
var ErrVsizeTooLarge = errors.New("transaction vsize exceeds the consensus maximum")

// ErrVsizeSumOverflow is returned when the samples' total vsize does not fit in a uint64.
var ErrVsizeSumOverflow = errors.New("total vsize overflows")

// Rate returns the fee rate floor(fee × 1000 / vsize) in sat/kvB, by which both block samples
// and a proposal's fee are measured. A zero vsize gives 0.
func Rate(fee, vsize uint64) uint64 {
	if vsize == 0 {
		return 0
	}
	return mulDiv(fee, 1000, vsize)
}

// BlockMedian returns the vsize-weighted median rate of a block's non-coinbase transactions:
// with the transactions ordered by Rate, the rate of the first at which twice the cumulative
// vsize reaches the total vsize. The result does not depend on the order of txs, and ok is false
// when txs is empty. A sample with zero vsize gives ErrZeroVsize, one above MaxTxVsize gives
// ErrVsizeTooLarge, and a total vsize that overflows gives ErrVsizeSumOverflow.
func BlockMedian(txs []TxSample) (median uint64, ok bool, err error) {
	if len(txs) == 0 {
		return 0, false, nil
	}
	type rated struct {
		rate  uint64
		vsize uint64
	}
	rs := make([]rated, len(txs))
	var total uint64
	for i, tx := range txs {
		if tx.Vsize == 0 {
			return 0, false, ErrZeroVsize
		}
		if tx.Vsize > MaxTxVsize {
			return 0, false, ErrVsizeTooLarge
		}
		rs[i] = rated{Rate(tx.Fee, tx.Vsize), tx.Vsize}
		if total > math.MaxUint64-tx.Vsize {
			return 0, false, ErrVsizeSumOverflow
		}
		total += tx.Vsize
	}
	slices.SortFunc(rs, func(a, b rated) int { return cmp.Compare(a.rate, b.rate) })
	var covered uint64
	for _, r := range rs {
		covered += r.vsize
		// 2×covered ≥ total, without a doubling that could overflow.
		if covered >= total-covered {
			return r.rate, true, nil
		}
	}
	// Unreachable: the last transaction brings covered to total.
	return rs[len(rs)-1].rate, true, nil
}

// reference returns the lower median of medians raised to floor, or floor when medians is empty.
// It does not modify medians.
func reference(medians []uint64, floor uint64) uint64 {
	if len(medians) == 0 {
		return floor
	}
	s := slices.Clone(medians)
	slices.Sort(s)
	return max(s[(len(s)-1)/2], floor)
}

// Reference returns R over a window of blocks: the lower median of the BlockMedian values of the
// blocks that have one, raised to floor, or floor when no block has one. It returns the first
// BlockMedian error.
func Reference(blocks []Block, floor uint64) (uint64, error) {
	medians := make([]uint64, 0, len(blocks))
	for _, b := range blocks {
		m, ok, err := BlockMedian(b.Txs)
		if err != nil {
			return 0, err
		}
		if ok {
			medians = append(medians, m)
		}
	}
	return reference(medians, floor), nil
}

// Bottom returns the lowest acceptable fee rate, R × minBIPS / 10000.
func Bottom(r uint64, minBIPS uint16) uint64 {
	return mulDiv(r, uint64(minBIPS), BIPS)
}

// Top returns the highest acceptable fee rate: R × maxBIPS / 10000, or estimate × maxBIPS / 10000
// when that is higher. estimate is the verifier's own node fee estimate, or 0 for none; it can
// only widen the range.
func Top(r uint64, maxBIPS uint16, estimate uint64) uint64 {
	return max(mulDiv(r, uint64(maxBIPS), BIPS), mulDiv(estimate, uint64(maxBIPS), BIPS))
}

// InRange reports whether rate lies in [Bottom(r, minBIPS), Top(r, maxBIPS, estimate)].
func InRange(rate, r uint64, minBIPS, maxBIPS uint16, estimate uint64) bool {
	return Bottom(r, minBIPS) <= rate && rate <= Top(r, maxBIPS, estimate)
}

// Target returns the rate the score aims at, R × targetBIPS / 10000, at least 1.
func Target(r uint64, targetBIPS uint16) uint64 {
	return max(1, mulDiv(r, uint64(targetBIPS), BIPS))
}

// FeeTerm returns the score's fee term: max(rate, T) × 10000 / min(rate, T) for the target
// T = Target(r, targetBIPS), capped at MaxFeeTerm. It is 10000 on target, over- and under-paying
// by the same factor give the same term, and a zero rate gives MaxFeeTerm. Lower is better; the
// score packs MaxFeeTerm − FeeTerm.
func FeeTerm(rate, r uint64, targetBIPS uint16) uint64 {
	if rate == 0 {
		return MaxFeeTerm
	}
	t := Target(r, targetBIPS)
	var dist uint64
	if rate >= t {
		dist = mulDiv(rate, BIPS, t)
	} else {
		dist = mulDiv(t, BIPS, rate)
	}
	return min(dist, MaxFeeTerm)
}

// mulDiv returns floor(a × b / d) over the full 128-bit product, saturating at math.MaxUint64
// when the quotient does not fit. d must be positive.
func mulDiv(a, b, d uint64) uint64 {
	hi, lo := bits.Mul64(a, b)
	if hi >= d {
		return math.MaxUint64
	}
	q, _ := bits.Div64(hi, lo, d)
	return q
}
