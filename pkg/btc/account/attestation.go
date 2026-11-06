package account

import (
	"fmt"

	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/wire"

	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/fdc2"
)

// Configured is the request body of the BtcAccountConfigured attestation,
// fdc2.IBtcAccountConfiguredRequestBody as generated from the contract.
//
//   - AccountIndex is the account's non-hardened index under the wallet-level keys.
//   - PublicKeys are the wallet-level keys (m/87'/coin'), each the 78-byte BIP-32 serialization
//     (SerializedXpubLen).
//   - Threshold is k in the k-of-n.
//   - Anchors is the wallet's full anchor set (Anchor).
//
// The derivation path, signature scheme and script are fixed (BIP-87 path with a non-hardened
// account step, ECDSA over double SHA-256, sorted wsh(multi)) and follow from AccountIndex, the
// network, Threshold and PublicKeys.
//
// Anchors always holds the full set of N anchor chains, 1 <= N <= MaxAnchors; chain i's anchor UTXO
// pays to the P2WSH multisig at external index i. Chains are added by re-attesting the same
// AccountIndex, PublicKeys and Threshold with an Anchors that keeps the registered set as its
// prefix. Validate does not check the prefix; the contract that holds the registered set does.
//
// The change address is not part of the request: it is the P2WSH multisig at (ChangeChain,
// ChangeIndex), m/87'/coin'/account/1/0.
type Configured fdc2.IBtcAccountConfiguredRequestBody

// Derivation-index layout of an account's external chain: indices [0, MaxAnchors) are anchor
// addresses, [MaxAnchors, MaxReservedAddresses) are reserved for protocol addresses, and user
// deposits start at MaxReservedAddresses.
//
//   - MaxAnchors is the maximum number of anchor chains a wallet may declare, one address each. It
//     equals the FDC verifier's bound on the length of Anchors.
//   - MaxReservedAddresses is the first user-deposit index. It must equal MintingTagManager's
//     _reservedTagsCount.
//   - ActiveAnchors is the default number of anchor chains funded at registration. ValidateAnchors
//     does not enforce it.
const (
	MaxAnchors           = 32
	MaxReservedAddresses = 256
	ActiveAnchors        = 8

	// FirstProtocolReservedIndex is the first index of the protocol-reserved band
	// [MaxAnchors, MaxReservedAddresses), which holds protocol addresses that are neither anchors
	// nor user deposits.
	FirstProtocolReservedIndex = MaxAnchors

	// PmwFloatIndex is the external-chain index of the PMW redemption-float address, the recipient
	// of Core Vault to PMW float top-ups. It is the first index of the user-deposit band, reserved
	// for the protocol through the DerivationIndexManager; user deposits take the indices after it.
	PmwFloatIndex = MaxReservedAddresses

	// MinAnchorValueSat is the minimum value, in satoshis, of each anchor UTXO, and the value the
	// protocol funds anchors with. The request does not carry it: the verifier reads each anchor's
	// value from its on-chain UTXO and refuses the set if any is below this.
	MinAnchorValueSat = 10_000
)

// Anchor names one funded anchor UTXO by its outpoint, fdc2.IBtcAccountConfiguredAnchor as
// generated from the contract. Its position in Anchors is its chain and derivation index:
// anchors[i] is chain i, whose anchor address is the P2WSH multisig at external index i. Encoding
// or decoding the set must therefore preserve its order. The anchor's value is not carried; the
// verifier reads it from the on-chain UTXO (MinAnchorValueSat).
//
// GenesisTxid is the funding txid in internal byte order, the order of an input's outpoint and of
// a chainhash.Hash, which is the reverse of what bitcoind and block explorers print. The contract
// and the registry hold it in the same order. Convert to display order only at a boundary, such as
// a bitcoind RPC argument or a log line.
type Anchor = fdc2.IBtcAccountConfiguredAnchor

// outpoint is the anchor's outpoint. Its String is the form bitcoind and
// explorers print, "<display-order txid>:<vout>".
func outpoint(a Anchor) wire.OutPoint {
	return wire.OutPoint{Hash: a.GenesisTxid, Index: a.GenesisVout}
}

// ValidateAnchors checks an anchor set: 1 <= len(anchors) <= MaxAnchors, and every outpoint is
// distinct, so each anchor chain is backed by its own UTXO. Anchor values are not checked, since
// the request carries none.
func ValidateAnchors(anchors []Anchor) error {
	n := len(anchors)
	if n < 1 || n > MaxAnchors {
		return fmt.Errorf("anchors set has %d elements; a wallet declares N anchor chains with 1 <= N <= %d (MaxAnchors), append-only growable via re-attestation", n, MaxAnchors)
	}
	seen := make(map[Anchor]int, n)
	for i, a := range anchors {
		if j, dup := seen[a]; dup {
			return fmt.Errorf("anchors[%d] and anchors[%d] reference the same outpoint %s; every anchor chain must be backed by a distinct UTXO", j, i, outpoint(a))
		}
		seen[a] = i
	}
	return nil
}

// Validate runs the checks of the request that need no chain state, for a first registration and
// for a re-attestation that adds anchor chains:
//
//   - AccountIndex is below 2^31, the BIP-32 non-hardened range.
//   - PublicKeys and Threshold pass ValidateSigners for params: 1 ≤ Threshold ≤ n ≤ 20 for
//     n = len(PublicKeys), so int(Threshold) is safe, and every key is a distinct wallet-level
//     extended public key of params' network. A mainnet key is refused under a test network and
//     the reverse.
//   - Anchors passes ValidateAnchors.
func (c Configured) Validate(params *chaincfg.Params) error {
	if c.AccountIndex >= hdkeychain.HardenedKeyStart {
		return fmt.Errorf("accountIndex %d is in the BIP-32 hardened range (must be < 2^31; the account level is a non-hardened CKDpub child of the parent xpub)", c.AccountIndex)
	}
	if err := ValidateSigners(c.PublicKeys, c.Threshold, params); err != nil {
		return fmt.Errorf("checking publicKeys: %w", err)
	}
	return ValidateAnchors(c.Anchors)
}
