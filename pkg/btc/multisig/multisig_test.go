package multisig_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/ecdsa"
	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/flare-foundation/go-flare-common/pkg/btc/multisig"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

var params = &chaincfg.RegressionNetParams

// wallet is a 2-of-3 whose private keys the test holds, so it can play all
// three signers.
type wallet struct {
	masters []*hdkeychain.ExtendedKey
	parents []string
	k       int
}

// newWallet builds an n-of-k wallet whose seeds depend on the SALT as well as
// the key index, so two wallets in one test are actually different. Without
// that they are byte-identical, and a test about "a key from another wallet"
// silently becomes a test about the same key twice.
func newWallet(t *testing.T, n, k int, salt byte) wallet {
	t.Helper()
	w := wallet{k: k}
	for i := range n {
		seed := make([]byte, 32)
		for j := range seed {
			seed[j] = byte(i*7+j+1) ^ salt
		}
		root, err := hdkeychain.NewMaster(seed, params)
		require.NoError(t, err)
		// The PUBLISHED level, m/87'/1' — what a signer registers and what an
		// envelope's PublicKeys carries.
		purpose, err := root.Derive(hdkeychain.HardenedKeyStart + 87)
		require.NoError(t, err)
		m, err := purpose.Derive(hdkeychain.HardenedKeyStart + account.CoinTypeTestnet)
		require.NoError(t, err)
		pub, err := m.Neuter()
		require.NoError(t, err)
		w.masters = append(w.masters, m)
		w.parents = append(w.parents, pub.String())
	}
	return w
}

// privKey derives signer i's private key for one address.
func (w wallet) privKey(t *testing.T, signer int, accountIndex uint32, chain account.Chain, index uint32) *btcec.PrivateKey {
	t.Helper()
	acct, err := w.masters[signer].Derive(accountIndex)
	require.NoError(t, err)
	ch, err := acct.Derive(uint32(chain))
	require.NoError(t, err)
	leaf, err := ch.Derive(index)
	require.NoError(t, err)
	priv, err := leaf.ECPrivKey()
	require.NoError(t, err)
	return priv
}

// spendable builds a one-input, one-output transaction spending the wallet's
// address at (chain, index), and the envelope that describes it.
func spendable(t *testing.T, w wallet, valueSat int64) (csp.Envelope, []byte) {
	t.Helper()
	acct, err := account.DeriveAccountXpubs(w.parents, 0, params)
	require.NoError(t, err)
	script, _, err := account.DeriveScript(acct, w.k, account.External, 0, params)
	require.NoError(t, err)

	prev := chainhash.Hash{0x11}
	tx := wire.NewMsgTx(3)
	tx.AddTxIn(wire.NewTxIn(wire.NewOutPoint(&prev, 0), nil, nil))
	tx.AddTxOut(wire.NewTxOut(valueSat-1000, []byte{0x51}))

	var buf []byte
	buf, err = serializeNoWitness(tx)
	require.NoError(t, err)

	return csp.Envelope{
		Threshold: uint64(w.k), PublicKeys: publicKeys(w.parents),
		AccountIndex: 0, RawUnsignedTx: buf,
		Inputs: []csp.Input{{
			Txid: [32]byte(prev), Vout: 0, ValueSat: uint64(valueSat),
			Chain: uint8(account.External), Index: 0,
		}},
	}, script
}

// publicKeys is parents as an envelope carries them: the Base58Check text, as
// bytes.
func publicKeys(parents []string) [][]byte {
	out := make([][]byte, len(parents))
	for i, p := range parents {
		out[i] = []byte(p)
	}
	return out
}

func serializeNoWitness(tx *wire.MsgTx) ([]byte, error) {
	var b []byte
	w := &sliceWriter{&b}
	if err := tx.SerializeNoWitness(w); err != nil {
		return nil, err
	}
	return b, nil
}

type sliceWriter struct{ b *[]byte }

func (s *sliceWriter) Write(p []byte) (int, error) { *s.b = append(*s.b, p...); return len(p), nil }

// signAll produces signer i's signature for every input of the transaction.
func signAll(t *testing.T, w wallet, env csp.Envelope, script []byte, signer int) multisig.Answer {
	t.Helper()
	tx, err := env.Tx()
	require.NoError(t, err)

	pk, err := utils.P2WSHScript(script)
	require.NoError(t, err)
	prevouts := txscript.NewMultiPrevOutFetcher(nil)
	for i, in := range env.Inputs {
		prevouts.AddPrevOut(tx.TxIn[i].PreviousOutPoint, wire.NewTxOut(int64(in.ValueSat), pk))
	}
	hashes := txscript.NewTxSigHashes(tx, prevouts)

	ans := multisig.Answer{Signer: signer}
	for i, in := range env.Inputs {
		sighash, herr := txscript.CalcWitnessSigHash(script, hashes, txscript.SigHashAll, tx, i, int64(in.ValueSat))
		require.NoError(t, herr)
		priv := w.privKey(t, signer, env.AccountIndex, account.Chain(in.Chain), in.Index)
		sig := signDER(priv, sighash)
		ans.Signatures = append(ans.Signatures, multisig.InputSignature{
			Index: i, Signature: sig, PubKey: priv.PubKey().SerializeCompressed(),
		})
	}
	return ans
}

// signDER signs a hash the way a signer returns it: DER, without the trailing
// sighash-type byte, which assembly appends.
func signDER(priv *btcec.PrivateKey, hash []byte) []byte {
	return ecdsa.Sign(priv, hash).Serialize()
}

// TestAssembledWitnessSatisfiesTheScript runs Bitcoin's own script interpreter
// over the result.
//
// The assertion that matters: not that assembly produced bytes, but that the
// consensus engine accepts them. A witness with the signatures in the wrong
// order, or missing CHECKMULTISIG's dummy item, is well-formed and still
// unspendable.
func TestAssembledWitnessSatisfiesTheScript(t *testing.T) {
	w := newWallet(t, 3, 2, 0x00)
	env, script := spendable(t, w, 100_000)

	// Two of three signers, which is exactly the threshold.
	answers := []multisig.Answer{
		signAll(t, w, env, script, 0),
		signAll(t, w, env, script, 2),
	}

	tx, err := multisig.Assemble(env, answers)
	require.NoError(t, err)
	assert.Equal(t, env.TxID(), tx.TxHash(), "assembly leaves the txid as the envelope commits to it")
	requireSpends(t, tx, script, 100_000)
}

// requireSpends runs the script interpreter, with standard relay's flags, over
// input 0 of tx spending a P2WSH output of witnessScript worth valueSat.
func requireSpends(t *testing.T, tx *wire.MsgTx, witnessScript []byte, valueSat int64) {
	t.Helper()
	pk, err := utils.P2WSHScript(witnessScript)
	require.NoError(t, err)
	prevouts := txscript.NewMultiPrevOutFetcher(nil)
	prevouts.AddPrevOut(tx.TxIn[0].PreviousOutPoint, wire.NewTxOut(valueSat, pk))
	vm, err := txscript.NewEngine(pk, tx, 0,
		txscript.StandardVerifyFlags, nil, txscript.NewTxSigHashes(tx, prevouts), valueSat, prevouts)
	require.NoError(t, err)
	require.NoError(t, vm.Execute(), "the script interpreter must accept the assembled witness")
}

// TestEscrowReclaimSatisfiesTheScript: an escrow input is assembled as the
// escrow's timeout path, which the script interpreter accepts once the
// transaction's lock time reaches the expiry.
func TestEscrowReclaimSatisfiesTheScript(t *testing.T) {
	w := newWallet(t, 3, 2, 0x00)
	counterparty, err := btcec.NewPrivateKey()
	require.NoError(t, err)
	terms := escrow.Terms{
		PreimageHash:       escrow.PreimageHash([32]byte{0x42}),
		CounterpartyPubKey: counterparty.PubKey().SerializeCompressed(),
		ExpiresAt:          1_800_000_000,
	}
	script, err := escrow.ForWallet(w.parents, 0, w.k, terms, params)
	require.NoError(t, err)

	prev := chainhash.Hash{0x11}
	in := wire.NewTxIn(wire.NewOutPoint(&prev, 0), nil, nil)
	in.Sequence = wire.MaxTxInSequenceNum - 2 // not final, so the lock time is enforced
	tx := wire.NewMsgTx(3)
	tx.AddTxIn(in)
	tx.AddTxOut(wire.NewTxOut(99_000, []byte{0x51}))
	tx.LockTime = uint32(terms.ExpiresAt)
	raw, err := serializeNoWitness(tx)
	require.NoError(t, err)
	env := csp.Envelope{
		Threshold: uint64(w.k), PublicKeys: publicKeys(w.parents), RawUnsignedTx: raw,
		Inputs: []csp.Input{{
			Txid: [32]byte(prev), ValueSat: 100_000,
			Chain: uint8(escrow.TimeoutChain), Index: escrow.TimeoutIndex, IsEscrow: true,
		}},
		Escrow: terms,
	}

	signed, err := multisig.Assemble(env, []multisig.Answer{
		signAll(t, w, env, script, 1),
		signAll(t, w, env, script, 2),
	})
	require.NoError(t, err)
	// dummy + 2 signatures + the OP_ELSE selector + script.
	assert.Len(t, signed.TxIn[0].Witness, 5)
	requireSpends(t, signed, script, 100_000)
}

// TestBelowThresholdIsNotAssembled: one signature of a 2-of-3 is not a batch
// that can be broadcast, and saying so is the facilitator's only real state.
func TestBelowThresholdIsNotAssembled(t *testing.T) {
	w := newWallet(t, 3, 2, 0x00)
	env, script := spendable(t, w, 100_000)

	_, err := multisig.Assemble(env, []multisig.Answer{signAll(t, w, env, script, 1)})

	require.ErrorIs(t, err, multisig.ErrNotEnoughSignatures)
}

// TestExtraSignaturesAreTrimmed: three of three is more than CHECKMULTISIG
// wants, and a witness carrying all of them fails. Exactly k are used.
func TestExtraSignaturesAreTrimmed(t *testing.T) {
	w := newWallet(t, 3, 2, 0x00)
	env, script := spendable(t, w, 100_000)

	tx, err := multisig.Assemble(env, []multisig.Answer{
		signAll(t, w, env, script, 0),
		signAll(t, w, env, script, 1),
		signAll(t, w, env, script, 2),
	})
	require.NoError(t, err)

	// dummy + 2 signatures + script.
	assert.Len(t, tx.TxIn[0].Witness, 4)
	requireSpends(t, tx, script, 100_000)
}

// TestForeignSignatureIsLeftOut: a signature from a key outside the wallet's
// script has no slot to sit in. It is left out, and named when the input falls
// short of k.
func TestForeignSignatureIsLeftOut(t *testing.T) {
	w := newWallet(t, 3, 2, 0x00)
	other := newWallet(t, 3, 2, 0xA5)
	env, script := spendable(t, w, 100_000)

	answers := []multisig.Answer{
		signAll(t, w, env, script, 0),
		signAll(t, other, env, script, 0),
	}
	_, err := multisig.Assemble(env, answers)
	require.ErrorIs(t, err, multisig.ErrNotEnoughSignatures)
	assert.ErrorContains(t, err, "not in the wallet's script")
}

// corrupted returns signer's answer with its first signature altered so that
// it still parses but no longer verifies.
func corrupted(t *testing.T, w wallet, env csp.Envelope, script []byte, signer int) multisig.Answer {
	t.Helper()
	a := signAll(t, w, env, script, signer)
	a.Signatures[0].Signature[len(a.Signatures[0].Signature)-1] ^= 0x01
	return a
}

// TestCorruptSignatureIsLeftOut: a signature that does not verify against the
// sighash is left out rather than placed in a witness the mempool would refuse,
// and named when the input falls short of k.
func TestCorruptSignatureIsLeftOut(t *testing.T) {
	w := newWallet(t, 3, 2, 0x00)
	env, script := spendable(t, w, 100_000)

	_, err := multisig.Assemble(env, []multisig.Answer{signAll(t, w, env, script, 0), corrupted(t, w, env, script, 1)})
	require.ErrorIs(t, err, multisig.ErrNotEnoughSignatures)
	assert.ErrorContains(t, err, "does not verify")
}

// TestBadSignatureDoesNotBlockAssembly: k verified signatures assemble even
// when another signer's signature is bad.
func TestBadSignatureDoesNotBlockAssembly(t *testing.T) {
	w := newWallet(t, 3, 2, 0x00)
	env, script := spendable(t, w, 100_000)

	tx, err := multisig.Assemble(env, []multisig.Answer{
		signAll(t, w, env, script, 0),
		corrupted(t, w, env, script, 1),
		signAll(t, w, env, script, 2),
	})
	require.NoError(t, err)
	requireSpends(t, tx, script, 100_000)
}

// TestHighSSignatureIsNormalised: a high-S signature verifies, but standard
// relay refuses it, so assembly places its low-S form in the witness.
func TestHighSSignatureIsNormalised(t *testing.T) {
	w := newWallet(t, 3, 2, 0x00)
	env, script := spendable(t, w, 100_000)

	high := signAll(t, w, env, script, 0)
	high.Signatures[0].Signature = highS(t, high.Signatures[0].Signature)

	tx, err := multisig.Assemble(env, []multisig.Answer{high, signAll(t, w, env, script, 2)})
	require.NoError(t, err)
	requireSpends(t, tx, script, 100_000)
}

// highS returns the DER signature with S replaced by N-S: the same signature
// in its high-S form.
func highS(t *testing.T, der []byte) []byte {
	t.Helper()
	sig, err := ecdsa.ParseDERSignature(der)
	require.NoError(t, err)
	r, s := sig.R(), sig.S()
	s.Negate()
	require.True(t, s.IsOverHalfOrder(), "the negated S is not high")
	rb, sb := derInteger(r.Bytes()), derInteger(s.Bytes())
	out := []byte{0x30, byte(4 + len(rb) + len(sb)), 0x02, byte(len(rb))}
	out = append(out, rb...)
	out = append(out, 0x02, byte(len(sb)))
	return append(out, sb...)
}

// derInteger is the DER content of a non-negative big-endian integer: leading
// zero bytes dropped, and one added back when the top bit is set.
func derInteger(b [32]byte) []byte {
	v := bytes.TrimLeft(b[:], "\x00")
	if len(v) == 0 || v[0]&0x80 != 0 {
		v = append([]byte{0x00}, v...)
	}
	return v
}

// The envelope is the facilitator's only source of keys, so a package naming a
// different signer set must not assemble into the real wallet's witness: the
// scripts derived from the wrong keys do not match the signatures' sighash.
func TestAssemblyUsesTheEnvelopesKeys(t *testing.T) {
	w := newWallet(t, 3, 2, 0x00)
	other := newWallet(t, 3, 2, 0xA5)
	env, script := spendable(t, w, 100_000)
	answers := []multisig.Answer{signAll(t, w, env, script, 0), signAll(t, w, env, script, 1)}

	swapped := env
	swapped.PublicKeys = publicKeys(other.parents)
	_, err := multisig.Assemble(swapped, answers)
	require.ErrorContains(t, err, "is not in the wallet's script",
		"signatures by the real wallet's keys were placed in another wallet's script")
}

// TestInputSignatureJSON pins the JSON a TEE machine sends for each input of a
// Bitcoin batch: hex with a 0x prefix, under these names, in this order.
func TestInputSignatureJSON(t *testing.T) {
	s := multisig.InputSignature{Index: 1, Signature: []byte{0x30, 0x44}, PubKey: []byte{0x02, 0xab}}
	const want = `{"index":1,"signature":"0x3044","pubKey":"0x02ab"}`

	got, err := json.Marshal(s)
	require.NoError(t, err)
	assert.Equal(t, want, string(got))

	var back multisig.InputSignature
	require.NoError(t, json.Unmarshal([]byte(want), &back))
	assert.Equal(t, s, back)
}
