package csp_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// pkScripts returns the P2WSH scriptPubKey of each input of e, the script its parent must pay.
func pkScripts(t *testing.T, e csp.Envelope) [][]byte {
	t.Helper()
	scripts, err := e.InputScripts()
	require.NoError(t, err)
	out := make([][]byte, len(scripts))
	for i, s := range scripts {
		out[i], err = utils.P2WSHScript(s.WitnessScript)
		require.NoError(t, err)
	}
	return out
}

// parentTx returns a transaction paying outs, with a witness on its one input so that its full and
// non-witness serializations differ.
func parentTx(seed byte, outs ...*wire.TxOut) *wire.MsgTx {
	tx := wire.NewMsgTx(2)
	in := wire.NewTxIn(&wire.OutPoint{Hash: chainhash.Hash{seed}, Index: 7}, nil, wire.TxWitness{{0x01, seed}})
	tx.AddTxIn(in)
	for _, o := range outs {
		tx.AddTxOut(o)
	}
	return tx
}

// serialize returns tx's serialization, with witness data if witness is set.
func serialize(t *testing.T, tx *wire.MsgTx, witness bool) []byte {
	t.Helper()
	var buf bytes.Buffer
	if witness {
		require.NoError(t, tx.Serialize(&buf))
	} else {
		require.NoError(t, tx.SerializeNoWitness(&buf))
	}
	return buf.Bytes()
}

// withParents returns sample() rewritten to spend input 0 from parents[0]'s output 0 and input 1
// from parents[1]'s output 1, and those parents, which pay the inputs' scripts and declared values.
func withParents(t *testing.T) (csp.Envelope, []*wire.MsgTx) {
	t.Helper()
	e := sample()
	pk := pkScripts(t, e)
	a := parentTx(0xa1, wire.NewTxOut(int64(e.Inputs[0].ValueSat), pk[0]))
	b := parentTx(0xb2, wire.NewTxOut(5, []byte{txscript.OP_TRUE}), wire.NewTxOut(int64(e.Inputs[1].ValueSat), pk[1]))
	e.RawUnsignedTx = txSpending(testNonce, outpoint(a, 0), outpoint(b, 1))
	require.NoError(t, e.Validate())
	return e, []*wire.MsgTx{a, b}
}

// outpoint returns the outpoint of tx's output vout.
func outpoint(tx *wire.MsgTx, vout uint32) wire.OutPoint {
	return wire.OutPoint{Hash: tx.TxHash(), Index: vout}
}

// fetcher returns a lookup that serves txs by txid, witness included, as getrawtransaction does.
func fetcher(t *testing.T, txs ...*wire.MsgTx) func(chainhash.Hash) ([]byte, error) {
	t.Helper()
	byID := map[chainhash.Hash][]byte{}
	for _, tx := range txs {
		byID[tx.TxHash()] = serialize(t, tx, true)
	}
	return func(h chainhash.Hash) ([]byte, error) {
		raw, ok := byID[h]
		if !ok {
			return nil, errors.New("no such transaction")
		}
		return raw, nil
	}
}

// bundleOf returns elements ABI-encoded as a parent bundle (bytes[]) without any check, so a test
// can hand CheckParents a bundle EncodeParents would not produce.
func bundleOf(t *testing.T, elements ...[]byte) []byte {
	t.Helper()
	typ, err := abi.NewType("bytes[]", "", nil)
	require.NoError(t, err)
	b, err := abi.Arguments{{Type: typ}}.Pack(elements)
	require.NoError(t, err)
	return b
}

// TestParentsProveEveryInput checks that CheckParents accepts the bundle EncodeParents builds and
// returns each input's prevout, and that the bundle is the parents' non-witness serializations in
// first-spend order.
func TestParentsProveEveryInput(t *testing.T) {
	e, parents := withParents(t)
	bundle, err := e.EncodeParents(fetcher(t, parents...))
	require.NoError(t, err)

	prev, err := e.CheckParents(bundle)
	require.NoError(t, err)
	pk := pkScripts(t, e)
	require.Len(t, prev, 2)
	assert.Equal(t, csp.PrevOut{ValueSat: e.Inputs[0].ValueSat, PkScript: pk[0]}, prev[0])
	assert.Equal(t, csp.PrevOut{ValueSat: e.Inputs[1].ValueSat, PkScript: pk[1]}, prev[1])

	assert.Equal(t, bundleOf(t, serialize(t, parents[0], false), serialize(t, parents[1], false)), bundle)
}

// TestParentsAreDistinctInFirstSpendOrder checks that two inputs spending one transaction share one
// parent entry.
func TestParentsAreDistinctInFirstSpendOrder(t *testing.T) {
	e := sample()
	pk := pkScripts(t, e)
	shared := parentTx(0xc3, wire.NewTxOut(int64(e.Inputs[0].ValueSat), pk[0]), wire.NewTxOut(int64(e.Inputs[1].ValueSat), pk[1]))
	e.RawUnsignedTx = txSpending(testNonce, outpoint(shared, 0), outpoint(shared, 1))

	txids, err := e.ParentTxids()
	require.NoError(t, err)
	assert.Equal(t, []chainhash.Hash{shared.TxHash()}, txids)
	bundle, err := e.EncodeParents(fetcher(t, shared))
	require.NoError(t, err)
	_, err = e.CheckParents(bundle)
	require.NoError(t, err)
}

// TestCheckParentsRefusesABundleThatIsNotTheParents checks that CheckParents returns
// ErrParentBundle for a bundle with missing, extra, reordered, witness-serialized or altered
// parents, or that is not canonical ABI.
func TestCheckParentsRefusesABundleThatIsNotTheParents(t *testing.T) {
	e, parents := withParents(t)
	a, b := serialize(t, parents[0], false), serialize(t, parents[1], false)
	tampered := append([]byte(nil), b...)
	tampered[len(tampered)-5] ^= 0x01 // the last output script's final byte

	cases := map[string][]byte{
		"empty":                 bundleOf(t),
		"one missing":           bundleOf(t, a),
		"one extra":             bundleOf(t, a, b, a),
		"out of order":          bundleOf(t, b, a),
		"witness serialization": bundleOf(t, a, serialize(t, parents[1], true)),
		"tampered":              bundleOf(t, a, tampered),
		"trailing byte":         bundleOf(t, a, append(append([]byte(nil), b...), 0x00)),
		"not ABI":               {0x01, 0x02},
		"trailing word":         append(bundleOf(t, a, b), make([]byte, 32)...),
	}
	for name, bundle := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := e.CheckParents(bundle)
			require.ErrorIs(t, err, csp.ErrParentBundle)
		})
	}
}

// TestCheckParentsBoundsTheBundle checks that MaxParentBundleSize is 16 MiB and that CheckParents
// refuses a bundle one byte over it for its size, while a bundle of exactly that size is decoded
// and refused as not ABI.
func TestCheckParentsBoundsTheBundle(t *testing.T) {
	e, _ := withParents(t)
	_, err := e.CheckParents(make([]byte, csp.MaxParentBundleSize+1))
	require.ErrorIs(t, err, csp.ErrParentBundle)
	assert.Contains(t, err.Error(), "exceeds")

	_, err = e.CheckParents(make([]byte, csp.MaxParentBundleSize))
	require.ErrorIs(t, err, csp.ErrParentBundle)
	assert.NotContains(t, err.Error(), "exceeds")
	assert.Equal(t, 16_777_216, csp.MaxParentBundleSize)
}

// TestCheckParentsRefusesAnEnvelopeTheParentsContradict checks that when the bundle is the parents
// but contradicts the envelope's value, Chain and Index or vout, CheckParents returns an error that
// does not wrap ErrParentBundle.
func TestCheckParentsRefusesAnEnvelopeTheParentsContradict(t *testing.T) {
	t.Run("declared value", func(t *testing.T) {
		e, parents := withParents(t)
		bundle, err := e.EncodeParents(fetcher(t, parents...))
		require.NoError(t, err)
		e.Inputs[1].ValueSat++ // one sat more than the parent pays
		_, err = e.CheckParents(bundle)
		require.Error(t, err)
		assert.NotErrorIs(t, err, csp.ErrParentBundle)
		assert.Contains(t, err.Error(), "declares")
	})
	t.Run("derivation", func(t *testing.T) {
		e, parents := withParents(t)
		bundle, err := e.EncodeParents(fetcher(t, parents...))
		require.NoError(t, err)
		e.Inputs[1].Index++ // a script the parent does not pay
		_, err = e.CheckParents(bundle)
		require.Error(t, err)
		assert.NotErrorIs(t, err, csp.ErrParentBundle)
		assert.Contains(t, err.Error(), "the P2WSH of the input's witness script")
	})
	t.Run("missing output", func(t *testing.T) {
		e, parents := withParents(t)
		e.RawUnsignedTx = txSpending(testNonce, outpoint(parents[0], 0), outpoint(parents[1], 9))
		_, err := e.CheckParents(bundleOf(t, serialize(t, parents[0], false), serialize(t, parents[1], false)))
		require.Error(t, err)
		assert.NotErrorIs(t, err, csp.ErrParentBundle)
		assert.Contains(t, err.Error(), "has 2 outputs")
	})
}

// TestParentsOfAnEscrowInput checks that an escrow input's parent pays the escrow script, and that
// the same output read as a plain input at (escrow.TimeoutChain, escrow.TimeoutIndex) is refused.
func TestParentsOfAnEscrowInput(t *testing.T) {
	e := sample()
	terms := escrowTerms()
	// The script is built from the counterparty key, so it must be a curve point: G.
	terms.CounterpartyPubKey = common.FromHex("0279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798")
	e.SpentEscrows = []escrow.Terms{terms}
	e.Inputs[1] = csp.Input{ValueSat: 70_000,
		Chain: uint8(escrow.TimeoutChain), Index: escrow.TimeoutIndex, EscrowCreatePosition: 3}
	pk := pkScripts(t, e)
	anchor := parentTx(0xd4, wire.NewTxOut(int64(e.Inputs[0].ValueSat), pk[0]))
	create := parentTx(0xe5, wire.NewTxOut(int64(e.Inputs[1].ValueSat), pk[1]))
	e.RawUnsignedTx = txSpending(testNonce, outpoint(anchor, 0), outpoint(create, 0))

	bundle, err := e.EncodeParents(fetcher(t, anchor, create))
	require.NoError(t, err)
	prev, err := e.CheckParents(bundle)
	require.NoError(t, err)
	assert.Equal(t, pk[1], prev[1].PkScript)

	// The same output as a plain input at (escrow.TimeoutChain, escrow.TimeoutIndex).
	e.Inputs[1].EscrowCreatePosition = 0
	e.SpentEscrows = nil
	_, err = e.CheckParents(bundle)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "the P2WSH of the input's witness script")
}

// TestEncodeParentsRefusesTheWrongTransaction checks that EncodeParents refuses a fetched
// transaction that is not the one requested, and returns the fetcher's error.
func TestEncodeParentsRefusesTheWrongTransaction(t *testing.T) {
	e, parents := withParents(t)
	_, err := e.EncodeParents(func(h chainhash.Hash) ([]byte, error) {
		return serialize(t, parents[0], true), nil // whatever txid is requested
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "fetched transaction")

	_, err = e.EncodeParents(fetcher(t, parents[0]))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no such transaction")
}

// TestEncodeParentsRefusesAnEnvelopeItCannotProve checks that EncodeParents returns no bundle for
// an envelope CheckParents would refuse, here one declaring a wrong input value.
func TestEncodeParentsRefusesAnEnvelopeItCannotProve(t *testing.T) {
	e, parents := withParents(t)
	e.Inputs[0].ValueSat--
	_, err := e.EncodeParents(fetcher(t, parents...))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "declares")
}
