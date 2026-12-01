package csp_test

import (
	"bytes"
	"math"
	"testing"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/wire"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
)

// envelopeOf returns an envelope whose RawUnsignedTx is tx's non-witness serialization and whose
// other fields are zero.
func envelopeOf(t *testing.T, tx *wire.MsgTx) csp.Envelope {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, tx.SerializeNoWitness(&buf))
	return csp.Envelope{RawUnsignedTx: buf.Bytes()}
}

// paying returns an envelope whose one-input transaction pays outputs of the given values.
func paying(t *testing.T, values ...int64) csp.Envelope {
	t.Helper()
	tx := wire.NewMsgTx(3)
	tx.AddTxIn(wire.NewTxIn(&wire.OutPoint{}, nil, nil))
	for _, v := range values {
		tx.AddTxOut(wire.NewTxOut(v, []byte{0x00, 0x14}))
	}
	return envelopeOf(t, tx)
}

// TestOutputSum checks that OutputSum totals the outputs, up to exactly the money supply.
func TestOutputSum(t *testing.T) {
	got, err := paying(t, 1_000, 2_500, 0).OutputSum()
	require.NoError(t, err)
	assert.Equal(t, uint64(3_500), got)

	got, err = paying(t, btcutil.MaxSatoshi-1, 1).OutputSum()
	require.NoError(t, err)
	assert.Equal(t, uint64(btcutil.MaxSatoshi), got, "the whole money supply is a valid total")
}

// TestOutputSumRefusesValuesOutsideTheSupply checks that OutputSum refuses a negative output, an
// output or a total above the money supply, including one that would wrap a uint64, and a
// transaction that does not parse.
func TestOutputSumRefusesValuesOutsideTheSupply(t *testing.T) {
	cases := []struct {
		name   string
		values []int64
		want   string
	}{
		{"a negative output", []int64{1_000, -1}, "output 1 has value -1"},
		{"an output above the supply", []int64{btcutil.MaxSatoshi + 1}, "output 0 has value"},
		{"a total above the supply", []int64{btcutil.MaxSatoshi, 1}, "outputs up to 1 total more than"},
		{"a total that wraps", []int64{math.MaxInt64, math.MaxInt64, 1_002}, "output 0 has value"},
	}
	for _, tc := range cases {
		_, err := paying(t, tc.values...).OutputSum()
		assert.ErrorContains(t, err, tc.want, tc.name)
	}

	_, err := csp.Envelope{RawUnsignedTx: []byte{0x03}}.OutputSum()
	assert.ErrorContains(t, err, "decoding unsigned transaction")
}

// TestInputSum checks that InputSum totals the inputs' values and is zero without inputs.
func TestInputSum(t *testing.T) {
	assert.Equal(t, uint64(3_500), csp.Envelope{Inputs: []csp.Input{{ValueSat: 1_000}, {ValueSat: 2_500}}}.InputSum())
	assert.Zero(t, csp.Envelope{}.InputSum())
}

// TestOutpointsAreTheTransactions checks that Outpoints returns the transaction's outpoints in input
// order, and Tx's error for a transaction that does not parse.
func TestOutpointsAreTheTransactions(t *testing.T) {
	e := sample()
	got, err := e.Outpoints()
	require.NoError(t, err)
	assert.Equal(t, []wire.OutPoint{prevOut(0), prevOut(1)}, got)

	e.RawUnsignedTx = []byte{0x03}
	_, err = e.Outpoints()
	assert.ErrorContains(t, err, "decoding unsigned transaction")
}
