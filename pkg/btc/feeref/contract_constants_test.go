package feeref

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/internal/contracttest"
)

// TestContractConstants pins the package's mirrors of the contracts' constants to the contracts'
// own values, so a change on the contracts side fails here at the first regeneration.
func TestContractConstants(t *testing.T) {
	require.EqualValues(t, contracttest.Constant(t, "MAX_BIPS"), BIPS)
	require.EqualValues(t, contracttest.Constant(t, "MAX_FEE_REFERENCE_BLOCKS"), MaxFeeReferenceWindowBlocks)
	require.EqualValues(t, contracttest.Constant(t, "MAX_BLOCK_REFERENCE_AGE_BLOCKS"), MaxBlockReferenceAgeBlocks)
	require.EqualValues(t, contracttest.Constant(t, "MAX_FEE_ESTIMATE_TARGET_BLOCKS"), MaxFeeEstimateTargetBlocks)
}
