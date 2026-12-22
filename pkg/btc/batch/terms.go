package batch

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"math/big"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
)

// ErrTerms is the error every refusal of CheckTerms wraps.
var ErrTerms = errors.New("the payment groups do not match the queue")

// QueuedPayment is what the queue holds for one payment of a batch: the terms queued under its
// id, and whether the channel nullified it.
type QueuedPayment struct {
	ID        uint64
	Recipient string // the queued address
	AmountSat int64
	Reference [32]byte
	Nullified bool
}

// TermsError is CheckTerms' refusal of one payment. Err wraps ErrTerms; the payment's id, its
// group's index and its recipient are fields.
type TermsError struct {
	Err       error
	PaymentID uint64
	Group     int
	Recipient string
}

// Error implements error.
func (e *TermsError) Error() string { return e.Err.Error() }

// Unwrap returns the wrapped error.
func (e *TermsError) Unwrap() error { return e.Err }

// CheckTerms holds a batch's payment groups (ParsePayment's, parsed with the change script) to
// the queue: group i to payments[i]. It returns the satoshis the batch pays out, the amounts of
// the payments its groups pay. It refuses, with an error wrapping ErrTerms:
//
//   - a group count other than len(payments): every payment keeps its group;
//   - a group Match refuses (reference, amount, value range);
//   - a nullified payment whose group has an output, whatever its recipient;
//   - for a payment not nullified, a recipient that does not decode on params (RecipientScript), and
//     one paying changeScript, which the group scan cannot tell from change;
//   - a group with an output to any script but its recipient's, an output below the recipient's
//     dust threshold, or more than maxOutputsPerPayment outputs;
//   - a payment the group leaves unpaid (K=0) when it is not nullified and its amount is at or
//     above the recipient's dust threshold.
//
// A nullified payment's recipient is not read, so nullifying a payment that cannot be delivered
// always clears it from the queue.
//
// One payment's refusal is a *TermsError, whose message names no identifier: the payment id,
// group and recipient are its fields.
func CheckTerms(groups []Group, payments []QueuedPayment, changeScript []byte, params *chaincfg.Params,
	dustRelayFeeSatPerKvB uint16, maxOutputsPerPayment uint32,
) (uint64, error) {
	if len(groups) != len(payments) {
		return 0, fmt.Errorf("%w: %d payment groups for %d payments; every payment keeps a group, K=0 when it is not delivered",
			ErrTerms, len(groups), len(payments))
	}
	var paid uint64
	for i, p := range payments {
		g := groups[i]
		if p.Nullified {
			if _, _, err := Match(g, Expected{Reference: p.Reference[:]}); err != nil {
				return 0, termsErr(p, i, "matching the group to the queue: %w", err)
			}
			if len(g.Outputs) > 0 {
				return 0, termsErr(p, i, "the payment is nullified but the group has %d outputs", len(g.Outputs))
			}
			continue
		}
		script, payable := RecipientScript(p.Recipient, params)
		if !payable {
			return 0, termsErr(p, i, "the recipient does not decode on this network")
		}
		if bytes.Equal(script, changeScript) {
			return 0, termsErr(p, i, "the recipient is the wallet's change address, which the group scan cannot tell from change")
		}
		status, received, err := Match(g, Expected{Reference: p.Reference[:], Recipient: script, Amount: p.AmountSat})
		if err != nil {
			return 0, termsErr(p, i, "matching the group to the queue: %w", err)
		}
		dust := DustThreshold(script, dustRelayFeeSatPerKvB)
		for _, o := range g.Outputs {
			if !bytes.Equal(o.PkScript, script) {
				return 0, termsErr(p, i, "the group pays an output to a script other than its recipient")
			}
			if o.Value < dust {
				return 0, termsErr(p, i, "the group has an output of %d sat, below the %d-sat dust threshold", o.Value, dust)
			}
		}
		if n := len(g.Outputs); uint64(n) > uint64(maxOutputsPerPayment) {
			return 0, termsErr(p, i, "the group pays in %d outputs, more than the %d a payment may", n, maxOutputsPerPayment)
		}
		if status == StatusSuccess {
			paid += uint64(received) // Match holds it to (0, btcutil.MaxSatoshi]
			continue
		}
		if p.AmountSat >= dust {
			return 0, termsErr(p, i, "the group pays nothing, but %d sat is deliverable and the payment is not nullified", p.AmountSat)
		}
	}
	return paid, nil
}

// termsErr returns the TermsError of payment p at group i.
func termsErr(p QueuedPayment, group int, format string, args ...any) error {
	return &TermsError{
		Err:       fmt.Errorf("%w: "+format, append([]any{ErrTerms}, args...)...),
		PaymentID: p.ID, Group: group, Recipient: p.Recipient,
	}
}

// Unpayable is the amount QueuedAmountSat reports for a queued amount that is negative or of
// more satoshis than exist. No group's outputs can sum to it, so such a payment matches only as
// undelivered, which a nullification licenses and nothing else does.
const Unpayable int64 = math.MaxInt64

// QueuedAmountSat is a queued payment's amount as QueuedPayment.AmountSat: 0 for nil, Unpayable
// below 0 or above btcutil.MaxSatoshi.
func QueuedAmountSat(amount *big.Int) int64 {
	if amount == nil {
		return 0
	}
	if amount.Sign() < 0 || !amount.IsInt64() || amount.Int64() > btcutil.MaxSatoshi {
		return Unpayable
	}
	return amount.Int64()
}
