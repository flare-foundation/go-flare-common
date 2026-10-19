package account

import (
	"fmt"

	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/wire"

	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/fdc2"
)

// Configured is the request body of the BtcAccountConfigured attestation:
// fdc2.IBtcAccountConfiguredRequestBody, as generated from the contract.
//
//   - AccountIndex is the account's non-hardened index under the wallet-level
//     keys.
//   - PublicKeys are the wallet's published wallet-level (m/87'/coin') keys,
//     each the bytes of its base58 extended-key string (XpubStrings).
//   - Threshold is k in the k-of-n.
//   - Anchors is the wallet's full anchor set (Anchor).
//
// The request carries only its irreducible inputs. The derivation path,
// signature algorithm and script descriptor are not on it: there is one fixed
// parameter set (BIP-87 path with a non-hardened account step,
// double-SHA256-ECDSA, sorted wsh(multi) script), so carrying them would only
// restate what (AccountIndex, network, Threshold, PublicKeys) already determine.
// There is no version or epoch selector either: a change of script type or key
// model (for example a post-quantum migration) is a new wallet with new keys,
// and funds are swept across to it.
//
// Anchors always carries the FULL anchor set. A wallet declares N parallel
// anchor chains at registration (1 <= N <= MaxAnchors); chain i's anchor UTXO
// lives at the P2WSH multisig derived at external index i. N may only grow:
// to add chains, the same (AccountIndex, PublicKeys, Threshold) is re-attested
// with a longer Anchors that keeps the registered set as its prefix, and the
// contract holding the registered set checks that.
//
// There is no change address: the change destination is neither attested nor
// stored on chain. It is the P2WSH multisig at internal-chain leaf 0
// (m/87'/coin'/account/1/0), which whoever builds or checks a batch derives.
//
// Validate runs the stateless full-body checks, for both a first
// registration and a growth re-attestation.
type Configured fdc2.IBtcAccountConfiguredRequestBody

// XpubStrings returns the public keys as base58 extended-key strings, the form
// DeriveXpubs takes.
func (c Configured) XpubStrings() []string {
	out := make([]string, len(c.PublicKeys))
	for i, k := range c.PublicKeys {
		out[i] = string(k)
	}
	return out
}

// Anchor-chain layout constants.
//
//   - MaxAnchors caps the number of anchor chains a wallet may declare; it
//     also reserves derivation indices [0, MaxAnchors) for anchors (one
//     address per chain).
//   - MaxReservedAddresses is the first user-deposit derivation index:
//     [0, MaxAnchors) host anchors, [MaxAnchors, MaxReservedAddresses) are
//     reserved for future protocol features, and user deposits start at
//     MaxReservedAddresses. This is the FAssets value; MintingTagManager's
//     _reservedTagsCount mirrors it.
//   - ActiveAnchors is the FAssets default for N (chains funded at
//     registration). It is a per-protocol choice, not a hard rule —
//     ValidateAnchors enforces 1 <= N <= MaxAnchors and outpoint
//     distinctness.
//
// 32 chains ≈ 38k payments/h; the FAssets default of 8 ≈ 9,600 payments/h.
// N is set at registration and grows monotonically up to MaxAnchors by
// re-attesting a prefix-preserving superset (see Configured).
const (
	MaxAnchors           = 32
	MaxReservedAddresses = 256
	ActiveAnchors        = 8

	// FirstProtocolReservedIndex is the first derivation index in the
	// [MaxAnchors, MaxReservedAddresses) band (indices 32..255) reserved for
	// future protocol features. Non-anchor, non-user-deposit protocol
	// addresses live here, so they never collide with an anchor chain's
	// address ([0, MaxAnchors)) nor a user deposit
	// ([MaxReservedAddresses, ...)). It equals MaxAnchors by construction
	// (the band starts exactly where the anchor band ends); referencing this
	// name instead of a literal keeps the intent explicit and survives a
	// future change to the layout constants.
	FirstProtocolReservedIndex = MaxAnchors

	// PmwFloatIndex is the derivation index of the PMW redemption-float
	// address — the dedicated recipient of Core Vault → PMW float top-ups.
	// It is the FIRST free index after the anchor band ([0, MaxAnchors)) and
	// the protocol-reserved band ([MaxAnchors, MaxReservedAddresses)), i.e. the
	// first reservation in the user-deposit band, taken by the protocol via the
	// DerivationIndexManager — subsequent reservations go to genuine user
	// deposits. It is protocol-owned (not a user deposit) and lives on the
	// external chain. Equals MaxReservedAddresses by construction (the deposit
	// band starts exactly where the protocol-reserved band ends); referencing
	// this name instead of a literal keeps the intent explicit and survives a
	// future change to the layout constants. "User deposits start at
	// MaxReservedAddresses" stays true — the float is merely the first such
	// reservation — so the _reservedTagsCount == MaxReservedAddresses invariant
	// is unchanged.
	PmwFloatIndex = MaxReservedAddresses

	// MinAnchorValueSat is the minimum on-chain value (satoshis) each anchor
	// UTXO must carry. It is NOT part of the attestation — the request names
	// only the outpoint; the verifier reads the value from the *fetched*
	// on-chain UTXO and rejects the set if any anchor is below this floor.
	// 10,000 sat is the anchor value the protocol funds; any amount >= this
	// is accepted.
	MinAnchorValueSat = 10_000
)

// Anchor names one funded anchor UTXO by its outpoint:
// fdc2.IBtcAccountConfiguredAnchor, as generated from the contract. Its position
// in the Anchors array is its chain identity and derivation index: anchors[i]
// is chain i, whose anchor address is the P2WSH multisig derived at index i.
// The array is ORDER-SIGNIFICANT — position is the only thing that ties a
// UTXO to its chain, so any layer that (de)serializes the set MUST preserve
// order (a decode->re-encode round-trip must not reorder it). There are no
// anchorIndex or derivation-index fields; both equal the position. The anchor's
// value is not carried here either — the verifier reads it from the on-chain
// UTXO and checks it against MinAnchorValueSat.
//
// GenesisAnchorTxid is the genesis funding txid in INTERNAL byte order: the
// order its bytes take in a spending input's outpoint and in a chainhash.Hash,
// the reverse of what bitcoind and block explorers print. The request carries
// it in that order, and so do the anchors the contract stores and the registry
// returns, as every Bitcoin txid held as bytes32 is. Display order belongs only
// at a boundary — a bitcoind RPC argument such as gettxout's txid, or a log
// line — and is converted there, once.
type Anchor = fdc2.IBtcAccountConfiguredAnchor

// outpoint is the anchor's outpoint. Its String is the form bitcoind and
// explorers print, "<display-order txid>:<vout>".
func outpoint(a Anchor) wire.OutPoint {
	return wire.OutPoint{Hash: a.GenesisAnchorTxid, Index: a.GenesisAnchorVout}
}

// ValidateAnchors enforces the invariant on the Anchors set:
//
//   - 1 <= len(anchors) <= MaxAnchors (the wallet's N, chosen at
//     registration and only ever grown, by re-attesting a prefix-preserving
//     superset)
//   - every outpoint (Txid, Vout) is distinct — each anchor chain must be
//     backed by its own physical UTXO
//
// The array is order-significant: anchors[i] is chain i at derivation index
// i. Order is a structural invariant of the request — layers that
// (de)serialize the set MUST preserve order (verified by a round-trip test at
// the binding boundary). Per-anchor value is NOT validated here (the request
// carries no value); the verifier reads each anchor UTXO from the chain and
// checks its value against MinAnchorValueSat when confirming the set.
//
// The distinctness check is defense-in-depth: the on-chain verification step
// already forces it implicitly, because anchors[i] must pay to the index-i
// address and the per-index addresses are pairwise distinct, so one UTXO can
// satisfy at most one position. Enforcing it here rejects a duplicate at the
// structural layer with a clear error, without relying on every verifier
// implementing the per-index scriptPubKey match.
//
// Returns nil on accept. Empty input is rejected (N >= 1).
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

// Validate enforces the request's invariants:
//
//   - Threshold must satisfy 1 ≤ Threshold ≤ len(PublicKeys) ≤ 20 (the
//     OP_CHECKMULTISIG consensus cap), so int(Threshold) is safe after it.
//   - AccountIndex must be < 2^31 (BIP-32 non-hardened range; the account
//     level is a NON-HARDENED CKDpub child of the parent xpub, so the index
//     must be a real non-hardened index).
//   - Each public key must be a base58 BIP-32 extended public key whose
//     version-byte network matches params, published at depth 2 (wallet/parent
//     level) under this network's coin type. The mainnet/testnet boundary is
//     enforced here so a mainnet xpub cannot be accepted under a testnet
//     wallet (or vice versa) at the attestation layer.
//   - Anchors must satisfy ValidateAnchors (1 ≤ N ≤ MaxAnchors, distinct
//     outpoints; positional — anchors[i] is chain i).
//
// The derivation path and script are not on the request; the verifier derives
// them from (AccountIndex, network, Threshold, PublicKeys) for its address and
// anchor-set checks.
func (c Configured) Validate(params *chaincfg.Params) error {
	if c.AccountIndex >= hdkeychain.HardenedKeyStart {
		return fmt.Errorf("accountIndex %d is in the BIP-32 hardened range (must be < 2^31; the account level is a non-hardened CKDpub child of the parent xpub)", c.AccountIndex)
	}
	if err := ValidateSigners(c.XpubStrings(), c.Threshold, params); err != nil {
		return fmt.Errorf("checking publicKeys: %w", err)
	}
	// Every wallet declares N funded anchor chains at registration, so no
	// legitimate attestation omits them.
	return ValidateAnchors(c.Anchors)
}
