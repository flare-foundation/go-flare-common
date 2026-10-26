package account

import (
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
)

// WalletKeyDepth is the BIP-32 depth of a published wallet-level key
// m/87'/coin'. Only at this depth is a key's child number its coin type.
const WalletKeyDepth = 2

// WalletKeysCoinType returns the SLIP-44 coin type a wallet's published keys
// agree on.
//
// A key at m/87'/coin' names its coin in its own child number, which the
// signer's BIP-32 library wrote when it generated the key. Every key must be
// the 78-byte serialization of a public extended key (ParseSerializedXpub;
// Base58Check text is refused), at WalletKeyDepth, naming the same hardened
// coin with the version bytes of that coin — xpub for 0, tpub for 1. Any other
// coin is refused until something supports it.
//
// The child number is a label, not a proof: it does not enter child
// derivation, so a key with a rewritten one still derives. It is trustworthy
// only where the keys are the registry's — what the signers themselves
// published — which is why ValidateSigners still checks them against the
// network the caller expects.
func WalletKeysCoinType(keys [][]byte) (uint32, error) {
	if len(keys) == 0 {
		return 0, errors.New("no keys, so no coin type")
	}
	var coin uint32
	for i, k := range keys {
		c, err := walletKeyCoinType(k)
		if err != nil {
			return 0, fmt.Errorf("reading the coin of key %d: %w", i, err)
		}
		if i == 0 {
			coin = c
			continue
		}
		if c != coin {
			return 0, fmt.Errorf("the keys disagree on the coin: key 0 is m/87'/%d', key %d is m/87'/%d'", coin, i, c)
		}
	}
	return coin, nil
}

// walletKeyCoinType reads the coin a wallet-level key names, and requires the
// key's version bytes to be that coin's public ones.
func walletKeyCoinType(serialized []byte) (uint32, error) {
	key, err := ParseSerializedXpub(serialized)
	if err != nil {
		return 0, fmt.Errorf("parsing: %w", err)
	}
	if d := key.Depth(); d != WalletKeyDepth {
		return 0, fmt.Errorf("at depth %d, want %d (m/87'/coin')", d, WalletKeyDepth)
	}
	child := key.ChildIndex()
	if child < hdkeychain.HardenedKeyStart {
		return 0, fmt.Errorf("child number %d is not hardened; the wallet level is m/87'/coin'", child)
	}
	coin := child - hdkeychain.HardenedKeyStart
	params, err := KeyParamsForCoinType(coin)
	if err != nil {
		return 0, fmt.Errorf("coin type %d (child number %#x) is not supported", coin, child)
	}
	if !HasPublicVersion(key, params) {
		return 0, fmt.Errorf("version bytes do not match coin type %d", coin)
	}
	return coin, nil
}

// ValidateSigners checks a wallet's signer set as the chain carries it: its
// published wallet-level keys, each the 78-byte BIP-32 serialization
// (ParseSerializedXpub), and its threshold k.
//
//   - 1 ≤ k ≤ n ≤ 20, the OP_CHECKMULTISIG limit, so int(threshold) is safe
//     after it.
//   - Every key is an extended PUBLIC key with params' public version bytes
//     (HasPublicVersion), on the curve, at the wallet level m/87'/coin'
//     (BIP-32 depth 2) under params' coin type.
//     The account level is a non-hardened child at the account index
//     (DeriveAccountXpubs).
//   - No two keys are the same signer.
//
// A signer is its public key up to sign — its X coordinate — and not the whole
// serialization. A k-of-n is genuine only if its n signers are n key holders,
// and two keys sharing an X coordinate are one holder whatever else differs.
// With one public key under another chain code, whoever holds the private key
// derives the children of both, since the chain code is public. P and -P
// differ only in the parity byte, and their private keys are d and -d, so
// whoever holds one holds the other. Comparing the whole serialization would
// let one party fill two slots, and the leaf checks in DeriveScript and
// pkg/btc/escrow catch neither, because both pairs derive different children.
// One holder behind two unrelated keys is invisible to any comparison; that is
// the registry's to prevent.
func ValidateSigners(keys [][]byte, threshold uint64, params *chaincfg.Params) error {
	if params == nil {
		return errors.New("params required for xpub network validation")
	}
	n := len(keys)
	if n == 0 {
		return errors.New("no keys")
	}
	if n > txscript.MaxPubKeysPerMultiSig {
		return fmt.Errorf("%d keys exceed the OP_CHECKMULTISIG limit of %d", n, txscript.MaxPubKeysPerMultiSig)
	}
	if threshold < 1 || threshold > uint64(n) {
		return fmt.Errorf("threshold %d is not a k of %d", threshold, n)
	}
	coin, err := CoinTypeFor(params)
	if err != nil {
		return err
	}
	seen := make(map[string]int, n)
	for i, serialized := range keys {
		key, err := ParseSerializedXpub(serialized)
		if err != nil {
			return fmt.Errorf("parsing key %d as a serialized extended key: %w", i, err)
		}
		if !HasPublicVersion(key, params) {
			return fmt.Errorf("key %d version bytes do not match network %q", i, params.Name)
		}
		if err := requireWalletLevel(key, coin, params); err != nil {
			return fmt.Errorf("key %d is %w", i, err)
		}
		pub, err := key.ECPubKey()
		if err != nil {
			return fmt.Errorf("reading the public key of key %d: %w", i, err)
		}
		x := string(pub.SerializeCompressed()[1:])
		if j, dup := seen[x]; dup {
			return fmt.Errorf("key %d duplicates key %d; every signer must be a distinct key", i, j)
		}
		seen[x] = i
	}
	return nil
}
