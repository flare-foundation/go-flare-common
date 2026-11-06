package batch

import (
	"bytes"
	"errors"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
)

// Status is a payment's status, as in the attestation's transactionStatus field.
type Status uint8

const (
	// StatusSuccess means the value outputs to the expected recipient sum to the expected amount.
	StatusSuccess Status = 0
	// StatusUndeliverable means the group pays nothing to the expected recipient (K=0), as for an
	// amount below the recipient's dust threshold. Match does not check the threshold; the caller
	// may, with DustThreshold.
	StatusUndeliverable Status = 1
	// StatusNotFound means no confirmed transaction or group matches the payment. Match returns
	// it only together with an error.
	StatusNotFound Status = 2
)

// Expected is the payment instruction a group is checked against. Recipient is the scriptPubKey
// of the instruction's recipient address (RecipientScript), empty when the address is unpayable.
type Expected struct {
	Reference []byte // payment reference
	Recipient []byte // recipient scriptPubKey
	Amount    int64  // amount to send, in satoshis
}

// RecipientScript returns the scriptPubKey that pays the recipient address addr on the network
// params, and whether addr is payable there. An address that does not decode, or that belongs to
// another network, is unpayable and gives a nil script. btcutil.DecodeAddress alone accepts a
// Bech32 address of any network, so the network is checked separately.
func RecipientScript(addr string, params *chaincfg.Params) ([]byte, bool) {
	a, err := btcutil.DecodeAddress(addr, params)
	if err != nil || !a.IsForNet(params) {
		return nil, false
	}
	script, err := txscript.PayToAddrScript(a)
	if err != nil {
		return nil, false
	}
	return script, true
}

// Errors returned by Match when a group contradicts its instruction.
var (
	// ErrReferenceMismatch is returned when the group's reference differs from the instruction's.
	ErrReferenceMismatch = errors.New("group reference does not match the instruction")
	// ErrAmountMismatch is returned when the group pays the recipient a positive amount other
	// than the instruction amount.
	ErrAmountMismatch = errors.New("value to recipient does not equal the instruction amount")
	// ErrValueOutOfRange is returned when an output value, or the sum paid to the recipient, is
	// negative or above btcutil.MaxSatoshi.
	ErrValueOutOfRange = errors.New("output value outside the valid satoshi range")
)

// Match checks a payment group against its instruction and returns the payment status and the
// amount received, in satoshis:
//
//   - A reference other than exp.Reference gives ErrReferenceMismatch.
//   - An output value, or the sum paid to exp.Recipient, outside [0, btcutil.MaxSatoshi] gives
//     ErrValueOutOfRange.
//   - Otherwise the values of the outputs paying exp.Recipient are summed and other outputs are
//     ignored. A sum of 0 gives StatusUndeliverable, a sum equal to exp.Amount gives
//     StatusSuccess, and any other sum gives ErrAmountMismatch.
//
// An error comes with StatusNotFound and a zero amount. An empty exp.Recipient matches no output,
// so the group is StatusUndeliverable. Change outputs in the group count as payments when
// exp.Recipient is the change script, so the caller must not pass that script as a recipient.
// Match does not compute dust thresholds.
func Match(g Group, exp Expected) (Status, int64, error) {
	if !bytes.Equal(g.Reference, exp.Reference) {
		return StatusNotFound, 0, ErrReferenceMismatch
	}
	// Values are checked before any status is returned, including Undeliverable.
	for _, o := range g.Outputs {
		if o.Value < 0 || o.Value > btcutil.MaxSatoshi {
			return StatusNotFound, 0, ErrValueOutOfRange
		}
	}
	if len(exp.Recipient) == 0 {
		return StatusUndeliverable, 0, nil
	}
	var received int64
	for _, o := range g.Outputs {
		if bytes.Equal(o.PkScript, exp.Recipient) {
			// Both terms are at most MaxSatoshi, so the sum cannot overflow an int64.
			received += o.Value
			if received > btcutil.MaxSatoshi {
				return StatusNotFound, 0, ErrValueOutOfRange
			}
		}
	}
	if received == 0 {
		return StatusUndeliverable, 0, nil
	}
	if received != exp.Amount {
		return StatusNotFound, 0, ErrAmountMismatch
	}
	return StatusSuccess, received, nil
}
