package csp

import (
	"bytes"
	"fmt"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/wire"
)

// maxSatoshi is the most any amount, or any sum of amounts, can be.
const maxSatoshi = uint64(btcutil.MaxSatoshi)

// Tx parses the envelope's transaction.
//
// RawUnsignedTx is the non-witness serialization, the byte string the txid is
// computed over, and it must hold exactly one transaction.
func (e Envelope) Tx() (*wire.MsgTx, error) {
	r := bytes.NewReader(e.RawUnsignedTx)
	var tx wire.MsgTx
	if err := tx.DeserializeNoWitness(r); err != nil {
		return nil, fmt.Errorf("decoding unsigned transaction: %w", err)
	}
	if r.Len() != 0 {
		return nil, fmt.Errorf("unsigned transaction is followed by %d trailing bytes", r.Len())
	}
	return &tx, nil
}

// Txid is the transaction id the envelope commits to. The transaction of an
// envelope that passes Validate always parses; for any other Txid is zero.
func (e Envelope) Txid() [32]byte {
	tx, err := e.Tx()
	if err != nil {
		return [32]byte{}
	}
	return [32]byte(tx.TxHash())
}

// OutputSum is the total value the transaction pays out; subtracted from
// InputSum it is the fee. No output, and no total, may exceed the money supply.
func (e Envelope) OutputSum() (uint64, error) {
	tx, err := e.Tx()
	if err != nil {
		return 0, err
	}
	var sum uint64
	for i, o := range tx.TxOut {
		if o.Value < 0 || uint64(o.Value) > maxSatoshi {
			return 0, fmt.Errorf("output %d has value %d, outside [0, %d]", i, o.Value, maxSatoshi)
		}
		sum += uint64(o.Value)
		if sum > maxSatoshi {
			return 0, fmt.Errorf("outputs up to %d total more than %d", i, maxSatoshi)
		}
	}
	return sum, nil
}

// InputSum is the total value the envelope's inputs bring in. For an envelope
// that passes Validate it is at most the money supply.
func (e Envelope) InputSum() uint64 {
	var sum uint64
	for _, i := range e.Inputs {
		sum += i.ValueSat
	}
	return sum
}

// opReturn is OP_RETURN. Spelled out rather than imported so this file keeps
// depending only on wire.
const opReturn = 0x6a

// PaymentGroups counts the payments the transaction actually makes.
//
// The batch grammar fixes outputs [0..2] as the anchor, the P2A and the nonce
// OP_RETURN. Everything after is a sequence of payment groups, each OPENED by a
// reference OP_RETURN, with up to MaxChangeOutputs change outputs closing the
// transaction. So the number of OP_RETURNs past index 2 is the number of
// payments — and change, never an OP_RETURN, cannot be miscounted as one,
// however many change outputs there are.
//
// This is what binds the envelope's declared PaymentCount to the transaction.
// The count decides the range the chain marks settled, so without this check a
// proposal could claim more payments than it pays and the difference would be
// recorded as delivered while the money never moved.
func (e Envelope) PaymentGroups() (uint32, error) {
	tx, err := e.Tx()
	if err != nil {
		return 0, err
	}
	if len(tx.TxOut) < 3 {
		return 0, fmt.Errorf("batch has %d outputs, fewer than the three the grammar fixes", len(tx.TxOut))
	}
	var n uint32
	for _, o := range tx.TxOut[3:] {
		if len(o.PkScript) > 0 && o.PkScript[0] == opReturn {
			n++
		}
	}
	return n, nil
}
