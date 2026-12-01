// Package batch defines the outputs of a batch: the payments a transaction makes, one group per
// payment, wrapped by a fixed three-output prefix and followed by change. A transaction of another
// instruction kind keeps the prefix and puts its own outputs before any group. The package builds,
// checks and parses outputs in that form.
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

// Errors returned by ParseOutputs and ParsePayment when the outputs after the prefix do not follow
// the layout.
var (
	// ErrValueBeforeGroup is returned by ParsePayment when a value output other than change comes
	// before the first payment group.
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
// follow it up to the next group. When given no change script, the last group also holds the
// change outputs (see ParseOutputs).
type Group struct {
	Reference []byte
	Outputs   []Output
}

// Batch is the payments a transaction makes: one group per payment, in payment order.
type Batch struct {
	// Groups are the payment groups, in output order.
	Groups []Group
}

// Outputs is a lane transaction's outputs by role: the prefix, the instruction's own outputs, its
// payments and its change. A payment has no own outputs; an escrow create's include its escrow.
// ParseOutputs and ParsePayment read it from the transaction's outputs.
type Outputs struct {
	// Anchor is output [0], the anchor the transaction re-creates.
	Anchor Output
	// FeeBump is output [1], the P2A fee-bump output.
	FeeBump Output
	// Nonce is the nonce output [2] carries.
	Nonce uint64
	// Own holds the outputs between the prefix and the first group that do not pay the change
	// script: the instruction's own outputs, in output order.
	Own []Output
	// Batch is the payments.
	Batch
	// Change holds the outputs paying the change script, in output order. It is empty when no
	// change script is given (see ParseOutputs).
	Change []Output
}

// FromMsgTx returns tx's outputs, in order, as ParseOutputs and ParsePayment take them. The scripts
// are not copied.
func FromMsgTx(tx *wire.MsgTx) []Output {
	outputs := make([]Output, len(tx.TxOut))
	for i, o := range tx.TxOut {
		outputs[i] = Output{PkScript: o.PkScript, Value: o.Value}
	}
	return outputs
}

// ParseOutputs reads all of a lane transaction's outputs, given in order, by role: outputs [0] and
// [1] as they are, the nonce from output [2], then each own output, payment group and change
// output. It does not check outputs [0] and [1] (Outputs.CheckPrefix does) or the payments (Match
// does). It returns ErrTooFewOutputs for fewer than PrefixOutputs outputs, ParseNonceScript's error
// for output [2], and ErrOpReturnNotCanonical, wrapped with the output's index, for an OP_RETURN
// after the prefix that is not canonical.
//
// Change is recognised only by changeScript, which the caller derives from the account's keys,
// never from the transaction: every output after the prefix that pays it is change, wherever it
// appears. With an empty changeScript nothing is change. A change output after the first group then
// stays in the last group's outputs, and one before the first group is read as an own output, which
// ParsePayment refuses. That is enough to count the groups, or to match a group against its
// recipient with Match, which ignores outputs paying anyone else. A caller that needs every group
// to hold only its payment's outputs gives the change script.
func ParseOutputs(outputs []Output, changeScript []byte) (*Outputs, error) {
	return parse(outputs, changeScript, true)
}

// ParsePayment reads the outputs of a payment instruction's transaction: ParseOutputs, except that
// an own output, a value output before the first group that is not change, is refused with
// ErrValueBeforeGroup, wrapped with the output's index.
func ParsePayment(outputs []Output, changeScript []byte) (*Outputs, error) {
	return parse(outputs, changeScript, false)
}

// parse reads outputs by role. With ownAllowed false, an own output is refused.
func parse(outputs []Output, changeScript []byte, ownAllowed bool) (*Outputs, error) {
	if len(outputs) < PrefixOutputs {
		return nil, ErrTooFewOutputs
	}
	nonce, err := ParseNonceScript(outputs[nonceOutputIndex].PkScript)
	if err != nil {
		return nil, err
	}

	o := &Outputs{Anchor: outputs[anchorOutputIndex], FeeBump: outputs[feeBumpOutputIndex], Nonce: nonce}
	for i := PrefixOutputs; i < len(outputs); i++ {
		out := outputs[i]
		ref, ok, err := opReturnData(out.PkScript)
		if err != nil {
			return nil, fmt.Errorf("output %d: %w", i, err)
		}
		switch {
		case ok:
			o.Groups = append(o.Groups, Group{Reference: ref})
		case len(changeScript) > 0 && bytes.Equal(out.PkScript, changeScript):
			o.Change = append(o.Change, out)
		case len(o.Groups) == 0:
			if !ownAllowed {
				return nil, fmt.Errorf("output %d: %w", i, ErrValueBeforeGroup)
			}
			o.Own = append(o.Own, out)
		default:
			last := &o.Groups[len(o.Groups)-1]
			last.Outputs = append(last.Outputs, out)
		}
	}
	return o, nil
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
