package csp_test

import (
	"math"
	"testing"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
)

func TestSweptNeedSaturates(t *testing.T) {
	assert.Equal(t, uint64(300), csp.SweptNeed(100, 200))
	assert.Equal(t, uint64(math.MaxUint64), csp.SweptNeed(math.MaxUint64-1, 2))
}

func TestSweptInputs(t *testing.T) {
	cases := []struct {
		name    string
		funding []uint64
		escrow  []uint64
		need    uint64
		want    int
	}{
		{"nothing needed sweeps everything", []uint64{5, 7}, nil, 0, 2},
		{"largest first", []uint64{10, 100, 50}, nil, 120, 1},
		{"exact cover", []uint64{60, 60, 1}, nil, 120, 1},
		{"not covered sweeps nothing", []uint64{10, 20}, nil, 1000, 0},
		{"escrow covers first", []uint64{100, 50}, []uint64{120}, 120, 2},
		{"escrow covers part", []uint64{100, 50}, []uint64{60}, 120, 1},
		{"escrow capped at the supply", []uint64{1}, []uint64{math.MaxUint64, math.MaxUint64}, math.MaxUint64, 0},
		{"a coin capped at the supply does not wrap", []uint64{math.MaxUint64 - 5, 10, 3}, []uint64{100}, 200, 2},
		{"coins capped at the supply cover only the supply", []uint64{math.MaxUint64, math.MaxUint64, 1}, nil, 2 * btcutil.MaxSatoshi, 1},
		{"an escrow above the supply covers only the supply", []uint64{1}, []uint64{math.MaxUint64}, btcutil.MaxSatoshi + 1, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, csp.SweptInputs(c.funding, c.escrow, c.need))
		})
	}
	// The values are not reordered in place.
	vals := []uint64{1, 3, 2}
	csp.SweptInputs(vals, nil, 1)
	assert.Equal(t, []uint64{1, 3, 2}, vals)
	assert.Equal(t, uint64(btcutil.MaxSatoshi), uint64(21_000_000*100_000_000))
}

func TestLeanVSize(t *testing.T) {
	per, err := csp.PerInputVSize(2, 3)
	require.NoError(t, err)
	assert.Equal(t, csp.InputWeight(2, 3)/4, per)

	lean, err := csp.LeanVSize(5000, 2, 3, 2, 3)
	require.NoError(t, err)
	assert.Equal(t, 5000-2*per-2*csp.ChangeOutputVSize, lean)

	lean, err = csp.LeanVSize(5000, 0, 0, 2, 3)
	require.NoError(t, err)
	assert.Equal(t, int64(5000), lean, "no change output counts as none extra")

	_, err = csp.LeanVSize(5000, 0, 1, 3, 2)
	require.Error(t, err)
}

func TestCheckFillRule(t *testing.T) {
	next, err := csp.NextPaymentVSize(2, 3)
	require.NoError(t, err)
	require.Equal(t, int64(86+105), next, "a P2TR payment and an input of 104.75 vB, rounded up")
	fullAt := csp.TrucMaxVSize - next + 1 // the smallest lean size judged full
	base := csp.FillFacts{
		PaymentCount: 10, LeanVSize: 1000, K: 2, N: 3,
		To: 15, QueueEnd: 20, Now: 1_000, EmittedAt: 900, BatchDeadlineSeconds: 60,
	}
	cases := []struct {
		name   string
		edit   func(*csp.FillFacts)
		branch csp.FillBranch
		err    error
	}{
		{"thin and stops early", func(*csp.FillFacts) {}, csp.FillNone, csp.ErrNotFull},
		{"full by size", func(f *csp.FillFacts) { f.LeanVSize = fullAt }, csp.FillFull, nil},
		{"one vbyte short of full", func(f *csp.FillFacts) { f.LeanVSize = fullAt - 1 }, csp.FillNone, csp.ErrNotFull},
		{"ten escrow inputs weigh 190 vB more", func(f *csp.FillFacts) { f.LeanVSize, f.EscrowInputs = fullAt-190, 10 }, csp.FillFull, nil},
		{"one vbyte short of full with ten escrow inputs", func(f *csp.FillFacts) {
			f.LeanVSize, f.EscrowInputs = fullAt-191, 10
		}, csp.FillNone, csp.ErrNotFull},
		{"full by the channel's cap", func(f *csp.FillFacts) { f.PaymentCount = csp.MaxPaymentsPerInstruction }, csp.FillFull, nil},
		{"over the channel's cap", func(f *csp.FillFacts) {
			f.PaymentCount, f.LeanVSize = csp.MaxPaymentsPerInstruction+1, fullAt
		}, csp.FillNone, csp.ErrTooManyPayments},
		{"to the end, deadline passed", func(f *csp.FillFacts) { f.QueueEnd = f.To }, csp.FillDeadline, nil},
		{"to the end, deadline exactly", func(f *csp.FillFacts) { f.QueueEnd, f.Now = f.To, 960 }, csp.FillDeadline, nil},
		{"to the end, a second early", func(f *csp.FillFacts) { f.QueueEnd, f.Now = f.To, 959 }, csp.FillNone, csp.ErrDeadlineNotReached},
		{"to the end, emitted in the future", func(f *csp.FillFacts) { f.QueueEnd, f.EmittedAt = f.To, 2_000 }, csp.FillNone, csp.ErrDeadlineNotReached},
		{"to the end, zero deadline", func(f *csp.FillFacts) { f.QueueEnd, f.Now, f.BatchDeadlineSeconds = f.To, 900, 0 }, csp.FillDeadline, nil},
		{"the largest deadline never passes", func(f *csp.FillFacts) {
			f.QueueEnd, f.Now, f.EmittedAt, f.BatchDeadlineSeconds = f.To, math.MaxUint64, math.MaxUint64-10, math.MaxUint64
		}, csp.FillNone, csp.ErrDeadlineNotReached},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := base
			c.edit(&f)
			branch, err := csp.CheckFillRule(f)
			assert.Equal(t, c.branch, branch)
			if c.err == nil {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, c.err)
			}
		})
	}

	for name, edit := range map[string]func(*csp.FillFacts){
		"no signer set":                         func(f *csp.FillFacts) { f.K, f.N = 0, 0 },
		"no signer set at the channel's cap":    func(f *csp.FillFacts) { f.K, f.N, f.PaymentCount = 0, 0, csp.MaxPaymentsPerInstruction },
		"negative escrow inputs":                func(f *csp.FillFacts) { f.EscrowInputs = -1 },
		"escrow inputs of an oversized key set": func(f *csp.FillFacts) { f.K, f.N, f.EscrowInputs = 2, 21, 1 },
	} {
		bad := base
		edit(&bad)
		branch, err := csp.CheckFillRule(bad)
		require.Error(t, err, name)
		assert.Equal(t, csp.FillNone, branch, name)
	}
}

// TestFillRuleLeavesNoGap: whatever payable output type comes next, a batch the rule calls not full
// has room for its group and one more input at their exact weight.
func TestFillRuleLeavesNoGap(t *testing.T) {
	for _, kn := range [][2]int{{1, 1}, {2, 3}, {3, 5}, {5, 7}} {
		k, n := kn[0], kn[1]
		next, err := csp.NextPaymentVSize(k, n)
		require.NoError(t, err)
		notFull := csp.TrucMaxVSize - next               // the largest lean size judged not full
		for _, script := range []int64{22, 23, 25, 34} { // P2WPKH, P2SH, P2PKH, P2WSH and P2TR
			weight := notFull*4 + (43+8+1+script)*4 + csp.InputWeight(k, n)
			assert.LessOrEqual(t, weight, csp.TrucMaxVSize*4, "%d-of-%d, a %d-byte script", k, n, script)
		}
	}
}
