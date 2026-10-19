package utils_test

import (
	"bytes"
	"crypto/sha256"
	"testing"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// P2WSHScript is the witness-v0 program: OP_0, a 32-byte push, the script's
// SHA256.
func TestP2WSHScript(t *testing.T) {
	ws := []byte{txscript.OP_TRUE}
	h := sha256.Sum256(ws)
	got, err := utils.P2WSHScript(ws)
	require.NoError(t, err)
	require.Equal(t, append([]byte{txscript.OP_0, txscript.OP_DATA_32}, h[:]...), got)
}

// The address of a witness script is for the given network and pays exactly
// its scriptPubKey.
func TestP2WSHAddress(t *testing.T) {
	ws := []byte{txscript.OP_TRUE}
	want, err := utils.P2WSHScript(ws)
	require.NoError(t, err)
	for _, params := range []*chaincfg.Params{&chaincfg.MainNetParams, &chaincfg.TestNet3Params, &chaincfg.RegressionNetParams} {
		addr, err := utils.P2WSHAddress(ws, params)
		require.NoError(t, err, params.Name)
		require.True(t, addr.IsForNet(params), params.Name)
		got, err := txscript.PayToAddrScript(addr)
		require.NoError(t, err, params.Name)
		require.True(t, bytes.Equal(want, got), "%s: %s pays %x, want %x", params.Name, addr, got, want)
	}
}

// A v0 digest needs no other input's previous output: the hasher, which
// fetches none, gives the digests btcd computes from the real P2WSH prevouts.
func TestWitnessSigHasher(t *testing.T) {
	tx := wire.NewMsgTx(2)
	tx.AddTxIn(wire.NewTxIn(wire.NewOutPoint(&chainhash.Hash{0x01}, 0), nil, nil))
	tx.AddTxIn(wire.NewTxIn(wire.NewOutPoint(&chainhash.Hash{0x02}, 1), nil, nil))
	tx.AddTxOut(wire.NewTxOut(1_000, []byte{txscript.OP_TRUE}))
	scripts := [][]byte{{txscript.OP_TRUE}, {txscript.OP_1, txscript.OP_DROP, txscript.OP_TRUE}}
	values := []int64{5_000, 7_000}

	prevouts := txscript.NewMultiPrevOutFetcher(nil)
	for i, in := range tx.TxIn {
		pkScript, err := utils.P2WSHScript(scripts[i])
		require.NoError(t, err)
		prevouts.AddPrevOut(in.PreviousOutPoint, wire.NewTxOut(values[i], pkScript))
	}
	full := txscript.NewTxSigHashes(tx, prevouts)

	h := utils.NewWitnessSigHasher(tx)
	for i := range tx.TxIn {
		want, err := txscript.CalcWitnessSigHash(scripts[i], full, txscript.SigHashAll, tx, i, values[i])
		require.NoError(t, err)
		got, err := h.SigHash(i, scripts[i], uint64(values[i]))
		require.NoError(t, err)
		require.Equal(t, want, got, "input %d", i)
	}

	_, err := h.SigHash(2, scripts[0], 5_000)
	require.ErrorContains(t, err, "input 2 of a transaction with 2 inputs")
	_, err = h.SigHash(0, scripts[0], btcutil.MaxSatoshi+1)
	require.ErrorContains(t, err, "above the money supply")
}
