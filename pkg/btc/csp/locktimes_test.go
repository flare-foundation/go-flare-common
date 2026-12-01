package csp_test

import (
	"bytes"
	"testing"

	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/flare-foundation/go-flare-common/pkg/btc/account"
	"github.com/flare-foundation/go-flare-common/pkg/btc/batch"
	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/stretchr/testify/require"
)

// escrowSpendTx is txSpending with a non-zero nLockTime, and the input at escrowInput made
// non-final so its CHECKLOCKTIMEVERIFY is enforced. A negative escrowInput leaves every input final.
func escrowSpendTx(lockTime uint32, escrowInput int, outpoints ...wire.OutPoint) []byte {
	tx := wire.NewMsgTx(3)
	for i := range outpoints {
		in := wire.NewTxIn(&outpoints[i], nil, nil)
		if i == escrowInput {
			in.Sequence = wire.MaxTxInSequenceNum - 1
		}
		tx.AddTxIn(in)
	}
	tx.LockTime = lockTime
	tx.AddTxOut(wire.NewTxOut(account.MinAnchorValueSat, []byte{txscript.OP_TRUE}))
	tx.AddTxOut(wire.NewTxOut(0, batch.P2AScript()))
	tx.AddTxOut(wire.NewTxOut(0, batch.NonceScript(testNonce)))
	tx.AddTxOut(wire.NewTxOut(1_000, []byte{txscript.OP_TRUE}))
	var buf bytes.Buffer
	if err := tx.SerializeNoWitness(&buf); err != nil {
		panic(err) // writing to a bytes.Buffer cannot fail
	}
	return buf.Bytes()
}

// escrowSpend returns an envelope that spends one expired escrow at input 1: the escrow's ExpiresAt
// is 1_900_000_000, the reference block's median time past is after it, and the nLockTime sits
// between the two.
func escrowSpend() csp.Envelope {
	e := sample()
	e.SpentEscrows = []escrow.Terms{escrowTerms()} // ExpiresAt 1_900_000_000
	e.Inputs[1].Chain, e.Inputs[1].Index = uint8(escrow.TimeoutChain), escrow.TimeoutIndex
	e.Inputs[1].EscrowCreatePosition = 3
	e.BlockReference.MedianTimePast = 2_000_000_000
	e.RawUnsignedTx = escrowSpendTx(1_950_000_000, 1, prevOut(0), prevOut(1))
	return e
}

func TestCheckEscrowLockTimes(t *testing.T) {
	// No escrow input: the rule has nothing to enforce.
	require.NoError(t, sample().CheckEscrowLockTimes())

	// A well-formed expired-escrow spend passes.
	require.NoError(t, escrowSpend().CheckEscrowLockTimes())

	cases := map[string]struct {
		mutate func(*csp.Envelope)
		want   string
	}{
		"nLockTime before the escrow's expiry": {
			mutate: func(e *csp.Envelope) { e.RawUnsignedTx = escrowSpendTx(1_899_999_999, 1, prevOut(0), prevOut(1)) },
			want:   "timeout path opens at",
		},
		"nLockTime at the reference median time past": {
			mutate: func(e *csp.Envelope) { e.BlockReference.MedianTimePast = 1_950_000_000 },
			want:   "median time past",
		},
		"escrow input sequence is final": {
			mutate: func(e *csp.Envelope) { e.RawUnsignedTx = escrowSpendTx(1_950_000_000, -1, prevOut(0), prevOut(1)) },
			want:   "sequence is final",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := escrowSpend()
			tc.mutate(&e)
			err := e.CheckEscrowLockTimes()
			require.Error(t, err)
			require.Contains(t, err.Error(), tc.want)
		})
	}
}
