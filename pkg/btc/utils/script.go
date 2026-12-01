package utils

import (
	"crypto/sha256"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
)

// P2WSHScript returns the scriptPubKey of an output paying to witnessScript:
// OP_0 <SHA256(witnessScript)>, the witness v0 program BIP-141 defines.
func P2WSHScript(witnessScript []byte) ([]byte, error) {
	h := sha256.Sum256(witnessScript)
	return txscript.NewScriptBuilder().AddOp(txscript.OP_0).AddData(h[:]).Script()
}

// P2WSHAddress returns the address of an output paying to witnessScript: the bech32 encoding of
// SHA256(witnessScript) for params' network.
func P2WSHAddress(witnessScript []byte, params *chaincfg.Params) (btcutil.Address, error) {
	h := sha256.Sum256(witnessScript)
	return btcutil.NewAddressWitnessScriptHash(h[:], params)
}

// AddMultisig appends the multisig script OP_k <keys...> OP_n OP_CHECKMULTISIG to b, where k is
// threshold and n is len(keys), with the keys in the given order, and returns b. k and n are
// pushed as OP_1 to OP_16 up to 16 and as minimal script numbers above.
func AddMultisig(b *txscript.ScriptBuilder, threshold int, keys [][]byte) *txscript.ScriptBuilder {
	b.AddInt64(int64(threshold))
	for _, key := range keys {
		b.AddData(key)
	}
	return b.AddInt64(int64(len(keys))).AddOp(txscript.OP_CHECKMULTISIG)
}
