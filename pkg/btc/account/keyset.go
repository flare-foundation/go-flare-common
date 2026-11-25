package account

import (
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"

	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// WalletKeySet is a validated signer set: the wallet-level keys m/87'/coin' as the registry
// publishes them, parsed once. NewWalletKeySet is where a signer set is validated; everything
// derived from the set — account keys, leaf keys, scripts — starts from the parsed keys without
// another parse. The set is immutable and safe for concurrent use.
type WalletKeySet struct {
	keys      []*hdkeychain.ExtendedKey // wallet level, in registry order
	threshold int
	params    *chaincfg.Params
}

// NewWalletKeySet parses and validates a signer set as the chain carries it: 1 ≤ threshold ≤ n ≤
// 20, every key the 78-byte serialization of a wallet-level extended public key of params'
// network, and no two keys with the same X coordinate. It is the signer-set validation;
// ValidateSigners reports its error and keeps no set.
func NewWalletKeySet(keys [][]byte, threshold uint64, params *chaincfg.Params) (*WalletKeySet, error) {
	if params == nil {
		return nil, errors.New("params required for xpub network validation")
	}
	n := len(keys)
	if n == 0 {
		return nil, errors.New("no keys")
	}
	if n > txscript.MaxPubKeysPerMultiSig {
		return nil, fmt.Errorf("%d keys exceed the OP_CHECKMULTISIG limit of %d", n, txscript.MaxPubKeysPerMultiSig)
	}
	if threshold < 1 || threshold > uint64(n) {
		return nil, fmt.Errorf("threshold %d is not a k of %d", threshold, n)
	}
	coin, err := CoinTypeFor(params)
	if err != nil {
		return nil, err
	}
	parsed := make([]*hdkeychain.ExtendedKey, n)
	seen := make(map[string]int, n)
	for i, serialized := range keys {
		key, err := ParseSerializedXpub(serialized)
		if err != nil {
			return nil, fmt.Errorf("parsing key %d as a serialized extended key: %w", i, err)
		}
		if !HasPublicVersion(key, params) {
			return nil, fmt.Errorf("key %d version bytes do not match network %q", i, params.Name)
		}
		if err := requireWalletLevel(key, coin, params); err != nil {
			return nil, fmt.Errorf("key %d is %w", i, err)
		}
		pub, err := key.ECPubKey()
		if err != nil {
			return nil, fmt.Errorf("reading the public key of key %d: %w", i, err)
		}
		x := string(pub.SerializeCompressed()[1:])
		if j, dup := seen[x]; dup {
			return nil, fmt.Errorf("key %d duplicates key %d; every signer must be a distinct key", i, j)
		}
		seen[x] = i
		parsed[i] = key
	}
	return &WalletKeySet{keys: parsed, threshold: int(threshold), params: params}, nil
}

// Threshold is k in the set's k-of-n.
func (w *WalletKeySet) Threshold() int { return w.threshold }

// Account derives the set at the NON-HARDENED accountIndex: the account-level keys
// m/87'/coin'/accountIndex every script of the account is derived from, each wallet key derived
// once. accountIndex must be below 2^31.
func (w *WalletKeySet) Account(accountIndex uint32) (*AccountKeySet, error) {
	if accountIndex >= hdkeychain.HardenedKeyStart {
		return nil, fmt.Errorf("accountIndex %d is in the BIP-32 hardened range (must be < 2^31 for non-hardened account derivation)", accountIndex)
	}
	keys := make([]*hdkeychain.ExtendedKey, len(w.keys))
	for i, parent := range w.keys {
		acct, err := parent.Derive(accountIndex)
		if err != nil {
			return nil, fmt.Errorf("deriving account %d of parent xpub[%d]: %w", accountIndex, i, err)
		}
		keys[i] = acct
	}
	return &AccountKeySet{keys: keys, threshold: w.threshold, params: w.params}, nil
}

// AccountKeySet is a validated signer set at the account level, parsed and derived once. It is
// immutable and safe for concurrent use.
type AccountKeySet struct {
	keys      []*hdkeychain.ExtendedKey // account level, in registry order
	threshold int
	params    *chaincfg.Params
}

// Keys returns the signers' compressed public keys at the given chain and leaf index, in BIP-67
// order, as DeriveKeys returns them.
func (a *AccountKeySet) Keys(chain Chain, leafIndex uint32) ([][]byte, error) {
	if chain > Internal {
		return nil, fmt.Errorf("chain %d is not the external (0) or internal (1) chain", chain)
	}
	return leafKeys(a.keys, chain, leafIndex)
}

// Script returns the k-of-n multisig witness script at the given chain and leaf index and the keys
// it lists, in script order, as DeriveScript returns them with the set's threshold.
func (a *AccountKeySet) Script(chain Chain, leafIndex uint32) ([]byte, [][]byte, error) {
	pubKeys, err := a.Keys(chain, leafIndex)
	if err != nil {
		return nil, nil, err
	}
	witnessScript, err := utils.AddMultisig(txscript.NewScriptBuilder(), a.threshold, pubKeys).Script()
	if err != nil {
		return nil, nil, fmt.Errorf("building the multisig script: %w", err)
	}
	return witnessScript, pubKeys, nil
}

// Xpubs returns the account-level keys as their 78-byte serializations, in registry order: what
// DeriveAccountXpubs returns and the chain's attestations carry.
func (a *AccountKeySet) Xpubs() ([][]byte, error) {
	out := make([][]byte, len(a.keys))
	for i, key := range a.keys {
		serialized, err := SerializeXpub(key)
		if err != nil {
			return nil, fmt.Errorf("serializing account xpub[%d]: %w", i, err)
		}
		out[i] = serialized
	}
	return out, nil
}

// Threshold is k in the set's k-of-n.
func (a *AccountKeySet) Threshold() int { return a.threshold }
