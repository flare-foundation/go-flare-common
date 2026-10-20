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
