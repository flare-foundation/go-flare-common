package csp_test

import (
	"testing"

	"github.com/btcsuite/btcd/chaincfg"
	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/flare-foundation/go-flare-common/pkg/tee/op"
	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/walletpayments"
)

// boundPair returns a signed package and an instruction that binds it.
func boundPair(t *testing.T) ([]byte, csp.Instruction) {
	t.Helper()
	e := sample()
	raw := packageOf(t, e, testChainID)
	commitment, err := e.ChainCommitmentHash()
	require.NoError(t, err)
	var source [32]byte
	copy(source[:], "BTC")
	return raw, csp.Instruction{
		TeeIdKeyIdPairs: []walletpayments.TeeIdKeyIdPair{
			{TeeId: common.HexToAddress("0xA11CE"), KeyId: 1},
			{TeeId: common.HexToAddress("0xB0B"), KeyId: 2},
		},
		WalletId:            [32]byte{0x01},
		SourceId:            source,
		AccountIndex:        e.AccountIndex,
		AccountHash:         accountHash(t, source, accountAddress(t, e, &chaincfg.RegressionNetParams)),
		SequencePosition:    7,
		Attempt:             0,
		PackageHash:         crypto.Keccak256Hash(raw),
		ChainCommitmentHash: commitment,
		Proposer:            proposer,
	}
}

// TestInstructionRoundTrip checks that DecodeInstruction returns the instruction Encode encoded.
func TestInstructionRoundTrip(t *testing.T) {
	_, in := boundPair(t)
	b, err := in.Encode()
	require.NoError(t, err)
	got, err := csp.DecodeInstruction(b)
	require.NoError(t, err)
	assert.Equal(t, in, got)
}

// TestBindPackageAcceptsTheDecidedPackage checks that BindPackage accepts the package the
// instruction names.
func TestBindPackageAcceptsTheDecidedPackage(t *testing.T) {
	raw, in := boundPair(t)
	_, err := in.BindPackage(raw, testChainID)
	require.NoError(t, err)
}

// TestBindPackageRejectsAnUnsignedProposal checks that BindPackage refuses an envelope without a
// signature with ErrUnsignedPackage.
func TestBindPackageRejectsAnUnsignedProposal(t *testing.T) {
	e := sample()
	encoded, err := e.Encode()
	require.NoError(t, err)
	in := csp.Instruction{AccountIndex: e.AccountIndex, PackageHash: crypto.Keccak256Hash(encoded), Proposer: proposer}
	_, err = in.BindPackage(encoded, testChainID)
	assert.ErrorIs(t, err, csp.ErrUnsignedPackage, "an unsigned proposal was accepted for signing")
}

// TestBindPackageRejectsAnotherPartysSignature checks that BindPackage refuses a package whose
// signature is not by the instruction's proposer, even when the package hash matches.
func TestBindPackageRejectsAnotherPartysSignature(t *testing.T) {
	other, err := crypto.HexToECDSA("1111111111111111111111111111111111111111111111111111111111111111")
	require.NoError(t, err)
	e := sample()
	encoded, err := e.Encode()
	require.NoError(t, err)
	h, err := e.Hash(testChainID)
	require.NoError(t, err)
	sig, err := crypto.Sign(accounts.TextHash(h[:]), other)
	require.NoError(t, err)
	raw := append(append([]byte{}, encoded...), sig...)

	in := csp.Instruction{AccountIndex: e.AccountIndex, PackageHash: crypto.Keccak256Hash(raw), Proposer: proposer}
	_, err = in.BindPackage(raw, testChainID)
	assert.ErrorContains(t, err, "package signed by")
}

// TestBindPackageRejectsASubstitutedProposal checks that BindPackage refuses a validly signed
// package other than the one the instruction names.
func TestBindPackageRejectsASubstitutedProposal(t *testing.T) {
	_, in := boundPair(t)

	tampered := sample()
	tampered.RawUnsignedTx[len(tampered.RawUnsignedTx)-1] ^= 0x01 // the locktime
	_, err := in.BindPackage(packageOf(t, tampered, testChainID), testChainID)
	assert.Error(t, err, "a proposal with different transaction bytes was accepted")

	redirected := sample()
	redirected.Inputs[0].ValueSat++
	_, err = in.BindPackage(packageOf(t, redirected, testChainID), testChainID)
	assert.Error(t, err, "a proposal with a different input value was accepted")
}

// TestBindPackageIsChainBound checks that BindPackage refuses the package on another chain.
func TestBindPackageIsChainBound(t *testing.T) {
	raw, in := boundPair(t)
	_, err := in.BindPackage(raw, testChainID+1)
	assert.Error(t, err)
}

// TestBindPackageRejectsAnotherProposer checks that BindPackage refuses an instruction naming
// another proposer than the package's signer.
func TestBindPackageRejectsAnotherProposer(t *testing.T) {
	raw, in := boundPair(t)
	in.Proposer = common.HexToAddress("0xB0B")
	_, err := in.BindPackage(raw, testChainID)
	assert.ErrorContains(t, err, "package signed by")
}

// TestBindPackageRejectsAccountIndexMismatch checks that BindPackage refuses an envelope whose
// account index differs from the instruction's.
func TestBindPackageRejectsAccountIndexMismatch(t *testing.T) {
	raw, in := boundPair(t)
	in.AccountIndex++
	_, err := in.BindPackage(raw, testChainID)
	assert.ErrorContains(t, err, "account index")
}

// TestBindPackageRejectsCommitmentMismatch checks that BindPackage refuses an instruction whose
// ChainCommitmentHash is not the envelope's.
func TestBindPackageRejectsCommitmentMismatch(t *testing.T) {
	raw, in := boundPair(t)
	in.ChainCommitmentHash[0] ^= 0xff
	_, err := in.BindPackage(raw, testChainID)
	assert.ErrorContains(t, err, "chain commitment hash")

	raw, in = boundPair(t)
	e, err := csp.Decode(raw[:len(raw)-csp.ProposerSigLen])
	require.NoError(t, err)
	e.BlockReference.Height++
	in.ChainCommitmentHash, err = e.ChainCommitmentHash()
	require.NoError(t, err)
	_, err = in.BindPackage(raw, testChainID)
	assert.ErrorContains(t, err, "chain commitment hash", "a commitment under another block reference")
}

// TestBindPackageRejectsAnotherAccount checks that BindPackage refuses an instruction whose
// SourceId and AccountHash name an account the envelope's keys do not derive.
func TestBindPackageRejectsAnotherAccount(t *testing.T) {
	raw, in := boundPair(t)
	in.AccountHash[0] ^= 0xff
	_, err := in.BindPackage(raw, testChainID)
	assert.ErrorContains(t, err, "do not derive the account")

	raw, in = boundPair(t)
	in.SourceId[0] ^= 0xff
	_, err = in.BindPackage(raw, testChainID)
	assert.ErrorContains(t, err, "do not derive the account", "the account's address under another source")
}

// TestKeyIDsForSelectsThisMachine checks that KeyIDsFor returns only the given TEE's key IDs, and
// none for a TEE the instruction does not list.
func TestKeyIDsForSelectsThisMachine(t *testing.T) {
	me := common.HexToAddress("0xA11CE")
	other := common.HexToAddress("0xB0B")
	in := csp.Instruction{TeeIdKeyIdPairs: []walletpayments.TeeIdKeyIdPair{
		{TeeId: other, KeyId: 1},
		{TeeId: me, KeyId: 7},
		{TeeId: other, KeyId: 2},
	}}
	assert.Equal(t, []uint64{7}, in.KeyIDsFor(me))
	assert.Empty(t, in.KeyIDsFor(common.HexToAddress("0xDEAD")))
}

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
		{csp.KindEscrowCreate, false, 1, op.EscrowCreate, "0x31c7c998f53648febc4a6e88e1996b9c2bb0eeb68605a3f3b47bab06aa6a78d5"},
		// A nullified escrow create keeps its kind and is dispatched as op.Consolidate.
		{csp.KindEscrowCreate, true, 2, op.Consolidate, "0x850652c885c08dca3781b2cc651009b84787c2c6d6f286aeb3e5be2052ebfeb1"},
		{csp.KindEscrowCreate, true, 0, op.Consolidate, "0x735ce70d8840322cf4c9f955e5600275c817cc0d1a91566f6b6c15607fbb9580"},
		// A payment ignores the nullified flag.
		{csp.KindPayment, true, 0, op.Pay, "0xbf6c9af57ae9f84c7b860ff54710cb5100d8a0de7dd75ca0e7d28f18a12252c9"},
	} {
		cmd, err := csp.OpCommandOf(c.kind, c.nullified, c.attempt)
		require.NoError(t, err)
		assert.Equal(t, c.command, cmd)
		got, err := csp.InstructionID(opType, cmd.Hash(), source, "bcrt1qexampleaccount", 7, uint64(c.attempt))
		require.NoError(t, err)
		assert.Equal(t, common.HexToHash(c.want), got, "kind %d nullified %v attempt %d", c.kind, c.nullified, c.attempt)
	}
	_, err := csp.OpCommandOf(csp.KindEscrowCreate+1, false, 0)
	assert.Error(t, err)
}

// TestSignedKindOfInvertsOpCommandOf checks that SignedKindOf returns, for the command OpCommandOf
// dispatches each kind's attempt under, the kind signed: the kind itself, except a nullified escrow
// create, which is signed as a consolidation. It refuses Pay and Reissue at the other attempts and
// a command no proposal is signed under.
func TestSignedKindOfInvertsOpCommandOf(t *testing.T) {
	for _, kind := range []uint8{csp.KindPayment, csp.KindConsolidation, csp.KindEscrowCreate} {
		for _, nullified := range []bool{false, true} {
			for _, attempt := range []uint32{0, 1, 2} {
				cmd, err := csp.OpCommandOf(kind, nullified, attempt)
				require.NoError(t, err)
				want := kind
				if nullified && kind == csp.KindEscrowCreate {
					want = csp.KindConsolidation
				}
				got, err := csp.SignedKindOf(cmd, attempt)
				require.NoError(t, err)
				assert.Equal(t, want, got, "kind %d nullified %v attempt %d", kind, nullified, attempt)
			}
		}
	}

	_, err := csp.SignedKindOf(op.Pay, 1)
	assert.ErrorContains(t, err, "does not dispatch attempt 1")
	_, err = csp.SignedKindOf(op.Reissue, 0)
	assert.ErrorContains(t, err, "does not dispatch attempt 0")
	_, err = csp.SignedKindOf(op.Prove, 0)
	assert.ErrorContains(t, err, "not a command a CSP proposal is signed under")
}

// TestInstructionKinds checks that the kind constants are the values of the contract's
// ICspInstructions.InstructionKind: PAYMENT, CONSOLIDATION, ESCROW_CREATE.
func TestInstructionKinds(t *testing.T) {
	assert.Equal(t, []uint8{0, 1, 2}, []uint8{csp.KindPayment, csp.KindConsolidation, csp.KindEscrowCreate})
}
