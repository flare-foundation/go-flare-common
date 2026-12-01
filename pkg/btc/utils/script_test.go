package utils_test

import (
	"bytes"
	"crypto/sha256"
	"testing"

	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// TestP2WSHScript checks that P2WSHScript returns OP_0 and a 32-byte push of the witness
// script's SHA256.
func TestP2WSHScript(t *testing.T) {
	ws := []byte{txscript.OP_TRUE}
	h := sha256.Sum256(ws)
	got, err := utils.P2WSHScript(ws)
	require.NoError(t, err)
	require.Equal(t, append([]byte{txscript.OP_0, txscript.OP_DATA_32}, h[:]...), got)
}

// TestP2WSHAddress checks that P2WSHAddress returns, for each network, an address of that network
// that pays exactly P2WSHScript's script.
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

// TestAddMultisig checks that AddMultisig writes OP_k, the keys, OP_n and OP_CHECKMULTISIG, and
// pushes k and n above 16 as minimal script numbers.
func TestAddMultisig(t *testing.T) {
	key := bytes.Repeat([]byte{0x02}, 33)
	got, err := utils.AddMultisig(txscript.NewScriptBuilder(), 2, [][]byte{key, key, key}).Script()
	require.NoError(t, err)
	want := append(append(append(append([]byte{txscript.OP_2, txscript.OP_DATA_33}, key...), txscript.OP_DATA_33), key...), txscript.OP_DATA_33)
	want = append(append(want, key...), txscript.OP_3, txscript.OP_CHECKMULTISIG)
	require.Equal(t, want, got)

	keys := make([][]byte, 17)
	for i := range keys {
		keys[i] = key
	}
	got, err = utils.AddMultisig(txscript.NewScriptBuilder(), 17, keys).Script()
	require.NoError(t, err)
	require.Equal(t, []byte{txscript.OP_DATA_1, 17}, got[:2])
	require.Equal(t, []byte{txscript.OP_DATA_1, 17, txscript.OP_CHECKMULTISIG}, got[len(got)-3:])
}
