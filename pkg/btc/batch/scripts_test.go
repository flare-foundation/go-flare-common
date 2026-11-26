package batch

import (
	"encoding/binary"
	"testing"

	"github.com/btcsuite/btcd/txscript"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// nonceScript builds the nonce OP_RETURN with txscript.NullDataScript, independently of
// NonceScript.
func nonceScript(t *testing.T, nonce uint64) []byte {
	t.Helper()
	payload := make([]byte, 0, noncePayloadLen)
	payload = append(payload, flrPrefix...)
	payload = binary.BigEndian.AppendUint64(payload, nonce)
	s, err := txscript.NullDataScript(payload)
	require.NoError(t, err)
	return s
}

// TestScriptBuilders checks that P2AScript is BIP-433's pay-to-anchor script, that NonceScript
// and ReferenceScript build the NullDataScript forms, and that Parse reads a batch built with them.
func TestScriptBuilders(t *testing.T) {
	require.Equal(t, []byte{0x51, 0x02, 0x4e, 0x73}, P2AScript(), "BIP-433's pay-to-anchor")
	require.Equal(t, nonceScript(t, 42), NonceScript(42))

	ref := [32]byte{0xaa, 0xbb}
	require.Equal(t, opReturn(t, ref[:]), ReferenceScript(ref))

	outs := []Output{
		out(pkScript(0x01), 1000),
		out(P2AScript(), P2AValue(MinDustRelayFeeSatPerKvB)),
		out(NonceScript(42), 0),
		out(ReferenceScript(ref), 0),
		out(pkScript(0xAA), 1000),
	}
	b, err := Parse(outs, nil)
	require.NoError(t, err)
	require.Equal(t, uint64(42), b.Nonce)
	require.Len(t, b.Groups, 1)
	require.Equal(t, ref[:], b.Groups[0].Reference)
}

// TestP2AValueDerivation checks that P2AValue is the P2A dust threshold plus P2AMarginSat at any
// rate, and 330 sat (240 dust and a 90-sat margin) at MinDustRelayFeeSatPerKvB.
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
