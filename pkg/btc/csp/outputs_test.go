package csp_test

import (
	"bytes"
	"testing"

	"github.com/btcsuite/btcd/wire"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/batch"
	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
)

var (
	testAnchorScript = bytes.Repeat([]byte{0xa0}, 34)
	testChangeScript = bytes.Repeat([]byte{0xc0}, 34)
)

// withPrefix returns the batch prefix for testAnchorScript and nonce, followed by more.
func withPrefix(nonce uint64, more ...batch.Output) []batch.Output {
	return append([]batch.Output{
		{PkScript: testAnchorScript, Value: account.MinAnchorValueSat},
		{PkScript: batch.P2AScript(), Value: batch.P2AValue(batch.MinDustRelayFeeSatPerKvB)},
		{PkScript: batch.NonceScript(nonce), Value: 0},
	}, more...)
}

// TestCheckPrefix checks that CheckPrefix accepts the batch prefix, a fee-bump output below
// P2AValue(rate) included, and refuses each way of breaking it with ErrPrefix and, where the batch
// package refused the outputs, its error.
func TestCheckPrefix(t *testing.T) {
	require.NoError(t, csp.CheckPrefix(withPrefix(7), testAnchorScript, 7, batch.MinDustRelayFeeSatPerKvB))
	lowFeeBump := withPrefix(7)
	lowFeeBump[1].Value = 0
	require.NoError(t, csp.CheckPrefix(lowFeeBump, testAnchorScript, 7, batch.MinDustRelayFeeSatPerKvB))

	for name, c := range map[string]struct {
		edit   func([]batch.Output) []batch.Output
		anchor []byte
		want   error
	}{
		"fewer than three outputs": {edit: func(o []batch.Output) []batch.Output { return o[:2] }, want: batch.ErrTooFewOutputs},
		"another anchor script":    {edit: func(o []batch.Output) []batch.Output { o[0].PkScript = testChangeScript; return o }},
		"more than the anchor value": {edit: func(o []batch.Output) []batch.Output {
			o[0].Value = account.MinAnchorValueSat + 1
			return o
		}},
		"less than the anchor value": {edit: func(o []batch.Output) []batch.Output {
			o[0].Value = account.MinAnchorValueSat - 1
			return o
		}},
		"no fee-bump output":     {edit: func(o []batch.Output) []batch.Output { o[1].PkScript = testChangeScript; return o }, want: batch.ErrFeeBumpOutput},
		"no nonce OP_RETURN":     {edit: func(o []batch.Output) []batch.Output { o[2].PkScript = testChangeScript; return o }, want: batch.ErrNonceOpReturn},
		"another nonce":          {edit: func(o []batch.Output) []batch.Output { o[2].PkScript = batch.NonceScript(8); return o }},
		"an empty anchor script": {edit: func(o []batch.Output) []batch.Output { return o }, anchor: []byte{}},
	} {
		anchor := testAnchorScript
		if c.anchor != nil {
			anchor = c.anchor
		}
		err := csp.CheckPrefix(c.edit(withPrefix(7)), anchor, 7, batch.MinDustRelayFeeSatPerKvB)
		require.ErrorIs(t, err, csp.ErrPrefix, name)
		if c.want != nil {
			require.ErrorIs(t, err, c.want, name)
		}
	}
}

// TestCheckConsolidation checks that CheckConsolidation accepts a transaction paying only change,
// fewer outputs than inputs, and refuses declared payments, any other output after the prefix,
// no change output, and as many change outputs as inputs.
func TestCheckConsolidation(t *testing.T) {
	env := sample() // two inputs
	env.PaymentCount = 0
	change := batch.Output{PkScript: testChangeScript, Value: 1_000}
	require.NoError(t, csp.CheckConsolidation(env, withPrefix(7, change), testChangeScript))

	payments := env
	payments.PaymentCount = 1
	for name, c := range map[string]struct {
		env     csp.Envelope
		outputs []batch.Output
		change  []byte
		want    string
	}{
		"declared payments": {payments, withPrefix(7, change), testChangeScript, "pays nobody"},
		"an outsider":       {env, withPrefix(7, batch.Output{PkScript: testAnchorScript, Value: 1_000}), testChangeScript, "not this wallet's change address"},
		"a payment group": {env, withPrefix(7, batch.Output{PkScript: batch.ReferenceScript([32]byte{1})}, change), testChangeScript,
			"not this wallet's change address"},
		"no change output":       {env, withPrefix(7), testChangeScript, "creates no output for the wallet"},
		"as many outputs as ins": {env, withPrefix(7, change, change), testChangeScript, "2 inputs into 2 outputs"},
		"fewer than three":       {env, withPrefix(7)[:2], testChangeScript, batch.ErrTooFewOutputs.Error()},
		"no change script":       {env, withPrefix(7, change), nil, "no change script"},
	} {
		err := csp.CheckConsolidation(c.env, c.outputs, c.change)
		require.ErrorIs(t, err, csp.ErrNotConsolidation, name)
		require.ErrorContains(t, err, c.want, name)
	}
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
