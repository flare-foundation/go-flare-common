package feeref

import (
	"encoding/json"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// loadVectors returns the cases of the vector file testdata/name. The vector files are shared
// with other implementations of the fee reference.
func loadVectors[T any](t *testing.T, name string) []T {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	var f struct {
		Cases []T `json:"cases"`
	}
	require.NoError(t, json.Unmarshal(raw, &f))
	require.NotEmpty(t, f.Cases, "%s has no cases", name)
	return f.Cases
}

type vectorTx struct {
	Fee   json.Number `json:"fee"`
	Vsize uint64      `json:"vsize"`
}

func TestReferenceVectors(t *testing.T) {
	type vector struct {
		Name    string       `json:"name"`
		Floor   uint64       `json:"floor"`
		Blocks  [][]vectorTx `json:"blocks"`
		Medians []*uint64    `json:"medians"`
		R       uint64       `json:"r"`
	}
	for _, v := range loadVectors[vector](t, "reference.json") {
		t.Run(v.Name, func(t *testing.T) {
			require.Len(t, v.Medians, len(v.Blocks))
			blocks := make([]Block, len(v.Blocks))
			for i, txs := range v.Blocks {
				for _, tx := range txs {
					fee, err := utils.ParseBTCAmount(tx.Fee.String())
					require.NoError(t, err)
					blocks[i].Txs = append(blocks[i].Txs, TxSample{Fee: fee, Vsize: tx.Vsize})
				}
				m, ok, err := BlockMedian(blocks[i].Txs)
				require.NoError(t, err)
				if v.Medians[i] == nil {
					assert.False(t, ok, "block %d has a sample", i)
				} else {
					require.True(t, ok, "block %d has no sample", i)
					assert.Equal(t, *v.Medians[i], m, "block %d median", i)
				}
			}
			r, err := Reference(blocks, v.Floor)
			require.NoError(t, err)
			assert.Equal(t, v.R, r)
		})
	}
}

func TestFeeTermVectors(t *testing.T) {
	type vector struct {
		Name       string `json:"name"`
		Rate       uint64 `json:"rate"`
		R          uint64 `json:"r"`
		TargetBIPS uint16 `json:"targetBIPS"`
		Target     uint64 `json:"target"`
		FeeTerm    uint64 `json:"feeTerm"`
	}
	for _, v := range loadVectors[vector](t, "fee_term.json") {
		t.Run(v.Name, func(t *testing.T) {
			assert.Equal(t, v.Target, Target(v.R, v.TargetBIPS))
			assert.Equal(t, v.FeeTerm, FeeTerm(v.Rate, v.R, v.TargetBIPS))
		})
	}
}

func TestRangeVectors(t *testing.T) {
	type vector struct {
		Name     string `json:"name"`
		R        uint64 `json:"r"`
		MinBIPS  uint16 `json:"minBIPS"`
		MaxBIPS  uint16 `json:"maxBIPS"`
		Estimate uint64 `json:"estimate"`
		Ceiling  uint64 `json:"ceiling"`
		Bottom   uint64 `json:"bottom"`
		Top      uint64 `json:"top"`
	}
	for _, v := range loadVectors[vector](t, "range.json") {
		t.Run(v.Name, func(t *testing.T) {
			assert.Equal(t, v.Bottom, Bottom(v.R, v.MinBIPS))
			assert.Equal(t, v.Top, Top(v.R, v.MaxBIPS, v.Estimate, v.Ceiling))
			in := func(rate uint64) bool { return InRange(rate, v.R, v.MinBIPS, v.MaxBIPS, v.Estimate, v.Ceiling) }
			assert.True(t, in(v.Bottom), "bottom is in the range")
			assert.True(t, in(v.Top), "top is in the range")
			assert.False(t, in(v.Top+1), "above the top is out of the range")
			if v.Bottom > 0 {
				assert.False(t, in(v.Bottom-1), "below the bottom is out of the range")
			}
		})
	}
}

// TestRangeCeilingBelowBottom checks that a ceiling below the bottom empties the range: Top is the
// ceiling, under the bottom, and InRange refuses every rate.
func TestRangeCeilingBelowBottom(t *testing.T) {
	const r, minBIPS, maxBIPS, estimate, ceiling = 10000, 2500, 40000, 0, 2000
	assert.Equal(t, uint64(2500), Bottom(r, minBIPS))
	assert.Equal(t, uint64(ceiling), Top(r, maxBIPS, estimate, ceiling), "the ceiling is the top")
	for _, rate := range []uint64{0, 2000, 2500, 40000} {
		assert.False(t, InRange(rate, r, minBIPS, maxBIPS, estimate, ceiling), "rate %d", rate)
	}
}

func TestRateVectors(t *testing.T) {
	type vector struct {
		Fee   uint64 `json:"fee"`
		Vsize uint64 `json:"vsize"`
		Rate  uint64 `json:"rate"`
	}
	for _, v := range loadVectors[vector](t, "rate.json") {
		assert.Equal(t, v.Rate, Rate(v.Fee, v.Vsize), "fee %d vsize %d", v.Fee, v.Vsize)
	}
}

func TestBlockMedianRefusesZeroVsize(t *testing.T) {
	_, _, err := BlockMedian([]TxSample{{Fee: 1, Vsize: 0}})
	require.ErrorIs(t, err, ErrZeroVsize)
}

// TestBlockMedianRefusesVsizeOverMax checks that a sample above MaxTxVsize gives
// ErrVsizeTooLarge and that a sample of exactly MaxTxVsize is accepted.
func TestBlockMedianRefusesVsizeOverMax(t *testing.T) {
	_, _, err := BlockMedian([]TxSample{
		{Fee: 1, Vsize: 1 << 63},
		{Fee: 1000, Vsize: 1},
	})
	require.ErrorIs(t, err, ErrVsizeTooLarge)

	// A sample of exactly MaxTxVsize is valid.
	median, ok, err := BlockMedian([]TxSample{{Fee: 1000, Vsize: MaxTxVsize}})
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, Rate(1000, MaxTxVsize), median)
}

// TestBlockMedianIgnoresInputOrder checks that the median does not depend on the order of the
// samples.
func TestBlockMedianIgnoresInputOrder(t *testing.T) {
	txs := []TxSample{
		{Fee: 300, Vsize: 100},
		{Fee: 2000, Vsize: 1000},
		{Fee: 1000, Vsize: 100},
		{Fee: 200, Vsize: 100},
	}
	want, _, err := BlockMedian(txs)
	require.NoError(t, err)
	for i := range txs {
		rotated := append(append([]TxSample{}, txs[i:]...), txs[:i]...)
		got, _, err := BlockMedian(rotated)
		require.NoError(t, err)
		assert.Equal(t, want, got)
	}
}

func TestReferenceDoesNotReorderItsInput(t *testing.T) {
	medians := []uint64{3, 1, 2}
	reference(medians, 0)
	assert.Equal(t, []uint64{3, 1, 2}, medians)
}

func TestMulDiv(t *testing.T) {
	assert.Equal(t, uint64(6), mulDiv(4, 3, 2))
	assert.Equal(t, uint64(1)<<62, mulDiv(1<<63, 4, 8), "a product past 64 bits whose quotient fits")
	assert.Equal(t, uint64(math.MaxUint64), mulDiv(math.MaxUint64, 2, 1), "saturates")
	assert.Equal(t, uint64(math.MaxUint64), mulDiv(math.MaxUint64, math.MaxUint64, math.MaxUint64))
}
