// Package forbidden screens a Bitcoin transaction's inputs against the
// forbidden address list of flare-smart-contracts-v2 (IForbiddenAddressList).
//
// It computes WalletDeposit's hasForbiddenInputAddress: true when any input
// spends from an address on the list of the proof's source, as the list stood
// at one Flare block. There is no threshold and no sum of values: one listed
// input is enough. Every verifier must compute it the same way, or their votes
// split, so the rule lives here once.
//
// The list keeps one list per FDC source id and keys each entry by the
// standard address hash, keccak256(bytes(address)), of the address in its
// canonical form (Canonical, AddressHash).
//
// There are two ways to read it, and both give the same verdict:
//
//   - Screen looks up each input's hash with isForbiddenHash at the block.
//   - ReadSnapshot pages the source's hashes with getForbiddenAddressHashes at
//     the block, all under one version, into a Snapshot that screens without
//     further reads. A Cache keeps the snapshot per source and re-reads only
//     when getVersion at a later block shows the version moved.
//
// Any failed read is an error, never an empty list: a verifier that cannot
// read the list cannot answer.
package forbidden

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Lookup is the part of IForbiddenAddressList that Screen reads.
// *forbiddenaddresslist.ForbiddenAddressListCaller implements it.
type Lookup interface {
	IsForbiddenHash(opts *bind.CallOpts, sourceID [32]byte, addressHash [32]byte) (bool, error)
}

// Page is one page of getForbiddenAddressHashes, as the abigen binding returns it.
type Page = struct {
	Hashes     [][32]byte
	TotalCount *big.Int
	Version    uint64
}

// Pager is the part of IForbiddenAddressList that ReadSnapshot and Cache read.
// *forbiddenaddresslist.ForbiddenAddressListCaller implements it.
type Pager interface {
	GetForbiddenAddressHashes(opts *bind.CallOpts, sourceID [32]byte, start *big.Int, count *big.Int) (Page, error)
	GetVersion(opts *bind.CallOpts, sourceID [32]byte) (uint64, error)
}

// Result is the outcome of screening one transaction.
type Result struct {
	// Forbidden is hasForbiddenInputAddress: at least one input is listed.
	Forbidden bool
	// Listed are the indices, in the order given, of the inputs whose address is listed.
	Listed []int
}

var (
	// ErrNoBlock is returned when a read is not given the Flare block to read at.
	ErrNoBlock = errors.New("a Flare block number is required")
	// ErrVersionChanged is returned by ReadSnapshot when the pages it read
	// never agreed on one version and one total count.
	ErrVersionChanged = errors.New("the list changed while it was paged")
)

// DefaultPageSize is the page size ReadSnapshot uses when given zero.
const DefaultPageSize = 500

// maxSnapshotAttempts bounds how often ReadSnapshot starts again when the
// pages disagree. At one fixed block they agree unless the node's state
// changed under the read, so a few attempts is plenty.
const maxSnapshotAttempts = 3

// Canonical returns the form of a Bitcoin address the list is keyed by:
// lowercase for a Bech32 or Bech32m (SegWit) address, Base58 as written.
func Canonical(address string) string {
	lower := strings.ToLower(address)
	for _, hrp := range []string{"bc1", "tb1", "bcrt1"} {
		if strings.HasPrefix(lower, hrp) {
			return lower
		}
	}
	return address
}

// AddressHash returns the list's key for an address: keccak256 of its canonical form.
func AddressHash(address string) common.Hash {
	return crypto.Keccak256Hash([]byte(Canonical(address)))
}

// Screen reports whether any of the inputs spends from an address on the
// source's list, looking each distinct address up with isForbiddenHash at
// block. addresses are the inputs' prevout addresses as the node reports them;
// an empty one (a coinbase input, or a script with no address form) cannot
// match and is not looked up.
//
// Every read uses block, so the verdict is the list as it stood there. Any
// failed read is returned as an error.
func Screen(ctx context.Context, list Lookup, block *big.Int, sourceID [32]byte, addresses []string) (Result, error) {
	if block == nil {
		return Result{}, ErrNoBlock
	}
	opts := &bind.CallOpts{Context: ctx, BlockNumber: block}

	var res Result
	seen := make(map[common.Hash]bool)
	for i, a := range addresses {
		if a == "" {
			continue
		}
		h := AddressHash(a)
		listed, ok := seen[h]
		if !ok {
			var err error
			listed, err = list.IsForbiddenHash(opts, sourceID, h)
			if err != nil {
				return Result{}, fmt.Errorf("looking up input %d at block %s: %w", i, block, err)
			}
			seen[h] = listed
		}
		if listed {
			res.Forbidden = true
			res.Listed = append(res.Listed, i)
		}
	}
	return res, nil
}

// Snapshot is one source's whole list under one version.
type Snapshot struct {
	// SourceID is the FDC source id the list belongs to.
	SourceID [32]byte
	// Version is the list's version every page was read under.
	Version uint64
	// Block is the Flare block the pages were read at.
	Block *big.Int

	hashes map[common.Hash]struct{}
}

// Len is the number of addresses on the list.
func (s *Snapshot) Len() int {
	return len(s.hashes)
}

// Contains reports whether the address hash is on the list.
func (s *Snapshot) Contains(addressHash common.Hash) bool {
	_, ok := s.hashes[addressHash]
	return ok
}

// Screen reports whether any of the inputs spends from a listed address, as
// the package-level Screen does, without reading the chain.
func (s *Snapshot) Screen(addresses []string) Result {
	var res Result
	for i, a := range addresses {
		if a != "" && s.Contains(AddressHash(a)) {
			res.Forbidden = true
			res.Listed = append(res.Listed, i)
		}
	}
	return res
}

// ReadSnapshot pages the source's address hashes at block, pageSize at a time
// (DefaultPageSize for zero). Every page must report the same version and
// total count, and the pages must hold exactly that many distinct hashes; if
// they do not, it starts again, and after a few attempts returns
// ErrVersionChanged. Any failed read is returned as an error.
func ReadSnapshot(ctx context.Context, list Pager, block *big.Int, sourceID [32]byte, pageSize uint64) (*Snapshot, error) {
	if block == nil {
		return nil, ErrNoBlock
	}
	if pageSize == 0 {
		pageSize = DefaultPageSize
	}
	opts := &bind.CallOpts{Context: ctx, BlockNumber: block}

	for range maxSnapshotAttempts {
		s, consistent, err := readPages(opts, list, sourceID, pageSize)
		if err != nil {
			return nil, err
		}
		if consistent {
			s.Block = new(big.Int).Set(block)
			return s, nil
		}
	}
	return nil, fmt.Errorf("paging source %x at block %s: %w", sourceID, block, ErrVersionChanged)
}

// readPages reads the list once, page by page. consistent is false when the
// pages disagree on the version or the total, or do not add up to the total.
func readPages(opts *bind.CallOpts, list Pager, sourceID [32]byte, pageSize uint64) (s *Snapshot, consistent bool, err error) {
	count := new(big.Int).SetUint64(pageSize)
	var total uint64
	for start := uint64(0); ; {
		page, err := list.GetForbiddenAddressHashes(opts, sourceID, new(big.Int).SetUint64(start), count)
		if err != nil {
			return nil, false, fmt.Errorf("reading hashes from %d at block %s: %w", start, opts.BlockNumber, err)
		}
		if page.TotalCount == nil || !page.TotalCount.IsUint64() {
			return nil, false, fmt.Errorf("reading hashes from %d at block %s: invalid total count", start, opts.BlockNumber)
		}
		if s == nil {
			total = page.TotalCount.Uint64()
			s = &Snapshot{SourceID: sourceID, Version: page.Version, hashes: make(map[common.Hash]struct{}, min(total, 1<<16))}
		} else if page.Version != s.Version || page.TotalCount.Uint64() != total {
			return nil, false, nil
		}
		if uint64(len(page.Hashes)) > pageSize {
			return nil, false, fmt.Errorf("reading hashes from %d at block %s: page longer than requested", start, opts.BlockNumber)
		}
		for _, h := range page.Hashes {
			s.hashes[h] = struct{}{}
		}
		start += uint64(len(page.Hashes))
		if start >= total || len(page.Hashes) == 0 {
			break
		}
	}
	if uint64(len(s.hashes)) != total {
		return nil, false, nil
	}
	return s, true, nil
}

// Cache keeps one Snapshot per source and re-reads a source's list only when
// its version moved. A version identifies the list's contents, since every
// change raises it, so a snapshot read at an earlier block answers for a later
// one with the same version. It is safe for concurrent use.
type Cache struct {
	list     Pager
	pageSize uint64

	mu    sync.Mutex
	snaps map[[32]byte]*Snapshot
}

// NewCache returns a cache over list that pages pageSize hashes at a time
// (DefaultPageSize for zero).
func NewCache(list Pager, pageSize uint64) *Cache {
	return &Cache{list: list, pageSize: pageSize, snaps: make(map[[32]byte]*Snapshot)}
}

// Snapshot returns the source's list as it stood at block: the cached snapshot
// when getVersion at block equals its version, a fresh ReadSnapshot otherwise.
// Any failed read is returned as an error and leaves the cache as it was.
func (c *Cache) Snapshot(ctx context.Context, block *big.Int, sourceID [32]byte) (*Snapshot, error) {
	if block == nil {
		return nil, ErrNoBlock
	}
	version, err := c.list.GetVersion(&bind.CallOpts{Context: ctx, BlockNumber: block}, sourceID)
	if err != nil {
		return nil, fmt.Errorf("reading the version of source %x at block %s: %w", sourceID, block, err)
	}

	c.mu.Lock()
	cached := c.snaps[sourceID]
	c.mu.Unlock()
	if cached != nil && cached.Version == version {
		return cached, nil
	}

	s, err := ReadSnapshot(ctx, c.list, block, sourceID, c.pageSize)
	if err != nil {
		return nil, err
	}
	if s.Version != version {
		return nil, fmt.Errorf("paging source %x at block %s: version %d, getVersion %d: %w", sourceID, block, s.Version, version, ErrVersionChanged)
	}

	c.mu.Lock()
	c.snaps[sourceID] = s
	c.mu.Unlock()
	return s, nil
}
