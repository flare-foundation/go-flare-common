package utils_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"testing"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// TestWitnessSigHasher checks that WitnessSigHasher gives the digests btcd computes from the real
// P2WSH prevouts, and that SigHash refuses an out-of-range input index or value.
func TestWitnessSigHasher(t *testing.T) {
	tx := wire.NewMsgTx(2)
	tx.AddTxIn(wire.NewTxIn(wire.NewOutPoint(&chainhash.Hash{0x01}, 0), nil, nil))
	tx.AddTxIn(wire.NewTxIn(wire.NewOutPoint(&chainhash.Hash{0x02}, 1), nil, nil))
	tx.AddTxOut(wire.NewTxOut(1_000, []byte{txscript.OP_TRUE}))
	scripts := [][]byte{{txscript.OP_TRUE}, {txscript.OP_1, txscript.OP_DROP, txscript.OP_TRUE}}
	values := []int64{5_000, 7_000}

	prevouts := txscript.NewMultiPrevOutFetcher(nil)
	for i, in := range tx.TxIn {
		pkScript, err := utils.P2WSHScript(scripts[i])
		require.NoError(t, err)
		prevouts.AddPrevOut(in.PreviousOutPoint, wire.NewTxOut(values[i], pkScript))
	}
	full := txscript.NewTxSigHashes(tx, prevouts)

	h := utils.NewWitnessSigHasher(tx)
	for i := range tx.TxIn {
		want, err := txscript.CalcWitnessSigHash(scripts[i], full, txscript.SigHashAll, tx, i, values[i])
		require.NoError(t, err)
		got, err := h.SigHash(i, scripts[i], uint64(values[i]))
		require.NoError(t, err)
		require.Equal(t, want, got, "input %d", i)
	}

	_, err := h.SigHash(2, scripts[0], 5_000)
	require.ErrorContains(t, err, "input 2 of a transaction with 2 inputs")
	_, err = h.SigHash(0, scripts[0], btcutil.MaxSatoshi+1)
	require.ErrorContains(t, err, "above the money supply")
}

// TestWitnessSigHasherMatchesBIP143 checks the hasher's digests against bip143SigHash, which
// follows the BIP-143 field list with plain SHA-256, independently of btcd's sighash code.
func TestWitnessSigHasherMatchesBIP143(t *testing.T) {
	tx := wire.NewMsgTx(2)
	tx.LockTime = 1_800_000_000
	for i, seq := range []uint32{wire.MaxTxInSequenceNum - 2, 7, wire.MaxTxInSequenceNum} {
		in := wire.NewTxIn(wire.NewOutPoint(&chainhash.Hash{byte(0x10 + i), 0xee}, uint32(i*3)), nil, nil)
		in.Sequence = seq
		tx.AddTxIn(in)
	}
	tx.AddTxOut(wire.NewTxOut(10_000, []byte{txscript.OP_0, txscript.OP_DATA_20, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}))
	tx.AddTxOut(wire.NewTxOut(330, []byte{txscript.OP_1, txscript.OP_DATA_2, 0x4e, 0x73}))

	// A script of 300 bytes takes a three-byte length prefix.
	scripts := [][]byte{{txscript.OP_TRUE}, bytes.Repeat([]byte{txscript.OP_NOP}, 300), {txscript.OP_2, txscript.OP_DROP, txscript.OP_TRUE}}
	values := []uint64{50_000, 1, btcutil.MaxSatoshi}

	h := utils.NewWitnessSigHasher(tx)
	for i := range tx.TxIn {
		got, err := h.SigHash(i, scripts[i], values[i])
		require.NoError(t, err)
		require.Equal(t, bip143SigHash(tx, i, scripts[i], values[i]), got, "input %d", i)
	}
}

// bip143SigHash returns the SIGHASH_ALL digest of input i as BIP-143 defines it: the double
// SHA-256 of version ‖ hashPrevouts ‖ hashSequence ‖ outpoint ‖ scriptCode ‖ amount ‖ nSequence ‖
// hashOutputs ‖ nLockTime ‖ sighash type.
func bip143SigHash(tx *wire.MsgTx, i int, scriptCode []byte, value uint64) []byte {
	var prevouts, sequences, outputs []byte
	for _, in := range tx.TxIn {
		prevouts = append(prevouts, in.PreviousOutPoint.Hash[:]...)
		prevouts = binary.LittleEndian.AppendUint32(prevouts, in.PreviousOutPoint.Index)
		sequences = binary.LittleEndian.AppendUint32(sequences, in.Sequence)
	}
	for _, out := range tx.TxOut {
		outputs = binary.LittleEndian.AppendUint64(outputs, uint64(out.Value))
		outputs = append(compactSize(outputs, len(out.PkScript)), out.PkScript...)
	}
	hashPrevouts, hashSequence, hashOutputs := doubleSHA256(prevouts), doubleSHA256(sequences), doubleSHA256(outputs)

	in := tx.TxIn[i]
	var pre []byte
	pre = binary.LittleEndian.AppendUint32(pre, uint32(tx.Version))
	pre = append(pre, hashPrevouts...)
	pre = append(pre, hashSequence...)
	pre = append(pre, in.PreviousOutPoint.Hash[:]...)
	pre = binary.LittleEndian.AppendUint32(pre, in.PreviousOutPoint.Index)
	pre = append(compactSize(pre, len(scriptCode)), scriptCode...)
	pre = binary.LittleEndian.AppendUint64(pre, value)
	pre = binary.LittleEndian.AppendUint32(pre, in.Sequence)
	pre = append(pre, hashOutputs...)
	pre = binary.LittleEndian.AppendUint32(pre, tx.LockTime)
	pre = binary.LittleEndian.AppendUint32(pre, uint32(txscript.SigHashAll))
	return doubleSHA256(pre)
}

// compactSize appends n as Bitcoin's variable-length integer.
func compactSize(b []byte, n int) []byte {
	switch {
	case n < 0xfd:
		return append(b, byte(n))
	case n <= 0xffff:
		return binary.LittleEndian.AppendUint16(append(b, 0xfd), uint16(n))
	default:
		return binary.LittleEndian.AppendUint32(append(b, 0xfe), uint32(n))
	}
}

func doubleSHA256(b []byte) []byte {
	first := sha256.Sum256(b)
	second := sha256.Sum256(first[:])
	return second[:]
}
