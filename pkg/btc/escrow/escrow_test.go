package escrow_test

import (
	"bytes"
	"encoding/hex"
	"slices"
	"testing"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/ecdsa"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

var params = &chaincfg.RegressionNetParams

// fakeKey returns a valid private key derived from seed.
func fakeKey(seed byte) *btcec.PrivateKey {
	var scalar [32]byte
	for i := range scalar {
		scalar[i] = seed + byte(i)
	}
	scalar[31] |= 1 // never the invalid zero scalar
	priv, _ := btcec.PrivKeyFromBytes(scalar[:])
	return priv
}

// fakePubKey returns fakeKey(seed)'s compressed public key.
func fakePubKey(seed byte) []byte {
	return fakeKey(seed).PubKey().SerializeCompressed()
}

// fakeCounterparty returns the HASH160 of fakeKey(seed)'s public key, the form Counterparty takes.
func fakeCounterparty(seed byte) []byte {
	return btcutil.Hash160(fakePubKey(seed))
}

// parentXpubs returns n serialized wallet-level xpubs at m/87'/1' (regtest's
// coin type), the form ForWallet takes.
func parentXpubs(t *testing.T, n int) [][]byte {
	t.Helper()
	out := make([][]byte, 0, n)
	for i := range n {
		master, err := hdkeychain.NewMaster(bytes.Repeat([]byte{byte(i + 1)}, 32), params)
		require.NoError(t, err)
		parent := master
		for _, h := range []uint32{87, account.CoinTypeTestnet} { // m/87'/1', hardened
			parent, err = parent.Derive(hdkeychain.HardenedKeyStart + h)
			require.NoError(t, err)
		}
		pub, err := parent.Neuter()
		require.NoError(t, err)
		serialized, err := account.SerializeXpub(pub)
		require.NoError(t, err)
		out = append(out, serialized)
	}
	return out
}

// sampleTerms returns a valid set of terms.
func sampleTerms() escrow.Terms {
	return escrow.Terms{
		PreimageHash: escrow.PreimageHash([32]byte{0xAB}),
		Counterparty: fakeCounterparty(0xC0),
		ExpiresAt:    1_800_000_000,
	}
}

func TestIsZero(t *testing.T) {
	assert.True(t, escrow.IsZero(escrow.Terms{}))
	assert.True(t, escrow.IsZero(escrow.Terms{Counterparty: []byte{}}))
	assert.False(t, escrow.IsZero(sampleTerms()))
	assert.False(t, escrow.IsZero(escrow.Terms{PreimageHash: [32]byte{1}}))
	assert.False(t, escrow.IsZero(escrow.Terms{Counterparty: []byte{0x02}}))
	assert.False(t, escrow.IsZero(escrow.Terms{ExpiresAt: 1}))
}

// TestForWalletUsesTheTimeoutKeys checks that ForWallet builds the timeout path
// from the account's k-of-n at (TimeoutChain, TimeoutIndex).
func TestForWalletUsesTheTimeoutKeys(t *testing.T) {
	parents := parentXpubs(t, 3)
	terms := sampleTerms()

	wallet, err := account.NewWalletKeySet(parents, 2, params)
	require.NoError(t, err)
	acct, err := wallet.AccountKeySet(3)
	require.NoError(t, err)
	keys, err := acct.Keys(account.Internal, 0)
	require.NoError(t, err)
	want, err := escrow.Script(terms, keys, 2)
	require.NoError(t, err)

	got, err := escrow.ForWallet(parents, 3, 2, terms, params)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

// TestForWalletAppliesTheAccountStep checks that ForWallet derives the account
// keys from wallet-level keys: it refuses account-level keys, and a different
// accountIndex gives a different script.
func TestForWalletAppliesTheAccountStep(t *testing.T) {
	parents := parentXpubs(t, 3)
	terms := sampleTerms()

	viaParents, err := escrow.ForWallet(parents, 0, 2, terms, params)
	require.NoError(t, err)

	accountLevel := make([][]byte, len(parents))
	for i, p := range parents {
		parent, err := account.ParseSerializedXpub(p)
		require.NoError(t, err)
		child, err := parent.Derive(0)
		require.NoError(t, err)
		accountLevel[i], err = account.SerializeXpub(child)
		require.NoError(t, err)
	}
	_, err = escrow.ForWallet(accountLevel, 0, 2, terms, params)
	assert.Error(t, err, "account-level keys must be refused, not derived one level deeper")

	otherAccount, err := escrow.ForWallet(parents, 1, 2, terms, params)
	require.NoError(t, err)
	assert.NotEqual(t, viaParents, otherAccount)
}

func TestForWalletRefusesAThresholdOutOfRange(t *testing.T) {
	parents := parentXpubs(t, 3)
	for _, k := range []int{0, 4} {
		_, err := escrow.ForWallet(parents, 0, k, sampleTerms(), params)
		assert.Error(t, err, "k=%d", k)
	}
}

// spendValue is the value, in sat, of the escrow output the spend tests spend.
const spendValue = 100_000

// fixture is a 2-of-3 escrow whose private keys the test holds.
type fixture struct {
	terms        escrow.Terms
	preimage     [32]byte
	counterparty *btcec.PrivateKey
	signers      []*btcec.PrivateKey // in BIP-67 order of their public keys
	script       []byte
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	f := fixture{preimage: [32]byte{0x5e, 0xc2, 0xe7}, counterparty: fakeKey(0xC0)}
	f.terms = escrow.Terms{
		PreimageHash: escrow.PreimageHash(f.preimage),
		Counterparty: btcutil.Hash160(f.counterparty.PubKey().SerializeCompressed()),
		ExpiresAt:    1_800_000_000,
	}
	f.signers = []*btcec.PrivateKey{fakeKey(0x10), fakeKey(0x20), fakeKey(0x30)}
	slices.SortFunc(f.signers, func(a, b *btcec.PrivateKey) int {
		return bytes.Compare(a.PubKey().SerializeCompressed(), b.PubKey().SerializeCompressed())
	})
	keys := make([][]byte, len(f.signers))
	for i, s := range f.signers {
		keys[i] = s.PubKey().SerializeCompressed()
	}
	var err error
	f.script, err = escrow.Script(f.terms, keys, 2)
	require.NoError(t, err)
	return f
}

// spend returns a transaction locked at lockTime whose one input spends the
// escrow output, with its prevouts and that input's sighash.
func (f fixture) spend(t *testing.T, lockTime uint32) (*wire.MsgTx, *txscript.MultiPrevOutFetcher, []byte) {
	t.Helper()
	pkScript, err := utils.P2WSHScript(f.script)
	require.NoError(t, err)

	prev := chainhash.Hash{0x11}
	in := wire.NewTxIn(wire.NewOutPoint(&prev, 0), nil, nil)
	in.Sequence = wire.MaxTxInSequenceNum - 2 // not final, so the lock time is enforced
	tx := wire.NewMsgTx(2)
	tx.AddTxIn(in)
	tx.AddTxOut(wire.NewTxOut(spendValue-1_000, []byte{txscript.OP_TRUE}))
	tx.LockTime = lockTime

	prevouts := txscript.NewMultiPrevOutFetcher(nil)
	prevouts.AddPrevOut(in.PreviousOutPoint, wire.NewTxOut(spendValue, pkScript))
	sighash, err := txscript.CalcWitnessSigHash(
		f.script, txscript.NewTxSigHashes(tx, prevouts), txscript.SigHashAll, tx, 0, spendValue)
	require.NoError(t, err)
	return tx, prevouts, sighash
}

// sign returns priv's witness signature over sighash: DER with SIGHASH_ALL
// appended.
func sign(priv *btcec.PrivateKey, sighash []byte) []byte {
	return append(ecdsa.Sign(priv, sighash).Serialize(), byte(txscript.SigHashAll))
}

// execute runs the script interpreter, with standard relay's flags, over the
// transaction's one input.
func execute(tx *wire.MsgTx, prevouts *txscript.MultiPrevOutFetcher) error {
	pkScript := prevouts.FetchPrevOutput(tx.TxIn[0].PreviousOutPoint).PkScript
	vm, err := txscript.NewEngine(pkScript, tx, 0, txscript.StandardVerifyFlags, nil,
		txscript.NewTxSigHashes(tx, prevouts), spendValue, prevouts)
	if err != nil {
		return err
	}
	return vm.Execute()
}

// requireScriptError requires err to be a script interpreter error with code.
func requireScriptError(t *testing.T, err error, code txscript.ErrorCode) {
	t.Helper()
	var scriptErr txscript.Error
	require.ErrorAs(t, err, &scriptErr)
	require.Equal(t, code, scriptErr.ErrorCode, scriptErr.Description)
}

func TestHashPathSpends(t *testing.T) {
	f := newFixture(t)
	tx, prevouts, sighash := f.spend(t, 0)
	pub := f.counterparty.PubKey().SerializeCompressed()
	tx.TxIn[0].Witness = escrow.HashPathWitness(sign(f.counterparty, sighash), pub, f.preimage, f.script)
	require.NoError(t, execute(tx, prevouts))
}

func TestHashPathNeedsThePreimage(t *testing.T) {
	f := newFixture(t)
	tx, prevouts, sighash := f.spend(t, 0)
	pub := f.counterparty.PubKey().SerializeCompressed()
	tx.TxIn[0].Witness = escrow.HashPathWitness(sign(f.counterparty, sighash), pub, [32]byte{0x01}, f.script)
	requireScriptError(t, execute(tx, prevouts), txscript.ErrEqualVerify)
}

func TestHashPathNeedsTheCounterparty(t *testing.T) {
	f := newFixture(t)
	tx, prevouts, sighash := f.spend(t, 0)
	// A signer reveals its own key, whose HASH160 is not the counterparty's.
	pub := f.signers[0].PubKey().SerializeCompressed()
	tx.TxIn[0].Witness = escrow.HashPathWitness(sign(f.signers[0], sighash), pub, f.preimage, f.script)
	requireScriptError(t, execute(tx, prevouts), txscript.ErrEqualVerify)
}

func TestTimeoutPathSpends(t *testing.T) {
	f := newFixture(t)
	tx, prevouts, sighash := f.spend(t, uint32(f.terms.ExpiresAt))
	sigs := [][]byte{sign(f.signers[0], sighash), sign(f.signers[2], sighash)}
	tx.TxIn[0].Witness = escrow.TimeoutPathWitness(sigs, f.script)
	require.NoError(t, execute(tx, prevouts))
}

func TestTimeoutPathWaitsForExpiry(t *testing.T) {
	f := newFixture(t)
	tx, prevouts, sighash := f.spend(t, uint32(f.terms.ExpiresAt)-1)
	sigs := [][]byte{sign(f.signers[0], sighash), sign(f.signers[2], sighash)}
	tx.TxIn[0].Witness = escrow.TimeoutPathWitness(sigs, f.script)
	requireScriptError(t, execute(tx, prevouts), txscript.ErrUnsatisfiedLockTime)
}

// TestTimeoutPathNeedsKeyOrder checks that signatures out of key order do not
// spend the timeout path, since OP_CHECKMULTISIG matches signatures to keys in
// order.
func TestTimeoutPathNeedsKeyOrder(t *testing.T) {
	f := newFixture(t)
	tx, prevouts, sighash := f.spend(t, uint32(f.terms.ExpiresAt))
	sigs := [][]byte{sign(f.signers[2], sighash), sign(f.signers[0], sighash)}
	tx.TxIn[0].Witness = escrow.TimeoutPathWitness(sigs, f.script)
	requireScriptError(t, execute(tx, prevouts), txscript.ErrNullFail)
}

// TestPathOf checks that PathOf reads the branch from the witnesses escrow.HashPathWitness and
// escrow.TimeoutPathWitness build, reads the selector as Script reads truth, and refuses a witness that
// does not end in the escrow's script.
func TestPathOf(t *testing.T) {
	script := []byte{0x63, 0x01, 0x02, 0x68}
	path, err := escrow.PathOf(escrow.HashPathWitness([]byte{0x30}, []byte{0x02}, [32]byte{0x01}, script), script)
	require.NoError(t, err)
	require.Equal(t, escrow.HashPath, path)
	path, err = escrow.PathOf(escrow.TimeoutPathWitness([][]byte{{0x30}, {0x31}}, script), script)
	require.NoError(t, err)
	require.Equal(t, escrow.TimeoutPath, path)

	for selector, want := range map[string]escrow.Path{
		"":         escrow.TimeoutPath,
		"00":       escrow.TimeoutPath,
		"80":       escrow.TimeoutPath, // negative zero
		"0080":     escrow.TimeoutPath,
		"01":       escrow.HashPath,
		"0001":     escrow.HashPath,
		"8000":     escrow.HashPath,
		"00000002": escrow.HashPath,
	} {
		b, err := hex.DecodeString(selector)
		require.NoError(t, err)
		path, err := escrow.PathOf(wire.TxWitness{b, script}, script)
		require.NoError(t, err, selector)
		require.Equal(t, want, path, selector)
	}

	for name, w := range map[string]wire.TxWitness{
		"another script":  {{0x01}, {0x63}},
		"only the script": {script},
		"empty":           {},
		"script not last": {script, {0x01}},
	} {
		_, err := escrow.PathOf(w, script)
		require.ErrorIs(t, err, escrow.ErrNotEscrowWitness, name)
	}
	_, err = escrow.PathOf(wire.TxWitness{{0x01}, {}}, nil)
	require.ErrorIs(t, err, escrow.ErrNotEscrowWitness, "no witness script")
}

// TestForAccountKeySetEqualsForWallet checks that the account-keyset path returns byte-identical
// scripts to ForWallet's raw-xpub path across accounts.
func TestForAccountKeySetEqualsForWallet(t *testing.T) {
	parents := parentXpubs(t, 3)
	terms := sampleTerms()
	ks, err := account.NewWalletKeySet(parents, 2, params)
	require.NoError(t, err)

	for _, accountIndex := range []uint32{0, 1, 7} {
		want, err := escrow.ForWallet(parents, accountIndex, 2, terms, params)
		require.NoError(t, err)
		acct, err := ks.AccountKeySet(accountIndex)
		require.NoError(t, err)
		got, err := escrow.ForAccountKeySet(acct, terms)
		require.NoError(t, err)
		assert.Equal(t, want, got, "account %d", accountIndex)
	}
}
