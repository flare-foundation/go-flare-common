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

// envelopeOf is an envelope carrying tx.
func envelopeOf(t *testing.T, tx *wire.MsgTx) csp.Envelope {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, tx.SerializeNoWitness(&buf))
	return csp.Envelope{RawUnsignedTx: buf.Bytes()}
}

// batch builds a transaction in the batch grammar: the three fixed outputs,
// then `groups` payment groups of `perGroup` value outputs each, then change.
func batch(t *testing.T, groups, perGroup int, change bool) csp.Envelope {
	t.Helper()
	tx := wire.NewMsgTx(3)
	tx.AddTxIn(wire.NewTxIn(&wire.OutPoint{}, nil, nil))
	tx.AddTxOut(wire.NewTxOut(10_000, []byte{0x00, 0x20})) // anchor
	tx.AddTxOut(wire.NewTxOut(330, []byte{0x51, 0x02}))    // P2A
	tx.AddTxOut(wire.NewTxOut(0, []byte{0x6a, 0x0c}))      // nonce OP_RETURN
	for range groups {
		tx.AddTxOut(wire.NewTxOut(0, []byte{0x6a, 0x20})) // reference OP_RETURN opens the group
		for range perGroup {
			tx.AddTxOut(wire.NewTxOut(1000, []byte{0x00, 0x14}))
		}
	}
	if change {
		tx.AddTxOut(wire.NewTxOut(5000, []byte{0x00, 0x20}))
	}
	e := envelopeOf(t, tx)
	e.PaymentCount = uint32(groups)
	return e
}

// paying is an envelope whose transaction pays outputs of the given values.
func paying(t *testing.T, values ...int64) csp.Envelope {
	t.Helper()
	tx := wire.NewMsgTx(3)
	tx.AddTxIn(wire.NewTxIn(&wire.OutPoint{}, nil, nil))
	for _, v := range values {
		tx.AddTxOut(wire.NewTxOut(v, []byte{0x00, 0x14}))
	}
	return envelopeOf(t, tx)
}

func TestPaymentGroupsCountsGroupsNotOutputs(t *testing.T) {
	// A group may pay several outputs; the payment is the GROUP, so the number
	// of outputs per group must not inflate the count.
	for _, perGroup := range []int{1, 3} {
		got, err := csp.PaymentGroups(batch(t, 4, perGroup, true))
		require.NoError(t, err)
		assert.Equal(t, uint32(4), got, "%d outputs per group", perGroup)
	}
}

func TestPaymentGroupsIgnoresChange(t *testing.T) {
	with, err := csp.PaymentGroups(batch(t, 2, 1, true))
	require.NoError(t, err)
	without, err := csp.PaymentGroups(batch(t, 2, 1, false))
	require.NoError(t, err)
	assert.Equal(t, uint32(2), with)
	assert.Equal(t, with, without)
}

func TestPaymentGroupsRejectsATruncatedBatch(t *testing.T) {
	// Fewer than the three fixed outputs is not a batch at all, and returning
	// zero would read as "an empty batch" rather than as malformed.
	tx := wire.NewMsgTx(3)
	tx.AddTxOut(wire.NewTxOut(10_000, []byte{0x00, 0x20}))
	_, err := csp.PaymentGroups(envelopeOf(t, tx))
	assert.ErrorContains(t, err, "fewer than the three")
}

func TestOutputSum(t *testing.T) {
	got, err := csp.OutputSum(paying(t, 1_000, 2_500, 0))
	require.NoError(t, err)
	assert.Equal(t, uint64(3_500), got)

	got, err = csp.OutputSum(paying(t, btcutil.MaxSatoshi-1, 1))
	require.NoError(t, err)
	assert.Equal(t, uint64(btcutil.MaxSatoshi), got, "the whole money supply is a valid total")
}

// No output, and no total, may exceed the money supply: a sum that wrapped
// uint64 would read as a small total, and so as a large fee.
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
		_, err := csp.OutputSum(paying(t, tc.values...))
		assert.ErrorContains(t, err, tc.want, tc.name)
	}

	_, err := csp.OutputSum(csp.Envelope{RawUnsignedTx: []byte{0x03}})
	assert.ErrorContains(t, err, "decoding unsigned transaction")
}

func TestInputSum(t *testing.T) {
	assert.Equal(t, uint64(3_500), csp.InputSum(csp.Envelope{Inputs: []csp.Input{{ValueSat: 1_000}, {ValueSat: 2_500}}}))
	assert.Zero(t, csp.InputSum(csp.Envelope{}))
}
