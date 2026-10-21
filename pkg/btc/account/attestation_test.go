package account

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/btcsuite/btcd/btcutil/base58"
	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
)

// testMainnetXpub is the fixed BIP-32 mainnet WALLET-LEVEL (parent) xpub used
// across all attestation_test fixtures — depth 2 (m/87'/0'), since the account
// level is a NON-HARDENED child at accountIndex.
// Mainnet version byte ⇒ MainNetParams. Deterministically generated from seed
// 0x2a×32 → m/87'/0' (the same shape xpubAtDepth(t, params, 87, 0) produces).
const testMainnetXpub = "xpub6AA1xY86BDWPPrATRwypWcB7Z5Kxu2fhAdTLDTUXKbL7mMQ9NJXwnvsitFKg3bCMBComzwbdo3Je1zwAY1GMgfrXbtC2gPknszPQETGv2d1"

// validXpubs returns a fixed 2-of-3 xpub set that Validate accepts on
// mainnet. The three keys are DISTINCT (deterministic seeds 1..3, m/87'/0') —
// Validate rejects duplicate signers, so a genuine k-of-n fixture must use
// independent keys. Tests that don't care about xpub identity reuse it; tests
// that probe network-identity or n-bound assertions construct their own.
func validXpubs() []string {
	return []string{
		"xpub6BT5TaYRGEymDz7PN6eEwJHaZuR3cDbLaLZGAaGn42YLo5rhz76cUcTnJ9zexAewNRCgCG8bV8PmCzveQCnQGfn7sFyWt2P5WnzSo4S7RRa",
		"xpub6AizowepZHn9HVBcyFtePudx2ufnhKNNjQCZLnwuzjBrhXnmwKk7b2SAhcXw1ddfgrme9FyBZUspiMRJmX5bGxQLgoGpLtSTUoeyKY6xTCP",
		"xpub6BbwkRCpSqWb354VTWBzLUEdErvYucHhdDMJ7irvkiXCzR3EJTUH81aKn3JvU9f9ryFCS8JWQr9NNfSF8oB9JyYPB3ERx6DXjfujuUeWLib",
	}
}

// publicKeys is xpubs as the request carries them: the 78-byte serialization
// of each, the Base58Check payload without its checksum. A string that does
// not decode to one is carried as its own bytes, so a malformed key still
// reaches Validate.
func publicKeys(xpubs []string) [][]byte {
	out := make([][]byte, len(xpubs))
	for i, x := range xpubs {
		decoded := base58.Decode(x)
		if len(decoded) != SerializedXpubLen+4 {
			out[i] = []byte(x)
			continue
		}
		out[i] = decoded[:SerializedXpubLen]
	}
	return out
}

// solidityReservedTagsCount mirrors MintingTagManager._reservedTagsCount in
// flare-smart-contracts-v2, and verifierAnchorCountCap mirrors the
// `1 <= anchors.length <= 32` bound the FDC verifier enforces (and that
// the WalletPayments diamond relies on). They are
// duplicated here ON PURPOSE: the reserved derivation-index layout is a
// protocol-wide constant, NOT a per-wallet attestation field, so its
// cross-repo agreement is not enforced on the wire. This test is the Go half
// of that guard — if someone edits the Go layout constants, this fails and
// forces the Solidity side to be revisited rather than letting user-deposit
// indices silently collide with the anchor / protocol-reserved bands.
const (
	solidityReservedTagsCount = 256
	verifierAnchorCountCap    = 32
)

// TestReservedLayoutInvariants pins the derivation-index reserved layout and
// its cross-repo mirror values.
func TestReservedLayoutInvariants(t *testing.T) {
	// The two externally-mirrored constants.
	if MaxReservedAddresses != solidityReservedTagsCount {
		t.Errorf("MaxReservedAddresses = %d, but MintingTagManager._reservedTagsCount is %d; "+
			"user deposits start at index MaxReservedAddresses, so these MUST agree",
			MaxReservedAddresses, solidityReservedTagsCount)
	}
	if MaxAnchors != verifierAnchorCountCap {
		t.Errorf("MaxAnchors = %d, but the FDC verifier / WalletPayments anchors.length cap is %d; "+
			"these MUST agree", MaxAnchors, verifierAnchorCountCap)
	}

	// Band ordering: anchors [0, MaxAnchors) | protocol-reserved
	// [MaxAnchors, MaxReservedAddresses) | user deposits [MaxReservedAddresses, ...).
	if 0 >= MaxAnchors || MaxAnchors >= MaxReservedAddresses {
		t.Fatalf("reserved bands out of order: MaxAnchors=%d MaxReservedAddresses=%d "+
			"(want 0 < MaxAnchors < MaxReservedAddresses)", MaxAnchors, MaxReservedAddresses)
	}

	// FirstProtocolReservedIndex is the first slot past the anchor band, and
	// must leave a non-empty protocol-reserved band before user deposits.
	if FirstProtocolReservedIndex != MaxAnchors {
		t.Errorf("FirstProtocolReservedIndex = %d, want MaxAnchors = %d",
			FirstProtocolReservedIndex, MaxAnchors)
	}
	if FirstProtocolReservedIndex >= MaxReservedAddresses {
		t.Errorf("FirstProtocolReservedIndex = %d must be < MaxReservedAddresses = %d "+
			"(protocol-reserved band would be empty)", FirstProtocolReservedIndex, MaxReservedAddresses)
	}

	// FAssets' default N must fit inside the anchor band.
	if 1 > ActiveAnchors || ActiveAnchors > MaxAnchors {
		t.Errorf("ActiveAnchors = %d out of [1, MaxAnchors=%d]", ActiveAnchors, MaxAnchors)
	}
}

func TestValidateHappyPath(t *testing.T) {
	b := &Configured{
		AccountIndex: 0,
		PublicKeys:   publicKeys(validXpubs()),
		Threshold:    2,
		Anchors:      defaultAnchorSet(),
	}
	if err := b.Validate(&chaincfg.MainNetParams); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestValidateHappyPathHigherAccountIndex(t *testing.T) {
	// AccountIndex is variable (one published parent xpub serves many accounts,
	// each a non-hardened child); pin a non-zero value to confirm the verifier
	// handles it.
	b := &Configured{
		AccountIndex: 7,
		PublicKeys:   publicKeys(validXpubs()),
		Threshold:    2,
		Anchors:      defaultAnchorSet(),
	}
	if err := b.Validate(&chaincfg.MainNetParams); err != nil {
		t.Fatalf("Validate with non-zero accountIndex: %v", err)
	}
}

// xpubAtDepth derives an xpub stopping after the given hardened levels, so
// callers can produce a key at an arbitrary BIP-32 depth (e.g. depth 2 for
// m/87'/0', one level short of the account level).
func xpubAtDepth(t *testing.T, params *chaincfg.Params, hardened ...uint32) string {
	t.Helper()
	k, err := hdkeychain.NewMaster(bytes.Repeat([]byte{0x2a}, 32), params)
	if err != nil {
		t.Fatalf("master: %v", err)
	}
	for _, h := range hardened {
		if k, err = k.Derive(hdkeychain.HardenedKeyStart + h); err != nil {
			t.Fatalf("derive %d': %v", h, err)
		}
	}
	xpub, err := k.Neuter()
	if err != nil {
		t.Fatalf("neuter: %v", err)
	}
	return xpub.String()
}

// generateTestParentXpubs produces n deterministic WALLET-LEVEL (parent) xpubs
// at m/87'/0' (BIP-32 depth 2) from per-key seeds, network-appropriate version
// byte. These are the shape the attestation now expects (the account level is a
// non-hardened child at accountIndex) — the
// depth-2 counterpart of derive_test.go's account-level generateTestXpubs.
func generateTestParentXpubs(t *testing.T, params *chaincfg.Params, n int) []string {
	t.Helper()
	coin, err := CoinTypeFor(params)
	if err != nil {
		t.Fatalf("coin for %s: %v", params.Name, err)
	}
	out := make([]string, n)
	for i := range n {
		k, err := hdkeychain.NewMaster(bytes.Repeat([]byte{byte(i + 1)}, 32), params)
		if err != nil {
			t.Fatalf("master[%d]: %v", i, err)
		}
		for _, h := range []uint32{87, coin} { // m/87'/coin' — wallet (parent) level, the network's coin
			if k, err = k.Derive(hdkeychain.HardenedKeyStart + h); err != nil {
				t.Fatalf("derive %d': %v", h, err)
			}
		}
		xpub, err := k.Neuter()
		if err != nil {
			t.Fatalf("neuter[%d]: %v", i, err)
		}
		out[i] = xpub.String()
	}
	return out
}

// TestValidateRejectsAnotherCoin: a key at the right depth and under the
// network's version bytes is still refused when its child number is another
// coin. m/87'/0' re-serialized as a tpub is a MAINNET key, and on a test
// network it would put mainnet keys behind a test wallet.
func TestValidateRejectsAnotherCoin(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	keys := generateTestParentXpubs(t, params, 3)
	k, err := hdkeychain.NewMaster(bytes.Repeat([]byte{9}, 32), params)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range []uint32{87, 0} { // coin 0' under a tpub
		if k, err = k.Derive(hdkeychain.HardenedKeyStart + h); err != nil {
			t.Fatal(err)
		}
	}
	pub, err := k.Neuter()
	if err != nil {
		t.Fatal(err)
	}
	keys[1] = pub.String()
	b := &Configured{AccountIndex: 0, PublicKeys: publicKeys(keys), Threshold: 2, Anchors: defaultAnchorSet()}
	err = b.Validate(params)
	if err == nil || !strings.Contains(err.Error(), "not coin 1'") {
		t.Fatalf("a coin-0' key passed on regtest: %v", err)
	}
}

// TestValidateSignersRejectsNonParentLevelDepth pins the per-key depth check
// on BtcAccountConfigured: every published xpub must be at the WALLET
// (parent) level (BIP-32 depth 2, m/87'/coin'). The account level is a
// non-hardened child at accountIndex, so a depth-3 (account-level) xpub is
// one level too deep and is rejected.
// Called directly (rather than via Validate) so the depth assertion is
// isolated.
func TestValidateSignersRejectsNonParentLevelDepth(t *testing.T) {
	params := &chaincfg.MainNetParams

	// Depth-3 xpub: m/87'/0'/0' — the (old) account level, now one level too deep.
	// Single key with threshold 1 so the depth check (not a count/duplicate check)
	// is what rejects it.
	deep := xpubAtDepth(t, params, 87, 0, 0)
	err := ValidateSigners(publicKeys([]string{deep}), 1, params)
	if err == nil {
		t.Fatal("expected rejection of a depth-3 xpub, got nil")
	}
	if !strings.Contains(err.Error(), "depth 3") || !strings.Contains(err.Error(), "depth 2") {
		t.Errorf("error %q should name the actual depth (3) and the expected wallet-level depth (2)", err)
	}

	// Distinct depth-2 xpubs: m/87'/0' — the wallet (parent) level — must pass.
	good := validXpubs()
	if err := ValidateSigners(publicKeys(good[:2]), 2, params); err != nil {
		t.Fatalf("wallet-level (depth-2) parent xpubs should validate: %v", err)
	}
}

// TestValidateRejectsKeysThreshold pins the BIP-32 / multisig invariants
// that the attestation layer must enforce *before* any tx-construction code
// reaches the wallet: no keys, n>20 (the OP_CHECKMULTISIG cap), threshold out
// of [1, n], a malformed or raw (not base58) key, a repeated signer, and a
// cross-network xpub (mainnet xpub bound to a testnet wallet).
func TestValidateRejectsKeysThreshold(t *testing.T) {
	good := validXpubs() // 3 mainnet xpubs
	manyXpubs := make([]string, 21)
	for i := range manyXpubs {
		manyXpubs[i] = testMainnetXpub
	}

	cases := []struct {
		name      string
		xpubs     []string
		keys      [][]byte // the request's bytes, when they are not publicKeys(xpubs)
		threshold uint64
		params    *chaincfg.Params
		want      string
	}{
		{"empty xpubs", nil, nil, 1, &chaincfg.MainNetParams, "no keys"},
		{"n=21 exceeds CHECKMULTISIG cap", manyXpubs, nil, 11, &chaincfg.MainNetParams, "exceed the OP_CHECKMULTISIG limit"},
		{"threshold 0", good, nil, 0, &chaincfg.MainNetParams, "threshold 0 is not a k of 3"},
		{"threshold > n", good, nil, 4, &chaincfg.MainNetParams, "threshold 4 is not a k of 3"},
		{"threshold beyond any int", good, nil, 1<<63 + 2, &chaincfg.MainNetParams, "is not a k of 3"},
		{"malformed xpub", []string{"not-an-xpub", testMainnetXpub, testMainnetXpub}, nil, 2, &chaincfg.MainNetParams, "parsing key 0"},
		{name: "Base58Check text instead of the serialization", keys: [][]byte{[]byte(good[0]), publicKeys(good)[1], publicKeys(good)[2]},
			threshold: 2, params: &chaincfg.MainNetParams, want: "parsing key 0 as a serialized extended key: 111 bytes"},
		{"duplicate signer", []string{good[0], good[0], good[1]}, nil, 2, &chaincfg.MainNetParams, "duplicates key 0"},
		// Mainnet xpub bound to a testnet wallet — the version-byte check
		// must catch this even though every other field is well-formed.
		{"network mismatch", good, nil, 2, &chaincfg.TestNet3Params, "do not match network"},
		// The private version bytes on public key data: btcd's IsForNet counts
		// them as the network's, the registry does not.
		{name: "xprv version bytes on a public key", keys: [][]byte{withVersion(publicKeys(good)[0], chaincfg.MainNetParams.HDPrivateKeyID),
			publicKeys(good)[1], publicKeys(good)[2]}, threshold: 2, params: &chaincfg.MainNetParams, want: "key 0 version bytes do not match network"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			keys := c.keys
			if keys == nil {
				keys = publicKeys(c.xpubs)
			}
			b := &Configured{
				AccountIndex: 0,
				PublicKeys:   keys,
				Threshold:    c.threshold,
				Anchors:      defaultAnchorSet(),
			}
			err := b.Validate(c.params)
			if err == nil {
				t.Fatalf("expected reject for %s, got nil", c.name)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %q does not contain %q", err, c.want)
			}
		})
	}
}

// withVersion returns a copy of a serialized key with its version bytes set to
// version.
func withVersion(serialized []byte, version [4]byte) []byte {
	out := bytes.Clone(serialized)
	copy(out, version[:])
	return out
}

// respell serializes an xpub carrying keyOf's public key and every other field
// of rest, with edit (if any) applied to the compressed key, chain code, parent
// fingerprint and child number.
func respell(t *testing.T, keyOf, rest string, edit func(pub, chainCode, parentFP []byte, child *uint32)) string {
	t.Helper()
	k, err := hdkeychain.NewKeyFromString(keyOf)
	if err != nil {
		t.Fatalf("parse %s: %v", keyOf, err)
	}
	pk, err := k.ECPubKey()
	if err != nil {
		t.Fatalf("pubkey of %s: %v", keyOf, err)
	}
	r, err := hdkeychain.NewKeyFromString(rest)
	if err != nil {
		t.Fatalf("parse %s: %v", rest, err)
	}
	pub := pk.SerializeCompressed()
	chainCode := r.ChainCode()
	parentFP := binary.BigEndian.AppendUint32(nil, r.ParentFingerprint())
	child := r.ChildIndex()
	if edit != nil {
		edit(pub, chainCode, parentFP, &child)
	}
	return hdkeychain.NewExtendedKey(r.Version(), pub, chainCode, parentFP, r.Depth(), child, false).String()
}

// TestValidateSignerIsThePublicKey pins what the duplicate-signer rule
// compares: the public key up to sign, not the serialization. Each variant
// carries good[0]'s X coordinate under a chain code, parent fingerprint or
// parity byte that Validate does not constrain, and is accepted in good[0]'s
// place; beside good[0] it is the same key holder in a second slot, and is
// refused. The negated variants flip the parity byte: -P, whose private key is
// the negation of P's. The child number is not among them: Validate requires
// it to be the network's coin, so a respelled one is refused alone
// (TestValidateRejectsAnotherCoin).
func TestValidateSignerIsThePublicKey(t *testing.T) {
	good := validXpubs()
	variants := []struct {
		name string
		edit func(pub, chainCode, parentFP []byte, child *uint32)
	}{
		{"different chain code", func(_, cc, _ []byte, _ *uint32) { cc[0] ^= 0xff }},
		{"different parent fingerprint", func(_, _, fp []byte, _ *uint32) { fp[0] ^= 0xff }},
		{"negated key", func(pub, _, _ []byte, _ *uint32) { pub[0] ^= 0x01 }},
		{"negated key, different chain code", func(pub, cc, _ []byte, _ *uint32) { pub[0] ^= 0x01; cc[0] ^= 0xff }},
	}
	for _, v := range variants {
		t.Run(v.name, func(t *testing.T) {
			same := respell(t, good[0], good[0], v.edit)
			if same == good[0] {
				t.Fatal("the variant serializes identically to good[0]; it tests nothing")
			}
			alone := &Configured{
				PublicKeys: publicKeys([]string{same, good[1], good[2]}),
				Threshold:  2,
				Anchors:    defaultAnchorSet(),
			}
			if err := alone.Validate(&chaincfg.MainNetParams); err != nil {
				t.Fatalf("the variant is not a valid key by itself: %v", err)
			}
			twice := &Configured{
				PublicKeys: publicKeys([]string{good[0], good[1], same}),
				Threshold:  2,
				Anchors:    defaultAnchorSet(),
			}
			err := twice.Validate(&chaincfg.MainNetParams)
			if err == nil {
				t.Fatal("expected reject: key 2 carries key 0's X coordinate")
			}
			if !strings.Contains(err.Error(), "key 2 duplicates key 0") {
				t.Errorf("error %q does not name the repeated signer", err)
			}
		})
	}

	// The converse: every field but the X coordinate equal to good[0]'s, parity
	// byte included, is a different signer.
	k0, err := hdkeychain.NewKeyFromString(good[0])
	if err != nil {
		t.Fatalf("parse good[0]: %v", err)
	}
	pub0, err := k0.ECPubKey()
	if err != nil {
		t.Fatalf("pubkey of good[0]: %v", err)
	}
	parity := func(pub, _, _ []byte, _ *uint32) { pub[0] = pub0.SerializeCompressed()[0] }
	b := &Configured{
		PublicKeys: publicKeys([]string{good[0], good[1], respell(t, good[2], good[0], parity)}),
		Threshold:  2,
		Anchors:    defaultAnchorSet(),
	}
	if err := b.Validate(&chaincfg.MainNetParams); err != nil {
		t.Fatalf("two xpubs differing only in the X coordinate were refused: %v", err)
	}
}

// TestValidateRoundTripsToDeriveScript proves that the attestation-layer
// xpub/threshold validation accepts exactly the inputs DeriveScript also
// accepts. A mismatch between the two would let the attestation pass an
// (Xpubs, k) pair that subsequently fails inside DeriveScript — surfacing as a
// runtime error in tx construction rather than at attestation time.
func TestValidateRoundTripsToDeriveScript(t *testing.T) {
	params := &chaincfg.RegressionNetParams
	const accountIndex = 0
	parentXpubs := generateTestParentXpubs(t, params, 3)

	b := &Configured{
		AccountIndex: accountIndex,
		PublicKeys:   publicKeys(parentXpubs),
		Threshold:    2,
		Anchors:      defaultAnchorSet(),
	}
	if err := b.Validate(params); err != nil {
		t.Fatalf("Validate with parent xpubs: %v", err)
	}
	// The same parent xpubs must round-trip through the non-hardened account
	// step (DeriveAccountXpubs) and then DeriveScript cleanly — proving the
	// attestation accepts exactly what the script-derivation path consumes.
	acctXpubs, err := DeriveAccountXpubs(publicKeys(parentXpubs), accountIndex, params)
	if err != nil {
		t.Fatalf("DeriveAccountXpubs: %v", err)
	}
	if _, _, err := DeriveScript(acctXpubs, 2, External, 0, params); err != nil {
		t.Fatalf("DeriveScript with derived account xpubs: %v", err)
	}
}

// TestValidateRejectsAccountIndexInHardenedRange pins the BIP-32 bound: the
// account is a non-hardened child, so its index must be < 2^31.
func TestValidateRejectsAccountIndexInHardenedRange(t *testing.T) {
	// 2^31 is the smallest value already in the hardened range.
	const reservedHardened = uint32(1) << 31
	b := &Configured{
		AccountIndex: reservedHardened,
		PublicKeys:   publicKeys(validXpubs()),
		Threshold:    2,
		Anchors:      defaultAnchorSet(),
	}
	err := b.Validate(&chaincfg.MainNetParams)
	if err == nil {
		t.Fatal("expected reject for accountIndex >= 2^31")
	}
	if !strings.Contains(err.Error(), "hardened range") {
		t.Errorf("error %q does not flag hardened-range overflow", err)
	}
}

// --- Anchor-set tests ---

// defaultAnchorSet returns a representative valid anchor set: N=ActiveAnchors
// (8) chains. The array is order-significant — anchors[i] is chain i at
// derivation index i; there are no anchorIndex, derivation-index, or value
// fields. Used as the happy-path Anchors value across the tests.
func defaultAnchorSet() []Anchor {
	anchors := make([]Anchor, ActiveAnchors)
	for i := range uint32(ActiveAnchors) {
		anchors[i] = Anchor{
			GenesisTxid: [32]byte{0xaa, byte(i)},
			GenesisVout: i,
		}
	}
	return anchors
}

func TestValidateHappyPathWithDefaultAnchorSet(t *testing.T) {
	b := &Configured{
		AccountIndex: 0,
		PublicKeys:   publicKeys(validXpubs()),
		Threshold:    2,
		Anchors:      defaultAnchorSet(),
	}
	if err := b.Validate(&chaincfg.MainNetParams); err != nil {
		t.Fatalf("Validate with default anchor set: %v", err)
	}
}

func TestValidateAnchorsRejectsEmpty(t *testing.T) {
	// Empty must be rejected — a wallet declares at least N=1 chain.
	err := ValidateAnchors(nil)
	if err == nil {
		t.Fatal("expected reject for empty anchor set")
	}
	if !strings.Contains(err.Error(), "MaxAnchors") {
		t.Errorf("error %q does not flag the N bound", err)
	}
}

func TestValidateRejectsEmptyAnchors(t *testing.T) {
	// Validate must reject a request missing Anchors: every wallet declares
	// its N anchor chains at registration, so a legitimate attestation cannot
	// omit them.
	b := &Configured{
		AccountIndex: 0,
		PublicKeys:   publicKeys(validXpubs()),
		Threshold:    2,
		// Anchors omitted on purpose
	}
	if err := b.Validate(&chaincfg.MainNetParams); err == nil {
		t.Fatal("Validate must reject a request with no Anchors")
	}
}

func TestValidateAnchorsAcceptsArbitraryN(t *testing.T) {
	// N is per-wallet in [1, MaxAnchors] (chosen at registration, grow-only
	// after). anchors[i] is chain i by position; no anchorIndex field.
	for _, n := range []int{1, 2, ActiveAnchors, MaxAnchors} {
		anchors := make([]Anchor, n)
		for i := range anchors {
			anchors[i] = Anchor{GenesisTxid: [32]byte{0xaa, byte(i)}, GenesisVout: uint32(i)}
		}
		if err := ValidateAnchors(anchors); err != nil {
			t.Errorf("N=%d should be valid, got %v", n, err)
		}
	}
}

func TestValidateAnchorsRejectsOverflow(t *testing.T) {
	anchors := make([]Anchor, MaxAnchors+1)
	for i := range anchors {
		anchors[i] = Anchor{GenesisTxid: [32]byte{0xaa}, GenesisVout: uint32(i)}
	}
	err := ValidateAnchors(anchors)
	if err == nil {
		t.Fatal("expected reject for > MaxAnchors elements")
	}
	if !strings.Contains(err.Error(), "MaxAnchors") {
		t.Errorf("error %q does not cite MaxAnchors", err)
	}
}

func TestValidateAnchorsRejectsDuplicateOutpoint(t *testing.T) {
	// Two positions backed by the same outpoint must be rejected: with
	// positional anchors that would mean two logical chains sharing one
	// physical UTXO. (The on-chain per-index scriptPubKey check would also
	// reject it, but the structural validator catches it earlier.)
	dup := Anchor{GenesisTxid: [32]byte{0xaa, 0x01}, GenesisVout: 7}
	anchors := []Anchor{
		{GenesisTxid: [32]byte{0xaa, 0x00}, GenesisVout: 0},
		dup,
		{GenesisTxid: [32]byte{0xaa, 0x02}, GenesisVout: 2},
		dup, // same outpoint as anchors[1]
	}
	err := ValidateAnchors(anchors)
	if err == nil {
		t.Fatal("expected reject for duplicate anchor outpoint")
	}
	if !strings.Contains(err.Error(), "distinct UTXO") {
		t.Errorf("error %q does not flag the distinctness rule", err)
	}
}

// genesisTxidDisplay is the mainnet genesis coinbase txid as bitcoind and
// block explorers print it.
const genesisTxidDisplay = "4a5e1e4baab89f3a32518a88c31bc87f618f76673e2cc77ab2127b7afdeda33b"

// genesisTxidInternal is the same txid in internal byte order, taken from
// hashing the serialized transaction rather than from reversing the string, so
// the tests below do not share their conversion with the code they check.
func genesisTxidInternal() [32]byte {
	return [32]byte(chaincfg.MainNetParams.GenesisBlock.Transactions[0].TxHash())
}

func TestAnchorOutpointIsDisplayOrder(t *testing.T) {
	a := Anchor{GenesisTxid: genesisTxidInternal(), GenesisVout: 3}
	if got, want := outpoint(a).String(), genesisTxidDisplay+":3"; got != want {
		t.Fatalf("outpoint(a).String() = %q, want %q", got, want)
	}

	// The mistake a caller makes by hex-decoding an RPC txid without reversing
	// it: the binding then names a transaction that does not exist, and must
	// neither equal nor render as the real one.
	var display [32]byte
	if _, err := hex.Decode(display[:], []byte(genesisTxidDisplay)); err != nil {
		t.Fatal(err)
	}
	wrong := Anchor{GenesisTxid: display, GenesisVout: 3}
	if wrong == a || outpoint(wrong).String() == outpoint(a).String() {
		t.Fatalf("a display-order Txid reads as the internal one: %s", outpoint(wrong))
	}
}

// TestAnchorErrorsNameDisplayTxid: GenesisTxid holds internal order, so printing its
// bytes as they lie would give a reader a txid no explorer or bitcoind knows.
// The anchor-set error must name the outpoint in display order.
func TestAnchorErrorsNameDisplayTxid(t *testing.T) {
	genesis := Anchor{GenesisTxid: genesisTxidInternal(), GenesisVout: 0}
	internalHex := hex.EncodeToString(genesis.GenesisTxid[:])

	check := func(t *testing.T, err error) {
		t.Helper()
		if err == nil {
			t.Fatal("expected a reject")
		}
		if !strings.Contains(err.Error(), genesisTxidDisplay+":0") {
			t.Errorf("error %q does not name the outpoint in display order", err)
		}
		if strings.Contains(err.Error(), internalHex) {
			t.Errorf("error %q names the txid in internal order", err)
		}
	}

	check(t, ValidateAnchors([]Anchor{genesis, genesis}))
}

func TestValidateAnchorsAcceptsFullCapacity(t *testing.T) {
	// Pin a happy-path with the cap exactly hit (N == MaxAnchors).
	anchors := make([]Anchor, MaxAnchors)
	for i := range anchors {
		anchors[i] = Anchor{GenesisTxid: [32]byte{byte(i)}, GenesisVout: uint32(i)}
	}
	if err := ValidateAnchors(anchors); err != nil {
		t.Fatalf("expected accept for N=MaxAnchors, got %v", err)
	}
}

// Note: the attestation carries no changeAddress and Validate does not
// validate one; the change destination is derived off-chain, so there is no
// change-address case here.
