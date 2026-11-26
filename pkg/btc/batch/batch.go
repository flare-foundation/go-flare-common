// Package batch builds and parses the outputs of a batch Bitcoin transaction, matches a parsed
// payment group against the payment it should make, and computes Bitcoin Core's dust threshold
// of an output.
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
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
)

const (
	// PrefixOutputs is the number of outputs before the payment groups: [0] the next anchor,
	// [1] the P2A fee-bump output and [2] the nonce OP_RETURN.
	PrefixOutputs = 3
	// P2AMarginSat is the safety margin, in satoshis, P2AValue keeps above the P2A dust threshold,
	// so output[1] stays relayable on a relay node whose own dustrelayfee is a little above the
	// on-chain dustRelayFeeSatPerKvB. At the default rate P2AValue is 330 (240 dust + 90).
	P2AMarginSat = 90
	// feeBumpOutputIndex is the index of the P2A fee-bump output.
	feeBumpOutputIndex = 1
	// nonceOutputIndex is the index of the nonce OP_RETURN.
	nonceOutputIndex = 2
	// noncePayloadLen is the length of the nonce OP_RETURN payload: FLR\0 (4 bytes) and a
	// uint64 (8 bytes).
	noncePayloadLen = 12
)

// flrPrefix is the 4-byte "FLR\0" marker that starts the nonce OP_RETURN payload.
var flrPrefix = []byte{0x46, 0x4C, 0x52, 0x00}

// P2AScript returns the pay-to-anchor scriptPubKey of output [1], OP_1 <0x4e73> (BIP-433): a
// keyless output anyone can spend to fee-bump the batch.
func P2AScript() []byte {
	return []byte{txscript.OP_1, txscript.OP_DATA_2, 0x4e, 0x73}
}

// P2AValue returns the value, in satoshis, output[1] holds: the P2A dust threshold at the live dust
// relay fee plus P2AMarginSat. The proposer builds output[1] with it, CheckFeeBump caps output[1] at
// it, and the fee accounting counts it, so the value tracks the on-chain
// BtcConsensusParams.dustRelayFeeSatPerKvB rather than a hardcoded constant. At the default
// (minimum) rate it is 330 (240 dust + 90 margin).
func P2AValue(dustRelayFeeSatPerKvB uint16) int64 {
	return DustThreshold(P2AScript(), dustRelayFeeSatPerKvB) + P2AMarginSat
}

// NonceScript returns the nonce OP_RETURN of output [2]: OP_RETURN <FLR\0 ‖ nonce>, with the
// nonce big-endian.
func NonceScript(nonce uint64) []byte {
	payload := binary.BigEndian.AppendUint64(append([]byte{}, flrPrefix...), nonce)
	return append([]byte{txscript.OP_RETURN, txscript.OP_DATA_12}, payload...)
}

// ReferenceScript returns the OP_RETURN that opens a payment group: OP_RETURN <reference>.
func ReferenceScript(reference [32]byte) []byte {
	return append([]byte{txscript.OP_RETURN, txscript.OP_DATA_32}, reference[:]...)
}

// Errors returned by CheckFeeBump, ParseNonce, CheckPrefix and Parse when the outputs do not follow
// the batch layout.
var (
	// ErrPrefix is returned by CheckPrefix, wrapped with the reason, when the outputs do not open
	// with the expected prefix.
	ErrPrefix = errors.New("the outputs do not open with the batch prefix")
	// ErrTooFewOutputs is returned when there are fewer than PrefixOutputs outputs.
	ErrTooFewOutputs = errors.New("transaction has fewer than the 3 prefix outputs")
	// ErrFeeBumpOutput is returned when output [1] does not pay P2AScript or holds a value outside
	// [0, P2AValue(dustRelayFeeSatPerKvB)].
	ErrFeeBumpOutput = errors.New("output[1] is not the P2A fee-bump output")
	// ErrNonceOpReturn is returned when output [2] is not a canonical
	// OP_RETURN <FLR\0><uint64 nonce>.
	ErrNonceOpReturn = errors.New("output[2] is not a valid Flare nonce OP_RETURN")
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

// Batch is a parsed PMW batch transaction.
type Batch struct {
	Nonce  uint64  // nonce from output [2]
	Groups []Group // payment groups in output order, from output [3]
	// Change holds the outputs paying the change script given to Parse, in transaction order.
	// It is empty when Parse is given no change script.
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

// CheckFeeBump checks output [1], the fee-bump output: it must pay P2AScript and hold at most
// P2AValue(dustRelayFeeSatPerKvB) satoshis. It returns ErrTooFewOutputs for fewer than
// PrefixOutputs outputs and ErrFeeBumpOutput, wrapped with the reason, when output [1] is not the
// fee-bump output.
func CheckFeeBump(outputs []Output, dustRelayFeeSatPerKvB uint16) error {
	if len(outputs) < PrefixOutputs {
		return ErrTooFewOutputs
	}
	out := outputs[feeBumpOutputIndex]
	if !bytes.Equal(out.PkScript, P2AScript()) {
		return fmt.Errorf("%w: it does not pay the P2A script", ErrFeeBumpOutput)
	}
	if maxValue := P2AValue(dustRelayFeeSatPerKvB); out.Value < 0 || out.Value > maxValue {
		return fmt.Errorf("%w: it holds %d sat, outside [0, %d]", ErrFeeBumpOutput, out.Value, maxValue)
	}
	return nil
}

// ParseNonce returns the batch nonce from output [2], OP_RETURN <FLR\0><uint64 big-endian>. It
// returns ErrTooFewOutputs for fewer than three outputs and ErrNonceOpReturn when output [2] is
// not a canonical nonce OP_RETURN.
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

// CheckPrefixLayout checks the three outputs every batch opens with, all but the fee-bump output's
// value: output [0] re-creates the anchor, paying anchorScript exactly account.MinAnchorValueSat;
// output [1] pays P2AScript; and output [2] is the nonce OP_RETURN carrying nonce. It returns
// ErrPrefix, wrapped with the reason and, when output [1] or output [2] is not the prefix's, with
// ErrFeeBumpOutput or ParseNonce's error too.
func CheckPrefixLayout(outputs []Output, anchorScript []byte, nonce uint64) error {
	if len(anchorScript) == 0 {
		return fmt.Errorf("%w: no anchor script to check output[0] against", ErrPrefix)
	}
	if len(outputs) < PrefixOutputs {
		return fmt.Errorf("%w: %w", ErrPrefix, ErrTooFewOutputs)
	}
	if !bytes.Equal(outputs[0].PkScript, anchorScript) {
		return fmt.Errorf("%w: output[0] does not pay the anchor", ErrPrefix)
	}
	if outputs[0].Value != account.MinAnchorValueSat {
		return fmt.Errorf("%w: output[0] holds %d sat; the anchor value is %d", ErrPrefix, outputs[0].Value, account.MinAnchorValueSat)
	}
	if !bytes.Equal(outputs[feeBumpOutputIndex].PkScript, P2AScript()) {
		return fmt.Errorf("%w: %w: it does not pay the P2A script", ErrPrefix, ErrFeeBumpOutput)
	}
	got, err := ParseNonce(outputs)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrPrefix, err)
	}
	if got != nonce {
		return fmt.Errorf("%w: output[2] carries nonce %d, want %d", ErrPrefix, got, nonce)
	}
	return nil
}

// CheckPrefix checks the three outputs every batch opens with: CheckPrefixLayout's checks, and
// that the fee-bump output holds at most P2AValue(dustRelayFeeSatPerKvB) satoshis (CheckFeeBump).
// It returns ErrPrefix, wrapped with the reason and, when CheckFeeBump or ParseNonce refused the
// outputs, with their error too.
func CheckPrefix(outputs []Output, anchorScript []byte, nonce uint64, dustRelayFeeSatPerKvB uint16) error {
	if err := CheckPrefixLayout(outputs, anchorScript, nonce); err != nil {
		return err
	}
	if err := CheckFeeBump(outputs, dustRelayFeeSatPerKvB); err != nil {
		return fmt.Errorf("%w: %w", ErrPrefix, err)
	}
	return nil
}

// Parse parses outputs into the batch nonce and payment groups. It checks the layout only, not
// the payments, and returns an error when the outputs do not follow it: the errors of
// ParseNonce, ErrOpReturnNotCanonical (wrapped with the output index) or ErrValueBeforeGroup.
//
// Every output after the prefix that pays changeScript goes to Batch.Change, wherever it
// appears. With an empty changeScript, change outputs stay in the last group.
func Parse(outputs []Output, changeScript []byte) (*Batch, error) {
	nonce, err := ParseNonce(outputs)
	if err != nil {
		return nil, err
	}

	b := &Batch{Nonce: nonce}
	curIdx := -1 // index in b.Groups of the open group, -1 before the first
	for i := PrefixOutputs; i < len(outputs); i++ {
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
