package account

import (
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
)

// Purpose is the BIP-87 purpose index, the first, hardened level of a wallet-level key m/87'/coin'.
const Purpose = 87

// WalletKeyDepth is the BIP-32 depth of a published wallet-level key
// m/87'/coin'. Only at this depth is a key's child number its coin type.
const WalletKeyDepth = 2

// WalletKeysCoinType returns the SLIP-44 coin type that a wallet's published keys name in their
// child numbers. Every key must be a serialized extended public key (ParseSerializedXpub) at
// WalletKeyDepth, all keys must name the same hardened coin, and each must carry that coin's public
// version bytes (xpub for 0, tpub for 1). Other coin types are refused.
//
// The child number does not enter child derivation, so the result is only as trustworthy as the
// source of the keys; ValidateSigners checks keys against an expected network.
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

// ValidateSigners checks a wallet's signer set: its published wallet-level keys, each the 78-byte
// BIP-32 serialization (ParseSerializedXpub), and its threshold k.
//
//   - 1 ≤ k ≤ n ≤ 20, the OP_CHECKMULTISIG limit, so int(threshold) is safe after it.
//   - Every key is an extended public key with params' public version bytes (HasPublicVersion), on
//     the curve, at the wallet level m/87'/coin' (BIP-32 depth 2) under params' coin type.
//   - No two keys are the same signer. Two keys with the same X coordinate are the same signer,
//     whatever their parity byte, chain code or other fields.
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
