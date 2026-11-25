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

// MaxParentTxSize is the largest non-witness serialization of one parent, in bytes, that
// CheckParents accepts: a block's base size, a quarter of its 4,000,000 weight units.
const MaxParentTxSize = 1_000_000

// MaxParentBundleSize is the largest parent bundle, in bytes, that CheckParents accepts (16 MiB),
// measured over the whole abi.encode(bytes[]) encoding including offsets, lengths and padding.
// EncodeParents does not return a larger bundle.
const MaxParentBundleSize = 16 << 20

// ErrParentBundle is wrapped by CheckParents' error when the bundle exceeds MaxParentBundleSize, is
// not canonically encoded, or does not hold exactly the envelope's parents in canonical non-witness
// serialization. It marks a fault in the bundle, not the envelope: when a parent contradicts an
// input's declared value or script, the error does not wrap it.
var ErrParentBundle = errors.New("the parent bundle does not hold the envelope's parent transactions")

// parentsArgument is the ABI type of a parent bundle, bytes[].
var parentsArgument = abi.Argument{Type: abicoder.MustNewType("bytes[]")}

// PrevOut is the output an envelope input spends, as its parent states it. ValueSat is in satoshis.
type PrevOut struct {
	ValueSat uint64
	PkScript []byte
}

// ParentTxids returns the distinct txids of the transactions the envelope's transaction spends, in
// the order of their first spend. This is the order of a parent bundle. It returns an error if the
// transaction does not parse.
func (e Envelope) ParentTxids() ([]chainhash.Hash, error) {
	tx, err := e.Tx()
	if err != nil {
		return nil, err
	}
	return parentTxids(tx), nil
}

// parentTxids returns the distinct txids of the transactions tx spends, in the order of their
// first spend.
func parentTxids(tx *wire.MsgTx) []chainhash.Hash {
	seen := make(map[chainhash.Hash]bool, len(tx.TxIn))
	out := make([]chainhash.Hash, 0, len(tx.TxIn))
	for _, in := range tx.TxIn {
		h := in.PreviousOutPoint.Hash
		if !seen[h] {
			seen[h] = true
			out = append(out, h)
		}
	}
	return out
}

// EncodeParents builds the envelope's parent bundle: the canonical abi.encode(bytes[]) of the
// non-witness serializations of the transactions its inputs spend, one element per ParentTxids
// entry and in that order.
//
// fetch returns a parent's raw transaction as bitcoind's getrawtransaction does, with or without
// witness data; witness data is dropped. It returns an error if fetch fails, or if a fetched
// transaction does not decode, has trailing bytes or has another txid. The bundle is checked with
// CheckParents before it is returned, and CheckParents' error is returned unwrapped.
func (e Envelope) EncodeParents(fetch func(txid chainhash.Hash) ([]byte, error)) ([]byte, error) {
	txids, err := e.ParentTxids()
	if err != nil {
		return nil, err
	}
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

// CheckParents checks a parent bundle against the envelope and returns, per input, the output it
// spends as its parent states it. The envelope must pass Validate.
//
// The bundle must be at most MaxParentBundleSize bytes and the canonical encoding of exactly the
// envelope's parents in ParentTxids order, each in its canonical non-witness serialization, at most
// MaxParentTxSize bytes and hashing to its txid; otherwise the error wraps ErrParentBundle. Each
// input's spent output must then exist, hold the input's declared ValueSat and pay the P2WSH of the
// input's witness script (InputScripts); otherwise the error does not wrap ErrParentBundle.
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
	// Validate parsed the transaction.
	tx, err := e.Tx()
	if err != nil {
		return nil, err
	}
	txids := parentTxids(tx)
	if len(parents) != len(txids) {
		return nil, fmt.Errorf("%w: %d transactions for %d parents", ErrParentBundle, len(parents), len(txids))
	}
	parentsByTxid := make(map[chainhash.Hash]*wire.MsgTx, len(txids))
	for i, raw := range parents {
		tx, err := parseParent(raw, txids[i])
		if err != nil {
			return nil, fmt.Errorf("%w: parent %d: %v", ErrParentBundle, i, err)
		}
		parentsByTxid[txids[i]] = tx
	}

	inputScripts, err := e.InputScripts()
	if err != nil {
		return nil, err
	}
	out := make([]PrevOut, len(e.Inputs))
	for i, in := range e.Inputs {
		op := tx.TxIn[i].PreviousOutPoint
		parent := parentsByTxid[op.Hash]
		if int64(op.Index) >= int64(len(parent.TxOut)) {
			return nil, fmt.Errorf("input %d spends output %d of %s, which has %d outputs",
				i, op.Index, op.Hash, len(parent.TxOut))
		}
		o := parent.TxOut[op.Index]
		if o.Value < 0 || uint64(o.Value) != in.ValueSat {
			return nil, fmt.Errorf("input %d declares %d sat, but %s holds %d", i, in.ValueSat, op, o.Value)
		}
		want, err := utils.P2WSHScript(inputScripts[i].WitnessScript)
		if err != nil {
			return nil, fmt.Errorf("input %d: building its P2WSH script: %w", i, err)
		}
		if !bytes.Equal(o.PkScript, want) {
			return nil, fmt.Errorf("input %d: %s pays %x, not %x, the P2WSH of the input's witness script",
				i, op, o.PkScript, want)
		}
		out[i] = PrevOut{ValueSat: in.ValueSat, PkScript: o.PkScript}
	}
	return out, nil
}

// parseParent parses one bundle element. raw must be at most MaxParentTxSize bytes and the
// canonical non-witness serialization of the transaction with the given txid.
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
	// The txid is computed over the re-serialization, so a non-minimal encoding would pass the
	// hash check; requiring the bytes to match gives each parent one encoding.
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
