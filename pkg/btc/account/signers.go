package account

import (
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
)

// ValidateSigners checks a wallet's signer set: its published wallet-level
// keys, as base58 extended-key strings, and its threshold k.
//
//   - 1 ≤ k ≤ n ≤ 20, the OP_CHECKMULTISIG limit, so int(threshold) is safe
//     after it.
//   - Every key is an extended PUBLIC key for params' network, on the curve, at
//     the wallet level m/87'/coin' (BIP-32 depth 2) under params' coin type.
//     The account level is a non-hardened child at the account index
//     (DeriveAccountXpubs).
//   - No two keys are the same signer.
//
// A signer is its public key up to sign — its X coordinate — and not the whole
// serialization. A k-of-n is genuine only if its n signers are n key holders,
// and two keys sharing an X coordinate are one holder whatever else differs.
// With one public key under another chain code, whoever holds the private key
// derives the children of both, since the chain code is public. P and -P
// differ only in the parity byte, and their private keys are d and -d, so
// whoever holds one holds the other. Comparing the whole serialization would
// let one party fill two slots, and the leaf checks in DeriveScript and
// pkg/btc/escrow catch neither, because both pairs derive different children.
// One holder behind two unrelated keys is invisible to any comparison; that is
// the registry's to prevent.
func ValidateSigners(xpubs []string, threshold uint64, params *chaincfg.Params) error {
	if params == nil {
		return errors.New("params required for xpub network validation")
	}
	n := len(xpubs)
	if n == 0 {
		return errors.New("no keys")
	}
	if n > txscript.MaxPubKeysPerMultiSig {
		return fmt.Errorf("%d keys exceed the OP_CHECKMULTISIG limit of %d", n, txscript.MaxPubKeysPerMultiSig)
	}
	if threshold < 1 || threshold > uint64(n) {
		return fmt.Errorf("threshold %d is not a k of %d", threshold, n)
	}
	coin, err := CoinTypeFor(params)
	if err != nil {
		return err
	}
	seen := make(map[string]int, n)
	for i, xpub := range xpubs {
		key, err := hdkeychain.NewKeyFromString(xpub)
		if err != nil {
			return fmt.Errorf("parsing key %d as a base58 extended key: %w", i, err)
		}
		if !key.IsForNet(params) {
			return fmt.Errorf("key %d version bytes do not match network %q", i, params.Name)
		}
		if key.IsPrivate() {
			return fmt.Errorf("key %d is a private extended key; signers are public keys only", i)
		}
		if d := key.Depth(); d != 2 {
			return fmt.Errorf("key %d is at BIP-32 depth %d, want the wallet level, depth 2 (m/87'/coin')", i, d)
		}
		// The depth says the level; the child number says WHICH coin. A key at
		// m/87'/0' re-serialized as a tpub passes the version check on a test
		// network and is still a mainnet key: the coin level is hardened, so it
		// is the child number, not the version bytes, that separates one
		// network's keys from another's.
		if ci, want := key.ChildIndex(), hdkeychain.HardenedKeyStart+coin; ci != want {
			return fmt.Errorf("key %d is published under child number %d, not coin %d' (%d): the wallet-level key on %s is m/87'/%d'",
				i, ci, coin, want, params.Name, coin)
		}
		pub, err := key.ECPubKey()
		if err != nil {
			return fmt.Errorf("reading the public key of key %d: %w", i, err)
		}
		x := string(pub.SerializeCompressed()[1:])
		if j, dup := seen[x]; dup {
			return fmt.Errorf("key %d duplicates key %d; every signer must be a distinct key", i, j)
		}
		seen[x] = i
	}
	return nil
}
