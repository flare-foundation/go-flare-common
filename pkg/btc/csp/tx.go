package csp

import (
	"bytes"
	"fmt"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/batch"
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

// PaymentGroups counts the payments the transaction makes: the payment groups
// of its batch layout (batch.Parse), each opened by a reference OP_RETURN.
// Change is never an OP_RETURN, so it cannot be counted as a payment however
// many change outputs there are.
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
	b, err := batch.Parse(batch.FromMsgTx(tx), nil)
	if err != nil {
		return 0, fmt.Errorf("parsing the batch layout: %w", err)
	}
	return uint32(len(b.Groups)), nil
}

// Sighashes returns the BIP-143 SIGHASH_ALL digest of every input of the
// envelope's transaction. witnessScripts[i] is input i's witness script: the
// input spends a P2WSH output of it worth Inputs[i].ValueSat.
func (e Envelope) Sighashes(witnessScripts [][]byte) ([][]byte, error) {
	tx, err := e.Tx()
	if err != nil {
		return nil, err
	}
	if len(e.Inputs) != len(tx.TxIn) || len(witnessScripts) != len(tx.TxIn) {
		return nil, fmt.Errorf("%d witness scripts and %d input descriptions for %d inputs",
			len(witnessScripts), len(e.Inputs), len(tx.TxIn))
	}
	prevouts := txscript.NewMultiPrevOutFetcher(nil)
	for i, in := range e.Inputs {
		pkScript, err := account.P2WSH(witnessScripts[i])
		if err != nil {
			return nil, fmt.Errorf("building the scriptPubKey of input %d: %w", i, err)
		}
		prevouts.AddPrevOut(tx.TxIn[i].PreviousOutPoint, wire.NewTxOut(int64(in.ValueSat), pkScript))
	}
	hashes := txscript.NewTxSigHashes(tx, prevouts)
	out := make([][]byte, len(e.Inputs))
	for i, in := range e.Inputs {
		out[i], err = txscript.CalcWitnessSigHash(witnessScripts[i], hashes, txscript.SigHashAll, tx, i, int64(in.ValueSat))
		if err != nil {
			return nil, fmt.Errorf("computing the sighash of input %d: %w", i, err)
		}
	}
	return out, nil
}
