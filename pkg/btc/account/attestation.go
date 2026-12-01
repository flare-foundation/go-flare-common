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
type Configured fdc2.IBtcAccountConfiguredRequestBody

const (
	// MaxAnchors is the maximum number of anchor chains a wallet may declare, one address each. It
	// equals the FDC verifier's bound on the length of Anchors.
	MaxAnchors = 32
	// MaxReservedAddresses is the first user-deposit index. It must equal MintingTagManager's
	// _reservedTagsCount.
	MaxReservedAddresses = 256
	// ActiveAnchors is the default number of anchor chains funded at registration. ValidateAnchors
	// does not enforce it.
	ActiveAnchors = 8

	// FirstProtocolReservedIndex is the first index reserved for protocol addresses that are
	// neither anchors nor user deposits.
	FirstProtocolReservedIndex = MaxAnchors

	// PmwFloatIndex is the external index of the PMW redemption-float address.
	PmwFloatIndex = MaxReservedAddresses

	// MinAnchorValueSat is the minimum value of an anchor UTXO, in satoshis.
	MinAnchorValueSat = 10_000
)

// Anchor is the first UTXO of an anchor chain. An anchor chain orders an account's transactions on
// one lane: each transaction of the lane spends the lane's current anchor as input 0 and recreates
// it as output 0, so the lane's transactions form a chain and two transactions for one position
// conflict. Lane i's anchor pays the P2WSH multisig at external index i.
//
//   - GenesisTxid is the txid of the transaction that funded the anchor, in internal byte order,
//     the reverse of what bitcoind and block explorers print.
//   - GenesisVout is the index of the anchor's output in that transaction.
type Anchor = fdc2.IBtcAccountConfiguredAnchor

// outpoint returns the anchor's outpoint.
func outpoint(a Anchor) wire.OutPoint {
	return wire.OutPoint{Hash: a.GenesisTxid, Index: a.GenesisVout}
}

// ValidateAnchors checks that there are 1 to MaxAnchors anchors, each with its own outpoint.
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

// Validate checks the request without chain state: AccountIndex below 2^31, the signer set
// (ValidateSigners) and the anchors (ValidateAnchors).
func (c Configured) Validate(params *chaincfg.Params) error {
	if c.AccountIndex >= hdkeychain.HardenedKeyStart {
		return fmt.Errorf("accountIndex %d is in the BIP-32 hardened range (must be < 2^31; the account level is a non-hardened CKDpub child of the parent xpub)", c.AccountIndex)
	}
	if err := ValidateSigners(c.PublicKeys, c.Threshold, params); err != nil {
		return fmt.Errorf("checking publicKeys: %w", err)
	}
	return ValidateAnchors(c.Anchors)
}
