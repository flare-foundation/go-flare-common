package utils

import (
	"fmt"

	"github.com/btcsuite/btcd/chaincfg/chainhash"
)

// InternalToDisplayHex returns the hex form in which bitcoind and block explorers print a hash:
// the bytes of internal in reverse order. Internal byte order is the order of a txid in an
// outpoint, a CSP envelope or a contract's bytes32.
func InternalToDisplayHex(internal [32]byte) string {
	return chainhash.Hash(internal).String()
}

// DisplayHexToInternal parses a hash as bitcoind prints it, exactly 64 hex digits in display
// order, into internal byte order.
func DisplayHexToInternal(display string) (chainhash.Hash, error) {
	if len(display) != 2*chainhash.HashSize {
		return chainhash.Hash{}, fmt.Errorf("hash %q is not 32 bytes", display)
	}
	h, err := chainhash.NewHashFromStr(display)
	if err != nil {
		return chainhash.Hash{}, fmt.Errorf("decoding hash %q: %w", display, err)
	}
	return *h, nil
}
