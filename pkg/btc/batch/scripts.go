package batch

import (
	"encoding/binary"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
)

// FeeBumpMarginSat is the safety margin, in satoshis, FeeBumpValue keeps above the P2A dust
// threshold, so output [1] stays relayable on a node whose own dust relay fee is a little above the
// on-chain dustRelayFeeSatPerKvB.
const FeeBumpMarginSat = 90

// noncePayloadLen is the length of the nonce OP_RETURN payload: FLR\0 (4 bytes) and a uint64
// (8 bytes).
const noncePayloadLen = 12

// flrPrefix is the 4-byte "FLR\0" marker that starts the nonce OP_RETURN payload.
var flrPrefix = []byte{0x46, 0x4C, 0x52, 0x00}

// P2AScript returns the pay-to-anchor scriptPubKey of output [1], OP_1 <0x4e73> (BIP-433): a
// keyless output anyone can spend to fee-bump the batch.
func P2AScript() []byte {
	return []byte{txscript.OP_1, txscript.OP_DATA_2, 0x4e, 0x73}
}

// FeeBumpValue returns the value a batch gives the fee-bump output, output [1], and the most
// CheckFeeBump lets it hold: the P2A dust threshold at dustRelayFeeSatPerKvB plus FeeBumpMarginSat,
// 330 sat at MinDustRelayFeeSatPerKvB. It does not check the rate; a protocol rate passes
// CheckDustRelayFee.
func FeeBumpValue(dustRelayFeeSatPerKvB uint16) int64 {
	return DustThreshold(P2AScript(), dustRelayFeeSatPerKvB) + FeeBumpMarginSat
}

// NonceScript returns the nonce OP_RETURN of output [2]: OP_RETURN <FLR\0 ‖ nonce>, with the
// nonce big-endian.
func NonceScript(nonce uint64) []byte {
	script := make([]byte, 0, 2+noncePayloadLen)
	// OP_DATA_n pushes the next n bytes.
	script = append(script, txscript.OP_RETURN, txscript.OP_DATA_1-1+noncePayloadLen)
	script = append(script, flrPrefix...)
	return binary.BigEndian.AppendUint64(script, nonce)
}

// ReferenceScript returns the OP_RETURN that opens a payment group: OP_RETURN <reference>.
func ReferenceScript(reference [32]byte) []byte {
	return append([]byte{txscript.OP_RETURN, txscript.OP_DATA_32}, reference[:]...)
}

// RecipientScript returns the scriptPubKey that pays the recipient address addr on the network
// params, and whether addr is payable there. An address that does not decode, or that belongs to
// another network, is unpayable and gives a nil script. btcutil.DecodeAddress alone accepts a
// Bech32 address of any network, so the network is checked separately.
func RecipientScript(addr string, params *chaincfg.Params) ([]byte, bool) {
	a, err := btcutil.DecodeAddress(addr, params)
	if err != nil || !a.IsForNet(params) {
		return nil, false
	}
	script, err := txscript.PayToAddrScript(a)
	if err != nil {
		return nil, false
	}
	return script, true
}
