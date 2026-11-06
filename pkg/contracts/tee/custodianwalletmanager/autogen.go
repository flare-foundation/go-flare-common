// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package custodianwalletmanager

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

// ICustodianWalletsWallet is an auto generated low-level Go binding around an user-defined struct.
type ICustodianWalletsWallet struct {
	Owner             common.Address
	KeyType           [32]byte
	SigningAlgo       [32]byte
	Status            uint8
	MultisigThreshold uint64
	KeyCount          uint64
}

// IDiamondFacetCut is an auto generated low-level Go binding around an user-defined struct.
type IDiamondFacetCut struct {
	FacetAddress      common.Address
	Action            uint8
	FunctionSelectors [][4]byte
}

// IDiamondLoupeFacet is an auto generated low-level Go binding around an user-defined struct.
type IDiamondLoupeFacet struct {
	FacetAddress      common.Address
	FunctionSelectors [][4]byte
}

// CustodianWalletManagerMetaData contains all meta data concerning the CustodianWalletManager contract.
var CustodianWalletManagerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"AllWalletOwnersNotAllowedOnMainnet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AlreadyInProductionMode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DuplicatedPublicKey\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExtendedKeyRequired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"GovernedAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"GovernedAlreadyInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPublicKey\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPublicKeyData\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidThreshold\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidWalletStatus\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"keyType\",\"type\":\"bytes32\"}],\"name\":\"KeyTypeEncodingNotSupported\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"keyType\",\"type\":\"bytes32\"}],\"name\":\"KeyTypeNetworkMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoAddresses\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoWalletIds\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotOwnerOrPauser\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotOwnerOrUnpauser\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyExecutor\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyGovernance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyProposedOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OwnerNotAllowed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PublicKeysEmpty\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SigningAlgoNotSupported\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"signingAlgo\",\"type\":\"bytes32\"}],\"name\":\"SigningAlgoNotVerifiableOnChain\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TimelockCallNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TimelockNotAllowedYet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TimelockValueNotAllowed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WalletLevelKeyRequired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WalletNotFound\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"AllWalletOwnersAllowed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"AllWalletOwnersDisallowed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"owners\",\"type\":\"address[]\"}],\"name\":\"AllowedWalletOwnersAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"owners\",\"type\":\"address[]\"}],\"name\":\"AllowedWalletOwnersRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"facetAddress\",\"type\":\"address\"},{\"internalType\":\"enumIDiamond.FacetCutAction\",\"name\":\"action\",\"type\":\"uint8\"},{\"internalType\":\"bytes4[]\",\"name\":\"functionSelectors\",\"type\":\"bytes4[]\"}],\"indexed\":false,\"internalType\":\"structIDiamond.FacetCut[]\",\"name\":\"_diamondCut\",\"type\":\"tuple[]\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_init\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"_calldata\",\"type\":\"bytes\"}],\"name\":\"DiamondCut\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"encodedCall\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"encodedCallHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"allowedAfterTimestamp\",\"type\":\"uint256\"}],\"name\":\"GovernanceCallTimelocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"initialGovernance\",\"type\":\"address\"}],\"name\":\"GovernanceInitialised\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"governanceSettings\",\"type\":\"address\"}],\"name\":\"GovernedProductionModeEntered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"NewOwnerProposed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipConfirmed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"encodedCallHash\",\"type\":\"bytes32\"}],\"name\":\"TimelockedGovernanceCallCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"encodedCallHash\",\"type\":\"bytes32\"}],\"name\":\"TimelockedGovernanceCallExecuted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"keyType\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"signingAlgo\",\"type\":\"bytes32\"}],\"name\":\"WalletCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"}],\"name\":\"WalletEnabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"keyIndex\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"publicKeyData\",\"type\":\"bytes\"}],\"name\":\"WalletKeyAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"multisigThreshold\",\"type\":\"uint64\"}],\"name\":\"WalletMultisigThresholdSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"addresses\",\"type\":\"address[]\"}],\"name\":\"WalletPausersAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"addresses\",\"type\":\"address[]\"}],\"name\":\"WalletPausersRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"addresses\",\"type\":\"address[]\"}],\"name\":\"WalletUnpausersAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"addresses\",\"type\":\"address[]\"}],\"name\":\"WalletUnpausersRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32[]\",\"name\":\"walletIds\",\"type\":\"bytes32[]\"}],\"name\":\"WalletsPaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32[]\",\"name\":\"walletIds\",\"type\":\"bytes32[]\"}],\"name\":\"WalletsUnpaused\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_owners\",\"type\":\"address[]\"}],\"name\":\"addAllowedWalletOwners\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes[]\",\"name\":\"_publicKeysData\",\"type\":\"bytes[]\"}],\"name\":\"addKeys\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"_addresses\",\"type\":\"address[]\"}],\"name\":\"addWalletPausers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"_addresses\",\"type\":\"address[]\"}],\"name\":\"addWalletUnpausers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allWalletOwnersAllowed\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_allAllowed\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allowAllWalletOwners\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_encodedCall\",\"type\":\"bytes\"}],\"name\":\"cancelGovernanceCall\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"confirmOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_keyType\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"_signingAlgo\",\"type\":\"bytes32\"}],\"name\":\"createWallet\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"facetAddress\",\"type\":\"address\"},{\"internalType\":\"enumIDiamond.FacetCutAction\",\"name\":\"action\",\"type\":\"uint8\"},{\"internalType\":\"bytes4[]\",\"name\":\"functionSelectors\",\"type\":\"bytes4[]\"}],\"internalType\":\"structIDiamond.FacetCut[]\",\"name\":\"_diamondCut\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"_init\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_calldata\",\"type\":\"bytes\"}],\"name\":\"diamondCut\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"disallowAllWalletOwners\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"enableWallet\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_encodedCall\",\"type\":\"bytes\"}],\"name\":\"executeGovernanceCall\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"_functionSelector\",\"type\":\"bytes4\"}],\"name\":\"facetAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"facetAddress_\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"facetAddresses\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"facetAddresses_\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_facet\",\"type\":\"address\"}],\"name\":\"facetFunctionSelectors\",\"outputs\":[{\"internalType\":\"bytes4[]\",\"name\":\"facetFunctionSelectors_\",\"type\":\"bytes4[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"facets\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"facetAddress\",\"type\":\"address\"},{\"internalType\":\"bytes4[]\",\"name\":\"functionSelectors\",\"type\":\"bytes4[]\"}],\"internalType\":\"structIDiamondLoupe.Facet[]\",\"name\":\"facets_\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"flareTeeManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"_flareTeeManager\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAddressUpdater\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAllowedWalletOwners\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"_allowedOwners\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNetwork\",\"outputs\":[{\"internalType\":\"enumIExternalNetwork.Network\",\"name\":\"_network\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWallet\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"keyType\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"signingAlgo\",\"type\":\"bytes32\"},{\"internalType\":\"enumIWalletManager.WalletStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"uint64\",\"name\":\"multisigThreshold\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"keyCount\",\"type\":\"uint64\"}],\"internalType\":\"structICustodianWallets.Wallet\",\"name\":\"_wallet\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletKeyType\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"_keyType\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletPausers\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"_pausers\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletPublicKeys\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_threshold\",\"type\":\"uint64\"},{\"internalType\":\"bytes[]\",\"name\":\"_publicKeys\",\"type\":\"bytes[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletSigningAlgo\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"_signingAlgo\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletStatus\",\"outputs\":[{\"internalType\":\"enumIWalletManager.WalletStatus\",\"name\":\"_status\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletUnpausers\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"_unpausers\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"governance\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"governanceSettings\",\"outputs\":[{\"internalType\":\"contractIGovernanceSettings\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"name\":\"isAllowedWalletOwner\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_isAllowed\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"isExecutor\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"isWalletPauser\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_isPauser\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"isWalletUnpauser\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_isUnpauser\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_walletIds\",\"type\":\"bytes32[]\"}],\"name\":\"pauseWallets\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"productionMode\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_newOwner\",\"type\":\"address\"}],\"name\":\"proposeNewOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_owners\",\"type\":\"address[]\"}],\"name\":\"removeAllowedWalletOwners\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"_addresses\",\"type\":\"address[]\"}],\"name\":\"removeWalletPausers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"_addresses\",\"type\":\"address[]\"}],\"name\":\"removeWalletUnpausers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"_multisigThreshold\",\"type\":\"uint64\"}],\"name\":\"setMultisigThreshold\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"switchToProductionMode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_walletIds\",\"type\":\"bytes32[]\"}],\"name\":\"unpauseWallets\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_contractNameHashes\",\"type\":\"bytes32[]\"},{\"internalType\":\"address[]\",\"name\":\"_contractAddresses\",\"type\":\"address[]\"}],\"name\":\"updateContractAddresses\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// CustodianWalletManagerABI is the input ABI used to generate the binding from.
// Deprecated: Use CustodianWalletManagerMetaData.ABI instead.
var CustodianWalletManagerABI = CustodianWalletManagerMetaData.ABI

// CustodianWalletManager is an auto generated Go binding around an Ethereum contract.
type CustodianWalletManager struct {
	CustodianWalletManagerCaller     // Read-only binding to the contract
	CustodianWalletManagerTransactor // Write-only binding to the contract
	CustodianWalletManagerFilterer   // Log filterer for contract events
}

// CustodianWalletManagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type CustodianWalletManagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CustodianWalletManagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type CustodianWalletManagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CustodianWalletManagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CustodianWalletManagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CustodianWalletManagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CustodianWalletManagerSession struct {
	Contract     *CustodianWalletManager // Generic contract binding to set the session for
	CallOpts     bind.CallOpts           // Call options to use throughout this session
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// CustodianWalletManagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CustodianWalletManagerCallerSession struct {
	Contract *CustodianWalletManagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                 // Call options to use throughout this session
}

// CustodianWalletManagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CustodianWalletManagerTransactorSession struct {
	Contract     *CustodianWalletManagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                 // Transaction auth options to use throughout this session
}

// CustodianWalletManagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type CustodianWalletManagerRaw struct {
	Contract *CustodianWalletManager // Generic contract binding to access the raw methods on
}

// CustodianWalletManagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CustodianWalletManagerCallerRaw struct {
	Contract *CustodianWalletManagerCaller // Generic read-only contract binding to access the raw methods on
}

// CustodianWalletManagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CustodianWalletManagerTransactorRaw struct {
	Contract *CustodianWalletManagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewCustodianWalletManager creates a new instance of CustodianWalletManager, bound to a specific deployed contract.
func NewCustodianWalletManager(address common.Address, backend bind.ContractBackend) (*CustodianWalletManager, error) {
	contract, err := bindCustodianWalletManager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManager{CustodianWalletManagerCaller: CustodianWalletManagerCaller{contract: contract}, CustodianWalletManagerTransactor: CustodianWalletManagerTransactor{contract: contract}, CustodianWalletManagerFilterer: CustodianWalletManagerFilterer{contract: contract}}, nil
}

// NewCustodianWalletManagerCaller creates a new read-only instance of CustodianWalletManager, bound to a specific deployed contract.
func NewCustodianWalletManagerCaller(address common.Address, caller bind.ContractCaller) (*CustodianWalletManagerCaller, error) {
	contract, err := bindCustodianWalletManager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerCaller{contract: contract}, nil
}

// NewCustodianWalletManagerTransactor creates a new write-only instance of CustodianWalletManager, bound to a specific deployed contract.
func NewCustodianWalletManagerTransactor(address common.Address, transactor bind.ContractTransactor) (*CustodianWalletManagerTransactor, error) {
	contract, err := bindCustodianWalletManager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerTransactor{contract: contract}, nil
}

// NewCustodianWalletManagerFilterer creates a new log filterer instance of CustodianWalletManager, bound to a specific deployed contract.
func NewCustodianWalletManagerFilterer(address common.Address, filterer bind.ContractFilterer) (*CustodianWalletManagerFilterer, error) {
	contract, err := bindCustodianWalletManager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerFilterer{contract: contract}, nil
}

// bindCustodianWalletManager binds a generic wrapper to an already deployed contract.
func bindCustodianWalletManager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := CustodianWalletManagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CustodianWalletManager *CustodianWalletManagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CustodianWalletManager.Contract.CustodianWalletManagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CustodianWalletManager *CustodianWalletManagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.CustodianWalletManagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CustodianWalletManager *CustodianWalletManagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.CustodianWalletManagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CustodianWalletManager *CustodianWalletManagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CustodianWalletManager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CustodianWalletManager *CustodianWalletManagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CustodianWalletManager *CustodianWalletManagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.contract.Transact(opts, method, params...)
}

// AllWalletOwnersAllowed is a free data retrieval call binding the contract method 0x94247332.
//
// Solidity: function allWalletOwnersAllowed() view returns(bool _allAllowed)
func (_CustodianWalletManager *CustodianWalletManagerCaller) AllWalletOwnersAllowed(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "allWalletOwnersAllowed")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// AllWalletOwnersAllowed is a free data retrieval call binding the contract method 0x94247332.
//
// Solidity: function allWalletOwnersAllowed() view returns(bool _allAllowed)
func (_CustodianWalletManager *CustodianWalletManagerSession) AllWalletOwnersAllowed() (bool, error) {
	return _CustodianWalletManager.Contract.AllWalletOwnersAllowed(&_CustodianWalletManager.CallOpts)
}

// AllWalletOwnersAllowed is a free data retrieval call binding the contract method 0x94247332.
//
// Solidity: function allWalletOwnersAllowed() view returns(bool _allAllowed)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) AllWalletOwnersAllowed() (bool, error) {
	return _CustodianWalletManager.Contract.AllWalletOwnersAllowed(&_CustodianWalletManager.CallOpts)
}

// FacetAddress is a free data retrieval call binding the contract method 0xcdffacc6.
//
// Solidity: function facetAddress(bytes4 _functionSelector) view returns(address facetAddress_)
func (_CustodianWalletManager *CustodianWalletManagerCaller) FacetAddress(opts *bind.CallOpts, _functionSelector [4]byte) (common.Address, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "facetAddress", _functionSelector)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FacetAddress is a free data retrieval call binding the contract method 0xcdffacc6.
//
// Solidity: function facetAddress(bytes4 _functionSelector) view returns(address facetAddress_)
func (_CustodianWalletManager *CustodianWalletManagerSession) FacetAddress(_functionSelector [4]byte) (common.Address, error) {
	return _CustodianWalletManager.Contract.FacetAddress(&_CustodianWalletManager.CallOpts, _functionSelector)
}

// FacetAddress is a free data retrieval call binding the contract method 0xcdffacc6.
//
// Solidity: function facetAddress(bytes4 _functionSelector) view returns(address facetAddress_)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) FacetAddress(_functionSelector [4]byte) (common.Address, error) {
	return _CustodianWalletManager.Contract.FacetAddress(&_CustodianWalletManager.CallOpts, _functionSelector)
}

// FacetAddresses is a free data retrieval call binding the contract method 0x52ef6b2c.
//
// Solidity: function facetAddresses() view returns(address[] facetAddresses_)
func (_CustodianWalletManager *CustodianWalletManagerCaller) FacetAddresses(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "facetAddresses")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// FacetAddresses is a free data retrieval call binding the contract method 0x52ef6b2c.
//
// Solidity: function facetAddresses() view returns(address[] facetAddresses_)
func (_CustodianWalletManager *CustodianWalletManagerSession) FacetAddresses() ([]common.Address, error) {
	return _CustodianWalletManager.Contract.FacetAddresses(&_CustodianWalletManager.CallOpts)
}

// FacetAddresses is a free data retrieval call binding the contract method 0x52ef6b2c.
//
// Solidity: function facetAddresses() view returns(address[] facetAddresses_)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) FacetAddresses() ([]common.Address, error) {
	return _CustodianWalletManager.Contract.FacetAddresses(&_CustodianWalletManager.CallOpts)
}

// FacetFunctionSelectors is a free data retrieval call binding the contract method 0xadfca15e.
//
// Solidity: function facetFunctionSelectors(address _facet) view returns(bytes4[] facetFunctionSelectors_)
func (_CustodianWalletManager *CustodianWalletManagerCaller) FacetFunctionSelectors(opts *bind.CallOpts, _facet common.Address) ([][4]byte, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "facetFunctionSelectors", _facet)

	if err != nil {
		return *new([][4]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][4]byte)).(*[][4]byte)

	return out0, err

}

// FacetFunctionSelectors is a free data retrieval call binding the contract method 0xadfca15e.
//
// Solidity: function facetFunctionSelectors(address _facet) view returns(bytes4[] facetFunctionSelectors_)
func (_CustodianWalletManager *CustodianWalletManagerSession) FacetFunctionSelectors(_facet common.Address) ([][4]byte, error) {
	return _CustodianWalletManager.Contract.FacetFunctionSelectors(&_CustodianWalletManager.CallOpts, _facet)
}

// FacetFunctionSelectors is a free data retrieval call binding the contract method 0xadfca15e.
//
// Solidity: function facetFunctionSelectors(address _facet) view returns(bytes4[] facetFunctionSelectors_)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) FacetFunctionSelectors(_facet common.Address) ([][4]byte, error) {
	return _CustodianWalletManager.Contract.FacetFunctionSelectors(&_CustodianWalletManager.CallOpts, _facet)
}

// Facets is a free data retrieval call binding the contract method 0x7a0ed627.
//
// Solidity: function facets() view returns((address,bytes4[])[] facets_)
func (_CustodianWalletManager *CustodianWalletManagerCaller) Facets(opts *bind.CallOpts) ([]IDiamondLoupeFacet, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "facets")

	if err != nil {
		return *new([]IDiamondLoupeFacet), err
	}

	out0 := *abi.ConvertType(out[0], new([]IDiamondLoupeFacet)).(*[]IDiamondLoupeFacet)

	return out0, err

}

// Facets is a free data retrieval call binding the contract method 0x7a0ed627.
//
// Solidity: function facets() view returns((address,bytes4[])[] facets_)
func (_CustodianWalletManager *CustodianWalletManagerSession) Facets() ([]IDiamondLoupeFacet, error) {
	return _CustodianWalletManager.Contract.Facets(&_CustodianWalletManager.CallOpts)
}

// Facets is a free data retrieval call binding the contract method 0x7a0ed627.
//
// Solidity: function facets() view returns((address,bytes4[])[] facets_)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) Facets() ([]IDiamondLoupeFacet, error) {
	return _CustodianWalletManager.Contract.Facets(&_CustodianWalletManager.CallOpts)
}

// FlareTeeManager is a free data retrieval call binding the contract method 0x453f7ab4.
//
// Solidity: function flareTeeManager() view returns(address _flareTeeManager)
func (_CustodianWalletManager *CustodianWalletManagerCaller) FlareTeeManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "flareTeeManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FlareTeeManager is a free data retrieval call binding the contract method 0x453f7ab4.
//
// Solidity: function flareTeeManager() view returns(address _flareTeeManager)
func (_CustodianWalletManager *CustodianWalletManagerSession) FlareTeeManager() (common.Address, error) {
	return _CustodianWalletManager.Contract.FlareTeeManager(&_CustodianWalletManager.CallOpts)
}

// FlareTeeManager is a free data retrieval call binding the contract method 0x453f7ab4.
//
// Solidity: function flareTeeManager() view returns(address _flareTeeManager)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) FlareTeeManager() (common.Address, error) {
	return _CustodianWalletManager.Contract.FlareTeeManager(&_CustodianWalletManager.CallOpts)
}

// GetAddressUpdater is a free data retrieval call binding the contract method 0x5267a15d.
//
// Solidity: function getAddressUpdater() view returns(address)
func (_CustodianWalletManager *CustodianWalletManagerCaller) GetAddressUpdater(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "getAddressUpdater")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAddressUpdater is a free data retrieval call binding the contract method 0x5267a15d.
//
// Solidity: function getAddressUpdater() view returns(address)
func (_CustodianWalletManager *CustodianWalletManagerSession) GetAddressUpdater() (common.Address, error) {
	return _CustodianWalletManager.Contract.GetAddressUpdater(&_CustodianWalletManager.CallOpts)
}

// GetAddressUpdater is a free data retrieval call binding the contract method 0x5267a15d.
//
// Solidity: function getAddressUpdater() view returns(address)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) GetAddressUpdater() (common.Address, error) {
	return _CustodianWalletManager.Contract.GetAddressUpdater(&_CustodianWalletManager.CallOpts)
}

// GetAllowedWalletOwners is a free data retrieval call binding the contract method 0x7403f42f.
//
// Solidity: function getAllowedWalletOwners() view returns(address[] _allowedOwners)
func (_CustodianWalletManager *CustodianWalletManagerCaller) GetAllowedWalletOwners(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "getAllowedWalletOwners")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetAllowedWalletOwners is a free data retrieval call binding the contract method 0x7403f42f.
//
// Solidity: function getAllowedWalletOwners() view returns(address[] _allowedOwners)
func (_CustodianWalletManager *CustodianWalletManagerSession) GetAllowedWalletOwners() ([]common.Address, error) {
	return _CustodianWalletManager.Contract.GetAllowedWalletOwners(&_CustodianWalletManager.CallOpts)
}

// GetAllowedWalletOwners is a free data retrieval call binding the contract method 0x7403f42f.
//
// Solidity: function getAllowedWalletOwners() view returns(address[] _allowedOwners)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) GetAllowedWalletOwners() ([]common.Address, error) {
	return _CustodianWalletManager.Contract.GetAllowedWalletOwners(&_CustodianWalletManager.CallOpts)
}

// GetNetwork is a free data retrieval call binding the contract method 0x07e4b7e9.
//
// Solidity: function getNetwork() view returns(uint8 _network)
func (_CustodianWalletManager *CustodianWalletManagerCaller) GetNetwork(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "getNetwork")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// GetNetwork is a free data retrieval call binding the contract method 0x07e4b7e9.
//
// Solidity: function getNetwork() view returns(uint8 _network)
func (_CustodianWalletManager *CustodianWalletManagerSession) GetNetwork() (uint8, error) {
	return _CustodianWalletManager.Contract.GetNetwork(&_CustodianWalletManager.CallOpts)
}

// GetNetwork is a free data retrieval call binding the contract method 0x07e4b7e9.
//
// Solidity: function getNetwork() view returns(uint8 _network)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) GetNetwork() (uint8, error) {
	return _CustodianWalletManager.Contract.GetNetwork(&_CustodianWalletManager.CallOpts)
}

// GetWallet is a free data retrieval call binding the contract method 0x789d392a.
//
// Solidity: function getWallet(bytes32 _walletId) view returns((address,bytes32,bytes32,uint8,uint64,uint64) _wallet)
func (_CustodianWalletManager *CustodianWalletManagerCaller) GetWallet(opts *bind.CallOpts, _walletId [32]byte) (ICustodianWalletsWallet, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "getWallet", _walletId)

	if err != nil {
		return *new(ICustodianWalletsWallet), err
	}

	out0 := *abi.ConvertType(out[0], new(ICustodianWalletsWallet)).(*ICustodianWalletsWallet)

	return out0, err

}

// GetWallet is a free data retrieval call binding the contract method 0x789d392a.
//
// Solidity: function getWallet(bytes32 _walletId) view returns((address,bytes32,bytes32,uint8,uint64,uint64) _wallet)
func (_CustodianWalletManager *CustodianWalletManagerSession) GetWallet(_walletId [32]byte) (ICustodianWalletsWallet, error) {
	return _CustodianWalletManager.Contract.GetWallet(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWallet is a free data retrieval call binding the contract method 0x789d392a.
//
// Solidity: function getWallet(bytes32 _walletId) view returns((address,bytes32,bytes32,uint8,uint64,uint64) _wallet)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) GetWallet(_walletId [32]byte) (ICustodianWalletsWallet, error) {
	return _CustodianWalletManager.Contract.GetWallet(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWalletKeyType is a free data retrieval call binding the contract method 0x79082a52.
//
// Solidity: function getWalletKeyType(bytes32 _walletId) view returns(bytes32 _keyType)
func (_CustodianWalletManager *CustodianWalletManagerCaller) GetWalletKeyType(opts *bind.CallOpts, _walletId [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "getWalletKeyType", _walletId)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetWalletKeyType is a free data retrieval call binding the contract method 0x79082a52.
//
// Solidity: function getWalletKeyType(bytes32 _walletId) view returns(bytes32 _keyType)
func (_CustodianWalletManager *CustodianWalletManagerSession) GetWalletKeyType(_walletId [32]byte) ([32]byte, error) {
	return _CustodianWalletManager.Contract.GetWalletKeyType(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWalletKeyType is a free data retrieval call binding the contract method 0x79082a52.
//
// Solidity: function getWalletKeyType(bytes32 _walletId) view returns(bytes32 _keyType)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) GetWalletKeyType(_walletId [32]byte) ([32]byte, error) {
	return _CustodianWalletManager.Contract.GetWalletKeyType(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWalletOwner is a free data retrieval call binding the contract method 0xc8ebd47a.
//
// Solidity: function getWalletOwner(bytes32 _walletId) view returns(address _owner)
func (_CustodianWalletManager *CustodianWalletManagerCaller) GetWalletOwner(opts *bind.CallOpts, _walletId [32]byte) (common.Address, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "getWalletOwner", _walletId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetWalletOwner is a free data retrieval call binding the contract method 0xc8ebd47a.
//
// Solidity: function getWalletOwner(bytes32 _walletId) view returns(address _owner)
func (_CustodianWalletManager *CustodianWalletManagerSession) GetWalletOwner(_walletId [32]byte) (common.Address, error) {
	return _CustodianWalletManager.Contract.GetWalletOwner(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWalletOwner is a free data retrieval call binding the contract method 0xc8ebd47a.
//
// Solidity: function getWalletOwner(bytes32 _walletId) view returns(address _owner)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) GetWalletOwner(_walletId [32]byte) (common.Address, error) {
	return _CustodianWalletManager.Contract.GetWalletOwner(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWalletPausers is a free data retrieval call binding the contract method 0x4f0f7b65.
//
// Solidity: function getWalletPausers(bytes32 _walletId) view returns(address[] _pausers)
func (_CustodianWalletManager *CustodianWalletManagerCaller) GetWalletPausers(opts *bind.CallOpts, _walletId [32]byte) ([]common.Address, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "getWalletPausers", _walletId)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetWalletPausers is a free data retrieval call binding the contract method 0x4f0f7b65.
//
// Solidity: function getWalletPausers(bytes32 _walletId) view returns(address[] _pausers)
func (_CustodianWalletManager *CustodianWalletManagerSession) GetWalletPausers(_walletId [32]byte) ([]common.Address, error) {
	return _CustodianWalletManager.Contract.GetWalletPausers(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWalletPausers is a free data retrieval call binding the contract method 0x4f0f7b65.
//
// Solidity: function getWalletPausers(bytes32 _walletId) view returns(address[] _pausers)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) GetWalletPausers(_walletId [32]byte) ([]common.Address, error) {
	return _CustodianWalletManager.Contract.GetWalletPausers(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWalletPublicKeys is a free data retrieval call binding the contract method 0x6205085f.
//
// Solidity: function getWalletPublicKeys(bytes32 _walletId) view returns(uint64 _threshold, bytes[] _publicKeys)
func (_CustodianWalletManager *CustodianWalletManagerCaller) GetWalletPublicKeys(opts *bind.CallOpts, _walletId [32]byte) (struct {
	Threshold  uint64
	PublicKeys [][]byte
}, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "getWalletPublicKeys", _walletId)

	outstruct := new(struct {
		Threshold  uint64
		PublicKeys [][]byte
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Threshold = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.PublicKeys = *abi.ConvertType(out[1], new([][]byte)).(*[][]byte)

	return *outstruct, err

}

// GetWalletPublicKeys is a free data retrieval call binding the contract method 0x6205085f.
//
// Solidity: function getWalletPublicKeys(bytes32 _walletId) view returns(uint64 _threshold, bytes[] _publicKeys)
func (_CustodianWalletManager *CustodianWalletManagerSession) GetWalletPublicKeys(_walletId [32]byte) (struct {
	Threshold  uint64
	PublicKeys [][]byte
}, error) {
	return _CustodianWalletManager.Contract.GetWalletPublicKeys(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWalletPublicKeys is a free data retrieval call binding the contract method 0x6205085f.
//
// Solidity: function getWalletPublicKeys(bytes32 _walletId) view returns(uint64 _threshold, bytes[] _publicKeys)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) GetWalletPublicKeys(_walletId [32]byte) (struct {
	Threshold  uint64
	PublicKeys [][]byte
}, error) {
	return _CustodianWalletManager.Contract.GetWalletPublicKeys(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWalletSigningAlgo is a free data retrieval call binding the contract method 0x19201cb8.
//
// Solidity: function getWalletSigningAlgo(bytes32 _walletId) view returns(bytes32 _signingAlgo)
func (_CustodianWalletManager *CustodianWalletManagerCaller) GetWalletSigningAlgo(opts *bind.CallOpts, _walletId [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "getWalletSigningAlgo", _walletId)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetWalletSigningAlgo is a free data retrieval call binding the contract method 0x19201cb8.
//
// Solidity: function getWalletSigningAlgo(bytes32 _walletId) view returns(bytes32 _signingAlgo)
func (_CustodianWalletManager *CustodianWalletManagerSession) GetWalletSigningAlgo(_walletId [32]byte) ([32]byte, error) {
	return _CustodianWalletManager.Contract.GetWalletSigningAlgo(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWalletSigningAlgo is a free data retrieval call binding the contract method 0x19201cb8.
//
// Solidity: function getWalletSigningAlgo(bytes32 _walletId) view returns(bytes32 _signingAlgo)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) GetWalletSigningAlgo(_walletId [32]byte) ([32]byte, error) {
	return _CustodianWalletManager.Contract.GetWalletSigningAlgo(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWalletStatus is a free data retrieval call binding the contract method 0xbfb5dcf9.
//
// Solidity: function getWalletStatus(bytes32 _walletId) view returns(uint8 _status)
func (_CustodianWalletManager *CustodianWalletManagerCaller) GetWalletStatus(opts *bind.CallOpts, _walletId [32]byte) (uint8, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "getWalletStatus", _walletId)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// GetWalletStatus is a free data retrieval call binding the contract method 0xbfb5dcf9.
//
// Solidity: function getWalletStatus(bytes32 _walletId) view returns(uint8 _status)
func (_CustodianWalletManager *CustodianWalletManagerSession) GetWalletStatus(_walletId [32]byte) (uint8, error) {
	return _CustodianWalletManager.Contract.GetWalletStatus(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWalletStatus is a free data retrieval call binding the contract method 0xbfb5dcf9.
//
// Solidity: function getWalletStatus(bytes32 _walletId) view returns(uint8 _status)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) GetWalletStatus(_walletId [32]byte) (uint8, error) {
	return _CustodianWalletManager.Contract.GetWalletStatus(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWalletUnpausers is a free data retrieval call binding the contract method 0x7ae59454.
//
// Solidity: function getWalletUnpausers(bytes32 _walletId) view returns(address[] _unpausers)
func (_CustodianWalletManager *CustodianWalletManagerCaller) GetWalletUnpausers(opts *bind.CallOpts, _walletId [32]byte) ([]common.Address, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "getWalletUnpausers", _walletId)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetWalletUnpausers is a free data retrieval call binding the contract method 0x7ae59454.
//
// Solidity: function getWalletUnpausers(bytes32 _walletId) view returns(address[] _unpausers)
func (_CustodianWalletManager *CustodianWalletManagerSession) GetWalletUnpausers(_walletId [32]byte) ([]common.Address, error) {
	return _CustodianWalletManager.Contract.GetWalletUnpausers(&_CustodianWalletManager.CallOpts, _walletId)
}

// GetWalletUnpausers is a free data retrieval call binding the contract method 0x7ae59454.
//
// Solidity: function getWalletUnpausers(bytes32 _walletId) view returns(address[] _unpausers)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) GetWalletUnpausers(_walletId [32]byte) ([]common.Address, error) {
	return _CustodianWalletManager.Contract.GetWalletUnpausers(&_CustodianWalletManager.CallOpts, _walletId)
}

// Governance is a free data retrieval call binding the contract method 0x5aa6e675.
//
// Solidity: function governance() view returns(address)
func (_CustodianWalletManager *CustodianWalletManagerCaller) Governance(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "governance")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Governance is a free data retrieval call binding the contract method 0x5aa6e675.
//
// Solidity: function governance() view returns(address)
func (_CustodianWalletManager *CustodianWalletManagerSession) Governance() (common.Address, error) {
	return _CustodianWalletManager.Contract.Governance(&_CustodianWalletManager.CallOpts)
}

// Governance is a free data retrieval call binding the contract method 0x5aa6e675.
//
// Solidity: function governance() view returns(address)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) Governance() (common.Address, error) {
	return _CustodianWalletManager.Contract.Governance(&_CustodianWalletManager.CallOpts)
}

// GovernanceSettings is a free data retrieval call binding the contract method 0x62354e03.
//
// Solidity: function governanceSettings() view returns(address)
func (_CustodianWalletManager *CustodianWalletManagerCaller) GovernanceSettings(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "governanceSettings")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GovernanceSettings is a free data retrieval call binding the contract method 0x62354e03.
//
// Solidity: function governanceSettings() view returns(address)
func (_CustodianWalletManager *CustodianWalletManagerSession) GovernanceSettings() (common.Address, error) {
	return _CustodianWalletManager.Contract.GovernanceSettings(&_CustodianWalletManager.CallOpts)
}

// GovernanceSettings is a free data retrieval call binding the contract method 0x62354e03.
//
// Solidity: function governanceSettings() view returns(address)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) GovernanceSettings() (common.Address, error) {
	return _CustodianWalletManager.Contract.GovernanceSettings(&_CustodianWalletManager.CallOpts)
}

// IsAllowedWalletOwner is a free data retrieval call binding the contract method 0x0df90836.
//
// Solidity: function isAllowedWalletOwner(address _owner) view returns(bool _isAllowed)
func (_CustodianWalletManager *CustodianWalletManagerCaller) IsAllowedWalletOwner(opts *bind.CallOpts, _owner common.Address) (bool, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "isAllowedWalletOwner", _owner)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAllowedWalletOwner is a free data retrieval call binding the contract method 0x0df90836.
//
// Solidity: function isAllowedWalletOwner(address _owner) view returns(bool _isAllowed)
func (_CustodianWalletManager *CustodianWalletManagerSession) IsAllowedWalletOwner(_owner common.Address) (bool, error) {
	return _CustodianWalletManager.Contract.IsAllowedWalletOwner(&_CustodianWalletManager.CallOpts, _owner)
}

// IsAllowedWalletOwner is a free data retrieval call binding the contract method 0x0df90836.
//
// Solidity: function isAllowedWalletOwner(address _owner) view returns(bool _isAllowed)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) IsAllowedWalletOwner(_owner common.Address) (bool, error) {
	return _CustodianWalletManager.Contract.IsAllowedWalletOwner(&_CustodianWalletManager.CallOpts, _owner)
}

// IsExecutor is a free data retrieval call binding the contract method 0xdebfda30.
//
// Solidity: function isExecutor(address _address) view returns(bool)
func (_CustodianWalletManager *CustodianWalletManagerCaller) IsExecutor(opts *bind.CallOpts, _address common.Address) (bool, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "isExecutor", _address)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsExecutor is a free data retrieval call binding the contract method 0xdebfda30.
//
// Solidity: function isExecutor(address _address) view returns(bool)
func (_CustodianWalletManager *CustodianWalletManagerSession) IsExecutor(_address common.Address) (bool, error) {
	return _CustodianWalletManager.Contract.IsExecutor(&_CustodianWalletManager.CallOpts, _address)
}

// IsExecutor is a free data retrieval call binding the contract method 0xdebfda30.
//
// Solidity: function isExecutor(address _address) view returns(bool)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) IsExecutor(_address common.Address) (bool, error) {
	return _CustodianWalletManager.Contract.IsExecutor(&_CustodianWalletManager.CallOpts, _address)
}

// IsWalletPauser is a free data retrieval call binding the contract method 0xd7ecfe4e.
//
// Solidity: function isWalletPauser(bytes32 _walletId, address _address) view returns(bool _isPauser)
func (_CustodianWalletManager *CustodianWalletManagerCaller) IsWalletPauser(opts *bind.CallOpts, _walletId [32]byte, _address common.Address) (bool, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "isWalletPauser", _walletId, _address)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsWalletPauser is a free data retrieval call binding the contract method 0xd7ecfe4e.
//
// Solidity: function isWalletPauser(bytes32 _walletId, address _address) view returns(bool _isPauser)
func (_CustodianWalletManager *CustodianWalletManagerSession) IsWalletPauser(_walletId [32]byte, _address common.Address) (bool, error) {
	return _CustodianWalletManager.Contract.IsWalletPauser(&_CustodianWalletManager.CallOpts, _walletId, _address)
}

// IsWalletPauser is a free data retrieval call binding the contract method 0xd7ecfe4e.
//
// Solidity: function isWalletPauser(bytes32 _walletId, address _address) view returns(bool _isPauser)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) IsWalletPauser(_walletId [32]byte, _address common.Address) (bool, error) {
	return _CustodianWalletManager.Contract.IsWalletPauser(&_CustodianWalletManager.CallOpts, _walletId, _address)
}

// IsWalletUnpauser is a free data retrieval call binding the contract method 0xef244a09.
//
// Solidity: function isWalletUnpauser(bytes32 _walletId, address _address) view returns(bool _isUnpauser)
func (_CustodianWalletManager *CustodianWalletManagerCaller) IsWalletUnpauser(opts *bind.CallOpts, _walletId [32]byte, _address common.Address) (bool, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "isWalletUnpauser", _walletId, _address)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsWalletUnpauser is a free data retrieval call binding the contract method 0xef244a09.
//
// Solidity: function isWalletUnpauser(bytes32 _walletId, address _address) view returns(bool _isUnpauser)
func (_CustodianWalletManager *CustodianWalletManagerSession) IsWalletUnpauser(_walletId [32]byte, _address common.Address) (bool, error) {
	return _CustodianWalletManager.Contract.IsWalletUnpauser(&_CustodianWalletManager.CallOpts, _walletId, _address)
}

// IsWalletUnpauser is a free data retrieval call binding the contract method 0xef244a09.
//
// Solidity: function isWalletUnpauser(bytes32 _walletId, address _address) view returns(bool _isUnpauser)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) IsWalletUnpauser(_walletId [32]byte, _address common.Address) (bool, error) {
	return _CustodianWalletManager.Contract.IsWalletUnpauser(&_CustodianWalletManager.CallOpts, _walletId, _address)
}

// ProductionMode is a free data retrieval call binding the contract method 0xe17f212e.
//
// Solidity: function productionMode() view returns(bool)
func (_CustodianWalletManager *CustodianWalletManagerCaller) ProductionMode(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "productionMode")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ProductionMode is a free data retrieval call binding the contract method 0xe17f212e.
//
// Solidity: function productionMode() view returns(bool)
func (_CustodianWalletManager *CustodianWalletManagerSession) ProductionMode() (bool, error) {
	return _CustodianWalletManager.Contract.ProductionMode(&_CustodianWalletManager.CallOpts)
}

// ProductionMode is a free data retrieval call binding the contract method 0xe17f212e.
//
// Solidity: function productionMode() view returns(bool)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) ProductionMode() (bool, error) {
	return _CustodianWalletManager.Contract.ProductionMode(&_CustodianWalletManager.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_CustodianWalletManager *CustodianWalletManagerCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _CustodianWalletManager.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_CustodianWalletManager *CustodianWalletManagerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _CustodianWalletManager.Contract.SupportsInterface(&_CustodianWalletManager.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_CustodianWalletManager *CustodianWalletManagerCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _CustodianWalletManager.Contract.SupportsInterface(&_CustodianWalletManager.CallOpts, interfaceId)
}

// AddAllowedWalletOwners is a paid mutator transaction binding the contract method 0x8fec7a5c.
//
// Solidity: function addAllowedWalletOwners(address[] _owners) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) AddAllowedWalletOwners(opts *bind.TransactOpts, _owners []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "addAllowedWalletOwners", _owners)
}

// AddAllowedWalletOwners is a paid mutator transaction binding the contract method 0x8fec7a5c.
//
// Solidity: function addAllowedWalletOwners(address[] _owners) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) AddAllowedWalletOwners(_owners []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.AddAllowedWalletOwners(&_CustodianWalletManager.TransactOpts, _owners)
}

// AddAllowedWalletOwners is a paid mutator transaction binding the contract method 0x8fec7a5c.
//
// Solidity: function addAllowedWalletOwners(address[] _owners) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) AddAllowedWalletOwners(_owners []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.AddAllowedWalletOwners(&_CustodianWalletManager.TransactOpts, _owners)
}

// AddKeys is a paid mutator transaction binding the contract method 0xdb665b07.
//
// Solidity: function addKeys(bytes32 _walletId, bytes[] _publicKeysData) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) AddKeys(opts *bind.TransactOpts, _walletId [32]byte, _publicKeysData [][]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "addKeys", _walletId, _publicKeysData)
}

// AddKeys is a paid mutator transaction binding the contract method 0xdb665b07.
//
// Solidity: function addKeys(bytes32 _walletId, bytes[] _publicKeysData) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) AddKeys(_walletId [32]byte, _publicKeysData [][]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.AddKeys(&_CustodianWalletManager.TransactOpts, _walletId, _publicKeysData)
}

// AddKeys is a paid mutator transaction binding the contract method 0xdb665b07.
//
// Solidity: function addKeys(bytes32 _walletId, bytes[] _publicKeysData) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) AddKeys(_walletId [32]byte, _publicKeysData [][]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.AddKeys(&_CustodianWalletManager.TransactOpts, _walletId, _publicKeysData)
}

// AddWalletPausers is a paid mutator transaction binding the contract method 0xae08914f.
//
// Solidity: function addWalletPausers(bytes32 _walletId, address[] _addresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) AddWalletPausers(opts *bind.TransactOpts, _walletId [32]byte, _addresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "addWalletPausers", _walletId, _addresses)
}

// AddWalletPausers is a paid mutator transaction binding the contract method 0xae08914f.
//
// Solidity: function addWalletPausers(bytes32 _walletId, address[] _addresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) AddWalletPausers(_walletId [32]byte, _addresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.AddWalletPausers(&_CustodianWalletManager.TransactOpts, _walletId, _addresses)
}

// AddWalletPausers is a paid mutator transaction binding the contract method 0xae08914f.
//
// Solidity: function addWalletPausers(bytes32 _walletId, address[] _addresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) AddWalletPausers(_walletId [32]byte, _addresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.AddWalletPausers(&_CustodianWalletManager.TransactOpts, _walletId, _addresses)
}

// AddWalletUnpausers is a paid mutator transaction binding the contract method 0x0d56b93e.
//
// Solidity: function addWalletUnpausers(bytes32 _walletId, address[] _addresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) AddWalletUnpausers(opts *bind.TransactOpts, _walletId [32]byte, _addresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "addWalletUnpausers", _walletId, _addresses)
}

// AddWalletUnpausers is a paid mutator transaction binding the contract method 0x0d56b93e.
//
// Solidity: function addWalletUnpausers(bytes32 _walletId, address[] _addresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) AddWalletUnpausers(_walletId [32]byte, _addresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.AddWalletUnpausers(&_CustodianWalletManager.TransactOpts, _walletId, _addresses)
}

// AddWalletUnpausers is a paid mutator transaction binding the contract method 0x0d56b93e.
//
// Solidity: function addWalletUnpausers(bytes32 _walletId, address[] _addresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) AddWalletUnpausers(_walletId [32]byte, _addresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.AddWalletUnpausers(&_CustodianWalletManager.TransactOpts, _walletId, _addresses)
}

// AllowAllWalletOwners is a paid mutator transaction binding the contract method 0xb769bff1.
//
// Solidity: function allowAllWalletOwners() returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) AllowAllWalletOwners(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "allowAllWalletOwners")
}

// AllowAllWalletOwners is a paid mutator transaction binding the contract method 0xb769bff1.
//
// Solidity: function allowAllWalletOwners() returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) AllowAllWalletOwners() (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.AllowAllWalletOwners(&_CustodianWalletManager.TransactOpts)
}

// AllowAllWalletOwners is a paid mutator transaction binding the contract method 0xb769bff1.
//
// Solidity: function allowAllWalletOwners() returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) AllowAllWalletOwners() (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.AllowAllWalletOwners(&_CustodianWalletManager.TransactOpts)
}

// CancelGovernanceCall is a paid mutator transaction binding the contract method 0x16fc2f6d.
//
// Solidity: function cancelGovernanceCall(bytes _encodedCall) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) CancelGovernanceCall(opts *bind.TransactOpts, _encodedCall []byte) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "cancelGovernanceCall", _encodedCall)
}

// CancelGovernanceCall is a paid mutator transaction binding the contract method 0x16fc2f6d.
//
// Solidity: function cancelGovernanceCall(bytes _encodedCall) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) CancelGovernanceCall(_encodedCall []byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.CancelGovernanceCall(&_CustodianWalletManager.TransactOpts, _encodedCall)
}

// CancelGovernanceCall is a paid mutator transaction binding the contract method 0x16fc2f6d.
//
// Solidity: function cancelGovernanceCall(bytes _encodedCall) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) CancelGovernanceCall(_encodedCall []byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.CancelGovernanceCall(&_CustodianWalletManager.TransactOpts, _encodedCall)
}

// ConfirmOwnership is a paid mutator transaction binding the contract method 0x7ff0e872.
//
// Solidity: function confirmOwnership(bytes32 _walletId) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) ConfirmOwnership(opts *bind.TransactOpts, _walletId [32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "confirmOwnership", _walletId)
}

// ConfirmOwnership is a paid mutator transaction binding the contract method 0x7ff0e872.
//
// Solidity: function confirmOwnership(bytes32 _walletId) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) ConfirmOwnership(_walletId [32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.ConfirmOwnership(&_CustodianWalletManager.TransactOpts, _walletId)
}

// ConfirmOwnership is a paid mutator transaction binding the contract method 0x7ff0e872.
//
// Solidity: function confirmOwnership(bytes32 _walletId) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) ConfirmOwnership(_walletId [32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.ConfirmOwnership(&_CustodianWalletManager.TransactOpts, _walletId)
}

// CreateWallet is a paid mutator transaction binding the contract method 0x341e755e.
//
// Solidity: function createWallet(bytes32 _keyType, bytes32 _signingAlgo) returns(bytes32 _walletId)
func (_CustodianWalletManager *CustodianWalletManagerTransactor) CreateWallet(opts *bind.TransactOpts, _keyType [32]byte, _signingAlgo [32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "createWallet", _keyType, _signingAlgo)
}

// CreateWallet is a paid mutator transaction binding the contract method 0x341e755e.
//
// Solidity: function createWallet(bytes32 _keyType, bytes32 _signingAlgo) returns(bytes32 _walletId)
func (_CustodianWalletManager *CustodianWalletManagerSession) CreateWallet(_keyType [32]byte, _signingAlgo [32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.CreateWallet(&_CustodianWalletManager.TransactOpts, _keyType, _signingAlgo)
}

// CreateWallet is a paid mutator transaction binding the contract method 0x341e755e.
//
// Solidity: function createWallet(bytes32 _keyType, bytes32 _signingAlgo) returns(bytes32 _walletId)
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) CreateWallet(_keyType [32]byte, _signingAlgo [32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.CreateWallet(&_CustodianWalletManager.TransactOpts, _keyType, _signingAlgo)
}

// DiamondCut is a paid mutator transaction binding the contract method 0x1f931c1c.
//
// Solidity: function diamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) DiamondCut(opts *bind.TransactOpts, _diamondCut []IDiamondFacetCut, _init common.Address, _calldata []byte) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "diamondCut", _diamondCut, _init, _calldata)
}

// DiamondCut is a paid mutator transaction binding the contract method 0x1f931c1c.
//
// Solidity: function diamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) DiamondCut(_diamondCut []IDiamondFacetCut, _init common.Address, _calldata []byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.DiamondCut(&_CustodianWalletManager.TransactOpts, _diamondCut, _init, _calldata)
}

// DiamondCut is a paid mutator transaction binding the contract method 0x1f931c1c.
//
// Solidity: function diamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) DiamondCut(_diamondCut []IDiamondFacetCut, _init common.Address, _calldata []byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.DiamondCut(&_CustodianWalletManager.TransactOpts, _diamondCut, _init, _calldata)
}

// DisallowAllWalletOwners is a paid mutator transaction binding the contract method 0x5466377d.
//
// Solidity: function disallowAllWalletOwners() returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) DisallowAllWalletOwners(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "disallowAllWalletOwners")
}

// DisallowAllWalletOwners is a paid mutator transaction binding the contract method 0x5466377d.
//
// Solidity: function disallowAllWalletOwners() returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) DisallowAllWalletOwners() (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.DisallowAllWalletOwners(&_CustodianWalletManager.TransactOpts)
}

// DisallowAllWalletOwners is a paid mutator transaction binding the contract method 0x5466377d.
//
// Solidity: function disallowAllWalletOwners() returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) DisallowAllWalletOwners() (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.DisallowAllWalletOwners(&_CustodianWalletManager.TransactOpts)
}

// EnableWallet is a paid mutator transaction binding the contract method 0x676f358c.
//
// Solidity: function enableWallet(bytes32 _walletId) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) EnableWallet(opts *bind.TransactOpts, _walletId [32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "enableWallet", _walletId)
}

// EnableWallet is a paid mutator transaction binding the contract method 0x676f358c.
//
// Solidity: function enableWallet(bytes32 _walletId) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) EnableWallet(_walletId [32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.EnableWallet(&_CustodianWalletManager.TransactOpts, _walletId)
}

// EnableWallet is a paid mutator transaction binding the contract method 0x676f358c.
//
// Solidity: function enableWallet(bytes32 _walletId) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) EnableWallet(_walletId [32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.EnableWallet(&_CustodianWalletManager.TransactOpts, _walletId)
}

// ExecuteGovernanceCall is a paid mutator transaction binding the contract method 0x20c5f99d.
//
// Solidity: function executeGovernanceCall(bytes _encodedCall) payable returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) ExecuteGovernanceCall(opts *bind.TransactOpts, _encodedCall []byte) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "executeGovernanceCall", _encodedCall)
}

// ExecuteGovernanceCall is a paid mutator transaction binding the contract method 0x20c5f99d.
//
// Solidity: function executeGovernanceCall(bytes _encodedCall) payable returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) ExecuteGovernanceCall(_encodedCall []byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.ExecuteGovernanceCall(&_CustodianWalletManager.TransactOpts, _encodedCall)
}

// ExecuteGovernanceCall is a paid mutator transaction binding the contract method 0x20c5f99d.
//
// Solidity: function executeGovernanceCall(bytes _encodedCall) payable returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) ExecuteGovernanceCall(_encodedCall []byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.ExecuteGovernanceCall(&_CustodianWalletManager.TransactOpts, _encodedCall)
}

// PauseWallets is a paid mutator transaction binding the contract method 0x7089cca6.
//
// Solidity: function pauseWallets(bytes32[] _walletIds) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) PauseWallets(opts *bind.TransactOpts, _walletIds [][32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "pauseWallets", _walletIds)
}

// PauseWallets is a paid mutator transaction binding the contract method 0x7089cca6.
//
// Solidity: function pauseWallets(bytes32[] _walletIds) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) PauseWallets(_walletIds [][32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.PauseWallets(&_CustodianWalletManager.TransactOpts, _walletIds)
}

// PauseWallets is a paid mutator transaction binding the contract method 0x7089cca6.
//
// Solidity: function pauseWallets(bytes32[] _walletIds) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) PauseWallets(_walletIds [][32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.PauseWallets(&_CustodianWalletManager.TransactOpts, _walletIds)
}

// ProposeNewOwner is a paid mutator transaction binding the contract method 0x3ad60dd6.
//
// Solidity: function proposeNewOwner(bytes32 _walletId, address _newOwner) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) ProposeNewOwner(opts *bind.TransactOpts, _walletId [32]byte, _newOwner common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "proposeNewOwner", _walletId, _newOwner)
}

// ProposeNewOwner is a paid mutator transaction binding the contract method 0x3ad60dd6.
//
// Solidity: function proposeNewOwner(bytes32 _walletId, address _newOwner) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) ProposeNewOwner(_walletId [32]byte, _newOwner common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.ProposeNewOwner(&_CustodianWalletManager.TransactOpts, _walletId, _newOwner)
}

// ProposeNewOwner is a paid mutator transaction binding the contract method 0x3ad60dd6.
//
// Solidity: function proposeNewOwner(bytes32 _walletId, address _newOwner) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) ProposeNewOwner(_walletId [32]byte, _newOwner common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.ProposeNewOwner(&_CustodianWalletManager.TransactOpts, _walletId, _newOwner)
}

// RemoveAllowedWalletOwners is a paid mutator transaction binding the contract method 0x1311edea.
//
// Solidity: function removeAllowedWalletOwners(address[] _owners) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) RemoveAllowedWalletOwners(opts *bind.TransactOpts, _owners []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "removeAllowedWalletOwners", _owners)
}

// RemoveAllowedWalletOwners is a paid mutator transaction binding the contract method 0x1311edea.
//
// Solidity: function removeAllowedWalletOwners(address[] _owners) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) RemoveAllowedWalletOwners(_owners []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.RemoveAllowedWalletOwners(&_CustodianWalletManager.TransactOpts, _owners)
}

// RemoveAllowedWalletOwners is a paid mutator transaction binding the contract method 0x1311edea.
//
// Solidity: function removeAllowedWalletOwners(address[] _owners) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) RemoveAllowedWalletOwners(_owners []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.RemoveAllowedWalletOwners(&_CustodianWalletManager.TransactOpts, _owners)
}

// RemoveWalletPausers is a paid mutator transaction binding the contract method 0xb128354c.
//
// Solidity: function removeWalletPausers(bytes32 _walletId, address[] _addresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) RemoveWalletPausers(opts *bind.TransactOpts, _walletId [32]byte, _addresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "removeWalletPausers", _walletId, _addresses)
}

// RemoveWalletPausers is a paid mutator transaction binding the contract method 0xb128354c.
//
// Solidity: function removeWalletPausers(bytes32 _walletId, address[] _addresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) RemoveWalletPausers(_walletId [32]byte, _addresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.RemoveWalletPausers(&_CustodianWalletManager.TransactOpts, _walletId, _addresses)
}

// RemoveWalletPausers is a paid mutator transaction binding the contract method 0xb128354c.
//
// Solidity: function removeWalletPausers(bytes32 _walletId, address[] _addresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) RemoveWalletPausers(_walletId [32]byte, _addresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.RemoveWalletPausers(&_CustodianWalletManager.TransactOpts, _walletId, _addresses)
}

// RemoveWalletUnpausers is a paid mutator transaction binding the contract method 0x2d5b52b1.
//
// Solidity: function removeWalletUnpausers(bytes32 _walletId, address[] _addresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) RemoveWalletUnpausers(opts *bind.TransactOpts, _walletId [32]byte, _addresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "removeWalletUnpausers", _walletId, _addresses)
}

// RemoveWalletUnpausers is a paid mutator transaction binding the contract method 0x2d5b52b1.
//
// Solidity: function removeWalletUnpausers(bytes32 _walletId, address[] _addresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) RemoveWalletUnpausers(_walletId [32]byte, _addresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.RemoveWalletUnpausers(&_CustodianWalletManager.TransactOpts, _walletId, _addresses)
}

// RemoveWalletUnpausers is a paid mutator transaction binding the contract method 0x2d5b52b1.
//
// Solidity: function removeWalletUnpausers(bytes32 _walletId, address[] _addresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) RemoveWalletUnpausers(_walletId [32]byte, _addresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.RemoveWalletUnpausers(&_CustodianWalletManager.TransactOpts, _walletId, _addresses)
}

// SetMultisigThreshold is a paid mutator transaction binding the contract method 0x62101d0a.
//
// Solidity: function setMultisigThreshold(bytes32 _walletId, uint64 _multisigThreshold) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) SetMultisigThreshold(opts *bind.TransactOpts, _walletId [32]byte, _multisigThreshold uint64) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "setMultisigThreshold", _walletId, _multisigThreshold)
}

// SetMultisigThreshold is a paid mutator transaction binding the contract method 0x62101d0a.
//
// Solidity: function setMultisigThreshold(bytes32 _walletId, uint64 _multisigThreshold) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) SetMultisigThreshold(_walletId [32]byte, _multisigThreshold uint64) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.SetMultisigThreshold(&_CustodianWalletManager.TransactOpts, _walletId, _multisigThreshold)
}

// SetMultisigThreshold is a paid mutator transaction binding the contract method 0x62101d0a.
//
// Solidity: function setMultisigThreshold(bytes32 _walletId, uint64 _multisigThreshold) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) SetMultisigThreshold(_walletId [32]byte, _multisigThreshold uint64) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.SetMultisigThreshold(&_CustodianWalletManager.TransactOpts, _walletId, _multisigThreshold)
}

// SwitchToProductionMode is a paid mutator transaction binding the contract method 0xf5a98383.
//
// Solidity: function switchToProductionMode() returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) SwitchToProductionMode(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "switchToProductionMode")
}

// SwitchToProductionMode is a paid mutator transaction binding the contract method 0xf5a98383.
//
// Solidity: function switchToProductionMode() returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) SwitchToProductionMode() (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.SwitchToProductionMode(&_CustodianWalletManager.TransactOpts)
}

// SwitchToProductionMode is a paid mutator transaction binding the contract method 0xf5a98383.
//
// Solidity: function switchToProductionMode() returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) SwitchToProductionMode() (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.SwitchToProductionMode(&_CustodianWalletManager.TransactOpts)
}

// UnpauseWallets is a paid mutator transaction binding the contract method 0x5f85f96f.
//
// Solidity: function unpauseWallets(bytes32[] _walletIds) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) UnpauseWallets(opts *bind.TransactOpts, _walletIds [][32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "unpauseWallets", _walletIds)
}

// UnpauseWallets is a paid mutator transaction binding the contract method 0x5f85f96f.
//
// Solidity: function unpauseWallets(bytes32[] _walletIds) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) UnpauseWallets(_walletIds [][32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.UnpauseWallets(&_CustodianWalletManager.TransactOpts, _walletIds)
}

// UnpauseWallets is a paid mutator transaction binding the contract method 0x5f85f96f.
//
// Solidity: function unpauseWallets(bytes32[] _walletIds) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) UnpauseWallets(_walletIds [][32]byte) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.UnpauseWallets(&_CustodianWalletManager.TransactOpts, _walletIds)
}

// UpdateContractAddresses is a paid mutator transaction binding the contract method 0xb00c0b76.
//
// Solidity: function updateContractAddresses(bytes32[] _contractNameHashes, address[] _contractAddresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactor) UpdateContractAddresses(opts *bind.TransactOpts, _contractNameHashes [][32]byte, _contractAddresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.contract.Transact(opts, "updateContractAddresses", _contractNameHashes, _contractAddresses)
}

// UpdateContractAddresses is a paid mutator transaction binding the contract method 0xb00c0b76.
//
// Solidity: function updateContractAddresses(bytes32[] _contractNameHashes, address[] _contractAddresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerSession) UpdateContractAddresses(_contractNameHashes [][32]byte, _contractAddresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.UpdateContractAddresses(&_CustodianWalletManager.TransactOpts, _contractNameHashes, _contractAddresses)
}

// UpdateContractAddresses is a paid mutator transaction binding the contract method 0xb00c0b76.
//
// Solidity: function updateContractAddresses(bytes32[] _contractNameHashes, address[] _contractAddresses) returns()
func (_CustodianWalletManager *CustodianWalletManagerTransactorSession) UpdateContractAddresses(_contractNameHashes [][32]byte, _contractAddresses []common.Address) (*types.Transaction, error) {
	return _CustodianWalletManager.Contract.UpdateContractAddresses(&_CustodianWalletManager.TransactOpts, _contractNameHashes, _contractAddresses)
}

// CustodianWalletManagerAllWalletOwnersAllowedIterator is returned from FilterAllWalletOwnersAllowed and is used to iterate over the raw logs and unpacked data for AllWalletOwnersAllowed events raised by the CustodianWalletManager contract.
type CustodianWalletManagerAllWalletOwnersAllowedIterator struct {
	Event *CustodianWalletManagerAllWalletOwnersAllowed // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerAllWalletOwnersAllowedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerAllWalletOwnersAllowed)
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
		it.Event = new(CustodianWalletManagerAllWalletOwnersAllowed)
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
func (it *CustodianWalletManagerAllWalletOwnersAllowedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerAllWalletOwnersAllowedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerAllWalletOwnersAllowed represents a AllWalletOwnersAllowed event raised by the CustodianWalletManager contract.
type CustodianWalletManagerAllWalletOwnersAllowed struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterAllWalletOwnersAllowed is a free log retrieval operation binding the contract event 0x2620e972f225287dbad70b5d3c49dd5d4f3976a46bf8d8026b02cb155d8e2929.
//
// Solidity: event AllWalletOwnersAllowed()
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterAllWalletOwnersAllowed(opts *bind.FilterOpts) (*CustodianWalletManagerAllWalletOwnersAllowedIterator, error) {

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "AllWalletOwnersAllowed")
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerAllWalletOwnersAllowedIterator{contract: _CustodianWalletManager.contract, event: "AllWalletOwnersAllowed", logs: logs, sub: sub}, nil
}

// WatchAllWalletOwnersAllowed is a free log subscription operation binding the contract event 0x2620e972f225287dbad70b5d3c49dd5d4f3976a46bf8d8026b02cb155d8e2929.
//
// Solidity: event AllWalletOwnersAllowed()
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchAllWalletOwnersAllowed(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerAllWalletOwnersAllowed) (event.Subscription, error) {

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "AllWalletOwnersAllowed")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerAllWalletOwnersAllowed)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "AllWalletOwnersAllowed", log); err != nil {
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

// ParseAllWalletOwnersAllowed is a log parse operation binding the contract event 0x2620e972f225287dbad70b5d3c49dd5d4f3976a46bf8d8026b02cb155d8e2929.
//
// Solidity: event AllWalletOwnersAllowed()
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseAllWalletOwnersAllowed(log types.Log) (*CustodianWalletManagerAllWalletOwnersAllowed, error) {
	event := new(CustodianWalletManagerAllWalletOwnersAllowed)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "AllWalletOwnersAllowed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerAllWalletOwnersDisallowedIterator is returned from FilterAllWalletOwnersDisallowed and is used to iterate over the raw logs and unpacked data for AllWalletOwnersDisallowed events raised by the CustodianWalletManager contract.
type CustodianWalletManagerAllWalletOwnersDisallowedIterator struct {
	Event *CustodianWalletManagerAllWalletOwnersDisallowed // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerAllWalletOwnersDisallowedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerAllWalletOwnersDisallowed)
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
		it.Event = new(CustodianWalletManagerAllWalletOwnersDisallowed)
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
func (it *CustodianWalletManagerAllWalletOwnersDisallowedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerAllWalletOwnersDisallowedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerAllWalletOwnersDisallowed represents a AllWalletOwnersDisallowed event raised by the CustodianWalletManager contract.
type CustodianWalletManagerAllWalletOwnersDisallowed struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterAllWalletOwnersDisallowed is a free log retrieval operation binding the contract event 0x1ae2bed3b378b2dbc90233237df4875b6cff5ada26a29247ac37ee346bf3f304.
//
// Solidity: event AllWalletOwnersDisallowed()
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterAllWalletOwnersDisallowed(opts *bind.FilterOpts) (*CustodianWalletManagerAllWalletOwnersDisallowedIterator, error) {

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "AllWalletOwnersDisallowed")
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerAllWalletOwnersDisallowedIterator{contract: _CustodianWalletManager.contract, event: "AllWalletOwnersDisallowed", logs: logs, sub: sub}, nil
}

// WatchAllWalletOwnersDisallowed is a free log subscription operation binding the contract event 0x1ae2bed3b378b2dbc90233237df4875b6cff5ada26a29247ac37ee346bf3f304.
//
// Solidity: event AllWalletOwnersDisallowed()
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchAllWalletOwnersDisallowed(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerAllWalletOwnersDisallowed) (event.Subscription, error) {

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "AllWalletOwnersDisallowed")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerAllWalletOwnersDisallowed)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "AllWalletOwnersDisallowed", log); err != nil {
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

// ParseAllWalletOwnersDisallowed is a log parse operation binding the contract event 0x1ae2bed3b378b2dbc90233237df4875b6cff5ada26a29247ac37ee346bf3f304.
//
// Solidity: event AllWalletOwnersDisallowed()
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseAllWalletOwnersDisallowed(log types.Log) (*CustodianWalletManagerAllWalletOwnersDisallowed, error) {
	event := new(CustodianWalletManagerAllWalletOwnersDisallowed)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "AllWalletOwnersDisallowed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerAllowedWalletOwnersAddedIterator is returned from FilterAllowedWalletOwnersAdded and is used to iterate over the raw logs and unpacked data for AllowedWalletOwnersAdded events raised by the CustodianWalletManager contract.
type CustodianWalletManagerAllowedWalletOwnersAddedIterator struct {
	Event *CustodianWalletManagerAllowedWalletOwnersAdded // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerAllowedWalletOwnersAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerAllowedWalletOwnersAdded)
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
		it.Event = new(CustodianWalletManagerAllowedWalletOwnersAdded)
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
func (it *CustodianWalletManagerAllowedWalletOwnersAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerAllowedWalletOwnersAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerAllowedWalletOwnersAdded represents a AllowedWalletOwnersAdded event raised by the CustodianWalletManager contract.
type CustodianWalletManagerAllowedWalletOwnersAdded struct {
	Owners []common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterAllowedWalletOwnersAdded is a free log retrieval operation binding the contract event 0x4d2b9d60af3c7663dc334986752062092dd5af996d4bdba16e21ad4ae386201b.
//
// Solidity: event AllowedWalletOwnersAdded(address[] owners)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterAllowedWalletOwnersAdded(opts *bind.FilterOpts) (*CustodianWalletManagerAllowedWalletOwnersAddedIterator, error) {

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "AllowedWalletOwnersAdded")
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerAllowedWalletOwnersAddedIterator{contract: _CustodianWalletManager.contract, event: "AllowedWalletOwnersAdded", logs: logs, sub: sub}, nil
}

// WatchAllowedWalletOwnersAdded is a free log subscription operation binding the contract event 0x4d2b9d60af3c7663dc334986752062092dd5af996d4bdba16e21ad4ae386201b.
//
// Solidity: event AllowedWalletOwnersAdded(address[] owners)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchAllowedWalletOwnersAdded(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerAllowedWalletOwnersAdded) (event.Subscription, error) {

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "AllowedWalletOwnersAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerAllowedWalletOwnersAdded)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "AllowedWalletOwnersAdded", log); err != nil {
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

// ParseAllowedWalletOwnersAdded is a log parse operation binding the contract event 0x4d2b9d60af3c7663dc334986752062092dd5af996d4bdba16e21ad4ae386201b.
//
// Solidity: event AllowedWalletOwnersAdded(address[] owners)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseAllowedWalletOwnersAdded(log types.Log) (*CustodianWalletManagerAllowedWalletOwnersAdded, error) {
	event := new(CustodianWalletManagerAllowedWalletOwnersAdded)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "AllowedWalletOwnersAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerAllowedWalletOwnersRemovedIterator is returned from FilterAllowedWalletOwnersRemoved and is used to iterate over the raw logs and unpacked data for AllowedWalletOwnersRemoved events raised by the CustodianWalletManager contract.
type CustodianWalletManagerAllowedWalletOwnersRemovedIterator struct {
	Event *CustodianWalletManagerAllowedWalletOwnersRemoved // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerAllowedWalletOwnersRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerAllowedWalletOwnersRemoved)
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
		it.Event = new(CustodianWalletManagerAllowedWalletOwnersRemoved)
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
func (it *CustodianWalletManagerAllowedWalletOwnersRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerAllowedWalletOwnersRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerAllowedWalletOwnersRemoved represents a AllowedWalletOwnersRemoved event raised by the CustodianWalletManager contract.
type CustodianWalletManagerAllowedWalletOwnersRemoved struct {
	Owners []common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterAllowedWalletOwnersRemoved is a free log retrieval operation binding the contract event 0x97519fce5b40ff0d129c3f5b768e5f712444405c6b3aea6379a68bb365c42859.
//
// Solidity: event AllowedWalletOwnersRemoved(address[] owners)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterAllowedWalletOwnersRemoved(opts *bind.FilterOpts) (*CustodianWalletManagerAllowedWalletOwnersRemovedIterator, error) {

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "AllowedWalletOwnersRemoved")
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerAllowedWalletOwnersRemovedIterator{contract: _CustodianWalletManager.contract, event: "AllowedWalletOwnersRemoved", logs: logs, sub: sub}, nil
}

// WatchAllowedWalletOwnersRemoved is a free log subscription operation binding the contract event 0x97519fce5b40ff0d129c3f5b768e5f712444405c6b3aea6379a68bb365c42859.
//
// Solidity: event AllowedWalletOwnersRemoved(address[] owners)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchAllowedWalletOwnersRemoved(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerAllowedWalletOwnersRemoved) (event.Subscription, error) {

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "AllowedWalletOwnersRemoved")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerAllowedWalletOwnersRemoved)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "AllowedWalletOwnersRemoved", log); err != nil {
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

// ParseAllowedWalletOwnersRemoved is a log parse operation binding the contract event 0x97519fce5b40ff0d129c3f5b768e5f712444405c6b3aea6379a68bb365c42859.
//
// Solidity: event AllowedWalletOwnersRemoved(address[] owners)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseAllowedWalletOwnersRemoved(log types.Log) (*CustodianWalletManagerAllowedWalletOwnersRemoved, error) {
	event := new(CustodianWalletManagerAllowedWalletOwnersRemoved)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "AllowedWalletOwnersRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerDiamondCutIterator is returned from FilterDiamondCut and is used to iterate over the raw logs and unpacked data for DiamondCut events raised by the CustodianWalletManager contract.
type CustodianWalletManagerDiamondCutIterator struct {
	Event *CustodianWalletManagerDiamondCut // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerDiamondCutIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerDiamondCut)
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
		it.Event = new(CustodianWalletManagerDiamondCut)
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
func (it *CustodianWalletManagerDiamondCutIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerDiamondCutIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerDiamondCut represents a DiamondCut event raised by the CustodianWalletManager contract.
type CustodianWalletManagerDiamondCut struct {
	DiamondCut []IDiamondFacetCut
	Init       common.Address
	Calldata   []byte
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterDiamondCut is a free log retrieval operation binding the contract event 0x8faa70878671ccd212d20771b795c50af8fd3ff6cf27f4bde57e5d4de0aeb673.
//
// Solidity: event DiamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterDiamondCut(opts *bind.FilterOpts) (*CustodianWalletManagerDiamondCutIterator, error) {

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "DiamondCut")
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerDiamondCutIterator{contract: _CustodianWalletManager.contract, event: "DiamondCut", logs: logs, sub: sub}, nil
}

// WatchDiamondCut is a free log subscription operation binding the contract event 0x8faa70878671ccd212d20771b795c50af8fd3ff6cf27f4bde57e5d4de0aeb673.
//
// Solidity: event DiamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchDiamondCut(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerDiamondCut) (event.Subscription, error) {

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "DiamondCut")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerDiamondCut)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "DiamondCut", log); err != nil {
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

// ParseDiamondCut is a log parse operation binding the contract event 0x8faa70878671ccd212d20771b795c50af8fd3ff6cf27f4bde57e5d4de0aeb673.
//
// Solidity: event DiamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseDiamondCut(log types.Log) (*CustodianWalletManagerDiamondCut, error) {
	event := new(CustodianWalletManagerDiamondCut)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "DiamondCut", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerGovernanceCallTimelockedIterator is returned from FilterGovernanceCallTimelocked and is used to iterate over the raw logs and unpacked data for GovernanceCallTimelocked events raised by the CustodianWalletManager contract.
type CustodianWalletManagerGovernanceCallTimelockedIterator struct {
	Event *CustodianWalletManagerGovernanceCallTimelocked // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerGovernanceCallTimelockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerGovernanceCallTimelocked)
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
		it.Event = new(CustodianWalletManagerGovernanceCallTimelocked)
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
func (it *CustodianWalletManagerGovernanceCallTimelockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerGovernanceCallTimelockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerGovernanceCallTimelocked represents a GovernanceCallTimelocked event raised by the CustodianWalletManager contract.
type CustodianWalletManagerGovernanceCallTimelocked struct {
	EncodedCall           []byte
	EncodedCallHash       [32]byte
	AllowedAfterTimestamp *big.Int
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterGovernanceCallTimelocked is a free log retrieval operation binding the contract event 0x8c02104dfc280f713854f25297de671710c544c58de69dbde8fb66974ce1ab9e.
//
// Solidity: event GovernanceCallTimelocked(bytes encodedCall, bytes32 encodedCallHash, uint256 allowedAfterTimestamp)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterGovernanceCallTimelocked(opts *bind.FilterOpts) (*CustodianWalletManagerGovernanceCallTimelockedIterator, error) {

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "GovernanceCallTimelocked")
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerGovernanceCallTimelockedIterator{contract: _CustodianWalletManager.contract, event: "GovernanceCallTimelocked", logs: logs, sub: sub}, nil
}

// WatchGovernanceCallTimelocked is a free log subscription operation binding the contract event 0x8c02104dfc280f713854f25297de671710c544c58de69dbde8fb66974ce1ab9e.
//
// Solidity: event GovernanceCallTimelocked(bytes encodedCall, bytes32 encodedCallHash, uint256 allowedAfterTimestamp)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchGovernanceCallTimelocked(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerGovernanceCallTimelocked) (event.Subscription, error) {

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "GovernanceCallTimelocked")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerGovernanceCallTimelocked)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "GovernanceCallTimelocked", log); err != nil {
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

// ParseGovernanceCallTimelocked is a log parse operation binding the contract event 0x8c02104dfc280f713854f25297de671710c544c58de69dbde8fb66974ce1ab9e.
//
// Solidity: event GovernanceCallTimelocked(bytes encodedCall, bytes32 encodedCallHash, uint256 allowedAfterTimestamp)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseGovernanceCallTimelocked(log types.Log) (*CustodianWalletManagerGovernanceCallTimelocked, error) {
	event := new(CustodianWalletManagerGovernanceCallTimelocked)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "GovernanceCallTimelocked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerGovernanceInitialisedIterator is returned from FilterGovernanceInitialised and is used to iterate over the raw logs and unpacked data for GovernanceInitialised events raised by the CustodianWalletManager contract.
type CustodianWalletManagerGovernanceInitialisedIterator struct {
	Event *CustodianWalletManagerGovernanceInitialised // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerGovernanceInitialisedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerGovernanceInitialised)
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
		it.Event = new(CustodianWalletManagerGovernanceInitialised)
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
func (it *CustodianWalletManagerGovernanceInitialisedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerGovernanceInitialisedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerGovernanceInitialised represents a GovernanceInitialised event raised by the CustodianWalletManager contract.
type CustodianWalletManagerGovernanceInitialised struct {
	InitialGovernance common.Address
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterGovernanceInitialised is a free log retrieval operation binding the contract event 0x9789733827840833afc031fb2ef9ab6894271f77bad2085687cf4ae5c7bee4db.
//
// Solidity: event GovernanceInitialised(address initialGovernance)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterGovernanceInitialised(opts *bind.FilterOpts) (*CustodianWalletManagerGovernanceInitialisedIterator, error) {

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "GovernanceInitialised")
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerGovernanceInitialisedIterator{contract: _CustodianWalletManager.contract, event: "GovernanceInitialised", logs: logs, sub: sub}, nil
}

// WatchGovernanceInitialised is a free log subscription operation binding the contract event 0x9789733827840833afc031fb2ef9ab6894271f77bad2085687cf4ae5c7bee4db.
//
// Solidity: event GovernanceInitialised(address initialGovernance)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchGovernanceInitialised(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerGovernanceInitialised) (event.Subscription, error) {

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "GovernanceInitialised")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerGovernanceInitialised)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "GovernanceInitialised", log); err != nil {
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

// ParseGovernanceInitialised is a log parse operation binding the contract event 0x9789733827840833afc031fb2ef9ab6894271f77bad2085687cf4ae5c7bee4db.
//
// Solidity: event GovernanceInitialised(address initialGovernance)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseGovernanceInitialised(log types.Log) (*CustodianWalletManagerGovernanceInitialised, error) {
	event := new(CustodianWalletManagerGovernanceInitialised)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "GovernanceInitialised", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerGovernedProductionModeEnteredIterator is returned from FilterGovernedProductionModeEntered and is used to iterate over the raw logs and unpacked data for GovernedProductionModeEntered events raised by the CustodianWalletManager contract.
type CustodianWalletManagerGovernedProductionModeEnteredIterator struct {
	Event *CustodianWalletManagerGovernedProductionModeEntered // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerGovernedProductionModeEnteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerGovernedProductionModeEntered)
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
		it.Event = new(CustodianWalletManagerGovernedProductionModeEntered)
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
func (it *CustodianWalletManagerGovernedProductionModeEnteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerGovernedProductionModeEnteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerGovernedProductionModeEntered represents a GovernedProductionModeEntered event raised by the CustodianWalletManager contract.
type CustodianWalletManagerGovernedProductionModeEntered struct {
	GovernanceSettings common.Address
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterGovernedProductionModeEntered is a free log retrieval operation binding the contract event 0x83af113638b5422f9e977cebc0aaf0eaf2188eb9a8baae7f9d46c42b33a1560c.
//
// Solidity: event GovernedProductionModeEntered(address governanceSettings)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterGovernedProductionModeEntered(opts *bind.FilterOpts) (*CustodianWalletManagerGovernedProductionModeEnteredIterator, error) {

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "GovernedProductionModeEntered")
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerGovernedProductionModeEnteredIterator{contract: _CustodianWalletManager.contract, event: "GovernedProductionModeEntered", logs: logs, sub: sub}, nil
}

// WatchGovernedProductionModeEntered is a free log subscription operation binding the contract event 0x83af113638b5422f9e977cebc0aaf0eaf2188eb9a8baae7f9d46c42b33a1560c.
//
// Solidity: event GovernedProductionModeEntered(address governanceSettings)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchGovernedProductionModeEntered(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerGovernedProductionModeEntered) (event.Subscription, error) {

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "GovernedProductionModeEntered")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerGovernedProductionModeEntered)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "GovernedProductionModeEntered", log); err != nil {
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

// ParseGovernedProductionModeEntered is a log parse operation binding the contract event 0x83af113638b5422f9e977cebc0aaf0eaf2188eb9a8baae7f9d46c42b33a1560c.
//
// Solidity: event GovernedProductionModeEntered(address governanceSettings)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseGovernedProductionModeEntered(log types.Log) (*CustodianWalletManagerGovernedProductionModeEntered, error) {
	event := new(CustodianWalletManagerGovernedProductionModeEntered)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "GovernedProductionModeEntered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerNewOwnerProposedIterator is returned from FilterNewOwnerProposed and is used to iterate over the raw logs and unpacked data for NewOwnerProposed events raised by the CustodianWalletManager contract.
type CustodianWalletManagerNewOwnerProposedIterator struct {
	Event *CustodianWalletManagerNewOwnerProposed // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerNewOwnerProposedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerNewOwnerProposed)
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
		it.Event = new(CustodianWalletManagerNewOwnerProposed)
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
func (it *CustodianWalletManagerNewOwnerProposedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerNewOwnerProposedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerNewOwnerProposed represents a NewOwnerProposed event raised by the CustodianWalletManager contract.
type CustodianWalletManagerNewOwnerProposed struct {
	WalletId [32]byte
	NewOwner common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterNewOwnerProposed is a free log retrieval operation binding the contract event 0x90bc1e7c886602fdb10896f74fe5f65b1728518f0154de79478f10890351e725.
//
// Solidity: event NewOwnerProposed(bytes32 indexed walletId, address indexed newOwner)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterNewOwnerProposed(opts *bind.FilterOpts, walletId [][32]byte, newOwner []common.Address) (*CustodianWalletManagerNewOwnerProposedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "NewOwnerProposed", walletIdRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerNewOwnerProposedIterator{contract: _CustodianWalletManager.contract, event: "NewOwnerProposed", logs: logs, sub: sub}, nil
}

// WatchNewOwnerProposed is a free log subscription operation binding the contract event 0x90bc1e7c886602fdb10896f74fe5f65b1728518f0154de79478f10890351e725.
//
// Solidity: event NewOwnerProposed(bytes32 indexed walletId, address indexed newOwner)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchNewOwnerProposed(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerNewOwnerProposed, walletId [][32]byte, newOwner []common.Address) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "NewOwnerProposed", walletIdRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerNewOwnerProposed)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "NewOwnerProposed", log); err != nil {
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

// ParseNewOwnerProposed is a log parse operation binding the contract event 0x90bc1e7c886602fdb10896f74fe5f65b1728518f0154de79478f10890351e725.
//
// Solidity: event NewOwnerProposed(bytes32 indexed walletId, address indexed newOwner)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseNewOwnerProposed(log types.Log) (*CustodianWalletManagerNewOwnerProposed, error) {
	event := new(CustodianWalletManagerNewOwnerProposed)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "NewOwnerProposed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerOwnershipConfirmedIterator is returned from FilterOwnershipConfirmed and is used to iterate over the raw logs and unpacked data for OwnershipConfirmed events raised by the CustodianWalletManager contract.
type CustodianWalletManagerOwnershipConfirmedIterator struct {
	Event *CustodianWalletManagerOwnershipConfirmed // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerOwnershipConfirmedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerOwnershipConfirmed)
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
		it.Event = new(CustodianWalletManagerOwnershipConfirmed)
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
func (it *CustodianWalletManagerOwnershipConfirmedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerOwnershipConfirmedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerOwnershipConfirmed represents a OwnershipConfirmed event raised by the CustodianWalletManager contract.
type CustodianWalletManagerOwnershipConfirmed struct {
	WalletId [32]byte
	NewOwner common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOwnershipConfirmed is a free log retrieval operation binding the contract event 0xf80ea9c0a069a69c7b1582cd4391b2bf86e63347d60b636a1200036b502305ba.
//
// Solidity: event OwnershipConfirmed(bytes32 indexed walletId, address indexed newOwner)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterOwnershipConfirmed(opts *bind.FilterOpts, walletId [][32]byte, newOwner []common.Address) (*CustodianWalletManagerOwnershipConfirmedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "OwnershipConfirmed", walletIdRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerOwnershipConfirmedIterator{contract: _CustodianWalletManager.contract, event: "OwnershipConfirmed", logs: logs, sub: sub}, nil
}

// WatchOwnershipConfirmed is a free log subscription operation binding the contract event 0xf80ea9c0a069a69c7b1582cd4391b2bf86e63347d60b636a1200036b502305ba.
//
// Solidity: event OwnershipConfirmed(bytes32 indexed walletId, address indexed newOwner)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchOwnershipConfirmed(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerOwnershipConfirmed, walletId [][32]byte, newOwner []common.Address) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "OwnershipConfirmed", walletIdRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerOwnershipConfirmed)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "OwnershipConfirmed", log); err != nil {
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

// ParseOwnershipConfirmed is a log parse operation binding the contract event 0xf80ea9c0a069a69c7b1582cd4391b2bf86e63347d60b636a1200036b502305ba.
//
// Solidity: event OwnershipConfirmed(bytes32 indexed walletId, address indexed newOwner)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseOwnershipConfirmed(log types.Log) (*CustodianWalletManagerOwnershipConfirmed, error) {
	event := new(CustodianWalletManagerOwnershipConfirmed)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "OwnershipConfirmed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerTimelockedGovernanceCallCanceledIterator is returned from FilterTimelockedGovernanceCallCanceled and is used to iterate over the raw logs and unpacked data for TimelockedGovernanceCallCanceled events raised by the CustodianWalletManager contract.
type CustodianWalletManagerTimelockedGovernanceCallCanceledIterator struct {
	Event *CustodianWalletManagerTimelockedGovernanceCallCanceled // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerTimelockedGovernanceCallCanceledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerTimelockedGovernanceCallCanceled)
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
		it.Event = new(CustodianWalletManagerTimelockedGovernanceCallCanceled)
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
func (it *CustodianWalletManagerTimelockedGovernanceCallCanceledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerTimelockedGovernanceCallCanceledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerTimelockedGovernanceCallCanceled represents a TimelockedGovernanceCallCanceled event raised by the CustodianWalletManager contract.
type CustodianWalletManagerTimelockedGovernanceCallCanceled struct {
	EncodedCallHash [32]byte
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterTimelockedGovernanceCallCanceled is a free log retrieval operation binding the contract event 0x69b058d6225c01c1f2a25801ca5b05705fa2e9118e93d518390ba804398c87b1.
//
// Solidity: event TimelockedGovernanceCallCanceled(bytes32 encodedCallHash)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterTimelockedGovernanceCallCanceled(opts *bind.FilterOpts) (*CustodianWalletManagerTimelockedGovernanceCallCanceledIterator, error) {

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "TimelockedGovernanceCallCanceled")
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerTimelockedGovernanceCallCanceledIterator{contract: _CustodianWalletManager.contract, event: "TimelockedGovernanceCallCanceled", logs: logs, sub: sub}, nil
}

// WatchTimelockedGovernanceCallCanceled is a free log subscription operation binding the contract event 0x69b058d6225c01c1f2a25801ca5b05705fa2e9118e93d518390ba804398c87b1.
//
// Solidity: event TimelockedGovernanceCallCanceled(bytes32 encodedCallHash)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchTimelockedGovernanceCallCanceled(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerTimelockedGovernanceCallCanceled) (event.Subscription, error) {

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "TimelockedGovernanceCallCanceled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerTimelockedGovernanceCallCanceled)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "TimelockedGovernanceCallCanceled", log); err != nil {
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

// ParseTimelockedGovernanceCallCanceled is a log parse operation binding the contract event 0x69b058d6225c01c1f2a25801ca5b05705fa2e9118e93d518390ba804398c87b1.
//
// Solidity: event TimelockedGovernanceCallCanceled(bytes32 encodedCallHash)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseTimelockedGovernanceCallCanceled(log types.Log) (*CustodianWalletManagerTimelockedGovernanceCallCanceled, error) {
	event := new(CustodianWalletManagerTimelockedGovernanceCallCanceled)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "TimelockedGovernanceCallCanceled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerTimelockedGovernanceCallExecutedIterator is returned from FilterTimelockedGovernanceCallExecuted and is used to iterate over the raw logs and unpacked data for TimelockedGovernanceCallExecuted events raised by the CustodianWalletManager contract.
type CustodianWalletManagerTimelockedGovernanceCallExecutedIterator struct {
	Event *CustodianWalletManagerTimelockedGovernanceCallExecuted // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerTimelockedGovernanceCallExecutedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerTimelockedGovernanceCallExecuted)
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
		it.Event = new(CustodianWalletManagerTimelockedGovernanceCallExecuted)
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
func (it *CustodianWalletManagerTimelockedGovernanceCallExecutedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerTimelockedGovernanceCallExecutedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerTimelockedGovernanceCallExecuted represents a TimelockedGovernanceCallExecuted event raised by the CustodianWalletManager contract.
type CustodianWalletManagerTimelockedGovernanceCallExecuted struct {
	EncodedCallHash [32]byte
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterTimelockedGovernanceCallExecuted is a free log retrieval operation binding the contract event 0xec1225e5a8a8acb91e03ce648c683c74f5d152a775b9715980999441d714c44f.
//
// Solidity: event TimelockedGovernanceCallExecuted(bytes32 encodedCallHash)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterTimelockedGovernanceCallExecuted(opts *bind.FilterOpts) (*CustodianWalletManagerTimelockedGovernanceCallExecutedIterator, error) {

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "TimelockedGovernanceCallExecuted")
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerTimelockedGovernanceCallExecutedIterator{contract: _CustodianWalletManager.contract, event: "TimelockedGovernanceCallExecuted", logs: logs, sub: sub}, nil
}

// WatchTimelockedGovernanceCallExecuted is a free log subscription operation binding the contract event 0xec1225e5a8a8acb91e03ce648c683c74f5d152a775b9715980999441d714c44f.
//
// Solidity: event TimelockedGovernanceCallExecuted(bytes32 encodedCallHash)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchTimelockedGovernanceCallExecuted(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerTimelockedGovernanceCallExecuted) (event.Subscription, error) {

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "TimelockedGovernanceCallExecuted")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerTimelockedGovernanceCallExecuted)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "TimelockedGovernanceCallExecuted", log); err != nil {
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

// ParseTimelockedGovernanceCallExecuted is a log parse operation binding the contract event 0xec1225e5a8a8acb91e03ce648c683c74f5d152a775b9715980999441d714c44f.
//
// Solidity: event TimelockedGovernanceCallExecuted(bytes32 encodedCallHash)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseTimelockedGovernanceCallExecuted(log types.Log) (*CustodianWalletManagerTimelockedGovernanceCallExecuted, error) {
	event := new(CustodianWalletManagerTimelockedGovernanceCallExecuted)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "TimelockedGovernanceCallExecuted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerWalletCreatedIterator is returned from FilterWalletCreated and is used to iterate over the raw logs and unpacked data for WalletCreated events raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletCreatedIterator struct {
	Event *CustodianWalletManagerWalletCreated // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerWalletCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerWalletCreated)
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
		it.Event = new(CustodianWalletManagerWalletCreated)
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
func (it *CustodianWalletManagerWalletCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerWalletCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerWalletCreated represents a WalletCreated event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletCreated struct {
	WalletId    [32]byte
	Owner       common.Address
	KeyType     [32]byte
	SigningAlgo [32]byte
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterWalletCreated is a free log retrieval operation binding the contract event 0x9f6b7c92826c738163db7c1dea11c61209b365f8a2d516a2994cdcda1be6bfe7.
//
// Solidity: event WalletCreated(bytes32 indexed walletId, address indexed owner, bytes32 keyType, bytes32 signingAlgo)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterWalletCreated(opts *bind.FilterOpts, walletId [][32]byte, owner []common.Address) (*CustodianWalletManagerWalletCreatedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "WalletCreated", walletIdRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerWalletCreatedIterator{contract: _CustodianWalletManager.contract, event: "WalletCreated", logs: logs, sub: sub}, nil
}

// WatchWalletCreated is a free log subscription operation binding the contract event 0x9f6b7c92826c738163db7c1dea11c61209b365f8a2d516a2994cdcda1be6bfe7.
//
// Solidity: event WalletCreated(bytes32 indexed walletId, address indexed owner, bytes32 keyType, bytes32 signingAlgo)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchWalletCreated(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerWalletCreated, walletId [][32]byte, owner []common.Address) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "WalletCreated", walletIdRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerWalletCreated)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletCreated", log); err != nil {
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

// ParseWalletCreated is a log parse operation binding the contract event 0x9f6b7c92826c738163db7c1dea11c61209b365f8a2d516a2994cdcda1be6bfe7.
//
// Solidity: event WalletCreated(bytes32 indexed walletId, address indexed owner, bytes32 keyType, bytes32 signingAlgo)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseWalletCreated(log types.Log) (*CustodianWalletManagerWalletCreated, error) {
	event := new(CustodianWalletManagerWalletCreated)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerWalletEnabledIterator is returned from FilterWalletEnabled and is used to iterate over the raw logs and unpacked data for WalletEnabled events raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletEnabledIterator struct {
	Event *CustodianWalletManagerWalletEnabled // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerWalletEnabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerWalletEnabled)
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
		it.Event = new(CustodianWalletManagerWalletEnabled)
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
func (it *CustodianWalletManagerWalletEnabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerWalletEnabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerWalletEnabled represents a WalletEnabled event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletEnabled struct {
	WalletId [32]byte
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterWalletEnabled is a free log retrieval operation binding the contract event 0x9dd94a650e5c2e19300b404a2e83ff44d26999ca24996bbff99dcd70f81661bf.
//
// Solidity: event WalletEnabled(bytes32 indexed walletId)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterWalletEnabled(opts *bind.FilterOpts, walletId [][32]byte) (*CustodianWalletManagerWalletEnabledIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "WalletEnabled", walletIdRule)
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerWalletEnabledIterator{contract: _CustodianWalletManager.contract, event: "WalletEnabled", logs: logs, sub: sub}, nil
}

// WatchWalletEnabled is a free log subscription operation binding the contract event 0x9dd94a650e5c2e19300b404a2e83ff44d26999ca24996bbff99dcd70f81661bf.
//
// Solidity: event WalletEnabled(bytes32 indexed walletId)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchWalletEnabled(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerWalletEnabled, walletId [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "WalletEnabled", walletIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerWalletEnabled)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletEnabled", log); err != nil {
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

// ParseWalletEnabled is a log parse operation binding the contract event 0x9dd94a650e5c2e19300b404a2e83ff44d26999ca24996bbff99dcd70f81661bf.
//
// Solidity: event WalletEnabled(bytes32 indexed walletId)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseWalletEnabled(log types.Log) (*CustodianWalletManagerWalletEnabled, error) {
	event := new(CustodianWalletManagerWalletEnabled)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletEnabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerWalletKeyAddedIterator is returned from FilterWalletKeyAdded and is used to iterate over the raw logs and unpacked data for WalletKeyAdded events raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletKeyAddedIterator struct {
	Event *CustodianWalletManagerWalletKeyAdded // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerWalletKeyAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerWalletKeyAdded)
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
		it.Event = new(CustodianWalletManagerWalletKeyAdded)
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
func (it *CustodianWalletManagerWalletKeyAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerWalletKeyAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerWalletKeyAdded represents a WalletKeyAdded event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletKeyAdded struct {
	WalletId      [32]byte
	KeyIndex      uint64
	PublicKeyData []byte
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterWalletKeyAdded is a free log retrieval operation binding the contract event 0xe062847e63f031994a5cdcfd84956d8e5d9d3237d379a23cff848c1d408491ce.
//
// Solidity: event WalletKeyAdded(bytes32 indexed walletId, uint64 indexed keyIndex, bytes publicKeyData)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterWalletKeyAdded(opts *bind.FilterOpts, walletId [][32]byte, keyIndex []uint64) (*CustodianWalletManagerWalletKeyAddedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var keyIndexRule []interface{}
	for _, keyIndexItem := range keyIndex {
		keyIndexRule = append(keyIndexRule, keyIndexItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "WalletKeyAdded", walletIdRule, keyIndexRule)
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerWalletKeyAddedIterator{contract: _CustodianWalletManager.contract, event: "WalletKeyAdded", logs: logs, sub: sub}, nil
}

// WatchWalletKeyAdded is a free log subscription operation binding the contract event 0xe062847e63f031994a5cdcfd84956d8e5d9d3237d379a23cff848c1d408491ce.
//
// Solidity: event WalletKeyAdded(bytes32 indexed walletId, uint64 indexed keyIndex, bytes publicKeyData)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchWalletKeyAdded(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerWalletKeyAdded, walletId [][32]byte, keyIndex []uint64) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}
	var keyIndexRule []interface{}
	for _, keyIndexItem := range keyIndex {
		keyIndexRule = append(keyIndexRule, keyIndexItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "WalletKeyAdded", walletIdRule, keyIndexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerWalletKeyAdded)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletKeyAdded", log); err != nil {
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

// ParseWalletKeyAdded is a log parse operation binding the contract event 0xe062847e63f031994a5cdcfd84956d8e5d9d3237d379a23cff848c1d408491ce.
//
// Solidity: event WalletKeyAdded(bytes32 indexed walletId, uint64 indexed keyIndex, bytes publicKeyData)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseWalletKeyAdded(log types.Log) (*CustodianWalletManagerWalletKeyAdded, error) {
	event := new(CustodianWalletManagerWalletKeyAdded)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletKeyAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerWalletMultisigThresholdSetIterator is returned from FilterWalletMultisigThresholdSet and is used to iterate over the raw logs and unpacked data for WalletMultisigThresholdSet events raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletMultisigThresholdSetIterator struct {
	Event *CustodianWalletManagerWalletMultisigThresholdSet // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerWalletMultisigThresholdSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerWalletMultisigThresholdSet)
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
		it.Event = new(CustodianWalletManagerWalletMultisigThresholdSet)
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
func (it *CustodianWalletManagerWalletMultisigThresholdSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerWalletMultisigThresholdSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerWalletMultisigThresholdSet represents a WalletMultisigThresholdSet event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletMultisigThresholdSet struct {
	WalletId          [32]byte
	MultisigThreshold uint64
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterWalletMultisigThresholdSet is a free log retrieval operation binding the contract event 0x3874a09a3d4be5b9ad2530ce7aeac3a302ade2cdc68a57336f7c59bad64cad0c.
//
// Solidity: event WalletMultisigThresholdSet(bytes32 indexed walletId, uint64 multisigThreshold)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterWalletMultisigThresholdSet(opts *bind.FilterOpts, walletId [][32]byte) (*CustodianWalletManagerWalletMultisigThresholdSetIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "WalletMultisigThresholdSet", walletIdRule)
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerWalletMultisigThresholdSetIterator{contract: _CustodianWalletManager.contract, event: "WalletMultisigThresholdSet", logs: logs, sub: sub}, nil
}

// WatchWalletMultisigThresholdSet is a free log subscription operation binding the contract event 0x3874a09a3d4be5b9ad2530ce7aeac3a302ade2cdc68a57336f7c59bad64cad0c.
//
// Solidity: event WalletMultisigThresholdSet(bytes32 indexed walletId, uint64 multisigThreshold)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchWalletMultisigThresholdSet(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerWalletMultisigThresholdSet, walletId [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "WalletMultisigThresholdSet", walletIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerWalletMultisigThresholdSet)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletMultisigThresholdSet", log); err != nil {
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

// ParseWalletMultisigThresholdSet is a log parse operation binding the contract event 0x3874a09a3d4be5b9ad2530ce7aeac3a302ade2cdc68a57336f7c59bad64cad0c.
//
// Solidity: event WalletMultisigThresholdSet(bytes32 indexed walletId, uint64 multisigThreshold)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseWalletMultisigThresholdSet(log types.Log) (*CustodianWalletManagerWalletMultisigThresholdSet, error) {
	event := new(CustodianWalletManagerWalletMultisigThresholdSet)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletMultisigThresholdSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerWalletPausersAddedIterator is returned from FilterWalletPausersAdded and is used to iterate over the raw logs and unpacked data for WalletPausersAdded events raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletPausersAddedIterator struct {
	Event *CustodianWalletManagerWalletPausersAdded // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerWalletPausersAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerWalletPausersAdded)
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
		it.Event = new(CustodianWalletManagerWalletPausersAdded)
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
func (it *CustodianWalletManagerWalletPausersAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerWalletPausersAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerWalletPausersAdded represents a WalletPausersAdded event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletPausersAdded struct {
	WalletId  [32]byte
	Addresses []common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterWalletPausersAdded is a free log retrieval operation binding the contract event 0x45029410deeea50b939112b8598a0f88a586b37ab7c4373a5dc8f5aff007fb08.
//
// Solidity: event WalletPausersAdded(bytes32 indexed walletId, address[] addresses)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterWalletPausersAdded(opts *bind.FilterOpts, walletId [][32]byte) (*CustodianWalletManagerWalletPausersAddedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "WalletPausersAdded", walletIdRule)
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerWalletPausersAddedIterator{contract: _CustodianWalletManager.contract, event: "WalletPausersAdded", logs: logs, sub: sub}, nil
}

// WatchWalletPausersAdded is a free log subscription operation binding the contract event 0x45029410deeea50b939112b8598a0f88a586b37ab7c4373a5dc8f5aff007fb08.
//
// Solidity: event WalletPausersAdded(bytes32 indexed walletId, address[] addresses)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchWalletPausersAdded(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerWalletPausersAdded, walletId [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "WalletPausersAdded", walletIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerWalletPausersAdded)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletPausersAdded", log); err != nil {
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

// ParseWalletPausersAdded is a log parse operation binding the contract event 0x45029410deeea50b939112b8598a0f88a586b37ab7c4373a5dc8f5aff007fb08.
//
// Solidity: event WalletPausersAdded(bytes32 indexed walletId, address[] addresses)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseWalletPausersAdded(log types.Log) (*CustodianWalletManagerWalletPausersAdded, error) {
	event := new(CustodianWalletManagerWalletPausersAdded)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletPausersAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerWalletPausersRemovedIterator is returned from FilterWalletPausersRemoved and is used to iterate over the raw logs and unpacked data for WalletPausersRemoved events raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletPausersRemovedIterator struct {
	Event *CustodianWalletManagerWalletPausersRemoved // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerWalletPausersRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerWalletPausersRemoved)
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
		it.Event = new(CustodianWalletManagerWalletPausersRemoved)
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
func (it *CustodianWalletManagerWalletPausersRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerWalletPausersRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerWalletPausersRemoved represents a WalletPausersRemoved event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletPausersRemoved struct {
	WalletId  [32]byte
	Addresses []common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterWalletPausersRemoved is a free log retrieval operation binding the contract event 0x3123fefb63af56117347e05f1c204180a427cf367ab4078b84d2cab53b0faf91.
//
// Solidity: event WalletPausersRemoved(bytes32 indexed walletId, address[] addresses)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterWalletPausersRemoved(opts *bind.FilterOpts, walletId [][32]byte) (*CustodianWalletManagerWalletPausersRemovedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "WalletPausersRemoved", walletIdRule)
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerWalletPausersRemovedIterator{contract: _CustodianWalletManager.contract, event: "WalletPausersRemoved", logs: logs, sub: sub}, nil
}

// WatchWalletPausersRemoved is a free log subscription operation binding the contract event 0x3123fefb63af56117347e05f1c204180a427cf367ab4078b84d2cab53b0faf91.
//
// Solidity: event WalletPausersRemoved(bytes32 indexed walletId, address[] addresses)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchWalletPausersRemoved(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerWalletPausersRemoved, walletId [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "WalletPausersRemoved", walletIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerWalletPausersRemoved)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletPausersRemoved", log); err != nil {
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

// ParseWalletPausersRemoved is a log parse operation binding the contract event 0x3123fefb63af56117347e05f1c204180a427cf367ab4078b84d2cab53b0faf91.
//
// Solidity: event WalletPausersRemoved(bytes32 indexed walletId, address[] addresses)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseWalletPausersRemoved(log types.Log) (*CustodianWalletManagerWalletPausersRemoved, error) {
	event := new(CustodianWalletManagerWalletPausersRemoved)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletPausersRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerWalletUnpausersAddedIterator is returned from FilterWalletUnpausersAdded and is used to iterate over the raw logs and unpacked data for WalletUnpausersAdded events raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletUnpausersAddedIterator struct {
	Event *CustodianWalletManagerWalletUnpausersAdded // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerWalletUnpausersAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerWalletUnpausersAdded)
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
		it.Event = new(CustodianWalletManagerWalletUnpausersAdded)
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
func (it *CustodianWalletManagerWalletUnpausersAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerWalletUnpausersAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerWalletUnpausersAdded represents a WalletUnpausersAdded event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletUnpausersAdded struct {
	WalletId  [32]byte
	Addresses []common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterWalletUnpausersAdded is a free log retrieval operation binding the contract event 0x610f0cc37e4476fac0f1df1b5e137ad82fe5d9f557c916c31f7aa6c86f678f93.
//
// Solidity: event WalletUnpausersAdded(bytes32 indexed walletId, address[] addresses)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterWalletUnpausersAdded(opts *bind.FilterOpts, walletId [][32]byte) (*CustodianWalletManagerWalletUnpausersAddedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "WalletUnpausersAdded", walletIdRule)
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerWalletUnpausersAddedIterator{contract: _CustodianWalletManager.contract, event: "WalletUnpausersAdded", logs: logs, sub: sub}, nil
}

// WatchWalletUnpausersAdded is a free log subscription operation binding the contract event 0x610f0cc37e4476fac0f1df1b5e137ad82fe5d9f557c916c31f7aa6c86f678f93.
//
// Solidity: event WalletUnpausersAdded(bytes32 indexed walletId, address[] addresses)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchWalletUnpausersAdded(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerWalletUnpausersAdded, walletId [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "WalletUnpausersAdded", walletIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerWalletUnpausersAdded)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletUnpausersAdded", log); err != nil {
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

// ParseWalletUnpausersAdded is a log parse operation binding the contract event 0x610f0cc37e4476fac0f1df1b5e137ad82fe5d9f557c916c31f7aa6c86f678f93.
//
// Solidity: event WalletUnpausersAdded(bytes32 indexed walletId, address[] addresses)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseWalletUnpausersAdded(log types.Log) (*CustodianWalletManagerWalletUnpausersAdded, error) {
	event := new(CustodianWalletManagerWalletUnpausersAdded)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletUnpausersAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerWalletUnpausersRemovedIterator is returned from FilterWalletUnpausersRemoved and is used to iterate over the raw logs and unpacked data for WalletUnpausersRemoved events raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletUnpausersRemovedIterator struct {
	Event *CustodianWalletManagerWalletUnpausersRemoved // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerWalletUnpausersRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerWalletUnpausersRemoved)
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
		it.Event = new(CustodianWalletManagerWalletUnpausersRemoved)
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
func (it *CustodianWalletManagerWalletUnpausersRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerWalletUnpausersRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerWalletUnpausersRemoved represents a WalletUnpausersRemoved event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletUnpausersRemoved struct {
	WalletId  [32]byte
	Addresses []common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterWalletUnpausersRemoved is a free log retrieval operation binding the contract event 0x2a3387ad72d4d2046880cebc01a15c174d565f8e936b204ee7394144cca53335.
//
// Solidity: event WalletUnpausersRemoved(bytes32 indexed walletId, address[] addresses)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterWalletUnpausersRemoved(opts *bind.FilterOpts, walletId [][32]byte) (*CustodianWalletManagerWalletUnpausersRemovedIterator, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "WalletUnpausersRemoved", walletIdRule)
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerWalletUnpausersRemovedIterator{contract: _CustodianWalletManager.contract, event: "WalletUnpausersRemoved", logs: logs, sub: sub}, nil
}

// WatchWalletUnpausersRemoved is a free log subscription operation binding the contract event 0x2a3387ad72d4d2046880cebc01a15c174d565f8e936b204ee7394144cca53335.
//
// Solidity: event WalletUnpausersRemoved(bytes32 indexed walletId, address[] addresses)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchWalletUnpausersRemoved(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerWalletUnpausersRemoved, walletId [][32]byte) (event.Subscription, error) {

	var walletIdRule []interface{}
	for _, walletIdItem := range walletId {
		walletIdRule = append(walletIdRule, walletIdItem)
	}

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "WalletUnpausersRemoved", walletIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerWalletUnpausersRemoved)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletUnpausersRemoved", log); err != nil {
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

// ParseWalletUnpausersRemoved is a log parse operation binding the contract event 0x2a3387ad72d4d2046880cebc01a15c174d565f8e936b204ee7394144cca53335.
//
// Solidity: event WalletUnpausersRemoved(bytes32 indexed walletId, address[] addresses)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseWalletUnpausersRemoved(log types.Log) (*CustodianWalletManagerWalletUnpausersRemoved, error) {
	event := new(CustodianWalletManagerWalletUnpausersRemoved)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletUnpausersRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerWalletsPausedIterator is returned from FilterWalletsPaused and is used to iterate over the raw logs and unpacked data for WalletsPaused events raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletsPausedIterator struct {
	Event *CustodianWalletManagerWalletsPaused // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerWalletsPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerWalletsPaused)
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
		it.Event = new(CustodianWalletManagerWalletsPaused)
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
func (it *CustodianWalletManagerWalletsPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerWalletsPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerWalletsPaused represents a WalletsPaused event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletsPaused struct {
	WalletIds [][32]byte
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterWalletsPaused is a free log retrieval operation binding the contract event 0xaf4f5cfb5a824adbe87460f7723d07293dca679879f5c889759c64bd521cfc23.
//
// Solidity: event WalletsPaused(bytes32[] walletIds)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterWalletsPaused(opts *bind.FilterOpts) (*CustodianWalletManagerWalletsPausedIterator, error) {

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "WalletsPaused")
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerWalletsPausedIterator{contract: _CustodianWalletManager.contract, event: "WalletsPaused", logs: logs, sub: sub}, nil
}

// WatchWalletsPaused is a free log subscription operation binding the contract event 0xaf4f5cfb5a824adbe87460f7723d07293dca679879f5c889759c64bd521cfc23.
//
// Solidity: event WalletsPaused(bytes32[] walletIds)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchWalletsPaused(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerWalletsPaused) (event.Subscription, error) {

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "WalletsPaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerWalletsPaused)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletsPaused", log); err != nil {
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

// ParseWalletsPaused is a log parse operation binding the contract event 0xaf4f5cfb5a824adbe87460f7723d07293dca679879f5c889759c64bd521cfc23.
//
// Solidity: event WalletsPaused(bytes32[] walletIds)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseWalletsPaused(log types.Log) (*CustodianWalletManagerWalletsPaused, error) {
	event := new(CustodianWalletManagerWalletsPaused)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletsPaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CustodianWalletManagerWalletsUnpausedIterator is returned from FilterWalletsUnpaused and is used to iterate over the raw logs and unpacked data for WalletsUnpaused events raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletsUnpausedIterator struct {
	Event *CustodianWalletManagerWalletsUnpaused // Event containing the contract specifics and raw log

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
func (it *CustodianWalletManagerWalletsUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CustodianWalletManagerWalletsUnpaused)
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
		it.Event = new(CustodianWalletManagerWalletsUnpaused)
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
func (it *CustodianWalletManagerWalletsUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CustodianWalletManagerWalletsUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CustodianWalletManagerWalletsUnpaused represents a WalletsUnpaused event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletsUnpaused struct {
	WalletIds [][32]byte
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterWalletsUnpaused is a free log retrieval operation binding the contract event 0x276b89df3d722ab36196a1fda86f4e297a0be12e60543b9f4aaabfdc0f32fc89.
//
// Solidity: event WalletsUnpaused(bytes32[] walletIds)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) FilterWalletsUnpaused(opts *bind.FilterOpts) (*CustodianWalletManagerWalletsUnpausedIterator, error) {

	logs, sub, err := _CustodianWalletManager.contract.FilterLogs(opts, "WalletsUnpaused")
	if err != nil {
		return nil, err
	}
	return &CustodianWalletManagerWalletsUnpausedIterator{contract: _CustodianWalletManager.contract, event: "WalletsUnpaused", logs: logs, sub: sub}, nil
}

// WatchWalletsUnpaused is a free log subscription operation binding the contract event 0x276b89df3d722ab36196a1fda86f4e297a0be12e60543b9f4aaabfdc0f32fc89.
//
// Solidity: event WalletsUnpaused(bytes32[] walletIds)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) WatchWalletsUnpaused(opts *bind.WatchOpts, sink chan<- *CustodianWalletManagerWalletsUnpaused) (event.Subscription, error) {

	logs, sub, err := _CustodianWalletManager.contract.WatchLogs(opts, "WalletsUnpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CustodianWalletManagerWalletsUnpaused)
				if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletsUnpaused", log); err != nil {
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

// ParseWalletsUnpaused is a log parse operation binding the contract event 0x276b89df3d722ab36196a1fda86f4e297a0be12e60543b9f4aaabfdc0f32fc89.
//
// Solidity: event WalletsUnpaused(bytes32[] walletIds)
func (_CustodianWalletManager *CustodianWalletManagerFilterer) ParseWalletsUnpaused(log types.Log) (*CustodianWalletManagerWalletsUnpaused, error) {
	event := new(CustodianWalletManagerWalletsUnpaused)
	if err := _CustodianWalletManager.contract.UnpackLog(event, "WalletsUnpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
