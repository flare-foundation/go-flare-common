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

	"github.com/flare-foundation/go-flare-common/pkg/btc/forbidden"
	"github.com/flare-foundation/go-flare-common/pkg/contracts/forbiddenaddresslist"
)

var (
	_ forbidden.Lookup = (*forbiddenaddresslist.ForbiddenAddressListCaller)(nil)
	_ forbidden.Pager  = (*forbiddenaddresslist.ForbiddenAddressListCaller)(nil)
)

const (
	listedAddr  = "bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh"
	listedP2PKH = "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa"
	cleanAddr   = "bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq"
)

var (
	source = [32]byte{'B', 'T', 'C'}
	other  = [32]byte{'t', 'e', 's', 't', 'B', 'T', 'C'}
)

// fakeList is an in-memory list per source, with a version, that records the
// block of every read.
type fakeList struct {
	hashes  map[[32]byte][][32]byte
	version map[[32]byte]uint64

	blocks  []*big.Int
	lookups int
	pages   int
	err     error
	// onPage, when set, runs before each page is served (to change the list mid-read).
	onPage func(f *fakeList, page int)
}

func newList(src [32]byte, addrs ...string) *fakeList {
	f := &fakeList{hashes: map[[32]byte][][32]byte{}, version: map[[32]byte]uint64{}}
	f.add(src, addrs...)
	return f
}

func (f *fakeList) add(src [32]byte, addrs ...string) {
	for _, a := range addrs {
		f.hashes[src] = append(f.hashes[src], forbidden.AddressHash(a))
	}
	if len(addrs) > 0 {
		f.version[src]++
	}
}

func (f *fakeList) IsForbiddenHash(opts *bind.CallOpts, src [32]byte, h [32]byte) (bool, error) {
	f.blocks = append(f.blocks, opts.BlockNumber)
	f.lookups++
	if f.err != nil {
		return false, f.err
	}
	return slices.Contains(f.hashes[src], h), nil
}

func (f *fakeList) GetForbiddenAddressHashes(opts *bind.CallOpts, src [32]byte, start, count *big.Int) (forbidden.Page, error) {
	f.blocks = append(f.blocks, opts.BlockNumber)
	if f.onPage != nil {
		f.onPage(f, f.pages)
	}
	f.pages++
	if f.err != nil {
		return forbidden.Page{}, f.err
	}
	all := f.hashes[src]
	from := min(int(start.Int64()), len(all))
	to := min(from+int(count.Int64()), len(all))
	return forbidden.Page{
		Hashes:     slices.Clone(all[from:to]),
		TotalCount: big.NewInt(int64(len(all))),
		Version:    f.version[src],
	}, nil
}

func (f *fakeList) GetVersion(opts *bind.CallOpts, src [32]byte) (uint64, error) {
	f.blocks = append(f.blocks, opts.BlockNumber)
	if f.err != nil {
		return 0, f.err
	}
	return f.version[src], nil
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

func TestSnapshotScreenAgreesWithScreen(t *testing.T) {
	for _, tt := range screenCases {
		t.Run(tt.name, func(t *testing.T) {
			list := newList(source, listedAddr, listedP2PKH)
			s, err := forbidden.ReadSnapshot(context.Background(), list, big.NewInt(77), source, 1)
			require.NoError(t, err)
			res := s.Screen(tt.inputs)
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

	s, err := forbidden.ReadSnapshot(context.Background(), list, big.NewInt(1), source, 0)
	require.NoError(t, err)
	assert.Equal(t, 0, s.Len())
	assert.False(t, s.Screen([]string{listedAddr}).Forbidden)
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

func TestReadsRefuseWithoutBlock(t *testing.T) {
	list := newList(source)
	_, err := forbidden.Screen(context.Background(), list, nil, source, nil)
	require.ErrorIs(t, err, forbidden.ErrNoBlock)
	_, err = forbidden.ReadSnapshot(context.Background(), list, nil, source, 0)
	require.ErrorIs(t, err, forbidden.ErrNoBlock)
	_, err = forbidden.NewCache(list, 0).Snapshot(context.Background(), nil, source)
	require.ErrorIs(t, err, forbidden.ErrNoBlock)
}

func TestFailedReadIsAnError(t *testing.T) {
	list := newList(source)
	list.err = errors.New("rpc down")

	_, err := forbidden.Screen(context.Background(), list, big.NewInt(1), source, []string{cleanAddr})
	require.Error(t, err)
	_, err = forbidden.ReadSnapshot(context.Background(), list, big.NewInt(1), source, 0)
	require.Error(t, err)
	_, err = forbidden.NewCache(list, 0).Snapshot(context.Background(), big.NewInt(1), source)
	require.Error(t, err)
}

func TestReadSnapshotPagesAtOneBlock(t *testing.T) {
	addrs := []string{listedAddr, listedP2PKH, "3J98t1WpEZ73CNmQviecrnyiWrnqRhWNLy", "tb1qw508d6qejxtdg4y5r3zarvary0c5xw7kxpjzsx", "bcrt1qabc"}
	list := newList(source, addrs...)

	s, err := forbidden.ReadSnapshot(context.Background(), list, big.NewInt(42), source, 2)
	require.NoError(t, err)
	assert.Equal(t, len(addrs), s.Len())
	assert.Equal(t, uint64(1), s.Version)
	assert.Equal(t, big.NewInt(42), s.Block)
	assert.Equal(t, source, s.SourceID)
	assert.Equal(t, 3, list.pages, "five entries in pages of two")
	for _, a := range addrs {
		assert.True(t, s.Contains(forbidden.AddressHash(a)), a)
	}
	assert.False(t, s.Contains(forbidden.AddressHash(cleanAddr)))
	for _, b := range list.blocks {
		assert.Equal(t, big.NewInt(42), b)
	}
}

func TestReadSnapshotEmptyList(t *testing.T) {
	list := newList(source)
	s, err := forbidden.ReadSnapshot(context.Background(), list, big.NewInt(1), source, 0)
	require.NoError(t, err)
	assert.Equal(t, 0, s.Len())
	assert.Equal(t, uint64(0), s.Version)
	assert.Equal(t, 1, list.pages)
}

func TestReadSnapshotStartsAgainWhenTheVersionMoves(t *testing.T) {
	list := newList(source, listedAddr, cleanAddr)
	list.onPage = func(f *fakeList, page int) {
		if page == 1 {
			f.add(source, listedP2PKH)
		}
	}
	s, err := forbidden.ReadSnapshot(context.Background(), list, big.NewInt(1), source, 1)
	require.NoError(t, err)
	assert.Equal(t, uint64(2), s.Version)
	assert.Equal(t, 3, s.Len())
	assert.True(t, s.Contains(forbidden.AddressHash(listedP2PKH)))
}

func TestReadSnapshotGivesUpWhenTheVersionNeverSettles(t *testing.T) {
	list := newList(source, listedAddr, cleanAddr)
	n := 0
	list.onPage = func(f *fakeList, page int) {
		if page%2 == 1 {
			n++
			f.add(source, string(rune('a'+n)))
		}
	}
	_, err := forbidden.ReadSnapshot(context.Background(), list, big.NewInt(1), source, 1)
	require.ErrorIs(t, err, forbidden.ErrVersionChanged)
}

// shortList reports a total count one more than its pages hold.
type shortList struct{ *fakeList }

func (s shortList) GetForbiddenAddressHashes(opts *bind.CallOpts, src [32]byte, start, count *big.Int) (forbidden.Page, error) {
	p, err := s.fakeList.GetForbiddenAddressHashes(opts, src, start, count)
	p.TotalCount = new(big.Int).Add(p.TotalCount, big.NewInt(1))
	return p, err
}

func TestReadSnapshotRefusesPagesShortOfTheTotal(t *testing.T) {
	_, err := forbidden.ReadSnapshot(context.Background(), shortList{newList(source, listedAddr)}, big.NewInt(1), source, 10)
	require.ErrorIs(t, err, forbidden.ErrVersionChanged)
}

func TestCacheRereadsOnlyWhenTheVersionMoves(t *testing.T) {
	list := newList(source, listedAddr)
	c := forbidden.NewCache(list, 0)
	ctx := context.Background()

	s1, err := c.Snapshot(ctx, big.NewInt(10), source)
	require.NoError(t, err)
	require.Equal(t, 1, list.pages)

	s2, err := c.Snapshot(ctx, big.NewInt(11), source)
	require.NoError(t, err)
	assert.Same(t, s1, s2, "same version, same snapshot")
	assert.Equal(t, 1, list.pages, "no page read for an unchanged version")

	list.add(source, listedP2PKH)
	s3, err := c.Snapshot(ctx, big.NewInt(12), source)
	require.NoError(t, err)
	assert.Equal(t, 2, list.pages)
	assert.Equal(t, uint64(2), s3.Version)
	assert.True(t, s3.Screen([]string{listedP2PKH}).Forbidden)

	o, err := c.Snapshot(ctx, big.NewInt(12), other)
	require.NoError(t, err)
	assert.Equal(t, 0, o.Len(), "sources are cached apart")
}

func TestCacheKeepsItsSnapshotWhenARereadFails(t *testing.T) {
	list := newList(source, listedAddr)
	c := forbidden.NewCache(list, 0)
	ctx := context.Background()

	s1, err := c.Snapshot(ctx, big.NewInt(10), source)
	require.NoError(t, err)

	list.add(source, listedP2PKH)
	list.err = errors.New("rpc down")
	_, err = c.Snapshot(ctx, big.NewInt(11), source)
	require.Error(t, err)

	list.err = nil
	list.version[source] = 1 // the cached snapshot's version
	s2, err := c.Snapshot(ctx, big.NewInt(12), source)
	require.NoError(t, err)
	assert.Same(t, s1, s2)
}
