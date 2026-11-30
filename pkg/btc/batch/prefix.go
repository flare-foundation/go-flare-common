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

// Errors returned when the outputs do not open with the batch prefix: by ParseOutputs and
// ParsePayment, ParseNonceScript, CheckFeeBump and the Outputs methods CheckPrefixLayout and
// CheckPrefix.
var (
	// ErrPrefix is returned by Outputs.CheckPrefixLayout and Outputs.CheckPrefix, wrapped with the
	// reason, when the outputs do not open with the expected prefix.
	ErrPrefix = errors.New("the outputs do not open with the batch prefix")
	// ErrTooFewOutputs is returned by ParseOutputs and ParsePayment for fewer than PrefixOutputs
	// outputs.
	ErrTooFewOutputs = errors.New("transaction has fewer than the 3 prefix outputs")
	// ErrFeeBumpOutput is returned when output [1] does not pay P2AScript or holds a value outside
	// [0, FeeBumpValue(dustRelayFeeSatPerKvB)].
	ErrFeeBumpOutput = errors.New("output[1] is not the P2A fee-bump output")
	// ErrNonceOpReturn is returned when output [2] is not a canonical
	// OP_RETURN <FLR\0><uint64 nonce>.
	ErrNonceOpReturn = errors.New("output[2] is not a valid Flare nonce OP_RETURN")
)

// CheckFeeBump checks a fee-bump output, output [1] of a batch: it must pay P2AScript and hold at
// most FeeBumpValue(dustRelayFeeSatPerKvB) satoshis. It returns CheckDustRelayFee's error for a
// rate below the minimum and ErrFeeBumpOutput, wrapped with the reason, when out is not a fee-bump
// output.
func CheckFeeBump(out Output, dustRelayFeeSatPerKvB uint16) error {
	if err := CheckDustRelayFee(dustRelayFeeSatPerKvB); err != nil {
		return err
	}
	if err := checkFeeBumpScript(out); err != nil {
		return err
	}
	if maxValue := FeeBumpValue(dustRelayFeeSatPerKvB); out.Value < 0 || out.Value > maxValue {
		return fmt.Errorf("%w: it holds %d sat, outside [0, %d]", ErrFeeBumpOutput, out.Value, maxValue)
	}
	return nil
}

// checkFeeBumpScript returns ErrFeeBumpOutput, wrapped with the reason, unless out pays P2AScript.
func checkFeeBumpScript(out Output) error {
	if !bytes.Equal(out.PkScript, P2AScript()) {
		return fmt.Errorf("%w: it does not pay the P2A script", ErrFeeBumpOutput)
	}
	return nil
}

// ParseNonceScript returns the batch nonce a nonce OP_RETURN carries, OP_RETURN <FLR\0><uint64
// big-endian>. It returns ErrNonceOpReturn when pkScript is not a canonical nonce OP_RETURN.
func ParseNonceScript(pkScript []byte) (uint64, error) {
	data, ok, err := opReturnData(pkScript)
	if err != nil || !ok || len(data) != noncePayloadLen || !bytes.Equal(data[:len(flrPrefix)], flrPrefix) {
		return 0, ErrNonceOpReturn
	}
	return binary.BigEndian.Uint64(data[len(flrPrefix):]), nil
}

// CheckPrefixLayout checks the three outputs every batch opens with, all but the fee-bump output's
// value: output [0] re-creates the anchor, paying anchorScript exactly account.MinAnchorValueSat;
// output [1] pays P2AScript; and output [2] carries nonce. It returns ErrPrefix, wrapped with the
// reason and, when output [1] does not pay P2AScript, with ErrFeeBumpOutput too. Outputs too few
// to hold the prefix, or without a nonce OP_RETURN, ParseOutputs has already refused.
func (o *Outputs) CheckPrefixLayout(anchorScript []byte, nonce uint64) error {
	if len(anchorScript) == 0 {
		return fmt.Errorf("%w: no anchor script to check output[0] against", ErrPrefix)
	}
	if !bytes.Equal(o.Anchor.PkScript, anchorScript) {
		return fmt.Errorf("%w: output[0] does not pay the anchor", ErrPrefix)
	}
	if o.Anchor.Value != account.MinAnchorValueSat {
		return fmt.Errorf("%w: output[0] holds %d sat; the anchor value is %d", ErrPrefix, o.Anchor.Value, account.MinAnchorValueSat)
	}
	if err := checkFeeBumpScript(o.FeeBump); err != nil {
		return fmt.Errorf("%w: %w", ErrPrefix, err)
	}
	if o.Nonce != nonce {
		return fmt.Errorf("%w: output[2] carries nonce %d, want %d", ErrPrefix, o.Nonce, nonce)
	}
	return nil
}

// CheckPrefix checks the three outputs every batch opens with: CheckPrefixLayout's checks, and
// that the fee-bump output holds at most FeeBumpValue(dustRelayFeeSatPerKvB) satoshis
// (CheckFeeBump). It returns CheckDustRelayFee's error, not ErrPrefix, for a rate below the
// minimum. Otherwise it returns ErrPrefix, wrapped with the reason and, when CheckFeeBump refused
// the fee-bump output, with its error too.
func (o *Outputs) CheckPrefix(anchorScript []byte, nonce uint64, dustRelayFeeSatPerKvB uint16) error {
	if err := CheckDustRelayFee(dustRelayFeeSatPerKvB); err != nil {
		return err
	}
	if err := o.CheckPrefixLayout(anchorScript, nonce); err != nil {
		return err
	}
	if err := CheckFeeBump(o.FeeBump, dustRelayFeeSatPerKvB); err != nil {
		return fmt.Errorf("%w: %w", ErrPrefix, err)
	}
	return nil
}
