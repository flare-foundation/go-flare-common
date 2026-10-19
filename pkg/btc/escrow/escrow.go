// Package escrow builds the Bitcoin HTLC that holds an escrow of a TEE wallet's
// coin, and the witnesses that spend it.
//
// An escrow is a P2WSH output with two spend paths:
//
//   - the hash path, on which the counterparty takes the coin with the
//     preimage of Terms.PreimageHash and a signature under
//     Terms.CounterpartyPubKey;
//   - the timeout path, on which the wallet's own k-of-n at (TimeoutChain,
//     TimeoutIndex) reclaims the coin once Terms.ExpiresAt has passed.
package escrow

import (
	"fmt"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/tee"
)

// Terms are an escrow's terms as a CSP envelope carries them in its Escrow
// field: TeeStructs.CspEscrow, as generated. They are the diamond's
// BtcEscrowTerms without the amount, which the transaction itself carries.
//
//   - PreimageHash is SHA256 of the 32-byte preimage that opens the hash path.
//   - CounterpartyPubKey is the compressed key that signs on the hash path.
//   - ExpiresAt is the UNIX timestamp from which the timeout path is open, the
//     script's CHECKLOCKTIMEVERIFY operand.
//
// The terms do not name the timeout path's keys. Those are the wallet's own,
// derived at (TimeoutChain, TimeoutIndex), so terms cannot choose a signer set.
type Terms = tee.TeeStructsCspEscrow

// IsZero reports whether t names no escrow.
func IsZero(t Terms) bool {
	return t.PreimageHash == [32]byte{} && len(t.CounterpartyPubKey) == 0 && t.ExpiresAt == 0
}

// TimeoutChain and TimeoutIndex are the derivation coordinates of the timeout
// path's keys: the wallet's k-of-n at its internal chain, index 0, as the
// diamond fixes them.
const (
	TimeoutChain        = account.Internal
	TimeoutIndex uint32 = 0
)

// ForWallet builds the escrow's witness script and address from a wallet's
// published parent xpubs, the account index and the terms. The timeout path's
// keys are the account's k-of-n at (TimeoutChain, TimeoutIndex).
//
// It takes the parent keys and applies the account step itself. The published
// key is at the wallet level and the account is its non-hardened child, so
// parent keys and account keys yield different addresses for the same terms,
// and both look correct in isolation.
func ForWallet(
	parentXpubs []string,
	accountIndex uint32,
	threshold int,
	t Terms,
	params *chaincfg.Params,
) (witnessScript []byte, addr btcutil.Address, err error) {
	accountXpubs, err := account.DeriveXpubs(parentXpubs, accountIndex, params)
	if err != nil {
		return nil, nil, fmt.Errorf("deriving account xpubs: %w", err)
	}
	_, _, keys, err := account.Derive(accountXpubs, threshold, TimeoutChain, TimeoutIndex, params)
	if err != nil {
		return nil, nil, fmt.Errorf("deriving the timeout path's keys: %w", err)
	}
	witnessScript, err = Script(t, keys, threshold)
	if err != nil {
		return nil, nil, err
	}
	addr, err = utils.P2WSHAddress(witnessScript, params)
	if err != nil {
		return nil, nil, err
	}
	return witnessScript, addr, nil
}
