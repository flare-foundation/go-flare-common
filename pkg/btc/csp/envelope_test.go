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

const testChainID = 31337

// signerXpubs returns n distinct wallet-level keys at m/87'/coinType' as the
// registry publishes them, Base58Check text — the form an envelope carries.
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
		out[i] = []byte(pub.String())
	}
	return out
}

// serialization is the 78-byte BIP-32 serialization a Base58Check extended
// key carries, without its checksum.
func serialization(key []byte) []byte {
	b := base58.Decode(string(key))
	return b[:len(b)-4]
}

// withBytesAt returns key, a Base58Check extended key, with b written at off
// in its serialization and the checksum made to match.
func withBytesAt(key []byte, off int, b ...byte) []byte {
	raw := serialization(key)
	copy(raw[off:], b)
	return []byte(base58.Encode(append(raw, chainhash.DoubleHashB(raw)[:4]...)))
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
		WalletRegistry:     common.HexToAddress("0x7EE"),
		AccountHash:        csp.AccountHashOf([32]byte([]byte("BTC\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")), "bcrt1qanchor"),
	}
}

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

// Every field must reach the hash. A field that silently does not is a field an
// adversary can vary freely while the proposal still verifies.
func TestEveryFieldChangesTheHash(t *testing.T) {
	withEscrow := func(e *csp.Envelope) { e.Escrow = escrowTerms() }
	withEscrowInput := func(e *csp.Envelope) {
		e.Escrow = escrowTerms()
		e.Inputs[1].Chain, e.Inputs[1].Index = uint8(escrow.TimeoutChain), escrow.TimeoutIndex
	}
	cases := map[string]struct {
		setup  func(*csp.Envelope) // applied to both envelopes compared
		mutate func(*csp.Envelope)
	}{
		"threshold":              {mutate: func(e *csp.Envelope) { e.Threshold = 3 }},
		"publicKeys.order":       {mutate: func(e *csp.Envelope) { e.PublicKeys[0], e.PublicKeys[1] = e.PublicKeys[1], e.PublicKeys[0] }},
		"publicKeys.count":       {mutate: func(e *csp.Envelope) { e.PublicKeys = e.PublicKeys[:2] }},
		"walletId":               {mutate: func(e *csp.Envelope) { e.WalletId[0] ^= 0xff }},
		"sourceId":               {mutate: func(e *csp.Envelope) { e.SourceId[0] ^= 0xff }},
		"accountIndex":           {mutate: func(e *csp.Envelope) { e.AccountIndex = 1 }},
		"sequencePosition":       {mutate: func(e *csp.Envelope) { e.SequencePosition++ }},
		"eligibleGeneration":     {mutate: func(e *csp.Envelope) { e.EligibleGeneration++ }},
		"instructionKind":        {mutate: func(e *csp.Envelope) { e.InstructionKind = csp.KindConsolidation }},
		"paymentCount":           {mutate: func(e *csp.Envelope) { e.PaymentCount++ }},
		"anchorIndex":            {mutate: func(e *csp.Envelope) { e.AnchorIndex++ }},
		"nonce":                  {mutate: func(e *csp.Envelope) { e.Nonce++ }},
		"attempt":                {mutate: func(e *csp.Envelope) { e.Attempt++ }},
		"feeReference.blockHash": {mutate: func(e *csp.Envelope) { e.FeeReference.BlockHash[31] ^= 0xff }},
		"feeReference.height":    {mutate: func(e *csp.Envelope) { e.FeeReference.Height++ }},
		"feeReference.rate":      {mutate: func(e *csp.Envelope) { e.FeeReference.RateSatPerKvB++ }},
		"rawUnsignedTx":          {mutate: func(e *csp.Envelope) { e.RawUnsignedTx[len(e.RawUnsignedTx)-1] ^= 0x01 }}, // the locktime
		"input.txid":             {mutate: func(e *csp.Envelope) { e.Inputs[0].Txid[3] ^= 0xff }},
		"input.vout":             {mutate: func(e *csp.Envelope) { e.Inputs[0].Vout++ }},
		"input.valueSat":         {mutate: func(e *csp.Envelope) { e.Inputs[0].ValueSat++ }},
		"input.chain":            {mutate: func(e *csp.Envelope) { e.Inputs[0].Chain = 1 }},
		"input.index":            {mutate: func(e *csp.Envelope) { e.Inputs[0].Index++ }},
		"input.isEscrow":         {setup: withEscrowInput, mutate: func(e *csp.Envelope) { e.Inputs[1].IsEscrow = true }},
		"input.count":            {mutate: func(e *csp.Envelope) { e.Inputs = e.Inputs[:1] }},
		"proposerAddress":        {mutate: func(e *csp.Envelope) { e.ProposerAddress = common.HexToAddress("0xB0B") }},
		"walletRegistry":         {mutate: func(e *csp.Envelope) { e.WalletRegistry = common.HexToAddress("0xC057") }},
		"accountHash":            {mutate: func(e *csp.Envelope) { e.AccountHash[0] ^= 0xff }},
		"escrow.preimageHash":    {setup: withEscrow, mutate: func(e *csp.Envelope) { e.Escrow.PreimageHash[0] ^= 0xff }},
		"escrow.counterpartyPubKey": {setup: withEscrow, mutate: func(e *csp.Envelope) {
			e.Escrow.CounterpartyPubKey = append([]byte{0x03}, e.Escrow.CounterpartyPubKey[1:]...)
		}},
		"escrow.expiresAt": {setup: withEscrow, mutate: func(e *csp.Envelope) { e.Escrow.ExpiresAt++ }},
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
				// The transaction spends exactly the inputs the envelope describes.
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

// The order of the inputs is the transaction's, and it is committed: swapping
// two inputs alone is refused, and swapping them in the transaction too is a
// different proposal.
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

// The transaction must parse, alone, and spend exactly the inputs the envelope
// describes, whose values stay within the money supply. Then Txid, the
// commitment and every sighash are defined.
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
		"fewer inputs":            {func(e *csp.Envelope) { e.RawUnsignedTx = unsignedTx(e.Inputs[:1]) }, "spends 1 inputs"},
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

// A proposal for one network must not verify on another.
func TestChainIDSeparatesTheHash(t *testing.T) {
	e := sample()
	h1, err := e.Hash(1)
	require.NoError(t, err)
	h2, err := e.Hash(2)
	require.NoError(t, err)
	require.NotEqual(t, h1, h2, "the same envelope hashed identically on two chains")
}

func TestDecodeRejectsTrailingBytes(t *testing.T) {
	b, err := sample().Encode()
	require.NoError(t, err)
	_, err = csp.Decode(append(b, 0x00))
	require.Error(t, err, "trailing bytes were accepted - two byte strings would decode to one message")
}

func TestValidateRejectsUnusableEnvelopes(t *testing.T) {
	cases := map[string]func(*csp.Envelope){
		"no inputs":       func(e *csp.Envelope) { e.Inputs = nil },
		"empty tx":        func(e *csp.Envelope) { e.RawUnsignedTx = nil },
		"bad chain value": func(e *csp.Envelope) { e.Inputs[0].Chain = 2 },

		// Positions start at 1; 0 means "none" wherever the channel reads one.
		"position 0": func(e *csp.Envelope) { e.SequencePosition = 0 },

		// The contract's InstructionKind has four members.
		"unknown instruction kind": func(e *csp.Envelope) { e.InstructionKind = csp.KindEscrowReclaim + 1 },

		// The account in the chain's terms.
		"no wallet registry": func(e *csp.Envelope) { e.WalletRegistry = common.Address{} },
		"no account hash":    func(e *csp.Envelope) { e.AccountHash = [32]byte{} },

		// An escrow input is at the timeout branch's fixed coordinates, and
		// needs the terms to rebuild its script.
		"escrow input elsewhere": func(e *csp.Envelope) {
			e.Escrow = escrowTerms()
			e.Inputs[1] = csp.Input{Txid: [32]byte{0x22}, Vout: 1, ValueSat: 1_000, Chain: 1, Index: 5, IsEscrow: true}
		},
		"escrow input without terms": func(e *csp.Envelope) {
			e.Inputs[1] = csp.Input{Txid: [32]byte{0x22}, Vout: 1, ValueSat: 1_000, Chain: 1, Index: 0, IsEscrow: true}
		},
		"escrow input as the anchor": func(e *csp.Envelope) {
			e.Escrow = escrowTerms()
			e.Inputs[0] = csp.Input{Txid: [32]byte{0x11}, ValueSat: 1_000, Chain: 1, Index: 0, IsEscrow: true}
		},
		"short counterparty key": func(e *csp.Envelope) {
			e.Escrow = escrowTerms()
			e.Escrow.CounterpartyPubKey = e.Escrow.CounterpartyPubKey[:32]
		},

		// A transaction is judged against the fee reference it names.
		"no fee reference block":  func(e *csp.Envelope) { e.FeeReference.BlockHash = [32]byte{} },
		"no fee reference height": func(e *csp.Envelope) { e.FeeReference.Height = 0 },
		"no fee reference rate":   func(e *csp.Envelope) { e.FeeReference.RateSatPerKvB = 0 },

		// The wallet's shape.
		"no signers":        func(e *csp.Envelope) { e.PublicKeys = nil },
		"threshold zero":    func(e *csp.Envelope) { e.Threshold = 0 },
		"threshold above n": func(e *csp.Envelope) { e.Threshold = 4 },
		"more than 20":      func(e *csp.Envelope) { e.PublicKeys = signerXpubs(21, 1, &chaincfg.RegressionNetParams) },
		"duplicate signer":  func(e *csp.Envelope) { e.PublicKeys[2] = e.PublicKeys[0] },
		"truncated key":     func(e *csp.Envelope) { e.PublicKeys[0] = e.PublicKeys[0][:len(e.PublicKeys[0])-1] },
		"bad checksum": func(e *csp.Envelope) {
			e.PublicKeys[0] = []byte(base58.Encode(append(serialization(e.PublicKeys[0]), 0, 0, 0, 0)))
		},
		"raw serialization": func(e *csp.Envelope) { e.PublicKeys[0] = serialization(e.PublicKeys[0]) },
		"wrong depth":       func(e *csp.Envelope) { e.PublicKeys[1] = withBytesAt(e.PublicKeys[1], 4, 3) },
		"not a public key":  func(e *csp.Envelope) { e.PublicKeys[1] = withBytesAt(e.PublicKeys[1], 45, 0x00) },
	}
	for name, mutate := range cases {
		e := sample()
		mutate(&e)
		assert.Error(t, e.Validate(), "%s: Validate accepted it", name)
		_, err := e.Encode()
		assert.Error(t, err, "%s: Encode accepted it - Validate must gate Encode", name)
	}
}

// escrowTerms is a valid set of escrow terms.
func escrowTerms() escrow.Terms {
	return escrow.Terms{
		PreimageHash:       [32]byte{0x33},
		CounterpartyPubKey: append([]byte{0x02}, bytes.Repeat([]byte{0xcc}, 32)...),
		ExpiresAt:          1_900_000_000,
	}
}

// The escrow input passes at the fixed coordinates — the refusal above is
// about where it is, not that it is there.
func TestEscrowInputAtTheTimeoutCoordinates(t *testing.T) {
	e := sample()
	e.Escrow = escrowTerms()
	e.Inputs[1] = csp.Input{Txid: [32]byte{0x22}, Vout: 1, ValueSat: 1_000,
		Chain: uint8(escrow.TimeoutChain), Index: escrow.TimeoutIndex, IsEscrow: true}
	require.NoError(t, e.Validate())
}

// AccountHashOf is the diamond's toAccountHash: keccak256(abi.encode(bytes32,
// string)), checked against `cast keccak $(cast abi-encode "f(bytes32,string)"
// 0x4254430000000000000000000000000000000000000000000000000000000000
// bcrt1qanchor)`.
func TestAccountHashOf(t *testing.T) {
	var source [32]byte
	copy(source[:], "BTC")
	got := csp.AccountHashOf(source, "bcrt1qanchor")
	assert.Equal(t, accountHashVector, got.Hex())
}

const accountHashVector = "0x310e3b504099b279d5502b9e89f0691ed9a56286e3e799185ca5d9a5c4b76524"

// A signer is its public key up to sign. Each variant below carries
// PublicKeys[0]'s X coordinate under other serialized bytes Validate does not
// constrain, and is a valid key on its own; beside PublicKeys[0] it is the same
// key holder in a second slot. The negated variants flip the parity byte: -P,
// whose private key is the negation of P's.
func TestSignerIsThePublicKey(t *testing.T) {
	x0 := sample().PublicKeys[0]
	parity := serialization(x0)[45]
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

	// The converse: everything but the X coordinate equal to PublicKeys[0],
	// parity byte included, is a different signer.
	e := sample()
	e.PublicKeys[2] = withBytesAt(x0, 46, serialization(e.PublicKeys[2])[46:]...)
	require.NoError(t, e.Validate(), "two keys differing only in the X coordinate were refused")
}

// The keys are the registry's text, compared byte for byte, so XpubStrings is
// that text. A private key at the wallet level is refused: it would put a
// secret into a published hash preimage.
func TestPublicKeysAreTheRegistryText(t *testing.T) {
	e := sample()
	for i, s := range e.XpubStrings() {
		assert.Equal(t, string(e.PublicKeys[i]), s)
		key, err := hdkeychain.NewKeyFromString(s)
		require.NoError(t, err)
		assert.False(t, key.IsPrivate())
	}

	root, err := hdkeychain.NewMaster(make([]byte, 32), &chaincfg.RegressionNetParams)
	require.NoError(t, err)
	purpose, err := root.Derive(hdkeychain.HardenedKeyStart + 87)
	require.NoError(t, err)
	coin, err := purpose.Derive(hdkeychain.HardenedKeyStart + account.CoinTypeTestnet)
	require.NoError(t, err)
	e.PublicKeys[1] = []byte(coin.String())
	assert.ErrorContains(t, e.Validate(), "a private extended key")
}

// There is no coin-type field: the coin is the child number every key records
// for its last derivation step, m/87'/coin'.
func TestCoinTypeIsReadFromTheKeys(t *testing.T) {
	e := sample()
	for _, x := range e.PublicKeys {
		assert.Equal(t, 0x80000000+account.CoinTypeTestnet, binary.BigEndian.Uint32(serialization(x)[9:13]))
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

// withChildNumber returns copies of keys with their child number rewritten —
// the label a BIP-32 key carries for its last derivation step.
func withChildNumber(keys [][]byte, child uint32) [][]byte {
	out := make([][]byte, len(keys))
	for i, k := range keys {
		out[i] = withBytesAt(k, 9, binary.BigEndian.AppendUint32(nil, child)...)
	}
	return out
}

// Each refusal is asserted by its reason, so a case cannot pass by tripping
// over some other check first.
func TestCoinTypeRefusals(t *testing.T) {
	cases := map[string]struct {
		mutate func(*csp.Envelope)
		reason string
	}{
		// Every key individually valid, but not for one network.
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
		// A tpub whose child number says m/87'/0': the child number names the
		// coin, and the version bytes must be that coin's.
		"version bytes do not match the child number's coin": {
			func(e *csp.Envelope) {
				e.PublicKeys = signerXpubs(3, account.CoinTypeBitcoin, &chaincfg.RegressionNetParams)
			},
			"do not match coin type 0",
		},
		// And the converse: an xpub at m/87'/1'.
		"mainnet version bytes on a coin-1 key": {
			func(e *csp.Envelope) {
				e.PublicKeys = signerXpubs(3, account.CoinTypeTestnet, &chaincfg.MainNetParams)
			},
			"do not match coin type 1",
		},
		// m/87'/1 is not the wallet level: the coin step is hardened.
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

// layoutFixture populates EVERY field, escrow included, and gives each numeric
// field a value no other field has, so each word of the encoding can be traced
// to exactly one field and a swap of two fields shows.
func layoutFixture() csp.Envelope {
	var wallet [32]byte
	for i := range wallet {
		wallet[i] = 0x11
	}
	var source [32]byte
	copy(source[:], "BTC")
	inputs := []csp.Input{
		{Txid: [32]byte{0x21}, Vout: 2, ValueSat: 50_000, Chain: 0, Index: 5},
		{Txid: [32]byte{0x22}, Vout: 1, ValueSat: 40_000, Chain: 1, Index: 0, IsEscrow: true},
	}
	return csp.Envelope{
		WalletId:           wallet,
		SourceId:           source,
		AccountIndex:       7,
		SequencePosition:   1001,
		EligibleGeneration: 17,
		InstructionKind:    csp.KindEscrowReclaim,
		PaymentCount:       6,
		AnchorIndex:        5,
		Nonce:              42,
		Attempt:            1,
		FeeReference:       csp.FeeReference{BlockHash: feeReferenceBlock(), Height: 900_123, RateSatPerKvB: 3_456},
		RawUnsignedTx:      unsignedTx(inputs),
		Inputs:             inputs,
		ProposerAddress:    common.HexToAddress("0x00000000000000000000000000000000000A11CE"),
		Escrow:             escrowTerms(),
		PublicKeys:         signerXpubs(4, account.CoinTypeTestnet, &chaincfg.RegressionNetParams),
		Threshold:          2,
		WalletRegistry:     common.HexToAddress("0x00000000000000000000000000000000000C0FFE"),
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

// Decode(Encode(e)) is e, every field.
func TestRoundTripIsExact(t *testing.T) {
	e := layoutFixture()
	b, err := e.Encode()
	require.NoError(t, err)
	got, err := csp.Decode(b)
	require.NoError(t, err)
	require.Equal(t, e, got)
}

// The layout vector: layoutFixture's encoding, one 32-byte word per line,
// produced by Foundry's `cast abi-encode` (an ABI encoder independent of
// go-ethereum's) over the signature
//
//	f((bytes32,bytes32,uint32,uint64,uint64,uint8,uint32,uint32,uint64,uint32,
//	   (bytes32,uint32,uint64),bytes,(bytes32,uint32,uint64,uint8,uint32,bool)[],
//	   address,(bytes32,bytes,uint64),bytes[],uint64,address,bytes32))
//
// which is TeeStructs.BtcEnvelope. The proposal hash is `cast keccak` over
// abi.encode(CSP_PROPOSAL, 31337, keccak256(encoding)). Any other
// implementation of the envelope can check itself against these three.
const (
	layoutVectorFile        = "testdata/envelope_layout.hex"
	layoutVectorKeccak      = "0x3abf119a0efa6744c4a32f5d4566d53b50f5f9fd8ce8688779c17937fcfeaa8e"
	layoutVectorProposalHex = "0xa63fbef0918445cd9cc948baa241a3a480cc78269017141b4be2be5b6c714b34"
)

// TestEnvelopeLayout pins the tuple: every field in Envelope's order, with the
// fee reference a static tuple of three, encoded in place, and the escrow a
// dynamic tuple of three. A reorder, an insertion or a changed width fails
// here, naming the field, rather than as a proposal the other implementations
// never finalize.
func TestEnvelopeLayout(t *testing.T) {
	e := layoutFixture()
	enc, err := e.Encode()
	require.NoError(t, err)

	// abi.encode of one dynamic tuple opens with the tuple's offset; every
	// offset inside the tuple is relative to where the tuple starts.
	require.GreaterOrEqual(t, len(enc), 32)
	require.Equal(t, word(32), enc[:32], "the encoding does not open with the tuple offset 0x20")
	tuple := enc[32:]
	// Each helper takes the t of whichever (sub)test calls it: a require on
	// another test's t does not stop the caller.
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
		{"instructionKind", static(word(3))},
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
			assert.Equal(t, word(1), at(t, off+32+6*32+5*32), "inputs[1].isEscrow")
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
		{"publicKeys", func(t *testing.T, _ []byte, i int) {
			t.Helper()
			off := tail(t, i)
			require.Equal(t, word(uint64(len(e.PublicKeys))), at(t, off), "count")
			// Element offsets are relative to the array's first element. Each
			// key is its Base58Check text, 111 characters for a tpub.
			first := off + 32 + int(binary.BigEndian.Uint64(at(t, off+32)[24:]))
			assert.Equal(t, word(111), at(t, first), "publicKeys[0] length")
			assert.Equal(t, e.PublicKeys[0][:32], at(t, first+32), "publicKeys[0] bytes")
		}},
		{"threshold", static(word(2))},
		{"walletRegistry", static(common.LeftPadBytes(e.WalletRegistry[:], 32))},
		{"accountHash", static(e.AccountHash[:])},
	}

	for i, f := range fields {
		t.Run(fmt.Sprintf("%02d_%s", i+1, f.name), func(t *testing.T) { f.check(t, head(t, i), i) })
	}
	// The head is exactly one word per entry above: the first tail —
	// rawUnsignedTx's, since tails follow field order — begins where the head
	// ends.
	assert.Equal(t, 32*len(fields), tail(t, 13), "the tuple head is not %d words: a field was added or dropped", len(fields))

	// And the whole encoding, byte for byte, against the independent vector.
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

// refusalVectorDir holds encodings that every envelope decoder, in every
// language, must refuse. Each is a variant of the layout vector; README.md in
// that directory names what each one is.
const refusalVectorDir = "testdata/refusals"

// TestDecodeRefusesSharedVectors: there is no version, so canonical decoding
// is the only format guard, and these are the shapes it exists to catch.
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
			// And as a package: the signature split must not rescue it.
			_, _, err = csp.SplitPackage(append(b, make([]byte, csp.ProposerSigLen)...))
			require.Error(t, err, "%s decoded as a package", entry.Name())
		})
	}
	require.Equal(t, 6, n, "the refusal vectors in %s", refusalVectorDir)
}

// The kinds are the contract's ICspInstructions.InstructionKind, in order:
// PAYMENT, CONSOLIDATION, ESCROW_CREATE, ESCROW_RECLAIM.
func TestInstructionKinds(t *testing.T) {
	assert.Equal(t, []uint8{0, 1, 2, 3},
		[]uint8{csp.KindPayment, csp.KindConsolidation, csp.KindEscrowCreate, csp.KindEscrowReclaim})
}

// A signer key must be a point on the curve: one that is not can sign nothing,
// so a wallet naming it has fewer signers than it claims.
func TestValidateRefusesAKeyOffTheCurve(t *testing.T) {
	e := sample()
	e.PublicKeys[0] = withBytesAt(e.PublicKeys[0], 46, bytes.Repeat([]byte{0xff}, 32)...) // x above the field prime
	assert.ErrorContains(t, e.Validate(), "publicKeys[0]: parsing")
}
