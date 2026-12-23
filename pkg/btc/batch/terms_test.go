package batch_test

import (
	"bytes"
	"math/big"
	"testing"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/batch"
)

const termsDustFee = uint16(3000)

// termsAddr returns a regtest P2WPKH address from seed, and its script.
func termsAddr(tb testing.TB, seed byte) (string, []byte) {
	tb.Helper()
	a, err := btcutil.NewAddressWitnessPubKeyHash(bytes.Repeat([]byte{seed}, 20), &chaincfg.RegressionNetParams)
	require.NoError(tb, err)
	script, ok := batch.RecipientScript(a.EncodeAddress(), &chaincfg.RegressionNetParams)
	require.True(tb, ok)
	return a.EncodeAddress(), script
}

func TestCheckTerms(t *testing.T) {
	addrA, scriptA := termsAddr(t, 0xA1)
	addrB, scriptB := termsAddr(t, 0xB2)
	addrChange, change := termsAddr(t, 0xCC)
	_, scriptOther := termsAddr(t, 0x0E)
	dust := batch.DustThreshold(scriptA, termsDustFee)
	refA, refB := [32]byte{1}, [32]byte{2}
	pay := func(script []byte, v int64) batch.Output { return batch.Output{PkScript: script, Value: v} }

	payments := func() []batch.QueuedPayment {
		return []batch.QueuedPayment{
			{ID: 7, Recipient: addrA, AmountSat: 10_000, Reference: refA},
			{ID: 8, Recipient: addrB, AmountSat: 20_000, Reference: refB},
		}
	}
	groups := func() []batch.Group {
		return []batch.Group{
			{Reference: refA[:], Outputs: []batch.Output{pay(scriptA, 10_000)}},
			{Reference: refB[:], Outputs: []batch.Output{pay(scriptB, 15_000), pay(scriptB, 5_000)}},
		}
	}

	cases := []struct {
		name       string
		edit       func([]batch.Group, []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment)
		maxOutputs uint32
		paid       uint64
		group      int // the refused group, -1 for a refusal of the whole batch
		ok         bool
	}{
		{name: "matches", maxOutputs: 2, paid: 30_000, ok: true},
		{name: "a group per payment", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			return g[:1], p
		}, maxOutputs: 2, group: -1},
		{name: "too many outputs", maxOutputs: 1, group: 1},
		{name: "an outsider in the group", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[0].Outputs = append(g[0].Outputs, pay(scriptOther, 1_000))
			return g, p
		}, maxOutputs: 2, group: 0},
		{name: "a dust output", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[1].Outputs = []batch.Output{pay(scriptB, 20_000-dust+1), pay(scriptB, dust-1)}
			return g, p
		}, maxOutputs: 2, group: 1},
		{name: "wrong amount", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[0].Outputs[0].Value = 9_999
			return g, p
		}, maxOutputs: 2, group: 0},
		{name: "wrong reference", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[0].Reference = refB[:]
			return g, p
		}, maxOutputs: 2, group: 0},
		{name: "nullified and unpaid", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[0].Outputs, p[0].Nullified = nil, true
			return g, p
		}, maxOutputs: 2, paid: 20_000, ok: true},
		{name: "nullified but paid", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			p[0].Nullified = true
			return g, p
		}, maxOutputs: 2, group: 0},
		{name: "deliverable but unpaid", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[0].Outputs = nil
			return g, p
		}, maxOutputs: 2, group: 0},
		{name: "an output of exactly dust", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[1].Outputs = []batch.Output{pay(scriptB, 20_000-dust), pay(scriptB, dust)}
			return g, p
		}, maxOutputs: 2, paid: 30_000, ok: true},
		{name: "exactly dust and unpaid", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[0].Outputs, p[0].AmountSat = nil, dust
			return g, p
		}, maxOutputs: 2, group: 0},
		{name: "sub-dust and unpaid pays nothing out", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[0].Outputs, p[0].AmountSat = nil, dust-1
			return g, p
		}, maxOutputs: 2, paid: 20_000, ok: true},
		{name: "nullified with an outsider's output", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[0].Outputs, p[0].Nullified = []batch.Output{pay(scriptOther, 1_000)}, true
			return g, p
		}, maxOutputs: 2, group: 0},
		{name: "nullified with the wrong reference", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[0].Outputs, g[0].Reference, p[0].Nullified = nil, refB[:], true
			return g, p
		}, maxOutputs: 2, group: 0},
		{name: "nullified, recipient does not decode", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[0].Outputs, p[0].Recipient, p[0].Nullified = nil, "not-an-address", true
			return g, p
		}, maxOutputs: 2, paid: 20_000, ok: true},
		{name: "nullified, recipient is the change address", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[0].Outputs, p[0].Recipient, p[0].Nullified = nil, addrChange, true
			return g, p
		}, maxOutputs: 2, paid: 20_000, ok: true},
		{name: "recipient does not decode", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[0].Outputs, p[0].Recipient = nil, "not-an-address"
			return g, p
		}, maxOutputs: 2, group: 0},
		{name: "recipient is the change address", edit: func(g []batch.Group, p []batch.QueuedPayment) ([]batch.Group, []batch.QueuedPayment) {
			g[0].Outputs, p[0].Recipient = nil, addrChange
			return g, p
		}, maxOutputs: 2, group: 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g, p := groups(), payments()
			if c.edit != nil {
				g, p = c.edit(g, p)
			}
			paid, err := batch.CheckTerms(g, p, change, &chaincfg.RegressionNetParams, termsDustFee, c.maxOutputs)
			if c.ok {
				require.NoError(t, err)
				assert.Equal(t, c.paid, paid)
				return
			}
			require.ErrorIs(t, err, batch.ErrTerms)
			var te *batch.TermsError
			if c.group < 0 {
				assert.NotErrorAs(t, err, &te)
				return
			}
			require.ErrorAs(t, err, &te)
			assert.Equal(t, c.group, te.Group)
			assert.Equal(t, p[c.group].ID, te.PaymentID)
			assert.Equal(t, p[c.group].Recipient, te.Recipient)
		})
	}
}

// TestQueuedAmountSat: a nil amount is 0, a negative amount and one above the supply, int64 or not, are Unpayable,
// and the supply itself is kept.
func TestQueuedAmountSat(t *testing.T) {
	huge, _ := new(big.Int).SetString("100000000000000000000", 10)
	for _, c := range []struct {
		in   *big.Int
		want int64
	}{
		{nil, 0},
		{big.NewInt(-5), batch.Unpayable},
		{big.NewInt(12_345), 12_345},
		{big.NewInt(btcutil.MaxSatoshi), btcutil.MaxSatoshi},
		{big.NewInt(btcutil.MaxSatoshi + 1), batch.Unpayable},
		{huge, batch.Unpayable},
	} {
		require.Equal(t, c.want, batch.QueuedAmountSat(c.in), "%v", c.in)
	}
}
