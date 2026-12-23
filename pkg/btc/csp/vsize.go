package csp

import (
	"fmt"

	"github.com/btcsuite/btcd/wire"
)

// baseWeight is a SegWit transaction's fixed weight: version, locktime, the
// input and output counts, and the marker and flag.
const baseWeight = 42

// InputWeight returns the weight of one input spending the wallet's k-of-n P2WSH script at its
// witness maximum: 171 + 73k + 34n weight units, every signature item at 73 bytes (a 72-byte low-S
// signature with its sighash byte, the largest relay policy admits, and its length byte), a one-byte
// script length and one-byte k and n pushes. The parts sum to 170 + 73k + 34n; the one weight unit
// more is kept, since every verifier judges by this figure. From eight keys the script's length takes three bytes,
// and k or n above 16 a second push byte, which it does not count. JudgedVSize counts an escrow
// input at the same weight.
func InputWeight(k, n int) int64 { return int64(171 + 73*k + 34*n) }

// JudgedVSize returns the virtual size, in vbytes, by which a CSP proposal's fee rate is judged and
// scored: the weight of tx with every input at InputWeight(k, n) and every output at its serialized
// size, rounded up to whole vbytes. It does not depend on signatures. k and n are the account's
// threshold and signer count; it returns an error unless 1 <= k <= n.
func JudgedVSize(tx *wire.MsgTx, k, n int) (int64, error) {
	if k < 1 || n < k {
		return 0, fmt.Errorf("a %d-of-%d signer set", k, n)
	}
	weight := int64(baseWeight)
	weight += int64(len(tx.TxIn)) * InputWeight(k, n)
	for _, o := range tx.TxOut {
		weight += (8 + 1 + int64(len(o.PkScript))) * 4
	}
	return (weight + 3) / 4, nil
}

// JudgedVSize returns the JudgedVSize of the envelope's transaction with the envelope's Threshold
// as k and its number of PublicKeys as n.
func (e Envelope) JudgedVSize() (int64, error) {
	tx, err := e.Tx()
	if err != nil {
		return 0, err
	}
	return JudgedVSize(tx, int(e.Threshold), len(e.PublicKeys))
}
