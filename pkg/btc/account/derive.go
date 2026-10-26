// Package account handles a Bitcoin account of a Flare-managed wallet: the
// wallet's key tree at m/87'/coin'/accountIndex. It derives the account's keys
// and scripts, lays out its derivation indices, and validates the
// BtcAccountConfigured attestation that registers the account with its anchor
// UTXOs.
//
// Every key this package takes or returns is the 78-byte BIP-32 serialization
// of an extended public key (SerializedXpubLen), the form the chain carries;
// Base58Check text is for people and configuration files only
// (SerializedXpubFromText, SerializedXpubToText).
//
// Every script is a k-of-n multisig: BIP-32 child derivation from n extended
// public keys and BIP-67 lexicographic key sorting. It is spent as P2WSH, so
// its address is the BIP-141 witness script hash, Bech32-encoded (BIP-173) for
// a network by utils.P2WSHAddress.
//
// DeriveKeys and DeriveScript are path-agnostic: they consume account-level
// xpubs and the leaf chain/index, so the same code works for the BIP-87 path
// (m/87'/coin'/account, recommended for multisig) and the legacy BIP-44 path.
//
// Account derivation is NON-HARDENED. The signers publish ONE wallet-level
// (parent) xpub at m/87'/coin'; the account-level xpub is its non-hardened
// child at accountIndex (DeriveAccountXpubs), and every leaf script is then
// derived from that account-level xpub via DeriveScript. A single published
// parent xpub therefore serves all accountIndex values with no per-account
// attestation. A hardened account boundary would buy no real protection: a
// leaked child key already forces a full rotation of the signers' keys.
package account

import (
	"bytes"
	"fmt"
	"sort"

	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
)

// Chain selects between the external (receive) and internal (change)
// chains when deriving a leaf address from an account-level xpub. The
// convention is shared by BIP-44 and BIP-87: external = 0, internal = 1.
type Chain uint32

const (
	External Chain = 0
	Internal Chain = 1
)

// DeriveKeys derives the signers' public keys at the given chain and leaf
// index from the account-level xpubs: one per signer, compressed, distinct, in
// BIP-67 order, which is the order a script lists them and its signatures
// must take.
//
// Each xpub must be the serialization of an account-level key — i.e. the
// non-hardened child of the published wallet-level (parent) xpub at
// accountIndex (m/87'/coin_type'/account, account NON-hardened; see
// DeriveAccountXpubs and the package doc). The older BIP-44 leaf shape is also
// accepted. Callers that hold the published parent xpubs derive the
// account-level xpubs with DeriveAccountXpubs first.
// The procedure applies CKDpub twice -- once for the chain (0 external,
// 1 internal), once for the leaf index -- then BIP-67-sorts the resulting
// compressed pubkeys.
//
// params supplies only the extended-key version bytes the xpubs must carry,
// so key parameters (csp.Envelope.KeyParams) suffice.
func DeriveKeys(
	xpubs [][]byte,
	chain Chain,
	leafIndex uint32,
	params *chaincfg.Params,
) ([][]byte, error) {
	// Bounded before deriving, so an oversized set costs no work: every
	// script built from these keys lists them for OP_CHECKMULTISIG.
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

	// Reject duplicate derived pubkeys: identical keys collapse signer
	// independence (a single holder can satisfy multiple CHECKMULTISIG slots),
	// so a k-of-n with repeats is not a genuine k-of-n. This guards the keys
	// directly, complementing the parent-xpub uniqueness check in Validate.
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

// DeriveScript derives the account's k-of-n multisig at the given chain and
// leaf index from the account-level xpubs: its witness script and the keys it
// lists (DeriveKeys), in the script's order.
//
// No address is encoded: test networks share version bytes but not the Bech32
// prefix, so a caller that needs the address encodes the script for its own
// network (utils.P2WSHAddress).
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
	//
	// AddInt64 picks OP_1..OP_16 for k and n in 1..16 and a minimal scriptNum
	// push for 17..20, both canonical for CHECKMULTISIG. A naive
	// byte(OP_1-1+x) encoding would emit OP_NOP (0x61) for x=17 and produce an
	// unspendable script.
	builder := txscript.NewScriptBuilder()
	builder.AddInt64(int64(threshold))
	for _, pk := range pubKeys {
		builder.AddData(pk)
	}
	builder.AddInt64(int64(len(pubKeys)))
	builder.AddOp(txscript.OP_CHECKMULTISIG)
	witnessScript, err := builder.Script()
	if err != nil {
		return nil, nil, fmt.Errorf("building the multisig script: %w", err)
	}
	return witnessScript, pubKeys, nil
}

// DeriveAccountXpubs maps the published wallet-level (parent) xpubs to their
// account-level xpubs by applying a single NON-HARDENED CKDpub step at
// accountIndex, as IBtcAccountConfigured defines the account-level keys.
//
// Each input must be the serialization of a wallet-level (parent) xpub, i.e.
// one level above the account (BIP-87 m/87'/coin'), as the registry publishes
// it, and that is enforced: a key at any other depth, or under another coin's
// child number, is refused rather than silently derived one level off (an
// account-level input would otherwise yield plausible but wrong keys —
// see ValidateSigners for why the coin is the child number, not the version
// bytes). The results are the serializations of the account-level xpubs
// (m/87'/coin'/accountIndex), in the same order, that DeriveKeys and
// DeriveScript consume.
// accountIndex must be in the BIP-32 non-hardened range (< 2^31) — the account
// level is not hardened, so it is derivable from the public parent xpub
// alone, which is exactly what lets one published parent serve every account.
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

// requireWalletLevel checks that key is at the wallet level m/87'/coin'
// (BIP-32 depth 2) under coin. The depth says the level; the child number says
// WHICH coin. A key at m/87'/0' re-serialized as a tpub passes the version
// check on a test network and is still a mainnet key: the coin level is
// hardened, so it is the child number, not the version bytes, that separates
// one network's keys from another's.
// The message reads as a predicate of its subject ("key 0 is …").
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
