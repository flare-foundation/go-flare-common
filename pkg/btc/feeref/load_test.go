package feeref

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeChain is a BlockReader that answers getblockhash and getblock 2 from blocks held as RPC
// JSON.
type fakeChain struct {
	byHeight map[uint32]string
	byHash   map[string]string
}

func (c *fakeChain) FetchBlockHash(_ context.Context, h uint32) (string, error) {
	hash, ok := c.byHeight[h]
	if !ok {
		return "", fmt.Errorf("Block height out of range")
	}
	return hash, nil
}

func (c *fakeChain) FetchBlock(_ context.Context, hash string) (json.RawMessage, error) {
	raw, ok := c.byHash[hash]
	if !ok {
		return nil, fmt.Errorf("Block not found")
	}
	return json.RawMessage(raw), nil
}

func displayOf(height uint32) string { return fmt.Sprintf("%064x", 0xb10c0000+height) }

// newChain returns a chain of heights 0 to len(fees)-1 in which block h holds a coinbase and one
// 100-vbyte transaction per fee in fees[h].
func newChain(fees [][]string) *fakeChain {
	c := &fakeChain{byHeight: map[uint32]string{}, byHash: map[string]string{}}
	for i, fs := range fees {
		h := uint32(i)
		txs := []string{`{"txid":"` + strings.Repeat("c", 64) + `","vsize":120}`}
		for j, f := range fs {
			txs = append(txs, fmt.Sprintf(`{"txid":"%064x","fee":%s,"vsize":100}`, j+1, f))
		}
		prev := ""
		if h > 0 {
			prev = `,"previousblockhash":"` + displayOf(h-1) + `"`
		}
		c.byHeight[h] = displayOf(h)
		c.byHash[displayOf(h)] = fmt.Sprintf(`{"hash":"%s","height":%d%s,"tx":[%s]}`,
			displayOf(h), h, prev, strings.Join(txs, ","))
	}
	return c
}

func internalOf(t *testing.T, height uint32) [32]byte {
	t.Helper()
	h, err := utils.DisplayHexToInternal(displayOf(height))
	require.NoError(t, err)
	return h
}

func TestLoadReference(t *testing.T) {
	// Medians by height: 1000, 2000, none, 5000, 3000, 4000.
	chain := newChain([][]string{
		{"0.00000100"},
		{"0.00000200"},
		{},
		{"0.00000500"},
		{"0.00000300", "0.00000300"},
		{"0.00000400"},
	})
	ctx := context.Background()

	r, err := LoadReference(ctx, chain, 5, internalOf(t, 5), 3, 1000)
	require.NoError(t, err)
	assert.Equal(t, uint64(4000), r, "medians 5000, 3000, 4000")

	r, err = LoadReference(ctx, chain, 5, internalOf(t, 5), 4, 1000)
	require.NoError(t, err)
	assert.Equal(t, uint64(4000), r, "the block without a sample is left out")

	blocks, err := LoadWindow(ctx, chain, 2, internalOf(t, 2), 6)
	require.NoError(t, err)
	require.Len(t, blocks, 3, "the window stops at genesis")
	assert.Equal(t, []uint32{2, 1, 0}, []uint32{blocks[0].Height, blocks[1].Height, blocks[2].Height})
	assert.Empty(t, blocks[0].Txs, "the coinbase is not a sample")
}

func TestLoadWindowRefusesAnotherBlock(t *testing.T) {
	chain := newChain([][]string{{"0.00000100"}, {"0.00000200"}})
	_, err := LoadWindow(context.Background(), chain, 1, internalOf(t, 0), 2)
	require.ErrorIs(t, err, ErrNotOnChain)
}

func TestLoadWindowRefusesAMismatchedBlock(t *testing.T) {
	chain := newChain([][]string{{"0.00000100"}, {"0.00000200"}})
	// The node returns block 0's body for block 1's hash.
	chain.byHash[displayOf(1)] = chain.byHash[displayOf(0)]
	_, err := LoadWindow(context.Background(), chain, 1, internalOf(t, 1), 2)
	require.Error(t, err)
}

func TestParseBlock(t *testing.T) {
	hash := displayOf(7)
	for name, body := range map[string]string{
		"a fee without its exact decimal": `[{"txid":"cb","vsize":1},{"txid":"01","fee":1.5e-05,"vsize":100}]`,
		"a transaction without a fee":     `[{"txid":"cb","vsize":1},{"txid":"01","vsize":100}]`,
		"a negative fee":                  `[{"txid":"cb","vsize":1},{"txid":"01","fee":-0.00000100,"vsize":100}]`,
		"a zero vsize":                    `[{"txid":"cb","vsize":1},{"txid":"01","fee":0.00000100,"vsize":0}]`,
		"a vsize over the consensus max":  `[{"txid":"cb","vsize":1},{"txid":"01","fee":0.00000100,"vsize":1000001}]`,
		"no coinbase":                     `[]`,
	} {
		_, _, err := parseBlock(fmt.Appendf(nil, `{"hash":"%s","height":7,"tx":%s}`, hash, body))
		assert.Error(t, err, name)
	}

	_, _, err := parseBlock(fmt.Appendf(nil, `{"hash":"%s","tx":[{"txid":"cb"}]}`, hash))
	assert.Error(t, err, "no height")

	b, prev, err := parseBlock(fmt.Appendf(nil,
		`{"hash":"%s","height":7,"previousblockhash":"%s","tx":[{"txid":"cb","vsize":1},{"txid":"AB","fee":0.00001410,"vsize":141}]}`,
		hash, displayOf(6)))
	require.NoError(t, err)
	assert.Equal(t, displayOf(6), prev)
	assert.Equal(t, uint32(7), b.Height)
	assert.Equal(t, []TxSample{{Fee: 1410, Vsize: 141}}, b.Txs)
}

// TestLoadWindowRefusesAWindowPastTheBound checks that a window wider than the contract admits is
// refused before any block is fetched: the empty chain errors on any fetch, so the bound's error
// proves none happened.
func TestLoadWindowRefusesAWindowPastTheBound(t *testing.T) {
	_, err := LoadWindow(context.Background(), &fakeChain{}, 0, internalOf(t, 0), MaxFeeReferenceWindowBlocks+1)
	require.ErrorContains(t, err, "wider than")
}
