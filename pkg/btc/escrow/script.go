package escrow

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"math"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"

	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// minExpiresAt is the smallest ExpiresAt. CHECKLOCKTIMEVERIFY reads smaller
// operands as block heights (BIP-65).
const minExpiresAt = 500_000_000

// maxExpiresAt is the exclusive upper bound on ExpiresAt: the contract rejects
// type(uint32).max itself (2106-02-07), since no 32-bit nLockTime could reach a
// later timeout. CHECKLOCKTIMEVERIFY pushes the operand as four bytes up to
// 0x7FFFFFFF and as five from 0x80000000.
const maxExpiresAt = math.MaxUint32

// compressedKeyLen is the length of a compressed secp256k1 public key.
const compressedKeyLen = 33

// hash160Len is the length of a HASH160 (RIPEMD-160 of SHA-256), Counterparty's form.
const hash160Len = 20

// Script builds the escrow's witness script from the terms and the timeout
// path's k-of-n keys. The keys must be compressed and distinct, and are placed
// in the order given (ForWallet gives them in BIP-67 order). Counterparty is the
// HASH160 of the hash path's key, which the spender reveals:
//
//	OP_IF
//	    OP_SIZE 32 OP_EQUALVERIFY OP_SHA256 <PreimageHash> OP_EQUALVERIFY
//	    OP_DUP OP_HASH160 <Counterparty> OP_EQUALVERIFY OP_CHECKSIG
//	OP_ELSE
//	    <ExpiresAt> OP_CHECKLOCKTIMEVERIFY OP_VERIFY
//	    <k> <keys...> <n> OP_CHECKMULTISIG
//	OP_ENDIF
//
// This is the miniscript (BIP-379)
//
//	or_i(and_v(v:sha256(H),pkh(counterparty)),and_v(v:after(T),multi(k,keys...)))
func Script(t Terms, keys [][]byte, threshold int) ([]byte, error) {
	if threshold < 1 || threshold > len(keys) {
		return nil, fmt.Errorf("threshold %d is not a k of %d", threshold, len(keys))
	}
	if len(keys) > txscript.MaxPubKeysPerMultiSig {
		return nil, fmt.Errorf("%d keys exceed OP_CHECKMULTISIG's limit of %d", len(keys), txscript.MaxPubKeysPerMultiSig)
	}
	if t.ExpiresAt < minExpiresAt {
		return nil, fmt.Errorf("expiry %d is a block height, not a UNIX time (at least %d)", t.ExpiresAt, minExpiresAt)
	}
	if t.ExpiresAt >= maxExpiresAt {
		return nil, fmt.Errorf("expiry %d is not below the largest lock time %d", t.ExpiresAt, uint64(maxExpiresAt))
	}
	if len(t.Counterparty) != hash160Len {
		return nil, fmt.Errorf("counterparty is %d bytes, want a %d-byte HASH160", len(t.Counterparty), hash160Len)
	}
	if [hash160Len]byte(t.Counterparty) == ([hash160Len]byte{}) {
		return nil, errors.New("counterparty is the zero HASH160, which no escrow names")
	}
	for i, key := range keys {
		if err := checkKey(key); err != nil {
			return nil, fmt.Errorf("key %d: %w", i, err)
		}
		for j := range i {
			if bytes.Equal(keys[j], key) {
				return nil, fmt.Errorf("keys %d and %d are the same key", j, i)
			}
		}
	}

	b := txscript.NewScriptBuilder()

	// The hash path: and_v(v:sha256(H), pkh(counterparty)).
	b.AddOp(txscript.OP_IF)
	b.AddOp(txscript.OP_SIZE).AddInt64(32).AddOp(txscript.OP_EQUALVERIFY)
	b.AddOp(txscript.OP_SHA256).AddData(t.PreimageHash[:]).AddOp(txscript.OP_EQUALVERIFY)
	b.AddOp(txscript.OP_DUP).AddOp(txscript.OP_HASH160).AddData(t.Counterparty).AddOp(txscript.OP_EQUALVERIFY).AddOp(txscript.OP_CHECKSIG)

	// The timeout path: and_v(v:after(T), multi(k, keys...)).
	b.AddOp(txscript.OP_ELSE)
	b.AddInt64(int64(t.ExpiresAt)).AddOp(txscript.OP_CHECKLOCKTIMEVERIFY).AddOp(txscript.OP_VERIFY)
	utils.AddMultisig(b, threshold, keys)

	b.AddOp(txscript.OP_ENDIF)
	return b.Script()
}

// checkKey checks that key is a compressed secp256k1 public key.
func checkKey(key []byte) error {
	if len(key) != compressedKeyLen {
		return fmt.Errorf("%d bytes, want a %d-byte compressed key", len(key), compressedKeyLen)
	}
	if _, err := btcec.ParsePubKey(key); err != nil {
		return fmt.Errorf("parsing: %w", err)
	}
	return nil
}

// PreimageHash returns SHA256(preimage), the Terms.PreimageHash that preimage
// opens.
func PreimageHash(preimage [32]byte) [32]byte {
	return sha256.Sum256(preimage[:])
}

// HashPathWitness returns the witness that spends the escrow through its hash
// path: the counterparty's signature and compressed public key (whose HASH160 is
// Counterparty), the preimage, the OP_IF selector 0x01 and the witness script.
// sig is DER with the sighash type appended.
func HashPathWitness(sig, pubKey []byte, preimage [32]byte, witnessScript []byte) wire.TxWitness {
	return wire.TxWitness{sig, pubKey, preimage[:], {0x01}, witnessScript}
}

// TimeoutPathWitness returns the witness that spends the escrow through its
// timeout path: OP_CHECKMULTISIG's empty dummy item, exactly k signatures in
// the order of their keys in the script, an empty OP_IF selector that takes
// OP_ELSE, and the witness script. Each signature is DER with the sighash type
// appended.
//
// The spending transaction's nLockTime must be at least ExpiresAt and the
// input's sequence below 0xFFFFFFFF, or OP_CHECKLOCKTIMEVERIFY fails.
func TimeoutPathWitness(sigs [][]byte, witnessScript []byte) wire.TxWitness {
	w := make(wire.TxWitness, 0, len(sigs)+3)
	w = append(w, nil)
	w = append(w, sigs...)
	return append(w, nil, witnessScript)
}

// Path is the branch of the escrow script a spend takes. Its values are the WalletOperationStatus
// OperationResolution the branch ends the escrow with.
type Path uint8

const (
	// HashPath is the OP_IF branch: the counterparty takes the coin with the preimage.
	HashPath Path = 1
	// TimeoutPath is the OP_ELSE branch: the wallet takes the coin back after ExpiresAt.
	TimeoutPath Path = 2
)

// ErrNotEscrowWitness is returned by PathOf when the witness does not end in the escrow's witness
// script preceded by a selector.
var ErrNotEscrowWitness = errors.New("the witness does not spend the escrow's script")

// PathOf returns the branch a confirmed spend of the escrow took: HashPath if the witness item
// before witnessScript is true, TimeoutPath if it is false. It checks nothing else in the witness.
func PathOf(witness wire.TxWitness, witnessScript []byte) (Path, error) {
	n := len(witness)
	if n < 2 || len(witnessScript) == 0 || !bytes.Equal(witness[n-1], witnessScript) {
		return 0, ErrNotEscrowWitness
	}
	if castToBool(witness[n-2]) {
		return HashPath, nil
	}
	return TimeoutPath, nil
}

// castToBool reports whether a stack item is true as Script reads it: any non-zero byte, except a
// lone sign bit in the last byte (negative zero).
func castToBool(b []byte) bool {
	for i, c := range b {
		if c != 0 {
			return i != len(b)-1 || c != 0x80
		}
	}
	return false
}
