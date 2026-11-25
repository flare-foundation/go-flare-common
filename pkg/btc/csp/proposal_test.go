package csp_test

import (
	"bytes"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/flare-foundation/go-flare-common/pkg/signing"
)

// TestEnvelopeHashIgnoresTheSignature checks that EnvelopeHash is the keccak256 of the package
// without its signature, for an envelope under two signatures and for a confirmed attempt, and that
// it returns ErrUnsignedPackage for a package that carries no signature.
func TestEnvelopeHashIgnoresTheSignature(t *testing.T) {
	e := sample()
	encoded, err := e.Encode()
	require.NoError(t, err)
	for _, sig := range [][]byte{bytes.Repeat([]byte{0x5a}, csp.ProposerSigLen), bytes.Repeat([]byte{0xa5}, csp.ProposerSigLen)} {
		got, err := csp.EnvelopeHash(append(append([]byte{}, encoded...), sig...))
		require.NoError(t, err)
		assert.Equal(t, crypto.Keccak256Hash(encoded), got)
	}

	c := confirmedSample()
	confirmed, err := c.Encode()
	require.NoError(t, err)
	got, err := csp.EnvelopeHash(signConfirmed(t, c))
	require.NoError(t, err)
	assert.Equal(t, crypto.Keccak256Hash(confirmed), got)

	for name, raw := range map[string][]byte{
		"bare envelope":  encoded,
		"one byte short": encoded[:len(encoded)-1],
		"empty":          nil,
	} {
		_, err := csp.EnvelopeHash(raw)
		assert.ErrorIs(t, err, csp.ErrUnsignedPackage, name)
	}
}

// TestHashAndSignHash checks, for an envelope and a confirmed attempt, that Hash is the envelope
// hash of the signed package and that SignHash is Hash under the signing.CSPProposal domain, bound
// to the chain ID.
func TestHashAndSignHash(t *testing.T) {
	e := sample()
	h, err := e.Hash()
	require.NoError(t, err)
	fromPackage, err := csp.EnvelopeHash(packageOf(t, e, testChainID))
	require.NoError(t, err)
	assert.Equal(t, fromPackage, h)
	s, err := e.SignHash(testChainID)
	require.NoError(t, err)
	want, err := signing.NewPayload(signing.CSPProposal, testChainID, h).Hash()
	require.NoError(t, err)
	assert.Equal(t, common.Hash(want), s)

	c := confirmedSample()
	h, err = c.Hash()
	require.NoError(t, err)
	fromPackage, err = csp.EnvelopeHash(signConfirmed(t, c))
	require.NoError(t, err)
	assert.Equal(t, fromPackage, h)
	s, err = c.SignHash(testChainID)
	require.NoError(t, err)
	want, err = signing.NewPayload(signing.CSPProposal, testChainID, h).Hash()
	require.NoError(t, err)
	assert.Equal(t, common.Hash(want), s)
}
