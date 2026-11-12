package csp

import (
	"bytes"
	"fmt"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/flare-foundation/go-flare-common/pkg/btc/batch"
)

// maxSatoshi is the largest valid amount, or sum of amounts, in satoshis.
const maxSatoshi = uint64(btcutil.MaxSatoshi)

// Tx parses the envelope's RawUnsignedTx, a non-witness serialization. It returns an error if the
// bytes do not decode or are followed by trailing bytes.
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

// Outpoints returns the outpoints the transaction spends, in input order: the i-th is the one
// Inputs[i] describes. It returns Tx's error.
func (e Envelope) Outpoints() ([]wire.OutPoint, error) {
	tx, err := e.Tx()
	if err != nil {
		return nil, err
	}
	out := make([]wire.OutPoint, len(tx.TxIn))
	for i, in := range tx.TxIn {
		out[i] = in.PreviousOutPoint
	}
	return out, nil
}

// TxID returns the txid of the envelope's transaction, or the zero hash if Tx fails. Tx does not
// fail for an envelope that passes Validate.
func (e Envelope) TxID() chainhash.Hash {
	tx, err := e.Tx()
	if err != nil {
		return chainhash.Hash{}
	}
	return tx.TxHash()
}

// OutputSum returns the total value of the transaction's outputs, in satoshis; InputSum minus
// OutputSum is the fee. It returns an error if the transaction does not parse, an output is
// negative, or an output or the total exceeds the money supply.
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

// InputSum returns the total of the inputs' declared ValueSat, in satoshis. For an envelope that
// passes Validate it is at most the money supply.
func (e Envelope) InputSum() uint64 {
	var sum uint64
	for _, i := range e.Inputs {
		sum += i.ValueSat
	}
	return sum
}

// PaymentGroups returns the number of payments the transaction makes as an instruction of the
// given kind: the payment groups of its batch layout (batch.Parse), each opened by a reference
// OP_RETURN. Change outputs are never counted. Callers check the envelope's declared PaymentCount
// against it.
//
// For a payment, the outputs after the batch prefix are its groups, then change. For every other
// kind, the outputs between the prefix and the first OP_RETURN are the instruction's own (a
// consolidation's change, an escrow create's escrow) and are skipped before parsing.
// It returns an error if the transaction does not parse or does not follow the batch layout.
func (e Envelope) PaymentGroups(kind uint8) (uint32, error) {
	tx, err := e.Tx()
	if err != nil {
		return 0, err
	}
	outputs := batch.FromMsgTx(tx)
	if kind != KindPayment && len(outputs) > batch.PrefixOutputs {
		first := batch.PrefixOutputs
		for first < len(outputs) && !isOpReturn(outputs[first].PkScript) {
			first++
		}
		outputs = append(outputs[:batch.PrefixOutputs:batch.PrefixOutputs], outputs[first:]...)
	}
	b, err := batch.Parse(outputs, nil)
	if err != nil {
		return 0, fmt.Errorf("parsing the batch layout: %w", err)
	}
	return uint32(len(b.Groups)), nil
}

// isOpReturn reports whether pkScript starts with OP_RETURN, whatever follows; batch.Parse checks
// the push.
func isOpReturn(pkScript []byte) bool {
	return len(pkScript) > 0 && pkScript[0] == txscript.OP_RETURN
}
