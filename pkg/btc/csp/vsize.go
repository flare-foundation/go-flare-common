package csp

import (
	"fmt"

	"github.com/btcsuite/btcd/wire"
)

// baseWeight is a SegWit transaction's fixed weight: version, locktime, the
// input and output counts, and the marker and flag.
const baseWeight = 42

// InputWeight is the weight of one k-of-n P2WSH input of the wallet's at its
// witness maximum: 171 + 73k + 34n weight units, every signature at its
// 73-byte DER maximum with its sighash byte. An escrow input is counted alike:
// its witness differs in shape but not materially in size, and over-counting
// errs the safe way.
func InputWeight(k, n int) int64 { return int64(171 + 73*k + 34*n) }

// JudgedVsize is the virtual size a CSP proposal's fee rate is judged and
// scored by: the unsigned transaction with every input at InputWeight and
// every output at its serialized size, rounded up to whole vbytes.
//
// The signed size is not known until the machines have signed, and differs
// between signers, so every party — the proposer pricing a candidate, every
// FDC2 verifier checking it — uses this bound instead, and so agrees on one
// number. k and n are the account's threshold and signer count.
func JudgedVsize(tx *wire.MsgTx, k, n int) (int64, error) {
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

// JudgedVsize is the envelope's transaction's JudgedVsize under its own
// signer set.
func (e Envelope) JudgedVsize() (int64, error) {
	tx, err := e.Tx()
	if err != nil {
		return 0, err
	}
	return JudgedVsize(tx, int(e.Threshold), len(e.PublicKeys))
}
