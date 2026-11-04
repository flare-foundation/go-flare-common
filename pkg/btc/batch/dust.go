package batch

// MinDustRelayFeeSatPerKvB is the lowest dust relay fee, in sat/kvB, that the WalletPayments
// contract accepts in IBtcParams.BtcConsensusParams (BTC_MIN_DUST_RELAY_FEE). It equals Bitcoin
// Core's default dust relay fee.
const MinDustRelayFeeSatPerKvB uint16 = 3000

// DustThreshold returns Bitcoin Core's IsDust threshold, in satoshis, for an output paying
// pkScript at the dust relay fee dustRelayFeeSatPerKvB (sat/kvB): an output worth less is dust.
// A zero rate gives 0, so a caller that must not accept a zero rate refuses it beforehand.
//
// The threshold is the size of the serialized output plus the assumed size of the input that
// spends it, times the rate, divided by 1000 and floored:
//
//	witness program:  8 + 1 + len(pkScript) + 67   (32 + 4 + 1 + 107/4 + 4)
//	anything else:    8 + 1 + len(pkScript) + 148  (32 + 4 + 1 + 107 + 4)
//
// The one-byte script length holds for scripts up to 252 bytes. At 3000 sat/kvB this gives
// P2WPKH 294, P2WSH 330, P2TR 330, P2PKH 546, P2SH 540 and P2A 240.
func DustThreshold(pkScript []byte, dustRelayFeeSatPerKvB uint16) int64 {
	const witnessScale = 4
	size := int64(8 + 1 + len(pkScript))
	if isWitnessProgram(pkScript) {
		size += 32 + 4 + 1 + 107/witnessScale + 4
	} else {
		size += 32 + 4 + 1 + 107 + 4
	}
	return size * int64(dustRelayFeeSatPerKvB) / 1000
}

// isWitnessProgram reports whether pkScript is a SegWit witness program: a version opcode (OP_0,
// or OP_1 to OP_16) followed by a single direct push of 2 to 40 bytes, and nothing else.
func isWitnessProgram(pkScript []byte) bool {
	if len(pkScript) < 4 || len(pkScript) > 42 {
		return false
	}
	if pkScript[0] != 0x00 && (pkScript[0] < 0x51 || pkScript[0] > 0x60) {
		return false
	}
	push := int(pkScript[1])
	return push >= 2 && push <= 40 && len(pkScript) == 2+push
}
