package csp

import (
	"fmt"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// InputScript is what spending one input of the envelope's transaction
// takes: the input's witness script, and the public keys of its k-of-n in the
// order the script lists them, which is the order its signatures must take.
type InputScript struct {
	WitnessScript []byte
	Keys          [][]byte
}

// InputScripts derives every input's witness script from the envelope's
// signer set: the k-of-n at the input's coordinates or, for an escrow input,
// the escrow script whose timeout path is the k-of-n at (escrow.TimeoutChain,
// escrow.TimeoutIndex).
func (e Envelope) InputScripts() ([]InputScript, error) {
	params, err := e.KeyParams()
	if err != nil {
		return nil, err
	}
	accountXpubs, err := account.DeriveXpubs(e.XpubStrings(), e.AccountIndex, params)
	if err != nil {
		return nil, fmt.Errorf("deriving the account keys: %w", err)
	}
	k := int(e.Threshold)
	out := make([]InputScript, len(e.Inputs))
	for i, in := range e.Inputs {
		// An escrow input is spent through the escrow's timeout path, whose
		// keys are the wallet's k-of-n at the timeout coordinates: the same
		// keys, and so the same signature order, as a plain input there.
		chain, index := account.Chain(in.Chain), in.Index
		if in.IsEscrow {
			chain, index = escrow.TimeoutChain, escrow.TimeoutIndex
		}
		_, script, keys, err := account.Derive(accountXpubs, k, chain, index, params)
		if err != nil {
			return nil, fmt.Errorf("deriving input %d (chain %d, index %d): %w", i, chain, index, err)
		}
		if in.IsEscrow {
			if script, err = escrow.Script(e.Escrow, keys, k); err != nil {
				return nil, fmt.Errorf("building the escrow script for input %d: %w", i, err)
			}
		}
		out[i] = InputScript{WitnessScript: script, Keys: keys}
	}
	return out, nil
}

// SigHashes returns the BIP-143 SIGHASH_ALL digest of every input of the
// envelope's transaction, over the input's witness script (InputScripts) and
// value.
func (e Envelope) SigHashes() ([][]byte, error) {
	tx, err := e.Tx()
	if err != nil {
		return nil, err
	}
	if len(tx.TxIn) != len(e.Inputs) {
		return nil, fmt.Errorf("transaction spends %d inputs but the envelope describes %d", len(tx.TxIn), len(e.Inputs))
	}
	ins, err := e.InputScripts()
	if err != nil {
		return nil, err
	}
	h := utils.NewWitnessSigHasher(tx)
	out := make([][]byte, len(e.Inputs))
	for i, in := range e.Inputs {
		if out[i], err = h.SigHash(i, ins[i].WitnessScript, in.ValueSat); err != nil {
			return nil, err
		}
	}
	return out, nil
}
