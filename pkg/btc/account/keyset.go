package account

import (
	"bytes"
	"errors"
	"fmt"
	"sort"

	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"

	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// Chain is the external (0) or internal (1) chain below an account-level key.
type Chain uint32

const (
	External Chain = 0
	Internal Chain = 1
)

// ChangeChain and ChangeIndex are the coordinates of an account's change address.
const (
	ChangeChain        = Internal
	ChangeIndex uint32 = 0
)

// WalletKeySet is a validated signer set: the wallet-level keys m/87'/coin' as the registry
// publishes them, parsed once. It is immutable and safe for concurrent use.
type WalletKeySet struct {
	keys      []*hdkeychain.ExtendedKey // wallet level, in registry order
	threshold int
}

// NewWalletKeySet parses and validates a signer set as the chain carries it: 1 ≤ threshold ≤ n ≤
// 20, every key the 78-byte serialization of a wallet-level extended public key of params'
// network, and no two keys with the same X coordinate.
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
	return &WalletKeySet{keys: parsed, threshold: int(threshold)}, nil
}

// Threshold is k in the set's k-of-n.
func (w *WalletKeySet) Threshold() int { return w.threshold }

// AccountKeySet derives the account-level keys m/87'/coin'/accountIndex, each wallet key derived
// once. accountIndex must be below 2^31, the non-hardened range.
func (w *WalletKeySet) AccountKeySet(accountIndex uint32) (*AccountKeySet, error) {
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
	return &AccountKeySet{keys: keys, threshold: w.threshold}, nil
}

// AccountKeySet is a validated signer set at the account level. It is immutable and safe for
// concurrent use.
type AccountKeySet struct {
	keys      []*hdkeychain.ExtendedKey // account level, in registry order
	threshold int
}

// errInvalidSet is returned by Keys and Script for a set WalletKeySet.AccountKeySet did not return,
// such as the zero value, whose script would be spendable by anyone.
var errInvalidSet = errors.New("the key set has no keys or a threshold outside [1, n]")

// Keys returns the signers' compressed public keys at the given chain and leaf index, in BIP-67
// order. It returns an error for an unknown chain and for a set WalletKeySet.AccountKeySet did not
// return, such as the zero value.
func (a *AccountKeySet) Keys(chain Chain, leafIndex uint32) ([][]byte, error) {
	if a == nil || len(a.keys) == 0 || a.threshold < 1 || a.threshold > len(a.keys) {
		return nil, errInvalidSet
	}
	if chain > Internal {
		return nil, fmt.Errorf("chain %d is not the external (0) or internal (1) chain", chain)
	}
	return leafKeys(a.keys, chain, leafIndex)
}

// Script returns the k-of-n multisig witness script at the given chain and leaf index and the keys
// it lists, in script order, with the set's threshold as k. It refuses what Keys refuses.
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

// Threshold is k in the set's k-of-n.
func (a *AccountKeySet) Threshold() int { return a.threshold }

// requireWalletLevel checks that key is the wallet-level key m/87'/coin'. Version bytes alone do not
// identify the network.
func requireWalletLevel(key *hdkeychain.ExtendedKey, coin uint32, params *chaincfg.Params) error {
	if d := key.Depth(); d != WalletKeyDepth {
		return fmt.Errorf("at BIP-32 depth %d, want the wallet level, depth %d (m/87'/coin')", d, WalletKeyDepth)
	}
	if ci, want := key.ChildIndex(), hdkeychain.HardenedKeyStart+coin; ci != want {
		return fmt.Errorf("published under child number %d, not coin %d' (%d): the wallet-level key on %s is m/87'/%d'",
			ci, coin, want, params.Name, coin)
	}
	return nil
}

// leafKeys derives every account-level key at (chain, leafIndex) and returns the compressed public
// keys in BIP-67 order, refusing two signers deriving the same key.
func leafKeys(keys []*hdkeychain.ExtendedKey, chain Chain, leafIndex uint32) ([][]byte, error) {
	pubKeys := make([][]byte, len(keys))
	for i, acct := range keys {
		chainKey, err := acct.Derive(uint32(chain))
		if err != nil {
			return nil, fmt.Errorf("deriving chain %d of xpub[%d]: %w", chain, i, err)
		}
		leaf, err := chainKey.Derive(leafIndex)
		if err != nil {
			return nil, fmt.Errorf("deriving leaf %d of xpub[%d]: %w", leafIndex, i, err)
		}
		pk, err := leaf.ECPubKey()
		if err != nil {
			return nil, fmt.Errorf("reading the leaf public key of xpub[%d]: %w", i, err)
		}
		pubKeys[i] = pk.SerializeCompressed()
	}

	// A repeated key would let one holder fill several OP_CHECKMULTISIG slots.
	seen := make(map[string]struct{}, len(pubKeys))
	for i, pk := range pubKeys {
		if _, dup := seen[string(pk)]; dup {
			return nil, fmt.Errorf("duplicate public key among signers (xpub[%d]); each signer must be distinct", i)
		}
		seen[string(pk)] = struct{}{}
	}

	// BIP-67 lexicographic sort.
	sort.Slice(pubKeys, func(i, j int) bool {
		return bytes.Compare(pubKeys[i], pubKeys[j]) < 0
	})
	return pubKeys, nil
}
