package batch

import (
	"math"
	"testing"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/stretchr/testify/require"
)

func TestMatchSuccess(t *testing.T) {
	recip := pkScript(0xAA)
	g := Group{Reference: refA, Outputs: []Output{out(recip, 1000)}}
	st, recv, err := Match(g, Expected{Reference: refA, Recipient: recip, Amount: 1000})
	require.NoError(t, err)
	require.Equal(t, StatusSuccess, st)
	require.Equal(t, int64(1000), recv)
}

func TestMatchSuccessMultiValue(t *testing.T) {
	recip := pkScript(0xAA)
	g := Group{Reference: refA, Outputs: []Output{out(recip, 700), out(recip, 300)}}
	st, recv, err := Match(g, Expected{Reference: refA, Recipient: recip, Amount: 1000})
	require.NoError(t, err)
	require.Equal(t, StatusSuccess, st)
	require.Equal(t, int64(1000), recv)
}

func TestMatchSuccessIgnoresTrailingChange(t *testing.T) {
	recip := pkScript(0xAA)
	change := pkScript(0xFF)
	// Last group: recipient output + trailing change (different script) — change ignored.
	g := Group{Reference: refA, Outputs: []Output{out(recip, 1000), out(change, 250)}}
	st, recv, err := Match(g, Expected{Reference: refA, Recipient: recip, Amount: 1000})
	require.NoError(t, err)
	require.Equal(t, StatusSuccess, st)
	require.Equal(t, int64(1000), recv)
}

func TestMatchUndeliverableNoOutputs(t *testing.T) {
	g := Group{Reference: refA} // K=0
	st, recv, err := Match(g, Expected{Reference: refA, Recipient: pkScript(0xAA), Amount: 1000})
	require.NoError(t, err)
	require.Equal(t, StatusUndeliverable, st)
	require.Equal(t, int64(0), recv)
}

func TestMatchUndeliverableOnlyChange(t *testing.T) {
	// K=0 last group followed by change: no output pays the recipient -> undeliverable.
	g := Group{Reference: refA, Outputs: []Output{out(pkScript(0xFF), 250)}}
	st, _, err := Match(g, Expected{Reference: refA, Recipient: pkScript(0xAA), Amount: 1000})
	require.NoError(t, err)
	require.Equal(t, StatusUndeliverable, st)
}

func TestMatchReferenceMismatch(t *testing.T) {
	recip := pkScript(0xAA)
	g := Group{Reference: refB, Outputs: []Output{out(recip, 1000)}}
	_, _, err := Match(g, Expected{Reference: refA, Recipient: recip, Amount: 1000})
	require.ErrorIs(t, err, ErrReferenceMismatch)
}

func TestMatchAmountMismatch(t *testing.T) {
	recip := pkScript(0xAA)
	g := Group{Reference: refA, Outputs: []Output{out(recip, 999)}}
	_, _, err := Match(g, Expected{Reference: refA, Recipient: recip, Amount: 1000})
	require.ErrorIs(t, err, ErrAmountMismatch)
}

// TestMatchEmptyRecipientIsUndeliverable: an empty recipient script names no
// recipient, so outputs with an empty script do not count as paying it.
func TestMatchEmptyRecipientIsUndeliverable(t *testing.T) {
	g := Group{Reference: refA, Outputs: []Output{out(nil, 5), out([]byte{}, 7)}}
	for _, recipient := range [][]byte{nil, {}} {
		st, recv, err := Match(g, Expected{Reference: refA, Recipient: recipient, Amount: 12})
		require.NoError(t, err)
		require.Equal(t, StatusUndeliverable, st)
		require.Zero(t, recv)
	}
}

// A value no confirmed transaction can carry is an error, never a status: a
// negative output could otherwise cancel a real one, and summing unchecked
// values could wrap an int64 into a "success".
func TestMatchRefusesValuesOutOfRange(t *testing.T) {
	recip := pkScript(0xAA)
	change := pkScript(0xFF)
	for name, outputs := range map[string][]Output{
		"negative value to the recipient":     {out(recip, 1500), out(recip, -500)},
		"negative value on another script":    {out(recip, 1000), out(change, -1)},
		"value above the supply":              {out(recip, btcutil.MaxSatoshi+1)},
		"recipient sum above the supply":      {out(recip, btcutil.MaxSatoshi), out(recip, btcutil.MaxSatoshi)},
		"int64 min value (would wrap a sum)":  {out(recip, math.MinInt64)},
		"huge values whose sum wraps to 1000": {out(recip, math.MaxInt64), out(recip, math.MinInt64+1001)},
	} {
		st, recv, err := Match(Group{Reference: refA, Outputs: outputs},
			Expected{Reference: refA, Recipient: recip, Amount: 1000})
		require.ErrorIs(t, err, ErrValueOutOfRange, name)
		require.Equal(t, StatusNotFound, st, name)
		require.Zero(t, recv, name)
	}

	// An empty recipient must not short-circuit the vetting: a group with an
	// impossible value gets the error, not Undeliverable.
	for _, recipient := range [][]byte{nil, {}} {
		st, recv, err := Match(
			Group{Reference: refA, Outputs: []Output{out(change, -5)}},
			Expected{Reference: refA, Recipient: recipient, Amount: 1000})
		require.ErrorIs(t, err, ErrValueOutOfRange)
		require.Equal(t, StatusNotFound, st)
		require.Zero(t, recv)
	}

	// The supply itself is still a valid amount.
	st, recv, err := Match(
		Group{Reference: refA, Outputs: []Output{out(recip, btcutil.MaxSatoshi)}},
		Expected{Reference: refA, Recipient: recip, Amount: btcutil.MaxSatoshi})
	require.NoError(t, err)
	require.Equal(t, StatusSuccess, st)
	require.Equal(t, int64(btcutil.MaxSatoshi), recv)
}
