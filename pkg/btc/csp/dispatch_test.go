package csp_test

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/flare-foundation/go-flare-common/pkg/tee/op"
)

// TestInstructionIDGoldenVectors checks OpCommandOf's command for each kind, nullified flag and
// attempt, and InstructionID against vectors computed with
//
//	cast keccak $(cast abi-encode 'f(bytes32,bytes32,bytes32,string,uint64,uint64)' \
//	  $(cast format-bytes32-string BTC) $(cast format-bytes32-string <CMD>) \
//	  0x1111…11 bcrt1qexampleaccount 7 <attempt>)
//
// where 7 is the instruction's sequence position. It also checks that OpCommandOf refuses an
// unknown kind.
func TestInstructionIDGoldenVectors(t *testing.T) {
	var source [32]byte
	for i := range source {
		source[i] = 0x11
	}
	opType := op.Type("BTC").Hash()
	for _, c := range []struct {
		kind      uint8
		nullified bool
		attempt   uint32
		command   op.Command
		want      string
	}{
		{csp.KindPayment, false, 0, op.Pay, "0xbf6c9af57ae9f84c7b860ff54710cb5100d8a0de7dd75ca0e7d28f18a12252c9"},
		{csp.KindPayment, false, 1, op.Reissue, "0xb4341bd484036335859732f319229ab499a7c94ec41cac240369de60df80f6c4"},
		{csp.KindPayment, false, 2, op.Reissue, "0xc7e00475d35c65efe6bb51360237e75bbb086dfdb0b1def777af08c94c6a1703"},
		{csp.KindConsolidation, false, 2, op.Consolidate, "0x850652c885c08dca3781b2cc651009b84787c2c6d6f286aeb3e5be2052ebfeb1"},
		{csp.KindConsolidation, false, 0, op.Consolidate, "0x735ce70d8840322cf4c9f955e5600275c817cc0d1a91566f6b6c15607fbb9580"},
		{csp.KindEscrowCreate, false, 0, op.EscrowCreate, "0xb5e8abc60ed13909033bc36719c7e63791d59e3cac8681b10532f6d70371a51f"},
		{csp.KindEscrowReclaim, false, 1, op.EscrowReclaim, "0x7b9af2284aafb8b1b566c7780a6ddaf1aea64cde08ab6e06c0923b4f700ae301"},
		// A nullified operation keeps its kind and is dispatched as op.Consolidate.
		{csp.KindEscrowCreate, true, 2, op.Consolidate, "0x850652c885c08dca3781b2cc651009b84787c2c6d6f286aeb3e5be2052ebfeb1"},
		{csp.KindEscrowReclaim, true, 0, op.Consolidate, "0x735ce70d8840322cf4c9f955e5600275c817cc0d1a91566f6b6c15607fbb9580"},
		// A payment ignores the nullified flag.
		{csp.KindPayment, true, 0, op.Pay, "0xbf6c9af57ae9f84c7b860ff54710cb5100d8a0de7dd75ca0e7d28f18a12252c9"},
	} {
		cmd, err := csp.OpCommandOf(c.kind, c.nullified, c.attempt)
		require.NoError(t, err)
		assert.Equal(t, c.command, cmd)
		got := csp.InstructionID(opType, cmd.Hash(), source, "bcrt1qexampleaccount", 7, uint64(c.attempt))
		assert.Equal(t, common.HexToHash(c.want), got, "kind %d nullified %v attempt %d", c.kind, c.nullified, c.attempt)
	}
	_, err := csp.OpCommandOf(csp.KindEscrowReclaim+1, false, 0)
	assert.Error(t, err)
}
