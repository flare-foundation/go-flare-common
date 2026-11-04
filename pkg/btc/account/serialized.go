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

// A published key has a serialized form and a text form. The serialized form, the 78-byte BIP-32
// serialization, is what the registries store, Configured.PublicKeys and csp.Envelope.PublicKeys
// carry, and every function of this package takes. The text form is its Base58Check string
// ("xpub…", "tpub…") for people and configuration files. SerializedXpubFromText and
// SerializedXpubToText convert between them.

// SerializedXpubLen is the length of the BIP-32 serialization of an extended key: version(4) ‖
// depth(1) ‖ parent fingerprint(4) ‖ child number(4) ‖ chain code(32) ‖ key(33), the Base58Check
// payload without its checksum.
const SerializedXpubLen = 78

// Offsets into the serialization.
const (
	serializedDepthOffset     = 4
	serializedParentFPOffset  = 5
	serializedChildOffset     = 9
	serializedChainCodeOffset = 13
	serializedKeyOffset       = 45
)

// ParseSerializedXpub parses the 78-byte BIP-32 serialization of an extended public key. Like the
// contract's Bip32ExtendedPublicKey.parse and its curve check, it checks only the length, the key
// marker (0x02 or 0x03; a private key's 0x00 is refused) and that the point is on the curve;
// ValidateSigners checks the version, depth and child number. Base58Check text fails the length
// check. The returned key does not share memory with serialized.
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
	// NewExtendedKey keeps the slices it is given, so they are copied.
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

// HasPublicVersion reports whether key carries params' public extended-key version bytes: xpub on
// mainnet, tpub on the test networks. Unlike hdkeychain's IsForNet it is false for the private
// version bytes (xprv, tprv), which ParseSerializedXpub accepts on public key data.
func HasPublicVersion(key *hdkeychain.ExtendedKey, params *chaincfg.Params) bool {
	return bytes.Equal(key.Version(), params.HDPublicKeyID[:])
}

// SerializeXpub returns the 78-byte BIP-32 serialization of an extended public key. It returns an
// error for a nil or private key.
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

// SerializedXpubFromText converts a Base58Check extended public key ("xpub…", "tpub…") to its
// 78-byte serialization. The checksum is checked and dropped; a private key is refused.
func SerializedXpubFromText(text string) ([]byte, error) {
	key, err := hdkeychain.NewKeyFromString(text)
	if err != nil {
		return nil, fmt.Errorf("parsing a Base58Check extended key: %w", err)
	}
	return SerializeXpub(key)
}

// SerializedXpubToText converts a 78-byte serialization to its Base58Check text. The
// serialization must pass ParseSerializedXpub.
func SerializedXpubToText(serialized []byte) (string, error) {
	key, err := ParseSerializedXpub(serialized)
	if err != nil {
		return "", err
	}
	return key.String(), nil
}
