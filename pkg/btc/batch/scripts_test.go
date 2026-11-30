package batch

import (
	"encoding/binary"
	"testing"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// nonceScript builds the nonce OP_RETURN with txscript.NullDataScript, independently of
// NonceScript.
func nonceScript(t *testing.T, nonce uint64) []byte {
	t.Helper()
	payload := make([]byte, 0, noncePayloadLen)
	payload = append(payload, flrPrefix...)
	payload = binary.BigEndian.AppendUint64(payload, nonce)
	s, err := txscript.NullDataScript(payload)
	require.NoError(t, err)
	return s
}

// TestScriptBuilders checks that P2AScript is BIP-433's pay-to-anchor script, that NonceScript and
// ReferenceScript build the NullDataScript forms, and that ParsePayment reads a batch built with
// them.
func TestScriptBuilders(t *testing.T) {
	require.Equal(t, []byte{0x51, 0x02, 0x4e, 0x73}, P2AScript(), "BIP-433's pay-to-anchor")
	require.Equal(t, nonceScript(t, 42), NonceScript(42))

	ref := [32]byte{0xaa, 0xbb}
	require.Equal(t, opReturn(t, ref[:]), ReferenceScript(ref))

	outs := []Output{
		out(pkScript(0x01), 1000),
		out(P2AScript(), FeeBumpValue(MinDustRelayFeeSatPerKvB)),
		out(NonceScript(42), 0),
		out(ReferenceScript(ref), 0),
		out(pkScript(0xAA), 1000),
	}
	b, err := ParsePayment(outs, nil)
	require.NoError(t, err)
	require.Equal(t, uint64(42), b.Nonce)
	require.Len(t, b.Groups, 1)
	require.Equal(t, ref[:], b.Groups[0].Reference)
}

// TestFeeBumpValueDerivation checks that FeeBumpValue is the P2A dust threshold plus
// FeeBumpMarginSat at any rate, and 330 sat (240 dust and a 90-sat margin) at
// MinDustRelayFeeSatPerKvB.
func TestFeeBumpValueDerivation(t *testing.T) {
	// At any rate the value is dust + margin, and therefore strictly above dust.
	for _, rate := range []uint16{MinDustRelayFeeSatPerKvB, 4000, 5000, 10000} {
		dust := DustThreshold(P2AScript(), rate)
		assert.Equal(t, dust+FeeBumpMarginSat, FeeBumpValue(rate), "FeeBumpValue at rate %d should be dust + margin", rate)
		assert.Greater(t, FeeBumpValue(rate), dust, "FeeBumpValue at rate %d must stay above dust", rate)
	}

	// The documented rationale at the default (minimum) rate: P2A dust is 240 sat, the margin is
	// 90, and the derived value is 330. A change here is a signal to re-examine the chosen values
	// against the spec.
	assert.Equal(t, int64(240), DustThreshold(P2AScript(), MinDustRelayFeeSatPerKvB), "P2A dust at the default rate should be 240 sat")
	assert.Equal(t, int64(90), int64(FeeBumpMarginSat), "the fee-bump margin should be 90 sat")
	assert.EqualValues(t, 330, FeeBumpValue(MinDustRelayFeeSatPerKvB), "the fee-bump value at the default rate should be 330 sat")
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
