package account

import (
	"bytes"
	"crypto/sha256"
	"sort"
	"testing"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/btcutil/base58"
	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// generateTestParents returns n serialized wallet-level xpubs (m/87'/coin') for params' coin type,
// from the seeds 1..n, each byte repeated 32 times.
func generateTestParents(t *testing.T, params *chaincfg.Params, n int) [][]byte {
	t.Helper()
	coin, err := CoinTypeFor(params)
	require.NoError(t, err)
	parents := make([][]byte, n)
	for i := range n {
		seed := bytes.Repeat([]byte{byte(i + 1)}, 32)
		master, err := hdkeychain.NewMaster(seed, params)
		require.NoError(t, err)
		parent := master
		for _, hard := range []uint32{87, coin} { // m/87'/coin'
			parent, err = parent.Derive(hdkeychain.HardenedKeyStart + hard)
			require.NoError(t, err)
		}
		xpub, err := parent.Neuter()
		require.NoError(t, err)
		parents[i] = btcdSerialization(xpub)
	}
	return parents
}

// generateTestXpubs returns the account-level xpubs m/87'/coin'/0 of generateTestParents' keys.
func generateTestXpubs(t *testing.T, params *chaincfg.Params, n int) [][]byte {
	t.Helper()
	parents := generateTestParents(t, params, n)
	out := make([][]byte, n)
	for i, p := range parents {
		parent, err := ParseSerializedXpub(p)
		require.NoError(t, err)
		acct, err := parent.Derive(0)
		require.NoError(t, err)
		out[i] = btcdSerialization(acct)
	}
	return out
}

// testAccount returns account 0 of the k-of-n wallet of generateTestParents' keys.
func testAccount(t *testing.T, params *chaincfg.Params, n, k int) *AccountKeySet {
	t.Helper()
	wallet, err := NewWalletKeySet(generateTestParents(t, params, n), uint64(k), params)
	require.NoError(t, err)
	acct, err := wallet.AccountKeySet(0)
	require.NoError(t, err)
	return acct
}

// btcdSerialization is k's 78-byte BIP-32 serialization as btcd writes it: its
// Base58Check text decoded, without the checksum.
func btcdSerialization(k *hdkeychain.ExtendedKey) []byte {
	return base58.Decode(k.String())[:SerializedXpubLen]
}

// TestAccountKeySetIsTheNonHardenedChild checks that AccountKeySet derives the non-hardened child
// of a wallet-level key at the account index.
func TestAccountKeySetIsTheNonHardenedChild(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	const accountIndex = 7

	// The wallet-level xpub m/87'/1', regtest's coin type.
	master, err := hdkeychain.NewMaster(bytes.Repeat([]byte{0x07}, 32), params)
	require.NoError(t, err)
	parent := master
	for _, h := range []uint32{87, 1} {
		parent, err = parent.Derive(hdkeychain.HardenedKeyStart + h)
		require.NoError(t, err)
	}
	parentXpub, err := parent.Neuter()
	require.NoError(t, err)

	wallet, err := NewWalletKeySet([][]byte{btcdSerialization(parentXpub)}, 1, params)
	require.NoError(t, err)
	acct, err := wallet.AccountKeySet(accountIndex)
	require.NoError(t, err)
	got, err := acct.Keys(External, 0)
	require.NoError(t, err)

	// The expected key: accountIndex/0/0 below the wallet-level key, all non-hardened.
	want := parentXpub
	for _, i := range []uint32{accountIndex, uint32(External), 0} {
		want, err = want.Derive(i)
		require.NoError(t, err)
	}
	pub, err := want.ECPubKey()
	require.NoError(t, err)
	assert.Equal(t, [][]byte{pub.SerializeCompressed()}, got)
}

// TestScriptBasicProperties checks that Script returns three compressed keys in BIP-67 order and
// the 2-of-3 multisig script that lists them.
func TestScriptBasicProperties(t *testing.T) {
	acct := testAccount(t, &chaincfg.RegressionNetParams, 3, 2)

	witnessScript, pubKeys, err := acct.Script(External, 0)
	require.NoError(t, err)
	require.Len(t, pubKeys, 3)
	for i, pk := range pubKeys {
		assert.Len(t, pk, 33, "key %d", i)
	}
	for i := range len(pubKeys) - 1 {
		assert.Negative(t, bytes.Compare(pubKeys[i], pubKeys[i+1]), "keys not sorted at %d", i)
	}

	// The script is OP_2 <keys in the returned order> OP_3 OP_CHECKMULTISIG.
	want := []byte{txscript.OP_2}
	for _, pk := range pubKeys {
		want = append(want, txscript.OP_DATA_33)
		want = append(want, pk...)
	}
	want = append(want, txscript.OP_3, txscript.OP_CHECKMULTISIG)
	assert.Equal(t, want, witnessScript)
}

// TestKeysAreTheScriptsKeys checks that Keys returns the keys Script lists, in its order, whatever
// the threshold.
func TestKeysAreTheScriptsKeys(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	parents := generateTestParents(t, params, 3)

	var first [][]byte
	for _, k := range []uint64{1, 2, 3} {
		wallet, err := NewWalletKeySet(parents, k, params)
		require.NoError(t, err)
		acct, err := wallet.AccountKeySet(0)
		require.NoError(t, err)

		keys, err := acct.Keys(Internal, 4)
		require.NoError(t, err)
		_, scriptKeys, err := acct.Script(Internal, 4)
		require.NoError(t, err)
		assert.Equal(t, keys, scriptKeys, "k=%d", k)

		if first == nil {
			first = keys
		}
		assert.Equal(t, first, keys, "k=%d", k)
	}
}

// TestScriptDeterministicAndDifferentIndices checks that Script is deterministic and that another
// leaf index or chain gives another script.
func TestScriptDeterministicAndDifferentIndices(t *testing.T) {
	acct := testAccount(t, &chaincfg.RegressionNetParams, 3, 2)
	script := func(chain Chain, leaf uint32) []byte {
		t.Helper()
		s, _, err := acct.Script(chain, leaf)
		require.NoError(t, err)
		return s
	}

	base := script(External, 0)
	assert.Equal(t, base, script(External, 0), "same inputs gave different scripts")
	assert.NotEqual(t, base, script(External, 1), "another leaf index gave the same script")
	assert.NotEqual(t, base, script(Internal, 0), "another chain gave the same script")
}

// TestScriptKnownAnswerAddress checks the P2WSH address of a fixed mainnet 2-of-3 at external
// leaf 0 against independentP2WSHAddress and a pinned literal.
func TestScriptKnownAnswerAddress(t *testing.T) {
	params := &chaincfg.MainNetParams
	acct := testAccount(t, params, 3, 2)

	script, _, err := acct.Script(External, 0)
	require.NoError(t, err)
	addr, err := utils.P2WSHAddress(script, params)
	require.NoError(t, err)
	got := addr.EncodeAddress()

	assert.Equal(t, independentP2WSHAddress(t, generateTestParents(t, params, 3), 0, 2, External, 0, params), got)

	// The 2-of-3 at m/87'/0'/0/0/0 of generateTestParents(t, &chaincfg.MainNetParams, 3). Update
	// the literal only after verifying the change is intended.
	assert.Equal(t, "bc1qfpg88srvztmwc90ysgpsky4fdam76rr3sa79wd5hr48780d3jn9skmjtdh", got)
}

// independentP2WSHAddress returns the P2WSH address of the BIP-67 sorted k-of-n multisig at
// accountIndex/chain/leaf below the wallet-level keys parents, built without the key set or a
// script builder: the script `OP_k <pk...> OP_n OP_CHECKMULTISIG` is assembled byte by byte and its
// SHA-256 is the witness program.
func independentP2WSHAddress(
	t *testing.T, parents [][]byte, accountIndex uint32, k int, chain Chain, leaf uint32, params *chaincfg.Params,
) string {
	t.Helper()
	pubs := make([][]byte, len(parents))
	for i, x := range parents {
		// btcd parses the text form; the checksum is the serialization's.
		key, err := hdkeychain.NewKeyFromString(base58.Encode(append(bytes.Clone(x), chainhash.DoubleHashB(x)[:4]...)))
		require.NoError(t, err)
		for _, step := range []uint32{accountIndex, uint32(chain), leaf} {
			key, err = key.Derive(step)
			require.NoError(t, err)
		}
		pk, err := key.ECPubKey()
		require.NoError(t, err)
		pubs[i] = pk.SerializeCompressed()
	}
	sort.Slice(pubs, func(i, j int) bool { return bytes.Compare(pubs[i], pubs[j]) < 0 })

	n := len(pubs)
	require.True(t, k >= 1 && k <= 16 && n >= 1 && n <= 16, "k and n must be in 1..16; got k=%d n=%d", k, n)
	script := []byte{byte(txscript.OP_1 - 1 + k)} // OP_k (0x50+k for 1..16)
	for _, pk := range pubs {
		script = append(script, byte(len(pk))) // 0x21 push of 33 bytes
		script = append(script, pk...)
	}
	script = append(script, byte(txscript.OP_1-1+n), txscript.OP_CHECKMULTISIG) // OP_n

	h := sha256.Sum256(script)
	addr, err := btcutil.NewAddressWitnessScriptHash(h[:], params)
	require.NoError(t, err)
	return addr.EncodeAddress()
}

// TestScriptLargeN checks that, for n in 17..20, Script pushes k and n as OP_1..OP_16 when at most
// 16 and as minimal script numbers otherwise, and that OP_CHECKMULTISIG is the script's only other
// non-key opcode.
func TestScriptLargeN(t *testing.T) {
	params := &chaincfg.RegressionNetParams

	// AddInt64 emits OP_k for k in 1..16 (single byte 0x50+k) and a minimal
	// scriptNum push for k in 17..20 (0x01 followed by the value byte).
	expectedHead := func(x int) []byte {
		if x <= 16 {
			return []byte{byte(txscript.OP_1 - 1 + x)}
		}
		return []byte{0x01, byte(x)}
	}

	for n := 17; n <= 20; n++ {
		parents := generateTestParents(t, params, n)
		for _, k := range []int{1, n / 2, n} {
			wallet, err := NewWalletKeySet(parents, uint64(k), params)
			require.NoError(t, err)
			acct, err := wallet.AccountKeySet(0)
			require.NoError(t, err)
			witnessScript, _, err := acct.Script(External, 0)
			require.NoError(t, err, "n=%d, k=%d", n, k)

			// Leading bytes: minimal push of threshold k.
			want := expectedHead(k)
			assert.Equal(t, want, witnessScript[:len(want)], "n=%d, k=%d: head", n, k)

			// Trailing bytes: <push n> OP_CHECKMULTISIG.
			wantTail := append(expectedHead(n), txscript.OP_CHECKMULTISIG)
			assert.Equal(t, wantTail, witnessScript[len(witnessScript)-len(wantTail):], "n=%d, k=%d: tail", n, k)

			// The non-key opcodes must be exactly <push k> <push n> OP_CHECKMULTISIG.
			tok := txscript.MakeScriptTokenizer(0, witnessScript)
			var ops []byte
			for tok.Next() {
				if len(tok.Data()) == 33 {
					continue
				}
				op := tok.Opcode()
				ops = append(ops, op)
				// byte(OP_1-1+x) for x in 17..20 gives OP_NOP, OP_VER, OP_IF or OP_NOTIF.
				assert.NotContains(t, []byte{txscript.OP_NOP, txscript.OP_VER, txscript.OP_IF, txscript.OP_NOTIF}, op,
					"n=%d, k=%d: control opcode in the script", n, k)
			}
			require.NoError(t, tok.Err(), "n=%d, k=%d", n, k)
			require.Len(t, ops, 3, "n=%d, k=%d: non-key ops % x", n, k, ops)
			assert.Equal(t, byte(txscript.OP_CHECKMULTISIG), ops[2], "n=%d, k=%d", n, k)
		}
	}
}

// TestNewWalletKeySetRefusals checks each signer set NewWalletKeySet refuses by the reason in its
// error.
func TestNewWalletKeySetRefusals(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	parents := generateTestParents(t, params, 3)

	asPrivateVersion := bytes.Clone(parents[0])
	copy(asPrivateVersion, params.HDPrivateKeyID[:])

	// m/87'/1' not neutered, and m/87'/0' under tpub version bytes; regtest is coin 1'.
	master, err := hdkeychain.NewMaster(bytes.Repeat([]byte{0x09}, 32), params)
	require.NoError(t, err)
	derive := func(path ...uint32) *hdkeychain.ExtendedKey {
		t.Helper()
		key := master
		for _, h := range path {
			key, err = key.Derive(hdkeychain.HardenedKeyStart + h)
			require.NoError(t, err)
		}
		return key
	}
	private := derive(87, 1)
	otherCoin, err := derive(87, 0).Neuter()
	require.NoError(t, err)

	tests := []struct {
		name      string
		keys      [][]byte
		threshold uint64
		want      string
	}{
		{"no keys", nil, 1, "no keys"},
		{"more than 20 keys", generateTestParents(t, params, 21), 1, "21 keys exceed"},
		{"threshold 0", parents, 0, "threshold 0 is not a k of 3"},
		{"threshold above n", parents, 4, "threshold 4 is not a k of 3"},
		{"unparseable key", [][]byte{[]byte("not-a-valid-xpub")}, 1, "parsing key 0"},
		{"another network's key", generateTestParents(t, &chaincfg.MainNetParams, 1), 1, "version bytes do not match"},
		{"public key under private version bytes", [][]byte{asPrivateVersion}, 1, "version bytes do not match"},
		{"private key", [][]byte{btcdSerialization(private)}, 1, "a private extended key"},
		{"account-level key", generateTestXpubs(t, params, 1), 1, "depth 3"},
		{"another coin's key", [][]byte{btcdSerialization(otherCoin)}, 1, "child number"},
		{"duplicate key", [][]byte{parents[0], parents[0], parents[1]}, 2, "key 1 duplicates key 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewWalletKeySet(tc.keys, tc.threshold, params)
			require.ErrorContains(t, err, tc.want)
		})
	}

	_, err = NewWalletKeySet(parents, 2, nil)
	require.ErrorContains(t, err, "params required")
}

// TestKeySetRefusals checks that AccountKeySet refuses a hardened account index and that Keys and
// Script refuse an unknown chain.
func TestKeySetRefusals(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	wallet, err := NewWalletKeySet(generateTestParents(t, params, 3), 2, params)
	require.NoError(t, err)

	_, err = wallet.AccountKeySet(hdkeychain.HardenedKeyStart)
	require.ErrorContains(t, err, "hardened range")

	acct, err := wallet.AccountKeySet(0)
	require.NoError(t, err)
	_, err = acct.Keys(Chain(2), 0)
	require.ErrorContains(t, err, "not the external")
	_, _, err = acct.Script(Chain(2), 0)
	require.ErrorContains(t, err, "not the external")
}

// TestKeySetRefusesASetNotBuiltByTheConstructors checks that Keys and Script refuse a nil set, the
// zero value, the account key set of a zero-value WalletKeySet and a set whose threshold is outside
// [1, n], rather than return a script with no keys or none required.
func TestKeySetRefusesASetNotBuiltByTheConstructors(t *testing.T) {
	var zeroWallet WalletKeySet
	fromZeroWallet, err := zeroWallet.AccountKeySet(0)
	require.NoError(t, err)
	keys := testAccount(t, &chaincfg.RegressionNetParams, 3, 2).keys

	tests := map[string]*AccountKeySet{
		"nil":                       nil,
		"zero value":                {},
		"zero wallet's account":     fromZeroWallet,
		"threshold 0":               {keys: keys},
		"threshold above n":         {keys: keys, threshold: 4},
		"threshold without any key": {threshold: 1},
	}
	for name, acct := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := acct.Keys(External, 0)
			require.ErrorIs(t, err, errInvalidSet)
			_, _, err = acct.Script(External, 0)
			require.ErrorIs(t, err, errInvalidSet)
		})
	}
}

// TestKeySetThreshold checks that both sets carry the constructor's threshold.
func TestKeySetThreshold(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	wallet, err := NewWalletKeySet(generateTestParents(t, params, 3), 2, params)
	require.NoError(t, err)
	acct, err := wallet.AccountKeySet(0)
	require.NoError(t, err)
	assert.Equal(t, 2, wallet.Threshold())
	assert.Equal(t, 2, acct.Threshold())
}
