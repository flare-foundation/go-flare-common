package csp_test

import (
	"bytes"
	"math"
	"testing"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/wire"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/batch"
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

// batchEnvelope returns an envelope with PaymentCount groups whose transaction follows the batch
// grammar: the three fixed outputs, then groups payment groups of perGroup value outputs each, then
// a change output if change is set.
func batchEnvelope(t *testing.T, groups, perGroup int, change bool) csp.Envelope {
	t.Helper()
	tx := wire.NewMsgTx(3)
	tx.AddTxIn(wire.NewTxIn(&wire.OutPoint{}, nil, nil))
	tx.AddTxOut(wire.NewTxOut(10_000, []byte{0x00, 0x20})) // anchor
	tx.AddTxOut(wire.NewTxOut(batch.P2AValue(batch.MinDustRelayFeeSatPerKvB), batch.P2AScript()))
	tx.AddTxOut(wire.NewTxOut(0, batch.NonceScript(42)))
	for g := range groups {
		tx.AddTxOut(wire.NewTxOut(0, batch.ReferenceScript([32]byte{byte(g + 1)}))) // opens the group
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

// TestPaymentGroupsCountsGroupsNotOutputs checks that PaymentGroups counts payment groups, whatever
// the number of value outputs in each.
func TestPaymentGroupsCountsGroupsNotOutputs(t *testing.T) {
	for _, perGroup := range []int{1, 3} {
		got, err := batchEnvelope(t, 4, perGroup, true).PaymentGroups(csp.KindPayment)
		require.NoError(t, err)
		assert.Equal(t, uint32(4), got, "%d outputs per group", perGroup)
	}
}

// TestPaymentGroupsIgnoresChange checks that a change output does not affect PaymentGroups.
func TestPaymentGroupsIgnoresChange(t *testing.T) {
	with, err := batchEnvelope(t, 2, 1, true).PaymentGroups(csp.KindPayment)
	require.NoError(t, err)
	without, err := batchEnvelope(t, 2, 1, false).PaymentGroups(csp.KindPayment)
	require.NoError(t, err)
	assert.Equal(t, uint32(2), with)
	assert.Equal(t, with, without)
}

// TestPaymentGroupsRejectsATruncatedBatch checks that PaymentGroups returns batch.ErrTooFewOutputs,
// not a count of zero, for fewer than the three fixed outputs.
func TestPaymentGroupsRejectsATruncatedBatch(t *testing.T) {
	tx := wire.NewMsgTx(3)
	tx.AddTxOut(wire.NewTxOut(10_000, []byte{0x00, 0x20}))
	_, err := envelopeOf(t, tx).PaymentGroups(csp.KindPayment)
	assert.ErrorIs(t, err, batch.ErrTooFewOutputs)
}

// TestPaymentGroupsRefusesAMalformedBatch checks that PaymentGroups refuses an OP_RETURN that is
// not one minimal push and a value output before the first group.
func TestPaymentGroupsRefusesAMalformedBatch(t *testing.T) {
	split := wire.NewMsgTx(3)
	split.AddTxOut(wire.NewTxOut(10_000, []byte{0x00, 0x20}))
	split.AddTxOut(wire.NewTxOut(batch.P2AValue(batch.MinDustRelayFeeSatPerKvB), batch.P2AScript()))
	split.AddTxOut(wire.NewTxOut(0, batch.NonceScript(42)))
	split.AddTxOut(wire.NewTxOut(0, []byte{0x6a, 0x01, 0xaa, 0x01, 0xbb})) // two pushes
	_, err := envelopeOf(t, split).PaymentGroups(csp.KindPayment)
	assert.ErrorIs(t, err, batch.ErrOpReturnNotCanonical)

	early := wire.NewMsgTx(3)
	early.AddTxOut(wire.NewTxOut(10_000, []byte{0x00, 0x20}))
	early.AddTxOut(wire.NewTxOut(batch.P2AValue(batch.MinDustRelayFeeSatPerKvB), batch.P2AScript()))
	early.AddTxOut(wire.NewTxOut(0, batch.NonceScript(42)))
	early.AddTxOut(wire.NewTxOut(1000, []byte{0x00, 0x14}))
	_, err = envelopeOf(t, early).PaymentGroups(csp.KindPayment)
	assert.ErrorIs(t, err, batch.ErrValueBeforeGroup)
}

// TestPaymentGroupsSetsAsideANonPaymentsOwnOutputs checks that for every kind but a payment the
// outputs right after the fixed prefix (change, or an escrow and change) are set aside and void
// groups after them are counted. A payment's value before its first group is refused.
func TestPaymentGroupsSetsAsideANonPaymentsOwnOutputs(t *testing.T) {
	prefixed := func(outs ...*wire.TxOut) *wire.MsgTx {
		tx := wire.NewMsgTx(3)
		tx.AddTxIn(wire.NewTxIn(&wire.OutPoint{}, nil, nil))
		tx.AddTxOut(wire.NewTxOut(10_000, []byte{0x00, 0x20}))
		tx.AddTxOut(wire.NewTxOut(batch.P2AValue(batch.MinDustRelayFeeSatPerKvB), batch.P2AScript()))
		tx.AddTxOut(wire.NewTxOut(0, batch.NonceScript(42)))
		for _, o := range outs {
			tx.AddTxOut(o)
		}
		return tx
	}
	change := wire.NewTxOut(5_000, []byte{0x00, 0x20})
	escrowOut := wire.NewTxOut(2_000, []byte{0x00, 0x20, 0xee})
	void := wire.NewTxOut(0, batch.ReferenceScript([32]byte{0x01}))

	cases := []struct {
		name string
		kind uint8
		tx   *wire.MsgTx
		want uint32
	}{
		{"a consolidation", csp.KindConsolidation, prefixed(change), 0},
		{"an escrow create", csp.KindEscrowCreate, prefixed(escrowOut, change), 0},
		{"a consolidation carrying a void", csp.KindConsolidation, prefixed(void, change), 1},
		{"the anchor grammar alone", csp.KindConsolidation, prefixed(), 0},
	}
	for _, c := range cases {
		got, err := envelopeOf(t, c.tx).PaymentGroups(c.kind)
		require.NoError(t, err, c.name)
		assert.Equal(t, c.want, got, c.name)
	}

	_, err := envelopeOf(t, prefixed(change)).PaymentGroups(csp.KindPayment)
	assert.ErrorIs(t, err, batch.ErrValueBeforeGroup, "a payment's value before its first group")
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
