// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package forbiddenaddresslist

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// ForbiddenAddressListMetaData contains all meta data concerning the ForbiddenAddressList contract.
var ForbiddenAddressListMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"EvmAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MaintainerZero\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"sourceAddress\",\"type\":\"string\"}],\"name\":\"NonCanonicalAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyMaintainerOrImmediateGovernance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PersonalAccountProviderWithoutCode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"}],\"name\":\"UnsupportedSourceId\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"EvmListVersionChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"forbiddenAddress\",\"type\":\"string\"}],\"name\":\"ForbiddenAddressAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"forbiddenAddress\",\"type\":\"string\"}],\"name\":\"ForbiddenAddressRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"forbiddenAddress\",\"type\":\"address\"}],\"name\":\"ForbiddenEvmAddressAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"forbiddenAddress\",\"type\":\"address\"}],\"name\":\"ForbiddenEvmAddressRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"ListVersionChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"maintainers\",\"type\":\"address[]\"}],\"name\":\"MaintainersAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"maintainers\",\"type\":\"address[]\"}],\"name\":\"MaintainersRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"ownerAddress\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"personalAccount\",\"type\":\"address\"}],\"name\":\"PersonalAccountDerived\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"sourceId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"}],\"name\":\"PersonalAccountProviderSet\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string[]\",\"name\":\"_addresses\",\"type\":\"string[]\"}],\"name\":\"addForbiddenAddresses\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_addresses\",\"type\":\"address[]\"}],\"name\":\"addForbiddenEvmAddresses\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getEvmVersion\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_version\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"_start\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_count\",\"type\":\"uint256\"}],\"name\":\"getForbiddenAddressHashes\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_hashes\",\"type\":\"bytes32[]\"},{\"internalType\":\"uint256\",\"name\":\"_totalCount\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"_version\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"_start\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_count\",\"type\":\"uint256\"}],\"name\":\"getForbiddenAddresses\",\"outputs\":[{\"internalType\":\"string[]\",\"name\":\"_addresses\",\"type\":\"string[]\"},{\"internalType\":\"uint256\",\"name\":\"_totalCount\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"_version\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_start\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_count\",\"type\":\"uint256\"}],\"name\":\"getForbiddenEvmAddresses\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"_addresses\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"_totalCount\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"_version\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMaintainers\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"_maintainers\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNetwork\",\"outputs\":[{\"internalType\":\"enumIExternalNetwork.Network\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getPersonalAccountProvider\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"getVersion\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_version\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"_address\",\"type\":\"string\"}],\"name\":\"isCanonicalAddress\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"_address\",\"type\":\"string\"}],\"name\":\"isForbidden\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"isForbiddenEvmAddress\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"_addressHash\",\"type\":\"bytes32\"}],\"name\":\"isForbiddenHash\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"isMaintainer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_sourceId\",\"type\":\"bytes32\"}],\"name\":\"lastAdditionTimestamp\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastEvmAdditionTimestamp\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// ForbiddenAddressListABI is the input ABI used to generate the binding from.
// Deprecated: Use ForbiddenAddressListMetaData.ABI instead.
var ForbiddenAddressListABI = ForbiddenAddressListMetaData.ABI

// ForbiddenAddressList is an auto generated Go binding around an Ethereum contract.
type ForbiddenAddressList struct {
	ForbiddenAddressListCaller     // Read-only binding to the contract
	ForbiddenAddressListTransactor // Write-only binding to the contract
	ForbiddenAddressListFilterer   // Log filterer for contract events
}

// ForbiddenAddressListCaller is an auto generated read-only Go binding around an Ethereum contract.
type ForbiddenAddressListCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ForbiddenAddressListTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ForbiddenAddressListTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ForbiddenAddressListFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ForbiddenAddressListFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ForbiddenAddressListSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ForbiddenAddressListSession struct {
	Contract     *ForbiddenAddressList // Generic contract binding to set the session for
	CallOpts     bind.CallOpts         // Call options to use throughout this session
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// ForbiddenAddressListCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ForbiddenAddressListCallerSession struct {
	Contract *ForbiddenAddressListCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts               // Call options to use throughout this session
}

// ForbiddenAddressListTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ForbiddenAddressListTransactorSession struct {
	Contract     *ForbiddenAddressListTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts               // Transaction auth options to use throughout this session
}

// ForbiddenAddressListRaw is an auto generated low-level Go binding around an Ethereum contract.
type ForbiddenAddressListRaw struct {
	Contract *ForbiddenAddressList // Generic contract binding to access the raw methods on
}

// ForbiddenAddressListCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ForbiddenAddressListCallerRaw struct {
	Contract *ForbiddenAddressListCaller // Generic read-only contract binding to access the raw methods on
}

// ForbiddenAddressListTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ForbiddenAddressListTransactorRaw struct {
	Contract *ForbiddenAddressListTransactor // Generic write-only contract binding to access the raw methods on
}

// NewForbiddenAddressList creates a new instance of ForbiddenAddressList, bound to a specific deployed contract.
func NewForbiddenAddressList(address common.Address, backend bind.ContractBackend) (*ForbiddenAddressList, error) {
	contract, err := bindForbiddenAddressList(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ForbiddenAddressList{ForbiddenAddressListCaller: ForbiddenAddressListCaller{contract: contract}, ForbiddenAddressListTransactor: ForbiddenAddressListTransactor{contract: contract}, ForbiddenAddressListFilterer: ForbiddenAddressListFilterer{contract: contract}}, nil
}

// NewForbiddenAddressListCaller creates a new read-only instance of ForbiddenAddressList, bound to a specific deployed contract.
func NewForbiddenAddressListCaller(address common.Address, caller bind.ContractCaller) (*ForbiddenAddressListCaller, error) {
	contract, err := bindForbiddenAddressList(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ForbiddenAddressListCaller{contract: contract}, nil
}

// NewForbiddenAddressListTransactor creates a new write-only instance of ForbiddenAddressList, bound to a specific deployed contract.
func NewForbiddenAddressListTransactor(address common.Address, transactor bind.ContractTransactor) (*ForbiddenAddressListTransactor, error) {
	contract, err := bindForbiddenAddressList(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ForbiddenAddressListTransactor{contract: contract}, nil
}

// NewForbiddenAddressListFilterer creates a new log filterer instance of ForbiddenAddressList, bound to a specific deployed contract.
func NewForbiddenAddressListFilterer(address common.Address, filterer bind.ContractFilterer) (*ForbiddenAddressListFilterer, error) {
	contract, err := bindForbiddenAddressList(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ForbiddenAddressListFilterer{contract: contract}, nil
}

// bindForbiddenAddressList binds a generic wrapper to an already deployed contract.
func bindForbiddenAddressList(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ForbiddenAddressListMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ForbiddenAddressList *ForbiddenAddressListRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ForbiddenAddressList.Contract.ForbiddenAddressListCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ForbiddenAddressList *ForbiddenAddressListRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ForbiddenAddressList.Contract.ForbiddenAddressListTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ForbiddenAddressList *ForbiddenAddressListRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ForbiddenAddressList.Contract.ForbiddenAddressListTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ForbiddenAddressList *ForbiddenAddressListCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ForbiddenAddressList.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ForbiddenAddressList *ForbiddenAddressListTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ForbiddenAddressList.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ForbiddenAddressList *ForbiddenAddressListTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ForbiddenAddressList.Contract.contract.Transact(opts, method, params...)
}

// GetEvmVersion is a free data retrieval call binding the contract method 0xaa2bb222.
//
// Solidity: function getEvmVersion() view returns(uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) GetEvmVersion(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "getEvmVersion")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetEvmVersion is a free data retrieval call binding the contract method 0xaa2bb222.
//
// Solidity: function getEvmVersion() view returns(uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListSession) GetEvmVersion() (uint64, error) {
	return _ForbiddenAddressList.Contract.GetEvmVersion(&_ForbiddenAddressList.CallOpts)
}

// GetEvmVersion is a free data retrieval call binding the contract method 0xaa2bb222.
//
// Solidity: function getEvmVersion() view returns(uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) GetEvmVersion() (uint64, error) {
	return _ForbiddenAddressList.Contract.GetEvmVersion(&_ForbiddenAddressList.CallOpts)
}

// GetForbiddenAddressHashes is a free data retrieval call binding the contract method 0xb48bfe6e.
//
// Solidity: function getForbiddenAddressHashes(bytes32 _sourceId, uint256 _start, uint256 _count) view returns(bytes32[] _hashes, uint256 _totalCount, uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) GetForbiddenAddressHashes(opts *bind.CallOpts, _sourceId [32]byte, _start *big.Int, _count *big.Int) (struct {
	Hashes     [][32]byte
	TotalCount *big.Int
	Version    uint64
}, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "getForbiddenAddressHashes", _sourceId, _start, _count)

	outstruct := new(struct {
		Hashes     [][32]byte
		TotalCount *big.Int
		Version    uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Hashes = *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)
	outstruct.TotalCount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Version = *abi.ConvertType(out[2], new(uint64)).(*uint64)

	return *outstruct, err

}

// GetForbiddenAddressHashes is a free data retrieval call binding the contract method 0xb48bfe6e.
//
// Solidity: function getForbiddenAddressHashes(bytes32 _sourceId, uint256 _start, uint256 _count) view returns(bytes32[] _hashes, uint256 _totalCount, uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListSession) GetForbiddenAddressHashes(_sourceId [32]byte, _start *big.Int, _count *big.Int) (struct {
	Hashes     [][32]byte
	TotalCount *big.Int
	Version    uint64
}, error) {
	return _ForbiddenAddressList.Contract.GetForbiddenAddressHashes(&_ForbiddenAddressList.CallOpts, _sourceId, _start, _count)
}

// GetForbiddenAddressHashes is a free data retrieval call binding the contract method 0xb48bfe6e.
//
// Solidity: function getForbiddenAddressHashes(bytes32 _sourceId, uint256 _start, uint256 _count) view returns(bytes32[] _hashes, uint256 _totalCount, uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) GetForbiddenAddressHashes(_sourceId [32]byte, _start *big.Int, _count *big.Int) (struct {
	Hashes     [][32]byte
	TotalCount *big.Int
	Version    uint64
}, error) {
	return _ForbiddenAddressList.Contract.GetForbiddenAddressHashes(&_ForbiddenAddressList.CallOpts, _sourceId, _start, _count)
}

// GetForbiddenAddresses is a free data retrieval call binding the contract method 0xfea2fccc.
//
// Solidity: function getForbiddenAddresses(bytes32 _sourceId, uint256 _start, uint256 _count) view returns(string[] _addresses, uint256 _totalCount, uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) GetForbiddenAddresses(opts *bind.CallOpts, _sourceId [32]byte, _start *big.Int, _count *big.Int) (struct {
	Addresses  []string
	TotalCount *big.Int
	Version    uint64
}, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "getForbiddenAddresses", _sourceId, _start, _count)

	outstruct := new(struct {
		Addresses  []string
		TotalCount *big.Int
		Version    uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Addresses = *abi.ConvertType(out[0], new([]string)).(*[]string)
	outstruct.TotalCount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Version = *abi.ConvertType(out[2], new(uint64)).(*uint64)

	return *outstruct, err

}

// GetForbiddenAddresses is a free data retrieval call binding the contract method 0xfea2fccc.
//
// Solidity: function getForbiddenAddresses(bytes32 _sourceId, uint256 _start, uint256 _count) view returns(string[] _addresses, uint256 _totalCount, uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListSession) GetForbiddenAddresses(_sourceId [32]byte, _start *big.Int, _count *big.Int) (struct {
	Addresses  []string
	TotalCount *big.Int
	Version    uint64
}, error) {
	return _ForbiddenAddressList.Contract.GetForbiddenAddresses(&_ForbiddenAddressList.CallOpts, _sourceId, _start, _count)
}

// GetForbiddenAddresses is a free data retrieval call binding the contract method 0xfea2fccc.
//
// Solidity: function getForbiddenAddresses(bytes32 _sourceId, uint256 _start, uint256 _count) view returns(string[] _addresses, uint256 _totalCount, uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) GetForbiddenAddresses(_sourceId [32]byte, _start *big.Int, _count *big.Int) (struct {
	Addresses  []string
	TotalCount *big.Int
	Version    uint64
}, error) {
	return _ForbiddenAddressList.Contract.GetForbiddenAddresses(&_ForbiddenAddressList.CallOpts, _sourceId, _start, _count)
}

// GetForbiddenEvmAddresses is a free data retrieval call binding the contract method 0x828cd7c9.
//
// Solidity: function getForbiddenEvmAddresses(uint256 _start, uint256 _count) view returns(address[] _addresses, uint256 _totalCount, uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) GetForbiddenEvmAddresses(opts *bind.CallOpts, _start *big.Int, _count *big.Int) (struct {
	Addresses  []common.Address
	TotalCount *big.Int
	Version    uint64
}, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "getForbiddenEvmAddresses", _start, _count)

	outstruct := new(struct {
		Addresses  []common.Address
		TotalCount *big.Int
		Version    uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Addresses = *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	outstruct.TotalCount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Version = *abi.ConvertType(out[2], new(uint64)).(*uint64)

	return *outstruct, err

}

// GetForbiddenEvmAddresses is a free data retrieval call binding the contract method 0x828cd7c9.
//
// Solidity: function getForbiddenEvmAddresses(uint256 _start, uint256 _count) view returns(address[] _addresses, uint256 _totalCount, uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListSession) GetForbiddenEvmAddresses(_start *big.Int, _count *big.Int) (struct {
	Addresses  []common.Address
	TotalCount *big.Int
	Version    uint64
}, error) {
	return _ForbiddenAddressList.Contract.GetForbiddenEvmAddresses(&_ForbiddenAddressList.CallOpts, _start, _count)
}

// GetForbiddenEvmAddresses is a free data retrieval call binding the contract method 0x828cd7c9.
//
// Solidity: function getForbiddenEvmAddresses(uint256 _start, uint256 _count) view returns(address[] _addresses, uint256 _totalCount, uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) GetForbiddenEvmAddresses(_start *big.Int, _count *big.Int) (struct {
	Addresses  []common.Address
	TotalCount *big.Int
	Version    uint64
}, error) {
	return _ForbiddenAddressList.Contract.GetForbiddenEvmAddresses(&_ForbiddenAddressList.CallOpts, _start, _count)
}

// GetMaintainers is a free data retrieval call binding the contract method 0xd17f4225.
//
// Solidity: function getMaintainers() view returns(address[] _maintainers)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) GetMaintainers(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "getMaintainers")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetMaintainers is a free data retrieval call binding the contract method 0xd17f4225.
//
// Solidity: function getMaintainers() view returns(address[] _maintainers)
func (_ForbiddenAddressList *ForbiddenAddressListSession) GetMaintainers() ([]common.Address, error) {
	return _ForbiddenAddressList.Contract.GetMaintainers(&_ForbiddenAddressList.CallOpts)
}

// GetMaintainers is a free data retrieval call binding the contract method 0xd17f4225.
//
// Solidity: function getMaintainers() view returns(address[] _maintainers)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) GetMaintainers() ([]common.Address, error) {
	return _ForbiddenAddressList.Contract.GetMaintainers(&_ForbiddenAddressList.CallOpts)
}

// GetNetwork is a free data retrieval call binding the contract method 0x07e4b7e9.
//
// Solidity: function getNetwork() view returns(uint8)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) GetNetwork(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "getNetwork")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// GetNetwork is a free data retrieval call binding the contract method 0x07e4b7e9.
//
// Solidity: function getNetwork() view returns(uint8)
func (_ForbiddenAddressList *ForbiddenAddressListSession) GetNetwork() (uint8, error) {
	return _ForbiddenAddressList.Contract.GetNetwork(&_ForbiddenAddressList.CallOpts)
}

// GetNetwork is a free data retrieval call binding the contract method 0x07e4b7e9.
//
// Solidity: function getNetwork() view returns(uint8)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) GetNetwork() (uint8, error) {
	return _ForbiddenAddressList.Contract.GetNetwork(&_ForbiddenAddressList.CallOpts)
}

// GetPersonalAccountProvider is a free data retrieval call binding the contract method 0xdb48dafb.
//
// Solidity: function getPersonalAccountProvider(bytes32 _sourceId) view returns(address)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) GetPersonalAccountProvider(opts *bind.CallOpts, _sourceId [32]byte) (common.Address, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "getPersonalAccountProvider", _sourceId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPersonalAccountProvider is a free data retrieval call binding the contract method 0xdb48dafb.
//
// Solidity: function getPersonalAccountProvider(bytes32 _sourceId) view returns(address)
func (_ForbiddenAddressList *ForbiddenAddressListSession) GetPersonalAccountProvider(_sourceId [32]byte) (common.Address, error) {
	return _ForbiddenAddressList.Contract.GetPersonalAccountProvider(&_ForbiddenAddressList.CallOpts, _sourceId)
}

// GetPersonalAccountProvider is a free data retrieval call binding the contract method 0xdb48dafb.
//
// Solidity: function getPersonalAccountProvider(bytes32 _sourceId) view returns(address)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) GetPersonalAccountProvider(_sourceId [32]byte) (common.Address, error) {
	return _ForbiddenAddressList.Contract.GetPersonalAccountProvider(&_ForbiddenAddressList.CallOpts, _sourceId)
}

// GetVersion is a free data retrieval call binding the contract method 0x9aaf9f08.
//
// Solidity: function getVersion(bytes32 _sourceId) view returns(uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) GetVersion(opts *bind.CallOpts, _sourceId [32]byte) (uint64, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "getVersion", _sourceId)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetVersion is a free data retrieval call binding the contract method 0x9aaf9f08.
//
// Solidity: function getVersion(bytes32 _sourceId) view returns(uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListSession) GetVersion(_sourceId [32]byte) (uint64, error) {
	return _ForbiddenAddressList.Contract.GetVersion(&_ForbiddenAddressList.CallOpts, _sourceId)
}

// GetVersion is a free data retrieval call binding the contract method 0x9aaf9f08.
//
// Solidity: function getVersion(bytes32 _sourceId) view returns(uint64 _version)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) GetVersion(_sourceId [32]byte) (uint64, error) {
	return _ForbiddenAddressList.Contract.GetVersion(&_ForbiddenAddressList.CallOpts, _sourceId)
}

// IsCanonicalAddress is a free data retrieval call binding the contract method 0xa7aa2971.
//
// Solidity: function isCanonicalAddress(bytes32 _sourceId, string _address) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) IsCanonicalAddress(opts *bind.CallOpts, _sourceId [32]byte, _address string) (bool, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "isCanonicalAddress", _sourceId, _address)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsCanonicalAddress is a free data retrieval call binding the contract method 0xa7aa2971.
//
// Solidity: function isCanonicalAddress(bytes32 _sourceId, string _address) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListSession) IsCanonicalAddress(_sourceId [32]byte, _address string) (bool, error) {
	return _ForbiddenAddressList.Contract.IsCanonicalAddress(&_ForbiddenAddressList.CallOpts, _sourceId, _address)
}

// IsCanonicalAddress is a free data retrieval call binding the contract method 0xa7aa2971.
//
// Solidity: function isCanonicalAddress(bytes32 _sourceId, string _address) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) IsCanonicalAddress(_sourceId [32]byte, _address string) (bool, error) {
	return _ForbiddenAddressList.Contract.IsCanonicalAddress(&_ForbiddenAddressList.CallOpts, _sourceId, _address)
}

// IsForbidden is a free data retrieval call binding the contract method 0xec1e8c3b.
//
// Solidity: function isForbidden(bytes32 _sourceId, string _address) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) IsForbidden(opts *bind.CallOpts, _sourceId [32]byte, _address string) (bool, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "isForbidden", _sourceId, _address)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsForbidden is a free data retrieval call binding the contract method 0xec1e8c3b.
//
// Solidity: function isForbidden(bytes32 _sourceId, string _address) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListSession) IsForbidden(_sourceId [32]byte, _address string) (bool, error) {
	return _ForbiddenAddressList.Contract.IsForbidden(&_ForbiddenAddressList.CallOpts, _sourceId, _address)
}

// IsForbidden is a free data retrieval call binding the contract method 0xec1e8c3b.
//
// Solidity: function isForbidden(bytes32 _sourceId, string _address) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) IsForbidden(_sourceId [32]byte, _address string) (bool, error) {
	return _ForbiddenAddressList.Contract.IsForbidden(&_ForbiddenAddressList.CallOpts, _sourceId, _address)
}

// IsForbiddenEvmAddress is a free data retrieval call binding the contract method 0x2a7de9e0.
//
// Solidity: function isForbiddenEvmAddress(address _address) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) IsForbiddenEvmAddress(opts *bind.CallOpts, _address common.Address) (bool, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "isForbiddenEvmAddress", _address)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsForbiddenEvmAddress is a free data retrieval call binding the contract method 0x2a7de9e0.
//
// Solidity: function isForbiddenEvmAddress(address _address) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListSession) IsForbiddenEvmAddress(_address common.Address) (bool, error) {
	return _ForbiddenAddressList.Contract.IsForbiddenEvmAddress(&_ForbiddenAddressList.CallOpts, _address)
}

// IsForbiddenEvmAddress is a free data retrieval call binding the contract method 0x2a7de9e0.
//
// Solidity: function isForbiddenEvmAddress(address _address) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) IsForbiddenEvmAddress(_address common.Address) (bool, error) {
	return _ForbiddenAddressList.Contract.IsForbiddenEvmAddress(&_ForbiddenAddressList.CallOpts, _address)
}

// IsForbiddenHash is a free data retrieval call binding the contract method 0x70b5b82e.
//
// Solidity: function isForbiddenHash(bytes32 _sourceId, bytes32 _addressHash) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) IsForbiddenHash(opts *bind.CallOpts, _sourceId [32]byte, _addressHash [32]byte) (bool, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "isForbiddenHash", _sourceId, _addressHash)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsForbiddenHash is a free data retrieval call binding the contract method 0x70b5b82e.
//
// Solidity: function isForbiddenHash(bytes32 _sourceId, bytes32 _addressHash) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListSession) IsForbiddenHash(_sourceId [32]byte, _addressHash [32]byte) (bool, error) {
	return _ForbiddenAddressList.Contract.IsForbiddenHash(&_ForbiddenAddressList.CallOpts, _sourceId, _addressHash)
}

// IsForbiddenHash is a free data retrieval call binding the contract method 0x70b5b82e.
//
// Solidity: function isForbiddenHash(bytes32 _sourceId, bytes32 _addressHash) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) IsForbiddenHash(_sourceId [32]byte, _addressHash [32]byte) (bool, error) {
	return _ForbiddenAddressList.Contract.IsForbiddenHash(&_ForbiddenAddressList.CallOpts, _sourceId, _addressHash)
}

// IsMaintainer is a free data retrieval call binding the contract method 0xdd57366a.
//
// Solidity: function isMaintainer(address _address) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) IsMaintainer(opts *bind.CallOpts, _address common.Address) (bool, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "isMaintainer", _address)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsMaintainer is a free data retrieval call binding the contract method 0xdd57366a.
//
// Solidity: function isMaintainer(address _address) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListSession) IsMaintainer(_address common.Address) (bool, error) {
	return _ForbiddenAddressList.Contract.IsMaintainer(&_ForbiddenAddressList.CallOpts, _address)
}

// IsMaintainer is a free data retrieval call binding the contract method 0xdd57366a.
//
// Solidity: function isMaintainer(address _address) view returns(bool)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) IsMaintainer(_address common.Address) (bool, error) {
	return _ForbiddenAddressList.Contract.IsMaintainer(&_ForbiddenAddressList.CallOpts, _address)
}

// LastAdditionTimestamp is a free data retrieval call binding the contract method 0x91e2edfb.
//
// Solidity: function lastAdditionTimestamp(bytes32 _sourceId) view returns(uint64)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) LastAdditionTimestamp(opts *bind.CallOpts, _sourceId [32]byte) (uint64, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "lastAdditionTimestamp", _sourceId)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// LastAdditionTimestamp is a free data retrieval call binding the contract method 0x91e2edfb.
//
// Solidity: function lastAdditionTimestamp(bytes32 _sourceId) view returns(uint64)
func (_ForbiddenAddressList *ForbiddenAddressListSession) LastAdditionTimestamp(_sourceId [32]byte) (uint64, error) {
	return _ForbiddenAddressList.Contract.LastAdditionTimestamp(&_ForbiddenAddressList.CallOpts, _sourceId)
}

// LastAdditionTimestamp is a free data retrieval call binding the contract method 0x91e2edfb.
//
// Solidity: function lastAdditionTimestamp(bytes32 _sourceId) view returns(uint64)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) LastAdditionTimestamp(_sourceId [32]byte) (uint64, error) {
	return _ForbiddenAddressList.Contract.LastAdditionTimestamp(&_ForbiddenAddressList.CallOpts, _sourceId)
}

// LastEvmAdditionTimestamp is a free data retrieval call binding the contract method 0xd8470309.
//
// Solidity: function lastEvmAdditionTimestamp() view returns(uint64)
func (_ForbiddenAddressList *ForbiddenAddressListCaller) LastEvmAdditionTimestamp(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _ForbiddenAddressList.contract.Call(opts, &out, "lastEvmAdditionTimestamp")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// LastEvmAdditionTimestamp is a free data retrieval call binding the contract method 0xd8470309.
//
// Solidity: function lastEvmAdditionTimestamp() view returns(uint64)
func (_ForbiddenAddressList *ForbiddenAddressListSession) LastEvmAdditionTimestamp() (uint64, error) {
	return _ForbiddenAddressList.Contract.LastEvmAdditionTimestamp(&_ForbiddenAddressList.CallOpts)
}

// LastEvmAdditionTimestamp is a free data retrieval call binding the contract method 0xd8470309.
//
// Solidity: function lastEvmAdditionTimestamp() view returns(uint64)
func (_ForbiddenAddressList *ForbiddenAddressListCallerSession) LastEvmAdditionTimestamp() (uint64, error) {
	return _ForbiddenAddressList.Contract.LastEvmAdditionTimestamp(&_ForbiddenAddressList.CallOpts)
}

// AddForbiddenAddresses is a paid mutator transaction binding the contract method 0x92ee9203.
//
// Solidity: function addForbiddenAddresses(bytes32 _sourceId, string[] _addresses) returns()
func (_ForbiddenAddressList *ForbiddenAddressListTransactor) AddForbiddenAddresses(opts *bind.TransactOpts, _sourceId [32]byte, _addresses []string) (*types.Transaction, error) {
	return _ForbiddenAddressList.contract.Transact(opts, "addForbiddenAddresses", _sourceId, _addresses)
}

// AddForbiddenAddresses is a paid mutator transaction binding the contract method 0x92ee9203.
//
// Solidity: function addForbiddenAddresses(bytes32 _sourceId, string[] _addresses) returns()
func (_ForbiddenAddressList *ForbiddenAddressListSession) AddForbiddenAddresses(_sourceId [32]byte, _addresses []string) (*types.Transaction, error) {
	return _ForbiddenAddressList.Contract.AddForbiddenAddresses(&_ForbiddenAddressList.TransactOpts, _sourceId, _addresses)
}

// AddForbiddenAddresses is a paid mutator transaction binding the contract method 0x92ee9203.
//
// Solidity: function addForbiddenAddresses(bytes32 _sourceId, string[] _addresses) returns()
func (_ForbiddenAddressList *ForbiddenAddressListTransactorSession) AddForbiddenAddresses(_sourceId [32]byte, _addresses []string) (*types.Transaction, error) {
	return _ForbiddenAddressList.Contract.AddForbiddenAddresses(&_ForbiddenAddressList.TransactOpts, _sourceId, _addresses)
}

// AddForbiddenEvmAddresses is a paid mutator transaction binding the contract method 0xfe314d8c.
//
// Solidity: function addForbiddenEvmAddresses(address[] _addresses) returns()
func (_ForbiddenAddressList *ForbiddenAddressListTransactor) AddForbiddenEvmAddresses(opts *bind.TransactOpts, _addresses []common.Address) (*types.Transaction, error) {
	return _ForbiddenAddressList.contract.Transact(opts, "addForbiddenEvmAddresses", _addresses)
}

// AddForbiddenEvmAddresses is a paid mutator transaction binding the contract method 0xfe314d8c.
//
// Solidity: function addForbiddenEvmAddresses(address[] _addresses) returns()
func (_ForbiddenAddressList *ForbiddenAddressListSession) AddForbiddenEvmAddresses(_addresses []common.Address) (*types.Transaction, error) {
	return _ForbiddenAddressList.Contract.AddForbiddenEvmAddresses(&_ForbiddenAddressList.TransactOpts, _addresses)
}

// AddForbiddenEvmAddresses is a paid mutator transaction binding the contract method 0xfe314d8c.
//
// Solidity: function addForbiddenEvmAddresses(address[] _addresses) returns()
func (_ForbiddenAddressList *ForbiddenAddressListTransactorSession) AddForbiddenEvmAddresses(_addresses []common.Address) (*types.Transaction, error) {
	return _ForbiddenAddressList.Contract.AddForbiddenEvmAddresses(&_ForbiddenAddressList.TransactOpts, _addresses)
}

// ForbiddenAddressListEvmListVersionChangedIterator is returned from FilterEvmListVersionChanged and is used to iterate over the raw logs and unpacked data for EvmListVersionChanged events raised by the ForbiddenAddressList contract.
type ForbiddenAddressListEvmListVersionChangedIterator struct {
	Event *ForbiddenAddressListEvmListVersionChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ForbiddenAddressListEvmListVersionChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ForbiddenAddressListEvmListVersionChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ForbiddenAddressListEvmListVersionChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ForbiddenAddressListEvmListVersionChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ForbiddenAddressListEvmListVersionChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ForbiddenAddressListEvmListVersionChanged represents a EvmListVersionChanged event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListEvmListVersionChanged struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterEvmListVersionChanged is a free log retrieval operation binding the contract event 0xb955d12fd6f71323f0f0a42edb6abd0cf6832285ecfe41da4ff3c2dd603cab14.
//
// Solidity: event EvmListVersionChanged(uint64 version)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) FilterEvmListVersionChanged(opts *bind.FilterOpts) (*ForbiddenAddressListEvmListVersionChangedIterator, error) {

	logs, sub, err := _ForbiddenAddressList.contract.FilterLogs(opts, "EvmListVersionChanged")
	if err != nil {
		return nil, err
	}
	return &ForbiddenAddressListEvmListVersionChangedIterator{contract: _ForbiddenAddressList.contract, event: "EvmListVersionChanged", logs: logs, sub: sub}, nil
}

// WatchEvmListVersionChanged is a free log subscription operation binding the contract event 0xb955d12fd6f71323f0f0a42edb6abd0cf6832285ecfe41da4ff3c2dd603cab14.
//
// Solidity: event EvmListVersionChanged(uint64 version)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) WatchEvmListVersionChanged(opts *bind.WatchOpts, sink chan<- *ForbiddenAddressListEvmListVersionChanged) (event.Subscription, error) {

	logs, sub, err := _ForbiddenAddressList.contract.WatchLogs(opts, "EvmListVersionChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ForbiddenAddressListEvmListVersionChanged)
				if err := _ForbiddenAddressList.contract.UnpackLog(event, "EvmListVersionChanged", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseEvmListVersionChanged is a log parse operation binding the contract event 0xb955d12fd6f71323f0f0a42edb6abd0cf6832285ecfe41da4ff3c2dd603cab14.
//
// Solidity: event EvmListVersionChanged(uint64 version)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) ParseEvmListVersionChanged(log types.Log) (*ForbiddenAddressListEvmListVersionChanged, error) {
	event := new(ForbiddenAddressListEvmListVersionChanged)
	if err := _ForbiddenAddressList.contract.UnpackLog(event, "EvmListVersionChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ForbiddenAddressListForbiddenAddressAddedIterator is returned from FilterForbiddenAddressAdded and is used to iterate over the raw logs and unpacked data for ForbiddenAddressAdded events raised by the ForbiddenAddressList contract.
type ForbiddenAddressListForbiddenAddressAddedIterator struct {
	Event *ForbiddenAddressListForbiddenAddressAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ForbiddenAddressListForbiddenAddressAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ForbiddenAddressListForbiddenAddressAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ForbiddenAddressListForbiddenAddressAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ForbiddenAddressListForbiddenAddressAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ForbiddenAddressListForbiddenAddressAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ForbiddenAddressListForbiddenAddressAdded represents a ForbiddenAddressAdded event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListForbiddenAddressAdded struct {
	SourceId         [32]byte
	ForbiddenAddress string
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterForbiddenAddressAdded is a free log retrieval operation binding the contract event 0xe41bb62c18fdbba0f8025b69af1393fbae9bb22133cf0ed348e9b3c82c9ad8fa.
//
// Solidity: event ForbiddenAddressAdded(bytes32 indexed sourceId, string forbiddenAddress)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) FilterForbiddenAddressAdded(opts *bind.FilterOpts, sourceId [][32]byte) (*ForbiddenAddressListForbiddenAddressAddedIterator, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _ForbiddenAddressList.contract.FilterLogs(opts, "ForbiddenAddressAdded", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return &ForbiddenAddressListForbiddenAddressAddedIterator{contract: _ForbiddenAddressList.contract, event: "ForbiddenAddressAdded", logs: logs, sub: sub}, nil
}

// WatchForbiddenAddressAdded is a free log subscription operation binding the contract event 0xe41bb62c18fdbba0f8025b69af1393fbae9bb22133cf0ed348e9b3c82c9ad8fa.
//
// Solidity: event ForbiddenAddressAdded(bytes32 indexed sourceId, string forbiddenAddress)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) WatchForbiddenAddressAdded(opts *bind.WatchOpts, sink chan<- *ForbiddenAddressListForbiddenAddressAdded, sourceId [][32]byte) (event.Subscription, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _ForbiddenAddressList.contract.WatchLogs(opts, "ForbiddenAddressAdded", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ForbiddenAddressListForbiddenAddressAdded)
				if err := _ForbiddenAddressList.contract.UnpackLog(event, "ForbiddenAddressAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseForbiddenAddressAdded is a log parse operation binding the contract event 0xe41bb62c18fdbba0f8025b69af1393fbae9bb22133cf0ed348e9b3c82c9ad8fa.
//
// Solidity: event ForbiddenAddressAdded(bytes32 indexed sourceId, string forbiddenAddress)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) ParseForbiddenAddressAdded(log types.Log) (*ForbiddenAddressListForbiddenAddressAdded, error) {
	event := new(ForbiddenAddressListForbiddenAddressAdded)
	if err := _ForbiddenAddressList.contract.UnpackLog(event, "ForbiddenAddressAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ForbiddenAddressListForbiddenAddressRemovedIterator is returned from FilterForbiddenAddressRemoved and is used to iterate over the raw logs and unpacked data for ForbiddenAddressRemoved events raised by the ForbiddenAddressList contract.
type ForbiddenAddressListForbiddenAddressRemovedIterator struct {
	Event *ForbiddenAddressListForbiddenAddressRemoved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ForbiddenAddressListForbiddenAddressRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ForbiddenAddressListForbiddenAddressRemoved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ForbiddenAddressListForbiddenAddressRemoved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ForbiddenAddressListForbiddenAddressRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ForbiddenAddressListForbiddenAddressRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ForbiddenAddressListForbiddenAddressRemoved represents a ForbiddenAddressRemoved event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListForbiddenAddressRemoved struct {
	SourceId         [32]byte
	ForbiddenAddress string
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterForbiddenAddressRemoved is a free log retrieval operation binding the contract event 0xe4d03d07866a571e8c3e20768b4faf6af8d18ba9498b95f38b84e9b857e3ff73.
//
// Solidity: event ForbiddenAddressRemoved(bytes32 indexed sourceId, string forbiddenAddress)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) FilterForbiddenAddressRemoved(opts *bind.FilterOpts, sourceId [][32]byte) (*ForbiddenAddressListForbiddenAddressRemovedIterator, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _ForbiddenAddressList.contract.FilterLogs(opts, "ForbiddenAddressRemoved", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return &ForbiddenAddressListForbiddenAddressRemovedIterator{contract: _ForbiddenAddressList.contract, event: "ForbiddenAddressRemoved", logs: logs, sub: sub}, nil
}

// WatchForbiddenAddressRemoved is a free log subscription operation binding the contract event 0xe4d03d07866a571e8c3e20768b4faf6af8d18ba9498b95f38b84e9b857e3ff73.
//
// Solidity: event ForbiddenAddressRemoved(bytes32 indexed sourceId, string forbiddenAddress)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) WatchForbiddenAddressRemoved(opts *bind.WatchOpts, sink chan<- *ForbiddenAddressListForbiddenAddressRemoved, sourceId [][32]byte) (event.Subscription, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _ForbiddenAddressList.contract.WatchLogs(opts, "ForbiddenAddressRemoved", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ForbiddenAddressListForbiddenAddressRemoved)
				if err := _ForbiddenAddressList.contract.UnpackLog(event, "ForbiddenAddressRemoved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseForbiddenAddressRemoved is a log parse operation binding the contract event 0xe4d03d07866a571e8c3e20768b4faf6af8d18ba9498b95f38b84e9b857e3ff73.
//
// Solidity: event ForbiddenAddressRemoved(bytes32 indexed sourceId, string forbiddenAddress)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) ParseForbiddenAddressRemoved(log types.Log) (*ForbiddenAddressListForbiddenAddressRemoved, error) {
	event := new(ForbiddenAddressListForbiddenAddressRemoved)
	if err := _ForbiddenAddressList.contract.UnpackLog(event, "ForbiddenAddressRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ForbiddenAddressListForbiddenEvmAddressAddedIterator is returned from FilterForbiddenEvmAddressAdded and is used to iterate over the raw logs and unpacked data for ForbiddenEvmAddressAdded events raised by the ForbiddenAddressList contract.
type ForbiddenAddressListForbiddenEvmAddressAddedIterator struct {
	Event *ForbiddenAddressListForbiddenEvmAddressAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ForbiddenAddressListForbiddenEvmAddressAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ForbiddenAddressListForbiddenEvmAddressAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ForbiddenAddressListForbiddenEvmAddressAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ForbiddenAddressListForbiddenEvmAddressAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ForbiddenAddressListForbiddenEvmAddressAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ForbiddenAddressListForbiddenEvmAddressAdded represents a ForbiddenEvmAddressAdded event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListForbiddenEvmAddressAdded struct {
	ForbiddenAddress common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterForbiddenEvmAddressAdded is a free log retrieval operation binding the contract event 0x1f549672e3ea28bd02250963530b644706ad025dae7f96ab80b69320d6a0ce05.
//
// Solidity: event ForbiddenEvmAddressAdded(address indexed forbiddenAddress)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) FilterForbiddenEvmAddressAdded(opts *bind.FilterOpts, forbiddenAddress []common.Address) (*ForbiddenAddressListForbiddenEvmAddressAddedIterator, error) {

	var forbiddenAddressRule []interface{}
	for _, forbiddenAddressItem := range forbiddenAddress {
		forbiddenAddressRule = append(forbiddenAddressRule, forbiddenAddressItem)
	}

	logs, sub, err := _ForbiddenAddressList.contract.FilterLogs(opts, "ForbiddenEvmAddressAdded", forbiddenAddressRule)
	if err != nil {
		return nil, err
	}
	return &ForbiddenAddressListForbiddenEvmAddressAddedIterator{contract: _ForbiddenAddressList.contract, event: "ForbiddenEvmAddressAdded", logs: logs, sub: sub}, nil
}

// WatchForbiddenEvmAddressAdded is a free log subscription operation binding the contract event 0x1f549672e3ea28bd02250963530b644706ad025dae7f96ab80b69320d6a0ce05.
//
// Solidity: event ForbiddenEvmAddressAdded(address indexed forbiddenAddress)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) WatchForbiddenEvmAddressAdded(opts *bind.WatchOpts, sink chan<- *ForbiddenAddressListForbiddenEvmAddressAdded, forbiddenAddress []common.Address) (event.Subscription, error) {

	var forbiddenAddressRule []interface{}
	for _, forbiddenAddressItem := range forbiddenAddress {
		forbiddenAddressRule = append(forbiddenAddressRule, forbiddenAddressItem)
	}

	logs, sub, err := _ForbiddenAddressList.contract.WatchLogs(opts, "ForbiddenEvmAddressAdded", forbiddenAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ForbiddenAddressListForbiddenEvmAddressAdded)
				if err := _ForbiddenAddressList.contract.UnpackLog(event, "ForbiddenEvmAddressAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseForbiddenEvmAddressAdded is a log parse operation binding the contract event 0x1f549672e3ea28bd02250963530b644706ad025dae7f96ab80b69320d6a0ce05.
//
// Solidity: event ForbiddenEvmAddressAdded(address indexed forbiddenAddress)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) ParseForbiddenEvmAddressAdded(log types.Log) (*ForbiddenAddressListForbiddenEvmAddressAdded, error) {
	event := new(ForbiddenAddressListForbiddenEvmAddressAdded)
	if err := _ForbiddenAddressList.contract.UnpackLog(event, "ForbiddenEvmAddressAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ForbiddenAddressListForbiddenEvmAddressRemovedIterator is returned from FilterForbiddenEvmAddressRemoved and is used to iterate over the raw logs and unpacked data for ForbiddenEvmAddressRemoved events raised by the ForbiddenAddressList contract.
type ForbiddenAddressListForbiddenEvmAddressRemovedIterator struct {
	Event *ForbiddenAddressListForbiddenEvmAddressRemoved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ForbiddenAddressListForbiddenEvmAddressRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ForbiddenAddressListForbiddenEvmAddressRemoved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ForbiddenAddressListForbiddenEvmAddressRemoved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ForbiddenAddressListForbiddenEvmAddressRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ForbiddenAddressListForbiddenEvmAddressRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ForbiddenAddressListForbiddenEvmAddressRemoved represents a ForbiddenEvmAddressRemoved event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListForbiddenEvmAddressRemoved struct {
	ForbiddenAddress common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterForbiddenEvmAddressRemoved is a free log retrieval operation binding the contract event 0x3b6dced4c2e2319cc2ba413edcbe58141633f523a954f6c9a4728fc88a342d8c.
//
// Solidity: event ForbiddenEvmAddressRemoved(address indexed forbiddenAddress)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) FilterForbiddenEvmAddressRemoved(opts *bind.FilterOpts, forbiddenAddress []common.Address) (*ForbiddenAddressListForbiddenEvmAddressRemovedIterator, error) {

	var forbiddenAddressRule []interface{}
	for _, forbiddenAddressItem := range forbiddenAddress {
		forbiddenAddressRule = append(forbiddenAddressRule, forbiddenAddressItem)
	}

	logs, sub, err := _ForbiddenAddressList.contract.FilterLogs(opts, "ForbiddenEvmAddressRemoved", forbiddenAddressRule)
	if err != nil {
		return nil, err
	}
	return &ForbiddenAddressListForbiddenEvmAddressRemovedIterator{contract: _ForbiddenAddressList.contract, event: "ForbiddenEvmAddressRemoved", logs: logs, sub: sub}, nil
}

// WatchForbiddenEvmAddressRemoved is a free log subscription operation binding the contract event 0x3b6dced4c2e2319cc2ba413edcbe58141633f523a954f6c9a4728fc88a342d8c.
//
// Solidity: event ForbiddenEvmAddressRemoved(address indexed forbiddenAddress)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) WatchForbiddenEvmAddressRemoved(opts *bind.WatchOpts, sink chan<- *ForbiddenAddressListForbiddenEvmAddressRemoved, forbiddenAddress []common.Address) (event.Subscription, error) {

	var forbiddenAddressRule []interface{}
	for _, forbiddenAddressItem := range forbiddenAddress {
		forbiddenAddressRule = append(forbiddenAddressRule, forbiddenAddressItem)
	}

	logs, sub, err := _ForbiddenAddressList.contract.WatchLogs(opts, "ForbiddenEvmAddressRemoved", forbiddenAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ForbiddenAddressListForbiddenEvmAddressRemoved)
				if err := _ForbiddenAddressList.contract.UnpackLog(event, "ForbiddenEvmAddressRemoved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseForbiddenEvmAddressRemoved is a log parse operation binding the contract event 0x3b6dced4c2e2319cc2ba413edcbe58141633f523a954f6c9a4728fc88a342d8c.
//
// Solidity: event ForbiddenEvmAddressRemoved(address indexed forbiddenAddress)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) ParseForbiddenEvmAddressRemoved(log types.Log) (*ForbiddenAddressListForbiddenEvmAddressRemoved, error) {
	event := new(ForbiddenAddressListForbiddenEvmAddressRemoved)
	if err := _ForbiddenAddressList.contract.UnpackLog(event, "ForbiddenEvmAddressRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ForbiddenAddressListListVersionChangedIterator is returned from FilterListVersionChanged and is used to iterate over the raw logs and unpacked data for ListVersionChanged events raised by the ForbiddenAddressList contract.
type ForbiddenAddressListListVersionChangedIterator struct {
	Event *ForbiddenAddressListListVersionChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ForbiddenAddressListListVersionChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ForbiddenAddressListListVersionChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ForbiddenAddressListListVersionChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ForbiddenAddressListListVersionChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ForbiddenAddressListListVersionChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ForbiddenAddressListListVersionChanged represents a ListVersionChanged event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListListVersionChanged struct {
	SourceId [32]byte
	Version  uint64
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterListVersionChanged is a free log retrieval operation binding the contract event 0x3c0d665704afd94aeb61c4a4a8812b2d983b74d0f093952062b76c05c009d7f7.
//
// Solidity: event ListVersionChanged(bytes32 indexed sourceId, uint64 version)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) FilterListVersionChanged(opts *bind.FilterOpts, sourceId [][32]byte) (*ForbiddenAddressListListVersionChangedIterator, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _ForbiddenAddressList.contract.FilterLogs(opts, "ListVersionChanged", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return &ForbiddenAddressListListVersionChangedIterator{contract: _ForbiddenAddressList.contract, event: "ListVersionChanged", logs: logs, sub: sub}, nil
}

// WatchListVersionChanged is a free log subscription operation binding the contract event 0x3c0d665704afd94aeb61c4a4a8812b2d983b74d0f093952062b76c05c009d7f7.
//
// Solidity: event ListVersionChanged(bytes32 indexed sourceId, uint64 version)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) WatchListVersionChanged(opts *bind.WatchOpts, sink chan<- *ForbiddenAddressListListVersionChanged, sourceId [][32]byte) (event.Subscription, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _ForbiddenAddressList.contract.WatchLogs(opts, "ListVersionChanged", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ForbiddenAddressListListVersionChanged)
				if err := _ForbiddenAddressList.contract.UnpackLog(event, "ListVersionChanged", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseListVersionChanged is a log parse operation binding the contract event 0x3c0d665704afd94aeb61c4a4a8812b2d983b74d0f093952062b76c05c009d7f7.
//
// Solidity: event ListVersionChanged(bytes32 indexed sourceId, uint64 version)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) ParseListVersionChanged(log types.Log) (*ForbiddenAddressListListVersionChanged, error) {
	event := new(ForbiddenAddressListListVersionChanged)
	if err := _ForbiddenAddressList.contract.UnpackLog(event, "ListVersionChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ForbiddenAddressListMaintainersAddedIterator is returned from FilterMaintainersAdded and is used to iterate over the raw logs and unpacked data for MaintainersAdded events raised by the ForbiddenAddressList contract.
type ForbiddenAddressListMaintainersAddedIterator struct {
	Event *ForbiddenAddressListMaintainersAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ForbiddenAddressListMaintainersAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ForbiddenAddressListMaintainersAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ForbiddenAddressListMaintainersAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ForbiddenAddressListMaintainersAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ForbiddenAddressListMaintainersAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ForbiddenAddressListMaintainersAdded represents a MaintainersAdded event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListMaintainersAdded struct {
	Maintainers []common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterMaintainersAdded is a free log retrieval operation binding the contract event 0x0063b6cbad3ae2ed70f1a790fe7f5b6cbf688b3c9f31d5783d6dfd2d55dd3c2c.
//
// Solidity: event MaintainersAdded(address[] maintainers)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) FilterMaintainersAdded(opts *bind.FilterOpts) (*ForbiddenAddressListMaintainersAddedIterator, error) {

	logs, sub, err := _ForbiddenAddressList.contract.FilterLogs(opts, "MaintainersAdded")
	if err != nil {
		return nil, err
	}
	return &ForbiddenAddressListMaintainersAddedIterator{contract: _ForbiddenAddressList.contract, event: "MaintainersAdded", logs: logs, sub: sub}, nil
}

// WatchMaintainersAdded is a free log subscription operation binding the contract event 0x0063b6cbad3ae2ed70f1a790fe7f5b6cbf688b3c9f31d5783d6dfd2d55dd3c2c.
//
// Solidity: event MaintainersAdded(address[] maintainers)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) WatchMaintainersAdded(opts *bind.WatchOpts, sink chan<- *ForbiddenAddressListMaintainersAdded) (event.Subscription, error) {

	logs, sub, err := _ForbiddenAddressList.contract.WatchLogs(opts, "MaintainersAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ForbiddenAddressListMaintainersAdded)
				if err := _ForbiddenAddressList.contract.UnpackLog(event, "MaintainersAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMaintainersAdded is a log parse operation binding the contract event 0x0063b6cbad3ae2ed70f1a790fe7f5b6cbf688b3c9f31d5783d6dfd2d55dd3c2c.
//
// Solidity: event MaintainersAdded(address[] maintainers)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) ParseMaintainersAdded(log types.Log) (*ForbiddenAddressListMaintainersAdded, error) {
	event := new(ForbiddenAddressListMaintainersAdded)
	if err := _ForbiddenAddressList.contract.UnpackLog(event, "MaintainersAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ForbiddenAddressListMaintainersRemovedIterator is returned from FilterMaintainersRemoved and is used to iterate over the raw logs and unpacked data for MaintainersRemoved events raised by the ForbiddenAddressList contract.
type ForbiddenAddressListMaintainersRemovedIterator struct {
	Event *ForbiddenAddressListMaintainersRemoved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ForbiddenAddressListMaintainersRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ForbiddenAddressListMaintainersRemoved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ForbiddenAddressListMaintainersRemoved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ForbiddenAddressListMaintainersRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ForbiddenAddressListMaintainersRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ForbiddenAddressListMaintainersRemoved represents a MaintainersRemoved event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListMaintainersRemoved struct {
	Maintainers []common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterMaintainersRemoved is a free log retrieval operation binding the contract event 0x049aebb00c51204ed48ea3295dbe5661a8e0ade0462ae0c5b097897a4d98c327.
//
// Solidity: event MaintainersRemoved(address[] maintainers)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) FilterMaintainersRemoved(opts *bind.FilterOpts) (*ForbiddenAddressListMaintainersRemovedIterator, error) {

	logs, sub, err := _ForbiddenAddressList.contract.FilterLogs(opts, "MaintainersRemoved")
	if err != nil {
		return nil, err
	}
	return &ForbiddenAddressListMaintainersRemovedIterator{contract: _ForbiddenAddressList.contract, event: "MaintainersRemoved", logs: logs, sub: sub}, nil
}

// WatchMaintainersRemoved is a free log subscription operation binding the contract event 0x049aebb00c51204ed48ea3295dbe5661a8e0ade0462ae0c5b097897a4d98c327.
//
// Solidity: event MaintainersRemoved(address[] maintainers)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) WatchMaintainersRemoved(opts *bind.WatchOpts, sink chan<- *ForbiddenAddressListMaintainersRemoved) (event.Subscription, error) {

	logs, sub, err := _ForbiddenAddressList.contract.WatchLogs(opts, "MaintainersRemoved")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ForbiddenAddressListMaintainersRemoved)
				if err := _ForbiddenAddressList.contract.UnpackLog(event, "MaintainersRemoved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMaintainersRemoved is a log parse operation binding the contract event 0x049aebb00c51204ed48ea3295dbe5661a8e0ade0462ae0c5b097897a4d98c327.
//
// Solidity: event MaintainersRemoved(address[] maintainers)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) ParseMaintainersRemoved(log types.Log) (*ForbiddenAddressListMaintainersRemoved, error) {
	event := new(ForbiddenAddressListMaintainersRemoved)
	if err := _ForbiddenAddressList.contract.UnpackLog(event, "MaintainersRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ForbiddenAddressListPersonalAccountDerivedIterator is returned from FilterPersonalAccountDerived and is used to iterate over the raw logs and unpacked data for PersonalAccountDerived events raised by the ForbiddenAddressList contract.
type ForbiddenAddressListPersonalAccountDerivedIterator struct {
	Event *ForbiddenAddressListPersonalAccountDerived // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ForbiddenAddressListPersonalAccountDerivedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ForbiddenAddressListPersonalAccountDerived)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ForbiddenAddressListPersonalAccountDerived)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ForbiddenAddressListPersonalAccountDerivedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ForbiddenAddressListPersonalAccountDerivedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ForbiddenAddressListPersonalAccountDerived represents a PersonalAccountDerived event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListPersonalAccountDerived struct {
	SourceId        [32]byte
	OwnerAddress    string
	PersonalAccount common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterPersonalAccountDerived is a free log retrieval operation binding the contract event 0x160912c265dee30fcd8a0e2794f8c94822a2abdeca9a7aa902e0b6246bdcda3d.
//
// Solidity: event PersonalAccountDerived(bytes32 indexed sourceId, string ownerAddress, address personalAccount)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) FilterPersonalAccountDerived(opts *bind.FilterOpts, sourceId [][32]byte) (*ForbiddenAddressListPersonalAccountDerivedIterator, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _ForbiddenAddressList.contract.FilterLogs(opts, "PersonalAccountDerived", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return &ForbiddenAddressListPersonalAccountDerivedIterator{contract: _ForbiddenAddressList.contract, event: "PersonalAccountDerived", logs: logs, sub: sub}, nil
}

// WatchPersonalAccountDerived is a free log subscription operation binding the contract event 0x160912c265dee30fcd8a0e2794f8c94822a2abdeca9a7aa902e0b6246bdcda3d.
//
// Solidity: event PersonalAccountDerived(bytes32 indexed sourceId, string ownerAddress, address personalAccount)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) WatchPersonalAccountDerived(opts *bind.WatchOpts, sink chan<- *ForbiddenAddressListPersonalAccountDerived, sourceId [][32]byte) (event.Subscription, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _ForbiddenAddressList.contract.WatchLogs(opts, "PersonalAccountDerived", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ForbiddenAddressListPersonalAccountDerived)
				if err := _ForbiddenAddressList.contract.UnpackLog(event, "PersonalAccountDerived", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePersonalAccountDerived is a log parse operation binding the contract event 0x160912c265dee30fcd8a0e2794f8c94822a2abdeca9a7aa902e0b6246bdcda3d.
//
// Solidity: event PersonalAccountDerived(bytes32 indexed sourceId, string ownerAddress, address personalAccount)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) ParsePersonalAccountDerived(log types.Log) (*ForbiddenAddressListPersonalAccountDerived, error) {
	event := new(ForbiddenAddressListPersonalAccountDerived)
	if err := _ForbiddenAddressList.contract.UnpackLog(event, "PersonalAccountDerived", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ForbiddenAddressListPersonalAccountProviderSetIterator is returned from FilterPersonalAccountProviderSet and is used to iterate over the raw logs and unpacked data for PersonalAccountProviderSet events raised by the ForbiddenAddressList contract.
type ForbiddenAddressListPersonalAccountProviderSetIterator struct {
	Event *ForbiddenAddressListPersonalAccountProviderSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ForbiddenAddressListPersonalAccountProviderSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ForbiddenAddressListPersonalAccountProviderSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ForbiddenAddressListPersonalAccountProviderSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ForbiddenAddressListPersonalAccountProviderSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ForbiddenAddressListPersonalAccountProviderSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ForbiddenAddressListPersonalAccountProviderSet represents a PersonalAccountProviderSet event raised by the ForbiddenAddressList contract.
type ForbiddenAddressListPersonalAccountProviderSet struct {
	SourceId [32]byte
	Provider common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterPersonalAccountProviderSet is a free log retrieval operation binding the contract event 0xb3edb4a13e96f269ab0506d073f61db868fb533804adfda0284fa7e43dc77cc5.
//
// Solidity: event PersonalAccountProviderSet(bytes32 indexed sourceId, address provider)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) FilterPersonalAccountProviderSet(opts *bind.FilterOpts, sourceId [][32]byte) (*ForbiddenAddressListPersonalAccountProviderSetIterator, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _ForbiddenAddressList.contract.FilterLogs(opts, "PersonalAccountProviderSet", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return &ForbiddenAddressListPersonalAccountProviderSetIterator{contract: _ForbiddenAddressList.contract, event: "PersonalAccountProviderSet", logs: logs, sub: sub}, nil
}

// WatchPersonalAccountProviderSet is a free log subscription operation binding the contract event 0xb3edb4a13e96f269ab0506d073f61db868fb533804adfda0284fa7e43dc77cc5.
//
// Solidity: event PersonalAccountProviderSet(bytes32 indexed sourceId, address provider)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) WatchPersonalAccountProviderSet(opts *bind.WatchOpts, sink chan<- *ForbiddenAddressListPersonalAccountProviderSet, sourceId [][32]byte) (event.Subscription, error) {

	var sourceIdRule []interface{}
	for _, sourceIdItem := range sourceId {
		sourceIdRule = append(sourceIdRule, sourceIdItem)
	}

	logs, sub, err := _ForbiddenAddressList.contract.WatchLogs(opts, "PersonalAccountProviderSet", sourceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ForbiddenAddressListPersonalAccountProviderSet)
				if err := _ForbiddenAddressList.contract.UnpackLog(event, "PersonalAccountProviderSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePersonalAccountProviderSet is a log parse operation binding the contract event 0xb3edb4a13e96f269ab0506d073f61db868fb533804adfda0284fa7e43dc77cc5.
//
// Solidity: event PersonalAccountProviderSet(bytes32 indexed sourceId, address provider)
func (_ForbiddenAddressList *ForbiddenAddressListFilterer) ParsePersonalAccountProviderSet(log types.Log) (*ForbiddenAddressListPersonalAccountProviderSet, error) {
	event := new(ForbiddenAddressListPersonalAccountProviderSet)
	if err := _ForbiddenAddressList.contract.UnpackLog(event, "PersonalAccountProviderSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
