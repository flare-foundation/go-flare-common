package csp

import (
	"fmt"

	"github.com/btcsuite/btcd/wire"
)

// lockTimeThreshold is the BIP-65 boundary (btcd's txscript.LockTimeThreshold): an nLockTime below
// it is a block height, at or above it a UNIX time. Every escrow's ExpiresAt is a UNIX time, so the
// transaction that spends it through the timeout path carries a UNIX-time nLockTime too.
const lockTimeThreshold = 500_000_000

// CheckEscrowLockTimes enforces the time-lock rule on every input that spends an expired escrow
// through its timeout path (ER-171). For each such input the transaction's nLockTime must be at or
// after that escrow's ExpiresAt — so its CHECKLOCKTIMEVERIFY is satisfied — and the input's sequence
// must be non-final, so the lock time is enforced at all. Across the transaction the nLockTime must
// be a UNIX time, not a block height, and strictly before the reference block's median time past
// (BIP-113), so the spend is already final at the block the proposal is judged against: a lock time
// at or after that median time past would let a rival name an earlier block on which the escrow has
// not yet expired.
//
// An envelope with no escrow input passes unchanged. The check assumes Validate's structural
// guarantees — that the escrow inputs and SpentEscrows agree in number and order — and reads the
// nLockTime and per-input sequences from RawUnsignedTx.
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
