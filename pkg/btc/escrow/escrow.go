// Package escrow builds the Bitcoin HTLC that holds a wallet's escrowed coin,
// and the witnesses that spend it.
//
// An escrow is a P2WSH output with two spend paths:
//   - the hash path, on which the counterparty takes the coin with the
//     preimage and a signature;
//   - the timeout path, on which the wallet's own k-of-n at reclaims the coin.
package escrow

import (
	"fmt"

	"github.com/btcsuite/btcd/chaincfg"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/tee"
)

// Terms are an escrow's terms as a CSP envelope's Escrow field carries them
// (TeeStructs.BtcEscrow): the contract's IBtcEscrows.BtcEscrowTerms without the
// amount, which the transaction carries.
//
//   - PreimageHash is SHA256 of the 32-byte preimage that opens the hash path.
//   - Counterparty is the HASH160 of the key that signs on the hash path; the
//     spender reveals the key in the witness.
//   - ExpiresAt is the UNIX timestamp from which the timeout path is open, the
//     script's CHECKLOCKTIMEVERIFY operand.
//
// The timeout path's keys are not part of the terms: they are the wallet's own,
// derived at (TimeoutChain, TimeoutIndex).
type Terms = tee.TeeStructsBtcEscrow

// IsZero reports whether t names no escrow.
func IsZero(t Terms) bool {
	return t.PreimageHash == [32]byte{} && len(t.Counterparty) == 0 && t.ExpiresAt == 0
}

// TimeoutChain and TimeoutIndex are the derivation coordinates of the timeout
// path's keys: the account's internal chain, index 0, as the contract fixes
// them.
const (
	TimeoutChain        = account.Internal
	TimeoutIndex uint32 = 0
)

// ForWallet builds the witness script of an escrow with terms t for the account at accountIndex.
// parentXpubs are the wallet-level keys m/87'/coin', each the 78-byte BIP-32 serialization. The
// timeout path is the account's threshold-of-n multisig at (TimeoutChain, TimeoutIndex). params
// gives the version bytes and coin type the keys must carry.
func ForWallet(
	parentXpubs [][]byte,
	accountIndex uint32,
	threshold int,
	t Terms,
	params *chaincfg.Params,
) ([]byte, error) {
	wallet, err := account.NewWalletKeySet(parentXpubs, uint64(threshold), params)
	if err != nil {
		return nil, fmt.Errorf("validating the wallet keys: %w", err)
	}
	acct, err := wallet.AccountKeySet(accountIndex)
	if err != nil {
		return nil, fmt.Errorf("deriving the account keys: %w", err)
	}
	return ForAccountKeySet(acct, t)
}

// ForAccountKeySet is ForWallet from a pre-derived account key set, with the set's threshold.
// ForWallet derives the account keys and delegates here.
func ForAccountKeySet(acct *account.AccountKeySet, t Terms) ([]byte, error) {
	keys, err := acct.Keys(TimeoutChain, TimeoutIndex)
	if err != nil {
		return nil, fmt.Errorf("deriving the timeout path's keys: %w", err)
	}
	return Script(t, keys, acct.Threshold())
}
