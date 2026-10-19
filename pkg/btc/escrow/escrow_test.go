package escrow_test

import (
	"bytes"
	"slices"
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
	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

var params = &chaincfg.RegressionNetParams

// fakeKey derives a private key from a seed byte, so tests name distinct valid
// keys without fixtures.
func fakeKey(seed byte) *btcec.PrivateKey {
	var scalar [32]byte
	for i := range scalar {
		scalar[i] = seed + byte(i)
	}
	scalar[31] |= 1 // never the invalid zero scalar
	priv, _ := btcec.PrivKeyFromBytes(scalar[:])
	return priv
}

// fakePubKey is fakeKey's compressed public key.
func fakePubKey(seed byte) []byte {
	return fakeKey(seed).PubKey().SerializeCompressed()
}

// parentXpubs is n published wallet-level keys, the form ForWallet takes.
func parentXpubs(t *testing.T, n int) []string {
	t.Helper()
	out := make([]string, 0, n)
	for i := range n {
		master, err := hdkeychain.NewMaster(bytes.Repeat([]byte{byte(i + 1)}, 32), params)
		require.NoError(t, err)
		pub, err := master.Neuter()
		require.NoError(t, err)
		out = append(out, pub.String())
	}
	return out
}

// sampleTerms is a valid set of terms.
func sampleTerms() escrow.Terms {
	return escrow.Terms{
		PreimageHash:       escrow.PreimageHash([32]byte{0xAB}),
		CounterpartyPubKey: fakePubKey(0xC0),
		ExpiresAt:          1_800_000_000,
	}
}

func TestIsZero(t *testing.T) {
	assert.True(t, escrow.IsZero(escrow.Terms{}))
	assert.True(t, escrow.IsZero(escrow.Terms{CounterpartyPubKey: []byte{}}))
	assert.False(t, escrow.IsZero(sampleTerms()))
	assert.False(t, escrow.IsZero(escrow.Terms{PreimageHash: [32]byte{1}}))
	assert.False(t, escrow.IsZero(escrow.Terms{CounterpartyPubKey: []byte{0x02}}))
	assert.False(t, escrow.IsZero(escrow.Terms{ExpiresAt: 1}))
}

// ForWallet's timeout path is the account's k-of-n at the timeout coordinates.
func TestForWalletUsesTheTimeoutKeys(t *testing.T) {
	parents := parentXpubs(t, 3)
	terms := sampleTerms()

	accountXpubs, err := account.DeriveXpubs(parents, 3, params)
	require.NoError(t, err)
	_, _, keys, err := account.Derive(accountXpubs, 2, account.Internal, 0, params)
	require.NoError(t, err)
	want, err := escrow.Script(terms, keys, 2)
	require.NoError(t, err)

	got, addr, err := escrow.ForWallet(parents, 3, 2, terms, params)
	require.NoError(t, err)
	assert.Equal(t, want, got)
	wantAddr, err := utils.P2WSHAddress(want, params)
	require.NoError(t, err)
	assert.Equal(t, wantAddr.EncodeAddress(), addr.EncodeAddress())
}

// Parent keys and account keys give different escrows for the same terms, so
// ForWallet applying the account step itself is observable: passing account
// keys applies it twice.
func TestForWalletAppliesTheAccountStep(t *testing.T) {
	parents := parentXpubs(t, 3)
	terms := sampleTerms()

	_, viaParents, err := escrow.ForWallet(parents, 0, 2, terms, params)
	require.NoError(t, err)

	accountLevel, err := account.DeriveXpubs(parents, 0, params)
	require.NoError(t, err)
	_, viaAccount, err := escrow.ForWallet(accountLevel, 0, 2, terms, params)
	require.NoError(t, err)
	assert.NotEqual(t, viaParents.EncodeAddress(), viaAccount.EncodeAddress())

	_, otherAccount, err := escrow.ForWallet(parents, 1, 2, terms, params)
	require.NoError(t, err)
	assert.NotEqual(t, viaParents.EncodeAddress(), otherAccount.EncodeAddress())
}

func TestForWalletRefusesAThresholdOutOfRange(t *testing.T) {
	parents := parentXpubs(t, 3)
	for _, k := range []int{0, 4} {
		_, _, err := escrow.ForWallet(parents, 0, k, sampleTerms(), params)
		assert.Error(t, err, "k=%d", k)
	}
}

// spendValue is the value of the escrow output the spend tests spend.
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
		PreimageHash:       escrow.PreimageHash(f.preimage),
		CounterpartyPubKey: f.counterparty.PubKey().SerializeCompressed(),
		ExpiresAt:          1_800_000_000,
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

// spend is a transaction locked at lockTime whose one input spends the
// escrow output, with the prevouts and that input's sighash.
func (f fixture) spend(t *testing.T, lockTime uint32) (*wire.MsgTx, *txscript.MultiPrevOutFetcher, []byte) {
	t.Helper()
	addr, err := utils.P2WSHAddress(f.script, params)
	require.NoError(t, err)
	pkScript, err := txscript.PayToAddrScript(addr)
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

// sign is a witness signature: DER with SIGHASH_ALL appended.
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

// requireScriptError requires err to be the script interpreter's error code.
func requireScriptError(t *testing.T, err error, code txscript.ErrorCode) {
	t.Helper()
	var scriptErr txscript.Error
	require.ErrorAs(t, err, &scriptErr)
	require.Equal(t, code, scriptErr.ErrorCode, scriptErr.Description)
}

func TestHashPathSpends(t *testing.T) {
	f := newFixture(t)
	tx, prevouts, sighash := f.spend(t, 0)
	tx.TxIn[0].Witness = escrow.HashPathWitness(sign(f.counterparty, sighash), f.preimage, f.script)
	require.NoError(t, execute(tx, prevouts))
}

func TestHashPathNeedsThePreimage(t *testing.T) {
	f := newFixture(t)
	tx, prevouts, sighash := f.spend(t, 0)
	tx.TxIn[0].Witness = escrow.HashPathWitness(sign(f.counterparty, sighash), [32]byte{0x01}, f.script)
	requireScriptError(t, execute(tx, prevouts), txscript.ErrEqualVerify)
}

func TestHashPathNeedsTheCounterparty(t *testing.T) {
	f := newFixture(t)
	tx, prevouts, sighash := f.spend(t, 0)
	tx.TxIn[0].Witness = escrow.HashPathWitness(sign(f.signers[0], sighash), f.preimage, f.script)
	requireScriptError(t, execute(tx, prevouts), txscript.ErrNullFail)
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

// OP_CHECKMULTISIG matches signatures to keys in order, so signatures out of
// key order do not spend.
func TestTimeoutPathNeedsKeyOrder(t *testing.T) {
	f := newFixture(t)
	tx, prevouts, sighash := f.spend(t, uint32(f.terms.ExpiresAt))
	sigs := [][]byte{sign(f.signers[2], sighash), sign(f.signers[0], sighash)}
	tx.TxIn[0].Witness = escrow.TimeoutPathWitness(sigs, f.script)
	requireScriptError(t, execute(tx, prevouts), txscript.ErrNullFail)
}
