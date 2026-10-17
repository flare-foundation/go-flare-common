package feeref

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/btcsuite/btcd/chaincfg/chainhash"
)

// BlockReader is the part of a bitcoind client the window needs. Hashes are in
// display order, as the RPC takes and returns them.
type BlockReader interface {
	// GetBlockHash is `getblockhash height`.
	GetBlockHash(ctx context.Context, height uint32) (string, error)
	// GetBlockVerbose is the raw JSON result of `getblock hash 2`.
	GetBlockVerbose(ctx context.Context, hash string) (json.RawMessage, error)
}

// ErrNotOnChain is returned when the reader's block at the reference height is
// not the reference block.
var ErrNotOnChain = errors.New("feeref: reference block is not on the best chain")

// DisplayHash is the RPC (display, byte-reversed) form of a hash in internal
// byte order — the order an envelope and a txid's bytes use.
func DisplayHash(internal [32]byte) string {
	return chainhash.Hash(internal).String()
}

// InternalHash is the internal byte order of a hash the RPC printed.
func InternalHash(display string) ([32]byte, error) {
	if len(display) != 2*chainhash.HashSize {
		return [32]byte{}, fmt.Errorf("feeref: block hash %q is not 32 bytes", display)
	}
	h, err := chainhash.NewHashFromStr(display)
	if err != nil {
		return [32]byte{}, fmt.Errorf("feeref: block hash %q: %w", display, err)
	}
	return *h, nil
}

// rpcBlock is the subset of `getblock hash 2` the window reads.
type rpcBlock struct {
	Hash              string  `json:"hash"`
	Height            *uint32 `json:"height"`
	PreviousBlockHash string  `json:"previousblockhash"`
	Tx                []struct {
		Txid  string       `json:"txid"`
		Fee   *json.Number `json:"fee"`
		Vsize uint64       `json:"vsize"`
	} `json:"tx"`
}

// ParseBlock reads a `getblock hash 2` result into a Block. The first
// transaction is the coinbase and is left out; every other transaction must
// carry its fee (a node without undo data for the block omits it, and then the
// block cannot be measured).
func ParseBlock(raw []byte) (Block, string, error) {
	var rb rpcBlock
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&rb); err != nil {
		return Block{}, "", fmt.Errorf("feeref: decoding block: %w", err)
	}
	hash, err := InternalHash(rb.Hash)
	if err != nil {
		return Block{}, "", err
	}
	if rb.Height == nil {
		return Block{}, "", fmt.Errorf("feeref: block %s has no height", rb.Hash)
	}
	if len(rb.Tx) == 0 {
		return Block{}, "", fmt.Errorf("feeref: block %s has no coinbase", rb.Hash)
	}
	b := Block{Hash: hash, Height: *rb.Height}
	for _, tx := range rb.Tx[1:] {
		if tx.Fee == nil {
			return Block{}, "", fmt.Errorf("feeref: block %s: transaction %s has no fee", rb.Hash, tx.Txid)
		}
		fee, err := ParseBTC(tx.Fee.String())
		if err != nil {
			return Block{}, "", fmt.Errorf("feeref: block %s: transaction %s: %w", rb.Hash, tx.Txid, err)
		}
		if tx.Vsize == 0 {
			return Block{}, "", fmt.Errorf("feeref: block %s: transaction %s: %w", rb.Hash, tx.Txid, ErrZeroVsize)
		}
		b.Txs = append(b.Txs, TxSample{Txid: strings.ToLower(tx.Txid), Fee: fee, Vsize: tx.Vsize})
	}
	return b, rb.PreviousBlockHash, nil
}

// LoadWindow reads the window of `window` blocks ending at the reference block
// (height, hash), newest first — fewer when the chain is shorter. hash is in
// internal byte order.
//
// The reader's block at height must be hash, else ErrNotOnChain. The rest of
// the window is the reference block's ancestors, followed by previousblockhash,
// so a reorg between two reads cannot mix two chains into one window.
func LoadWindow(ctx context.Context, r BlockReader, height uint32, hash [32]byte, window uint16) ([]Block, error) {
	if window == 0 {
		return nil, errors.New("feeref: empty window")
	}
	want := DisplayHash(hash)
	got, err := r.GetBlockHash(ctx, height)
	if err != nil {
		return nil, fmt.Errorf("feeref: getblockhash %d: %w", height, err)
	}
	if !strings.EqualFold(got, want) {
		return nil, fmt.Errorf("%w: height %d is %s, not %s", ErrNotOnChain, height, got, want)
	}

	blocks := make([]Block, 0, window)
	next := want
	for i := uint32(0); i < uint32(window) && i <= height; i++ {
		raw, err := r.GetBlockVerbose(ctx, next)
		if err != nil {
			return nil, fmt.Errorf("feeref: getblock %s: %w", next, err)
		}
		b, prev, err := ParseBlock(raw)
		if err != nil {
			return nil, err
		}
		if !strings.EqualFold(DisplayHash(b.Hash), next) || b.Height != height-i {
			return nil, fmt.Errorf("feeref: getblock %s returned block %s at height %d, want height %d",
				next, DisplayHash(b.Hash), b.Height, height-i)
		}
		blocks = append(blocks, b)
		next = prev
	}
	return blocks, nil
}

// LoadReference is R over the window ending at the reference block (height,
// hash), with the governed window size and floor.
func LoadReference(ctx context.Context, r BlockReader, height uint32, hash [32]byte, window uint16, floor uint64) (uint64, error) {
	blocks, err := LoadWindow(ctx, r, height, hash, window)
	if err != nil {
		return 0, err
	}
	return ReferenceOf(blocks, floor)
}
