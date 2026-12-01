package csp

import (
	"fmt"

	"github.com/btcsuite/btcd/wire"
)

// lockTimeThreshold is the BIP-65 boundary: an nLockTime below it is a block height, at or above
// it a UNIX time, as every escrow's ExpiresAt is.
const lockTimeThreshold = 500_000_000

// CheckEscrowLockTimes checks the transaction's time locks against the spent escrows: the
// nLockTime reaches every SpentEscrows entry's ExpiresAt and no escrow input's sequence is final,
// so each timeout path's CHECKLOCKTIMEVERIFY binds. With any escrow input the nLockTime must also
// be a UNIX time strictly before the reference block's median time past (BIP-113) — at or after
// it, a rival could name an earlier block on which an escrow has not yet expired. An envelope
// spending no escrow passes.
func (e Envelope) CheckEscrowLockTimes() error {
	tx, err := e.Tx()
	if err != nil {
		return err
	}
	lockTime := uint64(tx.LockTime)
	escrowInputs := 0
	j := 0
	for i, in := range e.Inputs {
		if in.EscrowCreatePosition == 0 {
			continue
		}
		if i >= len(tx.TxIn) || j >= len(e.SpentEscrows) {
			return fmt.Errorf("escrow input %d has no matching transaction input or spent-escrow terms", i)
		}
		escrowInputs++
		expiresAt := e.SpentEscrows[j].ExpiresAt
		j++
		if lockTime < expiresAt {
			return fmt.Errorf("input %d spends an escrow whose timeout path opens at %d, but nLockTime is %d", i, expiresAt, lockTime)
		}
		if tx.TxIn[i].Sequence == wire.MaxTxInSequenceNum {
			return fmt.Errorf("input %d spends an escrow timeout path but its sequence is final (%#x), so the lock time is not enforced", i, tx.TxIn[i].Sequence)
		}
	}
	if escrowInputs == 0 {
		return nil
	}
	if lockTime < lockTimeThreshold {
		return fmt.Errorf("nLockTime %d is a block height, but an escrow timeout path needs a UNIX-time lock time (at least %d)", lockTime, lockTimeThreshold)
	}
	if lockTime >= e.BlockReference.MedianTimePast {
		return fmt.Errorf("nLockTime %d is not before the reference block's median time past %d", lockTime, e.BlockReference.MedianTimePast)
	}
	return nil
}
