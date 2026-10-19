// Package multisig assembles the signatures of a wallet's k-of-n machines into
// a spendable Bitcoin transaction.
//
// Assembly is keyless: it uses only the finalized envelope, the wallet's
// published keys and the signatures the machines returned, so anyone may do it.
// Bitcoin signs each input separately, so a batch can be assembled only when
// every one of its inputs has k verified signatures.
package multisig

import (
	"bytes"
	"errors"
	"fmt"
	"slices"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/ecdsa"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/ethereum/go-ethereum/common/hexutil"

	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// ErrNotEnoughSignatures means some input has fewer than k verified signatures.
// Assemble joins it with the reasons any signatures for that input were left
// out. Callers wait and retry: signatures arrive from independent machines, and
// arriving late is ordinary.
var ErrNotEnoughSignatures = errors.New("not enough verified signatures")

// InputSignature is one machine's signature over one input.
//
// Its JSON form is also the per-input part of the response a TEE machine
// returns for a Bitcoin batch, so renaming, retagging or adding a field
// changes that wire format; a field that is not part of it must be tagged
// `json:"-"`.
type InputSignature struct {
	// Index is the input's position in the transaction.
	Index int `json:"index"`
	// Signature is DER, WITHOUT the trailing sighash-type byte: whether a
	// signature is SIGHASH_ALL is a property of how it is used, so the byte is
	// appended at assembly rather than carried.
	Signature hexutil.Bytes `json:"signature"`
	// PubKey is the compressed key that produced it, which is how the signature
	// is placed in the script's BIP-67 order.
	PubKey hexutil.Bytes `json:"pubKey"`
}

// Answer is one machine's reply for a whole batch.
type Answer struct {
	// Machine identifies the source, for error messages only. Assembly does not
	// trust it: a signature counts because it verifies, not because of who sent
	// it, so a machine claiming another's identity gains nothing.
	Machine    int
	Signatures []InputSignature
}

// Assemble builds the witness for every input and returns the signed
// transaction and its txid. The signer set comes from the envelope.
//
// Every signature is verified against its input's sighash. One whose key is not
// in the input's script, that does not parse or that does not verify is left
// out, so a faulty machine cannot stop k correct ones. An input left with fewer
// than k signatures fails with ErrNotEnoughSignatures.
func Assemble(env csp.Envelope, answers []Answer) (*wire.MsgTx, chainhash.Hash, error) {
	tx, err := env.Tx()
	if err != nil {
		return nil, chainhash.Hash{}, fmt.Errorf("decoding the proposal's transaction: %w", err)
	}
	if len(tx.TxIn) != len(env.Inputs) {
		return nil, chainhash.Hash{}, fmt.Errorf("transaction has %d inputs but the envelope describes %d",
			len(tx.TxIn), len(env.Inputs))
	}
	ins, err := env.InputScripts()
	if err != nil {
		return nil, chainhash.Hash{}, fmt.Errorf("deriving the input scripts: %w", err)
	}

	h := utils.NewWitnessSigHasher(tx)
	k := int(env.Threshold)
	for i, in := range env.Inputs {
		sigHash, err := h.SigHash(i, ins[i].WitnessScript, in.ValueSat)
		if err != nil {
			return nil, chainhash.Hash{}, err
		}
		bySlot, refused := verifiedSlots(i, sigHash, ins[i].Keys, answers)
		if len(bySlot) < k {
			short := fmt.Errorf("%w: input %d has %d, needs %d", ErrNotEnoughSignatures, i, len(bySlot), k)
			return nil, chainhash.Hash{}, errors.Join(append([]error{short}, refused...)...)
		}
		tx.TxIn[i].Witness = stack(bySlot, k, ins[i].WitnessScript, in.IsEscrow)
	}
	return tx, tx.TxHash(), nil
}

// verifiedSlots maps each verified signature over input i to the position of
// its key in the script, and returns the reason for every signature it left
// out.
//
// OP_CHECKMULTISIG walks signatures and public keys in lockstep, so the witness
// must order signatures by their key's slot, not by arrival.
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
				refused = append(refused, fmt.Errorf("machine %d input %d: signing key %s is not in the wallet's script",
					m.Machine, i, s.PubKey))
				continue
			}
			pub, err := btcec.ParsePubKey(s.PubKey)
			if err != nil {
				refused = append(refused, fmt.Errorf("machine %d input %d: parsing the signing key: %w", m.Machine, i, err))
				continue
			}
			sig, err := ecdsa.ParseDERSignature(s.Signature)
			if err != nil {
				refused = append(refused, fmt.Errorf("machine %d input %d: parsing the signature: %w", m.Machine, i, err))
				continue
			}
			if !sig.Verify(sigHash, pub) {
				refused = append(refused, fmt.Errorf("machine %d input %d: signature does not verify against the sighash",
					m.Machine, i))
				continue
			}

			// Serialize emits the low-S form, the only one standard relay
			// accepts. The machines return DER without the sighash type, so it
			// is appended here.
			bySlot[slot] = append(sig.Serialize(), byte(txscript.SigHashAll))
		}
	}
	return bySlot, refused
}

// stack builds one input's witness from exactly k signatures in key order: a
// plain k-of-n spend, or an escrow's timeout path.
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
	// The leading empty item is CHECKMULTISIG's off-by-one, which consensus
	// preserves.
	w := append(wire.TxWitness{nil}, sigs...)
	return append(w, script)
}
