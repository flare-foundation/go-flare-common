package feeref

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/contracts/constants"
)

// TestContractConstants pins the package's mirrors of the contracts' constants to the contracts'
// own values, so a change on the contracts side fails here at the first regeneration.
func TestContractConstants(t *testing.T) {
	tests := []struct {
		name string
		got  uint64
	}{
		{"MAX_BIPS", BIPS},
		{"MAX_FEE_REFERENCE_BLOCKS", MaxFeeReferenceWindowBlocks},
		{"MAX_BLOCK_REFERENCE_AGE_BLOCKS", MaxBlockReferenceAgeBlocks},
		{"MAX_FEE_ESTIMATE_TARGET_BLOCKS", MaxFeeEstimateTargetBlocks},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			want, err := constants.Value(tc.name)
			require.NoError(t, err)
			require.Equal(t, want, tc.got)
		})
	}
}
