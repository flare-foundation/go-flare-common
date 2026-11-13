package csp_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/flare-foundation/go-flare-common/pkg/btc/csp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// confirmedSample returns a valid confirmed attempt, the one the contract's vector encodes.
func confirmedSample() csp.ConfirmedAttempt {
	return csp.ConfirmedAttempt{
		Tag:                csp.ConfirmedAttemptTag,
		EligibleGeneration: 11,
		ConfirmedAttempt:   0,
		Txid:               [32]byte{0xaa, 0xbb},
	}
}

// TestConfirmedAttemptRoundTrip checks that Encode returns ConfirmedAttemptLen bytes opening with
// the tag and that decoding them returns the original.
func TestConfirmedAttemptRoundTrip(t *testing.T) {
	c := confirmedSample()
	b, err := c.Encode()
	require.NoError(t, err)
	require.Len(t, b, csp.ConfirmedAttemptLen)
	assert.Equal(t, csp.ConfirmedAttemptTag[:], b[:32], "the tag opens the encoding")
	got, err := csp.DecodeConfirmedAttempt(b)
	require.NoError(t, err)
	assert.Equal(t, c, got)
}

// TestConfirmedAttemptLayout checks that the encoding is four static words, one per field in
// declaration order.
func TestConfirmedAttemptLayout(t *testing.T) {
	c := confirmedSample()
	c.ConfirmedAttempt = 5
	b, err := c.Encode()
	require.NoError(t, err)
	require.Len(t, b, 4*32)
	w := func(i int) []byte { return b[i*32 : (i+1)*32] }
	assert.Equal(t, c.Tag[:], w(0))
	assert.Equal(t, uint64(11), binary.BigEndian.Uint64(w(1)[24:]))
	assert.Equal(t, uint64(5), binary.BigEndian.Uint64(w(2)[24:]))
	assert.Equal(t, c.Txid[:], w(3))
}

// TestConfirmedAttemptEveryFieldChangesTheHash checks that changing any field after the tag, or the
// chain ID, changes Hash.
func TestConfirmedAttemptEveryFieldChangesTheHash(t *testing.T) {
	base, err := confirmedSample().Hash(testChainID)
	require.NoError(t, err)
	mutations := map[string]func(*csp.ConfirmedAttempt){
		"eligibleGeneration": func(c *csp.ConfirmedAttempt) { c.EligibleGeneration++ },
		"confirmedAttempt":   func(c *csp.ConfirmedAttempt) { c.ConfirmedAttempt++ },
		"txid":               func(c *csp.ConfirmedAttempt) { c.Txid[0] ^= 1 },
	}
	for name, mutate := range mutations {
		c := confirmedSample()
		mutate(&c)
		h, err := c.Hash(testChainID)
		require.NoError(t, err, name)
		assert.NotEqual(t, base, h, "%s is not committed", name)
	}
	other, err := confirmedSample().Hash(testChainID + 1)
	require.NoError(t, err)
	assert.NotEqual(t, base, other, "the chain id separates the hash")
}

// TestConfirmedAttemptValidate checks that Encode refuses a missing or wrong tag and a zero txid.
func TestConfirmedAttemptValidate(t *testing.T) {
	cases := map[string]func(*csp.ConfirmedAttempt){
		"no tag":      func(c *csp.ConfirmedAttempt) { c.Tag = [32]byte{} },
		"another tag": func(c *csp.ConfirmedAttempt) { c.Tag[31] ^= 1 },
		"a zero txid": func(c *csp.ConfirmedAttempt) { c.Txid = [32]byte{} },
	}
	for name, mutate := range cases {
		c := confirmedSample()
		mutate(&c)
		_, err := c.Encode()
		assert.Error(t, err, name)
	}
}

// TestDecodeConfirmedAttemptRefusals checks that decodeConfirmedAttempt refuses a wrong length, the
// previous ten-word length, a missing tag, nonzero padding in a narrow field and a zero txid.
func TestDecodeConfirmedAttemptRefusals(t *testing.T) {
	good, err := confirmedSample().Encode()
	require.NoError(t, err)
	mutate := func(f func([]byte)) []byte {
		b := bytes.Clone(good)
		f(b)
		return b
	}
	cases := map[string][]byte{
		"empty":                      nil,
		"short":                      good[:len(good)-1],
		"trailing byte":              append(bytes.Clone(good), 0),
		"the ten-word layout":        append(bytes.Clone(good), make([]byte, 6*32)...),
		"no tag":                     mutate(func(b []byte) { b[0] ^= 1 }),
		"eligibleGeneration padding": mutate(func(b []byte) { b[1*32] = 1 }),
		"confirmedAttempt padding":   mutate(func(b []byte) { b[2*32+27] = 1 }),
		"zero txid":                  mutate(func(b []byte) { copy(b[3*32:4*32], make([]byte, 32)) }),
	}
	for name, b := range cases {
		_, err := csp.DecodeConfirmedAttempt(b)
		assert.Error(t, err, name)
	}
}

// signConfirmed returns the package of c signed by proposerKey for testChainID.
func signConfirmed(t *testing.T, c csp.ConfirmedAttempt) []byte {
	t.Helper()
	h, err := c.Hash(testChainID)
	require.NoError(t, err)
	sig, err := crypto.Sign(accounts.TextHash(h[:]), proposerKey)
	require.NoError(t, err)
	pkg, err := c.Package(sig)
	require.NoError(t, err)
	return pkg
}

// TestConfirmedAttemptPackage checks that a signed package is recognized and split, and that Signer
// recovers the proposer only on the chain signed for.
func TestConfirmedAttemptPackage(t *testing.T) {
	pkg := signConfirmed(t, confirmedSample())
	require.True(t, csp.IsConfirmedAttemptPackage(pkg))

	c, sig, err := csp.SplitConfirmedAttemptPackage(pkg)
	require.NoError(t, err)
	signer, err := c.Signer(sig, testChainID)
	require.NoError(t, err)
	assert.Equal(t, proposer, signer)

	signer, err = c.Signer(sig, testChainID+1)
	require.NoError(t, err)
	assert.NotEqual(t, proposer, signer, "a signature for another chain")
}

// TestConfirmedAttemptIsNoEnvelope checks that a confirmed-attempt package does not decode as an
// envelope, that SplitPackage reports it as ErrConfirmedAttempt, and that an envelope does not
// decode as a confirmed attempt.
func TestConfirmedAttemptIsNoEnvelope(t *testing.T) {
	pkg := signConfirmed(t, confirmedSample())
	_, _, err := csp.SplitPackage(pkg)
	assert.True(t, errors.Is(err, csp.ErrConfirmedAttempt), "SplitPackage names a confirmed attempt: %v", err)
	_, err = csp.Decode(pkg[:csp.ConfirmedAttemptLen])
	assert.Error(t, err)

	env, err := sample().Encode()
	require.NoError(t, err)
	assert.False(t, csp.IsConfirmedAttemptPackage(append(env, make([]byte, csp.ProposerSigLen)...)))
	_, err = csp.DecodeConfirmedAttempt(env)
	assert.Error(t, err)
	_, _, err = csp.SplitConfirmedAttemptPackage(append(env, make([]byte, csp.ProposerSigLen)...))
	assert.Error(t, err)
}

// TestConfirmedAttemptCommitmentPreimage checks that BtcConfirmedAttemptCommitment hashes as
// keccak256(abi.encode(uint32 confirmedAttempt, bytes32 txid)) and that ChainCommitmentHash is the
// hash of Commitment alone, with no fee reference.
func TestConfirmedAttemptCommitmentPreimage(t *testing.T) {
	c := csp.BtcConfirmedAttemptCommitment{ConfirmedAttempt: 5, Txid: [32]byte{0xcc}}
	pre := make([]byte, 64)
	pre[31] = 5
	pre[32] = 0xcc
	assert.Equal(t, crypto.Keccak256Hash(pre), c.Hash())

	s := confirmedSample()
	assert.Equal(t, csp.BtcConfirmedAttemptCommitment{ConfirmedAttempt: 0, Txid: [32]byte{0xaa, 0xbb}}, s.Commitment())
	assert.Equal(t, s.Commitment().Hash(), s.ChainCommitmentHash())
}

// confirmedAttemptTagHex and confirmedAttemptEncodingHex are the contracts' vector from
// BtcConfirmedAttemptStruct.t.sol: ConfirmedAttemptTag and the keccak256 of confirmedSample's
// encoding.
const (
	confirmedAttemptTagHex      = "0xcb02c1a4c027f44070cc139f886d648feefa494ba82277273af2fdad30920947"
	confirmedAttemptEncodingHex = "0xa26463223ba6dc63eeef2f149e7756204b701a4df8bd23aa2a86d3a80d4bfce6"
)

// TestConfirmedAttemptVector checks ConfirmedAttemptTag and the hash of confirmedSample's encoding
// against the contract's vector.
func TestConfirmedAttemptVector(t *testing.T) {
	assert.Equal(t, confirmedAttemptTagHex, csp.ConfirmedAttemptTag.Hex())
	b, err := confirmedSample().Encode()
	require.NoError(t, err)
	assert.Equal(t, confirmedAttemptEncodingHex, crypto.Keccak256Hash(b).Hex())
}

// TestConfirmedAttemptScore checks that ConfirmedAttemptScore is the largest uint96 and that each
// call returns a value of its own.
func TestConfirmedAttemptScore(t *testing.T) {
	const maxUint96 = "ffffffffffffffffffffffff"
	s := csp.ConfirmedAttemptScore()
	assert.Equal(t, maxUint96, s.Text(16))
	s.SetInt64(0)
	assert.Equal(t, maxUint96, csp.ConfirmedAttemptScore().Text(16))
}
