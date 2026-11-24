package csp_test

import (
	"bytes"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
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
