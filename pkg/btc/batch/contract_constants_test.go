package batch

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// contractConstant returns the named entry of the contracts' extracted constants
// (pkg/btc/testdata/contract_constants.json, written by abi_update.sh).
func contractConstant(t *testing.T, name string) uint64 {
	t.Helper()
	raw, err := os.ReadFile("../testdata/contract_constants.json")
	require.NoError(t, err)
	var all map[string]uint64
	require.NoError(t, json.Unmarshal(raw, &all))
	v, ok := all[name]
	require.True(t, ok, "constant %s is not among the contracts' extracted constants", name)
	return v
}

// TestContractConstants pins the package's mirror of a contract constant to the contracts' own
// value, so a change on the contracts side fails here at the first regeneration.
func TestContractConstants(t *testing.T) {
	require.EqualValues(t, contractConstant(t, "BTC_MIN_DUST_RELAY_FEE"), MinDustRelayFeeSatPerKvB)
}
