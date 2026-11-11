// Package multisig assembles the signatures of a wallet's k-of-n signers into
// a signed Bitcoin transaction. Assembly needs no private keys: only the
// finalized envelope, which carries the wallet's published keys, and the
// signers' signatures. A transaction is assembled only when every one of its
// inputs has k verified signatures.
package multisig

import (
	"bytes"
	"errors"
	"fmt"
	"slices"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/ecdsa"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/ethereum/go-ethereum/common/hexutil"

	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
)

// ErrNotEnoughSignatures is returned by Assemble when an input has fewer than k
// verified signatures. Assemble joins it with the reasons any signatures for
// that input were left out.
var ErrNotEnoughSignatures = errors.New("not enough verified signatures")

// InputSignature is one signer's signature over one input.
//
// Its JSON form is the per-input part of a TEE machine's response for a
// Bitcoin batch, so renaming, retagging or adding a field changes that wire
// format.
type InputSignature struct {
	// Index is the input's position in the transaction.
	Index int `json:"index"`
	// Signature is DER without the trailing sighash-type byte, which Assemble
	// appends.
	Signature hexutil.Bytes `json:"signature"`
	// PubKey is the compressed key that produced the signature. Assemble uses
	// it to place the signature in the script's key order.
	PubKey hexutil.Bytes `json:"pubKey"`
}

// Answer is one signer's signatures for a whole batch.
type Answer struct {
	// Signer identifies the signer in error messages only. Assemble does not
	// otherwise use it: a signature counts only if it verifies.
	Signer     int
	Signatures []InputSignature
}

// Assemble builds the witness of every input and returns the signed
// transaction. The transaction and the signer set come from the envelope, and
// the txid is the envelope's (csp.Envelope.TxID). An escrow input is spent
// through the escrow's timeout path.
//
// Every signature is verified against its input's sighash. One whose key is not
// in the input's script, that does not parse or that does not verify is left
// out, so k valid signatures assemble whatever the others are. If an input has
// fewer than k verified signatures, Assemble returns ErrNotEnoughSignatures.
func Assemble(env csp.Envelope, answers []Answer) (*wire.MsgTx, error) {
	tx, err := env.Tx()
	if err != nil {
		return nil, fmt.Errorf("decoding the proposal's transaction: %w", err)
	}
	// SigHashes fails unless the transaction has one input per envelope input,
	// so every index below names the same input in both.
	sigHashes, err := env.SigHashes()
	if err != nil {
		return nil, fmt.Errorf("computing the input sighashes: %w", err)
	}
	ins, err := env.InputScripts()
	if err != nil {
		return nil, fmt.Errorf("deriving the input scripts: %w", err)
	}

	k := int(env.Threshold)
	for i, in := range env.Inputs {
		bySlot, refused := verifiedSlots(i, sigHashes[i], ins[i].SignerKeys, answers)
		if len(bySlot) < k {
			short := fmt.Errorf("%w: input %d has %d, needs %d", ErrNotEnoughSignatures, i, len(bySlot), k)
			return nil, errors.Join(append([]error{short}, refused...)...)
		}
		tx.TxIn[i].Witness = stack(bySlot, k, ins[i].WitnessScript, in.EscrowCreatePosition != 0)
	}
	return tx, nil
}

// verifiedSlots maps each verified signature over input i, with SIGHASH_ALL
// appended, to the position of its key in keys, and returns the reason for
// every signature over input i it left out. The witness must order signatures
// by that position, since OP_CHECKMULTISIG matches signatures to keys in order.
func verifiedSlots(i int, sigHash []byte, keys [][]byte, answers []Answer) (map[int][]byte, []error) {
	bySlot := map[int][]byte{}
	var refused []error

	for _, m := range answers {
		for _, s := range m.Signatures {
			if s.Index != i {
				continue
			}

			slot := slices.IndexFunc(keys, func(k []byte) bool { return bytes.Equal(k, s.PubKey) })
			if slot < 0 {
				refused = append(refused, fmt.Errorf("signer %d input %d: signing key %s is not in the wallet's script",
					m.Signer, i, s.PubKey))
				continue
			}
			pub, err := btcec.ParsePubKey(s.PubKey)
			if err != nil {
				refused = append(refused, fmt.Errorf("signer %d input %d: parsing the signing key: %w", m.Signer, i, err))
				continue
			}
			sig, err := ecdsa.ParseDERSignature(s.Signature)
			if err != nil {
				refused = append(refused, fmt.Errorf("signer %d input %d: parsing the signature: %w", m.Signer, i, err))
				continue
			}
			if !sig.Verify(sigHash, pub) {
				refused = append(refused, fmt.Errorf("signer %d input %d: signature does not verify against the sighash",
					m.Signer, i))
				continue
			}

			// Serialize emits the low-S form, which standard relay requires.
			bySlot[slot] = append(sig.Serialize(), byte(txscript.SigHashAll))
		}
	}
	return bySlot, refused
}

// stack builds one input's witness from the first k signatures in key order: a
// plain k-of-n spend, or an escrow's timeout path when isEscrow is set.
func stack(bySlot map[int][]byte, k int, script []byte, isEscrow bool) wire.TxWitness {
	slots := make([]int, 0, len(bySlot))
	for s := range bySlot {
		slots = append(slots, s)
	}
	slices.Sort(slots)
	sigs := make([][]byte, 0, k)
	for _, s := range slots[:k] { // exactly k: a witness with extras fails CHECKMULTISIG
		sigs = append(sigs, bySlot[s])
	}

	if isEscrow {
		return escrow.TimeoutPathWitness(sigs, script)
	}
	// The leading empty item is OP_CHECKMULTISIG's dummy element.
	w := append(wire.TxWitness{nil}, sigs...)
	return append(w, script)
}
