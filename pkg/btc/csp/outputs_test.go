package csp_test

import (
	"bytes"
	"testing"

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
