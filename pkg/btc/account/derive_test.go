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

// generateTestParents produces n deterministic wallet-level (parent) xpubs at
// m/87'/coin' for params' coin type from fixed seeds — the form the registry
// publishes. Reproducible across test runs.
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
		for _, hard := range []uint32{87, coin} { // m/87'/coin' — wallet-level (parent), hardened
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

// generateTestXpubs produces n deterministic account-level xpubs at the
// non-hardened account m/87'/coin'/0 (BIP-87): generateTestParents' wallet-level
// keys through DeriveAccountXpubs — the production shape.
func generateTestXpubs(t *testing.T, params *chaincfg.Params, n int) [][]byte {
	t.Helper()
	acctXpubs, err := DeriveAccountXpubs(generateTestParents(t, params, n), 0, params) // account 0, NON-hardened
	if err != nil {
		t.Fatalf("DeriveAccountXpubs: %v", err)
	}
	return acctXpubs
}

// TestDeriveAccountXpubsNonHardenedStep proves the account-level xpub is the
// NON-HARDENED CKDpub child of the published wallet-level (parent) xpub at
// accountIndex, and that the resulting
// account xpub feeds DeriveScript. Also pins the hardened-range
// rejection (accountIndex >= 2^31 cannot be derived from a public parent).
func TestDeriveAccountXpubsNonHardenedStep(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	const accountIndex = 7

	// Parent (wallet-level) xpub at m/87'/1' (regtest coin_type).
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

	// Independently derive the expected account xpub: parent / accountIndex,
	// NON-hardened (no HardenedKeyStart offset).
	wantAcct, err := parentXpub.Derive(accountIndex)
	if err != nil {
		t.Fatalf("manual non-hardened account derive: %v", err)
	}
	if want := btcdSerialization(wantAcct); !bytes.Equal(got[0], want) {
		t.Errorf("account xpub = %x, want non-hardened child %x", got[0], want)
	}

	// The derived account xpub must feed DeriveScript cleanly.
	if _, _, err := DeriveScript(got, 1, External, 0, params); err != nil {
		t.Fatalf("DeriveScript on derived account xpub: %v", err)
	}

	// accountIndex in the hardened range is unreachable from a public parent.
	if _, err := DeriveAccountXpubs([][]byte{btcdSerialization(parentXpub)}, 1<<31, params); err == nil {
		t.Error("expected reject for accountIndex >= 2^31 (hardened range)")
	}
}

func TestDeriveScriptBasicProperties(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	xpubs := generateTestXpubs(t, params, 3)

	// 2-of-3 multisig at external chain, index 0
	witnessScript, pubkeys, err := DeriveScript(xpubs, 2, External, 0, params)
	if err != nil {
		t.Fatalf("DeriveScript: %v", err)
	}

	// Should have 3 sorted pubkeys, each 33 bytes
	if len(pubkeys) != 3 {
		t.Fatalf("expected 3 pubkeys, got %d", len(pubkeys))
	}
	for i, pk := range pubkeys {
		if len(pk) != 33 {
			t.Errorf("pubkey[%d] length = %d, want 33", i, len(pk))
		}
	}

	// Pubkeys should be BIP-67 sorted (lexicographic)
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

// DeriveKeys gives the keys DeriveScript lists, in its order, and needs no
// threshold.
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

func TestDeriveScriptDeterministicAndDifferentIndices(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	xpubs := generateTestXpubs(t, params, 3)

	// Same inputs should produce same output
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

	// Different leaf index should produce different script
	script3, _, err := DeriveScript(xpubs, 2, External, 1, params)
	if err != nil {
		t.Fatalf("DeriveScript 3: %v", err)
	}
	if bytes.Equal(script1, script3) {
		t.Error("different leaf index produced same script")
	}

	// Different chain should produce different script
	script4, _, err := DeriveScript(xpubs, 2, Internal, 0, params)
	if err != nil {
		t.Fatalf("DeriveScript 4: %v", err)
	}
	if bytes.Equal(script1, script4) {
		t.Error("different chain produced same script")
	}
}

// generateLegacyBIP44Xpubs is the BIP-44 counterpart of generateTestXpubs:
// it derives at m/44'/0'/0' instead of m/87'/0'/0. Used to pin the back-compat
// claim that pre-BIP-87 wallets
// (with derivationPathPrefix = m/44'/0'/accountIndex') still work through the
// derive stack unchanged. DeriveScript takes xpubs as strings — it does not
// see the path — so this test guards against any future change that would
// implicitly bind DeriveScript to a particular purpose level.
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
		for _, hard := range []uint32{44, 0, 0} { // BIP-44 legacy hierarchy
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

func TestDeriveScriptLegacyBIP44Compat(t *testing.T) {
	params := &chaincfg.RegressionNetParams

	bip87 := generateTestXpubs(t, params, 3)
	bip44 := generateLegacyBIP44Xpubs(t, params, 3)

	// BIP-44 and BIP-87 must produce different xpubs from the same seeds
	// (otherwise the migration would be a no-op).
	for i := range bip87 {
		if bytes.Equal(bip87[i], bip44[i]) {
			t.Fatalf("xpub[%d] is identical across BIP-44 and BIP-87 paths — derivation is not path-sensitive", i)
		}
	}

	// Both must derive through DeriveScript.
	script87, _, err := DeriveScript(bip87, 2, External, 0, params)
	if err != nil {
		t.Fatalf("DeriveScript BIP-87: %v", err)
	}
	script44, _, err := DeriveScript(bip44, 2, External, 0, params)
	if err != nil {
		t.Fatalf("DeriveScript BIP-44: %v", err)
	}

	// The two script sets must be disjoint — different xpubs ⇒ different scripts.
	if bytes.Equal(script87, script44) {
		t.Error("BIP-44 and BIP-87 derivations collapsed to the same script")
	}
}

func TestDeriveScriptValidationErrors(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	xpubs := generateTestXpubs(t, params, 3)

	// threshold too low
	_, _, err := DeriveScript(xpubs, 0, External, 0, params)
	if err == nil {
		t.Error("expected error for threshold 0")
	}

	// threshold too high
	_, _, err = DeriveScript(xpubs, 4, External, 0, params)
	if err == nil {
		t.Error("expected error for threshold > n")
	}

	// invalid xpub string
	_, _, err = DeriveScript([][]byte{[]byte("not-a-valid-xpub")}, 1, External, 0, params)
	if err == nil {
		t.Error("expected error for invalid xpub")
	}

	// n exceeds the OP_CHECKMULTISIG limit of 20.
	tooMany := generateTestXpubs(t, params, 21)
	if _, _, err = DeriveScript(tooMany, 1, External, 0, params); err == nil {
		t.Error("expected error for n > 20")
	}

	// well-formed xpub for the wrong network fails the version check.
	mainnetXpubs := generateTestXpubs(t, &chaincfg.MainNetParams, 1)
	if _, _, err = DeriveScript(mainnetXpubs, 1, External, 0, params); err == nil {
		t.Error("expected error for xpub whose network version does not match params")
	}

	// The network's PRIVATE version bytes on public key data are refused too.
	asTprv := bytes.Clone(xpubs[0])
	copy(asTprv, params.HDPrivateKeyID[:])
	if _, _, err = DeriveScript([][]byte{asTprv}, 1, External, 0, params); err == nil {
		t.Error("expected error for a public key under the private version bytes")
	}
	if _, err = DeriveAccountXpubs([][]byte{asTprv}, 0, params); err == nil {
		t.Error("DeriveAccountXpubs: expected error for a public key under the private version bytes")
	}
}

// TestDeriveAccountXpubsErrors covers the reachable failure branches of
// DeriveAccountXpubs: an unparseable parent xpub, a well-formed parent xpub
// for the wrong network, a key at the wrong depth, and a wallet-level key
// under another coin's child number. (The hardened-range guard is covered in
// TestDeriveAccountXpubsNonHardenedStep.)
func TestDeriveAccountXpubsErrors(t *testing.T) {
	params := &chaincfg.RegressionNetParams

	if _, err := DeriveAccountXpubs([][]byte{[]byte("not-a-valid-xpub")}, 0, params); err == nil {
		t.Error("expected error for unparseable parent xpub")
	}

	mainnetParents := generateTestParents(t, &chaincfg.MainNetParams, 1)
	if _, err := DeriveAccountXpubs(mainnetParents, 0, params); err == nil {
		t.Error("expected error for parent xpub whose network version does not match params")
	}

	// An ACCOUNT-level xpub (depth 3) is refused: applying the account step to
	// it would silently derive one level too deep and yield plausible but
	// wrong keys.
	acct := generateTestXpubs(t, params, 1)
	if _, err := DeriveAccountXpubs(acct, 0, params); err == nil {
		t.Error("expected error for an account-level xpub (depth 3)")
	}

	// A wallet-level key under another coin's child number is refused even
	// though its version bytes match: m/87'/0' serialized as a tpub is still a
	// mainnet key (regtest is coin 1').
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

// TestDeriveRejectsPrivateKey ensures a serialized private extended key
// (xprv/tprv) is rejected in the public-key inputs: IsForNet alone is true for
// private keys, so an explicit IsPrivate guard is required. Secret material must
// never be accepted where a public key is expected.
func TestDeriveScriptRejectsPrivateKey(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	master, err := hdkeychain.NewMaster(bytes.Repeat([]byte{0x09}, 32), params)
	if err != nil {
		t.Fatalf("master: %v", err)
	}
	// A depth-2 PRIVATE extended key (not neutered): m/87'/1'.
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

// TestDeriveRejectsDuplicateKeys ensures a repeated signer key is rejected: a
// k-of-n with duplicates collapses signer independence (one holder can satisfy
// multiple CHECKMULTISIG slots), so it is not a genuine k-of-n multisig.
func TestDeriveScriptRejectsDuplicateKeys(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	xpubs := generateTestXpubs(t, params, 3)
	dup := [][]byte{xpubs[0], xpubs[0], xpubs[1]} // repeat signer 0

	if _, _, err := DeriveScript(dup, 2, External, 0, params); err == nil {
		t.Error("DeriveScript: expected rejection of duplicate signer keys")
	}
}

// TestDeriveScriptKnownAnswerAddress pins the P2WSH address of the multisig for
// a fixed 2-of-3 wallet (deterministic seeds) against an INDEPENDENT
// reconstruction and a hard-coded literal. The reconstruction assembles the
// witnessScript from raw bytes (no ScriptBuilder), so a logic bug in
// DeriveScript — dropped BIP-67 sort, wrong chain/leaf index, wrong opcode —
// diverges and is caught. The literal freezes behaviour against a
// shared-primitive change.
func TestDeriveScriptKnownAnswerAddress(t *testing.T) {
	params := &chaincfg.MainNetParams
	// The production path m/87'/0'/0: the account step applied ONCE to the
	// wallet-level parents.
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

	// Pinned for the production path m/87'/0'/0. The previous literal was
	// derived with the account step applied twice (m/87'/0'/0/0), which
	// DeriveAccountXpubs now refuses.
	const knownAnswer = "bc1qfpg88srvztmwc90ysgpsky4fdam76rr3sa79wd5hr48780d3jn9skmjtdh"
	if got != knownAnswer {
		t.Fatalf("address %q != pinned known answer %q (update the literal only after verifying the change is intended)", got, knownAnswer)
	}
}

// independentP2WSHAddress derives the sorted k-of-n P2WSH address the same way
// BIP-67/BIP-141 define it but WITHOUT reusing DeriveScript's script-building path: it
// CKDpubs each account xpub to (chain, leaf), BIP-67 sorts the compressed
// pubkeys, hand-assembles `OP_k <pk...> OP_n OP_CHECKMULTISIG` as raw bytes,
// SHA256s it, and bech32-encodes the witness-v0 program.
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

// TestDeriveLargeN exercises the n=17..20 range that triggers the
// AddInt64 minimal scriptNum push path (vs. OP_1..OP_16). A regression
// to byte(OP_1-1+x) would emit OP_NOP (0x61) for n=17, OP_VER (0x62)
// for n=18, etc., yielding an unspendable script. escrow.Script encodes
// k and n the same way.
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

			// Sanity: tokenise the script and check that we see no OP_NOP /
			// OP_VER / OP_IF / OP_NOTIF (which the buggy byte(OP_1-1+x)
			// encoding would have injected for x in 17..20) and the
			// non-pubkey ops are exactly [<push k>, ..., <push n>,
			// OP_CHECKMULTISIG].
			tok := txscript.MakeScriptTokenizer(0, witnessScript)
			var ops []byte
			for tok.Next() {
				op := tok.Opcode()
				// Skip the pubkey pushes (data-driven, 33-byte payloads).
				if len(tok.Data()) == 33 {
					continue
				}
				ops = append(ops, op)
				// A bug-injected OP_NOP (0x61), OP_VER (0x62), OP_IF (0x63)
				// or OP_NOTIF (0x64) would fire here.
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

// The chain is External or Internal; any other value is refused rather than
// derived onto a path no wallet scans.
func TestDeriveKeysRefusesAnUnknownChain(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	xpubs := generateTestXpubs(t, params, 1)
	if _, err := DeriveKeys(xpubs, Chain(2), 0, params); err == nil {
		t.Error("expected error for chain 2")
	}
}
