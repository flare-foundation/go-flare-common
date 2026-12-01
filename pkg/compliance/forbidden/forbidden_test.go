package forbidden_test

import (
	"context"
	"errors"
	"math/big"
	"slices"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flare-foundation/go-flare-common/pkg/compliance/forbidden"
	"github.com/flare-foundation/go-flare-common/pkg/contracts/forbiddenaddresslist"
)

var _ forbidden.Lookup = (*forbiddenaddresslist.ForbiddenAddressListCaller)(nil)

const (
	listedAddr  = "bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh"
	listedP2PKH = "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa"
	cleanAddr   = "bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq"
)

var (
	source = [32]byte{'B', 'T', 'C'}
	other  = [32]byte{'t', 'e', 's', 't', 'B', 'T', 'C'}
)

// fakeList is an in-memory list per source that records the block of every read.
type fakeList struct {
	hashes map[[32]byte][][32]byte

	blocks  []*big.Int
	lookups int
	err     error
}

func newList(src [32]byte, addrs ...string) *fakeList {
	f := &fakeList{hashes: map[[32]byte][][32]byte{}}
	for _, a := range addrs {
		f.hashes[src] = append(f.hashes[src], forbidden.AddressHash(a))
	}
	return f
}

func (f *fakeList) IsForbiddenHash(opts *bind.CallOpts, src [32]byte, h [32]byte) (bool, error) {
	f.blocks = append(f.blocks, opts.BlockNumber)
	f.lookups++
	if f.err != nil {
		return false, f.err
	}
	return slices.Contains(f.hashes[src], h), nil
}

func TestCanonical(t *testing.T) {
	tests := []struct{ in, want string }{
		{"BC1QXY2KGDYGJRSQTZQ2N0YRF2493P83KKFJHX0WLH", listedAddr},
		{listedAddr, listedAddr},
		{"TB1QW508D6QEJXTDG4Y5R3ZARVARY0C5XW7KXPJZSX", "tb1qw508d6qejxtdg4y5r3zarvary0c5xw7kxpjzsx"},
		{"BCRT1QABC", "bcrt1qabc"},
		{listedP2PKH, listedP2PKH},
		{"3J98t1WpEZ73CNmQviecrnyiWrnqRhWNLy", "3J98t1WpEZ73CNmQviecrnyiWrnqRhWNLy"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, forbidden.Canonical(tt.in))
	}
}

func TestAddressHashIsKeccakOfCanonical(t *testing.T) {
	assert.Equal(t, crypto.Keccak256Hash([]byte(listedAddr)), forbidden.AddressHash("BC1QXY2KGDYGJRSQTZQ2N0YRF2493P83KKFJHX0WLH"))
}

var screenCases = []struct {
	name       string
	inputs     []string
	wantFlag   bool
	wantListed []int
}{
	{"no listed input", []string{cleanAddr}, false, nil},
	{"one listed input among clean ones", []string{cleanAddr, listedAddr, cleanAddr}, true, []int{1}},
	{"every listed input reported", []string{listedP2PKH, cleanAddr, listedAddr, listedAddr}, true, []int{0, 2, 3}},
	{"uppercase bech32 matches", []string{"BC1QXY2KGDYGJRSQTZQ2N0YRF2493P83KKFJHX0WLH"}, true, []int{0}},
	{"coinbase or no-address input cannot match", []string{""}, false, nil},
	{"no inputs", nil, false, nil},
}

func TestScreen(t *testing.T) {
	for _, tt := range screenCases {
		t.Run(tt.name, func(t *testing.T) {
			list := newList(source, listedAddr, listedP2PKH)
			res, err := forbidden.Screen(context.Background(), list, big.NewInt(77), source, tt.inputs)
			require.NoError(t, err)
			assert.Equal(t, tt.wantFlag, res.Forbidden)
			assert.Equal(t, tt.wantListed, res.Listed)
		})
	}
}

func TestScreenIsPerSource(t *testing.T) {
	list := newList(other, listedAddr)
	res, err := forbidden.Screen(context.Background(), list, big.NewInt(1), source, []string{listedAddr})
	require.NoError(t, err)
	assert.False(t, res.Forbidden, "an address listed under another source does not flag this one")
}

func TestScreenReadsEverythingAtOneBlock(t *testing.T) {
	list := newList(source, listedAddr)
	_, err := forbidden.Screen(context.Background(), list, big.NewInt(1234), source,
		[]string{listedAddr, cleanAddr, listedAddr})
	require.NoError(t, err)
	require.Equal(t, 2, list.lookups, "one lookup per distinct address")
	for _, b := range list.blocks {
		assert.Equal(t, big.NewInt(1234), b)
	}
}

func TestScreenRefusesWithoutBlock(t *testing.T) {
	_, err := forbidden.Screen(context.Background(), newList(source), nil, source, nil)
	require.ErrorIs(t, err, forbidden.ErrNoBlock)
}

func TestFailedReadIsAnError(t *testing.T) {
	list := newList(source)
	list.err = errors.New("rpc down")

	_, err := forbidden.Screen(context.Background(), list, big.NewInt(1), source, []string{cleanAddr})
	require.Error(t, err)
}
