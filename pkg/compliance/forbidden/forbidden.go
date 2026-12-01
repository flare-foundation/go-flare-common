// Package forbidden screens a source chain's addresses against the forbidden address list of
// flare-smart-contracts-v2 (IForbiddenAddressList), which keeps one list per FDC source id. It
// computes WalletDeposit's hasForbiddenInputAddress: whether any of a deposit's funding addresses,
// a Bitcoin transaction's input addresses or an XRPL payment's sending account, is on the list of
// the proof's source as it stood at one Flare block.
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

// Result is the outcome of screening one deposit's funding addresses.
type Result struct {
	// Forbidden is hasForbiddenInputAddress: at least one address is listed.
	Forbidden bool
	// Listed are the indices, in the order given, of the listed addresses.
	Listed []int
}

// ErrNoBlock is returned by Screen when it is given a nil Flare block number.
var ErrNoBlock = errors.New("a Flare block number is required")

// Canonical returns the form of an address the list is keyed by: a Bitcoin Bech32 or Bech32m
// (SegWit) address, with prefix bc1, tb1 or bcrt1 in either case, is lowercased; any other
// address, a Bitcoin Base58 one or an XRPL classic one, is returned as written.
func Canonical(address string) string {
	lower := strings.ToLower(address)
	for _, hrp := range []string{"bc1", "tb1", "bcrt1"} {
		if strings.HasPrefix(lower, hrp) {
			return lower
		}
	}
	return address
}

// AddressHash returns the list's key for an address: keccak256 of its canonical form, the FDC's
// standard address hash.
func AddressHash(address string) common.Hash {
	return crypto.Keccak256Hash([]byte(Canonical(address)))
}

// Screen reports whether any of addresses is on the source's list, looking each distinct address
// up with isForbiddenHash at block. addresses are the funding addresses as the source's node
// reports them: a Bitcoin transaction's input prevout addresses, an XRPL payment's sending
// account. An empty one, such as a coinbase input or a script with no address form, never matches
// and is not looked up. Addresses are not validated: one in another form, or of another network,
// cannot be on the list and does not match.
//
// Every read uses block, so the verdict is the list as it stood there. A nil block returns
// ErrNoBlock, and any failed read is returned as an error, never treated as an empty list.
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
