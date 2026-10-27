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

// AddMultisig writes OP_k, the keys, OP_n and OP_CHECKMULTISIG, with k and n
// above 16 as minimal script numbers rather than an opcode past OP_16.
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
