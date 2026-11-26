package csp

import (
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/wire"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// InputScript is the witness script and signer keys for spending one input of the envelope's
// transaction.
type InputScript struct {
	// WitnessScript is the input's witness script.
	WitnessScript []byte
	// SignerKeys are the public keys of the wallet's n signers derived at the input's Chain and
	// Index, one per signer, in the order the script lists them (BIP-67). The input's
	// signatures must follow this order. For an escrow input they are the timeout path's keys and
	// do not include the counterparty's key.
	SignerKeys [][]byte
}

// InputScripts derives every input's witness script and signer keys from the envelope's signer
// set: the k-of-n at the input's Chain and Index or, for an escrow input, the script of the escrow its
// SpentEscrows entry describes, whose timeout path is the k-of-n at (escrow.TimeoutChain,
// escrow.TimeoutIndex). It returns an error if an escrow input has no SpentEscrows entry. The
// signer set is parsed and derived to the account level once (account.WalletKeySet), whatever the
// input count.
func (e Envelope) InputScripts() ([]InputScript, error) {
	acct, err := e.accountKeys()
	if err != nil {
		return nil, err
	}
	k := int(e.Threshold)
	out := make([]InputScript, len(e.Inputs))
	spentEscrow := 0
	// Every escrow input is spent through the timeout path, so its keys are derived once, at the
	// first one.
	var timeoutKeys [][]byte
	for i, in := range e.Inputs {
		if in.EscrowCreatePosition != 0 {
			if spentEscrow >= len(e.SpentEscrows) {
				return nil, fmt.Errorf("input %d spends an escrow but the envelope carries %d spent escrow terms", i, len(e.SpentEscrows))
			}
			terms := e.SpentEscrows[spentEscrow]
			spentEscrow++
			if timeoutKeys == nil {
				if timeoutKeys, err = acct.Keys(escrow.TimeoutChain, escrow.TimeoutIndex); err != nil {
					return nil, fmt.Errorf("deriving the timeout path's keys for input %d: %w", i, err)
				}
			}
			script, err := escrow.Script(terms, timeoutKeys, k)
			if err != nil {
				return nil, fmt.Errorf("building the escrow script for input %d: %w", i, err)
			}
			out[i] = InputScript{WitnessScript: script, SignerKeys: timeoutKeys}
		} else {
			script, keys, err := acct.Script(account.Chain(in.Chain), in.Index)
			if err != nil {
				return nil, fmt.Errorf("deriving input %d (chain %d, index %d): %w", i, in.Chain, in.Index, err)
			}
			out[i] = InputScript{WitnessScript: script, SignerKeys: keys}
		}
	}
	return out, nil
}

// accountKeys returns the signer set's keys at AccountIndex, validated under the key parameters of
// the keys' coin.
func (e Envelope) accountKeys() (*account.AccountKeySet, error) {
	params, err := e.KeyParams()
	if err != nil {
		return nil, err
	}
	walletKeySet, err := account.NewWalletKeySet(e.PublicKeys, e.Threshold, params)
	if err != nil {
		return nil, fmt.Errorf("validating the signer set: %w", err)
	}
	acctKeySet, err := walletKeySet.AccountKeySet(e.AccountIndex)
	if err != nil {
		return nil, fmt.Errorf("deriving the account keys: %w", err)
	}
	return acctKeySet, nil
}

// SigHashes returns the BIP-143 SIGHASH_ALL digest of every input of tx, over its witness script
// in ins and its value in inputs. It returns an error unless tx, ins and inputs have one entry per
// input.
func SigHashes(tx *wire.MsgTx, ins []InputScript, inputs []Input) ([][]byte, error) {
	if tx == nil {
		return nil, errors.New("no transaction")
	}
	if len(tx.TxIn) != len(inputs) || len(ins) != len(inputs) {
		return nil, fmt.Errorf("%d transaction inputs, %d input scripts and %d inputs",
			len(tx.TxIn), len(ins), len(inputs))
	}
	h := utils.NewWitnessSigHasher(tx)
	out := make([][]byte, len(inputs))
	for i, in := range inputs {
		var err error
		if out[i], err = h.SigHash(i, ins[i].WitnessScript, in.ValueSat); err != nil {
			return nil, err
		}
	}
	return out, nil
}
