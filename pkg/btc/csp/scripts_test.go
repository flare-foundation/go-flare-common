package csp_test

import (
	"testing"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// accountKeys returns the key set of e's signers at e's account index.
func accountKeys(t *testing.T, e csp.Envelope) *account.AccountKeySet {
	t.Helper()
	params, err := e.KeyParams()
	require.NoError(t, err)
	wallet, err := account.NewWalletKeySet(e.PublicKeys, e.Threshold, params)
	require.NoError(t, err)
	acct, err := wallet.AccountKeySet(e.AccountIndex)
	require.NoError(t, err)
	return acct
}

// TestInputScripts checks that each plain input's witness script and signer keys are the wallet's
// k-of-n derived at the input's chain and index.
func TestInputScripts(t *testing.T) {
	e := sample()
	acct := accountKeys(t, e)

	ins, err := e.InputScripts()
	require.NoError(t, err)
	require.Len(t, ins, len(e.Inputs))
	for i, in := range e.Inputs {
		script, inputKeys, err := acct.Script(account.Chain(in.Chain), in.Index)
		require.NoError(t, err)
		assert.Equal(t, script, ins[i].WitnessScript, "input %d", i)
		assert.Equal(t, inputKeys, ins[i].SignerKeys, "input %d", i)
	}
}

// TestInputScriptsOfEscrowInputs checks that each escrow input's witness script is the one
// escrow.ForWallet builds from its own SpentEscrows entry, in input order, and that its signer keys
// are the wallet's keys at (escrow.TimeoutChain, escrow.TimeoutIndex).
func TestInputScriptsOfEscrowInputs(t *testing.T) {
	e := sample()
	terms := make([]escrow.Terms, 2)
	for j := range terms {
		counterparty, err := btcec.NewPrivateKey()
		require.NoError(t, err)
		terms[j] = escrow.Terms{
			PreimageHash: escrow.PreimageHash([32]byte{byte(j + 1)}),
			Counterparty: btcutil.Hash160(counterparty.PubKey().SerializeCompressed()),
			ExpiresAt:    1_800_000_000 + uint64(j),
		}
	}
	e.SpentEscrows = terms
	e.Inputs[1].Chain, e.Inputs[1].Index, e.Inputs[1].EscrowCreatePosition = uint8(escrow.TimeoutChain), escrow.TimeoutIndex, 3
	e.Inputs = append(e.Inputs, csp.Input{ValueSat: 2_000,
		Chain: uint8(escrow.TimeoutChain), Index: escrow.TimeoutIndex, EscrowCreatePosition: 4})
	e.RawUnsignedTx = unsignedTx(len(e.Inputs))
	require.NoError(t, e.Validate())
	params, err := e.KeyParams()
	require.NoError(t, err)
	timeoutKeys, err := accountKeys(t, e).Keys(escrow.TimeoutChain, escrow.TimeoutIndex)
	require.NoError(t, err)

	ins, err := e.InputScripts()
	require.NoError(t, err)
	for j, i := range []int{1, 2} {
		want, err := escrow.ForWallet(e.PublicKeys, e.AccountIndex, int(e.Threshold), terms[j], params)
		require.NoError(t, err)
		assert.Equal(t, want, ins[i].WitnessScript, "input %d", i)
		assert.Equal(t, timeoutKeys, ins[i].SignerKeys, "input %d", i)
	}
	assert.NotEqual(t, ins[1].WitnessScript, ins[2].WitnessScript)

	// An escrow input without its terms has no script.
	e.SpentEscrows = terms[:1]
	_, err = e.InputScripts()
	assert.ErrorContains(t, err, "input 2 spends an escrow but the envelope carries 1 spent escrow terms")
}

// TestSigHashes checks that SigHashes returns each input's BIP-143 digest over the script
// InputScripts derives and the value the envelope carries, and refuses a missing transaction and
// counts that disagree.
func TestSigHashes(t *testing.T) {
	e := sample()
	tx, err := e.Tx()
	require.NoError(t, err)
	ins, err := e.InputScripts()
	require.NoError(t, err)
	got, err := csp.SigHashes(tx, ins, e.Inputs)
	require.NoError(t, err)
	require.Len(t, got, len(e.Inputs))
	assert.NotEqual(t, got[0], got[1], "each input signs its own digest")

	h := utils.NewWitnessSigHasher(tx)
	for i, in := range e.Inputs {
		want, err := h.SigHash(i, ins[i].WitnessScript, in.ValueSat)
		require.NoError(t, err)
		assert.Equal(t, want, got[i], "input %d", i)
	}

	_, err = csp.SigHashes(nil, ins, e.Inputs)
	assert.ErrorContains(t, err, "no transaction")
	_, err = csp.SigHashes(tx, ins[:1], e.Inputs)
	assert.ErrorContains(t, err, "2 transaction inputs, 1 input scripts and 2 inputs")
	_, err = csp.SigHashes(tx, ins, e.Inputs[:1])
	assert.ErrorContains(t, err, "2 transaction inputs, 2 input scripts and 1 inputs")
}
