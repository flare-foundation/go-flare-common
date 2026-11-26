package batch

import (
	"math"
	"testing"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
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
	// A last group holding the payment and the change.
	g := Group{Reference: refA, Outputs: []Output{out(recip, 1000), out(change, 250)}}
	st, recv, err := Match(g, Expected{Reference: refA, Recipient: recip, Amount: 1000})
	require.NoError(t, err)
	require.Equal(t, StatusSuccess, st)
	require.Equal(t, int64(1000), recv)
}

func TestMatchUndeliverableNoOutputs(t *testing.T) {
	g := Group{Reference: refA} // no value output
	st, recv, err := Match(g, Expected{Reference: refA, Recipient: pkScript(0xAA), Amount: 1000})
	require.NoError(t, err)
	require.Equal(t, StatusUndeliverable, st)
	require.Equal(t, int64(0), recv)
}

func TestMatchUndeliverableOnlyChange(t *testing.T) {
	// A last group holding only the change and no payment.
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

// TestMatchEmptyRecipientIsUndeliverable checks that a nil or empty recipient gives
// StatusUndeliverable, even when outputs have an empty script.
func TestMatchEmptyRecipientIsUndeliverable(t *testing.T) {
	g := Group{Reference: refA, Outputs: []Output{out(nil, 5), out([]byte{}, 7)}}
	for _, recipient := range [][]byte{nil, {}} {
		st, recv, err := Match(g, Expected{Reference: refA, Recipient: recipient, Amount: 12})
		require.NoError(t, err)
		require.Equal(t, StatusUndeliverable, st)
		require.Zero(t, recv)
	}
}

// TestMatchRefusesValuesOutOfRange checks that an output value or recipient sum outside
// [0, btcutil.MaxSatoshi] gives ErrValueOutOfRange with StatusNotFound, also for an empty
// recipient, and that btcutil.MaxSatoshi itself is accepted.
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

	// An empty recipient does not skip the value check.
	for _, recipient := range [][]byte{nil, {}} {
		st, recv, err := Match(
			Group{Reference: refA, Outputs: []Output{out(change, -5)}},
			Expected{Reference: refA, Recipient: recipient, Amount: 1000})
		require.ErrorIs(t, err, ErrValueOutOfRange)
		require.Equal(t, StatusNotFound, st)
		require.Zero(t, recv)
	}

	// btcutil.MaxSatoshi itself is a valid amount.
	st, recv, err := Match(
		Group{Reference: refA, Outputs: []Output{out(recip, btcutil.MaxSatoshi)}},
		Expected{Reference: refA, Recipient: recip, Amount: btcutil.MaxSatoshi})
	require.NoError(t, err)
	require.Equal(t, StatusSuccess, st)
	require.Equal(t, int64(btcutil.MaxSatoshi), recv)
}

// TestRecipientScript checks that an address of the given network decodes to its scriptPubKey, and
// that a malformed address or one of another network, in Bech32 or Base58 form, is unpayable.
func TestRecipientScript(t *testing.T) {
	program := make([]byte, 20)
	for i := range program {
		program[i] = byte(i + 1)
	}
	p2wpkh := func(params *chaincfg.Params) string {
		t.Helper()
		a, err := btcutil.NewAddressWitnessPubKeyHash(program, params)
		require.NoError(t, err)
		return a.EncodeAddress()
	}
	p2pkh := func(params *chaincfg.Params) string {
		t.Helper()
		a, err := btcutil.NewAddressPubKeyHash(program, params)
		require.NoError(t, err)
		return a.EncodeAddress()
	}
	want, err := txscript.NewScriptBuilder().AddOp(txscript.OP_0).AddData(program).Script()
	require.NoError(t, err)

	for _, params := range []*chaincfg.Params{&chaincfg.MainNetParams, &chaincfg.TestNet3Params, &chaincfg.RegressionNetParams} {
		script, ok := RecipientScript(p2wpkh(params), params)
		require.True(t, ok, params.Name)
		require.Equal(t, want, script, params.Name)
		_, ok = RecipientScript(p2pkh(params), params)
		require.True(t, ok, params.Name)
	}

	for name, c := range map[string]struct {
		addr   string
		params *chaincfg.Params
	}{
		"mainnet Bech32 on testnet":  {p2wpkh(&chaincfg.MainNetParams), &chaincfg.TestNet3Params},
		"testnet Bech32 on mainnet":  {p2wpkh(&chaincfg.TestNet3Params), &chaincfg.MainNetParams},
		"testnet Bech32 on regtest":  {p2wpkh(&chaincfg.TestNet3Params), &chaincfg.RegressionNetParams},
		"mainnet Base58 on testnet":  {p2pkh(&chaincfg.MainNetParams), &chaincfg.TestNet3Params},
		"testnet Base58 on mainnet":  {p2pkh(&chaincfg.TestNet3Params), &chaincfg.MainNetParams},
		"malformed":                  {"not-an-address", &chaincfg.MainNetParams},
		"empty":                      {"", &chaincfg.MainNetParams},
		"Bech32 with a bad checksum": {p2wpkh(&chaincfg.MainNetParams)[:41] + "x", &chaincfg.MainNetParams},
	} {
		script, ok := RecipientScript(c.addr, c.params)
		require.False(t, ok, name)
		require.Nil(t, script, name)
	}
}
