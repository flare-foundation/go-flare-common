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

// testMainnetXpub is a mainnet wallet-level xpub (m/87'/0', BIP-32 depth 2) derived from the
// seed 0x2a repeated 32 times.
const testMainnetXpub = "xpub6AA1xY86BDWPPrATRwypWcB7Z5Kxu2fhAdTLDTUXKbL7mMQ9NJXwnvsitFKg3bCMBComzwbdo3Je1zwAY1GMgfrXbtC2gPknszPQETGv2d1"

// validXpubs returns three distinct mainnet wallet-level xpubs (seeds 1..3 at m/87'/0') that
// Validate accepts as a 2-of-3.
func validXpubs() []string {
	return []string{
		"xpub6BT5TaYRGEymDz7PN6eEwJHaZuR3cDbLaLZGAaGn42YLo5rhz76cUcTnJ9zexAewNRCgCG8bV8PmCzveQCnQGfn7sFyWt2P5WnzSo4S7RRa",
		"xpub6AizowepZHn9HVBcyFtePudx2ufnhKNNjQCZLnwuzjBrhXnmwKk7b2SAhcXw1ddfgrme9FyBZUspiMRJmX5bGxQLgoGpLtSTUoeyKY6xTCP",
		"xpub6BbwkRCpSqWb354VTWBzLUEdErvYucHhdDMJ7irvkiXCzR3EJTUH81aKn3JvU9f9ryFCS8JWQr9NNfSF8oB9JyYPB3ERx6DXjfujuUeWLib",
	}
}

// publicKeys returns the 78-byte serialization of each xpub, as the request carries them. A string
// that does not decode to a serialization is returned as its own bytes, so a malformed key still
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

// solidityReservedTagsCount is MintingTagManager._reservedTagsCount in flare-smart-contracts-v2,
// and verifierAnchorCountCap is the FDC verifier's bound `1 <= anchors.length <= 32`. The layout
// constants must agree with them, and no request field carries the layout, so
// TestReservedLayoutInvariants compares them here.
const (
	solidityReservedTagsCount = 256
	verifierAnchorCountCap    = 32
)

// TestReservedLayoutInvariants checks that MaxReservedAddresses and MaxAnchors equal their contract
// counterparts, that the anchor, protocol-reserved and user-deposit bands are ordered and
// non-empty, and that ActiveAnchors is in [1, MaxAnchors].
func TestReservedLayoutInvariants(t *testing.T) {
	if MaxReservedAddresses != solidityReservedTagsCount {
		t.Errorf("MaxReservedAddresses = %d, but MintingTagManager._reservedTagsCount is %d; "+
			"user deposits start at index MaxReservedAddresses, so these MUST agree",
			MaxReservedAddresses, solidityReservedTagsCount)
	}
	if MaxAnchors != verifierAnchorCountCap {
		t.Errorf("MaxAnchors = %d, but the FDC verifier / WalletPayments anchors.length cap is %d; "+
			"these MUST agree", MaxAnchors, verifierAnchorCountCap)
	}

	// Bands: anchors [0, MaxAnchors), protocol-reserved [MaxAnchors, MaxReservedAddresses),
	// user deposits [MaxReservedAddresses, ...).
	if 0 >= MaxAnchors || MaxAnchors >= MaxReservedAddresses {
		t.Fatalf("reserved bands out of order: MaxAnchors=%d MaxReservedAddresses=%d "+
			"(want 0 < MaxAnchors < MaxReservedAddresses)", MaxAnchors, MaxReservedAddresses)
	}

	if FirstProtocolReservedIndex != MaxAnchors {
		t.Errorf("FirstProtocolReservedIndex = %d, want MaxAnchors = %d",
			FirstProtocolReservedIndex, MaxAnchors)
	}
	if FirstProtocolReservedIndex >= MaxReservedAddresses {
		t.Errorf("FirstProtocolReservedIndex = %d must be < MaxReservedAddresses = %d "+
			"(protocol-reserved band would be empty)", FirstProtocolReservedIndex, MaxReservedAddresses)
	}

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

// TestValidateHappyPathHigherAccountIndex checks that Validate accepts a non-zero AccountIndex.
func TestValidateHappyPathHigherAccountIndex(t *testing.T) {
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

// xpubAtDepth returns the xpub at the path of the given hardened levels below the master key of
// the seed 0x2a repeated 32 times, so its BIP-32 depth is len(hardened).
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

// generateTestParentXpubs returns the Base58Check text of n wallet-level xpubs (m/87'/coin',
// BIP-32 depth 2) for params' coin type, from the seeds 1..n: the keys of generateTestParents.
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
		for _, h := range []uint32{87, coin} { // m/87'/coin'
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

// TestValidateRejectsAnotherCoin checks that Validate on regtest refuses a key at m/87'/0' under
// tpub version bytes: its depth and version bytes match, but its child number names coin 0.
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

// TestValidateSignersRejectsNonParentLevelDepth checks that ValidateSigners refuses a depth-3 key,
// naming both depths in the error, and accepts wallet-level (depth 2) keys.
func TestValidateSignersRejectsNonParentLevelDepth(t *testing.T) {
	params := &chaincfg.MainNetParams

	// m/87'/0'/0', depth 3. A single key with threshold 1, so only the depth check can refuse it.
	deep := xpubAtDepth(t, params, 87, 0, 0)
	err := ValidateSigners(publicKeys([]string{deep}), 1, params)
	if err == nil {
		t.Fatal("expected rejection of a depth-3 xpub, got nil")
	}
	if !strings.Contains(err.Error(), "depth 3") || !strings.Contains(err.Error(), "depth 2") {
		t.Errorf("error %q should name the actual depth (3) and the expected wallet-level depth (2)", err)
	}

	good := validXpubs()
	if err := ValidateSigners(publicKeys(good[:2]), 2, params); err != nil {
		t.Fatalf("wallet-level (depth-2) parent xpubs should validate: %v", err)
	}
}

// TestValidateRejectsKeysThreshold checks that Validate refuses no keys, more than 20 keys, a
// threshold outside [1, n], a malformed key, Base58Check text in place of the serialization, a
// repeated signer, a key of another network and a public key under private version bytes.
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
		{"network mismatch", good, nil, 2, &chaincfg.TestNet3Params, "do not match network"},
		// btcd's IsForNet accepts the private version bytes; Validate does not.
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

// respell returns the text of an xpub with keyOf's public key and rest's other fields, after edit,
// if not nil, has modified the compressed key, chain code, parent fingerprint and child number.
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

// TestValidateSignerIsThePublicKey checks that a key with good[0]'s X coordinate under another
// chain code, parent fingerprint or parity byte is accepted in good[0]'s place and refused beside
// it, and that two keys differing only in the X coordinate are accepted. The child number is not
// varied, since Validate requires it to be the network's coin (TestValidateRejectsAnotherCoin).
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

	// A key equal to good[0] in every field but the X coordinate is another signer.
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

// TestValidateRoundTripsToTheKeySet checks that wallet-level keys and a threshold Validate accepts
// also derive an account script through the key set.
func TestValidateRoundTripsToTheKeySet(t *testing.T) {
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
	wallet, err := NewWalletKeySet(b.PublicKeys, b.Threshold, params)
	if err != nil {
		t.Fatalf("NewWalletKeySet: %v", err)
	}
	acct, err := wallet.AccountKeySet(accountIndex)
	if err != nil {
		t.Fatalf("Account: %v", err)
	}
	if _, _, err := acct.Script(External, 0); err != nil {
		t.Fatalf("Script: %v", err)
	}
}

// TestValidateRejectsAccountIndexInHardenedRange checks that Validate refuses AccountIndex 2^31,
// the first BIP-32 hardened index.
func TestValidateRejectsAccountIndexInHardenedRange(t *testing.T) {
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

// defaultAnchorSet returns a valid set of ActiveAnchors anchors with distinct outpoints.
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

// TestValidateAnchorsRejectsEmpty checks that ValidateAnchors refuses an empty set and names the
// MaxAnchors bound.
func TestValidateAnchorsRejectsEmpty(t *testing.T) {
	err := ValidateAnchors(nil)
	if err == nil {
		t.Fatal("expected reject for empty anchor set")
	}
	if !strings.Contains(err.Error(), "MaxAnchors") {
		t.Errorf("error %q does not flag the N bound", err)
	}
}

// TestValidateRejectsEmptyAnchors checks that Validate refuses a request without Anchors.
func TestValidateRejectsEmptyAnchors(t *testing.T) {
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

// TestValidateAnchorsAcceptsArbitraryN checks that ValidateAnchors accepts sets of 1, 2,
// ActiveAnchors and MaxAnchors anchors.
func TestValidateAnchorsAcceptsArbitraryN(t *testing.T) {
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

// TestValidateAnchorsRejectsDuplicateOutpoint checks that ValidateAnchors refuses two positions
// with the same outpoint.
func TestValidateAnchorsRejectsDuplicateOutpoint(t *testing.T) {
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

// genesisTxidInternal returns the same txid in internal byte order, computed by hashing the
// genesis transaction so the tests do not reuse the byte reversal of the code they check.
func genesisTxidInternal() [32]byte {
	return [32]byte(chaincfg.MainNetParams.GenesisBlock.Transactions[0].TxHash())
}

// TestAnchorOutpointIsDisplayOrder checks that an anchor's outpoint prints its txid in display
// order, and that a txid hex-decoded from display order without reversal neither equals nor prints
// as the real one.
func TestAnchorOutpointIsDisplayOrder(t *testing.T) {
	a := Anchor{GenesisTxid: genesisTxidInternal(), GenesisVout: 3}
	if got, want := outpoint(a).String(), genesisTxidDisplay+":3"; got != want {
		t.Fatalf("outpoint(a).String() = %q, want %q", got, want)
	}

	var display [32]byte
	if _, err := hex.Decode(display[:], []byte(genesisTxidDisplay)); err != nil {
		t.Fatal(err)
	}
	wrong := Anchor{GenesisTxid: display, GenesisVout: 3}
	if wrong == a || outpoint(wrong).String() == outpoint(a).String() {
		t.Fatalf("a display-order Txid reads as the internal one: %s", outpoint(wrong))
	}
}

// TestAnchorErrorsNameDisplayTxid checks that the duplicate-outpoint error of ValidateAnchors names
// the outpoint with its txid in display order, not internal order.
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

// TestValidateAnchorsAcceptsFullCapacity checks that ValidateAnchors accepts exactly MaxAnchors
// anchors.
func TestValidateAnchorsAcceptsFullCapacity(t *testing.T) {
	anchors := make([]Anchor, MaxAnchors)
	for i := range anchors {
		anchors[i] = Anchor{GenesisTxid: [32]byte{byte(i)}, GenesisVout: uint32(i)}
	}
	if err := ValidateAnchors(anchors); err != nil {
		t.Fatalf("expected accept for N=MaxAnchors, got %v", err)
	}
}
