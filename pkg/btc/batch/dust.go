package batch

import (
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/txscript"
)

// MinDustRelayFeeSatPerKvB is the lowest dust relay fee, in sat/kvB, that the WalletPayments
// contract accepts in IBtcParams.BtcConsensusParams (BTC_MIN_DUST_RELAY_FEE). It equals Bitcoin
// Core's default dust relay fee.
const MinDustRelayFeeSatPerKvB uint16 = 3000

// ErrDustRelayFeeTooLow is returned for a dust relay fee below MinDustRelayFeeSatPerKvB.
var ErrDustRelayFeeTooLow = errors.New("dust relay fee below the contract's minimum")

// CheckDustRelayFee returns ErrDustRelayFeeTooLow, wrapped with the rate, if dustRelayFeeSatPerKvB
// is below MinDustRelayFeeSatPerKvB.
func CheckDustRelayFee(dustRelayFeeSatPerKvB uint16) error {
	if dustRelayFeeSatPerKvB < MinDustRelayFeeSatPerKvB {
		return fmt.Errorf("%w: %d sat/kvB, want at least %d", ErrDustRelayFeeTooLow, dustRelayFeeSatPerKvB, MinDustRelayFeeSatPerKvB)
	}
	return nil
}

// DustThreshold returns Bitcoin Core's IsDust threshold, in satoshis, for an output paying
// pkScript at the dust relay fee dustRelayFeeSatPerKvB (sat/kvB): an output worth less is dust.
// It does not check the rate; a protocol rate passes CheckDustRelayFee.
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
	if txscript.IsWitnessProgram(pkScript) {
		size += 32 + 4 + 1 + 107/witnessScale + 4
	} else {
		size += 32 + 4 + 1 + 107 + 4
	}
	return size * int64(dustRelayFeeSatPerKvB) / 1000
}
