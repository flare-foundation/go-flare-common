package account

import (
	"testing"

	"github.com/btcsuite/btcd/chaincfg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestWalletKeysCoinType checks that, on mainnet and regtest, WalletKeysCoinType returns the
// network's coin type for wallet-level keys that ValidateSigners accepts on that network.
func TestWalletKeysCoinType(t *testing.T) {
	for _, params := range []*chaincfg.Params{&chaincfg.MainNetParams, &chaincfg.RegressionNetParams} {
		want, err := CoinTypeFor(params)
		require.NoError(t, err)
		keys := generateTestParents(t, params, 3)
		require.NoError(t, ValidateSigners(keys, 2, params), params.Name)
		got, err := WalletKeysCoinType(keys)
		require.NoError(t, err, params.Name)
		assert.Equal(t, want, got, params.Name)
	}
}

// TestWalletKeysCoinTypeRefusals checks each refusal of WalletKeysCoinType by the reason in its
// error, so a case cannot pass by failing another check first.
func TestWalletKeysCoinTypeRefusals(t *testing.T) {
	regtest := generateTestParents(t, &chaincfg.RegressionNetParams, 2)
	mainnet := generateTestParents(t, &chaincfg.MainNetParams, 1)
	for name, c := range map[string]struct {
		keys   [][]byte
		reason string
	}{
		"no keys":                    {nil, "no keys"},
		"keys disagree on the coin":  {[][]byte{regtest[0], mainnet[0]}, "disagree on the coin"},
		"an account-level key":       {generateTestXpubs(t, &chaincfg.RegressionNetParams, 1), "at depth 3"},
		"not a serialized key":       {[][]byte{regtest[0][:SerializedXpubLen-1]}, "parsing"},
		"refusal names its position": {[][]byte{regtest[0], regtest[1][:10]}, "key 1"},
	} {
		_, err := WalletKeysCoinType(c.keys)
		assert.ErrorContains(t, err, c.reason, name)
	}
}
