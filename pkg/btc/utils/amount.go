// Package utils holds small Bitcoin helpers shared by the btc packages and
// their consumers: converting bitcoind's text forms (decimal BTC amounts,
// hashes in display byte order) to the forms the protocol commits to, and
// building the scriptPubKey and address of a P2WSH output.
package utils

import (
	"errors"
	"fmt"
	"strings"

	"github.com/btcsuite/btcd/btcutil"
)

var errAmount = errors.New("not a BTC amount")

// ParseBTCAmount parses a BTC amount as bitcoind prints it — a plain decimal
// such as "0.00001410" — into satoshis exactly.
//
// Pass a JSON field as a json.Number (its String()), never through float64:
// two parties rounding a float differently would disagree on the amount. A
// sign, an exponent, a base prefix, more than 8 decimals, or an amount above
// the money supply is refused.
func ParseBTCAmount(s string) (uint64, error) {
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
	if sat > btcutil.MaxSatoshi {
		return 0, fmt.Errorf("%w: %q exceeds the supply", errAmount, s)
	}
	return sat, nil
}
