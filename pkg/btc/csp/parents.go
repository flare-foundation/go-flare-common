package csp

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/wire"
	"github.com/ethereum/go-ethereum/accounts/abi"

	"github.com/flare-foundation/go-flare-common/pkg/abicoder"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// Parent transactions.
//
// An envelope declares each input's value (Input.ValueSat) because BIP-143
// signs over it, and nothing in the envelope proves it. BIP-143 binds each
// signature to its OWN input's value only, so a signer that signs input by
// input cannot add the values up from the signatures it gives, and a fee
// computed from declared values is only as good as whoever checked them. The
// FDC2 verifiers check them against their own nodes; a signer that keeps a
// validation of its own (a Core Vault custodian) has no node to check them
// against.
//
// The transactions the inputs spend from — the PARENTS — close that gap
// without a node and without trusting whoever serves them. A parent is named
// by its txid, the double SHA-256 of its non-witness serialization, and the
// envelope commits to every input's txid, so a parent that hashes to the
// input's txid is that transaction: its output at the input's vout states the
// value and the scriptPubKey the input spends. Nothing in a parent can be
// forged, only withheld. This is the reason PSBT carries a SegWit v0 input's
// full previous transaction (BIP-174 PSBT_IN_NON_WITNESS_UTXO).
//
// The parents travel BESIDE the package, not in it: the envelope's layout is
// the contract's, they add nothing the verifiers need, and their binding to
// the package is already transitive through the input txids. What they do not
// prove is that an output is unspent or confirmed — a signature over an input
// that does not exist, or no longer does, makes a transaction that cannot
// confirm, which is the protection BIP-143 already gives.

// MaxParentTxSize bounds one parent's non-witness serialization: no
// transaction's non-witness bytes can exceed a block's base size, a quarter of
// its 4,000,000 weight units.
const MaxParentTxSize = 1_000_000

// MaxParentBundleSize bounds a parent bundle: its whole canonical
// abi.encode(bytes[]) encoding, offsets, lengths and padding included, is at
// most 16 MiB. It is the one measurement every holder applies — the proposer
// that serves the bundle, the collector that mirrors it, the Core Vault
// collect backend and signer that check it — so a bundle one byte longer is
// refused everywhere, and a producer that built one could never have it
// served.
const MaxParentBundleSize = 16 << 20

// ErrParentBundle is a parent bundle that does not hold exactly the envelope's
// parents in canonical form. The fault is in the bundle, not the envelope: a
// consumer may fetch it again from another source. A bundle that does hold the
// parents but contradicts the envelope (CheckParents) is the envelope's fault
// and does not wrap it.
var ErrParentBundle = errors.New("the parent bundle does not hold the envelope's parent transactions")

// parentsArgument is bytes[]: the parents' non-witness serializations.
var parentsArgument = abi.Argument{Type: abiType("bytes[]")}

// PrevOut is the output an envelope input spends, as its parent states it.
type PrevOut struct {
	ValueSat uint64
	PkScript []byte
}

// ParentTxids are the distinct transactions the envelope's inputs spend from,
// in the order of their first spend — the order of a parent bundle. An input
// spending a second output of a transaction already listed adds nothing.
func (e Envelope) ParentTxids() []chainhash.Hash {
	seen := make(map[chainhash.Hash]bool, len(e.Inputs))
	out := make([]chainhash.Hash, 0, len(e.Inputs))
	for _, in := range e.Inputs {
		h := chainhash.Hash(in.Txid)
		if !seen[h] {
			seen[h] = true
			out = append(out, h)
		}
	}
	return out
}

// EncodeParents builds the envelope's parent bundle: abi.encode(bytes[]), one
// element per ParentTxids entry, in that order, each the parent's non-witness
// serialization. fetch returns a parent's raw transaction as bitcoind's
// getrawtransaction does — with or without witness data, which is dropped.
//
// The bundle is a function of the envelope alone, so its bytes, like the
// package's, never change under a given packageHash. It is checked with
// CheckParents before it is returned, so a producer never publishes a bundle
// a consumer refuses.
func (e Envelope) EncodeParents(fetch func(txid chainhash.Hash) ([]byte, error)) ([]byte, error) {
	txids := e.ParentTxids()
	parents := make([][]byte, len(txids))
	for i, txid := range txids {
		raw, err := fetch(txid)
		if err != nil {
			return nil, fmt.Errorf("fetching parent %s: %w", txid, err)
		}
		r := bytes.NewReader(raw)
		var tx wire.MsgTx
		if err := tx.Deserialize(r); err != nil {
			return nil, fmt.Errorf("decoding parent %s: %w", txid, err)
		}
		if r.Len() != 0 {
			return nil, fmt.Errorf("parent %s is followed by %d trailing bytes", txid, r.Len())
		}
		if got := tx.TxHash(); got != txid {
			return nil, fmt.Errorf("fetched transaction %s for parent %s", got, txid)
		}
		var buf bytes.Buffer
		if err := tx.SerializeNoWitness(&buf); err != nil {
			return nil, fmt.Errorf("serializing parent %s: %w", txid, err)
		}
		parents[i] = buf.Bytes()
	}
	bundle, err := abicoder.Encode(parentsArgument, parents)
	if err != nil {
		return nil, fmt.Errorf("encoding the parent bundle: %w", err)
	}
	if _, err := e.CheckParents(bundle); err != nil {
		return nil, err
	}
	return bundle, nil
}

// CheckParents holds a parent bundle to the envelope and returns, per input,
// the output it spends as the parent states it.
//
// The bundle must be at most MaxParentBundleSize bytes and the canonical
// encoding of exactly the envelope's parents in ParentTxids order, each in its canonical non-witness serialization and
// hashing to its txid; anything else wraps ErrParentBundle. Every input's
// output must then exist, carry the input's declared ValueSat, and pay the
// P2WSH of the witness script the input is signed over (InputScripts) — the
// wallet's k-of-n at the input's coordinates, or the escrow script. A
// disagreement there is the envelope's: its declared value or coordinates are
// not the coin it spends.
//
// Once it passes, InputSum, the fee and every SigHashes digest rest on values
// the parents prove, and every input is proven to be the wallet's own coin.
func (e Envelope) CheckParents(bundle []byte) ([]PrevOut, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}
	if len(bundle) > MaxParentBundleSize {
		return nil, fmt.Errorf("%w: %d bytes exceeds the %d-byte bound", ErrParentBundle, len(bundle), MaxParentBundleSize)
	}
	parents, err := abicoder.Decode[[][]byte](parentsArgument, bundle)
	if err != nil {
		return nil, fmt.Errorf("%w: decoding: %v", ErrParentBundle, err)
	}
	txids := e.ParentTxids()
	if len(parents) != len(txids) {
		return nil, fmt.Errorf("%w: %d transactions for %d parents", ErrParentBundle, len(parents), len(txids))
	}
	byTxid := make(map[chainhash.Hash]*wire.MsgTx, len(txids))
	for i, raw := range parents {
		tx, err := parseParent(raw, txids[i])
		if err != nil {
			return nil, fmt.Errorf("%w: parent %d: %v", ErrParentBundle, i, err)
		}
		byTxid[txids[i]] = tx
	}

	scripts, err := e.InputScripts()
	if err != nil {
		return nil, err
	}
	out := make([]PrevOut, len(e.Inputs))
	for i, in := range e.Inputs {
		parent := byTxid[chainhash.Hash(in.Txid)]
		if int64(in.Vout) >= int64(len(parent.TxOut)) {
			return nil, fmt.Errorf("input %d spends output %d of %s, which has %d outputs",
				i, in.Vout, chainhash.Hash(in.Txid), len(parent.TxOut))
		}
		o := parent.TxOut[in.Vout]
		if o.Value < 0 || uint64(o.Value) != in.ValueSat {
			return nil, fmt.Errorf("input %d declares %d sat, but %s:%d holds %d",
				i, in.ValueSat, chainhash.Hash(in.Txid), in.Vout, o.Value)
		}
		want, err := utils.P2WSHScript(scripts[i].WitnessScript)
		if err != nil {
			return nil, fmt.Errorf("input %d: building its P2WSH script: %w", i, err)
		}
		if !bytes.Equal(o.PkScript, want) {
			return nil, fmt.Errorf("input %d: %s:%d pays %x, not the script at the input's coordinates %x",
				i, chainhash.Hash(in.Txid), in.Vout, o.PkScript, want)
		}
		out[i] = PrevOut{ValueSat: in.ValueSat, PkScript: o.PkScript}
	}
	return out, nil
}

// parseParent parses one bundle element: the canonical non-witness
// serialization of the transaction txid names.
func parseParent(raw []byte, txid chainhash.Hash) (*wire.MsgTx, error) {
	if len(raw) > MaxParentTxSize {
		return nil, fmt.Errorf("%d bytes exceeds the %d-byte bound", len(raw), MaxParentTxSize)
	}
	r := bytes.NewReader(raw)
	var tx wire.MsgTx
	if err := tx.DeserializeNoWitness(r); err != nil {
		return nil, fmt.Errorf("decoding: %w", err)
	}
	if r.Len() != 0 {
		return nil, fmt.Errorf("followed by %d trailing bytes", r.Len())
	}
	// The txid hashes the re-serialization, so a non-minimal encoding of the
	// same transaction would pass the hash check; it is refused here, giving
	// each parent one byte string.
	var buf bytes.Buffer
	if err := tx.SerializeNoWitness(&buf); err != nil {
		return nil, fmt.Errorf("serializing: %w", err)
	}
	if !bytes.Equal(buf.Bytes(), raw) {
		return nil, errors.New("not in canonical non-witness serialization")
	}
	if got := tx.TxHash(); got != txid {
		return nil, fmt.Errorf("transaction %s is not %s", got, txid)
	}
	return &tx, nil
}
