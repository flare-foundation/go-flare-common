// Package feeref computes the fee reference rate R of a CSP proposal and the
// fee judgements made against it.
//
// A proposal names a recent Bitcoin block (the fee reference block, by height
// and hash). Every party reads the W blocks ending at that block and computes
// the same R from them, so the score's fee term and the bottom of the
// acceptable fee-rate range are functions of data every verifier agrees on.
// The top of the range may also follow the verifier's own node estimate (Top),
// which can only widen the range, never narrow it. The proposer computes R to
// fill the envelope, the FDC2 verifier recomputes it and refuses a proposal
// that disagrees, and both score a fee with FeeTerm — so the arithmetic lives
// here, once.
//
// Everything is integer arithmetic with floor division, and rates are in
// satoshis per 1000 virtual bytes (sat/kvB). A product that would not fit in a
// uint64 saturates at math.MaxUint64 rather than wrapping.
//
// # R
//
// Per block, over its non-coinbase transactions: each transaction's rate is
// floor(fee × 1000 / vsize); the transactions are ordered by (rate, txid) and
// the block's median is the rate of the first transaction at which twice the
// cumulative vsize reaches the block's total vsize — the vsize-weighted median.
// A block with no non-coinbase transaction has no sample.
//
// Over the window: R is the lower median of the block medians of the blocks
// that have a sample, raised to the governed floor; with no sample at all, R is
// the floor.
package feeref

import (
	"errors"
	"math"
	"math/bits"
	"slices"
	"strings"
)

// BIPS is the denominator of every basis-point parameter.
const BIPS = 10000

// MaxFeeTerm is the fee term of a proposal paying nothing, and the cap on any
// other: the score packs the term into 32 bits.
const MaxFeeTerm = math.MaxUint32

// TxSample is one non-coinbase transaction of a block.
type TxSample struct {
	// Txid in display order (as the RPC returns it), lowercase hex. It orders
	// transactions of equal rate, which makes the ordering total.
	Txid  string
	Fee   uint64 // satoshis
	Vsize uint64 // virtual bytes
}

// Block is one block of the window: its non-coinbase transactions.
type Block struct {
	Hash   [32]byte // internal byte order
	Height uint32
	Txs    []TxSample
}

// ErrZeroVsize is returned for a transaction sample with no size; no real
// transaction has one, and it has no rate.
var ErrZeroVsize = errors.New("transaction with zero vsize")

// Rate is floor(fee × 1000 / vsize) in sat/kvB — the rate a block sample is
// measured by and a proposal's fee is judged by. vsize must be positive; a zero
// vsize gives 0.
func Rate(fee, vsize uint64) uint64 {
	if vsize == 0 {
		return 0
	}
	return MulDiv(fee, 1000, vsize)
}

// BlockMedian is the vsize-weighted median rate of a block's non-coinbase
// transactions. ok is false when the block has no sample.
func BlockMedian(txs []TxSample) (median uint64, ok bool, err error) {
	if len(txs) == 0 {
		return 0, false, nil
	}
	type rated struct {
		rate  uint64
		txid  string
		vsize uint64
	}
	rs := make([]rated, len(txs))
	var total uint64
	for i, tx := range txs {
		if tx.Vsize == 0 {
			return 0, false, ErrZeroVsize
		}
		rs[i] = rated{Rate(tx.Fee, tx.Vsize), strings.ToLower(tx.Txid), tx.Vsize}
		total += tx.Vsize
	}
	slices.SortFunc(rs, func(a, b rated) int {
		if a.rate != b.rate {
			if a.rate < b.rate {
				return -1
			}
			return 1
		}
		return strings.Compare(a.txid, b.txid)
	})
	var cum uint64
	for _, r := range rs {
		cum += r.vsize
		if 2*cum >= total {
			return r.rate, true, nil
		}
	}
	// Unreachable: the last transaction brings cum to total.
	return rs[len(rs)-1].rate, true, nil
}

// Reference is R from the block medians of the window's blocks that have a
// sample: their lower median, at least floor. With no median it is floor.
func Reference(medians []uint64, floor uint64) uint64 {
	if len(medians) == 0 {
		return floor
	}
	s := slices.Clone(medians)
	slices.Sort(s)
	return max(s[(len(s)-1)/2], floor)
}

// ReferenceOf is R over a window of blocks.
func ReferenceOf(blocks []Block, floor uint64) (uint64, error) {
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
	return Reference(medians, floor), nil
}

// Bottom is the lowest acceptable rate: R × minBIPS / 10000.
func Bottom(r uint64, minBIPS uint16) uint64 {
	return MulDiv(r, uint64(minBIPS), BIPS)
}

// Top is the highest acceptable rate: R × maxBIPS / 10000, or the same
// multiple of the verifier's own node estimate when it has one and it is
// higher. The estimate can only widen the range, never narrow it.
func Top(r uint64, maxBIPS uint16, estimate *uint64) uint64 {
	top := MulDiv(r, uint64(maxBIPS), BIPS)
	if estimate != nil {
		top = max(top, MulDiv(*estimate, uint64(maxBIPS), BIPS))
	}
	return top
}

// InRange reports whether rate lies in [Bottom, Top].
func InRange(rate, r uint64, minBIPS, maxBIPS uint16, estimate *uint64) bool {
	return Bottom(r, minBIPS) <= rate && rate <= Top(r, maxBIPS, estimate)
}

// Target is the rate the score aims at: R × targetBIPS / 10000, at least 1.
func Target(r uint64, targetBIPS uint16) uint64 {
	return max(1, MulDiv(r, uint64(targetBIPS), BIPS))
}

// FeeTerm is the score's fee term: the ratio of rate to the target T (or of T
// to rate), in basis points, capped at MaxFeeTerm. Exactly on target it is
// 10000; over- and under-paying by the same factor cost the same, and a rate
// of zero gets MaxFeeTerm. Lower is better — the score packs
// MaxFeeTerm − FeeTerm.
func FeeTerm(rate, r uint64, targetBIPS uint16) uint64 {
	if rate == 0 {
		return MaxFeeTerm
	}
	t := Target(r, targetBIPS)
	var dist uint64
	if rate >= t {
		dist = MulDiv(rate, BIPS, t)
	} else {
		dist = MulDiv(t, BIPS, rate)
	}
	return min(dist, MaxFeeTerm)
}

// MulDiv is floor(a × b / d) over the full 128-bit product, saturating at
// math.MaxUint64 when the quotient does not fit. d must be positive.
func MulDiv(a, b, d uint64) uint64 {
	hi, lo := bits.Mul64(a, b)
	if hi >= d {
		return math.MaxUint64
	}
	q, _ := bits.Div64(hi, lo, d)
	return q
}
