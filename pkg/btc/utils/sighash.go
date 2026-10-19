package utils

import (
	"fmt"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
)

// WitnessSigHasher computes the BIP-143 SIGHASH_ALL digests of a
// transaction's segwit v0 inputs. The parts every input's digest shares — the
// hashes of the transaction's outpoints, sequences and outputs — are computed
// once, when it is made.
type WitnessSigHasher struct {
	tx     *wire.MsgTx
	hashes *txscript.TxSigHashes
}

// NewWitnessSigHasher prepares the digests of tx's inputs. A v0 digest needs
// no other input's previous output, so none is fetched: every input is taken
// to spend a segwit v0 output, which rules out taproot inputs.
func NewWitnessSigHasher(tx *wire.MsgTx) WitnessSigHasher {
	return WitnessSigHasher{tx: tx, hashes: txscript.NewTxSigHashes(tx, txscript.NewCannedPrevOutputFetcher(nil, 0))}
}

// SigHash is the digest input i signs: spending a segwit v0 output of
// witnessScript worth value satoshis.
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
