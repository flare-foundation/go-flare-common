package btctext

import (
	"fmt"

	"github.com/btcsuite/btcd/chaincfg/chainhash"
)

// DisplayHash is the form bitcoind and block explorers print a hash in — the
// byte-reversed hex of its internal order, the order a txid takes in an
// outpoint, a CSP envelope or a contract's bytes32.
func DisplayHash(internal [32]byte) string {
	return chainhash.Hash(internal).String()
}

// ParseHash is the internal byte order of a hash bitcoind printed: exactly 64
// hex digits, in display order.
func ParseHash(display string) ([32]byte, error) {
	if len(display) != 2*chainhash.HashSize {
		return [32]byte{}, fmt.Errorf("hash %q is not 32 bytes", display)
	}
	h, err := chainhash.NewHashFromStr(display)
	if err != nil {
		return [32]byte{}, fmt.Errorf("decoding hash %q: %w", display, err)
	}
	return *h, nil
}
