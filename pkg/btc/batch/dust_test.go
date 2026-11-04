package batch

import (
	"testing"

	"github.com/stretchr/testify/assert"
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

func TestMinDustRelayFeeMatchesTheContract(t *testing.T) {
	assert.Equal(t, uint16(3000), MinDustRelayFeeSatPerKvB)
}

// TestDustThresholdScalesWithTheRate checks that the threshold scales with the rate, floored, and
// is 0 at a zero rate.
func TestDustThresholdScalesWithTheRate(t *testing.T) {
	assert.Equal(t, int64(660), DustThreshold(p2wsh(), 6000))
	assert.Equal(t, int64(0), DustThreshold(p2wsh(), 1)) // 110 × 1 / 1000
	assert.Equal(t, int64(0), DustThreshold(p2wsh(), 0))
	assert.Equal(t, int64(110*65535/1000), DustThreshold(p2wsh(), 65535))
}

func TestIsWitnessProgram(t *testing.T) {
	for _, c := range []struct {
		name   string
		script []byte
		want   bool
	}{
		{"P2WPKH", p2wpkh(), true},
		{"P2WSH", p2wsh(), true},
		{"P2TR", p2tr(), true},
		{"P2A", P2AScript(), true},
		{"P2PKH", p2pkh(), false},
		{"P2SH", p2sh(), false},
		{"a push one byte short of the script", []byte{0x00, 0x14, 0x00, 0x00}, false},
		{"a 41-byte program", append([]byte{0x00, 41}, make([]byte, 41)...), false},
		{"a version opcode that is not one", append([]byte{0x61, 0x14}, make([]byte, 20)...), false},
		{"empty", nil, false},
	} {
		assert.Equal(t, c.want, isWitnessProgram(c.script), c.name)
	}
}
