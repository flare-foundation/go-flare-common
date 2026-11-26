package batch

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
)

const (
	// PrefixOutputs is the number of outputs before the payment groups: [0] the next anchor,
	// [1] the P2A fee-bump output and [2] the nonce OP_RETURN.
	PrefixOutputs = 3
	// anchorOutputIndex is the index of the output that re-creates the anchor.
	anchorOutputIndex = 0
	// feeBumpOutputIndex is the index of the P2A fee-bump output.
	feeBumpOutputIndex = 1
	// nonceOutputIndex is the index of the nonce OP_RETURN.
	nonceOutputIndex = 2
)

// Errors returned by CheckFeeBump, ParseNonce, CheckPrefixLayout and CheckPrefix when the outputs
// do not open with the batch prefix.
var (
	// ErrPrefix is returned by CheckPrefixLayout and CheckPrefix, wrapped with the reason, when the
	// outputs do not open with the expected prefix.
	ErrPrefix = errors.New("the outputs do not open with the batch prefix")
	// ErrTooFewOutputs is returned when there are fewer than PrefixOutputs outputs.
	ErrTooFewOutputs = errors.New("transaction has fewer than the 3 prefix outputs")
	// ErrFeeBumpOutput is returned when output [1] does not pay P2AScript or holds a value outside
	// [0, P2AValue(dustRelayFeeSatPerKvB)].
	ErrFeeBumpOutput = errors.New("output[1] is not the P2A fee-bump output")
	// ErrNonceOpReturn is returned when output [2] is not a canonical
	// OP_RETURN <FLR\0><uint64 nonce>.
	ErrNonceOpReturn = errors.New("output[2] is not a valid Flare nonce OP_RETURN")
)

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
// returns ErrTooFewOutputs for fewer than PrefixOutputs outputs and ErrNonceOpReturn when output
// [2] is not a canonical nonce OP_RETURN.
func ParseNonce(outputs []Output) (uint64, error) {
	if len(outputs) < PrefixOutputs {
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
	anchor := outputs[anchorOutputIndex]
	if !bytes.Equal(anchor.PkScript, anchorScript) {
		return fmt.Errorf("%w: output[0] does not pay the anchor", ErrPrefix)
	}
	if anchor.Value != account.MinAnchorValueSat {
		return fmt.Errorf("%w: output[0] holds %d sat; the anchor value is %d", ErrPrefix, anchor.Value, account.MinAnchorValueSat)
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
