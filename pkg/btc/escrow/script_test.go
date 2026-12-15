package escrow_test

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/btcsuite/btcd/chaincfg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/btc/escrow"
	"github.com/flare-foundation/go-flare-common/pkg/btc/utils"
)

// vectorTerms returns the terms of the script vectors: the preimage all 0xAA,
// the counterparty fakeCounterparty(0x10), the expiry 1_700_000_000.
func vectorTerms() escrow.Terms {
	return escrow.Terms{
		PreimageHash: escrow.PreimageHash([32]byte(bytes.Repeat([]byte{0xAA}, 32))),
		Counterparty: fakeCounterparty(0x10),
		ExpiresAt:    1_700_000_000,
	}
}

// vectorKeys returns the vectors' n keys, fakePubKey(0x20+i), in that order.
func vectorKeys(n int) [][]byte {
	keys := make([][]byte, n)
	for i := range keys {
		keys[i] = fakePubKey(byte(0x20 + i))
	}
	return keys
}

// TestScriptVectors checks the script bytes and their P2WSH addresses on three
// networks. The length is 77 + 34n bytes, plus one for each of k and n above
// 16, which is pushed as a two-byte script number.
func TestScriptVectors(t *testing.T) {
	cases := []struct {
		n, k    int
		length  int
		hex     string
		mainnet string
		testnet string
		regtest string
	}{
		{
			n: 3, k: 2, length: 179,
			hex:     "6382012088a820e0e77a507412b120f6ede61f62295b1a7b2ff19d3dcc8f7253e51663470c888e8876a914080dcd2b3f748c2ed28465dd9b0a76b864bc1a2c88ac670400f15365b1695221021f8a566c205633d029094747d2e18f44e05993dda7a5f88f496078205f656e5921024c0c153fa0c946aa3ba2510b8bf4072f83f86eda3b61bc708f903a65727277b821031d17bd8d96b4bdf49dd1436e5af4f0bd3bff939df8cf8fdc1f621e3c89de2a4753ae68",
			mainnet: "bc1qqnzrdpypn35avplc92xmw9pmvdzamy24drt2mhl2qnj2dej777vqtcmt6z",
			testnet: "tb1qqnzrdpypn35avplc92xmw9pmvdzamy24drt2mhl2qnj2dej777vqusdyqd",
			regtest: "bcrt1qqnzrdpypn35avplc92xmw9pmvdzamy24drt2mhl2qnj2dej777vq3f8z4h",
		},
		{
			n: 10, k: 5, length: 417,
			hex:     "6382012088a820e0e77a507412b120f6ede61f62295b1a7b2ff19d3dcc8f7253e51663470c888e8876a914080dcd2b3f748c2ed28465dd9b0a76b864bc1a2c88ac670400f15365b1695521021f8a566c205633d029094747d2e18f44e05993dda7a5f88f496078205f656e5921024c0c153fa0c946aa3ba2510b8bf4072f83f86eda3b61bc708f903a65727277b821031d17bd8d96b4bdf49dd1436e5af4f0bd3bff939df8cf8fdc1f621e3c89de2a472102145eb6e6ef4edb7853aeffeec485cdd8e3fac803ad894d17e1ab0e22f954dc65210326212e514dcbeed82d3121a0b407b9ae0bd65f6ea68dfd74e5ade87244c18c9b21024a1e470b35b08cadddfd015aff598f19e8a179c0a9d4c252c1825d90d1701ecf21029b1277d1376697a7ffd3805cfc92e6ab5439e79ffbcef57b49967137e5d807b5210347e6bb0ff73539a09ffedf9d74df4cc4322d75cdcb120a9c56b9538e38fbfdf1210334866f7d6b2268d6972343034db667350273f8f973218c903286068aff4ac66d210360040c12b8a29ad5ea6754bc45db217017e5d042d38bbcd8f30002af003e752e5aae68",
			mainnet: "bc1q2er6s2cms97snakx0hpe0urgh23ylfgpa60l2wp0v9sqc093uveq0zq6ev",
			testnet: "tb1q2er6s2cms97snakx0hpe0urgh23ylfgpa60l2wp0v9sqc093uveqc2k4rr",
			regtest: "bcrt1q2er6s2cms97snakx0hpe0urgh23ylfgpa60l2wp0v9sqc093uveq4nunke",
		},
		{
			n: 20, k: 10, length: 758,
			hex:     "6382012088a820e0e77a507412b120f6ede61f62295b1a7b2ff19d3dcc8f7253e51663470c888e8876a914080dcd2b3f748c2ed28465dd9b0a76b864bc1a2c88ac670400f15365b1695a21021f8a566c205633d029094747d2e18f44e05993dda7a5f88f496078205f656e5921024c0c153fa0c946aa3ba2510b8bf4072f83f86eda3b61bc708f903a65727277b821031d17bd8d96b4bdf49dd1436e5af4f0bd3bff939df8cf8fdc1f621e3c89de2a472102145eb6e6ef4edb7853aeffeec485cdd8e3fac803ad894d17e1ab0e22f954dc65210326212e514dcbeed82d3121a0b407b9ae0bd65f6ea68dfd74e5ade87244c18c9b21024a1e470b35b08cadddfd015aff598f19e8a179c0a9d4c252c1825d90d1701ecf21029b1277d1376697a7ffd3805cfc92e6ab5439e79ffbcef57b49967137e5d807b5210347e6bb0ff73539a09ffedf9d74df4cc4322d75cdcb120a9c56b9538e38fbfdf1210334866f7d6b2268d6972343034db667350273f8f973218c903286068aff4ac66d210360040c12b8a29ad5ea6754bc45db217017e5d042d38bbcd8f30002af003e752e21026805e4d6e2700ba2d9f14e2452a2c6459d7a495cea9c6fc89b5bd230de3c27d02103d04f9f7e96f439d392a52f319470052bd07aea48be0c5a68aa1c0e4fcb1dd1a1210325d8d1ad931285c9385893bf92681de668bf71ef2e8342f48bcd9d0c0311a1142102a989cd7c1b1bfb81518f99ed80dcf6c12424cf56dde98ecc2426b96b70d5c1d82102e1851ddaa51edc7ffc37886f2ad8b43ec7ebe9119561d5614740fdd4e0a10d45210276ca8753f0b4e7a926f5f273736d361fb16563ab611efa5e8e872d4eeafc55ab2103d66cc1afe6f5ef2dd4b44245e0d587501574bc3af08463a08af0fe7e7ea50b742103439702d790e192b1b192aa42c44300eed02833ef7cdc082e3a8bc8e682c9d732210327aada4b7abf7c5df07eb102fdc0522a4e6a3e5dce56b9696df22745912d8b2721033e165610444f4175e3d69393dc37367b9f7e21e09ac6264754bb78cce4af23030114ae68",
			mainnet: "bc1qzt88c0vyaxushmk8x3xc54ffzgq88k63nexm898f2e30sx2nnxzsavu523",
			testnet: "tb1qzt88c0vyaxushmk8x3xc54ffzgq88k63nexm898f2e30sx2nnxzs2y2ms7",
			regtest: "bcrt1qzt88c0vyaxushmk8x3xc54ffzgq88k63nexm898f2e30sx2nnxzs8aqa9y",
		},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%dof%d", tc.k, tc.n), func(t *testing.T) {
			script, err := escrow.Script(vectorTerms(), vectorKeys(tc.n), tc.k)
			require.NoError(t, err)
			assert.Len(t, script, tc.length)
			assert.Equal(t, tc.hex, hex.EncodeToString(script))

			for net, want := range map[*chaincfg.Params]string{
				&chaincfg.MainNetParams:       tc.mainnet,
				&chaincfg.TestNet3Params:      tc.testnet,
				&chaincfg.RegressionNetParams: tc.regtest,
			} {
				addr, err := utils.P2WSHAddress(script, net)
				require.NoError(t, err)
				assert.Equal(t, want, addr.EncodeAddress(), net.Name)
			}
		})
	}
}

// TestScriptExpiryPushIsMinimal checks the CHECKLOCKTIMEVERIFY operand's push
// on both sides of 0x80000000. The expected pushes follow the script-number
// rules: little-endian magnitude, plus a 0x00 byte when the top bit of the last
// byte is set.
func TestScriptExpiryPushIsMinimal(t *testing.T) {
	const template = "6382012088a820e0e77a507412b120f6ede61f62295b1a7b2ff19d3dcc8f7253e51663470c888e8876a914080dcd2b3f748c2ed28465dd9b0a76b864bc1a2c88ac67" +
		"%s" + "b1695221021f8a566c205633d029094747d2e18f44e05993dda7a5f88f496078205f656e5921024c0c153fa0c946aa3ba2510b8bf4072f83f86eda3b61bc708f903a65727277b821031d17bd8d96b4bdf49dd1436e5af4f0bd3bff939df8cf8fdc1f621e3c89de2a4753ae68"
	cases := []struct {
		expiresAt uint64
		push      string
	}{
		{500_000_000, "040065cd1d"},
		{1_700_000_000, "0400f15365"},
		{0x7FFFFFFF, "04ffffff7f"},
		{0x80000000, "050000008000"},
		{0xFFFFFFFE, "05feffffff00"},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%#x", tc.expiresAt), func(t *testing.T) {
			terms := vectorTerms()
			terms.ExpiresAt = tc.expiresAt
			script, err := escrow.Script(terms, vectorKeys(3), 2)
			require.NoError(t, err)
			assert.Equal(t, fmt.Sprintf(template, tc.push), hex.EncodeToString(script))
		})
	}
}

func TestScriptRefuses(t *testing.T) {
	notOnCurve := append([]byte{0x02}, bytes.Repeat([]byte{0xFF}, 32)...)
	cases := []struct {
		name      string
		edit      func(*escrow.Terms)
		keys      [][]byte
		threshold int
		want      string
	}{
		{"no keys", nil, nil, 1, "threshold 1 is not a k of 0"},
		{"threshold 0", nil, vectorKeys(3), 0, "threshold 0 is not a k of 3"},
		{"threshold above n", nil, vectorKeys(3), 4, "threshold 4 is not a k of 3"},
		{"more than 20 keys", nil, vectorKeys(21), 2, "21 keys exceed"},
		{"expiry 0", func(e *escrow.Terms) { e.ExpiresAt = 0 }, vectorKeys(3), 2, "block height"},
		{"expiry a block height", func(e *escrow.Terms) { e.ExpiresAt = 499_999_999 }, vectorKeys(3), 2, "block height"},
		{"expiry beyond nLockTime", func(e *escrow.Terms) { e.ExpiresAt = 0x1_0000_0000 }, vectorKeys(3), 2, "largest lock time"},
		{"expiry at the largest lock time", func(e *escrow.Terms) { e.ExpiresAt = 0xFFFFFFFF }, vectorKeys(3), 2, "largest lock time"},
		{"no counterparty", func(e *escrow.Terms) { e.Counterparty = nil }, vectorKeys(3), 2, "counterparty is 0 bytes, want a 20-byte HASH160"},
		{"zero counterparty", func(e *escrow.Terms) { e.Counterparty = make([]byte, 20) }, vectorKeys(3), 2, "zero HASH160"},
		{"counterparty too long", func(e *escrow.Terms) {
			e.Counterparty = fakePubKey(0x10)
		}, vectorKeys(3), 2, "counterparty is 33 bytes, want a 20-byte HASH160"},
		{"counterparty too short", func(e *escrow.Terms) { e.Counterparty = e.Counterparty[:19] }, vectorKeys(3), 2, "counterparty is 19 bytes, want a 20-byte HASH160"},
		{"key off the curve", nil, [][]byte{fakePubKey(0x20), notOnCurve}, 1, "key 1: parsing"},
		{"repeated key", nil, [][]byte{fakePubKey(0x20), fakePubKey(0x21), fakePubKey(0x20)}, 2, "keys 0 and 2 are the same key"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			terms := vectorTerms()
			if tc.edit != nil {
				tc.edit(&terms)
			}
			_, err := escrow.Script(terms, tc.keys, tc.threshold)
			require.ErrorContains(t, err, tc.want)
		})
	}
}
