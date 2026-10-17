package feeref

import (
	"errors"
	"fmt"
	"strings"
)

// MaxSatoshi is the supply limit; no amount above it is a Bitcoin amount.
const MaxSatoshi = 21_000_000 * 100_000_000

var errAmount = errors.New("feeref: not a BTC amount")

// ParseBTC parses a BTC amount as bitcoind prints it — a plain decimal such as
// "0.00001410", the `fee` of a getblock transaction — into satoshis exactly.
//
// Pass the field as a json.Number (its String()), never through float64: two
// verifiers rounding a float differently would compute different rates. More
// than 8 decimals, a sign, an exponent, or an amount above MaxSatoshi is
// refused.
func ParseBTC(s string) (uint64, error) {
	whole, frac, hasPoint := strings.Cut(s, ".")
	if whole == "" || (hasPoint && frac == "") || len(frac) > 8 {
		return 0, fmt.Errorf("%w: %q", errAmount, s)
	}
	if len(whole) > 8 { // 21,000,000 has 8 digits; leading zeros beyond that are not printed
		return 0, fmt.Errorf("%w: %q", errAmount, s)
	}
	var sat uint64
	for _, c := range whole + frac + strings.Repeat("0", 8-len(frac)) {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("%w: %q", errAmount, s)
		}
		sat = sat*10 + uint64(c-'0')
	}
	if sat > MaxSatoshi {
		return 0, fmt.Errorf("%w: %q exceeds the supply", errAmount, s)
	}
	return sat, nil
}
