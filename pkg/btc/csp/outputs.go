package csp

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/flare-foundation/go-flare-common/pkg/btc/batch"
)

// ErrNotConsolidation is returned by CheckConsolidation, wrapped with the reason, when the
// transaction does not merge the wallet's coins.
var ErrNotConsolidation = errors.New("the transaction is not a consolidation")

// CheckConsolidation checks that a transaction merges the wallet's coins, as a consolidation and a
// nullified escrow operation do: env declares no payments, and every output after the prefix pays
// changeScript, at least one and fewer than env has inputs. The prefix itself is
// batch.Outputs.CheckPrefix's. outputs are all of the transaction's outputs, in order.
// It returns ErrNotConsolidation, wrapped with the reason.
func CheckConsolidation(env Envelope, outputs []batch.Output, changeScript []byte) error {
	if env.PaymentCount != 0 {
		return fmt.Errorf("%w: it declares %d payments; a consolidation pays nobody", ErrNotConsolidation, env.PaymentCount)
	}
	if len(changeScript) == 0 {
		return fmt.Errorf("%w: no change script to check the outputs against", ErrNotConsolidation)
	}
	if len(outputs) < batch.PrefixOutputs {
		return fmt.Errorf("%w: %w", ErrNotConsolidation, batch.ErrTooFewOutputs)
	}
	change := 0
	for i := batch.PrefixOutputs; i < len(outputs); i++ {
		if !bytes.Equal(outputs[i].PkScript, changeScript) {
			return fmt.Errorf("%w: output %d pays a script that is not this wallet's change address", ErrNotConsolidation, i)
		}
		change++
	}
	if change == 0 {
		return fmt.Errorf("%w: it creates no output for the wallet", ErrNotConsolidation)
	}
	if change >= len(env.Inputs) {
		return fmt.Errorf("%w: %d inputs into %d outputs", ErrNotConsolidation, len(env.Inputs), change)
	}
	return nil
}

// PaymentGroups returns the number of payments the transaction makes as an instruction of the given
// kind: its payment groups, each opened by a reference OP_RETURN. A payment's outputs after the
// prefix are its groups and change (batch.ParsePayment); any other kind's own outputs, such as an
// escrow create's escrow, come before its first group (batch.ParseOutputs) and are not counted. It
// returns an error if the transaction does not parse or does not follow the layout.
func (e Envelope) PaymentGroups(kind uint8) (uint32, error) {
	tx, err := e.Tx()
	if err != nil {
		return 0, err
	}
	parse := batch.ParseOutputs
	if kind == KindPayment {
		parse = batch.ParsePayment
	}
	outputs, err := parse(batch.FromMsgTx(tx), nil)
	if err != nil {
		return 0, fmt.Errorf("parsing the batch layout: %w", err)
	}
	return uint32(len(outputs.Groups)), nil
}
