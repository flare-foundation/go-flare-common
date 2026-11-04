// Package utils provides Bitcoin helpers shared by the btc packages: parsing bitcoind's decimal
// BTC amounts, converting hashes between display and internal byte order, building P2WSH scripts,
// P2WSH addresses and multisig scripts, and computing BIP-143 sighashes.
package utils

import (
	"errors"
	"fmt"
	"strings"

	"github.com/btcsuite/btcd/btcutil"
)

var errAmount = errors.New("not a BTC amount")

// ParseBTCAmount parses a BTC amount as bitcoind prints it, a plain decimal such as "0.00001410",
// into exact satoshis. It refuses a sign, an exponent, a base prefix, more than 8 decimals and an
// amount above btcutil.MaxSatoshi. Pass a JSON amount as a json.Number's String(), not through
// float64, so that it is not rounded.
func ParseBTCAmount(s string) (uint64, error) {
	whole, frac, hasPoint := strings.Cut(s, ".")
	if whole == "" || (hasPoint && frac == "") || len(frac) > 8 {
		return 0, fmt.Errorf("%w: %q", errAmount, s)
	}
	if len(whole) > 8 { // 21,000,000 has 8 digits, and bitcoind prints no leading zeros
		return 0, fmt.Errorf("%w: %q", errAmount, s)
	}
	var sat uint64
	for _, c := range whole + frac + strings.Repeat("0", 8-len(frac)) {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("%w: %q", errAmount, s)
		}
		sat = sat*10 + uint64(c-'0')
	}
	if sat > btcutil.MaxSatoshi {
		return 0, fmt.Errorf("%w: %q exceeds the supply", errAmount, s)
	}
	return sat, nil
}
