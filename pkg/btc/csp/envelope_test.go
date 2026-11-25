package csp_test

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/btcutil/base58"
	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/batch"
	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/walletpayments"
)

// testChainID is the chain ID tests hash and sign for; the layout vector's proposal hash uses it.
const testChainID = 31337

// signerXpubs returns n distinct wallet-level public keys at m/87'/coinType' in their 78-byte
// BIP-32 serialization, the form the registries publish and an envelope carries.
func signerXpubs(n int, coinType uint32, params *chaincfg.Params) [][]byte {
	out := make([][]byte, n)
	for i := range n {
		seed := make([]byte, 32)
		for j := range seed {
			seed[j] = byte(i*13 + j + 1)
		}
		root, err := hdkeychain.NewMaster(seed, params)
		if err != nil {
			panic(err)
		}
		purpose, _ := root.Derive(hdkeychain.HardenedKeyStart + 87)
		coin, _ := purpose.Derive(hdkeychain.HardenedKeyStart + coinType)
		pub, _ := coin.Neuter()
		raw, err := account.SerializeXpub(pub)
		if err != nil {
			panic(err)
		}
		out[i] = raw
	}
	return out
}

// asText returns key's Base58Check text as bytes, a form an envelope must not carry.
func asText(key []byte) []byte {
	return []byte(base58.Encode(append(append([]byte(nil), key...), chainhash.DoubleHashB(key)[:4]...)))
}

// withBytesAt returns a copy of key, a serialized extended key, with b
// written at off.
func withBytesAt(key []byte, off int, b ...byte) []byte {
	raw := append([]byte(nil), key...)
	copy(raw[off:], b)
	return raw
}

// testNonce is the nonce the test transactions carry.
const testNonce = 42

// prevOut returns the default outpoint of a test transaction's i-th input.
func prevOut(i int) wire.OutPoint {
	return wire.OutPoint{Hash: chainhash.Hash{byte(0x11 * (i + 1))}, Index: uint32(i)}
}

// txSpending is the non-witness serialization of a version-3 transaction that spends outpoints in
// order and pays the batch prefix carrying nonce, then one more output.
func txSpending(nonce uint64, outpoints ...wire.OutPoint) []byte {
	tx := wire.NewMsgTx(3)
	for i := range outpoints {
		tx.AddTxIn(wire.NewTxIn(&outpoints[i], nil, nil))
	}
	tx.AddTxOut(wire.NewTxOut(account.MinAnchorValueSat, []byte{txscript.OP_TRUE}))
	tx.AddTxOut(wire.NewTxOut(0, batch.P2AScript()))
	tx.AddTxOut(wire.NewTxOut(0, batch.NonceScript(nonce)))
	tx.AddTxOut(wire.NewTxOut(1_000, []byte{txscript.OP_TRUE}))
	var buf bytes.Buffer
	if err := tx.SerializeNoWitness(&buf); err != nil {
		panic(err) // writing to a bytes.Buffer cannot fail
	}
	return buf.Bytes()
}

// unsignedTx is txSpending under testNonce of n default outpoints (prevOut).
func unsignedTx(n int) []byte {
	outpoints := make([]wire.OutPoint, n)
	for i := range outpoints {
		outpoints[i] = prevOut(i)
	}
	return txSpending(testNonce, outpoints...)
}

// sample returns a valid two-input payment envelope for a 2-of-3 regtest wallet, on lane 1.
func sample() csp.Envelope {
	inputs := []csp.Input{
		{ValueSat: 500_000_000, Chain: 0, Index: 1},
		{ValueSat: 1_000, Chain: 1, Index: 5},
	}
	return csp.Envelope{
		AccountIndex:       0,
		EligibleGeneration: 3,
		PaymentCount:       2,
		BlockReference: csp.BlockReference{
			BlockHash: [32]byte{0x0f, 0xee}, Height: 880_000, MedianTimePast: 1_750_000_000, RateSatPerKvB: 2_000,
		},
		RawUnsignedTx: unsignedTx(len(inputs)),
		Inputs:        inputs,
		PublicKeys:    signerXpubs(3, account.CoinTypeTestnet, &chaincfg.RegressionNetParams),
		Threshold:     2,
	}
}

// TestRoundTrip checks that sample's encoding decodes to an envelope that re-encodes to the same
// bytes and carries the same inputs.
func TestRoundTrip(t *testing.T) {
	e := sample()
	b, err := e.Encode()
	require.NoError(t, err)
	got, err := csp.Decode(b)
	require.NoError(t, err)
	again, err := got.Encode()
	require.NoError(t, err)
	require.Equal(t, b, again, "round trip is not byte-stable")
	assert.Equal(t, e.Inputs, got.Inputs, "inputs did not survive the round trip")
}

// TestEveryFieldChangesTheHash checks that changing any single field, the transaction's outpoints
// and nonce included, changes Hash.
func TestEveryFieldChangesTheHash(t *testing.T) {
	withEscrow := func(e *csp.Envelope) { e.Escrow = escrowTerms() }
	withEscrowInput := func(e *csp.Envelope) {
		e.SpentEscrows = []escrow.Terms{escrowTerms()}
		e.Inputs[1].Chain, e.Inputs[1].Index = uint8(escrow.TimeoutChain), escrow.TimeoutIndex
		e.Inputs[1].EscrowCreatePosition = 3
	}
	cases := map[string]struct {
		setup  func(*csp.Envelope) // applied to both envelopes compared
		mutate func(*csp.Envelope)
	}{
		"threshold":                     {mutate: func(e *csp.Envelope) { e.Threshold = 3 }},
		"publicKeys.order":              {mutate: func(e *csp.Envelope) { e.PublicKeys[0], e.PublicKeys[1] = e.PublicKeys[1], e.PublicKeys[0] }},
		"publicKeys.count":              {mutate: func(e *csp.Envelope) { e.PublicKeys = e.PublicKeys[:2] }},
		"accountIndex":                  {mutate: func(e *csp.Envelope) { e.AccountIndex = 1 }},
		"eligibleGeneration":            {mutate: func(e *csp.Envelope) { e.EligibleGeneration++ }},
		"paymentCount":                  {mutate: func(e *csp.Envelope) { e.PaymentCount++ }},
		"blockReference.blockHash":      {mutate: func(e *csp.Envelope) { e.BlockReference.BlockHash[31] ^= 0xff }},
		"blockReference.height":         {mutate: func(e *csp.Envelope) { e.BlockReference.Height++ }},
		"blockReference.medianTimePast": {mutate: func(e *csp.Envelope) { e.BlockReference.MedianTimePast++ }},
		"blockReference.rate":           {mutate: func(e *csp.Envelope) { e.BlockReference.RateSatPerKvB++ }},
		"rawUnsignedTx":                 {mutate: func(e *csp.Envelope) { e.RawUnsignedTx[len(e.RawUnsignedTx)-1] ^= 0x01 }}, // the locktime
		"rawUnsignedTx.outpoint":        {mutate: func(e *csp.Envelope) { e.RawUnsignedTx = txSpending(testNonce, prevOut(0), prevOut(2)) }},
		"rawUnsignedTx.nonce":           {mutate: func(e *csp.Envelope) { e.RawUnsignedTx = txSpending(testNonce+1, prevOut(0), prevOut(1)) }},
		"input.valueSat":                {mutate: func(e *csp.Envelope) { e.Inputs[0].ValueSat++ }},
		"input.chain":                   {mutate: func(e *csp.Envelope) { e.Inputs[1].Chain = 0 }},
		"input.index":                   {mutate: func(e *csp.Envelope) { e.Inputs[0].Index++ }},
		"input.escrowCreatePosition":    {setup: withEscrowInput, mutate: func(e *csp.Envelope) { e.Inputs[1].EscrowCreatePosition = 4 }},
		"input.count":                   {mutate: func(e *csp.Envelope) { e.Inputs = e.Inputs[:1] }},
		"escrow.preimageHash":           {setup: withEscrow, mutate: func(e *csp.Envelope) { e.Escrow.PreimageHash[0] ^= 0xff }},
		"escrow.counterpartyPubKey": {setup: withEscrow, mutate: func(e *csp.Envelope) {
			e.Escrow.CounterpartyPubKey = append([]byte{0x03}, e.Escrow.CounterpartyPubKey[1:]...)
		}},
		"escrow.expiresAt": {setup: withEscrow, mutate: func(e *csp.Envelope) { e.Escrow.ExpiresAt++ }},
		"spentEscrows.preimageHash": {setup: withEscrowInput, mutate: func(e *csp.Envelope) {
			e.SpentEscrows[0].PreimageHash[0] ^= 0xff
		}},
		"spentEscrows.counterpartyPubKey": {setup: withEscrowInput, mutate: func(e *csp.Envelope) {
			e.SpentEscrows[0].CounterpartyPubKey = append([]byte{0x03}, e.SpentEscrows[0].CounterpartyPubKey[1:]...)
		}},
		"spentEscrows.expiresAt": {setup: withEscrowInput, mutate: func(e *csp.Envelope) { e.SpentEscrows[0].ExpiresAt++ }},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			base, mutated := sample(), sample()
			if c.setup != nil {
				c.setup(&base)
				c.setup(&mutated)
			}
			c.mutate(&mutated)
			if strings.HasPrefix(name, "input.") {
				// Keep the transaction spending as many inputs as the envelope describes.
				mutated.RawUnsignedTx = unsignedTx(len(mutated.Inputs))
			}

			want, err := base.SignHash(testChainID)
			require.NoError(t, err)
			got, err := mutated.SignHash(testChainID)
			require.NoError(t, err)
			assert.NotEqual(t, want, got, "%s is not committed to", name)
		})
	}
}

// TestInputOrderIsCommitted checks that swapping two outpoints, or two input descriptions, changes
// Hash.
func TestInputOrderIsCommitted(t *testing.T) {
	third := csp.Input{ValueSat: 2_000, Chain: 0, Index: 7}
	a := sample()
	a.Inputs = append(a.Inputs, third)
	a.RawUnsignedTx = unsignedTx(3)

	outpoints := a
	outpoints.RawUnsignedTx = txSpending(testNonce, prevOut(0), prevOut(2), prevOut(1))
	descriptions := a
	descriptions.Inputs = []csp.Input{a.Inputs[0], a.Inputs[2], a.Inputs[1]}

	ha, err := a.SignHash(testChainID)
	require.NoError(t, err)
	for name, b := range map[string]csp.Envelope{"outpoints": outpoints, "descriptions": descriptions} {
		hb, err := b.SignHash(testChainID)
		require.NoError(t, err)
		require.NotEqual(t, ha, hb, "swapping two inputs' %s left the hash unchanged", name)
	}
}

// TestValidateHoldsTheTransactionToTheInputs checks Validate's transaction checks: each case below
// is refused, inputs totalling exactly the money supply pass, and TxID is the transaction's hash.
func TestValidateHoldsTheTransactionToTheInputs(t *testing.T) {
	maxSat := uint64(btcutil.MaxSatoshi)
	cases := map[string]struct {
		mutate func(*csp.Envelope)
		reason string
	}{
		"unparseable":       {func(e *csp.Envelope) { e.RawUnsignedTx = []byte{0x03, 0x00, 0x00, 0x00, 0x01, 0xde, 0xad} }, "decoding unsigned transaction"},
		"trailing bytes":    {func(e *csp.Envelope) { e.RawUnsignedTx = append(e.RawUnsignedTx, 0x00) }, "trailing bytes"},
		"fewer inputs":      {func(e *csp.Envelope) { e.RawUnsignedTx = unsignedTx(1) }, "spends 1 inputs"},
		"an outpoint twice": {func(e *csp.Envelope) { e.RawUnsignedTx = txSpending(testNonce, prevOut(0), prevOut(0)) }, "already spends"},
		"no nonce output": {func(e *csp.Envelope) {
			tx, err := e.Tx()
			require.NoError(t, err)
			tx.TxOut = tx.TxOut[:2]
			var buf bytes.Buffer
			require.NoError(t, tx.SerializeNoWitness(&buf))
			e.RawUnsignedTx = buf.Bytes()
		}, "reading the nonce"},
		"input 0 on the internal chain": {func(e *csp.Envelope) { e.Inputs[0].Chain = 1 }, "input 0 is at (1, 1)"},
		"input 0 above the anchors":     {func(e *csp.Envelope) { e.Inputs[0].Index = account.MaxAnchors }, "input 0 is at (0, 32)"},
		"value above the supply":        {func(e *csp.Envelope) { e.Inputs[1].ValueSat = maxSat + 1 }, "total more than"},
		"values above the supply":       {func(e *csp.Envelope) { e.Inputs[0].ValueSat, e.Inputs[1].ValueSat = maxSat, 1 }, "total more than"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			e := sample()
			c.mutate(&e)
			require.ErrorContains(t, e.Validate(), c.reason)
		})
	}

	e := sample()
	e.Inputs[0].ValueSat, e.Inputs[1].ValueSat = maxSat-1, 1
	require.NoError(t, e.Validate(), "inputs totalling exactly the money supply")
	tx, err := e.Tx()
	require.NoError(t, err)
	assert.Equal(t, tx.TxHash(), e.TxID())
	assert.NotEqual(t, chainhash.Hash{}, e.TxID())
}

// TestChainIDSeparatesTheHash checks that one envelope hashes differently under two chain IDs.
func TestChainIDSeparatesTheHash(t *testing.T) {
	e := sample()
	h1, err := e.SignHash(1)
	require.NoError(t, err)
	h2, err := e.SignHash(2)
	require.NoError(t, err)
	require.NotEqual(t, h1, h2, "the same envelope hashed identically on two chains")
}

// TestDecodeRejectsTrailingBytes checks that Decode refuses an encoding followed by one more byte.
func TestDecodeRejectsTrailingBytes(t *testing.T) {
	b, err := sample().Encode()
	require.NoError(t, err)
	_, err = csp.Decode(append(b, 0x00))
	require.Error(t, err, "trailing bytes were accepted - two byte strings would decode to one message")
}

// TestValidateRejectsUnusableEnvelopes checks that Validate and Encode refuse each envelope below,
// each invalid in one respect.
func TestValidateRejectsUnusableEnvelopes(t *testing.T) {
	cases := map[string]func(*csp.Envelope){
		"no inputs":       func(e *csp.Envelope) { e.Inputs = nil },
		"empty tx":        func(e *csp.Envelope) { e.RawUnsignedTx = nil },
		"bad chain value": func(e *csp.Envelope) { e.Inputs[1].Chain = 2 },

		// An escrow input must be at (escrow.TimeoutChain, escrow.TimeoutIndex), never input 0, spend
		// a create no other input spends, and have its terms in SpentEscrows, which holds nothing else.
		"escrow input elsewhere": func(e *csp.Envelope) {
			e.SpentEscrows = []escrow.Terms{escrowTerms()}
			e.Inputs[1] = csp.Input{ValueSat: 1_000, Chain: 1, Index: 5, EscrowCreatePosition: 3}
		},
		"escrow input without terms": func(e *csp.Envelope) {
			e.Inputs[1] = csp.Input{ValueSat: 1_000, Chain: 1, Index: 0, EscrowCreatePosition: 3}
		},
		"escrow input as the anchor": func(e *csp.Envelope) {
			e.SpentEscrows = []escrow.Terms{escrowTerms()}
			e.Inputs[0] = csp.Input{ValueSat: 1_000, Chain: 1, Index: 0, EscrowCreatePosition: 3}
		},
		"spent escrow terms without an escrow input": func(e *csp.Envelope) {
			e.SpentEscrows = []escrow.Terms{escrowTerms()}
		},
		"one create spent twice": func(e *csp.Envelope) {
			e.SpentEscrows = []escrow.Terms{escrowTerms(), escrowTerms()}
			e.Inputs[1] = csp.Input{ValueSat: 1_000, Chain: 1, Index: 0, EscrowCreatePosition: 3}
			e.Inputs = append(e.Inputs, csp.Input{ValueSat: 1_000, Chain: 1, Index: 0, EscrowCreatePosition: 3})
			e.RawUnsignedTx = unsignedTx(len(e.Inputs))
		},
		"short counterparty key": func(e *csp.Envelope) {
			e.Escrow = escrowTerms()
			e.Escrow.CounterpartyPubKey = e.Escrow.CounterpartyPubKey[:32]
		},
		"short spent counterparty key": func(e *csp.Envelope) {
			e.SpentEscrows = []escrow.Terms{escrowTerms()}
			e.SpentEscrows[0].CounterpartyPubKey = e.SpentEscrows[0].CounterpartyPubKey[:32]
			e.Inputs[1] = csp.Input{ValueSat: 1_000, Chain: 1, Index: 0, EscrowCreatePosition: 3}
		},

		// Every block reference field is required.
		"no reference block":            func(e *csp.Envelope) { e.BlockReference.BlockHash = [32]byte{} },
		"no reference height":           func(e *csp.Envelope) { e.BlockReference.Height = 0 },
		"no reference median time past": func(e *csp.Envelope) { e.BlockReference.MedianTimePast = 0 },
		"no reference rate":             func(e *csp.Envelope) { e.BlockReference.RateSatPerKvB = 0 },

		// Threshold and signer keys.
		"no signers":         func(e *csp.Envelope) { e.PublicKeys = nil },
		"threshold zero":     func(e *csp.Envelope) { e.Threshold = 0 },
		"threshold above n":  func(e *csp.Envelope) { e.Threshold = 4 },
		"more than 20":       func(e *csp.Envelope) { e.PublicKeys = signerXpubs(21, 1, &chaincfg.RegressionNetParams) },
		"duplicate signer":   func(e *csp.Envelope) { e.PublicKeys[2] = e.PublicKeys[0] },
		"truncated key":      func(e *csp.Envelope) { e.PublicKeys[0] = e.PublicKeys[0][:len(e.PublicKeys[0])-1] },
		"extended by a byte": func(e *csp.Envelope) { e.PublicKeys[0] = append(e.PublicKeys[0], 0) },
		"with its checksum": func(e *csp.Envelope) {
			e.PublicKeys[0] = append(e.PublicKeys[0], chainhash.DoubleHashB(e.PublicKeys[0])[:4]...)
		},
		"Base58Check text": func(e *csp.Envelope) { e.PublicKeys[0] = asText(e.PublicKeys[0]) },
		"a bare point":     func(e *csp.Envelope) { e.PublicKeys[0] = e.PublicKeys[0][45:] },
		"bad key marker":   func(e *csp.Envelope) { e.PublicKeys[1] = withBytesAt(e.PublicKeys[1], 45, 0x04) },
		"wrong depth":      func(e *csp.Envelope) { e.PublicKeys[1] = withBytesAt(e.PublicKeys[1], 4, 3) },
		"not a public key": func(e *csp.Envelope) { e.PublicKeys[1] = withBytesAt(e.PublicKeys[1], 45, 0x00) },
	}
	for name, mutate := range cases {
		e := sample()
		mutate(&e)
		assert.Error(t, e.Validate(), "%s: Validate accepted it", name)
		_, err := e.Encode()
		assert.Error(t, err, "%s: Encode accepted it - Validate must gate Encode", name)
	}
}

// escrowTerms returns escrow terms that pass Validate. The counterparty key is 33 bytes of fixed
// data, not necessarily a curve point.
func escrowTerms() escrow.Terms {
	return escrow.Terms{
		PreimageHash:       [32]byte{0x33},
		CounterpartyPubKey: append([]byte{0x02}, bytes.Repeat([]byte{0xcc}, 32)...),
		ExpiresAt:          1_900_000_000,
	}
}

// spentEscrowTerms returns escrow terms that pass Validate and differ from escrowTerms in every
// field.
func spentEscrowTerms() escrow.Terms {
	return escrow.Terms{
		PreimageHash:       [32]byte{0x66},
		CounterpartyPubKey: append([]byte{0x03}, bytes.Repeat([]byte{0xdd}, 32)...),
		ExpiresAt:          1_800_000_123,
	}
}

// TestEscrowInputsAtTheTimeoutPath checks that Validate accepts a payment spending two escrows of
// different creates at (escrow.TimeoutChain, escrow.TimeoutIndex), each with its terms.
func TestEscrowInputsAtTheTimeoutPath(t *testing.T) {
	e := sample()
	e.SpentEscrows = []escrow.Terms{escrowTerms(), escrowTerms()}
	e.Inputs[1] = csp.Input{ValueSat: 1_000,
		Chain: uint8(escrow.TimeoutChain), Index: escrow.TimeoutIndex, EscrowCreatePosition: 3}
	e.Inputs = append(e.Inputs, csp.Input{ValueSat: 2_000,
		Chain: uint8(escrow.TimeoutChain), Index: escrow.TimeoutIndex, EscrowCreatePosition: 4})
	e.RawUnsignedTx = unsignedTx(len(e.Inputs))
	require.NoError(t, e.Validate())
}

// TestSignerIsThePublicKey checks that two keys with the same X coordinate are refused as one
// signer, whatever their chain code, parent fingerprint or parity, and that keys differing only in
// X are not.
func TestSignerIsThePublicKey(t *testing.T) {
	x0 := sample().PublicKeys[0]
	parity := x0[45]
	variants := map[string][]byte{
		"different chain code":         withBytesAt(x0, 13, bytes.Repeat([]byte{0x5a}, 32)...),
		"different parent fingerprint": withBytesAt(x0, 5, 0xde, 0xad, 0xbe, 0xef),
		"different fingerprint and chain code": withBytesAt(
			withBytesAt(x0, 5, 0xde, 0xad, 0xbe, 0xef), 13, bytes.Repeat([]byte{0x5a}, 32)...),
		"negated point": withBytesAt(x0, 45, parity^0x01),
		"negated point, different chain code": withBytesAt(
			withBytesAt(x0, 45, parity^0x01), 13, bytes.Repeat([]byte{0x5a}, 32)...),
	}
	for name, v := range variants {
		alone := sample()
		alone.PublicKeys[0] = v
		require.NoError(t, alone.Validate(), "%s: the variant is not a valid key by itself", name)

		twice := sample()
		twice.PublicKeys[2] = v
		assert.ErrorContains(t, twice.Validate(), "key 2 duplicates key 0", "%s: Validate", name)
		_, err := twice.Encode()
		assert.Error(t, err, "%s: Encode accepted it - Validate must gate Encode", name)
	}

	// Equal to PublicKeys[0] in every byte but the X coordinate, parity included.
	e := sample()
	e.PublicKeys[2] = withBytesAt(x0, 46, e.PublicKeys[2][46:]...)
	require.NoError(t, e.Validate(), "two keys differing only in the X coordinate were refused")
}

// TestPublicKeysAreTheRegistrySerialization checks that each key is the 78-byte BIP-32
// serialization of a public key, its Base58Check payload without the checksum, and that Validate
// refuses a private extended key.
func TestPublicKeysAreTheRegistrySerialization(t *testing.T) {
	e := sample()
	for i, k := range e.PublicKeys {
		require.Len(t, k, account.SerializedXpubLen)
		s, err := account.SerializedXpubToText(k)
		require.NoError(t, err)
		key, err := hdkeychain.NewKeyFromString(s)
		require.NoError(t, err)
		assert.False(t, key.IsPrivate())
		assert.Equal(t, base58.Decode(s)[:account.SerializedXpubLen], e.PublicKeys[i], "the text is not the serialization's")
	}

	root, err := hdkeychain.NewMaster(make([]byte, 32), &chaincfg.RegressionNetParams)
	require.NoError(t, err)
	purpose, err := root.Derive(hdkeychain.HardenedKeyStart + 87)
	require.NoError(t, err)
	coin, err := purpose.Derive(hdkeychain.HardenedKeyStart + account.CoinTypeTestnet)
	require.NoError(t, err)
	// The 78-byte serialization of an xprv, without its checksum.
	decoded := base58.Decode(coin.String())
	e.PublicKeys[1] = decoded[:len(decoded)-4]
	assert.ErrorContains(t, e.Validate(), "a private extended key")
}

// TestCoinTypeIsReadFromTheKeys checks that CoinType and KeyParams come from the child number of
// the keys' last derivation step, m/87'/coin', for testnet and mainnet keys.
func TestCoinTypeIsReadFromTheKeys(t *testing.T) {
	e := sample()
	for _, x := range e.PublicKeys {
		assert.Equal(t, 0x80000000+account.CoinTypeTestnet, binary.BigEndian.Uint32(x[9:13]))
	}
	ct, err := e.CoinType()
	require.NoError(t, err)
	assert.Equal(t, account.CoinTypeTestnet, ct)
	p, err := e.KeyParams()
	require.NoError(t, err)
	for _, net := range []*chaincfg.Params{&chaincfg.TestNet3Params, &chaincfg.SigNetParams, &chaincfg.RegressionNetParams} {
		ct, err := account.CoinTypeFor(net)
		require.NoError(t, err)
		assert.Equal(t, account.CoinTypeTestnet, ct, net.Name)
		assert.Equal(t, p.HDPublicKeyID, net.HDPublicKeyID, "%s shares the tpub version", net.Name)
	}

	mainnet := sample()
	mainnet.PublicKeys = signerXpubs(3, account.CoinTypeBitcoin, &chaincfg.MainNetParams)
	require.NoError(t, mainnet.Validate())
	ct, err = mainnet.CoinType()
	require.NoError(t, err)
	assert.Equal(t, account.CoinTypeBitcoin, ct)
	p, err = mainnet.KeyParams()
	require.NoError(t, err)
	assert.Equal(t, chaincfg.MainNetParams.HDPublicKeyID, p.HDPublicKeyID)
	ct, err = account.CoinTypeFor(&chaincfg.MainNetParams)
	require.NoError(t, err)
	assert.Equal(t, account.CoinTypeBitcoin, ct)
}

// withChildNumber returns copies of keys whose last derivation step's child number is child.
func withChildNumber(keys [][]byte, child uint32) [][]byte {
	out := make([][]byte, len(keys))
	for i, k := range keys {
		out[i] = withBytesAt(k, 9, binary.BigEndian.AppendUint32(nil, child)...)
	}
	return out
}

// TestCoinTypeRefusals checks that CoinType, Validate and KeyParams refuse each set of keys below
// with the expected reason, and that Encode refuses it.
func TestCoinTypeRefusals(t *testing.T) {
	cases := map[string]struct {
		mutate func(*csp.Envelope)
		reason string
	}{
		// Each key is valid alone.
		"keys disagree on coin": {
			func(e *csp.Envelope) {
				e.PublicKeys[1] = signerXpubs(1, account.CoinTypeBitcoin, &chaincfg.MainNetParams)[0]
			},
			"disagree on the coin",
		},
		"unsupported coin in the child number": {
			func(e *csp.Envelope) { e.PublicKeys = withChildNumber(e.PublicKeys, 0x80000000+3) },
			"coin type 3",
		},
		// A tpub at m/87'/0'.
		"version bytes do not match the child number's coin": {
			func(e *csp.Envelope) {
				e.PublicKeys = signerXpubs(3, account.CoinTypeBitcoin, &chaincfg.RegressionNetParams)
			},
			"do not match coin type 0",
		},
		// An xpub at m/87'/1'.
		"mainnet version bytes on a coin-1 key": {
			func(e *csp.Envelope) {
				e.PublicKeys = signerXpubs(3, account.CoinTypeTestnet, &chaincfg.MainNetParams)
			},
			"do not match coin type 1",
		},
		// btcd accepts private version bytes as the network's; a published key has public ones.
		"tprv version bytes on a public key": {
			func(e *csp.Envelope) {
				e.PublicKeys[1] = withBytesAt(e.PublicKeys[1], 0, chaincfg.RegressionNetParams.HDPrivateKeyID[:]...)
			},
			"do not match coin type 1",
		},
		// m/87'/1: the coin step must be hardened.
		"child number not hardened": {
			func(e *csp.Envelope) { e.PublicKeys = withChildNumber(e.PublicKeys, 1) },
			"not hardened",
		},
	}
	for name, c := range cases {
		e := sample()
		c.mutate(&e)
		_, err := e.CoinType()
		assert.ErrorContains(t, err, c.reason, "%s: CoinType", name)
		assert.ErrorContains(t, e.Validate(), c.reason, "%s: Validate", name)
		_, err = e.KeyParams()
		assert.ErrorContains(t, err, c.reason, "%s: KeyParams", name)
		_, err = e.Encode()
		assert.Error(t, err, "%s: Encode accepted it - Validate must gate Encode", name)
	}
}

// layoutFixture returns an envelope with every field set, the escrow it creates and one it spends
// included, and a distinct value in each numeric field, so each word of its encoding traces to one
// field.
func layoutFixture() csp.Envelope {
	inputs := []csp.Input{
		{ValueSat: 50_000, Chain: 0, Index: 5},
		{ValueSat: 40_000, Chain: 1, Index: 0, EscrowCreatePosition: 900},
	}
	return csp.Envelope{
		AccountIndex:       7,
		EligibleGeneration: 17,
		PaymentCount:       6,
		BlockReference: csp.BlockReference{
			BlockHash: referenceBlock(), Height: 900_123, MedianTimePast: 1_750_000_321, RateSatPerKvB: 3_456,
		},
		RawUnsignedTx: unsignedTx(len(inputs)),
		Inputs:        inputs,
		Escrow:        escrowTerms(),
		SpentEscrows:  []escrow.Terms{spentEscrowTerms()},
		PublicKeys:    signerXpubs(4, account.CoinTypeTestnet, &chaincfg.RegressionNetParams),
		Threshold:     2,
	}
}

// referenceBlock is a block hash in internal byte order whose two ends
// differ, so a reversal to display order would show.
func referenceBlock() [32]byte {
	var h [32]byte
	for i := range h {
		h[i] = 0x30 + byte(i)
	}
	return h
}

// TestRoundTripIsExact checks that layoutFixture's encoding decodes to an identical envelope.
func TestRoundTripIsExact(t *testing.T) {
	e := layoutFixture()
	b, err := e.Encode()
	require.NoError(t, err)
	got, err := csp.Decode(b)
	require.NoError(t, err)
	require.Equal(t, e, got)
}

// layoutVectorFile holds the layout vector: layoutFixture's encoding, one 32-byte word per line,
// produced by Foundry's `cast abi-encode`, independently of go-ethereum, over
// TeeStructs.BtcEnvelope's signature
//
//	f((uint32,uint64,uint32,(bytes32,uint32,uint64,uint64),bytes,(uint64,uint8,uint32,uint64)[],
//	   (bytes32,bytes,uint64),(bytes32,bytes,uint64)[],bytes[],uint64))
//
// layoutVectorKeccak is keccak256 of the encoding, and layoutVectorProposalHex is the proposal
// hash, `cast keccak` over abi.encode(CSP_PROPOSAL, 31337, keccak256(encoding)).
const (
	layoutVectorFile        = "testdata/envelope_layout.hex"
	layoutVectorKeccak      = "0xab4786377d0aafa3bfda83d25f08763bdc11aa7410eb43bfd6012da0b0b4f74c"
	layoutVectorProposalHex = "0x377d432f8a8f6ff4894ab3b1ecbd67d8e51c175d0f11e7baafd088ba53b2ebb4"
)

// TestEnvelopeLayout checks each head word of layoutFixture's encoding in Envelope's field order,
// then compares the whole encoding, its keccak256 and its proposal hash with the layout vector and
// decodes the vector back to the fixture.
func TestEnvelopeLayout(t *testing.T) {
	e := layoutFixture()
	enc, err := e.Encode()
	require.NoError(t, err)

	// abi.encode of one dynamic tuple opens with the tuple's offset; every
	// offset inside the tuple is relative to where the tuple starts.
	require.GreaterOrEqual(t, len(enc), 32)
	require.Equal(t, word(32), enc[:32], "the encoding does not open with the tuple offset 0x20")
	tuple := enc[32:]
	// The helpers take the calling subtest's t, so a failed require stops that subtest.
	at := func(t *testing.T, off int) []byte {
		t.Helper()
		require.True(t, off >= 0 && off+32 <= len(tuple), "offset %d is outside the %d-byte tuple", off, len(tuple))
		return tuple[off : off+32]
	}
	head := func(t *testing.T, i int) []byte { t.Helper(); return at(t, 32*i) }
	tail := func(t *testing.T, i int) int {
		t.Helper()
		w := head(t, i)
		require.Equal(t, make([]byte, 24), w[:24], "head word %d is not an offset", i)
		return int(binary.BigEndian.Uint64(w[24:]))
	}

	type field struct {
		name  string
		check func(t *testing.T, w []byte, i int)
	}
	static := func(want []byte) func(*testing.T, []byte, int) {
		return func(t *testing.T, w []byte, _ int) {
			t.Helper()
			assert.Equal(t, want, w)
		}
	}
	fields := []field{
		{"accountIndex", static(word(7))},
		{"eligibleGeneration", static(word(17))},
		{"paymentCount", static(word(6))},
		// A static tuple's words sit in the head, in place.
		{"blockReference.blockHash", static(e.BlockReference.BlockHash[:])},
		{"blockReference.height", static(word(900_123))},
		{"blockReference.medianTimePast", static(word(1_750_000_321))},
		{"blockReference.rateSatPerKvB", static(word(3_456))},
		{"rawUnsignedTx", func(t *testing.T, _ []byte, i int) {
			t.Helper()
			off := tail(t, i)
			assert.Equal(t, word(uint64(len(e.RawUnsignedTx))), at(t, off), "length")
			assert.Equal(t, e.RawUnsignedTx, at(t, off+32)[:len(e.RawUnsignedTx)])
		}},
		{"inputs", func(t *testing.T, _ []byte, i int) {
			t.Helper()
			off := tail(t, i)
			assert.Equal(t, word(2), at(t, off), "count")
			// Each input is a static tuple of four words, encoded in place.
			assert.Equal(t, word(50_000), at(t, off+32), "inputs[0].valueSat")
			assert.Equal(t, word(5), at(t, off+32+2*32), "inputs[0].index")
			assert.Equal(t, word(900), at(t, off+32+4*32+3*32), "inputs[1].escrowCreatePosition")
		}},
		{"escrow", func(t *testing.T, _ []byte, i int) {
			t.Helper()
			off := tail(t, i)
			assert.Equal(t, e.Escrow.PreimageHash[:], at(t, off), "escrow.preimageHash")
			assert.Equal(t, word(e.Escrow.ExpiresAt), at(t, off+2*32), "escrow.expiresAt")
			// counterpartyPubKey's offset, relative to the escrow tuple, points
			// past its three head words.
			assert.Equal(t, word(3*32), at(t, off+32), "escrow.counterpartyPubKey offset")
		}},
		{"spentEscrows", func(t *testing.T, _ []byte, i int) {
			t.Helper()
			off := tail(t, i)
			assert.Equal(t, word(1), at(t, off), "count")
			// Each entry is a dynamic tuple; its offset is relative to the word after the count.
			first := off + 32 + int(binary.BigEndian.Uint64(at(t, off+32)[24:]))
			assert.Equal(t, e.SpentEscrows[0].PreimageHash[:], at(t, first), "spentEscrows[0].preimageHash")
			assert.Equal(t, word(e.SpentEscrows[0].ExpiresAt), at(t, first+2*32), "spentEscrows[0].expiresAt")
		}},
		{"publicKeys", func(t *testing.T, _ []byte, i int) {
			t.Helper()
			off := tail(t, i)
			require.Equal(t, word(uint64(len(e.PublicKeys))), at(t, off), "count")
			// Element offsets are relative to the word after the count. Each key is its
			// 78-byte serialization.
			first := off + 32 + int(binary.BigEndian.Uint64(at(t, off+32)[24:]))
			assert.Equal(t, word(78), at(t, first), "publicKeys[0] length")
			assert.Equal(t, e.PublicKeys[0][:32], at(t, first+32), "publicKeys[0] bytes")
		}},
		{"threshold", static(word(2))},
	}

	for i, f := range fields {
		t.Run(fmt.Sprintf("%02d_%s", i+1, f.name), func(t *testing.T) { f.check(t, head(t, i), i) })
	}
	// The first tail, rawUnsignedTx's, begins where the head of len(fields) words ends.
	assert.Equal(t, 32*len(fields), tail(t, 7), "the tuple head is not %d words: a field was added or dropped", len(fields))

	// The whole encoding against the layout vector.
	golden, err := os.ReadFile(layoutVectorFile)
	require.NoError(t, err)
	want, err := hex.DecodeString(strings.Join(strings.Fields(string(golden)), ""))
	require.NoError(t, err)
	require.Equal(t, want, enc, "the encoding moved off %s", layoutVectorFile)
	assert.Equal(t, layoutVectorKeccak, crypto.Keccak256Hash(enc).Hex())
	h, err := e.SignHash(testChainID)
	require.NoError(t, err)
	assert.Equal(t, layoutVectorProposalHex, h.Hex())

	// The vector decodes back to the fixture.
	got, err := csp.Decode(want)
	require.NoError(t, err)
	require.Equal(t, e, got)
}

// word is v as one big-endian ABI word.
func word(v uint64) []byte {
	w := make([]byte, 32)
	binary.BigEndian.PutUint64(w[24:], v)
	return w
}

// refusalVectorDir holds encodings every envelope decoder must refuse, each a variant of the layout
// vector. Its README.md describes each one.
const refusalVectorDir = "testdata/refusals"

// TestDecodeRefusesSharedVectors checks that Decode, and SplitPackage with a signature appended,
// refuse each of the seven vectors in refusalVectorDir.
func TestDecodeRefusesSharedVectors(t *testing.T) {
	entries, err := os.ReadDir(refusalVectorDir)
	require.NoError(t, err)
	n := 0
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".hex") {
			continue
		}
		n++
		t.Run(entry.Name(), func(t *testing.T) {
			raw, err := os.ReadFile(refusalVectorDir + "/" + entry.Name())
			require.NoError(t, err)
			b, err := hex.DecodeString(strings.Join(strings.Fields(string(raw)), ""))
			require.NoError(t, err)
			_, err = csp.Decode(b)
			require.Error(t, err, "%s decoded; every decoder must refuse it", entry.Name())
			// Nor does it decode as a package.
			_, _, err = csp.SplitPackage(append(b, make([]byte, csp.ProposerSigLen)...))
			require.Error(t, err, "%s decoded as a package", entry.Name())
		})
	}
	require.Equal(t, 7, n, "the refusal vectors in %s", refusalVectorDir)
}

// TestValidateRefusesAKeyOffTheCurve checks that Validate refuses a signer key whose X coordinate
// is not on the curve.
func TestValidateRefusesAKeyOffTheCurve(t *testing.T) {
	e := sample()
	e.PublicKeys[0] = withBytesAt(e.PublicKeys[0], 46, bytes.Repeat([]byte{0xff}, 32)...) // x above the field prime
	assert.ErrorContains(t, e.Validate(), "publicKeys: reading the coin of key 0: parsing")
}

// The contracts' envelope vector (flare-smart-contracts-v2 BtcEnvelope.t.sol): the version 3
// package it starts from, and the keccak256 and length of the current envelope it pins.
const (
	contractsPackageVectorFile = "testdata/contracts_btc_envelope_v3_package.hex"
	contractsPackageHash       = "0x4333e2f2b90446877a32ec0f7ebdda56a2efb00db0e98acff86de9286f5c8de2"
	contractsEnvelopeLength    = 1760
	contractsCurrentLength     = 1536
	contractsEnvelopeKeccak    = "0xb8221735d18092dac7387e47f9a37894d1d186298bbdb5f10e6b12a443e85946"
	contractsAccountAddress    = "bcrt1quvq7w8539dthgdkjtltsunl2cwty6njm6fm2050ns787rccc5zzshz2045"
)

// v3Input is BtcInput in the version 3 layout.
type v3Input struct {
	Txid                 [32]byte
	Vout                 uint32
	ValueSat             uint64
	Chain                uint8
	Index                uint32
	EscrowCreatePosition uint64
}

// v3Envelope is BtcEnvelope in the version 3 layout.
type v3Envelope struct {
	Version            *big.Int
	WalletId           [32]byte
	SourceId           [32]byte
	AccountIndex       uint32
	SequencePosition   uint64
	EligibleGeneration uint64
	InstructionKind    uint8
	PaymentCount       uint32
	AnchorIndex        uint32
	Nonce              uint64
	Attempt            uint32
	RawUnsignedTx      []byte
	Inputs             []v3Input
	ProposerAddress    common.Address
	Escrow             escrow.Terms
	PublicKeys         [][]byte
	Threshold          uint64
	WalletRegistry     common.Address
	AccountHash        [32]byte
}

// v3Argument is v3Envelope's ABI type.
func v3Argument(t *testing.T) abi.Arguments {
	t.Helper()
	typ, err := abi.NewType("tuple", "", []abi.ArgumentMarshaling{
		{Name: "version", Type: "uint256"},
		{Name: "walletId", Type: "bytes32"},
		{Name: "sourceId", Type: "bytes32"},
		{Name: "accountIndex", Type: "uint32"},
		{Name: "sequencePosition", Type: "uint64"},
		{Name: "eligibleGeneration", Type: "uint64"},
		{Name: "instructionKind", Type: "uint8"},
		{Name: "paymentCount", Type: "uint32"},
		{Name: "anchorIndex", Type: "uint32"},
		{Name: "nonce", Type: "uint64"},
		{Name: "attempt", Type: "uint32"},
		{Name: "rawUnsignedTx", Type: "bytes"},
		{Name: "inputs", Type: "tuple[]", Components: []abi.ArgumentMarshaling{
			{Name: "txid", Type: "bytes32"},
			{Name: "vout", Type: "uint32"},
			{Name: "valueSat", Type: "uint64"},
			{Name: "chain", Type: "uint8"},
			{Name: "index", Type: "uint32"},
			{Name: "escrowCreatePosition", Type: "uint64"},
		}},
		{Name: "proposerAddress", Type: "address"},
		{Name: "escrow", Type: "tuple", Components: []abi.ArgumentMarshaling{
			{Name: "preimageHash", Type: "bytes32"},
			{Name: "counterpartyPubKey", Type: "bytes"},
			{Name: "expiresAt", Type: "uint64"},
		}},
		{Name: "publicKeys", Type: "bytes[]"},
		{Name: "threshold", Type: "uint64"},
		{Name: "walletRegistry", Type: "address"},
		{Name: "accountHash", Type: "bytes32"},
	})
	require.NoError(t, err)
	return abi.Arguments{{Type: typ}}
}

// TestEncodesTheContractsEnvelopeVector converts the version 3 vector as BtcEnvelope.t.sol does and
// checks the result against its pinned encoding. The dropped outpoints must be the transaction's,
// and Commitment must derive the vector's anchorIndex and nonce.
func TestEncodesTheContractsEnvelopeVector(t *testing.T) {
	raw, err := os.ReadFile(contractsPackageVectorFile)
	require.NoError(t, err)
	pkg, err := hex.DecodeString(strings.Join(strings.Fields(string(raw)), ""))
	require.NoError(t, err)
	require.Equal(t, contractsPackageHash, crypto.Keccak256Hash(pkg).Hex())
	versioned := pkg[:contractsEnvelopeLength]

	args := v3Argument(t)
	values, err := args.Unpack(versioned)
	require.NoError(t, err)
	again, err := args.Pack(values[0])
	require.NoError(t, err)
	require.Equal(t, versioned, again, "the version 3 layout, field for field")
	v, ok := abi.ConvertType(values[0], new(v3Envelope)).(*v3Envelope)
	require.True(t, ok)
	require.Equal(t, int64(3), v.Version.Int64(), "the vector is version 3")
	assert.Equal(t, uint64(1), v.SequencePosition)
	assert.Equal(t, csp.KindPayment, v.InstructionKind)
	assert.Equal(t, common.Hash(v.AccountHash), accountHash(t, v.SourceId, contractsAccountAddress))

	e := csp.Envelope{
		AccountIndex:       v.AccountIndex,
		EligibleGeneration: v.EligibleGeneration,
		PaymentCount:       v.PaymentCount,
		BlockReference: csp.BlockReference{
			BlockHash:      crypto.Keccak256Hash([]byte("reference block")),
			Height:         101,
			MedianTimePast: 1_750_000_000,
			RateSatPerKvB:  1000,
		},
		RawUnsignedTx: v.RawUnsignedTx,
		Escrow:        v.Escrow,
		SpentEscrows:  []escrow.Terms{},
		PublicKeys:    v.PublicKeys,
		Threshold:     v.Threshold,
	}
	tx, err := e.Tx()
	require.NoError(t, err)
	require.Len(t, tx.TxIn, len(v.Inputs), "one envelope input per transaction input")
	for i, in := range v.Inputs {
		assert.Equal(t, wire.OutPoint{Hash: in.Txid, Index: in.Vout}, tx.TxIn[i].PreviousOutPoint, "inputs[%d]'s outpoint", i)
		assert.Zero(t, in.EscrowCreatePosition, "inputs[%d] is a funding coin", i)
		e.Inputs = append(e.Inputs, csp.Input{
			ValueSat: in.ValueSat, Chain: in.Chain, Index: in.Index, EscrowCreatePosition: in.EscrowCreatePosition,
		})
	}

	c, err := e.Commitment()
	require.NoError(t, err)
	assert.Equal(t, v.AnchorIndex, c.AnchorIndex, "the anchor input 0 spends")
	assert.Equal(t, v.Nonce, c.Nonce, "the nonce output [2] carries")

	enc, err := e.Encode()
	require.NoError(t, err, "the contracts' envelope vector is refused")
	assert.Len(t, enc, contractsCurrentLength)
	assert.Equal(t, contractsEnvelopeKeccak, crypto.Keccak256Hash(enc).Hex())
	got, err := csp.Decode(enc)
	require.NoError(t, err)
	require.Equal(t, e, got)
	for i, k := range got.PublicKeys {
		assert.Len(t, k, account.SerializedXpubLen, "publicKeys[%d]", i)
	}
	ct, err := got.CoinType()
	require.NoError(t, err)
	assert.Equal(t, account.CoinTypeTestnet, ct)
}

// proposerKey is the key the tests sign packages with, and proposer its address.
var (
	proposerKey, _ = crypto.HexToECDSA("4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318")
	proposer       = crypto.PubkeyToAddress(proposerKey.PublicKey)
)

// packageOf returns e's package: its encoding followed by proposerKey's signature over
// e.SignHash(chainID).
func packageOf(t *testing.T, e csp.Envelope, chainID uint64) []byte {
	t.Helper()
	h, err := e.SignHash(chainID)
	require.NoError(t, err)
	sig, err := crypto.Sign(accounts.TextHash(h[:]), proposerKey)
	require.NoError(t, err)
	raw, err := e.Package(sig)
	require.NoError(t, err)
	return raw
}

// TestEnvelopePackageAndSigner checks that Package appends the signature to the encoding and that
// Signer recovers the proposer only on the chain signed for. A short signature, a V of 27 or 28 and
// the high-S form of a valid signature are refused.
func TestEnvelopePackageAndSigner(t *testing.T) {
	e := sample()
	h, err := e.SignHash(testChainID)
	require.NoError(t, err)
	sig, err := crypto.Sign(accounts.TextHash(h[:]), proposerKey)
	require.NoError(t, err)

	raw, err := e.Package(sig)
	require.NoError(t, err)
	encoded, err := e.Encode()
	require.NoError(t, err)
	assert.Equal(t, append(encoded, sig...), raw)

	signer, err := e.Signer(sig, testChainID)
	require.NoError(t, err)
	assert.Equal(t, proposer, signer)

	signer, err = e.Signer(sig, testChainID+1)
	require.NoError(t, err)
	assert.NotEqual(t, proposer, signer, "a signature for another chain")
	_, err = e.Package(sig[:csp.ProposerSigLen-1])
	assert.ErrorContains(t, err, "signature must be 65 bytes")

	// V is crypto.Sign's 0 or 1; the Ethereum form 27 or 28 recovers no one.
	eth := append([]byte{}, sig...)
	eth[csp.ProposerSigLen-1] += 27
	_, err = e.Signer(eth, testChainID)
	assert.Error(t, err, "a signature with V in Ethereum's form")

	// (r, N-s, V^1) recovers the same key but is not canonical.
	highS := append([]byte{}, sig...)
	s := new(big.Int).SetBytes(sig[32:64])
	new(big.Int).Sub(crypto.S256().Params().N, s).FillBytes(highS[32:64])
	highS[64] ^= 1
	pub, err := crypto.SigToPub(accounts.TextHash(h[:]), highS)
	require.NoError(t, err)
	require.Equal(t, proposer, crypto.PubkeyToAddress(*pub), "the high-S form recovers the proposer")
	_, err = e.Signer(highS, testChainID)
	assert.ErrorContains(t, err, "not canonical")
}

// TestSplitPackageReportsTheEnvelopesRefusal checks that SplitPackage reports the envelope's own
// refusal for a signed package whose envelope has a zero block reference.
func TestSplitPackageReportsTheEnvelopesRefusal(t *testing.T) {
	b, err := os.ReadFile("testdata/refusals/zero_block_reference.hex")
	require.NoError(t, err)
	env, err := hex.DecodeString(strings.Join(strings.Fields(string(b)), ""))
	require.NoError(t, err)
	_, _, err = csp.SplitPackage(append(env, make([]byte, csp.ProposerSigLen)...))
	require.ErrorContains(t, err, "reference block")
}

// TestSplitPackageRequiresTheSignature checks that SplitPackage splits an envelope's encoding
// followed by a ProposerSigLen-byte signature, and returns ErrUnsignedPackage for a bare envelope
// or a signature of the wrong length.
func TestSplitPackageRequiresTheSignature(t *testing.T) {
	e := sample()
	encoded, err := e.Encode()
	require.NoError(t, err)
	sig := bytes.Repeat([]byte{0x5a}, csp.ProposerSigLen)

	got, gotSig, err := csp.SplitPackage(append(append([]byte{}, encoded...), sig...))
	require.NoError(t, err)
	reencoded, err := got.Encode()
	require.NoError(t, err)
	assert.Equal(t, encoded, reencoded)
	assert.Equal(t, sig, gotSig)

	for name, raw := range map[string][]byte{
		"bare envelope":        encoded,
		"one byte short":       append(append([]byte{}, encoded...), sig[1:]...),
		"one byte over":        append(append(append([]byte{}, encoded...), sig...), 0x00),
		"shorter than the sig": sig[:10],
	} {
		_, _, err := csp.SplitPackage(raw)
		assert.ErrorIs(t, err, csp.ErrUnsignedPackage, name)
	}
}

// accountHash returns the account hash of accountAddress under sourceID.
func accountHash(t *testing.T, sourceID [32]byte, accountAddress string) common.Hash {
	t.Helper()
	h, err := walletpayments.AccountHash(sourceID, accountAddress)
	require.NoError(t, err)
	return h
}

// accountAddress returns the address of e's account, its anchor at external index 0, for net.
func accountAddress(t *testing.T, e csp.Envelope, net *chaincfg.Params) string {
	t.Helper()
	params, err := e.KeyParams()
	require.NoError(t, err)
	xpubs, err := account.DeriveAccountXpubs(e.PublicKeys, e.AccountIndex, params)
	require.NoError(t, err)
	script, _, err := account.DeriveScript(xpubs, int(e.Threshold), account.External, 0, params)
	require.NoError(t, err)
	a, err := utils.P2WSHAddress(script, net)
	require.NoError(t, err)
	return a.EncodeAddress()
}

// TestCheckAccount checks that CheckAccount accepts the hash of the account's address under the
// source for every network of the keys' coin, refuses another source, another account index and a
// network of another coin with ErrAccountMismatch, and reports keys that derive no address apart.
func TestCheckAccount(t *testing.T) {
	e := sample()
	var source [32]byte
	copy(source[:], "testBTC")
	for _, net := range []*chaincfg.Params{&chaincfg.RegressionNetParams, &chaincfg.TestNet3Params, &chaincfg.SigNetParams} {
		assert.NoError(t, e.CheckAccount(source, accountHash(t, source, accountAddress(t, e, net))), net.Name)
	}

	hash := accountHash(t, source, accountAddress(t, e, &chaincfg.RegressionNetParams))
	var other [32]byte
	copy(other[:], "BTC")
	assert.ErrorIs(t, e.CheckAccount(other, hash), csp.ErrAccountMismatch, "another source")

	second := e
	second.AccountIndex = 1
	assert.ErrorIs(t, second.CheckAccount(source, hash), csp.ErrAccountMismatch, "another account index")

	mainnet := accountHash(t, source, accountAddress(t, e, &chaincfg.MainNetParams))
	assert.ErrorIs(t, e.CheckAccount(source, mainnet), csp.ErrAccountMismatch, "a mainnet address")

	e.PublicKeys = nil
	err := e.CheckAccount(source, hash)
	require.Error(t, err, "no keys")
	assert.NotErrorIs(t, err, csp.ErrAccountMismatch, "no keys")
}
