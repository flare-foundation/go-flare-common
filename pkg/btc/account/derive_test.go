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

	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// generateTestParents returns n serialized wallet-level xpubs (m/87'/coin') for params' coin type,
// from the seeds 1..n, each byte repeated 32 times.
func generateTestParents(t *testing.T, params *chaincfg.Params, n int) [][]byte {
	t.Helper()
	coin, err := CoinTypeFor(params)
	if err != nil {
		t.Fatalf("coin for %s: %v", params.Name, err)
	}
	parents := make([][]byte, n)
	for i := range n {
		seed := bytes.Repeat([]byte{byte(i + 1)}, 32)
		master, err := hdkeychain.NewMaster(seed, params)
		if err != nil {
			t.Fatalf("master[%d]: %v", i, err)
		}
		parent := master
		for _, hard := range []uint32{87, coin} { // m/87'/coin'
			parent, err = parent.Derive(hdkeychain.HardenedKeyStart + hard)
			if err != nil {
				t.Fatalf("derive %d: %v", hard, err)
			}
		}
		xpub, err := parent.Neuter()
		if err != nil {
			t.Fatalf("neuter[%d]: %v", i, err)
		}
		parents[i] = btcdSerialization(xpub)
	}
	return parents
}

// generateTestXpubs returns the account-level xpubs m/87'/coin'/0 of generateTestParents' keys,
// derived with DeriveAccountXpubs.
func generateTestXpubs(t *testing.T, params *chaincfg.Params, n int) [][]byte {
	t.Helper()
	acctXpubs, err := DeriveAccountXpubs(generateTestParents(t, params, n), 0, params)
	if err != nil {
		t.Fatalf("DeriveAccountXpubs: %v", err)
	}
	return acctXpubs
}

// TestDeriveAccountXpubsNonHardenedStep checks that DeriveAccountXpubs returns the non-hardened
// child of a wallet-level xpub at accountIndex, that the result passes DeriveScript, and that an
// accountIndex of 2^31 is refused.
func TestDeriveAccountXpubsNonHardenedStep(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	const accountIndex = 7

	// The wallet-level xpub m/87'/1', regtest's coin type.
	master, err := hdkeychain.NewMaster(bytes.Repeat([]byte{0x07}, 32), params)
	if err != nil {
		t.Fatalf("master: %v", err)
	}
	parent := master
	for _, h := range []uint32{87, 1} {
		if parent, err = parent.Derive(hdkeychain.HardenedKeyStart + h); err != nil {
			t.Fatalf("derive %d': %v", h, err)
		}
	}
	parentXpub, err := parent.Neuter()
	if err != nil {
		t.Fatalf("neuter: %v", err)
	}

	got, err := DeriveAccountXpubs([][]byte{btcdSerialization(parentXpub)}, accountIndex, params)
	if err != nil {
		t.Fatalf("DeriveAccountXpubs: %v", err)
	}

	// The expected account xpub: the non-hardened child at accountIndex.
	wantAcct, err := parentXpub.Derive(accountIndex)
	if err != nil {
		t.Fatalf("manual non-hardened account derive: %v", err)
	}
	if want := btcdSerialization(wantAcct); !bytes.Equal(got[0], want) {
		t.Errorf("account xpub = %x, want non-hardened child %x", got[0], want)
	}

	if _, _, err := DeriveScript(got, 1, External, 0, params); err != nil {
		t.Fatalf("DeriveScript on derived account xpub: %v", err)
	}

	if _, err := DeriveAccountXpubs([][]byte{btcdSerialization(parentXpub)}, 1<<31, params); err == nil {
		t.Error("expected reject for accountIndex >= 2^31 (hardened range)")
	}
}

// TestDeriveScriptBasicProperties checks that DeriveScript returns three compressed keys in BIP-67
// order and the 2-of-3 multisig script that lists them.
func TestDeriveScriptBasicProperties(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	xpubs := generateTestXpubs(t, params, 3)

	witnessScript, pubkeys, err := DeriveScript(xpubs, 2, External, 0, params)
	if err != nil {
		t.Fatalf("DeriveScript: %v", err)
	}

	if len(pubkeys) != 3 {
		t.Fatalf("expected 3 pubkeys, got %d", len(pubkeys))
	}
	for i, pk := range pubkeys {
		if len(pk) != 33 {
			t.Errorf("pubkey[%d] length = %d, want 33", i, len(pk))
		}
	}

	for i := 0; i < len(pubkeys)-1; i++ {
		if bytes.Compare(pubkeys[i], pubkeys[i+1]) >= 0 {
			t.Errorf("pubkeys not sorted at index %d", i)
		}
	}

	// The script is OP_2 <pubkeys in the returned order> OP_3 OP_CHECKMULTISIG.
	want := []byte{txscript.OP_2}
	for _, pk := range pubkeys {
		want = append(want, txscript.OP_DATA_33)
		want = append(want, pk...)
	}
	want = append(want, txscript.OP_3, txscript.OP_CHECKMULTISIG)
	if !bytes.Equal(witnessScript, want) {
		t.Errorf("witness script = %x, want %x", witnessScript, want)
	}
}

// TestDeriveKeysAreTheScriptsKeys checks that DeriveKeys returns the keys DeriveScript lists, in
// its order, whatever the threshold, and that it refuses more than 20 xpubs.
func TestDeriveKeysAreTheScriptsKeys(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	xpubs := generateTestXpubs(t, params, 3)

	keys, err := DeriveKeys(xpubs, Internal, 4, params)
	if err != nil {
		t.Fatalf("DeriveKeys: %v", err)
	}
	for _, k := range []int{1, 2, 3} {
		_, scriptKeys, err := DeriveScript(xpubs, k, Internal, 4, params)
		if err != nil {
			t.Fatalf("DeriveScript(k=%d): %v", k, err)
		}
		if len(keys) != len(scriptKeys) {
			t.Fatalf("k=%d: DeriveKeys gave %d keys, DeriveScript %d", k, len(keys), len(scriptKeys))
		}
		for i := range keys {
			if !bytes.Equal(keys[i], scriptKeys[i]) {
				t.Errorf("k=%d: key %d = %x, DeriveScript lists %x", k, i, keys[i], scriptKeys[i])
			}
		}
	}

	if _, err := DeriveKeys(generateTestXpubs(t, params, 21), External, 0, params); err == nil {
		t.Error("DeriveKeys: expected error for n > 20")
	}
}

// TestDeriveScriptDeterministicAndDifferentIndices checks that DeriveScript is deterministic and
// that another leaf index or chain gives another script.
func TestDeriveScriptDeterministicAndDifferentIndices(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	xpubs := generateTestXpubs(t, params, 3)

	script1, _, err := DeriveScript(xpubs, 2, External, 0, params)
	if err != nil {
		t.Fatalf("DeriveScript 1: %v", err)
	}
	script2, _, err := DeriveScript(xpubs, 2, External, 0, params)
	if err != nil {
		t.Fatalf("DeriveScript 2: %v", err)
	}
	if !bytes.Equal(script1, script2) {
		t.Error("same inputs produced different scripts")
	}

	script3, _, err := DeriveScript(xpubs, 2, External, 1, params)
	if err != nil {
		t.Fatalf("DeriveScript 3: %v", err)
	}
	if bytes.Equal(script1, script3) {
		t.Error("different leaf index produced same script")
	}

	script4, _, err := DeriveScript(xpubs, 2, Internal, 0, params)
	if err != nil {
		t.Fatalf("DeriveScript 4: %v", err)
	}
	if bytes.Equal(script1, script4) {
		t.Error("different chain produced same script")
	}
}

// generateLegacyBIP44Xpubs returns n serialized BIP-44 account-level xpubs m/44'/0'/0', from the
// seeds 1..n, each byte repeated 32 times.
func generateLegacyBIP44Xpubs(t *testing.T, params *chaincfg.Params, n int) [][]byte {
	t.Helper()
	out := make([][]byte, n)
	for i := range n {
		seed := bytes.Repeat([]byte{byte(i + 1)}, 32)
		master, err := hdkeychain.NewMaster(seed, params)
		if err != nil {
			t.Fatalf("master[%d]: %v", i, err)
		}
		acct := master
		for _, hard := range []uint32{44, 0, 0} { // m/44'/0'/0'
			acct, err = acct.Derive(hdkeychain.HardenedKeyStart + hard)
			if err != nil {
				t.Fatalf("derive %d: %v", hard, err)
			}
		}
		xpub, err := acct.Neuter()
		if err != nil {
			t.Fatalf("neuter[%d]: %v", i, err)
		}
		out[i] = btcdSerialization(xpub)
	}
	return out
}

// btcdSerialization is k's 78-byte BIP-32 serialization as btcd writes it: its
// Base58Check text decoded, without the checksum.
func btcdSerialization(k *hdkeychain.ExtendedKey) []byte {
	return base58.Decode(k.String())[:SerializedXpubLen]
}

// TestDeriveScriptLegacyBIP44Compat checks that DeriveScript accepts BIP-44 account-level xpubs as
// well as BIP-87 ones, and that the two paths give different xpubs and scripts from the same seeds.
func TestDeriveScriptLegacyBIP44Compat(t *testing.T) {
	params := &chaincfg.RegressionNetParams

	bip87 := generateTestXpubs(t, params, 3)
	bip44 := generateLegacyBIP44Xpubs(t, params, 3)

	for i := range bip87 {
		if bytes.Equal(bip87[i], bip44[i]) {
			t.Fatalf("xpub[%d] is identical across BIP-44 and BIP-87 paths — derivation is not path-sensitive", i)
		}
	}

	script87, _, err := DeriveScript(bip87, 2, External, 0, params)
	if err != nil {
		t.Fatalf("DeriveScript BIP-87: %v", err)
	}
	script44, _, err := DeriveScript(bip44, 2, External, 0, params)
	if err != nil {
		t.Fatalf("DeriveScript BIP-44: %v", err)
	}

	if bytes.Equal(script87, script44) {
		t.Error("BIP-44 and BIP-87 derivations collapsed to the same script")
	}
}

// TestDeriveScriptValidationErrors checks that DeriveScript refuses a threshold outside [1, n], a
// malformed xpub, more than 20 xpubs, an xpub of another network and a public key under private
// version bytes, and that DeriveAccountXpubs refuses the last as well.
func TestDeriveScriptValidationErrors(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	xpubs := generateTestXpubs(t, params, 3)

	_, _, err := DeriveScript(xpubs, 0, External, 0, params)
	if err == nil {
		t.Error("expected error for threshold 0")
	}

	_, _, err = DeriveScript(xpubs, 4, External, 0, params)
	if err == nil {
		t.Error("expected error for threshold > n")
	}

	_, _, err = DeriveScript([][]byte{[]byte("not-a-valid-xpub")}, 1, External, 0, params)
	if err == nil {
		t.Error("expected error for invalid xpub")
	}

	tooMany := generateTestXpubs(t, params, 21)
	if _, _, err = DeriveScript(tooMany, 1, External, 0, params); err == nil {
		t.Error("expected error for n > 20")
	}

	mainnetXpubs := generateTestXpubs(t, &chaincfg.MainNetParams, 1)
	if _, _, err = DeriveScript(mainnetXpubs, 1, External, 0, params); err == nil {
		t.Error("expected error for xpub whose network version does not match params")
	}

	asTprv := bytes.Clone(xpubs[0])
	copy(asTprv, params.HDPrivateKeyID[:])
	if _, _, err = DeriveScript([][]byte{asTprv}, 1, External, 0, params); err == nil {
		t.Error("expected error for a public key under the private version bytes")
	}
	if _, err = DeriveAccountXpubs([][]byte{asTprv}, 0, params); err == nil {
		t.Error("DeriveAccountXpubs: expected error for a public key under the private version bytes")
	}
}

// TestDeriveAccountXpubsErrors checks that DeriveAccountXpubs refuses an unparseable xpub, a
// wallet-level xpub of another network, an account-level xpub and a wallet-level key under another
// coin's child number. TestDeriveAccountXpubsNonHardenedStep checks the hardened range.
func TestDeriveAccountXpubsErrors(t *testing.T) {
	params := &chaincfg.RegressionNetParams

	if _, err := DeriveAccountXpubs([][]byte{[]byte("not-a-valid-xpub")}, 0, params); err == nil {
		t.Error("expected error for unparseable parent xpub")
	}

	mainnetParents := generateTestParents(t, &chaincfg.MainNetParams, 1)
	if _, err := DeriveAccountXpubs(mainnetParents, 0, params); err == nil {
		t.Error("expected error for parent xpub whose network version does not match params")
	}

	// An account-level xpub, depth 3.
	acct := generateTestXpubs(t, params, 1)
	if _, err := DeriveAccountXpubs(acct, 0, params); err == nil {
		t.Error("expected error for an account-level xpub (depth 3)")
	}

	// m/87'/0' under tpub version bytes; regtest is coin 1'.
	master, err := hdkeychain.NewMaster(bytes.Repeat([]byte{0x0A}, 32), params)
	if err != nil {
		t.Fatalf("master: %v", err)
	}
	wrongCoin := master
	for _, h := range []uint32{87, 0} { // coin 0' under a tpub
		if wrongCoin, err = wrongCoin.Derive(hdkeychain.HardenedKeyStart + h); err != nil {
			t.Fatalf("derive %d': %v", h, err)
		}
	}
	pub, err := wrongCoin.Neuter()
	if err != nil {
		t.Fatalf("neuter: %v", err)
	}
	if _, err := DeriveAccountXpubs([][]byte{btcdSerialization(pub)}, 0, params); err == nil {
		t.Error("expected error for a wallet-level key under another coin's child number")
	}
}

// TestDeriveScriptRejectsPrivateKey checks that DeriveScript and DeriveAccountXpubs refuse a
// serialized private extended key.
func TestDeriveScriptRejectsPrivateKey(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	master, err := hdkeychain.NewMaster(bytes.Repeat([]byte{0x09}, 32), params)
	if err != nil {
		t.Fatalf("master: %v", err)
	}
	// The private key m/87'/1', not neutered.
	priv := master
	for _, h := range []uint32{87, 1} {
		if priv, err = priv.Derive(hdkeychain.HardenedKeyStart + h); err != nil {
			t.Fatalf("derive %d': %v", h, err)
		}
	}
	privSerialized := btcdSerialization(priv) // xprv/tprv payload, key data 0x00 ‖ k

	if _, _, err := DeriveScript([][]byte{privSerialized}, 1, External, 0, params); err == nil {
		t.Error("DeriveScript: expected rejection of a private extended key")
	}
	if _, err := DeriveAccountXpubs([][]byte{privSerialized}, 0, params); err == nil {
		t.Error("DeriveAccountXpubs: expected rejection of a private extended key")
	}
}

// TestDeriveScriptRejectsDuplicateKeys checks that DeriveScript refuses a repeated signer key.
func TestDeriveScriptRejectsDuplicateKeys(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	xpubs := generateTestXpubs(t, params, 3)
	dup := [][]byte{xpubs[0], xpubs[0], xpubs[1]} // repeat signer 0

	if _, _, err := DeriveScript(dup, 2, External, 0, params); err == nil {
		t.Error("DeriveScript: expected rejection of duplicate signer keys")
	}
}

// TestDeriveScriptKnownAnswerAddress checks the P2WSH address of a fixed mainnet 2-of-3 at external
// leaf 0 against independentP2WSHAddress and a pinned literal.
func TestDeriveScriptKnownAnswerAddress(t *testing.T) {
	params := &chaincfg.MainNetParams
	// Account-level xpubs m/87'/0'/0.
	acct := generateTestXpubs(t, params, 3)

	script, _, err := DeriveScript(acct, 2, External, 0, params)
	if err != nil {
		t.Fatalf("DeriveScript: %v", err)
	}
	addr, err := utils.P2WSHAddress(script, params)
	if err != nil {
		t.Fatalf("P2WSHAddress: %v", err)
	}
	got := addr.EncodeAddress()

	want := independentP2WSHAddress(t, acct, 2, External, 0, params)
	if got != want {
		t.Fatalf("DeriveScript address %q != independent reconstruction %q", got, want)
	}

	// The 2-of-3 at m/87'/0'/0/0/0 of generateTestXpubs(t, &chaincfg.MainNetParams, 3).
	const knownAnswer = "bc1qfpg88srvztmwc90ysgpsky4fdam76rr3sa79wd5hr48780d3jn9skmjtdh"
	if got != knownAnswer {
		t.Fatalf("address %q != pinned known answer %q (update the literal only after verifying the change is intended)", got, knownAnswer)
	}
}

// independentP2WSHAddress returns the P2WSH address of the BIP-67 sorted k-of-n multisig at
// (chain, leaf) below acctXpubs, built without DeriveScript or a script builder: the script
// `OP_k <pk...> OP_n OP_CHECKMULTISIG` is assembled byte by byte and its SHA-256 is the witness
// program.
func independentP2WSHAddress(t *testing.T, acctXpubs [][]byte, k int, chain Chain, leaf uint32, params *chaincfg.Params) string {
	t.Helper()
	pubs := make([][]byte, len(acctXpubs))
	for i, x := range acctXpubs {
		// btcd parses the text form; the checksum is the serialization's.
		key, err := hdkeychain.NewKeyFromString(base58.Encode(append(bytes.Clone(x), chainhash.DoubleHashB(x)[:4]...)))
		if err != nil {
			t.Fatalf("parse[%d]: %v", i, err)
		}
		ck, err := key.Derive(uint32(chain))
		if err != nil {
			t.Fatalf("chain[%d]: %v", i, err)
		}
		lk, err := ck.Derive(leaf)
		if err != nil {
			t.Fatalf("leaf[%d]: %v", i, err)
		}
		pk, err := lk.ECPubKey()
		if err != nil {
			t.Fatalf("pubkey[%d]: %v", i, err)
		}
		pubs[i] = pk.SerializeCompressed()
	}
	sort.Slice(pubs, func(i, j int) bool { return bytes.Compare(pubs[i], pubs[j]) < 0 })

	n := len(pubs)
	if k < 1 || k > 16 || n < 1 || n > 16 {
		t.Fatalf("independent helper only supports 1..16 for k and n; got k=%d n=%d", k, n)
	}
	var script []byte
	script = append(script, byte(txscript.OP_1-1+k)) // OP_k (0x50+k for 1..16)
	for _, pk := range pubs {
		script = append(script, byte(len(pk))) // 0x21 push of 33 bytes
		script = append(script, pk...)
	}
	script = append(script, byte(txscript.OP_1-1+n)) // OP_n
	script = append(script, txscript.OP_CHECKMULTISIG)

	h := sha256.Sum256(script)
	addr, err := btcutil.NewAddressWitnessScriptHash(h[:], params)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	return addr.EncodeAddress()
}

// TestDeriveScriptLargeN checks that, for n in 17..20, DeriveScript pushes k and n as OP_1..OP_16
// when at most 16 and as minimal script numbers otherwise, and that OP_CHECKMULTISIG is the
// script's only other non-key opcode.
func TestDeriveScriptLargeN(t *testing.T) {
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
		xpubs := generateTestXpubs(t, params, n)
		for _, k := range []int{1, n / 2, n} {
			witnessScript, _, err := DeriveScript(xpubs, k, External, 0, params)
			if err != nil {
				t.Fatalf("DeriveScript(n=%d, k=%d): %v", n, k, err)
			}
			if witnessScript == nil {
				t.Fatalf("DeriveScript(n=%d, k=%d): nil script", n, k)
			}

			// Leading bytes: minimal push of threshold k.
			want := expectedHead(k)
			if !bytes.Equal(witnessScript[:len(want)], want) {
				t.Errorf("n=%d, k=%d: head bytes = % x, want % x", n, k, witnessScript[:len(want)], want)
			}

			// Trailing bytes: <push n> OP_CHECKMULTISIG.
			wantTail := append(expectedHead(n), txscript.OP_CHECKMULTISIG)
			tail := witnessScript[len(witnessScript)-len(wantTail):]
			if !bytes.Equal(tail, wantTail) {
				t.Errorf("n=%d, k=%d: tail bytes = % x, want % x", n, k, tail, wantTail)
			}

			// The non-key opcodes must be exactly <push k> <push n> OP_CHECKMULTISIG.
			tok := txscript.MakeScriptTokenizer(0, witnessScript)
			var ops []byte
			for tok.Next() {
				op := tok.Opcode()
				// Skip the key pushes.
				if len(tok.Data()) == 33 {
					continue
				}
				ops = append(ops, op)
				// byte(OP_1-1+x) for x in 17..20 gives OP_NOP, OP_VER, OP_IF or OP_NOTIF.
				if op == txscript.OP_NOP || op == txscript.OP_VER || op == txscript.OP_IF || op == txscript.OP_NOTIF {
					t.Errorf("n=%d, k=%d: unexpected control opcode 0x%02x in script — n>16 regression?", n, k, op)
				}
			}
			if err := tok.Err(); err != nil {
				t.Errorf("n=%d, k=%d: tokenizer: %v", n, k, err)
			}
			if len(ops) != 3 || ops[len(ops)-1] != txscript.OP_CHECKMULTISIG {
				t.Errorf("n=%d, k=%d: non-pubkey ops = % x, want [<k>, <n>, OP_CHECKMULTISIG]", n, k, ops)
			}
		}
	}
}

func TestDeriveScriptRejectsNTooLarge(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	xpubs := generateTestXpubs(t, params, 21)
	_, _, err := DeriveScript(xpubs, 11, External, 0, params)
	if err == nil {
		t.Fatal("expected error for n=21 (exceeds OP_CHECKMULTISIG limit of 20)")
	}
}

// TestDeriveKeysRefusesAnUnknownChain checks that DeriveKeys refuses a chain other than External
// and Internal.
func TestDeriveKeysRefusesAnUnknownChain(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	xpubs := generateTestXpubs(t, params, 1)
	if _, err := DeriveKeys(xpubs, Chain(2), 0, params); err == nil {
		t.Error("expected error for chain 2")
	}
}
