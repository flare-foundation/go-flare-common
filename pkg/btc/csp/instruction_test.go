package csp_test

import (
	"bytes"
	"encoding/hex"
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

// proposerKey signs the packages these tests build. The envelope names the
// matching address, because BindPackage requires the two to agree.
var proposerKey, _ = crypto.HexToECDSA("4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318")

// packageOf returns what a proposer publishes: the envelope followed by its
// signature over the envelope's own hash.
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

// An envelope's package is its encoding followed by the signature, and its
// signer is the proposer it names, on the chain it was signed for.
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
}

// boundPair returns a published package and the instruction that decided on it.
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
		WalletId:         e.WalletId,
		SourceId:         e.SourceId,
		AccountIndex:     e.AccountIndex,
		AccountHash:      e.AccountHash,
		SequencePosition: e.SequencePosition,
		Attempt:          e.Attempt,
		PackageHash:      h,
		// The COMMITMENT, not a txid. The instruction is chain-neutral and the
		// facts it stands for — the lane, the nonce, the transaction, the fee
		// reference — are the execution plane's, so the same helper the
		// verifier uses builds it.
		ChainCommitmentHash: e.ChainCommitmentHash(),
		Proposer:            e.ProposerAddress,
	}
}

func TestInstructionRoundTrip(t *testing.T) {
	_, in := boundPair(t)
	b, err := in.Encode()
	require.NoError(t, err)
	got, err := csp.DecodeInstruction(b)
	require.NoError(t, err)
	assert.Equal(t, in, got)
}

func TestBindPackageAcceptsTheDecidedPackage(t *testing.T) {
	raw, in := boundPair(t)
	_, err := in.BindPackage(raw, testChainID)
	require.NoError(t, err)
}

// A bare envelope does not bind: the signature is what says the proposal is the
// work of the party being paid for it.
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

// The theft this check prevents: republishing a rival's envelope under your own
// commitment. The envelope still names its true author, so the signature is
// what catches it.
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

// The DAL is untrusted content-addressed storage. Without this check a machine
// would sign whatever bytes it was handed.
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

// A proposal decided on one chain must not bind on another.
func TestBindPackageIsChainBound(t *testing.T) {
	raw, in := boundPair(t)
	_, err := in.BindPackage(raw, testChainID+1)
	assert.Error(t, err)
}

func TestBindPackageRejectsIdentityMismatch(t *testing.T) {
	raw, in := boundPair(t)
	in.Attempt++ // hash still matches the package; the identity no longer does
	_, err := in.BindPackage(raw, testChainID)
	assert.Error(t, err)
}

// The chain keys an account by (sourceId, account), so an envelope for another
// source is not the one decided even when every other identity field agrees.
func TestBindPackageRejectsSourceMismatch(t *testing.T) {
	raw, in := boundPair(t)
	in.SourceId[0] ^= 0xff
	_, err := in.BindPackage(raw, testChainID)
	assert.ErrorContains(t, err, "different source")
}

// The instruction's accountHash comes from the chain; an envelope naming
// another account is not the one decided.
func TestBindPackageRejectsAccountMismatch(t *testing.T) {
	raw, in := boundPair(t)
	in.AccountHash[0] ^= 0xff
	_, err := in.BindPackage(raw, testChainID)
	assert.ErrorContains(t, err, "different account")
}

func TestKeysForSelectsThisMachine(t *testing.T) {
	me := common.HexToAddress("0xA11CE")
	other := common.HexToAddress("0xB0B")
	in := csp.Instruction{TeeIdKeyIdPairs: []walletpayments.TeeIdKeyIdPair{
		{TeeId: other, KeyId: 1},
		{TeeId: me, KeyId: 7},
		{TeeId: other, KeyId: 2},
	}}
	assert.Equal(t, []uint64{7}, in.KeysFor(me))
	// A machine that is not a signer for this wallet gets nothing, so it
	// declines rather than hunting for a key it was never asked to use.
	assert.Empty(t, in.KeysFor(common.HexToAddress("0xDEAD")))
}

// A signed package whose envelope names no fee reference is refused for that.
func TestSplitPackageReportsTheEnvelopesRefusal(t *testing.T) {
	b, err := os.ReadFile("testdata/refusals/zero_fee_reference.hex")
	require.NoError(t, err)
	env, err := hex.DecodeString(strings.Join(strings.Fields(string(b)), ""))
	require.NoError(t, err)
	_, _, err = csp.SplitPackage(append(env, make([]byte, csp.ProposerSigLen)...))
	require.ErrorContains(t, err, "fee reference")
}

// A package is the envelope's encoding, a whole number of words, followed by
// the signature; anything else carries no signature.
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
