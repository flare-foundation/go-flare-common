package account

import (
	"errors"
	"fmt"
	"slices"

	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/wire"
)

// SLIP-44 coin types of the wallet-level key m/87'/coin'.
const (
	CoinTypeBitcoin uint32 = 0
	CoinTypeTestnet uint32 = 1
)

// coinNetworks maps each coin type to the Bitcoin networks under it. The test
// networks share coin type 1 and the tpub version bytes and differ only in
// address encoding. The first network of each coin type is the one its keys
// are handled with.
var coinNetworks = map[uint32][]*chaincfg.Params{
	CoinTypeBitcoin: {&chaincfg.MainNetParams},
	CoinTypeTestnet: {&chaincfg.TestNet3Params, &chaincfg.SigNetParams, &chaincfg.RegressionNetParams},
}

// networkCoins maps each network to its coin type. It is built from
// coinNetworks, so the two directions cannot disagree.
var networkCoins = func() map[wire.BitcoinNet]uint32 {
	m := make(map[wire.BitcoinNet]uint32)
	for coin, nets := range coinNetworks {
		for _, params := range nets {
			m[params.Net] = coin
		}
	}
	return m
}()

// CoinTypeFor returns the coin type of a network: 0 on mainnet, 1 on every
// test network.
func CoinTypeFor(params *chaincfg.Params) (uint32, error) {
	if params == nil {
		return 0, errors.New("no network parameters")
	}
	coin, ok := networkCoins[params.Net]
	if !ok {
		return 0, fmt.Errorf("network %q has no coin type", params.Name)
	}
	return coin, nil
}

// NetworksForCoinType returns the networks of a coin type, starting with the one its keys are
// handled with (KeyParamsForCoinType). An address of the coin type may be encoded for any of them.
// The returned slice is a copy.
func NetworksForCoinType(coinType uint32) ([]*chaincfg.Params, error) {
	nets, ok := coinNetworks[coinType]
	if !ok {
		return nil, fmt.Errorf("coin type %d is not supported", coinType)
	}
	return slices.Clone(nets), nil
}

// KeyParamsForCoinType returns the parameters a coin type's keys are derived
// and checked with. They are not for address encoding, which differs between
// the test networks; NetworksForCoinType lists those.
func KeyParamsForCoinType(coinType uint32) (*chaincfg.Params, error) {
	nets, ok := coinNetworks[coinType]
	if !ok {
		return nil, fmt.Errorf("coin type %d is not supported", coinType)
	}
	return nets[0], nil
}
