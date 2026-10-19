package utils

import (
	"crypto/sha256"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
)

// P2WSHScript is the scriptPubKey of an output paying to a witness script:
// OP_0 <SHA256(witnessScript)>, the witness-v0 program BIP-141 defines.
func P2WSHScript(witnessScript []byte) ([]byte, error) {
	h := sha256.Sum256(witnessScript)
	return txscript.NewScriptBuilder().AddOp(txscript.OP_0).AddData(h[:]).Script()
}

// P2WSHAddress is the address of an output paying to a witness script: the
// bech32 encoding of SHA256(witnessScript) for params' network.
func P2WSHAddress(witnessScript []byte, params *chaincfg.Params) (btcutil.Address, error) {
	h := sha256.Sum256(witnessScript)
	return btcutil.NewAddressWitnessScriptHash(h[:], params)
}
