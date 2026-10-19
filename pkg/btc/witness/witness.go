// Package witness assembles k machines' partial signatures into a spendable
// Bitcoin transaction.
//
// Assembly is keyless: it uses only the finalized envelope, the wallet's
// published keys and the signatures the machines returned, so anyone may do it.
// Bitcoin signs each input separately, so a batch can be assembled only when
// every one of its inputs has k verified signatures.
package witness

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/ecdsa"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/ethereum/go-ethereum/common/hexutil"

	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/flare-foundation/go-flare-common/pkg/btc/htlc"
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

// Wallet is what assembly needs to know about the signer set. All of it is
// public, and it is read out of the finalized envelope (WalletOf).
type Wallet struct {
	// ParentXpubs are the wallet's published keys, at the wallet level.
	ParentXpubs []string
	// Threshold is k in the k-of-n.
	Threshold int
	Params    *chaincfg.Params
}

// WalletOf reads the signer set out of the envelope: the keys and threshold the
// data providers checked against the registry, which are also the ones the
// machines signed under, and the key parameters of the coin the keys name
// (csp.Envelope.CoinType).
func WalletOf(env csp.Envelope) (Wallet, error) {
	params, err := env.KeyParams()
	if err != nil {
		return Wallet{}, err
	}
	return Wallet{ParentXpubs: env.XpubStrings(), Threshold: int(env.Threshold), Params: params}, nil
}

// Assemble builds the witness for every input and returns the signed
// transaction and its txid. The signer set comes from the envelope (WalletOf).
//
// Every signature is verified against its input's sighash. One whose key is not
// in the input's script, that does not parse or that does not verify is left
// out, so a faulty machine cannot stop k correct ones. An input left with fewer
// than k signatures fails with ErrNotEnoughSignatures.
func Assemble(env csp.Envelope, answers []Answer) (*wire.MsgTx, [32]byte, error) {
	var txid [32]byte

	w, err := WalletOf(env)
	if err != nil {
		return nil, txid, fmt.Errorf("reading the signer set: %w", err)
	}

	tx, err := csp.Tx(env)
	if err != nil {
		return nil, txid, fmt.Errorf("decoding the proposal's transaction: %w", err)
	}
	if len(tx.TxIn) != len(env.Inputs) {
		return nil, txid, fmt.Errorf("transaction has %d inputs but the envelope describes %d",
			len(tx.TxIn), len(env.Inputs))
	}
	if w.Threshold < 1 || w.Threshold > len(w.ParentXpubs) {
		return nil, txid, fmt.Errorf("threshold %d is not a k of %d", w.Threshold, len(w.ParentXpubs))
	}

	accountXpubs, err := account.DeriveXpubs(w.ParentXpubs, env.AccountIndex, w.Params)
	if err != nil {
		return nil, txid, fmt.Errorf("deriving account xpubs: %w", err)
	}

	scripts, sorted, err := inputScripts(env, w, accountXpubs)
	if err != nil {
		return nil, txid, err
	}

	// Prevouts for the BIP-143 sighash. Every input is one of this wallet's own
	// P2WSH outputs, so each scriptPubKey comes from its own derivation rather
	// than from a lookup.
	prevouts := txscript.NewMultiPrevOutFetcher(nil)
	for i, in := range env.Inputs {
		pk, perr := P2WSH(scripts[i])
		if perr != nil {
			return nil, txid, fmt.Errorf("scriptPubKey for input %d: %w", i, perr)
		}
		prevouts.AddPrevOut(tx.TxIn[i].PreviousOutPoint, wire.NewTxOut(int64(in.ValueSat), pk))
	}
	sigHashes := txscript.NewTxSigHashes(tx, prevouts)

	for i, in := range env.Inputs {
		sighash, herr := txscript.CalcWitnessSigHash(
			scripts[i], sigHashes, txscript.SigHashAll, tx, i, int64(in.ValueSat))
		if herr != nil {
			return nil, txid, fmt.Errorf("sighash for input %d: %w", i, herr)
		}

		bySlot, refused := verifiedSlots(i, sighash, sorted[i], answers)
		if len(bySlot) < w.Threshold {
			short := fmt.Errorf("%w: input %d has %d, needs %d",
				ErrNotEnoughSignatures, i, len(bySlot), w.Threshold)
			return nil, txid, errors.Join(append([]error{short}, refused...)...)
		}

		tx.TxIn[i].Witness = stack(bySlot, w.Threshold, scripts[i], in.IsEscrow)
	}

	return tx, [32]byte(tx.TxHash()), nil
}

// inputScripts is the witness script and the BIP-67 key order for each input.
func inputScripts(env csp.Envelope, w Wallet, accountXpubs []string) ([][]byte, [][][]byte, error) {
	scripts := make([][]byte, len(env.Inputs))
	sorted := make([][][]byte, len(env.Inputs))

	for i, in := range env.Inputs {
		if in.IsEscrow {
			// The escrow's TIMEOUT branch. Its quorum is this wallet's own
			// k-of-n at the fixed timeout coordinates, so the key ORDER — which
			// decides where each signature sits — comes from the same
			// derivation an ordinary input uses. Only the script differs.
			chain, index := account.Chain(csp.EscrowTimeoutChain), csp.EscrowTimeoutIndex
			script, _, err := htlc.ForWallet(w.ParentXpubs, env.AccountIndex, w.Threshold, htlc.Terms{
				PreimageHash:    env.Escrow.PreimageHash,
				CustodianPubKey: env.Escrow.CounterpartyPubKey,
				Timeout:         int64(env.Escrow.ExpiresAt),
				Chain:           chain,
				Index:           index,
			}, w.Params)
			if err != nil {
				return nil, nil, fmt.Errorf("rebuilding the escrow script for input %d: %w", i, err)
			}
			_, _, pubs, err := account.Derive(accountXpubs, w.Threshold, chain, index, w.Params)
			if err != nil {
				return nil, nil, fmt.Errorf("deriving the escrow's keys for input %d: %w", i, err)
			}
			scripts[i], sorted[i] = script, pubs
			continue
		}

		_, script, pubs, err := account.Derive(
			accountXpubs, w.Threshold, account.Chain(in.Chain), in.Index, w.Params)
		if err != nil {
			return nil, nil, fmt.Errorf("deriving input %d (chain %d, index %d): %w", i, in.Chain, in.Index, err)
		}
		scripts[i], sorted[i] = script, pubs
	}
	return scripts, sorted, nil
}

// verifiedSlots maps each verified signature over input i to the position of
// its key in the script, and returns the reason for every signature it left
// out.
//
// OP_CHECKMULTISIG walks signatures and public keys in lockstep, so the witness
// must order signatures by their key's slot, not by arrival.
func verifiedSlots(i int, sighash []byte, keys [][]byte, answers []Answer) (map[int][]byte, []error) {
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
			if !sig.Verify(sighash, pub) {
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

// stack builds one input's witness: the CHECKMULTISIG dummy, exactly k
// signatures in key order, an OP_ELSE selector for an escrow, then the script.
func stack(bySlot map[int][]byte, k int, script []byte, isEscrow bool) wire.TxWitness {
	slots := make([]int, 0, len(bySlot))
	for s := range bySlot {
		slots = append(slots, s)
	}
	slices.Sort(slots)
	slots = slots[:k] // exactly k: a witness with extras fails CHECKMULTISIG

	// The leading empty item is CHECKMULTISIG's off-by-one, which consensus
	// preserves.
	w := wire.TxWitness{nil}
	for _, s := range slots {
		w = append(w, bySlot[s])
	}
	if isEscrow {
		// The escrow script branches on OP_IF, so the witness must SELECT a
		// branch: an empty item is false and takes OP_ELSE, the timeout path.
		// Without it the interpreter runs the hash path, demands a preimage the
		// wallet does not have, and the spend fails with signatures that were
		// all perfectly valid.
		w = append(w, nil)
	}
	return append(w, script)
}

// P2WSH is the witness-v0 scriptPubKey committing to a witness script.
func P2WSH(witnessScript []byte) ([]byte, error) {
	h := sha256.Sum256(witnessScript)
	return txscript.NewScriptBuilder().AddOp(txscript.OP_0).AddData(h[:]).Script()
}

// Serialize is the wire form to hand to sendrawtransaction.
func Serialize(tx *wire.MsgTx) ([]byte, error) {
	var buf bytes.Buffer
	if err := tx.Serialize(&buf); err != nil {
		return nil, fmt.Errorf("serializing the signed transaction: %w", err)
	}
	return buf.Bytes(), nil
}
