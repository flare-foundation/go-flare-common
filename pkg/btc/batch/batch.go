// Package batch parses a batch Bitcoin transaction into its nonce and ordered
// payment groups, and matches a group against the payment it should make.
//
// Transaction output layout:
//
//	[0]   next anchor UTXO
//	[1]   P2A fee-bump output (BIP-433)
//	[2]   nonce OP_RETURN: OP_RETURN <FLR\0><uint64 big-endian nonce>
//	[3…]  payment groups, in instruction order, then the change outputs
//
// An OP_RETURN opens a payment group, its payload being the payment's
// reference, and the value outputs that follow belong to that group until the
// next OP_RETURN. Every OP_RETURN must push exactly one payload, minimally
// encoded. Change outputs land in the last group unless the caller supplies the
// change script (ParseBatchWithChange). Match counts only outputs paying the
// expected recipient, so change stays out of a match as long as no recipient
// is the change script, which the caller must ensure.
//
// The parser takes a neutral []Output slice, so callers can feed it a live
// transaction (FromMsgTx) or outputs reconstructed from an index. It checks the
// layout only.
package batch

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
)

const (
	// prefixOutputs is the fixed output prefix before payment groups:
	// [0] anchor, [1] P2A fee-bump, [2] nonce OP_RETURN.
	prefixOutputs = 3
	// nonceOutputIndex is the index of the nonce OP_RETURN.
	nonceOutputIndex = 2
	// noncePayloadLen is the nonce OP_RETURN payload: FLR\0 (4) + uint64 (8).
	noncePayloadLen = 12
)

// flrPrefix is the 4-byte "FLR\0" marker distinguishing the Flare nonce OP_RETURN
// from a payment-reference OP_RETURN.
var flrPrefix = []byte{0x46, 0x4C, 0x52, 0x00}

// Errors returned by the parser. All indicate a transaction that does not match
// the PMW batch layout.
var (
	ErrTooFewOutputs    = errors.New("transaction has fewer than the 3 prefix outputs")
	ErrNonceOpReturn    = errors.New("output[2] is not a valid Flare nonce OP_RETURN")
	ErrValueBeforeGroup = errors.New("value output before the first payment group")
	// ErrOpReturnNotCanonical is an OP_RETURN that does not push exactly one
	// payload in its minimal encoding.
	ErrOpReturnNotCanonical = errors.New("OP_RETURN does not push exactly one minimally encoded payload")
)

// Output is one transaction output: its locking script and value in satoshis.
type Output struct {
	PkScript []byte
	Value    int64
}

// Group is one payment group: the opening reference and the value outputs that
// follow it (up to the next group). For the last group these may include the
// transaction's trailing change output; Match filters by recipient so change is
// excluded.
type Group struct {
	Reference []byte
	Outputs   []Output
}

// Batch is the parsed view of a PMW batch transaction.
type Batch struct {
	Nonce  uint64  // batch nonce from the index-2 OP_RETURN
	Groups []Group // payment groups in instruction order (output[3]…)
	// Change holds the outputs paying the wallet's own change script, in
	// transaction order, when the caller supplied that script. Empty otherwise —
	// change then stays in the last group, which is what Match already tolerates.
	Change []Output
}

// FromMsgTx projects a wire transaction's outputs into the neutral []Output form
// the parser consumes. Convenience for callers holding a live transaction.
func FromMsgTx(tx *wire.MsgTx) []Output {
	outputs := make([]Output, len(tx.TxOut))
	for i, o := range tx.TxOut {
		outputs[i] = Output{PkScript: o.PkScript, Value: o.Value}
	}
	return outputs
}

// ParseNonce extracts the batch nonce from the index-2 OP_RETURN
// (OP_RETURN <FLR\0><uint64 big-endian>).
func ParseNonce(outputs []Output) (uint64, error) {
	if len(outputs) <= nonceOutputIndex {
		return 0, ErrTooFewOutputs
	}
	data, ok, err := opReturnData(outputs[nonceOutputIndex].PkScript)
	if err != nil || !ok || len(data) != noncePayloadLen || !bytes.Equal(data[:len(flrPrefix)], flrPrefix) {
		return 0, ErrNonceOpReturn
	}
	return binary.BigEndian.Uint64(data[len(flrPrefix):]), nil
}

// ParseBatch parses outputs into the batch nonce and ordered payment groups. It
// validates layout only (not against any Flare instruction). A returned error
// means the outputs do not match the PMW batch layout.
func ParseBatch(outputs []Output) (*Batch, error) {
	return ParseBatchWithChange(outputs, nil)
}

// ParseBatchWithChange parses outputs like ParseBatch, but routes every output
// paying changeScript into Batch.Change instead of the current group.
//
// A batch may pay change to several outputs, so change is recognised by its
// script, not its position. Judging a proposal needs the change separated: a
// group carrying value that does not pay its recipient is how a batch paying
// someone else shows. A nil changeScript leaves change in the last group, as
// ParseBatch does.
func ParseBatchWithChange(outputs []Output, changeScript []byte) (*Batch, error) {
	nonce, err := ParseNonce(outputs)
	if err != nil {
		return nil, err
	}

	b := &Batch{Nonce: nonce}
	curIdx := -1 // index in b.Groups of the group currently taking value outputs
	for i := prefixOutputs; i < len(outputs); i++ {
		out := outputs[i]
		ref, ok, err := opReturnData(out.PkScript)
		if err != nil {
			return nil, fmt.Errorf("output %d: %w", i, err)
		}
		if ok {
			b.Groups = append(b.Groups, Group{Reference: ref})
			curIdx = len(b.Groups) - 1
			continue
		}
		if len(changeScript) > 0 && bytes.Equal(out.PkScript, changeScript) {
			b.Change = append(b.Change, Output{PkScript: out.PkScript, Value: out.Value})
			continue
		}
		if curIdx < 0 {
			return nil, ErrValueBeforeGroup
		}
		b.Groups[curIdx].Outputs = append(b.Groups[curIdx].Outputs, Output{PkScript: out.PkScript, Value: out.Value})
	}
	return b, nil
}

// opReturnData returns the payload of an OP_RETURN script and true, or false
// for any other script. An OP_RETURN that does not push exactly one payload in
// its minimal encoding is ErrOpReturnNotCanonical, so no two scripts carry the
// same payload.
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
