package batch

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func p2wpkh() []byte { return append([]byte{0x00, 0x14}, make([]byte, 20)...) }
func p2wsh() []byte  { return append([]byte{0x00, 0x20}, make([]byte, 32)...) }
func p2tr() []byte   { return append([]byte{0x51, 0x20}, make([]byte, 32)...) }

// p2pkh returns OP_DUP OP_HASH160 <20 zero bytes> OP_EQUALVERIFY OP_CHECKSIG.
func p2pkh() []byte {
	return append(append([]byte{0x76, 0xa9, 0x14}, make([]byte, 20)...), 0x88, 0xac)
}

// p2sh returns OP_HASH160 <20 zero bytes> OP_EQUAL.
func p2sh() []byte { return append(append([]byte{0xa9, 0x14}, make([]byte, 20)...), 0x87) }

// TestDustThresholdAtCoresDefault checks the thresholds of common script types at Bitcoin Core's
// default dust relay fee against the values Core computes.
func TestDustThresholdAtCoresDefault(t *testing.T) {
	for _, c := range []struct {
		name   string
		script []byte
		want   int64
	}{
		{"P2WPKH", p2wpkh(), 294},
		{"P2WSH", p2wsh(), 330},
		{"P2TR", p2tr(), 330},
		{"P2A", P2AScript(), 240},
		{"P2PKH", p2pkh(), 546},
		{"P2SH", p2sh(), 540},
	} {
		assert.Equal(t, c.want, DustThreshold(c.script, MinDustRelayFeeSatPerKvB), c.name)
	}
}

// TestDustThresholdScalesWithTheRate checks that the threshold scales with the rate, floored, and
// is 0 at a zero rate.
func TestDustThresholdScalesWithTheRate(t *testing.T) {
	assert.Equal(t, int64(660), DustThreshold(p2wsh(), 6000))
	assert.Equal(t, int64(0), DustThreshold(p2wsh(), 1)) // 110 × 1 / 1000
	assert.Equal(t, int64(0), DustThreshold(p2wsh(), 0))
	assert.Equal(t, int64(110*65535/1000), DustThreshold(p2wsh(), 65535))
}

// TestCheckDustRelayFee checks that CheckDustRelayFee accepts MinDustRelayFeeSatPerKvB and above
// and refuses any lower rate with ErrDustRelayFeeTooLow.
func TestCheckDustRelayFee(t *testing.T) {
	for _, rate := range []uint16{MinDustRelayFeeSatPerKvB, MinDustRelayFeeSatPerKvB + 1, 65535} {
		require.NoError(t, CheckDustRelayFee(rate), "rate %d", rate)
	}
	for _, rate := range []uint16{0, 1, MinDustRelayFeeSatPerKvB - 1} {
		require.ErrorIs(t, CheckDustRelayFee(rate), ErrDustRelayFeeTooLow, "rate %d", rate)
	}
}
