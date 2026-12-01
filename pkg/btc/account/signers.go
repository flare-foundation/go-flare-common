package account

import (
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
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
// public key of params' network, and no two keys with the same X coordinate. It is
// NewWalletKeySet's validation, reported without keeping the set.
func ValidateSigners(keys [][]byte, threshold uint64, params *chaincfg.Params) error {
	_, err := NewWalletKeySet(keys, threshold, params)
	return err
}
