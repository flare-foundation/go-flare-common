package account

import (
	"testing"

	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// TestKeySetEqualsTheDeriveStack checks that the key-set path returns byte-identical results to
// the serialize-and-reparse stack it replaces: Xpubs to DeriveAccountXpubs, Keys to DeriveKeys and
// Script to DeriveScript, across accounts, chains and leaf indices on both coin types.
func TestKeySetEqualsTheDeriveStack(t *testing.T) {
	for _, params := range []*chaincfg.Params{&chaincfg.RegressionNetParams, &chaincfg.MainNetParams} {
		parents := generateTestParents(t, params, 3)
		wallet, err := NewWalletKeySet(parents, 2, params)
		require.NoError(t, err)

		for _, accountIndex := range []uint32{0, 1, 7} {
			acct, err := wallet.Account(accountIndex)
			require.NoError(t, err)
			xpubs, err := acct.Xpubs()
			require.NoError(t, err)
			oldXpubs, err := DeriveAccountXpubs(parents, accountIndex, params)
			require.NoError(t, err)
			require.Equal(t, oldXpubs, xpubs, "%s account %d", params.Name, accountIndex)

			for _, chain := range []Chain{External, Internal} {
				for _, leaf := range []uint32{0, 1, 500} {
					keys, err := acct.Keys(chain, leaf)
					require.NoError(t, err)
					oldKeys, err := DeriveKeys(oldXpubs, chain, leaf, params)
					require.NoError(t, err)
					require.Equal(t, oldKeys, keys, "%s account %d chain %d leaf %d", params.Name, accountIndex, chain, leaf)

					script, scriptKeys, err := acct.Script(chain, leaf)
					require.NoError(t, err)
					oldScript, oldScriptKeys, err := DeriveScript(oldXpubs, 2, chain, leaf, params)
					require.NoError(t, err)
					require.Equal(t, oldScript, script)
					require.Equal(t, oldScriptKeys, scriptKeys)
				}
			}
		}
	}
}

// TestKeySetKnownAnswerAddress pins the key-set path to the same mainnet P2WSH address the derive
// stack's known-answer test pins, so the two never drift apart silently.
func TestKeySetKnownAnswerAddress(t *testing.T) {
	params := &chaincfg.MainNetParams
	wallet, err := NewWalletKeySet(generateTestParents(t, params, 3), 2, params)
	require.NoError(t, err)
	acct, err := wallet.Account(0)
	require.NoError(t, err)
	script, _, err := acct.Script(External, 0)
	require.NoError(t, err)
	addr, err := utils.P2WSHAddress(script, params)
	require.NoError(t, err)
	assert.Equal(t, "bc1qfpg88srvztmwc90ysgpsky4fdam76rr3sa79wd5hr48780d3jn9skmjtdh", addr.EncodeAddress())
}

// TestKeySetRefusals covers the refusals the set adds over ValidateSigners' (which
// TestValidate* already exercise through the delegating wrapper): a hardened account index and an
// unknown chain.
func TestKeySetRefusals(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	wallet, err := NewWalletKeySet(generateTestParents(t, params, 3), 2, params)
	require.NoError(t, err)

	_, err = wallet.Account(hdkeychain.HardenedKeyStart)
	require.ErrorContains(t, err, "hardened range")

	acct, err := wallet.Account(0)
	require.NoError(t, err)
	_, err = acct.Keys(Chain(2), 0)
	require.ErrorContains(t, err, "not the external")
	_, _, err = acct.Script(Chain(2), 0)
	require.ErrorContains(t, err, "not the external")
}

// TestKeySetThreshold checks that both sets carry the constructor's threshold.
func TestKeySetThreshold(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	wallet, err := NewWalletKeySet(generateTestParents(t, params, 3), 2, params)
	require.NoError(t, err)
	acct, err := wallet.Account(0)
	require.NoError(t, err)
	assert.Equal(t, 2, wallet.Threshold())
	assert.Equal(t, 2, acct.Threshold())
}
