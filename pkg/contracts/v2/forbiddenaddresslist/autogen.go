// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package forbiddenaddresslist

import (
	"bytes"
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = bytes.Equal
	_ = errors.New
	_ = big.NewInt
	_ = common.Big1
	_ = types.BloomLookup
	_ = abi.ConvertType
)

// ForbiddenAddressListMetaData contains all meta data concerning the ForbiddenAddressList contract.
var ForbiddenAddressListMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"EvmAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MaintainerZero\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"sourceAddress\",\"type\":\"string\"}],\"name\":\"NonCanonicalAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyMaintainerOrImmediateGovernance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PersonalAccountProviderWithoutCode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"}],\"name\":\"UnsupportedSourceId\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"EvmListVersionChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"forbiddenAddress\",\"type\":\"string\"}],\"name\":\"ForbiddenAddressAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"forbiddenAddress\",\"type\":\"string\"}],\"name\":\"ForbiddenAddressRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"forbiddenAddress\",\"type\":\"address\"}],\"name\":\"ForbiddenEvmAddressAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"forbiddenAddress\",\"type\":\"address\"}],\"name\":\"ForbiddenEvmAddressRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"ListVersionChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"maintainers\",\"type\":\"address[]\"}],\"name\":\"MaintainersAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"maintainers\",\"type\":\"address[]\"}],\"name\":\"MaintainersRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"ownerAddress\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"personalAccount\",\"type\":\"address\"}],\"name\":\"PersonalAccountDerived\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"}],\"name\":\"PersonalAccountProviderSet\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string[]\",\"name\":\"_addresses\",\"type\":\"string[]\"}],\"name\":\"addForbiddenAddresses\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_addresses\",\"type\":\"address[]\"}],\"name\":\"addForbiddenEvmAddresses\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getEvmVersion\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_version\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"_start\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_count\",\"type\":\"uint256\"}],\"name\":\"getForbiddenAddressHashes\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_hashes\",\"type\":\"bytes32[]\"},{\"internalType\":\"uint256\",\"name\":\"_totalCount\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"_version\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"_start\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_count\",\"type\":\"uint256\"}],\"name\":\"getForbiddenAddresses\",\"outputs\":[{\"internalType\":\"string[]\",\"name\":\"_addresses\",\"type\":\"string[]\"},{\"internalType\":\"uint256\",\"name\":\"_totalCount\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"_version\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_start\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_count\",\"type\":\"uint256\"}],\"name\":\"getForbiddenEvmAddresses\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"_addresses\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"_totalCount\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"_version\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMaintainers\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"_maintainers\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNetwork\",\"outputs\":[{\"internalType\":\"enumIExternalNetwork.Network\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getPersonalAccountProvider\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getVersion\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_version\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"_address\",\"type\":\"string\"}],\"name\":\"isCanonicalAddress\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"_address\",\"type\":\"string\"}],\"name\":\"isForbidden\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"isForbiddenEvmAddress\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"_addressHash\",\"type\":\"bytes32\"}],\"name\":\"isForbiddenHash\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"isMaintainer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"lastAdditionTimestamp\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastEvmAdditionTimestamp\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "ForbiddenAddressList",
}

// ForbiddenAddressList is an auto generated Go binding around an Ethereum contract.
type ForbiddenAddressList struct {
	abi abi.ABI
}

// NewForbiddenAddressList creates a new instance of ForbiddenAddressList.
func NewForbiddenAddressList() *ForbiddenAddressList {
	parsed, err := ForbiddenAddressListMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ForbiddenAddressList{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ForbiddenAddressList) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackAddForbiddenAddresses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x92ee9203.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function addForbiddenAddresses(bytes32 _sourceId, string[] _addresses) returns()
func (forbiddenAddressList *ForbiddenAddressList) PackAddForbiddenAddresses(sourceId [32]byte, addresses []string) []byte {
	enc, err := forbiddenAddressList.abi.Pack("addForbiddenAddresses", sourceId, addresses)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAddForbiddenAddresses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x92ee9203.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function addForbiddenAddresses(bytes32 _sourceId, string[] _addresses) returns()
func (forbiddenAddressList *ForbiddenAddressList) TryPackAddForbiddenAddresses(sourceId [32]byte, addresses []string) ([]byte, error) {
	return forbiddenAddressList.abi.Pack("addForbiddenAddresses", sourceId, addresses)
}

// PackAddForbiddenEvmAddresses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe314d8c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function addForbiddenEvmAddresses(address[] _addresses) returns()
func (forbiddenAddressList *ForbiddenAddressList) PackAddForbiddenEvmAddresses(addresses []common.Address) []byte {
	enc, err := forbiddenAddressList.abi.Pack("addForbiddenEvmAddresses", addresses)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAddForbiddenEvmAddresses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe314d8c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function addForbiddenEvmAddresses(address[] _addresses) returns()
func (forbiddenAddressList *ForbiddenAddressList) TryPackAddForbiddenEvmAddresses(addresses []common.Address) ([]byte, error) {
	return forbiddenAddressList.abi.Pack("addForbiddenEvmAddresses", addresses)
}

// PackGetEvmVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xaa2bb222.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getEvmVersion() view returns(uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) PackGetEvmVersion() []byte {
	enc, err := forbiddenAddressList.abi.Pack("getEvmVersion")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetEvmVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xaa2bb222.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getEvmVersion() view returns(uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) TryPackGetEvmVersion() ([]byte, error) {
	return forbiddenAddressList.abi.Pack("getEvmVersion")
}

// UnpackGetEvmVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xaa2bb222.
//
// Solidity: function getEvmVersion() view returns(uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) UnpackGetEvmVersion(data []byte) (uint64, error) {
	out, err := forbiddenAddressList.abi.Unpack("getEvmVersion", data)
	if err != nil {
		return *new(uint64), err
	}
	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)
	return out0, nil
}

// PackGetForbiddenAddressHashes is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb48bfe6e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getForbiddenAddressHashes(bytes32 _sourceId, uint256 _start, uint256 _count) view returns(bytes32[] _hashes, uint256 _totalCount, uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) PackGetForbiddenAddressHashes(sourceId [32]byte, start *big.Int, count *big.Int) []byte {
	enc, err := forbiddenAddressList.abi.Pack("getForbiddenAddressHashes", sourceId, start, count)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetForbiddenAddressHashes is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb48bfe6e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getForbiddenAddressHashes(bytes32 _sourceId, uint256 _start, uint256 _count) view returns(bytes32[] _hashes, uint256 _totalCount, uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) TryPackGetForbiddenAddressHashes(sourceId [32]byte, start *big.Int, count *big.Int) ([]byte, error) {
	return forbiddenAddressList.abi.Pack("getForbiddenAddressHashes", sourceId, start, count)
}

// GetForbiddenAddressHashesOutput serves as a container for the return parameters of contract
// method GetForbiddenAddressHashes.
type GetForbiddenAddressHashesOutput struct {
	Hashes     [][32]byte
	TotalCount *big.Int
	Version    uint64
}

// UnpackGetForbiddenAddressHashes is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb48bfe6e.
//
// Solidity: function getForbiddenAddressHashes(bytes32 _sourceId, uint256 _start, uint256 _count) view returns(bytes32[] _hashes, uint256 _totalCount, uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) UnpackGetForbiddenAddressHashes(data []byte) (GetForbiddenAddressHashesOutput, error) {
	out, err := forbiddenAddressList.abi.Unpack("getForbiddenAddressHashes", data)
	outstruct := new(GetForbiddenAddressHashesOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Hashes = *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)
	outstruct.TotalCount = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	outstruct.Version = *abi.ConvertType(out[2], new(uint64)).(*uint64)
	return *outstruct, nil
}

// PackGetForbiddenAddresses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfea2fccc.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getForbiddenAddresses(bytes32 _sourceId, uint256 _start, uint256 _count) view returns(string[] _addresses, uint256 _totalCount, uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) PackGetForbiddenAddresses(sourceId [32]byte, start *big.Int, count *big.Int) []byte {
	enc, err := forbiddenAddressList.abi.Pack("getForbiddenAddresses", sourceId, start, count)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetForbiddenAddresses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfea2fccc.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getForbiddenAddresses(bytes32 _sourceId, uint256 _start, uint256 _count) view returns(string[] _addresses, uint256 _totalCount, uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) TryPackGetForbiddenAddresses(sourceId [32]byte, start *big.Int, count *big.Int) ([]byte, error) {
	return forbiddenAddressList.abi.Pack("getForbiddenAddresses", sourceId, start, count)
}

// GetForbiddenAddressesOutput serves as a container for the return parameters of contract
// method GetForbiddenAddresses.
type GetForbiddenAddressesOutput struct {
	Addresses  []string
	TotalCount *big.Int
	Version    uint64
}

// UnpackGetForbiddenAddresses is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfea2fccc.
//
// Solidity: function getForbiddenAddresses(bytes32 _sourceId, uint256 _start, uint256 _count) view returns(string[] _addresses, uint256 _totalCount, uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) UnpackGetForbiddenAddresses(data []byte) (GetForbiddenAddressesOutput, error) {
	out, err := forbiddenAddressList.abi.Unpack("getForbiddenAddresses", data)
	outstruct := new(GetForbiddenAddressesOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Addresses = *abi.ConvertType(out[0], new([]string)).(*[]string)
	outstruct.TotalCount = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	outstruct.Version = *abi.ConvertType(out[2], new(uint64)).(*uint64)
	return *outstruct, nil
}

// PackGetForbiddenEvmAddresses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x828cd7c9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getForbiddenEvmAddresses(uint256 _start, uint256 _count) view returns(address[] _addresses, uint256 _totalCount, uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) PackGetForbiddenEvmAddresses(start *big.Int, count *big.Int) []byte {
	enc, err := forbiddenAddressList.abi.Pack("getForbiddenEvmAddresses", start, count)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetForbiddenEvmAddresses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x828cd7c9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getForbiddenEvmAddresses(uint256 _start, uint256 _count) view returns(address[] _addresses, uint256 _totalCount, uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) TryPackGetForbiddenEvmAddresses(start *big.Int, count *big.Int) ([]byte, error) {
	return forbiddenAddressList.abi.Pack("getForbiddenEvmAddresses", start, count)
}

// GetForbiddenEvmAddressesOutput serves as a container for the return parameters of contract
// method GetForbiddenEvmAddresses.
type GetForbiddenEvmAddressesOutput struct {
	Addresses  []common.Address
	TotalCount *big.Int
	Version    uint64
}

// UnpackGetForbiddenEvmAddresses is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x828cd7c9.
//
// Solidity: function getForbiddenEvmAddresses(uint256 _start, uint256 _count) view returns(address[] _addresses, uint256 _totalCount, uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) UnpackGetForbiddenEvmAddresses(data []byte) (GetForbiddenEvmAddressesOutput, error) {
	out, err := forbiddenAddressList.abi.Unpack("getForbiddenEvmAddresses", data)
	outstruct := new(GetForbiddenEvmAddressesOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Addresses = *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	outstruct.TotalCount = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	outstruct.Version = *abi.ConvertType(out[2], new(uint64)).(*uint64)
	return *outstruct, nil
}

// PackGetMaintainers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd17f4225.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMaintainers() view returns(address[] _maintainers)
func (forbiddenAddressList *ForbiddenAddressList) PackGetMaintainers() []byte {
	enc, err := forbiddenAddressList.abi.Pack("getMaintainers")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMaintainers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd17f4225.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMaintainers() view returns(address[] _maintainers)
func (forbiddenAddressList *ForbiddenAddressList) TryPackGetMaintainers() ([]byte, error) {
	return forbiddenAddressList.abi.Pack("getMaintainers")
}

// UnpackGetMaintainers is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd17f4225.
//
// Solidity: function getMaintainers() view returns(address[] _maintainers)
func (forbiddenAddressList *ForbiddenAddressList) UnpackGetMaintainers(data []byte) ([]common.Address, error) {
	out, err := forbiddenAddressList.abi.Unpack("getMaintainers", data)
	if err != nil {
		return *new([]common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	return out0, nil
}

// PackGetNetwork is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x07e4b7e9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNetwork() view returns(uint8)
func (forbiddenAddressList *ForbiddenAddressList) PackGetNetwork() []byte {
	enc, err := forbiddenAddressList.abi.Pack("getNetwork")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNetwork is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x07e4b7e9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNetwork() view returns(uint8)
func (forbiddenAddressList *ForbiddenAddressList) TryPackGetNetwork() ([]byte, error) {
	return forbiddenAddressList.abi.Pack("getNetwork")
}

// UnpackGetNetwork is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x07e4b7e9.
//
// Solidity: function getNetwork() view returns(uint8)
func (forbiddenAddressList *ForbiddenAddressList) UnpackGetNetwork(data []byte) (uint8, error) {
	out, err := forbiddenAddressList.abi.Unpack("getNetwork", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackGetPersonalAccountProvider is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdb48dafb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPersonalAccountProvider(bytes32 _sourceId) view returns(address)
func (forbiddenAddressList *ForbiddenAddressList) PackGetPersonalAccountProvider(sourceId [32]byte) []byte {
	enc, err := forbiddenAddressList.abi.Pack("getPersonalAccountProvider", sourceId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPersonalAccountProvider is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdb48dafb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPersonalAccountProvider(bytes32 _sourceId) view returns(address)
func (forbiddenAddressList *ForbiddenAddressList) TryPackGetPersonalAccountProvider(sourceId [32]byte) ([]byte, error) {
	return forbiddenAddressList.abi.Pack("getPersonalAccountProvider", sourceId)
}

// UnpackGetPersonalAccountProvider is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdb48dafb.
//
// Solidity: function getPersonalAccountProvider(bytes32 _sourceId) view returns(address)
func (forbiddenAddressList *ForbiddenAddressList) UnpackGetPersonalAccountProvider(data []byte) (common.Address, error) {
	out, err := forbiddenAddressList.abi.Unpack("getPersonalAccountProvider", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9aaf9f08.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVersion(bytes32 _sourceId) view returns(uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) PackGetVersion(sourceId [32]byte) []byte {
	enc, err := forbiddenAddressList.abi.Pack("getVersion", sourceId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9aaf9f08.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVersion(bytes32 _sourceId) view returns(uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) TryPackGetVersion(sourceId [32]byte) ([]byte, error) {
	return forbiddenAddressList.abi.Pack("getVersion", sourceId)
}

// UnpackGetVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9aaf9f08.
//
// Solidity: function getVersion(bytes32 _sourceId) view returns(uint64 _version)
func (forbiddenAddressList *ForbiddenAddressList) UnpackGetVersion(data []byte) (uint64, error) {
	out, err := forbiddenAddressList.abi.Unpack("getVersion", data)
	if err != nil {
		return *new(uint64), err
	}
	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)
	return out0, nil
}

// PackIsCanonicalAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa7aa2971.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isCanonicalAddress(bytes32 _sourceId, string _address) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) PackIsCanonicalAddress(sourceId [32]byte, address string) []byte {
	enc, err := forbiddenAddressList.abi.Pack("isCanonicalAddress", sourceId, address)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsCanonicalAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa7aa2971.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isCanonicalAddress(bytes32 _sourceId, string _address) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) TryPackIsCanonicalAddress(sourceId [32]byte, address string) ([]byte, error) {
	return forbiddenAddressList.abi.Pack("isCanonicalAddress", sourceId, address)
}

// UnpackIsCanonicalAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa7aa2971.
//
// Solidity: function isCanonicalAddress(bytes32 _sourceId, string _address) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) UnpackIsCanonicalAddress(data []byte) (bool, error) {
	out, err := forbiddenAddressList.abi.Unpack("isCanonicalAddress", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackIsForbidden is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xec1e8c3b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isForbidden(bytes32 _sourceId, string _address) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) PackIsForbidden(sourceId [32]byte, address string) []byte {
	enc, err := forbiddenAddressList.abi.Pack("isForbidden", sourceId, address)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsForbidden is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xec1e8c3b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isForbidden(bytes32 _sourceId, string _address) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) TryPackIsForbidden(sourceId [32]byte, address string) ([]byte, error) {
	return forbiddenAddressList.abi.Pack("isForbidden", sourceId, address)
}

// UnpackIsForbidden is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xec1e8c3b.
//
// Solidity: function isForbidden(bytes32 _sourceId, string _address) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) UnpackIsForbidden(data []byte) (bool, error) {
	out, err := forbiddenAddressList.abi.Unpack("isForbidden", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackIsForbiddenEvmAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a7de9e0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isForbiddenEvmAddress(address _address) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) PackIsForbiddenEvmAddress(address common.Address) []byte {
	enc, err := forbiddenAddressList.abi.Pack("isForbiddenEvmAddress", address)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsForbiddenEvmAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a7de9e0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isForbiddenEvmAddress(address _address) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) TryPackIsForbiddenEvmAddress(address common.Address) ([]byte, error) {
	return forbiddenAddressList.abi.Pack("isForbiddenEvmAddress", address)
}

// UnpackIsForbiddenEvmAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2a7de9e0.
//
// Solidity: function isForbiddenEvmAddress(address _address) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) UnpackIsForbiddenEvmAddress(data []byte) (bool, error) {
	out, err := forbiddenAddressList.abi.Unpack("isForbiddenEvmAddress", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackIsForbiddenHash is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70b5b82e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isForbiddenHash(bytes32 _sourceId, bytes32 _addressHash) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) PackIsForbiddenHash(sourceId [32]byte, addressHash [32]byte) []byte {
	enc, err := forbiddenAddressList.abi.Pack("isForbiddenHash", sourceId, addressHash)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsForbiddenHash is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70b5b82e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isForbiddenHash(bytes32 _sourceId, bytes32 _addressHash) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) TryPackIsForbiddenHash(sourceId [32]byte, addressHash [32]byte) ([]byte, error) {
	return forbiddenAddressList.abi.Pack("isForbiddenHash", sourceId, addressHash)
}

// UnpackIsForbiddenHash is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70b5b82e.
//
// Solidity: function isForbiddenHash(bytes32 _sourceId, bytes32 _addressHash) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) UnpackIsForbiddenHash(data []byte) (bool, error) {
	out, err := forbiddenAddressList.abi.Unpack("isForbiddenHash", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackIsMaintainer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdd57366a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isMaintainer(address _address) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) PackIsMaintainer(address common.Address) []byte {
	enc, err := forbiddenAddressList.abi.Pack("isMaintainer", address)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsMaintainer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdd57366a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isMaintainer(address _address) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) TryPackIsMaintainer(address common.Address) ([]byte, error) {
	return forbiddenAddressList.abi.Pack("isMaintainer", address)
}

// UnpackIsMaintainer is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdd57366a.
//
// Solidity: function isMaintainer(address _address) view returns(bool)
func (forbiddenAddressList *ForbiddenAddressList) UnpackIsMaintainer(data []byte) (bool, error) {
	out, err := forbiddenAddressList.abi.Unpack("isMaintainer", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackLastAdditionTimestamp is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x91e2edfb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function lastAdditionTimestamp(bytes32 _sourceId) view returns(uint64)
func (forbiddenAddressList *ForbiddenAddressList) PackLastAdditionTimestamp(sourceId [32]byte) []byte {
	enc, err := forbiddenAddressList.abi.Pack("lastAdditionTimestamp", sourceId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLastAdditionTimestamp is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x91e2edfb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function lastAdditionTimestamp(bytes32 _sourceId) view returns(uint64)
func (forbiddenAddressList *ForbiddenAddressList) TryPackLastAdditionTimestamp(sourceId [32]byte) ([]byte, error) {
	return forbiddenAddressList.abi.Pack("lastAdditionTimestamp", sourceId)
}

// UnpackLastAdditionTimestamp is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x91e2edfb.
//
// Solidity: function lastAdditionTimestamp(bytes32 _sourceId) view returns(uint64)
func (forbiddenAddressList *ForbiddenAddressList) UnpackLastAdditionTimestamp(data []byte) (uint64, error) {
	out, err := forbiddenAddressList.abi.Unpack("lastAdditionTimestamp", data)
	if err != nil {
		return *new(uint64), err
	}
	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)
	return out0, nil
}

// PackLastEvmAdditionTimestamp is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd8470309.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function lastEvmAdditionTimestamp() view returns(uint64)
func (forbiddenAddressList *ForbiddenAddressList) PackLastEvmAdditionTimestamp() []byte {
	enc, err := forbiddenAddressList.abi.Pack("lastEvmAdditionTimestamp")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLastEvmAdditionTimestamp is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd8470309.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function lastEvmAdditionTimestamp() view returns(uint64)
func (forbiddenAddressList *ForbiddenAddressList) TryPackLastEvmAdditionTimestamp() ([]byte, error) {
	return forbiddenAddressList.abi.Pack("lastEvmAdditionTimestamp")
}

// UnpackLastEvmAdditionTimestamp is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd8470309.
//
// Solidity: function lastEvmAdditionTimestamp() view returns(uint64)
func (forbiddenAddressList *ForbiddenAddressList) UnpackLastEvmAdditionTimestamp(data []byte) (uint64, error) {
	out, err := forbiddenAddressList.abi.Unpack("lastEvmAdditionTimestamp", data)
	if err != nil {
		return *new(uint64), err
	}
	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)
	return out0, nil
}

// ForbiddenAddressListEvmListVersionChanged represents a EvmListVersionChanged event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListEvmListVersionChanged struct {
	Version uint64
	Raw     *types.Log // Blockchain specific contextual infos
}

const ForbiddenAddressListEvmListVersionChangedEventName = "EvmListVersionChanged"

// ContractEventName returns the user-defined event name.
func (ForbiddenAddressListEvmListVersionChanged) ContractEventName() string {
	return ForbiddenAddressListEvmListVersionChangedEventName
}

// UnpackEvmListVersionChangedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event EvmListVersionChanged(uint64 version)
func (forbiddenAddressList *ForbiddenAddressList) UnpackEvmListVersionChangedEvent(log *types.Log) (*ForbiddenAddressListEvmListVersionChanged, error) {
	event := "EvmListVersionChanged"
	if len(log.Topics) == 0 || log.Topics[0] != forbiddenAddressList.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(ForbiddenAddressListEvmListVersionChanged)
	if len(log.Data) > 0 {
		if err := forbiddenAddressList.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range forbiddenAddressList.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// ForbiddenAddressListForbiddenAddressAdded represents a ForbiddenAddressAdded event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListForbiddenAddressAdded struct {
	SourceId         [32]byte
	ForbiddenAddress string
	Raw              *types.Log // Blockchain specific contextual infos
}

const ForbiddenAddressListForbiddenAddressAddedEventName = "ForbiddenAddressAdded"

// ContractEventName returns the user-defined event name.
func (ForbiddenAddressListForbiddenAddressAdded) ContractEventName() string {
	return ForbiddenAddressListForbiddenAddressAddedEventName
}

// UnpackForbiddenAddressAddedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ForbiddenAddressAdded(bytes32 indexed sourceId, string forbiddenAddress)
func (forbiddenAddressList *ForbiddenAddressList) UnpackForbiddenAddressAddedEvent(log *types.Log) (*ForbiddenAddressListForbiddenAddressAdded, error) {
	event := "ForbiddenAddressAdded"
	if len(log.Topics) == 0 || log.Topics[0] != forbiddenAddressList.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(ForbiddenAddressListForbiddenAddressAdded)
	if len(log.Data) > 0 {
		if err := forbiddenAddressList.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range forbiddenAddressList.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// ForbiddenAddressListForbiddenAddressRemoved represents a ForbiddenAddressRemoved event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListForbiddenAddressRemoved struct {
	SourceId         [32]byte
	ForbiddenAddress string
	Raw              *types.Log // Blockchain specific contextual infos
}

const ForbiddenAddressListForbiddenAddressRemovedEventName = "ForbiddenAddressRemoved"

// ContractEventName returns the user-defined event name.
func (ForbiddenAddressListForbiddenAddressRemoved) ContractEventName() string {
	return ForbiddenAddressListForbiddenAddressRemovedEventName
}

// UnpackForbiddenAddressRemovedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ForbiddenAddressRemoved(bytes32 indexed sourceId, string forbiddenAddress)
func (forbiddenAddressList *ForbiddenAddressList) UnpackForbiddenAddressRemovedEvent(log *types.Log) (*ForbiddenAddressListForbiddenAddressRemoved, error) {
	event := "ForbiddenAddressRemoved"
	if len(log.Topics) == 0 || log.Topics[0] != forbiddenAddressList.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(ForbiddenAddressListForbiddenAddressRemoved)
	if len(log.Data) > 0 {
		if err := forbiddenAddressList.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range forbiddenAddressList.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// ForbiddenAddressListForbiddenEvmAddressAdded represents a ForbiddenEvmAddressAdded event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListForbiddenEvmAddressAdded struct {
	ForbiddenAddress common.Address
	Raw              *types.Log // Blockchain specific contextual infos
}

const ForbiddenAddressListForbiddenEvmAddressAddedEventName = "ForbiddenEvmAddressAdded"

// ContractEventName returns the user-defined event name.
func (ForbiddenAddressListForbiddenEvmAddressAdded) ContractEventName() string {
	return ForbiddenAddressListForbiddenEvmAddressAddedEventName
}

// UnpackForbiddenEvmAddressAddedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ForbiddenEvmAddressAdded(address indexed forbiddenAddress)
func (forbiddenAddressList *ForbiddenAddressList) UnpackForbiddenEvmAddressAddedEvent(log *types.Log) (*ForbiddenAddressListForbiddenEvmAddressAdded, error) {
	event := "ForbiddenEvmAddressAdded"
	if len(log.Topics) == 0 || log.Topics[0] != forbiddenAddressList.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(ForbiddenAddressListForbiddenEvmAddressAdded)
	if len(log.Data) > 0 {
		if err := forbiddenAddressList.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range forbiddenAddressList.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// ForbiddenAddressListForbiddenEvmAddressRemoved represents a ForbiddenEvmAddressRemoved event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListForbiddenEvmAddressRemoved struct {
	ForbiddenAddress common.Address
	Raw              *types.Log // Blockchain specific contextual infos
}

const ForbiddenAddressListForbiddenEvmAddressRemovedEventName = "ForbiddenEvmAddressRemoved"

// ContractEventName returns the user-defined event name.
func (ForbiddenAddressListForbiddenEvmAddressRemoved) ContractEventName() string {
	return ForbiddenAddressListForbiddenEvmAddressRemovedEventName
}

// UnpackForbiddenEvmAddressRemovedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ForbiddenEvmAddressRemoved(address indexed forbiddenAddress)
func (forbiddenAddressList *ForbiddenAddressList) UnpackForbiddenEvmAddressRemovedEvent(log *types.Log) (*ForbiddenAddressListForbiddenEvmAddressRemoved, error) {
	event := "ForbiddenEvmAddressRemoved"
	if len(log.Topics) == 0 || log.Topics[0] != forbiddenAddressList.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(ForbiddenAddressListForbiddenEvmAddressRemoved)
	if len(log.Data) > 0 {
		if err := forbiddenAddressList.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range forbiddenAddressList.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// ForbiddenAddressListListVersionChanged represents a ListVersionChanged event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListListVersionChanged struct {
	SourceId [32]byte
	Version  uint64
	Raw      *types.Log // Blockchain specific contextual infos
}

const ForbiddenAddressListListVersionChangedEventName = "ListVersionChanged"

// ContractEventName returns the user-defined event name.
func (ForbiddenAddressListListVersionChanged) ContractEventName() string {
	return ForbiddenAddressListListVersionChangedEventName
}

// UnpackListVersionChangedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ListVersionChanged(bytes32 indexed sourceId, uint64 version)
func (forbiddenAddressList *ForbiddenAddressList) UnpackListVersionChangedEvent(log *types.Log) (*ForbiddenAddressListListVersionChanged, error) {
	event := "ListVersionChanged"
	if len(log.Topics) == 0 || log.Topics[0] != forbiddenAddressList.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(ForbiddenAddressListListVersionChanged)
	if len(log.Data) > 0 {
		if err := forbiddenAddressList.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range forbiddenAddressList.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// ForbiddenAddressListMaintainersAdded represents a MaintainersAdded event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListMaintainersAdded struct {
	Maintainers []common.Address
	Raw         *types.Log // Blockchain specific contextual infos
}

const ForbiddenAddressListMaintainersAddedEventName = "MaintainersAdded"

// ContractEventName returns the user-defined event name.
func (ForbiddenAddressListMaintainersAdded) ContractEventName() string {
	return ForbiddenAddressListMaintainersAddedEventName
}

// UnpackMaintainersAddedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MaintainersAdded(address[] maintainers)
func (forbiddenAddressList *ForbiddenAddressList) UnpackMaintainersAddedEvent(log *types.Log) (*ForbiddenAddressListMaintainersAdded, error) {
	event := "MaintainersAdded"
	if len(log.Topics) == 0 || log.Topics[0] != forbiddenAddressList.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(ForbiddenAddressListMaintainersAdded)
	if len(log.Data) > 0 {
		if err := forbiddenAddressList.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range forbiddenAddressList.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// ForbiddenAddressListMaintainersRemoved represents a MaintainersRemoved event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListMaintainersRemoved struct {
	Maintainers []common.Address
	Raw         *types.Log // Blockchain specific contextual infos
}

const ForbiddenAddressListMaintainersRemovedEventName = "MaintainersRemoved"

// ContractEventName returns the user-defined event name.
func (ForbiddenAddressListMaintainersRemoved) ContractEventName() string {
	return ForbiddenAddressListMaintainersRemovedEventName
}

// UnpackMaintainersRemovedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MaintainersRemoved(address[] maintainers)
func (forbiddenAddressList *ForbiddenAddressList) UnpackMaintainersRemovedEvent(log *types.Log) (*ForbiddenAddressListMaintainersRemoved, error) {
	event := "MaintainersRemoved"
	if len(log.Topics) == 0 || log.Topics[0] != forbiddenAddressList.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(ForbiddenAddressListMaintainersRemoved)
	if len(log.Data) > 0 {
		if err := forbiddenAddressList.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range forbiddenAddressList.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// ForbiddenAddressListPersonalAccountDerived represents a PersonalAccountDerived event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListPersonalAccountDerived struct {
	SourceId        [32]byte
	OwnerAddress    string
	PersonalAccount common.Address
	Raw             *types.Log // Blockchain specific contextual infos
}

const ForbiddenAddressListPersonalAccountDerivedEventName = "PersonalAccountDerived"

// ContractEventName returns the user-defined event name.
func (ForbiddenAddressListPersonalAccountDerived) ContractEventName() string {
	return ForbiddenAddressListPersonalAccountDerivedEventName
}

// UnpackPersonalAccountDerivedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event PersonalAccountDerived(bytes32 indexed sourceId, string ownerAddress, address personalAccount)
func (forbiddenAddressList *ForbiddenAddressList) UnpackPersonalAccountDerivedEvent(log *types.Log) (*ForbiddenAddressListPersonalAccountDerived, error) {
	event := "PersonalAccountDerived"
	if len(log.Topics) == 0 || log.Topics[0] != forbiddenAddressList.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(ForbiddenAddressListPersonalAccountDerived)
	if len(log.Data) > 0 {
		if err := forbiddenAddressList.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range forbiddenAddressList.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// ForbiddenAddressListPersonalAccountProviderSet represents a PersonalAccountProviderSet event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListPersonalAccountProviderSet struct {
	SourceId [32]byte
	Provider common.Address
	Raw      *types.Log // Blockchain specific contextual infos
}

const ForbiddenAddressListPersonalAccountProviderSetEventName = "PersonalAccountProviderSet"

// ContractEventName returns the user-defined event name.
func (ForbiddenAddressListPersonalAccountProviderSet) ContractEventName() string {
	return ForbiddenAddressListPersonalAccountProviderSetEventName
}

// UnpackPersonalAccountProviderSetEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event PersonalAccountProviderSet(bytes32 indexed sourceId, address provider)
func (forbiddenAddressList *ForbiddenAddressList) UnpackPersonalAccountProviderSetEvent(log *types.Log) (*ForbiddenAddressListPersonalAccountProviderSet, error) {
	event := "PersonalAccountProviderSet"
	if len(log.Topics) == 0 || log.Topics[0] != forbiddenAddressList.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(ForbiddenAddressListPersonalAccountProviderSet)
	if len(log.Data) > 0 {
		if err := forbiddenAddressList.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range forbiddenAddressList.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (forbiddenAddressList *ForbiddenAddressList) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], forbiddenAddressList.abi.Errors["EvmAddressZero"].ID.Bytes()[:4]) {
		return forbiddenAddressList.UnpackEvmAddressZeroError(raw[4:])
	}
	if bytes.Equal(raw[:4], forbiddenAddressList.abi.Errors["MaintainerZero"].ID.Bytes()[:4]) {
		return forbiddenAddressList.UnpackMaintainerZeroError(raw[4:])
	}
	if bytes.Equal(raw[:4], forbiddenAddressList.abi.Errors["NonCanonicalAddress"].ID.Bytes()[:4]) {
		return forbiddenAddressList.UnpackNonCanonicalAddressError(raw[4:])
	}
	if bytes.Equal(raw[:4], forbiddenAddressList.abi.Errors["OnlyMaintainerOrImmediateGovernance"].ID.Bytes()[:4]) {
		return forbiddenAddressList.UnpackOnlyMaintainerOrImmediateGovernanceError(raw[4:])
	}
	if bytes.Equal(raw[:4], forbiddenAddressList.abi.Errors["PersonalAccountProviderWithoutCode"].ID.Bytes()[:4]) {
		return forbiddenAddressList.UnpackPersonalAccountProviderWithoutCodeError(raw[4:])
	}
	if bytes.Equal(raw[:4], forbiddenAddressList.abi.Errors["UnsupportedSourceId"].ID.Bytes()[:4]) {
		return forbiddenAddressList.UnpackUnsupportedSourceIdError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// ForbiddenAddressListEvmAddressZero represents a EvmAddressZero error raised by the ForbiddenAddressList contract.
type ForbiddenAddressListEvmAddressZero struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error EvmAddressZero()
func ForbiddenAddressListEvmAddressZeroErrorID() common.Hash {
	return common.HexToHash("0x1e733fbfdef87be3feb4cbdc03ec73e3f93914b64cdbc3aab68a89b52bef46c9")
}

// UnpackEvmAddressZeroError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error EvmAddressZero()
func (forbiddenAddressList *ForbiddenAddressList) UnpackEvmAddressZeroError(raw []byte) (*ForbiddenAddressListEvmAddressZero, error) {
	out := new(ForbiddenAddressListEvmAddressZero)
	if err := forbiddenAddressList.abi.UnpackIntoInterface(out, "EvmAddressZero", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// ForbiddenAddressListMaintainerZero represents a MaintainerZero error raised by the ForbiddenAddressList contract.
type ForbiddenAddressListMaintainerZero struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error MaintainerZero()
func ForbiddenAddressListMaintainerZeroErrorID() common.Hash {
	return common.HexToHash("0xadb7ee61b417b040c58002e5141fba2b07274e915a905fb62479fead724db934")
}

// UnpackMaintainerZeroError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error MaintainerZero()
func (forbiddenAddressList *ForbiddenAddressList) UnpackMaintainerZeroError(raw []byte) (*ForbiddenAddressListMaintainerZero, error) {
	out := new(ForbiddenAddressListMaintainerZero)
	if err := forbiddenAddressList.abi.UnpackIntoInterface(out, "MaintainerZero", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// ForbiddenAddressListNonCanonicalAddress represents a NonCanonicalAddress error raised by the ForbiddenAddressList contract.
type ForbiddenAddressListNonCanonicalAddress struct {
	SourceId      [32]byte
	SourceAddress string
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NonCanonicalAddress(bytes32 sourceId, string sourceAddress)
func ForbiddenAddressListNonCanonicalAddressErrorID() common.Hash {
	return common.HexToHash("0xda3e5b88651183ad2a5a2d900ad02130e9e92b02c58f9a3cdf7f4084847c8cef")
}

// UnpackNonCanonicalAddressError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NonCanonicalAddress(bytes32 sourceId, string sourceAddress)
func (forbiddenAddressList *ForbiddenAddressList) UnpackNonCanonicalAddressError(raw []byte) (*ForbiddenAddressListNonCanonicalAddress, error) {
	out := new(ForbiddenAddressListNonCanonicalAddress)
	if err := forbiddenAddressList.abi.UnpackIntoInterface(out, "NonCanonicalAddress", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// ForbiddenAddressListOnlyMaintainerOrImmediateGovernance represents a OnlyMaintainerOrImmediateGovernance error raised by the ForbiddenAddressList contract.
type ForbiddenAddressListOnlyMaintainerOrImmediateGovernance struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error OnlyMaintainerOrImmediateGovernance()
func ForbiddenAddressListOnlyMaintainerOrImmediateGovernanceErrorID() common.Hash {
	return common.HexToHash("0x6a46938eb930e3631dd8eac6efc2ff74f789769fdac223914bd0f2d78b79f628")
}

// UnpackOnlyMaintainerOrImmediateGovernanceError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error OnlyMaintainerOrImmediateGovernance()
func (forbiddenAddressList *ForbiddenAddressList) UnpackOnlyMaintainerOrImmediateGovernanceError(raw []byte) (*ForbiddenAddressListOnlyMaintainerOrImmediateGovernance, error) {
	out := new(ForbiddenAddressListOnlyMaintainerOrImmediateGovernance)
	if err := forbiddenAddressList.abi.UnpackIntoInterface(out, "OnlyMaintainerOrImmediateGovernance", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// ForbiddenAddressListPersonalAccountProviderWithoutCode represents a PersonalAccountProviderWithoutCode error raised by the ForbiddenAddressList contract.
type ForbiddenAddressListPersonalAccountProviderWithoutCode struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error PersonalAccountProviderWithoutCode()
func ForbiddenAddressListPersonalAccountProviderWithoutCodeErrorID() common.Hash {
	return common.HexToHash("0x7a9bde97a0adee3562fa56eaf462ea062a5c3d55691c587f54274120d7b2f0c4")
}

// UnpackPersonalAccountProviderWithoutCodeError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error PersonalAccountProviderWithoutCode()
func (forbiddenAddressList *ForbiddenAddressList) UnpackPersonalAccountProviderWithoutCodeError(raw []byte) (*ForbiddenAddressListPersonalAccountProviderWithoutCode, error) {
	out := new(ForbiddenAddressListPersonalAccountProviderWithoutCode)
	if err := forbiddenAddressList.abi.UnpackIntoInterface(out, "PersonalAccountProviderWithoutCode", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// ForbiddenAddressListUnsupportedSourceId represents a UnsupportedSourceId error raised by the ForbiddenAddressList contract.
type ForbiddenAddressListUnsupportedSourceId struct {
	SourceId [32]byte
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error UnsupportedSourceId(bytes32 sourceId)
func ForbiddenAddressListUnsupportedSourceIdErrorID() common.Hash {
	return common.HexToHash("0xe9a2a60c442e03fe02a63f743afaa6a578a16c5c1cfe959ea4878b57953601ff")
}

// UnpackUnsupportedSourceIdError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error UnsupportedSourceId(bytes32 sourceId)
func (forbiddenAddressList *ForbiddenAddressList) UnpackUnsupportedSourceIdError(raw []byte) (*ForbiddenAddressListUnsupportedSourceId, error) {
	out := new(ForbiddenAddressListUnsupportedSourceId)
	if err := forbiddenAddressList.abi.UnpackIntoInterface(out, "UnsupportedSourceId", raw); err != nil {
		return nil, err
	}
	return out, nil
}
