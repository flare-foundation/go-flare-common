package escrow

import (
	"fmt"

	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"

	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// scriptExtraMax is how many bytes Script adds to the timeout path's k-of-n multisig script at
// most: the hash path (OP_IF OP_SIZE 32 OP_EQUALVERIFY OP_SHA256 <32> OP_EQUALVERIFY OP_DUP
// OP_HASH160 <20> OP_EQUALVERIFY OP_CHECKSIG, 65 bytes), OP_ELSE, <ExpiresAt>
// OP_CHECKLOCKTIMEVERIFY OP_VERIFY (8 bytes for an ExpiresAt from 0x80000000, whose push takes
// five bytes, 7 below it) and OP_ENDIF.
const scriptExtraMax = 65 + 1 + 8 + 1

// TimeoutPathExtraWeight returns how many weight units an escrow input spent through its timeout
// path (TimeoutPathWitness) weighs at most beyond a k-of-n P2WSH input of the same keys with the
// same signatures: the longer witness script, its length prefix where it grows, and the empty
// OP_IF selector. It depends only on the number of keys n and threshold k, and is exact for an
// ExpiresAt from 0x80000000, one byte above it below that. It returns an error unless
// 1 <= k <= n <= txscript.MaxPubKeysPerMultiSig.
func TimeoutPathExtraWeight(k, n int) (int64, error) {
	if k < 1 || n < k || n > txscript.MaxPubKeysPerMultiSig {
		return 0, fmt.Errorf("a %d-of-%d signer set", k, n)
	}
	keys := make([][]byte, n)
	for i := range keys {
		keys[i] = make([]byte, compressedKeyLen)
	}
	plain, err := utils.AddMultisig(txscript.NewScriptBuilder(), k, keys).Script()
	if err != nil {
		return 0, fmt.Errorf("building the %d-of-%d script: %w", k, n, err)
	}
	l := uint64(len(plain))
	extra := int64(scriptExtraMax) + 1 // the script's extra bytes and the selector's length byte
	extra += int64(wire.VarIntSerializeSize(l+scriptExtraMax)) - int64(wire.VarIntSerializeSize(l))
	// One witness item more: its count prefix grows only past 252 items.
	extra += int64(wire.VarIntSerializeSize(uint64(k+3))) - int64(wire.VarIntSerializeSize(uint64(k+2)))
	return extra, nil
}
