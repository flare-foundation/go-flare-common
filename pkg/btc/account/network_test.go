package account

import (
	"bytes"
	"testing"

	"github.com/btcsuite/btcd/chaincfg"
)

// TestCoinTypeAndNetworksAgree checks that each coin type's key parameters are its first network,
// that every network listed under a coin type maps back to it and shares its version bytes, and
// that every test network is coin type 1.
func TestCoinTypeAndNetworksAgree(t *testing.T) {
	for coin, want := range map[uint32]*chaincfg.Params{
		CoinTypeBitcoin: &chaincfg.MainNetParams,
		CoinTypeTestnet: &chaincfg.TestNet3Params,
	} {
		keyParams, err := KeyParamsForCoinType(coin)
		if err != nil {
			t.Fatalf("coin %d: %v", coin, err)
		}
		if keyParams != want {
			t.Fatalf("coin %d: keys are handled with %s, want %s", coin, keyParams.Name, want.Name)
		}
		nets, err := NetworksForCoinType(coin)
		if err != nil {
			t.Fatalf("coin %d: %v", coin, err)
		}
		for _, params := range nets {
			got, err := CoinTypeFor(params)
			if err != nil {
				t.Fatalf("%s: %v", params.Name, err)
			}
			if got != coin {
				t.Fatalf("%s maps to coin %d, but is listed under %d", params.Name, got, coin)
			}
			if !bytes.Equal(params.HDPublicKeyID[:], keyParams.HDPublicKeyID[:]) {
				t.Fatalf("%s does not share coin %d's extended-key version bytes", params.Name, coin)
			}
		}
	}

	for _, params := range []*chaincfg.Params{&chaincfg.TestNet3Params, &chaincfg.SigNetParams, &chaincfg.RegressionNetParams} {
		if coin, err := CoinTypeFor(params); err != nil || coin != CoinTypeTestnet {
			t.Fatalf("%s: coin %d, %v; want %d", params.Name, coin, err, CoinTypeTestnet)
		}
	}
}

func TestCoinTypeRefusesUnknownInput(t *testing.T) {
	if _, err := CoinTypeFor(nil); err == nil {
		t.Fatal("nil parameters were given a coin type")
	}
	custom := chaincfg.CustomSignetParams([]byte{0x51}, nil)
	if _, err := CoinTypeFor(&custom); err == nil {
		t.Fatal("a custom signet was given a coin type")
	}
	if _, err := NetworksForCoinType(2); err == nil {
		t.Fatal("coin type 2 was given networks")
	}
	if _, err := KeyParamsForCoinType(2); err == nil {
		t.Fatal("coin type 2 was given key parameters")
	}
}

// TestNetworksForCoinTypeReturnsACopy checks that editing a slice NetworksForCoinType returned
// does not change its later results.
func TestNetworksForCoinTypeReturnsACopy(t *testing.T) {
	a, err := NetworksForCoinType(CoinTypeTestnet)
	if err != nil {
		t.Fatal(err)
	}
	a[0] = nil
	b, err := NetworksForCoinType(CoinTypeTestnet)
	if err != nil {
		t.Fatal(err)
	}
	if b[0] != &chaincfg.TestNet3Params {
		t.Fatalf("the table changed under a caller's edit: first network is %v", b[0])
	}
}
