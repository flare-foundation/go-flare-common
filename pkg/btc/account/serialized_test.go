package account

import (
	"bytes"
	"encoding/hex"
	"slices"
	"strings"
	"testing"

	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
)

// BIP-32 test vector 1, chain m: the public key's text and its serialization,
// as BIP-32 lists them.
const (
	bip32Vector1Text       = "xpub661MyMwAqRbcFtXgS5sYJABqqG9YLmC4Q1Rdap9gSE8NqtwybGhePY2gZ29ESFjqJoCu1Rupje8YtGqsefD265TMg7usUDFdp6W1EGMcet8"
	bip32Vector1Serialized = "0488b21e000000000000000000873dff81c02f525623fd1fe5167eac3a55a049de3d314bb42ee227ffed37d5080339a36013301597daef41fbe593a02cc513d0b55527ec2df1050e2e8ff49c85c2"
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSerializedXpubIsTheBIP32Serialization(t *testing.T) {
	want := mustHex(t, bip32Vector1Serialized)
	got, err := SerializedXpubFromText(bip32Vector1Text)
	if err != nil {
		t.Fatalf("SerializedXpubFromText: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("SerializedXpubFromText = %x, want %x", got, want)
	}
	text, err := SerializedXpubToText(want)
	if err != nil {
		t.Fatalf("SerializedXpubToText: %v", err)
	}
	if text != bip32Vector1Text {
		t.Fatalf("SerializedXpubToText = %s, want %s", text, bip32Vector1Text)
	}
	key, err := ParseSerializedXpub(want)
	if err != nil {
		t.Fatalf("ParseSerializedXpub: %v", err)
	}
	again, err := SerializeXpub(key)
	if err != nil {
		t.Fatalf("SerializeXpub: %v", err)
	}
	if !bytes.Equal(again, want) {
		t.Fatalf("SerializeXpub(ParseSerializedXpub(b)) = %x, want %x", again, want)
	}
}

// TestSerializedXpubsRoundTrip checks that validXpubs' keys convert from text to serialization and
// back unchanged, that the serializations pass ValidateSigners, and that a key parsed from the
// serialization derives the same child as one parsed from the text.
func TestSerializedXpubsRoundTrip(t *testing.T) {
	texts := validXpubs()
	serialized := make([][]byte, len(texts))
	for i, text := range texts {
		s, err := SerializedXpubFromText(text)
		if err != nil {
			t.Fatalf("SerializedXpubFromText(key %d): %v", i, err)
		}
		if len(s) != SerializedXpubLen {
			t.Fatalf("key %d is %d bytes", i, len(s))
		}
		back, err := SerializedXpubToText(s)
		if err != nil {
			t.Fatalf("SerializedXpubToText(key %d): %v", i, err)
		}
		if back != text {
			t.Fatalf("key %d round trip = %s, want %s", i, back, text)
		}
		serialized[i] = s
	}
	if err := ValidateSigners(serialized, 2, &chaincfg.MainNetParams); err != nil {
		t.Fatalf("ValidateSigners: %v", err)
	}
	fromText, _ := hdkeychain.NewKeyFromString(texts[0])
	fromRaw, _ := ParseSerializedXpub(serialized[0])
	a, _ := fromText.Derive(7)
	b, _ := fromRaw.Derive(7)
	if a.String() != b.String() {
		t.Fatal("the parsed serialization derives another child")
	}
}

// TestParseSerializedXpubCopies checks that the parsed key does not share the caller's buffer.
func TestParseSerializedXpubCopies(t *testing.T) {
	b := mustHex(t, bip32Vector1Serialized)
	key, err := ParseSerializedXpub(b)
	if err != nil {
		t.Fatal(err)
	}
	for i := range b {
		b[i] = 0
	}
	if key.String() != bip32Vector1Text {
		t.Fatal("the key changed with the caller's buffer")
	}
}

// TestParseSerializedXpubRefusals checks that ParseSerializedXpub and SerializedXpubToText refuse
// what the contract refuses as a key: any length but 78, a private key marker, a marker that is not
// a compressed point, and a point off the curve.
func TestParseSerializedXpubRefusals(t *testing.T) {
	good := mustHex(t, bip32Vector1Serialized)
	with := func(off int, b ...byte) []byte {
		out := slices.Clone(good)
		copy(out[off:], b)
		return out
	}
	cases := map[string]struct {
		in   []byte
		want string
	}{
		"empty":               {nil, "0 bytes"},
		"one byte short":      {good[:77], "77 bytes"},
		"one byte long":       {append(slices.Clone(good), 0), "79 bytes"},
		"with its checksum":   {append(slices.Clone(good), 1, 2, 3, 4), "82 bytes"},
		"Base58Check text":    {[]byte(bip32Vector1Text), "111 bytes"},
		"a bare point":        {good[45:], "33 bytes"},
		"private key marker":  {with(45, 0x00), "a private extended key"},
		"uncompressed marker": {with(45, 0x04), "not a compressed public key"},
		"x above the field":   {with(46, bytes.Repeat([]byte{0xff}, 32)...), "not on the curve"},
	}
	for name, c := range cases {
		_, err := ParseSerializedXpub(c.in)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
		if _, err := SerializedXpubToText(c.in); err == nil {
			t.Errorf("%s: SerializedXpubToText accepted it", name)
		}
	}
}

// TestPrivateKeysAreNotSerialized checks that SerializeXpub and SerializedXpubFromText refuse a
// private key, and that they refuse a nil key and malformed text respectively.
func TestPrivateKeysAreNotSerialized(t *testing.T) {
	master, err := hdkeychain.NewMaster(bytes.Repeat([]byte{1}, 32), &chaincfg.MainNetParams)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SerializeXpub(master); err == nil || !strings.Contains(err.Error(), "private") {
		t.Fatalf("SerializeXpub(private) err = %v", err)
	}
	if _, err := SerializedXpubFromText(master.String()); err == nil || !strings.Contains(err.Error(), "private") {
		t.Fatalf("SerializedXpubFromText(xprv) err = %v", err)
	}
	if _, err := SerializeXpub(nil); err == nil {
		t.Fatal("SerializeXpub(nil) accepted")
	}
	if _, err := SerializedXpubFromText("not-an-xpub"); err == nil {
		t.Fatal("SerializedXpubFromText accepted garbage")
	}
}
