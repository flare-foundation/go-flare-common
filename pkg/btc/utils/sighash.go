package utils

import (
	"fmt"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
)

// WitnessSigHasher computes the BIP-143 SIGHASH_ALL digests of a transaction's segwit v0 inputs.
// The hashes of the outpoints, sequences and outputs that all digests share are computed once,
// by NewWitnessSigHasher.
type WitnessSigHasher struct {
	tx     *wire.MsgTx
	hashes *txscript.TxSigHashes
}

// NewWitnessSigHasher returns a WitnessSigHasher for tx, which must not change while the hasher
// is in use. It needs no previous outputs, because the only previous-output data a BIP-143
// digest covers is the signing input's script and value, which SigHash takes. Every input is
// treated as spending a segwit v0 output, so taproot inputs are not supported.
func NewWitnessSigHasher(tx *wire.MsgTx) WitnessSigHasher {
	return WitnessSigHasher{tx: tx, hashes: txscript.NewTxSigHashes(tx, txscript.NewCannedPrevOutputFetcher(nil, 0))}
}

// SigHash returns the digest input i signs when it spends a segwit v0 output of witnessScript
// worth value satoshis. It returns an error when i is out of range or value is above
// btcutil.MaxSatoshi.
func (h WitnessSigHasher) SigHash(i int, witnessScript []byte, value uint64) ([]byte, error) {
	if i < 0 || i >= len(h.tx.TxIn) {
		return nil, fmt.Errorf("input %d of a transaction with %d inputs", i, len(h.tx.TxIn))
	}
	if value > btcutil.MaxSatoshi {
		return nil, fmt.Errorf("input %d is worth %d, above the money supply", i, value)
	}
	d, err := txscript.CalcWitnessSigHash(witnessScript, h.hashes, txscript.SigHashAll, h.tx, i, int64(value))
	if err != nil {
		return nil, fmt.Errorf("computing the sighash of input %d: %w", i, err)
	}
	return d, nil
}
