package batch

// MinDustRelayFeeSatPerKvB is the least dust relay fee the WalletPayments
// contract admits in IBtcParams.BtcConsensusParams
// (BTC_MIN_DUST_RELAY_FEE). It is Bitcoin Core's default dust relay fee, in
// satoshis per 1000 virtual bytes.
const MinDustRelayFeeSatPerKvB uint16 = 3000

// DustThreshold is Bitcoin Core's IsDust threshold, in satoshis, for an output
// paying pkScript at the dust relay fee dustRelayFeeSatPerKvB (sat per 1000
// virtual bytes): an output worth less is dust.
//
// It decides whether a payment is undeliverable: the proposer builds a
// payment below its recipient's threshold as a group with no value output
// (K=0), and every verifier must agree that the amount was dust, so both take
// the account's dustRelayFeeSatPerKvB from the chain and this one formula. The
// rate is taken as given; zero makes nothing dust, and a caller that must not
// accept that refuses a zero rate before it gets here.
//
// Core charges the serialized output plus the assumed cost of spending it:
//
//	witness program:  8 + 1 + len(pkScript) + 67   (32 + 4 + 1 + 107/4 + 4)
//	anything else:    8 + 1 + len(pkScript) + 148  (32 + 4 + 1 + 107 + 4)
//
// times the rate, divided by 1000 and floored. The one-byte script length
// holds for scripts up to 252 bytes. At Core's default of 3000 sat/kvB this is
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

// isWitnessProgram reports whether pkScript is a SegWit witness program: a
// version opcode (OP_0, or OP_1..OP_16) followed by a single direct push of 2
// to 40 bytes, and nothing else.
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
