// Package forbidden screens a Bitcoin transaction's inputs against the
// forbidden address list of flare-smart-contracts-v2 (IForbiddenAddressList).
// It computes WalletDeposit's hasForbiddenInputAddress: true when any input
// spends from an address on the list of the proof's source, as the list stood
// at one Flare block.
//
// The contract keeps one list per FDC source id and keys each entry by the
// address hash keccak256(bytes(address)) of the address in its canonical form
// (Canonical, AddressHash). Screen looks up each input's hash with
// isForbiddenHash at one block. A failed read is returned as an error, never
// treated as an empty list.
package forbidden

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Lookup is the part of IForbiddenAddressList that Screen reads.
// *forbiddenaddresslist.ForbiddenAddressListCaller implements it.
type Lookup interface {
	IsForbiddenHash(opts *bind.CallOpts, sourceID [32]byte, addressHash [32]byte) (bool, error)
}

// Result is the outcome of screening one transaction.
type Result struct {
	// Forbidden is hasForbiddenInputAddress: at least one input is listed.
	Forbidden bool
	// Listed are the indices, in the order given, of the inputs whose address is listed.
	Listed []int
}

// ErrNoBlock is returned by Screen when it is given a nil Flare block number.
var ErrNoBlock = errors.New("a Flare block number is required")

// Canonical returns the form of a Bitcoin address the list is keyed by: a
// Bech32 or Bech32m (SegWit) address, with prefix bc1, tb1 or bcrt1 in either
// case, is lowercased; any other address is returned as written.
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
// an empty one (a coinbase input, or a script with no address form) never
// matches and is not looked up.
//
// Every read uses block, so the verdict is the list as it stood there. A nil
// block returns ErrNoBlock, and any failed read is returned as an error.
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
