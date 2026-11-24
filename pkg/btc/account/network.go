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

// coinNetworks maps each coin type to its networks, the one its keys are handled with first.
var coinNetworks = map[uint32][]*chaincfg.Params{
	CoinTypeBitcoin: {&chaincfg.MainNetParams},
	CoinTypeTestnet: {&chaincfg.TestNet3Params, &chaincfg.SigNetParams, &chaincfg.RegressionNetParams},
}

// networkCoins maps each network to its coin type.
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

// NetworksForCoinType returns a copy of the networks of a coin type, the one its keys are handled
// with first.
func NetworksForCoinType(coinType uint32) ([]*chaincfg.Params, error) {
	nets, ok := coinNetworks[coinType]
	if !ok {
		return nil, fmt.Errorf("coin type %d is not supported", coinType)
	}
	return slices.Clone(nets), nil
}

// KeyParamsForCoinType returns the network a coin type's keys are handled with.
func KeyParamsForCoinType(coinType uint32) (*chaincfg.Params, error) {
	nets, ok := coinNetworks[coinType]
	if !ok {
		return nil, fmt.Errorf("coin type %d is not supported", coinType)
	}
	return nets[0], nil
}
