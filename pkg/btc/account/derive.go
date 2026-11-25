// Package account derives the keys and k-of-n P2WSH scripts of a Bitcoin account,
// m/87'/coin'/account/chain/index, and checks its signer set and anchors. Every key it takes or
// returns is the 78-byte BIP-32 serialization of an extended public key.
package account

import (
	"bytes"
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

// DeriveKeys returns the signers' compressed public keys at the given chain and leaf index,
// derived from account-level xpubs, in BIP-67 order. It returns an error for an unknown chain, more
// than 20 xpubs, or two signers deriving the same key.
func DeriveKeys(
	xpubs [][]byte,
	chain Chain,
	leafIndex uint32,
	params *chaincfg.Params,
) ([][]byte, error) {
	if chain > Internal {
		return nil, fmt.Errorf("chain %d is not the external (0) or internal (1) chain", chain)
	}
	if len(xpubs) > txscript.MaxPubKeysPerMultiSig {
		return nil, fmt.Errorf("n=%d exceeds OP_CHECKMULTISIG limit of %d", len(xpubs), txscript.MaxPubKeysPerMultiSig)
	}

	keys := make([]*hdkeychain.ExtendedKey, len(xpubs))
	for i, x := range xpubs {
		acct, err := parseForNet(x, params)
		if err != nil {
			return nil, fmt.Errorf("xpub[%d]: %w", i, err)
		}
		keys[i] = acct
	}
	return leafKeys(keys, chain, leafIndex)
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

// DeriveScript returns the k-of-n multisig witness script at the given chain and leaf index and
// the keys it lists, in script order. threshold is k, in [1, len(xpubs)].
func DeriveScript(
	xpubs [][]byte,
	threshold int,
	chain Chain,
	leafIndex uint32,
	params *chaincfg.Params,
) ([]byte, [][]byte, error) {
	if threshold < 1 || threshold > len(xpubs) {
		return nil, nil, fmt.Errorf("threshold %d out of range for n=%d", threshold, len(xpubs))
	}
	pubKeys, err := DeriveKeys(xpubs, chain, leafIndex, params)
	if err != nil {
		return nil, nil, err
	}

	// OP_k <sorted[0]> ... <sorted[n-1]> OP_n OP_CHECKMULTISIG
	witnessScript, err := utils.AddMultisig(txscript.NewScriptBuilder(), threshold, pubKeys).Script()
	if err != nil {
		return nil, nil, fmt.Errorf("building the multisig script: %w", err)
	}
	return witnessScript, pubKeys, nil
}

// DeriveAccountXpubs derives the account-level xpubs m/87'/coin'/accountIndex from wallet-level
// xpubs m/87'/coin', in input order. accountIndex must be below 2^31.
func DeriveAccountXpubs(
	parentXpubs [][]byte,
	accountIndex uint32,
	params *chaincfg.Params,
) ([][]byte, error) {
	if accountIndex >= hdkeychain.HardenedKeyStart {
		return nil, fmt.Errorf("accountIndex %d is in the BIP-32 hardened range (must be < 2^31 for non-hardened account derivation)", accountIndex)
	}
	coin, err := CoinTypeFor(params)
	if err != nil {
		return nil, err
	}
	out := make([][]byte, len(parentXpubs))
	for i, x := range parentXpubs {
		parent, err := parseForNet(x, params)
		if err != nil {
			return nil, fmt.Errorf("parent xpub[%d]: %w", i, err)
		}
		if err := requireWalletLevel(parent, coin, params); err != nil {
			return nil, fmt.Errorf("parent xpub[%d] is %w", i, err)
		}
		acct, err := parent.Derive(accountIndex)
		if err != nil {
			return nil, fmt.Errorf("deriving account %d of parent xpub[%d]: %w", accountIndex, i, err)
		}
		if out[i], err = SerializeXpub(acct); err != nil {
			return nil, fmt.Errorf("serializing account %d of parent xpub[%d]: %w", accountIndex, i, err)
		}
	}
	return out, nil
}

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

// parseForNet parses a serialized extended public key with params' public version bytes.
func parseForNet(serialized []byte, params *chaincfg.Params) (*hdkeychain.ExtendedKey, error) {
	key, err := ParseSerializedXpub(serialized)
	if err != nil {
		return nil, err
	}
	if !HasPublicVersion(key, params) {
		return nil, fmt.Errorf("version bytes do not match network %q", params.Name)
	}
	return key, nil
}
