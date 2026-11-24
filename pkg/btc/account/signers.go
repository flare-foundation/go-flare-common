package account

import (
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
)

// Purpose is the BIP-87 purpose index.
const Purpose = 87

// WalletKeyDepth is the BIP-32 depth of a wallet-level key m/87'/coin'.
const WalletKeyDepth = 2

// WalletKeysCoinType returns the coin type the wallet-level keys name in their child numbers. The
// keys must agree on one supported coin and carry its public version bytes.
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

// walletKeyCoinType returns the coin type a wallet-level key names.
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

// ValidateSigners checks a signer set: 1 ≤ threshold ≤ n ≤ 20, every key a wallet-level extended
// public key of params' network, and no two keys with the same X coordinate.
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
