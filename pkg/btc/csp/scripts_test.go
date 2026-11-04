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

// TestInputScripts checks that each plain input's witness script and signer keys are the wallet's
// k-of-n derived at the input's chain and index.
func TestInputScripts(t *testing.T) {
	e := sample()
	params, err := e.KeyParams()
	require.NoError(t, err)
	accountXpubs, err := account.DeriveAccountXpubs(e.PublicKeys, e.AccountIndex, params)
	require.NoError(t, err)

	ins, err := e.InputScripts()
	require.NoError(t, err)
	require.Len(t, ins, len(e.Inputs))
	for i, in := range e.Inputs {
		script, inputKeys, err := account.DeriveScript(accountXpubs, int(e.Threshold), account.Chain(in.Chain), in.Index, params)
		require.NoError(t, err)
		assert.Equal(t, script, ins[i].WitnessScript, "input %d", i)
		assert.Equal(t, inputKeys, ins[i].SignerKeys, "input %d", i)
	}
}

// TestInputScriptsOfAnEscrowInput checks that an escrow input's witness script is the one
// escrow.ForWallet builds and its signer keys are the wallet's keys at the timeout coordinates.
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

	want, err := escrow.ForWallet(e.PublicKeys, e.AccountIndex, int(e.Threshold), e.Escrow, params)
	require.NoError(t, err)
	accountXpubs, err := account.DeriveAccountXpubs(e.PublicKeys, e.AccountIndex, params)
	require.NoError(t, err)
	timeoutKeys, err := account.DeriveKeys(accountXpubs, escrow.TimeoutChain, escrow.TimeoutIndex, params)
	require.NoError(t, err)

	ins, err := e.InputScripts()
	require.NoError(t, err)
	assert.Equal(t, want, ins[1].WitnessScript)
	assert.Equal(t, timeoutKeys, ins[1].SignerKeys)
}

// TestSigHashes checks that SigHashes returns each input's BIP-143 digest over the script
// InputScripts derives and the value the envelope carries.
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
