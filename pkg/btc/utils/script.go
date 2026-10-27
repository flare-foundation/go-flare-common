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

// AddMultisig appends the k-of-n multisig OP_k <keys...> OP_n
// OP_CHECKMULTISIG to b, the keys in the order given, and returns b.
//
// AddInt64 pushes k and n as OP_1..OP_16 up to 16 and as minimal script
// numbers from 17 to 20, both canonical for OP_CHECKMULTISIG; OP_1-1+x would
// be another opcode above 16 (0x61 is OP_NOP) and make the script unspendable.
func AddMultisig(b *txscript.ScriptBuilder, threshold int, keys [][]byte) *txscript.ScriptBuilder {
	b.AddInt64(int64(threshold))
	for _, key := range keys {
		b.AddData(key)
	}
	return b.AddInt64(int64(len(keys))).AddOp(txscript.OP_CHECKMULTISIG)
}
