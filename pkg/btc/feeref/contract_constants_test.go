package feeref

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

// TestContractConstants pins the package's mirrors of the contracts' constants to the contracts'
// own values, so a change on the contracts side fails here at the first regeneration.
func TestContractConstants(t *testing.T) {
	require.EqualValues(t, contractConstant(t, "MAX_BIPS"), BIPS)
	require.EqualValues(t, contractConstant(t, "MAX_FEE_REFERENCE_BLOCKS"), MaxFeeReferenceWindowBlocks)
	require.EqualValues(t, contractConstant(t, "MAX_BLOCK_REFERENCE_AGE_BLOCKS"), MaxBlockReferenceAgeBlocks)
	require.EqualValues(t, contractConstant(t, "MAX_FEE_ESTIMATE_TARGET_BLOCKS"), MaxFeeEstimateTargetBlocks)
}
