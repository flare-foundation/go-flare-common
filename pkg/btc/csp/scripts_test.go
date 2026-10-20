package csp_test

import (
	"testing"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// A plain input's script and keys are the wallet's k-of-n at the input's
// coordinates.
func TestInputScripts(t *testing.T) {
	e := sample()
	params, err := e.KeyParams()
	require.NoError(t, err)
	accountXpubs, err := account.DeriveXpubs(e.XpubStrings(), e.AccountIndex, params)
	require.NoError(t, err)

	ins, err := e.InputScripts()
	require.NoError(t, err)
	require.Len(t, ins, len(e.Inputs))
	for i, in := range e.Inputs {
		_, script, inputKeys, err := account.Derive(accountXpubs, int(e.Threshold), account.Chain(in.Chain), in.Index, params)
		require.NoError(t, err)
		assert.Equal(t, script, ins[i].WitnessScript, "input %d", i)
		assert.Equal(t, inputKeys, ins[i].SignerKeys, "input %d", i)
	}
}

// An escrow input's script is the escrow's, the script escrow.ForWallet builds
// from the parent keys, and its keys are the k-of-n at the timeout
// coordinates.
func TestInputScriptsOfAnEscrowInput(t *testing.T) {
	e := sample()
	counterparty, err := btcec.NewPrivateKey()
	require.NoError(t, err)
	e.Escrow = escrow.Terms{
		PreimageHash:       escrow.PreimageHash([32]byte{0x01}),
		CounterpartyPubKey: counterparty.PubKey().SerializeCompressed(),
		ExpiresAt:          1_800_000_000,
	}
	e.Inputs[1].Chain, e.Inputs[1].Index, e.Inputs[1].IsEscrow = uint8(escrow.TimeoutChain), escrow.TimeoutIndex, true
	params, err := e.KeyParams()
	require.NoError(t, err)

	want, _, err := escrow.ForWallet(e.XpubStrings(), e.AccountIndex, int(e.Threshold), e.Escrow, params)
	require.NoError(t, err)
	accountXpubs, err := account.DeriveXpubs(e.XpubStrings(), e.AccountIndex, params)
	require.NoError(t, err)
	_, _, timeoutKeys, err := account.Derive(accountXpubs, int(e.Threshold), escrow.TimeoutChain, escrow.TimeoutIndex, params)
	require.NoError(t, err)

	ins, err := e.InputScripts()
	require.NoError(t, err)
	assert.Equal(t, want, ins[1].WitnessScript)
	assert.Equal(t, timeoutKeys, ins[1].SignerKeys)
}

// SigHashes is the BIP-143 digest of each input over the scripts InputScripts
// derives and the values the envelope carries.
func TestSigHashes(t *testing.T) {
	e := sample()
	got, err := e.SigHashes()
	require.NoError(t, err)
	require.Len(t, got, len(e.Inputs))
	assert.NotEqual(t, got[0], got[1], "each input signs its own digest")

	tx, err := e.Tx()
	require.NoError(t, err)
	ins, err := e.InputScripts()
	require.NoError(t, err)
	h := utils.NewWitnessSigHasher(tx)
	for i, in := range e.Inputs {
		want, err := h.SigHash(i, ins[i].WitnessScript, in.ValueSat)
		require.NoError(t, err)
		assert.Equal(t, want, got[i], "input %d", i)
	}
}
