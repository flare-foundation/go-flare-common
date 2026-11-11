package csp_test

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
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
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

// unsignedTx is the non-witness serialization of a version-3 transaction that
// spends inputs, in order, and pays one output.
func unsignedTx(inputs []csp.Input) []byte {
	tx := wire.NewMsgTx(3)
	for _, in := range inputs {
		h := chainhash.Hash(in.Txid)
		tx.AddTxIn(wire.NewTxIn(wire.NewOutPoint(&h, in.Vout), nil, nil))
	}
	tx.AddTxOut(wire.NewTxOut(1_000, []byte{txscript.OP_TRUE}))
	var buf bytes.Buffer
	if err := tx.SerializeNoWitness(&buf); err != nil {
		panic(err) // writing to a bytes.Buffer cannot fail
	}
	return buf.Bytes()
}

// sample returns a valid two-input payment envelope for a 2-of-3 regtest wallet.
func sample() csp.Envelope {
	inputs := []csp.Input{
		{Txid: [32]byte{0x11}, Vout: 0, ValueSat: 500_000_000, Chain: 0, Index: 0},
		{Txid: [32]byte{0x22}, Vout: 1, ValueSat: 1_000, Chain: 1, Index: 5},
	}
	return csp.Envelope{
		WalletId:           [32]byte([]byte("wallet-1\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")),
		SourceId:           [32]byte([]byte("BTC\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")),
		AccountIndex:       0,
		SequencePosition:   7,
		EligibleGeneration: 3,
		InstructionKind:    csp.KindPayment,
		PaymentCount:       2,
		AnchorIndex:        1,
		Nonce:              42,
		Attempt:            0,
		FeeReference:       csp.FeeReference{BlockHash: [32]byte{0x0f, 0xee}, Height: 880_000, RateSatPerKvB: 2_000},
		RawUnsignedTx:      unsignedTx(inputs),
		Inputs:             inputs,
		ProposerAddress:    common.HexToAddress("0xA11CE"),
		PublicKeys:         signerXpubs(3, account.CoinTypeTestnet, &chaincfg.RegressionNetParams),
		Threshold:          2,
		AccountHash:        csp.AccountHashOf([32]byte([]byte("BTC\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")), "bcrt1qanchor"),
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

// TestEveryFieldChangesTheHash checks that changing any single field, escrow terms, spent escrow
// terms and input fields included, changes Hash.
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
		"threshold":                  {mutate: func(e *csp.Envelope) { e.Threshold = 3 }},
		"publicKeys.order":           {mutate: func(e *csp.Envelope) { e.PublicKeys[0], e.PublicKeys[1] = e.PublicKeys[1], e.PublicKeys[0] }},
		"publicKeys.count":           {mutate: func(e *csp.Envelope) { e.PublicKeys = e.PublicKeys[:2] }},
		"walletId":                   {mutate: func(e *csp.Envelope) { e.WalletId[0] ^= 0xff }},
		"sourceId":                   {mutate: func(e *csp.Envelope) { e.SourceId[0] ^= 0xff }},
		"accountIndex":               {mutate: func(e *csp.Envelope) { e.AccountIndex = 1 }},
		"sequencePosition":           {mutate: func(e *csp.Envelope) { e.SequencePosition++ }},
		"eligibleGeneration":         {mutate: func(e *csp.Envelope) { e.EligibleGeneration++ }},
		"instructionKind":            {mutate: func(e *csp.Envelope) { e.InstructionKind = csp.KindConsolidation }},
		"paymentCount":               {mutate: func(e *csp.Envelope) { e.PaymentCount++ }},
		"anchorIndex":                {mutate: func(e *csp.Envelope) { e.AnchorIndex++ }},
		"nonce":                      {mutate: func(e *csp.Envelope) { e.Nonce++ }},
		"attempt":                    {mutate: func(e *csp.Envelope) { e.Attempt++ }},
		"feeReference.blockHash":     {mutate: func(e *csp.Envelope) { e.FeeReference.BlockHash[31] ^= 0xff }},
		"feeReference.height":        {mutate: func(e *csp.Envelope) { e.FeeReference.Height++ }},
		"feeReference.rate":          {mutate: func(e *csp.Envelope) { e.FeeReference.RateSatPerKvB++ }},
		"rawUnsignedTx":              {mutate: func(e *csp.Envelope) { e.RawUnsignedTx[len(e.RawUnsignedTx)-1] ^= 0x01 }}, // the locktime
		"input.txid":                 {mutate: func(e *csp.Envelope) { e.Inputs[0].Txid[3] ^= 0xff }},
		"input.vout":                 {mutate: func(e *csp.Envelope) { e.Inputs[0].Vout++ }},
		"input.valueSat":             {mutate: func(e *csp.Envelope) { e.Inputs[0].ValueSat++ }},
		"input.chain":                {mutate: func(e *csp.Envelope) { e.Inputs[0].Chain = 1 }},
		"input.index":                {mutate: func(e *csp.Envelope) { e.Inputs[0].Index++ }},
		"input.escrowCreatePosition": {setup: withEscrowInput, mutate: func(e *csp.Envelope) { e.Inputs[1].EscrowCreatePosition = 4 }},
		"input.count":                {mutate: func(e *csp.Envelope) { e.Inputs = e.Inputs[:1] }},
		"proposerAddress":            {mutate: func(e *csp.Envelope) { e.ProposerAddress = common.HexToAddress("0xB0B") }},
		"accountHash":                {mutate: func(e *csp.Envelope) { e.AccountHash[0] ^= 0xff }},
		"escrow.preimageHash":        {setup: withEscrow, mutate: func(e *csp.Envelope) { e.Escrow.PreimageHash[0] ^= 0xff }},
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
				// Keep the transaction spending exactly the envelope's inputs.
				mutated.RawUnsignedTx = unsignedTx(mutated.Inputs)
			}

			want, err := base.Hash(testChainID)
			require.NoError(t, err)
			got, err := mutated.Hash(testChainID)
			require.NoError(t, err)
			assert.NotEqual(t, want, got, "%s is not committed to", name)
		})
	}
}

// TestInputOrderIsCommitted checks that Validate refuses inputs swapped without the transaction,
// and that swapping them in both changes Hash.
func TestInputOrderIsCommitted(t *testing.T) {
	a := sample()
	b := sample()
	b.Inputs[0], b.Inputs[1] = b.Inputs[1], b.Inputs[0]
	require.ErrorContains(t, b.Validate(), "the transaction spends")

	b.RawUnsignedTx = unsignedTx(b.Inputs)
	ha, err := a.Hash(testChainID)
	require.NoError(t, err)
	hb, err := b.Hash(testChainID)
	require.NoError(t, err)
	require.NotEqual(t, ha, hb, "swapping two inputs left the hash unchanged - input order is not committed")
}

// TestValidateHoldsTheTransactionToTheInputs checks that Validate refuses a transaction that does
// not parse, has trailing bytes, spends other outpoints than Inputs or one outpoint twice, and
// inputs totalling more than the money supply. At exactly the supply it passes, and TxID is the
// transaction's hash.
func TestValidateHoldsTheTransactionToTheInputs(t *testing.T) {
	maxSat := uint64(btcutil.MaxSatoshi)
	cases := map[string]struct {
		mutate func(*csp.Envelope)
		reason string
	}{
		"unparseable":    {func(e *csp.Envelope) { e.RawUnsignedTx = []byte{0x03, 0x00, 0x00, 0x00, 0x01, 0xde, 0xad} }, "decoding unsigned transaction"},
		"trailing bytes": {func(e *csp.Envelope) { e.RawUnsignedTx = append(e.RawUnsignedTx, 0x00) }, "trailing bytes"},
		"another outpoint": {func(e *csp.Envelope) {
			e.RawUnsignedTx = unsignedTx([]csp.Input{e.Inputs[0], {Txid: [32]byte{0x99}, Vout: 1}})
		}, "the transaction spends"},
		"another vout": {func(e *csp.Envelope) {
			e.RawUnsignedTx = unsignedTx([]csp.Input{e.Inputs[0], {Txid: e.Inputs[1].Txid, Vout: 7}})
		}, "the transaction spends"},
		"fewer inputs": {func(e *csp.Envelope) { e.RawUnsignedTx = unsignedTx(e.Inputs[:1]) }, "spends 1 inputs"},
		"an outpoint twice": {func(e *csp.Envelope) {
			e.Inputs[1].Txid, e.Inputs[1].Vout = e.Inputs[0].Txid, e.Inputs[0].Vout
			e.RawUnsignedTx = unsignedTx(e.Inputs)
		}, "already spends"},
		"value above the supply":  {func(e *csp.Envelope) { e.Inputs[1].ValueSat = maxSat + 1 }, "total more than"},
		"values above the supply": {func(e *csp.Envelope) { e.Inputs[0].ValueSat, e.Inputs[1].ValueSat = maxSat, 1 }, "total more than"},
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
	h1, err := e.Hash(1)
	require.NoError(t, err)
	h2, err := e.Hash(2)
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
		"bad chain value": func(e *csp.Envelope) { e.Inputs[0].Chain = 2 },

		// Sequence positions start at 1.
		"position 0": func(e *csp.Envelope) { e.SequencePosition = 0 },

		// The contract's InstructionKind has three members.
		"unknown instruction kind": func(e *csp.Envelope) { e.InstructionKind = csp.KindEscrowCreate + 1 },

		"no account hash": func(e *csp.Envelope) { e.AccountHash = [32]byte{} },

		// An escrow input must be at the timeout coordinates, never input 0, spend a create no
		// other input spends, and have its terms in SpentEscrows, which holds nothing else.
		"escrow input elsewhere": func(e *csp.Envelope) {
			e.SpentEscrows = []escrow.Terms{escrowTerms()}
			e.Inputs[1] = csp.Input{Txid: [32]byte{0x22}, Vout: 1, ValueSat: 1_000, Chain: 1, Index: 5, EscrowCreatePosition: 3}
		},
		"escrow input without terms": func(e *csp.Envelope) {
			e.Inputs[1] = csp.Input{Txid: [32]byte{0x22}, Vout: 1, ValueSat: 1_000, Chain: 1, Index: 0, EscrowCreatePosition: 3}
		},
		"escrow input as the anchor": func(e *csp.Envelope) {
			e.SpentEscrows = []escrow.Terms{escrowTerms()}
			e.Inputs[0] = csp.Input{Txid: [32]byte{0x11}, ValueSat: 1_000, Chain: 1, Index: 0, EscrowCreatePosition: 3}
		},
		"spent escrow terms without an escrow input": func(e *csp.Envelope) {
			e.SpentEscrows = []escrow.Terms{escrowTerms()}
		},
		"one create spent twice": func(e *csp.Envelope) {
			e.SpentEscrows = []escrow.Terms{escrowTerms(), escrowTerms()}
			e.Inputs[1] = csp.Input{Txid: [32]byte{0x22}, Vout: 1, ValueSat: 1_000, Chain: 1, Index: 0, EscrowCreatePosition: 3}
			e.Inputs = append(e.Inputs, csp.Input{Txid: [32]byte{0x33}, Vout: 1, ValueSat: 1_000, Chain: 1, Index: 0, EscrowCreatePosition: 3})
			e.RawUnsignedTx = unsignedTx(e.Inputs)
		},
		"short counterparty key": func(e *csp.Envelope) {
			e.Escrow = escrowTerms()
			e.Escrow.CounterpartyPubKey = e.Escrow.CounterpartyPubKey[:32]
		},
		"short spent counterparty key": func(e *csp.Envelope) {
			e.SpentEscrows = []escrow.Terms{escrowTerms()}
			e.SpentEscrows[0].CounterpartyPubKey = e.SpentEscrows[0].CounterpartyPubKey[:32]
			e.Inputs[1] = csp.Input{Txid: [32]byte{0x22}, Vout: 1, ValueSat: 1_000, Chain: 1, Index: 0, EscrowCreatePosition: 3}
		},

		// Every fee reference field is required.
		"no fee reference block":  func(e *csp.Envelope) { e.FeeReference.BlockHash = [32]byte{} },
		"no fee reference height": func(e *csp.Envelope) { e.FeeReference.Height = 0 },
		"no fee reference rate":   func(e *csp.Envelope) { e.FeeReference.RateSatPerKvB = 0 },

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

// TestEscrowInputsAtTheTimeoutCoordinates checks that Validate accepts a payment spending two
// escrows of different creates at the timeout coordinates, each with its terms.
func TestEscrowInputsAtTheTimeoutCoordinates(t *testing.T) {
	e := sample()
	e.SpentEscrows = []escrow.Terms{escrowTerms(), escrowTerms()}
	e.Inputs[1] = csp.Input{Txid: [32]byte{0x22}, Vout: 1, ValueSat: 1_000,
		Chain: uint8(escrow.TimeoutChain), Index: escrow.TimeoutIndex, EscrowCreatePosition: 3}
	e.Inputs = append(e.Inputs, csp.Input{Txid: [32]byte{0x33}, Vout: 0, ValueSat: 2_000,
		Chain: uint8(escrow.TimeoutChain), Index: escrow.TimeoutIndex, EscrowCreatePosition: 4})
	e.RawUnsignedTx = unsignedTx(e.Inputs)
	require.NoError(t, e.Validate())
}

// TestAccountHashOf checks AccountHashOf, keccak256(abi.encode(bytes32, string)) as the diamond's
// toAccountHash computes it, against accountHashVector.
func TestAccountHashOf(t *testing.T) {
	var source [32]byte
	copy(source[:], "BTC")
	got := csp.AccountHashOf(source, "bcrt1qanchor")
	assert.Equal(t, accountHashVector, got.Hex())
}

// accountHashVector is the account hash of source "BTC" and account bcrt1qanchor, computed with
//
//	cast keccak $(cast abi-encode "f(bytes32,string)" \
//	  0x4254430000000000000000000000000000000000000000000000000000000000 bcrt1qanchor)
const accountHashVector = "0x310e3b504099b279d5502b9e89f0691ed9a56286e3e799185ca5d9a5c4b76524"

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
	var wallet [32]byte
	for i := range wallet {
		wallet[i] = 0x11
	}
	var source [32]byte
	copy(source[:], "BTC")
	inputs := []csp.Input{
		{Txid: [32]byte{0x21}, Vout: 2, ValueSat: 50_000, Chain: 0, Index: 5},
		{Txid: [32]byte{0x22}, Vout: 1, ValueSat: 40_000, Chain: 1, Index: 0, EscrowCreatePosition: 900},
	}
	return csp.Envelope{
		WalletId:           wallet,
		SourceId:           source,
		AccountIndex:       7,
		SequencePosition:   1001,
		EligibleGeneration: 17,
		InstructionKind:    csp.KindEscrowCreate,
		PaymentCount:       6,
		AnchorIndex:        5,
		Nonce:              42,
		Attempt:            1,
		FeeReference:       csp.FeeReference{BlockHash: feeReferenceBlock(), Height: 900_123, RateSatPerKvB: 3_456},
		RawUnsignedTx:      unsignedTx(inputs),
		Inputs:             inputs,
		ProposerAddress:    common.HexToAddress("0x00000000000000000000000000000000000A11CE"),
		Escrow:             escrowTerms(),
		SpentEscrows:       []escrow.Terms{spentEscrowTerms()},
		PublicKeys:         signerXpubs(4, account.CoinTypeTestnet, &chaincfg.RegressionNetParams),
		Threshold:          2,
		AccountHash:        [32]byte{0x44, 0x55},
	}
}

// feeReferenceBlock is a block hash in internal byte order whose two ends
// differ, so a reversal to display order would show.
func feeReferenceBlock() [32]byte {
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
//	f((bytes32,bytes32,uint32,uint64,uint64,uint8,uint32,uint32,uint64,uint32,
//	   (bytes32,uint32,uint64),bytes,(bytes32,uint32,uint64,uint8,uint32,uint64)[],
//	   address,(bytes32,bytes,uint64),(bytes32,bytes,uint64)[],bytes[],uint64,bytes32))
//
// layoutVectorKeccak is keccak256 of the encoding, and layoutVectorProposalHex is the proposal
// hash, `cast keccak` over abi.encode(CSP_PROPOSAL, 31337, keccak256(encoding)).
const (
	layoutVectorFile        = "testdata/envelope_layout.hex"
	layoutVectorKeccak      = "0xe1bbef8bc6e2369b4d6696f84c3389bf18c3582c5c10db728fcd543e04d0235f"
	layoutVectorProposalHex = "0xc8708e09dba930d4d388d3f3b3eee580059c7da9ff7ec9e3148f433ba2ab25e7"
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
		{"walletId", static(e.WalletId[:])},
		{"sourceId", static(e.SourceId[:])},
		{"accountIndex", static(word(7))},
		{"sequencePosition", static(word(1001))},
		{"eligibleGeneration", static(word(17))},
		{"instructionKind", static(word(2))},
		{"paymentCount", static(word(6))},
		{"anchorIndex", static(word(5))},
		{"nonce", static(word(42))},
		{"attempt", static(word(1))},
		// A static tuple's words sit in the head, in place.
		{"feeReference.blockHash", static(e.FeeReference.BlockHash[:])},
		{"feeReference.height", static(word(900_123))},
		{"feeReference.rateSatPerKvB", static(word(3_456))},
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
			// Each input is a static tuple of six words, encoded in place.
			assert.Equal(t, e.Inputs[0].Txid[:], at(t, off+32), "inputs[0].txid")
			assert.Equal(t, word(900), at(t, off+32+6*32+5*32), "inputs[1].escrowCreatePosition")
		}},
		{"proposerAddress", static(common.LeftPadBytes(e.ProposerAddress[:], 32))},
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
		{"accountHash", static(e.AccountHash[:])},
	}

	for i, f := range fields {
		t.Run(fmt.Sprintf("%02d_%s", i+1, f.name), func(t *testing.T) { f.check(t, head(t, i), i) })
	}
	// The first tail, rawUnsignedTx's, begins where the head of len(fields) words ends.
	assert.Equal(t, 32*len(fields), tail(t, 13), "the tuple head is not %d words: a field was added or dropped", len(fields))

	// The whole encoding against the layout vector.
	golden, err := os.ReadFile(layoutVectorFile)
	require.NoError(t, err)
	want, err := hex.DecodeString(strings.Join(strings.Fields(string(golden)), ""))
	require.NoError(t, err)
	require.Equal(t, want, enc, "the encoding moved off %s", layoutVectorFile)
	assert.Equal(t, layoutVectorKeccak, crypto.Keccak256Hash(enc).Hex())
	h, err := e.Hash(testChainID)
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

// TestInstructionKinds checks that the kind constants are the values of the contract's
// ICspInstructions.InstructionKind: PAYMENT, CONSOLIDATION, ESCROW_CREATE.
func TestInstructionKinds(t *testing.T) {
	assert.Equal(t, []uint8{0, 1, 2}, []uint8{csp.KindPayment, csp.KindConsolidation, csp.KindEscrowCreate})
}

// TestValidateRefusesAKeyOffTheCurve checks that Validate refuses a signer key whose X coordinate
// is not on the curve.
func TestValidateRefusesAKeyOffTheCurve(t *testing.T) {
	e := sample()
	e.PublicKeys[0] = withBytesAt(e.PublicKeys[0], 46, bytes.Repeat([]byte{0xff}, 32)...) // x above the field prime
	assert.ErrorContains(t, e.Validate(), "publicKeys: reading the coin of key 0: parsing")
}

// contractsPackageVectorFile holds flare-smart-contracts-v2's BtcEnvelope package vector
// (test-forge/unit/tee/structs/BtcEnvelope.t.sol, `_package()`): an envelope followed by the
// proposer's 65-byte signature, with keys in their 78-byte serialization. The envelope's head
// carries a version word after the tuple offset and no fee reference. contractsPackageHash is the
// package's keccak256 and contractsEnvelopeLength the envelope's length in bytes.
const (
	contractsPackageVectorFile = "testdata/contracts_btc_envelope_v3_package.hex"
	contractsPackageHash       = "0x4333e2f2b90446877a32ec0f7ebdda56a2efb00db0e98acff86de9286f5c8de2"
	contractsEnvelopeLength    = 1760
)

// TestDecodesTheContractsEnvelopeVector checks that Decode accepts the contracts' vector converted
// as BtcEnvelope.t.sol converts it: the version and walletRegistry words removed, three fee
// reference words inserted after attempt and the spentEscrows offset after escrow, each head offset
// raised by 64, publicKeys' by 96, and the empty spentEscrows tail inserted before publicKeys' tail.
// Each decoded key is 78 bytes.
func TestDecodesTheContractsEnvelopeVector(t *testing.T) {
	raw, err := os.ReadFile(contractsPackageVectorFile)
	require.NoError(t, err)
	pkg, err := hex.DecodeString(strings.Join(strings.Fields(string(raw)), ""))
	require.NoError(t, err)
	require.Equal(t, contractsPackageHash, crypto.Keccak256Hash(pkg).Hex())
	versioned := pkg[:contractsEnvelopeLength]
	require.Equal(t, word(3), versioned[32:64], "the vector is version 3")

	// The vector's head is 19 words, the version word first; attempt is word 10, words 11, 12, 14
	// and 15 are offsets, and word 17 is walletRegistry.
	const fields, attempt, escrowField, publicKeys, walletRegistry = 19, 10, 14, 15, 17
	feeBlock := crypto.Keccak256Hash([]byte("fee reference block"))
	envelope := make([]byte, len(versioned)+96)
	copy(envelope, word(32))
	for f := 1; f < fields; f++ {
		if f == walletRegistry {
			continue
		}
		v := versioned[32+32*f : 64+32*f]
		slot := f
		switch {
		case f > walletRegistry:
			slot = f + 3
		case f > escrowField:
			slot = f + 4
		case f > attempt:
			slot = f + 3
		}
		switch f {
		case 11, 12, escrowField:
			v = word(binary.BigEndian.Uint64(v[24:]) + 64)
		case publicKeys:
			v = word(binary.BigEndian.Uint64(v[24:]) + 96)
		}
		copy(envelope[32*slot:], v)
	}
	// The fee reference BtcEnvelope.t.sol inserts.
	copy(envelope[32*(attempt+1):], feeBlock[:])
	copy(envelope[32*(attempt+2):], word(101))
	copy(envelope[32*(attempt+3):], word(1000))
	// spentEscrows' offset is where publicKeys' tail was; its tail, one zero word, lies before it.
	publicKeysOffset := binary.BigEndian.Uint64(versioned[32+32*publicKeys+24 : 64+32*publicKeys])
	copy(envelope[32*(escrowField+4):], word(publicKeysOffset+64))
	publicKeysTail := 32 + int(publicKeysOffset)
	copy(envelope[32+32*fields+64:], versioned[32+32*fields:publicKeysTail])
	copy(envelope[publicKeysTail+96:], versioned[publicKeysTail:])

	e, err := csp.Decode(envelope)
	require.NoError(t, err, "the contracts' envelope vector is refused")
	assert.Equal(t, uint64(1), e.SequencePosition)
	assert.Equal(t, csp.KindPayment, e.InstructionKind)
	assert.Equal(t, [32]byte(feeBlock), e.FeeReference.BlockHash)
	assert.Empty(t, e.SpentEscrows, "the vector spends no escrow")
	for i, in := range e.Inputs {
		assert.Zero(t, in.EscrowCreatePosition, "inputs[%d] is a funding coin", i)
	}
	require.NotEmpty(t, e.PublicKeys)
	for i, k := range e.PublicKeys {
		assert.Len(t, k, account.SerializedXpubLen, "publicKeys[%d]", i)
	}
	ct, err := e.CoinType()
	require.NoError(t, err)
	assert.Equal(t, account.CoinTypeTestnet, ct)
}
