// Package account provides the keys and scripts of a Bitcoin account of a Flare-managed wallet,
// whose key tree is m/87'/coin'/account/chain/index: serialized-key handling, signer-set
// validation, account-level and leaf derivation of the k-of-n P2WSH multisig, the checks of the
// BtcAccountConfigured request and the anchor derivation-index layout.
//
// Every key the package takes or returns is the 78-byte BIP-32 serialization of an extended public
// key (SerializedXpubLen). Account derivation is non-hardened, so the account-level keys follow
// from the published wallet-level keys m/87'/coin' alone (DeriveAccountXpubs).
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

// Chain selects the external (receive, 0) or internal (change, 1) chain below an account-level
// key, as in BIP-44 and BIP-87.
type Chain uint32

const (
	External Chain = 0
	Internal Chain = 1
)

// ChangeChain and ChangeIndex are the derivation coordinates of an account's change address, the
// P2WSH multisig at m/87'/coin'/account/1/0.
const (
	ChangeChain        = Internal
	ChangeIndex uint32 = 0
)

// DeriveKeys derives the signers' public keys at the given chain and leaf index from the
// account-level xpubs: one compressed key per signer, in BIP-67 order, which is the order a script
// lists them and its signatures must follow.
//
// Each xpub must be an account-level key (DeriveAccountXpubs derives them from the published
// wallet-level keys). The path above it is not checked, so a BIP-44 account-level key works too.
// params supplies only the public version bytes the xpubs must carry, so key parameters
// (csp.Envelope.KeyParams) suffice. DeriveKeys returns an error if chain is neither External nor
// Internal, if there are more than 20 xpubs (the OP_CHECKMULTISIG limit), or if two signers derive
// the same key.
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

	pubKeys := make([][]byte, len(xpubs))
	for i, x := range xpubs {
		acct, err := parseForNet(x, params)
		if err != nil {
			return nil, fmt.Errorf("xpub[%d]: %w", i, err)
		}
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

// DeriveScript derives the account's k-of-n multisig at the given chain and leaf index from the
// account-level xpubs: its witness script and the keys it lists (DeriveKeys), in the script's
// order. threshold is k and must be in [1, len(xpubs)].
//
// No address is returned, since the test networks share version bytes but not the Bech32 prefix;
// utils.P2WSHAddress encodes the script for a given network.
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

// DeriveAccountXpubs derives the account-level xpubs m/87'/coin'/accountIndex from the published
// wallet-level xpubs by one non-hardened CKDpub step, as IBtcAccountConfigured defines the
// account-level keys. The results are in input order and are what DeriveKeys and DeriveScript
// take.
//
// Each input must be a wallet-level key (m/87'/coin', BIP-32 depth 2) with params' public version
// bytes and params' coin type as its child number; a key at another depth or under another coin is
// refused. accountIndex must be below 2^31, the BIP-32 non-hardened range.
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

// requireWalletLevel checks that key is at the wallet level m/87'/coin' (BIP-32 depth 2) with
// child number coin'. The version bytes alone do not identify the network, since a mainnet key
// re-serialized under tpub version bytes passes a test network's version check. The error is
// phrased to follow a subject ("key 0 is …").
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

// parseForNet parses a serialized extended public key (ParseSerializedXpub)
// and requires params' public version bytes (HasPublicVersion).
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
