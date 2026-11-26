// Package batch defines the output layout every transaction of an account's lane follows: a fixed
// three-output prefix, then payment groups. It builds, checks and parses outputs in that layout.
//
// Output layout:
//
//	[0]   next anchor UTXO
//	[1]   P2A fee-bump output (BIP-433)
//	[2]   nonce OP_RETURN: OP_RETURN <FLR\0><uint64 big-endian nonce>
//	[3…]  payment groups, in instruction order, then the change outputs
//
// Each OP_RETURN after the prefix opens a payment group and carries the payment reference; the
// value outputs that follow belong to that group until the next OP_RETURN. Every OP_RETURN must
// push exactly one minimally encoded payload.
package batch

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
)

// Errors returned by Parse when the outputs after the prefix do not follow the layout.
var (
	// ErrValueBeforeGroup is returned when a value output other than change comes before the
	// first payment group.
	ErrValueBeforeGroup = errors.New("value output before the first payment group")
	// ErrOpReturnNotCanonical is returned for an OP_RETURN after the prefix that does not push
	// exactly one payload in its minimal encoding.
	ErrOpReturnNotCanonical = errors.New("OP_RETURN does not push exactly one minimally encoded payload")
)

// Output is one transaction output: its locking script and value in satoshis.
type Output struct {
	PkScript []byte
	Value    int64
}

// Group is one payment group: the reference of its opening OP_RETURN and the value outputs that
// follow it up to the next group. When Parse is given no change script, the last group also
// holds the change outputs.
type Group struct {
	Reference []byte
	Outputs   []Output
}

// Batch is the parsed outputs of a batch transaction.
type Batch struct {
	// Nonce is the nonce output [2] carries.
	Nonce uint64
	// Groups are the payment groups, in output order.
	Groups []Group
	// Change holds the outputs paying the change script given to Parse, in output order. It is
	// empty when Parse is given no change script.
	Change []Output
}

// FromMsgTx returns tx's outputs in the form Parse takes. The scripts are not copied.
func FromMsgTx(tx *wire.MsgTx) []Output {
	outputs := make([]Output, len(tx.TxOut))
	for i, o := range tx.TxOut {
		outputs[i] = Output{PkScript: o.PkScript, Value: o.Value}
	}
	return outputs
}

// Parse parses outputs into the batch nonce, payment groups and change. It reads the nonce from
// output [2] and does not check outputs [0] and [1] (CheckPrefix does) or the payments (Match
// does). It returns ParseNonce's errors, and ErrOpReturnNotCanonical or ErrValueBeforeGroup,
// wrapped with the output's index, when the outputs after the prefix do not follow the layout.
//
// Every output after the prefix that pays changeScript goes to Batch.Change, wherever it
// appears. With an empty changeScript, change outputs stay in the last group.
func Parse(outputs []Output, changeScript []byte) (*Batch, error) {
	nonce, err := ParseNonce(outputs)
	if err != nil {
		return nil, err
	}

	b := &Batch{Nonce: nonce}
	for i := PrefixOutputs; i < len(outputs); i++ {
		out := outputs[i]
		ref, ok, err := opReturnData(out.PkScript)
		if err != nil {
			return nil, fmt.Errorf("output %d: %w", i, err)
		}
		switch {
		case ok:
			b.Groups = append(b.Groups, Group{Reference: ref})
		case len(changeScript) > 0 && bytes.Equal(out.PkScript, changeScript):
			b.Change = append(b.Change, out)
		case len(b.Groups) == 0:
			return nil, fmt.Errorf("output %d: %w", i, ErrValueBeforeGroup)
		default:
			last := &b.Groups[len(b.Groups)-1]
			last.Outputs = append(last.Outputs, out)
		}
	}
	return b, nil
}

// opReturnData returns the payload of an OP_RETURN script and true, or false for any other
// script. It returns ErrOpReturnNotCanonical for an OP_RETURN that does not push exactly one
// payload in its minimal encoding.
func opReturnData(pkScript []byte) ([]byte, bool, error) {
	if len(pkScript) == 0 || pkScript[0] != txscript.OP_RETURN {
		return nil, false, nil
	}
	pushes, err := txscript.PushedData(pkScript)
	if err != nil || len(pushes) != 1 {
		return nil, true, ErrOpReturnNotCanonical
	}
	canonical, err := txscript.NewScriptBuilder().AddOp(txscript.OP_RETURN).AddData(pushes[0]).Script()
	if err != nil || !bytes.Equal(canonical, pkScript) {
		return nil, true, ErrOpReturnNotCanonical
	}
	return pushes[0], true, nil
}
