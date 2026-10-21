package account

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
)

// A wallet's published key has two forms, and they must not be confused.
//
//   - The SERIALIZED form is the 78-byte BIP-32 serialization of an extended
//     public key: version(4) ‖ depth(1) ‖ parent fingerprint(4) ‖ child
//     number(4) ‖ chain code(32) ‖ compressed point(33) — the bytes inside the
//     Base58Check string, without the checksum. It is the form on chain and
//     in every hash preimage: what the registries store (addKey,
//     getWalletPublicKeys, getAccountPublicKeys), what the
//     BtcAccountConfigured request carries (Configured.PublicKeys) and what an
//     envelope commits to (csp.Envelope.PublicKeys). Comparisons between them
//     are byte for byte, and every function of this package takes it.
//   - The TEXT form is the Base58Check string a person or a configuration file
//     reads ("xpub…", "tpub…"). It is converted at the edge: from text with
//     SerializedXpubFromText, to text with SerializedXpubToText.

// SerializedXpubLen is the length of the BIP-32 serialization of an extended
// key, the form the chain carries.
const SerializedXpubLen = 78

// Offsets into the serialization.
const (
	serializedDepthOffset     = 4
	serializedParentFPOffset  = 5
	serializedChildOffset     = 9
	serializedChainCodeOffset = 13
	serializedKeyOffset       = 45
)

// ParseSerializedXpub parses the 78-byte BIP-32 serialization of an extended
// PUBLIC key. It checks the length, the public-key marker (0x02 or 0x03; a
// private key's 0x00 is refused) and that the point is on the curve — as the
// contract's Bip32ExtendedPublicKey.parse and its curve check do — and
// nothing else: which version, depth and child number a key must carry is
// policy (ValidateSigners). Base58Check text is refused by the length.
func ParseSerializedXpub(serialized []byte) (*hdkeychain.ExtendedKey, error) {
	if len(serialized) != SerializedXpubLen {
		return nil, fmt.Errorf("%d bytes, want the %d-byte BIP-32 serialization", len(serialized), SerializedXpubLen)
	}
	keyData := serialized[serializedKeyOffset:]
	switch keyData[0] {
	case 0x02, 0x03:
	case 0x00:
		return nil, errors.New("a private extended key; only public keys are published")
	default:
		return nil, fmt.Errorf("key marker %#02x is not a compressed public key", keyData[0])
	}
	if _, err := btcec.ParsePubKey(keyData); err != nil {
		return nil, fmt.Errorf("the point is not on the curve: %w", err)
	}
	// Every slice is copied: NewExtendedKey keeps what it is given, and the
	// caller's buffer is the caller's.
	clone := func(b []byte) []byte { return append([]byte(nil), b...) }
	return hdkeychain.NewExtendedKey(
		clone(serialized[:serializedDepthOffset]),
		clone(keyData),
		clone(serialized[serializedChainCodeOffset:serializedKeyOffset]),
		clone(serialized[serializedParentFPOffset:serializedChildOffset]),
		serialized[serializedDepthOffset],
		binary.BigEndian.Uint32(serialized[serializedChildOffset:serializedChainCodeOffset]),
		false,
	), nil
}

// HasPublicVersion reports whether key carries params' extended PUBLIC key
// version bytes: xpub on mainnet, tpub on the test networks. Unlike
// hdkeychain's IsForNet it refuses the private ones (xprv, tprv), which
// ParseSerializedXpub accepts on public key data, so a published key has one
// spelling, as the registry requires.
func HasPublicVersion(key *hdkeychain.ExtendedKey, params *chaincfg.Params) bool {
	return bytes.Equal(key.Version(), params.HDPublicKeyID[:])
}

// SerializeXpub returns the 78-byte BIP-32 serialization of an extended public
// key. A private key is refused: its serialization would put a secret where
// the chain publishes it.
func SerializeXpub(key *hdkeychain.ExtendedKey) ([]byte, error) {
	if key == nil {
		return nil, errors.New("no key")
	}
	if key.IsPrivate() {
		return nil, errors.New("a private extended key; only public keys are published")
	}
	pub, err := key.ECPubKey()
	if err != nil {
		return nil, fmt.Errorf("reading the public key: %w", err)
	}
	out := make([]byte, 0, SerializedXpubLen)
	out = append(out, key.Version()...)
	out = append(out, key.Depth())
	out = binary.BigEndian.AppendUint32(out, key.ParentFingerprint())
	out = binary.BigEndian.AppendUint32(out, key.ChildIndex())
	out = append(out, key.ChainCode()...)
	out = append(out, pub.SerializeCompressed()...)
	if len(out) != SerializedXpubLen {
		return nil, fmt.Errorf("serialized to %d bytes, want %d", len(out), SerializedXpubLen)
	}
	return out, nil
}

// SerializedXpubFromText converts a Base58Check extended public key ("xpub…",
// "tpub…") to the serialized form the chain carries. The checksum is checked
// and dropped; a private key is refused.
func SerializedXpubFromText(text string) ([]byte, error) {
	key, err := hdkeychain.NewKeyFromString(text)
	if err != nil {
		return nil, fmt.Errorf("parsing a Base58Check extended key: %w", err)
	}
	return SerializeXpub(key)
}

// SerializedXpubToText converts the serialized form to its Base58Check text.
// The serialization is parsed first (ParseSerializedXpub), so text comes only
// from a well-formed public key.
func SerializedXpubToText(serialized []byte) (string, error) {
	key, err := ParseSerializedXpub(serialized)
	if err != nil {
		return "", err
	}
	return key.String(), nil
}
