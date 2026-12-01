package batch

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/contracts/constants"
)

// TestContractConstants pins the package's mirror of a contract constant to the contracts' own
// value, so a change on the contracts side fails here at the first regeneration.
func TestContractConstants(t *testing.T) {
	want, err := constants.Value("BTC_MIN_DUST_RELAY_FEE")
	require.NoError(t, err)
	require.EqualValues(t, want, MinDustRelayFeeSatPerKvB)
}
