package csp_test

import (
	"bytes"
	"encoding/hex"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/flare-foundation/go-flare-common/pkg/tee/structs/walletpayments"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// proposerKey is the key the tests sign packages with. BindPackage requires the envelope to name
// its address.
var proposerKey, _ = crypto.HexToECDSA("4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318")

// packageOf returns e's package: its encoding followed by proposerKey's signature over
// e.Hash(chainID).
func packageOf(t *testing.T, e csp.Envelope, chainID uint64) []byte {
	t.Helper()
	h, err := e.Hash(chainID)
	require.NoError(t, err)
	sig, err := crypto.Sign(accounts.TextHash(h[:]), proposerKey)
	require.NoError(t, err)
	raw, err := e.Package(sig)
	require.NoError(t, err)
	return raw
}

// TestEnvelopePackageAndSigner checks that Package appends the signature to the encoding and that
// Signer returns the proposer only for the chain signed for and the proposer the envelope names.
// A short signature, a V of 27 or 28 and the high-S form of a valid signature are refused.
func TestEnvelopePackageAndSigner(t *testing.T) {
	e := sample()
	e.ProposerAddress = crypto.PubkeyToAddress(proposerKey.PublicKey)
	h, err := e.Hash(testChainID)
	require.NoError(t, err)
	sig, err := crypto.Sign(accounts.TextHash(h[:]), proposerKey)
	require.NoError(t, err)

	raw, err := e.Package(sig)
	require.NoError(t, err)
	encoded, err := e.Encode()
	require.NoError(t, err)
	assert.Equal(t, append(encoded, sig...), raw)

	signer, err := e.Signer(sig, testChainID)
	require.NoError(t, err)
	assert.Equal(t, e.ProposerAddress, signer)

	_, err = e.Signer(sig, testChainID+1)
	assert.ErrorContains(t, err, "as its proposer", "a signature for another chain")
	other := e
	other.ProposerAddress = common.HexToAddress("0xB0B")
	_, err = other.Signer(sig, testChainID)
	assert.ErrorContains(t, err, "as its proposer", "an envelope naming another proposer")
	_, err = e.Package(sig[:csp.ProposerSigLen-1])
	assert.ErrorContains(t, err, "signature must be 65 bytes")

	// V is crypto.Sign's 0 or 1; the Ethereum form 27 or 28 recovers no one.
	eth := append([]byte{}, sig...)
	eth[csp.ProposerSigLen-1] += 27
	_, err = e.Signer(eth, testChainID)
	assert.Error(t, err, "a signature with V in Ethereum's form")

	// (r, N-s, V^1) recovers the same key but is not canonical.
	highS := append([]byte{}, sig...)
	s := new(big.Int).SetBytes(sig[32:64])
	new(big.Int).Sub(crypto.S256().Params().N, s).FillBytes(highS[32:64])
	highS[64] ^= 1
	pub, err := crypto.SigToPub(accounts.TextHash(h[:]), highS)
	require.NoError(t, err)
	require.Equal(t, e.ProposerAddress, crypto.PubkeyToAddress(*pub), "the high-S form recovers the proposer")
	_, err = e.Signer(highS, testChainID)
	assert.ErrorContains(t, err, "not canonical")
}

// boundPair returns a signed package and an instruction that binds it.
func boundPair(t *testing.T) ([]byte, csp.Instruction) {
	t.Helper()
	e := sample()
	e.ProposerAddress = crypto.PubkeyToAddress(proposerKey.PublicKey)
	raw := packageOf(t, e, testChainID)
	h := crypto.Keccak256Hash(raw)
	return raw, csp.Instruction{
		TeeIdKeyIdPairs: []walletpayments.TeeIdKeyIdPair{
			{TeeId: common.HexToAddress("0xA11CE"), KeyId: 1},
			{TeeId: common.HexToAddress("0xB0B"), KeyId: 2},
		},
		WalletId:            e.WalletId,
		SourceId:            e.SourceId,
		AccountIndex:        e.AccountIndex,
		AccountHash:         e.AccountHash,
		SequencePosition:    e.SequencePosition,
		Attempt:             e.Attempt,
		PackageHash:         h,
		ChainCommitmentHash: e.ChainCommitmentHash(),
		Proposer:            e.ProposerAddress,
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
	e.ProposerAddress = crypto.PubkeyToAddress(proposerKey.PublicKey)
	encoded, err := e.Encode()
	require.NoError(t, err)
	in := csp.Instruction{
		WalletId: e.WalletId, SourceId: e.SourceId, AccountIndex: e.AccountIndex,
		SequencePosition: e.SequencePosition, Attempt: e.Attempt,
		PackageHash: crypto.Keccak256Hash(encoded),
	}
	_, err = in.BindPackage(encoded, testChainID)
	assert.ErrorIs(t, err, csp.ErrUnsignedPackage, "an unsigned proposal was accepted for signing")
}

// TestBindPackageRejectsAnotherPartysSignature checks that BindPackage refuses a package whose
// signature is not by the proposer its envelope names, even when the package hash matches.
func TestBindPackageRejectsAnotherPartysSignature(t *testing.T) {
	other, err := crypto.HexToECDSA("1111111111111111111111111111111111111111111111111111111111111111")
	require.NoError(t, err)
	e := sample()
	e.ProposerAddress = crypto.PubkeyToAddress(proposerKey.PublicKey)
	encoded, err := e.Encode()
	require.NoError(t, err)
	h, err := e.Hash(testChainID)
	require.NoError(t, err)
	sig, err := crypto.Sign(accounts.TextHash(h[:]), other)
	require.NoError(t, err)
	raw := append(append([]byte{}, encoded...), sig...)

	in := csp.Instruction{
		WalletId: e.WalletId, SourceId: e.SourceId, AccountIndex: e.AccountIndex,
		SequencePosition: e.SequencePosition, Attempt: e.Attempt,
		PackageHash: crypto.Keccak256Hash(raw),
	}
	_, err = in.BindPackage(raw, testChainID)
	assert.Error(t, err)
}

// TestBindPackageRejectsASubstitutedProposal checks that BindPackage refuses a validly signed
// package other than the one the instruction names.
func TestBindPackageRejectsASubstitutedProposal(t *testing.T) {
	_, in := boundPair(t)

	tampered := sample()
	tampered.ProposerAddress = crypto.PubkeyToAddress(proposerKey.PublicKey)
	tampered.RawUnsignedTx[len(tampered.RawUnsignedTx)-1] ^= 0x01 // the locktime
	_, err := in.BindPackage(packageOf(t, tampered, testChainID), testChainID)
	assert.Error(t, err, "a proposal with different transaction bytes was accepted")

	redirected := sample()
	redirected.ProposerAddress = crypto.PubkeyToAddress(proposerKey.PublicKey)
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

// TestBindPackageRejectsIdentityMismatch checks that BindPackage refuses a package whose envelope's
// attempt differs from the instruction's while the package hash matches.
func TestBindPackageRejectsIdentityMismatch(t *testing.T) {
	raw, in := boundPair(t)
	in.Attempt++
	_, err := in.BindPackage(raw, testChainID)
	assert.Error(t, err)
}

// TestBindPackageRejectsSourceMismatch checks that BindPackage refuses an envelope for another
// source when every other identity field agrees.
func TestBindPackageRejectsSourceMismatch(t *testing.T) {
	raw, in := boundPair(t)
	in.SourceId[0] ^= 0xff
	_, err := in.BindPackage(raw, testChainID)
	assert.ErrorContains(t, err, "different source")
}

// TestBindPackageRejectsAccountMismatch checks that BindPackage refuses an envelope whose account
// hash differs from the instruction's.
func TestBindPackageRejectsAccountMismatch(t *testing.T) {
	raw, in := boundPair(t)
	in.AccountHash[0] ^= 0xff
	_, err := in.BindPackage(raw, testChainID)
	assert.ErrorContains(t, err, "different account")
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
	e.FeeReference.Height++
	in.ChainCommitmentHash = e.ChainCommitmentHash()
	_, err = in.BindPackage(raw, testChainID)
	assert.ErrorContains(t, err, "chain commitment hash", "a commitment under another fee reference")
}

// TestKeysForSelectsThisMachine checks that KeysFor returns only the given TEE's key IDs, and none
// for a TEE the instruction does not list.
func TestKeysForSelectsThisMachine(t *testing.T) {
	me := common.HexToAddress("0xA11CE")
	other := common.HexToAddress("0xB0B")
	in := csp.Instruction{TeeIdKeyIdPairs: []walletpayments.TeeIdKeyIdPair{
		{TeeId: other, KeyId: 1},
		{TeeId: me, KeyId: 7},
		{TeeId: other, KeyId: 2},
	}}
	assert.Equal(t, []uint64{7}, in.KeysFor(me))
	assert.Empty(t, in.KeysFor(common.HexToAddress("0xDEAD")))
}

// TestSplitPackageReportsTheEnvelopesRefusal checks that SplitPackage reports the envelope's own
// refusal for a signed package whose envelope has a zero fee reference.
func TestSplitPackageReportsTheEnvelopesRefusal(t *testing.T) {
	b, err := os.ReadFile("testdata/refusals/zero_fee_reference.hex")
	require.NoError(t, err)
	env, err := hex.DecodeString(strings.Join(strings.Fields(string(b)), ""))
	require.NoError(t, err)
	_, _, err = csp.SplitPackage(append(env, make([]byte, csp.ProposerSigLen)...))
	require.ErrorContains(t, err, "fee reference")
}

// TestSplitPackageRequiresTheSignature checks that SplitPackage splits an envelope's encoding
// followed by a ProposerSigLen-byte signature, and returns ErrUnsignedPackage for a bare envelope
// or a signature of the wrong length.
func TestSplitPackageRequiresTheSignature(t *testing.T) {
	e := sample()
	encoded, err := e.Encode()
	require.NoError(t, err)
	sig := bytes.Repeat([]byte{0x5a}, csp.ProposerSigLen)

	got, gotSig, err := csp.SplitPackage(append(append([]byte{}, encoded...), sig...))
	require.NoError(t, err)
	reencoded, err := got.Encode()
	require.NoError(t, err)
	assert.Equal(t, encoded, reencoded)
	assert.Equal(t, sig, gotSig)

	for name, raw := range map[string][]byte{
		"bare envelope":        encoded,
		"one byte short":       append(append([]byte{}, encoded...), sig[1:]...),
		"one byte over":        append(append(append([]byte{}, encoded...), sig...), 0x00),
		"shorter than the sig": sig[:10],
	} {
		_, _, err := csp.SplitPackage(raw)
		assert.ErrorIs(t, err, csp.ErrUnsignedPackage, name)
	}
}
