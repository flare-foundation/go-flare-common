package feeref

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// BlockReader is the part of a bitcoind client that LoadWindow uses. Hashes are hex in display
// byte order, as the RPC takes and returns them.
type BlockReader interface {
	// FetchBlockHash returns the result of `getblockhash height`.
	FetchBlockHash(ctx context.Context, height uint32) (string, error)
	// FetchBlock returns the raw JSON result of `getblock hash 2`: the block with every
	// transaction decoded, including its fee.
	FetchBlock(ctx context.Context, hash string) (json.RawMessage, error)
}

// ErrNotOnChain is returned when the reader's block at the reference height is
// not the reference block.
var ErrNotOnChain = errors.New("reference block is not on the best chain")

// rpcBlock is the subset of `getblock hash 2` the window reads.
type rpcBlock struct {
	Hash              string  `json:"hash"`
	Height            *uint32 `json:"height"`
	PreviousBlockHash string  `json:"previousblockhash"`
	Tx                []struct {
		TxID  string       `json:"txid"`
		Fee   *json.Number `json:"fee"`
		Vsize uint64       `json:"vsize"`
	} `json:"tx"`
}

// parseBlock decodes a `getblock hash 2` result into a Block without its first transaction, the
// coinbase, and returns it with the previous block's hash in display order. Every other
// transaction must carry its fee, which a node without undo data for the block omits.
func parseBlock(raw []byte) (Block, string, error) {
	var rb rpcBlock
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&rb); err != nil {
		return Block{}, "", fmt.Errorf("decoding block: %w", err)
	}
	hash, err := utils.DisplayHexToInternal(rb.Hash)
	if err != nil {
		return Block{}, "", err
	}
	if rb.Height == nil {
		return Block{}, "", fmt.Errorf("block %s has no height", rb.Hash)
	}
	if len(rb.Tx) == 0 {
		return Block{}, "", fmt.Errorf("block %s has no coinbase", rb.Hash)
	}
	b := Block{Hash: hash, Height: *rb.Height}
	for _, tx := range rb.Tx[1:] {
		if tx.Fee == nil {
			return Block{}, "", fmt.Errorf("block %s: transaction %s has no fee", rb.Hash, tx.TxID)
		}
		fee, err := utils.ParseBTCAmount(tx.Fee.String())
		if err != nil {
			return Block{}, "", fmt.Errorf("block %s: transaction %s: %w", rb.Hash, tx.TxID, err)
		}
		if tx.Vsize == 0 {
			return Block{}, "", fmt.Errorf("block %s: transaction %s: %w", rb.Hash, tx.TxID, ErrZeroVsize)
		}
		if tx.Vsize > MaxTxVsize {
			return Block{}, "", fmt.Errorf("block %s: transaction %s: vsize %d: %w", rb.Hash, tx.TxID, tx.Vsize, ErrVsizeTooLarge)
		}
		b.Txs = append(b.Txs, TxSample{Fee: fee, Vsize: tx.Vsize})
	}
	return b, rb.PreviousBlockHash, nil
}

// LoadWindow reads the window of up to window blocks ending at the reference block (height,
// hash), newest first, with fewer blocks when height+1 < window. hash is in internal byte order,
// and window must be positive and at most MaxFeeReferenceWindowBlocks: the contract admits no
// wider window, so a wider ask is corrupt data, not a bigger job.
//
// It returns ErrNotOnChain when the reader's block at height is not hash. The other blocks are
// fetched by following previousblockhash from the reference block, so the window is one chain
// even if the node reorganizes between reads. A fetched block with an unexpected hash or height
// is an error.
func LoadWindow(ctx context.Context, r BlockReader, height uint32, hash [32]byte, window uint16) ([]Block, error) {
	if window == 0 {
		return nil, errors.New("empty window")
	}
	if window > MaxFeeReferenceWindowBlocks {
		return nil, fmt.Errorf("window of %d blocks is wider than the %d the contract admits", window, MaxFeeReferenceWindowBlocks)
	}
	want := utils.InternalToDisplayHex(hash)
	got, err := r.FetchBlockHash(ctx, height)
	if err != nil {
		return nil, fmt.Errorf("fetching the hash of block %d: %w", height, err)
	}
	if !strings.EqualFold(got, want) {
		return nil, fmt.Errorf("%w: height %d is %s, not %s", ErrNotOnChain, height, got, want)
	}

	blocks := make([]Block, 0, window)
	next := want
	for i := uint32(0); i < uint32(window) && i <= height; i++ {
		raw, err := r.FetchBlock(ctx, next)
		if err != nil {
			return nil, fmt.Errorf("fetching block %s: %w", next, err)
		}
		b, prev, err := parseBlock(raw)
		if err != nil {
			return nil, err
		}
		if !strings.EqualFold(utils.InternalToDisplayHex(b.Hash), next) || b.Height != height-i {
			return nil, fmt.Errorf("getblock %s returned block %s at height %d, want height %d",
				next, utils.InternalToDisplayHex(b.Hash), b.Height, height-i)
		}
		blocks = append(blocks, b)
		next = prev
	}
	return blocks, nil
}

// LoadReference returns R for the reference block (height, hash): Reference with floor over the
// window of window blocks that LoadWindow reads.
func LoadReference(ctx context.Context, r BlockReader, height uint32, hash [32]byte, window uint16, floor uint64) (uint64, error) {
	blocks, err := LoadWindow(ctx, r, height, hash, window)
	if err != nil {
		return 0, err
	}
	return Reference(blocks, floor)
}
