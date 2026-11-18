package batch

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestP2AValueDerivation pins the canonical P2A value: it is the P2A dust threshold at the live
// dust relay fee plus a fixed margin, so output[1] always clears dust — at any rate — by exactly
// P2AMarginSat, and the value tracks the on-chain BtcConsensusParams.dustRelayFeeSatPerKvB rather
// than a hardcoded constant.
//
// This is the single source of truth every off-chain component (proposer, verifier, signer, fee
// accounting) derives from. If the P2A script, the dust formula or the margin changes, this test
// fails first.
func TestP2AValueDerivation(t *testing.T) {
	// At any rate the value is dust + margin, and therefore strictly above dust.
	for _, rate := range []uint16{MinDustRelayFeeSatPerKvB, 4000, 5000, 10000} {
		dust := DustThreshold(P2AScript(), rate)
		assert.Equal(t, dust+P2AMarginSat, P2AValue(rate), "P2AValue at rate %d should be dust + margin", rate)
		assert.Greater(t, P2AValue(rate), dust, "P2AValue at rate %d must stay above dust", rate)
	}

	// The documented rationale at the default (minimum) rate: P2A dust is 240 sat, the margin is 90,
	// and the derived value is 330. A change here is a signal to re-examine the chosen values against
	// the spec.
	assert.Equal(t, int64(240), DustThreshold(P2AScript(), MinDustRelayFeeSatPerKvB), "P2A dust at the default rate should be 240 sat")
	assert.Equal(t, int64(90), int64(P2AMarginSat), "the P2A margin should be 90 sat")
	assert.EqualValues(t, 330, P2AValue(MinDustRelayFeeSatPerKvB), "the derived P2A value at the default rate should be 330 sat")
}
