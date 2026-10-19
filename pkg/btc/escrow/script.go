package escrow

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
)

// minExpiresAt is the smallest ExpiresAt. CHECKLOCKTIMEVERIFY reads smaller
// operands as block heights (BIP-65), which would open the timeout path almost
// at once.
const minExpiresAt = 500_000_000

// maxExpiresAt is the largest ExpiresAt: nLockTime is 32 bits, so 2106-02-07
// is the last time a transaction can lock to. CHECKLOCKTIMEVERIFY takes
// five-byte operands, so every time up to it is expressible: the push is four
// bytes up to 0x7FFFFFFF and five from 0x80000000. The diamond bounds the
// expiry from below only, so stopping at 0x7FFFFFFF (2038-01-19) would refuse
// escrows the chain accepts.
const maxExpiresAt = math.MaxUint32

// compressedKeyLen is the length of a compressed secp256k1 public key.
const compressedKeyLen = 33

// Script builds the escrow's witness script from the terms and the timeout
// path's k-of-n keys, which must be compressed and distinct and are placed in
// the order given (ForWallet gives them in BIP-67 order):
//
//	OP_IF
//	    OP_SIZE 32 OP_EQUALVERIFY OP_SHA256 <PreimageHash> OP_EQUALVERIFY
//	    <CounterpartyPubKey> OP_CHECKSIG
//	OP_ELSE
//	    <ExpiresAt> OP_CHECKLOCKTIMEVERIFY OP_VERIFY
//	    <k> <keys...> <n> OP_CHECKMULTISIG
//	OP_ENDIF
//
// This is the miniscript (BIP-379)
//
//	or_i(and_v(v:sha256(H),pk(counterparty)),and_v(v:after(T),multi(k,keys...)))
//
// emitted by hand rather than by a miniscript compiler. OP_SIZE holds the
// preimage to 32 bytes, as miniscript's sha256 fragment does.
//
// The script is a P2WSH witness script. BIP-110's OP_IF/OP_NOTIF ban applies
// only to Tapscript, so the branching here is unaffected; a Tapscript escrow
// would put the two paths in separate leaves.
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
	if t.ExpiresAt > maxExpiresAt {
		return nil, fmt.Errorf("expiry %d exceeds the largest lock time %d", t.ExpiresAt, uint64(maxExpiresAt))
	}
	// A key that is not a point on the curve builds a script whose path can
	// never be taken, which shows only when someone tries to spend it.
	if err := checkKey(t.CounterpartyPubKey); err != nil {
		return nil, fmt.Errorf("counterparty key: %w", err)
	}
	for i, key := range keys {
		if err := checkKey(key); err != nil {
			return nil, fmt.Errorf("key %d: %w", i, err)
		}
		// One key in two slots lets one signer fill both.
		for j := range i {
			if bytes.Equal(keys[j], key) {
				return nil, fmt.Errorf("keys %d and %d are the same key", j, i)
			}
		}
	}

	b := txscript.NewScriptBuilder()

	// The hash path: and_v(v:sha256(H), pk(counterparty)).
	b.AddOp(txscript.OP_IF)
	b.AddOp(txscript.OP_SIZE).AddInt64(32).AddOp(txscript.OP_EQUALVERIFY)
	b.AddOp(txscript.OP_SHA256).AddData(t.PreimageHash[:]).AddOp(txscript.OP_EQUALVERIFY)
	b.AddData(t.CounterpartyPubKey).AddOp(txscript.OP_CHECKSIG)

	// The timeout path: and_v(v:after(T), multi(k, keys...)).
	b.AddOp(txscript.OP_ELSE)
	b.AddInt64(int64(t.ExpiresAt)).AddOp(txscript.OP_CHECKLOCKTIMEVERIFY).AddOp(txscript.OP_VERIFY)
	// AddInt64 pushes k and n above 16 as minimal script numbers; OP_1-1+k
	// would be another opcode there.
	b.AddInt64(int64(threshold))
	for _, key := range keys {
		b.AddData(key)
	}
	b.AddInt64(int64(len(keys))).AddOp(txscript.OP_CHECKMULTISIG)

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

// Address is the P2WSH address of a witness script.
func Address(witnessScript []byte, params *chaincfg.Params) (btcutil.Address, error) {
	h := sha256.Sum256(witnessScript)
	return btcutil.NewAddressWitnessScriptHash(h[:], params)
}

// PreimageHash is SHA256(preimage), the Terms.PreimageHash that preimage
// opens.
func PreimageHash(preimage [32]byte) [32]byte {
	return sha256.Sum256(preimage[:])
}

// HashPathWitness is the witness that spends the escrow through its hash path:
// the counterparty's signature, the preimage, a true OP_IF selector and the
// witness script. sig is DER with the sighash type appended.
func HashPathWitness(sig []byte, preimage [32]byte, witnessScript []byte) wire.TxWitness {
	return wire.TxWitness{sig, preimage[:], {0x01}, witnessScript}
}

// TimeoutPathWitness is the witness that spends the escrow through its timeout
// path: OP_CHECKMULTISIG's empty dummy item, exactly k signatures in the order
// of their keys in the script, an empty OP_IF selector that takes OP_ELSE, and
// the witness script. Each signature is DER with the sighash type appended.
//
// The spending transaction's nLockTime must be at least ExpiresAt and the
// input's sequence below 0xFFFFFFFF, or OP_CHECKLOCKTIMEVERIFY fails.
//
// Both selectors are the minimal encodings, 0x01 and the empty item; standard
// relay refuses any other (MINIMALIF).
func TimeoutPathWitness(sigs [][]byte, witnessScript []byte) wire.TxWitness {
	w := make(wire.TxWitness, 0, len(sigs)+3)
	w = append(w, nil)
	w = append(w, sigs...)
	return append(w, nil, witnessScript)
}
