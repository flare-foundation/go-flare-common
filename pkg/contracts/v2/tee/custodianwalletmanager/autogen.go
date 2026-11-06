// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package custodianwalletmanager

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
var CustodianWalletManagerMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"AllWalletOwnersNotAllowedOnMainnet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AlreadyInProductionMode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DuplicatedPublicKey\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExtendedKeyRequired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"GovernedAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"GovernedAlreadyInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPublicKey\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPublicKeyData\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidThreshold\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidWalletStatus\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"keyType\",\"type\":\"bytes32\"}],\"name\":\"KeyTypeEncodingNotSupported\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"keyType\",\"type\":\"bytes32\"}],\"name\":\"KeyTypeNetworkMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoAddresses\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoWalletIds\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotOwnerOrPauser\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotOwnerOrUnpauser\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyExecutor\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyGovernance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyProposedOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OwnerNotAllowed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PublicKeysEmpty\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SigningAlgoNotSupported\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"signingAlgo\",\"type\":\"bytes32\"}],\"name\":\"SigningAlgoNotVerifiableOnChain\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TimelockCallNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TimelockNotAllowedYet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TimelockValueNotAllowed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WalletLevelKeyRequired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WalletNotFound\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"AllWalletOwnersAllowed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"AllWalletOwnersDisallowed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"owners\",\"type\":\"address[]\"}],\"name\":\"AllowedWalletOwnersAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"owners\",\"type\":\"address[]\"}],\"name\":\"AllowedWalletOwnersRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"facetAddress\",\"type\":\"address\"},{\"internalType\":\"enumIDiamond.FacetCutAction\",\"name\":\"action\",\"type\":\"uint8\"},{\"internalType\":\"bytes4[]\",\"name\":\"functionSelectors\",\"type\":\"bytes4[]\"}],\"indexed\":false,\"internalType\":\"structIDiamond.FacetCut[]\",\"name\":\"_diamondCut\",\"type\":\"tuple[]\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_init\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"_calldata\",\"type\":\"bytes\"}],\"name\":\"DiamondCut\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"encodedCall\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"encodedCallHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"allowedAfterTimestamp\",\"type\":\"uint256\"}],\"name\":\"GovernanceCallTimelocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"initialGovernance\",\"type\":\"address\"}],\"name\":\"GovernanceInitialised\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"governanceSettings\",\"type\":\"address\"}],\"name\":\"GovernedProductionModeEntered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"NewOwnerProposed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipConfirmed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"encodedCallHash\",\"type\":\"bytes32\"}],\"name\":\"TimelockedGovernanceCallCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"encodedCallHash\",\"type\":\"bytes32\"}],\"name\":\"TimelockedGovernanceCallExecuted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"keyType\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"signingAlgo\",\"type\":\"bytes32\"}],\"name\":\"WalletCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"}],\"name\":\"WalletEnabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"keyIndex\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"publicKeyData\",\"type\":\"bytes\"}],\"name\":\"WalletKeyAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"multisigThreshold\",\"type\":\"uint64\"}],\"name\":\"WalletMultisigThresholdSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"addresses\",\"type\":\"address[]\"}],\"name\":\"WalletPausersAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"addresses\",\"type\":\"address[]\"}],\"name\":\"WalletPausersRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"addresses\",\"type\":\"address[]\"}],\"name\":\"WalletUnpausersAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"walletId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"addresses\",\"type\":\"address[]\"}],\"name\":\"WalletUnpausersRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32[]\",\"name\":\"walletIds\",\"type\":\"bytes32[]\"}],\"name\":\"WalletsPaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32[]\",\"name\":\"walletIds\",\"type\":\"bytes32[]\"}],\"name\":\"WalletsUnpaused\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_owners\",\"type\":\"address[]\"}],\"name\":\"addAllowedWalletOwners\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes[]\",\"name\":\"_publicKeysData\",\"type\":\"bytes[]\"}],\"name\":\"addKeys\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"_addresses\",\"type\":\"address[]\"}],\"name\":\"addWalletPausers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"_addresses\",\"type\":\"address[]\"}],\"name\":\"addWalletUnpausers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allWalletOwnersAllowed\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_allAllowed\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allowAllWalletOwners\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_encodedCall\",\"type\":\"bytes\"}],\"name\":\"cancelGovernanceCall\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"confirmOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_keyType\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"_signingAlgo\",\"type\":\"bytes32\"}],\"name\":\"createWallet\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"facetAddress\",\"type\":\"address\"},{\"internalType\":\"enumIDiamond.FacetCutAction\",\"name\":\"action\",\"type\":\"uint8\"},{\"internalType\":\"bytes4[]\",\"name\":\"functionSelectors\",\"type\":\"bytes4[]\"}],\"internalType\":\"structIDiamond.FacetCut[]\",\"name\":\"_diamondCut\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"_init\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_calldata\",\"type\":\"bytes\"}],\"name\":\"diamondCut\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"disallowAllWalletOwners\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"enableWallet\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_encodedCall\",\"type\":\"bytes\"}],\"name\":\"executeGovernanceCall\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"_functionSelector\",\"type\":\"bytes4\"}],\"name\":\"facetAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"facetAddress_\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"facetAddresses\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"facetAddresses_\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_facet\",\"type\":\"address\"}],\"name\":\"facetFunctionSelectors\",\"outputs\":[{\"internalType\":\"bytes4[]\",\"name\":\"facetFunctionSelectors_\",\"type\":\"bytes4[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"facets\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"facetAddress\",\"type\":\"address\"},{\"internalType\":\"bytes4[]\",\"name\":\"functionSelectors\",\"type\":\"bytes4[]\"}],\"internalType\":\"structIDiamondLoupe.Facet[]\",\"name\":\"facets_\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"flareTeeManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"_flareTeeManager\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAddressUpdater\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAllowedWalletOwners\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"_allowedOwners\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNetwork\",\"outputs\":[{\"internalType\":\"enumIExternalNetwork.Network\",\"name\":\"_network\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWallet\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"keyType\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"signingAlgo\",\"type\":\"bytes32\"},{\"internalType\":\"enumIWalletManager.WalletStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"uint64\",\"name\":\"multisigThreshold\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"keyCount\",\"type\":\"uint64\"}],\"internalType\":\"structICustodianWallets.Wallet\",\"name\":\"_wallet\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletKeyType\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"_keyType\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletPausers\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"_pausers\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletPublicKeys\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"_threshold\",\"type\":\"uint64\"},{\"internalType\":\"bytes[]\",\"name\":\"_publicKeys\",\"type\":\"bytes[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletSigningAlgo\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"_signingAlgo\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletStatus\",\"outputs\":[{\"internalType\":\"enumIWalletManager.WalletStatus\",\"name\":\"_status\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"}],\"name\":\"getWalletUnpausers\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"_unpausers\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"governance\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"governanceSettings\",\"outputs\":[{\"internalType\":\"contractIGovernanceSettings\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"name\":\"isAllowedWalletOwner\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_isAllowed\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"isExecutor\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"isWalletPauser\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_isPauser\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"isWalletUnpauser\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"_isUnpauser\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_walletIds\",\"type\":\"bytes32[]\"}],\"name\":\"pauseWallets\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"productionMode\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_newOwner\",\"type\":\"address\"}],\"name\":\"proposeNewOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_owners\",\"type\":\"address[]\"}],\"name\":\"removeAllowedWalletOwners\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"_addresses\",\"type\":\"address[]\"}],\"name\":\"removeWalletPausers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"_addresses\",\"type\":\"address[]\"}],\"name\":\"removeWalletUnpausers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_walletId\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"_multisigThreshold\",\"type\":\"uint64\"}],\"name\":\"setMultisigThreshold\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"switchToProductionMode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_walletIds\",\"type\":\"bytes32[]\"}],\"name\":\"unpauseWallets\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_contractNameHashes\",\"type\":\"bytes32[]\"},{\"internalType\":\"address[]\",\"name\":\"_contractAddresses\",\"type\":\"address[]\"}],\"name\":\"updateContractAddresses\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "CustodianWalletManager",
}

// CustodianWalletManager is an auto generated Go binding around an Ethereum contract.
type CustodianWalletManager struct {
	abi abi.ABI
}

// NewCustodianWalletManager creates a new instance of CustodianWalletManager.
func NewCustodianWalletManager() *CustodianWalletManager {
	parsed, err := CustodianWalletManagerMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &CustodianWalletManager{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *CustodianWalletManager) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackAddAllowedWalletOwners is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8fec7a5c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function addAllowedWalletOwners(address[] _owners) returns()
func (custodianWalletManager *CustodianWalletManager) PackAddAllowedWalletOwners(owners []common.Address) []byte {
	enc, err := custodianWalletManager.abi.Pack("addAllowedWalletOwners", owners)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAddAllowedWalletOwners is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8fec7a5c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function addAllowedWalletOwners(address[] _owners) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackAddAllowedWalletOwners(owners []common.Address) ([]byte, error) {
	return custodianWalletManager.abi.Pack("addAllowedWalletOwners", owners)
}

// PackAddKeys is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdb665b07.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function addKeys(bytes32 _walletId, bytes[] _publicKeysData) returns()
func (custodianWalletManager *CustodianWalletManager) PackAddKeys(walletId [32]byte, publicKeysData [][]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("addKeys", walletId, publicKeysData)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAddKeys is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdb665b07.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function addKeys(bytes32 _walletId, bytes[] _publicKeysData) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackAddKeys(walletId [32]byte, publicKeysData [][]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("addKeys", walletId, publicKeysData)
}

// PackAddWalletPausers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xae08914f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function addWalletPausers(bytes32 _walletId, address[] _addresses) returns()
func (custodianWalletManager *CustodianWalletManager) PackAddWalletPausers(walletId [32]byte, addresses []common.Address) []byte {
	enc, err := custodianWalletManager.abi.Pack("addWalletPausers", walletId, addresses)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAddWalletPausers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xae08914f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function addWalletPausers(bytes32 _walletId, address[] _addresses) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackAddWalletPausers(walletId [32]byte, addresses []common.Address) ([]byte, error) {
	return custodianWalletManager.abi.Pack("addWalletPausers", walletId, addresses)
}

// PackAddWalletUnpausers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0d56b93e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function addWalletUnpausers(bytes32 _walletId, address[] _addresses) returns()
func (custodianWalletManager *CustodianWalletManager) PackAddWalletUnpausers(walletId [32]byte, addresses []common.Address) []byte {
	enc, err := custodianWalletManager.abi.Pack("addWalletUnpausers", walletId, addresses)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAddWalletUnpausers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0d56b93e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function addWalletUnpausers(bytes32 _walletId, address[] _addresses) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackAddWalletUnpausers(walletId [32]byte, addresses []common.Address) ([]byte, error) {
	return custodianWalletManager.abi.Pack("addWalletUnpausers", walletId, addresses)
}

// PackAllWalletOwnersAllowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x94247332.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function allWalletOwnersAllowed() view returns(bool _allAllowed)
func (custodianWalletManager *CustodianWalletManager) PackAllWalletOwnersAllowed() []byte {
	enc, err := custodianWalletManager.abi.Pack("allWalletOwnersAllowed")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAllWalletOwnersAllowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x94247332.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function allWalletOwnersAllowed() view returns(bool _allAllowed)
func (custodianWalletManager *CustodianWalletManager) TryPackAllWalletOwnersAllowed() ([]byte, error) {
	return custodianWalletManager.abi.Pack("allWalletOwnersAllowed")
}

// UnpackAllWalletOwnersAllowed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x94247332.
//
// Solidity: function allWalletOwnersAllowed() view returns(bool _allAllowed)
func (custodianWalletManager *CustodianWalletManager) UnpackAllWalletOwnersAllowed(data []byte) (bool, error) {
	out, err := custodianWalletManager.abi.Unpack("allWalletOwnersAllowed", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackAllowAllWalletOwners is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb769bff1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function allowAllWalletOwners() returns()
func (custodianWalletManager *CustodianWalletManager) PackAllowAllWalletOwners() []byte {
	enc, err := custodianWalletManager.abi.Pack("allowAllWalletOwners")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAllowAllWalletOwners is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb769bff1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function allowAllWalletOwners() returns()
func (custodianWalletManager *CustodianWalletManager) TryPackAllowAllWalletOwners() ([]byte, error) {
	return custodianWalletManager.abi.Pack("allowAllWalletOwners")
}

// PackCancelGovernanceCall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x16fc2f6d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function cancelGovernanceCall(bytes _encodedCall) returns()
func (custodianWalletManager *CustodianWalletManager) PackCancelGovernanceCall(encodedCall []byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("cancelGovernanceCall", encodedCall)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCancelGovernanceCall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x16fc2f6d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function cancelGovernanceCall(bytes _encodedCall) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackCancelGovernanceCall(encodedCall []byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("cancelGovernanceCall", encodedCall)
}

// PackConfirmOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7ff0e872.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function confirmOwnership(bytes32 _walletId) returns()
func (custodianWalletManager *CustodianWalletManager) PackConfirmOwnership(walletId [32]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("confirmOwnership", walletId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackConfirmOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7ff0e872.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function confirmOwnership(bytes32 _walletId) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackConfirmOwnership(walletId [32]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("confirmOwnership", walletId)
}

// PackCreateWallet is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x341e755e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function createWallet(bytes32 _keyType, bytes32 _signingAlgo) returns(bytes32 _walletId)
func (custodianWalletManager *CustodianWalletManager) PackCreateWallet(keyType [32]byte, signingAlgo [32]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("createWallet", keyType, signingAlgo)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCreateWallet is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x341e755e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function createWallet(bytes32 _keyType, bytes32 _signingAlgo) returns(bytes32 _walletId)
func (custodianWalletManager *CustodianWalletManager) TryPackCreateWallet(keyType [32]byte, signingAlgo [32]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("createWallet", keyType, signingAlgo)
}

// UnpackCreateWallet is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x341e755e.
//
// Solidity: function createWallet(bytes32 _keyType, bytes32 _signingAlgo) returns(bytes32 _walletId)
func (custodianWalletManager *CustodianWalletManager) UnpackCreateWallet(data []byte) ([32]byte, error) {
	out, err := custodianWalletManager.abi.Unpack("createWallet", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackDiamondCut is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1f931c1c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function diamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata) returns()
func (custodianWalletManager *CustodianWalletManager) PackDiamondCut(diamondCut []IDiamondFacetCut, init common.Address, calldata []byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("diamondCut", diamondCut, init, calldata)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDiamondCut is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1f931c1c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function diamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackDiamondCut(diamondCut []IDiamondFacetCut, init common.Address, calldata []byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("diamondCut", diamondCut, init, calldata)
}

// PackDisallowAllWalletOwners is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5466377d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function disallowAllWalletOwners() returns()
func (custodianWalletManager *CustodianWalletManager) PackDisallowAllWalletOwners() []byte {
	enc, err := custodianWalletManager.abi.Pack("disallowAllWalletOwners")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDisallowAllWalletOwners is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5466377d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function disallowAllWalletOwners() returns()
func (custodianWalletManager *CustodianWalletManager) TryPackDisallowAllWalletOwners() ([]byte, error) {
	return custodianWalletManager.abi.Pack("disallowAllWalletOwners")
}

// PackEnableWallet is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x676f358c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function enableWallet(bytes32 _walletId) returns()
func (custodianWalletManager *CustodianWalletManager) PackEnableWallet(walletId [32]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("enableWallet", walletId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEnableWallet is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x676f358c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function enableWallet(bytes32 _walletId) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackEnableWallet(walletId [32]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("enableWallet", walletId)
}

// PackExecuteGovernanceCall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x20c5f99d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function executeGovernanceCall(bytes _encodedCall) payable returns()
func (custodianWalletManager *CustodianWalletManager) PackExecuteGovernanceCall(encodedCall []byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("executeGovernanceCall", encodedCall)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExecuteGovernanceCall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x20c5f99d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function executeGovernanceCall(bytes _encodedCall) payable returns()
func (custodianWalletManager *CustodianWalletManager) TryPackExecuteGovernanceCall(encodedCall []byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("executeGovernanceCall", encodedCall)
}

// PackFacetAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcdffacc6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function facetAddress(bytes4 _functionSelector) view returns(address facetAddress_)
func (custodianWalletManager *CustodianWalletManager) PackFacetAddress(functionSelector [4]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("facetAddress", functionSelector)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFacetAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcdffacc6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function facetAddress(bytes4 _functionSelector) view returns(address facetAddress_)
func (custodianWalletManager *CustodianWalletManager) TryPackFacetAddress(functionSelector [4]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("facetAddress", functionSelector)
}

// UnpackFacetAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xcdffacc6.
//
// Solidity: function facetAddress(bytes4 _functionSelector) view returns(address facetAddress_)
func (custodianWalletManager *CustodianWalletManager) UnpackFacetAddress(data []byte) (common.Address, error) {
	out, err := custodianWalletManager.abi.Unpack("facetAddress", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackFacetAddresses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x52ef6b2c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function facetAddresses() view returns(address[] facetAddresses_)
func (custodianWalletManager *CustodianWalletManager) PackFacetAddresses() []byte {
	enc, err := custodianWalletManager.abi.Pack("facetAddresses")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFacetAddresses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x52ef6b2c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function facetAddresses() view returns(address[] facetAddresses_)
func (custodianWalletManager *CustodianWalletManager) TryPackFacetAddresses() ([]byte, error) {
	return custodianWalletManager.abi.Pack("facetAddresses")
}

// UnpackFacetAddresses is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x52ef6b2c.
//
// Solidity: function facetAddresses() view returns(address[] facetAddresses_)
func (custodianWalletManager *CustodianWalletManager) UnpackFacetAddresses(data []byte) ([]common.Address, error) {
	out, err := custodianWalletManager.abi.Unpack("facetAddresses", data)
	if err != nil {
		return *new([]common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	return out0, nil
}

// PackFacetFunctionSelectors is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xadfca15e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function facetFunctionSelectors(address _facet) view returns(bytes4[] facetFunctionSelectors_)
func (custodianWalletManager *CustodianWalletManager) PackFacetFunctionSelectors(facet common.Address) []byte {
	enc, err := custodianWalletManager.abi.Pack("facetFunctionSelectors", facet)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFacetFunctionSelectors is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xadfca15e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function facetFunctionSelectors(address _facet) view returns(bytes4[] facetFunctionSelectors_)
func (custodianWalletManager *CustodianWalletManager) TryPackFacetFunctionSelectors(facet common.Address) ([]byte, error) {
	return custodianWalletManager.abi.Pack("facetFunctionSelectors", facet)
}

// UnpackFacetFunctionSelectors is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xadfca15e.
//
// Solidity: function facetFunctionSelectors(address _facet) view returns(bytes4[] facetFunctionSelectors_)
func (custodianWalletManager *CustodianWalletManager) UnpackFacetFunctionSelectors(data []byte) ([][4]byte, error) {
	out, err := custodianWalletManager.abi.Unpack("facetFunctionSelectors", data)
	if err != nil {
		return *new([][4]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([][4]byte)).(*[][4]byte)
	return out0, nil
}

// PackFacets is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7a0ed627.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function facets() view returns((address,bytes4[])[] facets_)
func (custodianWalletManager *CustodianWalletManager) PackFacets() []byte {
	enc, err := custodianWalletManager.abi.Pack("facets")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFacets is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7a0ed627.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function facets() view returns((address,bytes4[])[] facets_)
func (custodianWalletManager *CustodianWalletManager) TryPackFacets() ([]byte, error) {
	return custodianWalletManager.abi.Pack("facets")
}

// UnpackFacets is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7a0ed627.
//
// Solidity: function facets() view returns((address,bytes4[])[] facets_)
func (custodianWalletManager *CustodianWalletManager) UnpackFacets(data []byte) ([]IDiamondLoupeFacet, error) {
	out, err := custodianWalletManager.abi.Unpack("facets", data)
	if err != nil {
		return *new([]IDiamondLoupeFacet), err
	}
	out0 := *abi.ConvertType(out[0], new([]IDiamondLoupeFacet)).(*[]IDiamondLoupeFacet)
	return out0, nil
}

// PackFlareTeeManager is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x453f7ab4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function flareTeeManager() view returns(address _flareTeeManager)
func (custodianWalletManager *CustodianWalletManager) PackFlareTeeManager() []byte {
	enc, err := custodianWalletManager.abi.Pack("flareTeeManager")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFlareTeeManager is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x453f7ab4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function flareTeeManager() view returns(address _flareTeeManager)
func (custodianWalletManager *CustodianWalletManager) TryPackFlareTeeManager() ([]byte, error) {
	return custodianWalletManager.abi.Pack("flareTeeManager")
}

// UnpackFlareTeeManager is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x453f7ab4.
//
// Solidity: function flareTeeManager() view returns(address _flareTeeManager)
func (custodianWalletManager *CustodianWalletManager) UnpackFlareTeeManager(data []byte) (common.Address, error) {
	out, err := custodianWalletManager.abi.Unpack("flareTeeManager", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetAddressUpdater is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5267a15d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getAddressUpdater() view returns(address)
func (custodianWalletManager *CustodianWalletManager) PackGetAddressUpdater() []byte {
	enc, err := custodianWalletManager.abi.Pack("getAddressUpdater")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetAddressUpdater is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5267a15d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getAddressUpdater() view returns(address)
func (custodianWalletManager *CustodianWalletManager) TryPackGetAddressUpdater() ([]byte, error) {
	return custodianWalletManager.abi.Pack("getAddressUpdater")
}

// UnpackGetAddressUpdater is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5267a15d.
//
// Solidity: function getAddressUpdater() view returns(address)
func (custodianWalletManager *CustodianWalletManager) UnpackGetAddressUpdater(data []byte) (common.Address, error) {
	out, err := custodianWalletManager.abi.Unpack("getAddressUpdater", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetAllowedWalletOwners is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7403f42f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getAllowedWalletOwners() view returns(address[] _allowedOwners)
func (custodianWalletManager *CustodianWalletManager) PackGetAllowedWalletOwners() []byte {
	enc, err := custodianWalletManager.abi.Pack("getAllowedWalletOwners")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetAllowedWalletOwners is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7403f42f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getAllowedWalletOwners() view returns(address[] _allowedOwners)
func (custodianWalletManager *CustodianWalletManager) TryPackGetAllowedWalletOwners() ([]byte, error) {
	return custodianWalletManager.abi.Pack("getAllowedWalletOwners")
}

// UnpackGetAllowedWalletOwners is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7403f42f.
//
// Solidity: function getAllowedWalletOwners() view returns(address[] _allowedOwners)
func (custodianWalletManager *CustodianWalletManager) UnpackGetAllowedWalletOwners(data []byte) ([]common.Address, error) {
	out, err := custodianWalletManager.abi.Unpack("getAllowedWalletOwners", data)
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
// Solidity: function getNetwork() view returns(uint8 _network)
func (custodianWalletManager *CustodianWalletManager) PackGetNetwork() []byte {
	enc, err := custodianWalletManager.abi.Pack("getNetwork")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNetwork is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x07e4b7e9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNetwork() view returns(uint8 _network)
func (custodianWalletManager *CustodianWalletManager) TryPackGetNetwork() ([]byte, error) {
	return custodianWalletManager.abi.Pack("getNetwork")
}

// UnpackGetNetwork is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x07e4b7e9.
//
// Solidity: function getNetwork() view returns(uint8 _network)
func (custodianWalletManager *CustodianWalletManager) UnpackGetNetwork(data []byte) (uint8, error) {
	out, err := custodianWalletManager.abi.Unpack("getNetwork", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackGetWallet is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x789d392a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getWallet(bytes32 _walletId) view returns((address,bytes32,bytes32,uint8,uint64,uint64) _wallet)
func (custodianWalletManager *CustodianWalletManager) PackGetWallet(walletId [32]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("getWallet", walletId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetWallet is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x789d392a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getWallet(bytes32 _walletId) view returns((address,bytes32,bytes32,uint8,uint64,uint64) _wallet)
func (custodianWalletManager *CustodianWalletManager) TryPackGetWallet(walletId [32]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("getWallet", walletId)
}

// UnpackGetWallet is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x789d392a.
//
// Solidity: function getWallet(bytes32 _walletId) view returns((address,bytes32,bytes32,uint8,uint64,uint64) _wallet)
func (custodianWalletManager *CustodianWalletManager) UnpackGetWallet(data []byte) (ICustodianWalletsWallet, error) {
	out, err := custodianWalletManager.abi.Unpack("getWallet", data)
	if err != nil {
		return *new(ICustodianWalletsWallet), err
	}
	out0 := *abi.ConvertType(out[0], new(ICustodianWalletsWallet)).(*ICustodianWalletsWallet)
	return out0, nil
}

// PackGetWalletKeyType is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x79082a52.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getWalletKeyType(bytes32 _walletId) view returns(bytes32 _keyType)
func (custodianWalletManager *CustodianWalletManager) PackGetWalletKeyType(walletId [32]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("getWalletKeyType", walletId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetWalletKeyType is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x79082a52.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getWalletKeyType(bytes32 _walletId) view returns(bytes32 _keyType)
func (custodianWalletManager *CustodianWalletManager) TryPackGetWalletKeyType(walletId [32]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("getWalletKeyType", walletId)
}

// UnpackGetWalletKeyType is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x79082a52.
//
// Solidity: function getWalletKeyType(bytes32 _walletId) view returns(bytes32 _keyType)
func (custodianWalletManager *CustodianWalletManager) UnpackGetWalletKeyType(data []byte) ([32]byte, error) {
	out, err := custodianWalletManager.abi.Unpack("getWalletKeyType", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackGetWalletOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc8ebd47a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getWalletOwner(bytes32 _walletId) view returns(address _owner)
func (custodianWalletManager *CustodianWalletManager) PackGetWalletOwner(walletId [32]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("getWalletOwner", walletId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetWalletOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc8ebd47a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getWalletOwner(bytes32 _walletId) view returns(address _owner)
func (custodianWalletManager *CustodianWalletManager) TryPackGetWalletOwner(walletId [32]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("getWalletOwner", walletId)
}

// UnpackGetWalletOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc8ebd47a.
//
// Solidity: function getWalletOwner(bytes32 _walletId) view returns(address _owner)
func (custodianWalletManager *CustodianWalletManager) UnpackGetWalletOwner(data []byte) (common.Address, error) {
	out, err := custodianWalletManager.abi.Unpack("getWalletOwner", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetWalletPausers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4f0f7b65.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getWalletPausers(bytes32 _walletId) view returns(address[] _pausers)
func (custodianWalletManager *CustodianWalletManager) PackGetWalletPausers(walletId [32]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("getWalletPausers", walletId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetWalletPausers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4f0f7b65.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getWalletPausers(bytes32 _walletId) view returns(address[] _pausers)
func (custodianWalletManager *CustodianWalletManager) TryPackGetWalletPausers(walletId [32]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("getWalletPausers", walletId)
}

// UnpackGetWalletPausers is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4f0f7b65.
//
// Solidity: function getWalletPausers(bytes32 _walletId) view returns(address[] _pausers)
func (custodianWalletManager *CustodianWalletManager) UnpackGetWalletPausers(data []byte) ([]common.Address, error) {
	out, err := custodianWalletManager.abi.Unpack("getWalletPausers", data)
	if err != nil {
		return *new([]common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	return out0, nil
}

// PackGetWalletPublicKeys is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6205085f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getWalletPublicKeys(bytes32 _walletId) view returns(uint64 _threshold, bytes[] _publicKeys)
func (custodianWalletManager *CustodianWalletManager) PackGetWalletPublicKeys(walletId [32]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("getWalletPublicKeys", walletId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetWalletPublicKeys is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6205085f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getWalletPublicKeys(bytes32 _walletId) view returns(uint64 _threshold, bytes[] _publicKeys)
func (custodianWalletManager *CustodianWalletManager) TryPackGetWalletPublicKeys(walletId [32]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("getWalletPublicKeys", walletId)
}

// GetWalletPublicKeysOutput serves as a container for the return parameters of contract
// method GetWalletPublicKeys.
type GetWalletPublicKeysOutput struct {
	Threshold  uint64
	PublicKeys [][]byte
}

// UnpackGetWalletPublicKeys is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6205085f.
//
// Solidity: function getWalletPublicKeys(bytes32 _walletId) view returns(uint64 _threshold, bytes[] _publicKeys)
func (custodianWalletManager *CustodianWalletManager) UnpackGetWalletPublicKeys(data []byte) (GetWalletPublicKeysOutput, error) {
	out, err := custodianWalletManager.abi.Unpack("getWalletPublicKeys", data)
	outstruct := new(GetWalletPublicKeysOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Threshold = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.PublicKeys = *abi.ConvertType(out[1], new([][]byte)).(*[][]byte)
	return *outstruct, nil
}

// PackGetWalletSigningAlgo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x19201cb8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getWalletSigningAlgo(bytes32 _walletId) view returns(bytes32 _signingAlgo)
func (custodianWalletManager *CustodianWalletManager) PackGetWalletSigningAlgo(walletId [32]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("getWalletSigningAlgo", walletId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetWalletSigningAlgo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x19201cb8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getWalletSigningAlgo(bytes32 _walletId) view returns(bytes32 _signingAlgo)
func (custodianWalletManager *CustodianWalletManager) TryPackGetWalletSigningAlgo(walletId [32]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("getWalletSigningAlgo", walletId)
}

// UnpackGetWalletSigningAlgo is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x19201cb8.
//
// Solidity: function getWalletSigningAlgo(bytes32 _walletId) view returns(bytes32 _signingAlgo)
func (custodianWalletManager *CustodianWalletManager) UnpackGetWalletSigningAlgo(data []byte) ([32]byte, error) {
	out, err := custodianWalletManager.abi.Unpack("getWalletSigningAlgo", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackGetWalletStatus is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbfb5dcf9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getWalletStatus(bytes32 _walletId) view returns(uint8 _status)
func (custodianWalletManager *CustodianWalletManager) PackGetWalletStatus(walletId [32]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("getWalletStatus", walletId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetWalletStatus is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbfb5dcf9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getWalletStatus(bytes32 _walletId) view returns(uint8 _status)
func (custodianWalletManager *CustodianWalletManager) TryPackGetWalletStatus(walletId [32]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("getWalletStatus", walletId)
}

// UnpackGetWalletStatus is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xbfb5dcf9.
//
// Solidity: function getWalletStatus(bytes32 _walletId) view returns(uint8 _status)
func (custodianWalletManager *CustodianWalletManager) UnpackGetWalletStatus(data []byte) (uint8, error) {
	out, err := custodianWalletManager.abi.Unpack("getWalletStatus", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackGetWalletUnpausers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7ae59454.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getWalletUnpausers(bytes32 _walletId) view returns(address[] _unpausers)
func (custodianWalletManager *CustodianWalletManager) PackGetWalletUnpausers(walletId [32]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("getWalletUnpausers", walletId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetWalletUnpausers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7ae59454.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getWalletUnpausers(bytes32 _walletId) view returns(address[] _unpausers)
func (custodianWalletManager *CustodianWalletManager) TryPackGetWalletUnpausers(walletId [32]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("getWalletUnpausers", walletId)
}

// UnpackGetWalletUnpausers is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7ae59454.
//
// Solidity: function getWalletUnpausers(bytes32 _walletId) view returns(address[] _unpausers)
func (custodianWalletManager *CustodianWalletManager) UnpackGetWalletUnpausers(data []byte) ([]common.Address, error) {
	out, err := custodianWalletManager.abi.Unpack("getWalletUnpausers", data)
	if err != nil {
		return *new([]common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	return out0, nil
}

// PackGovernance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5aa6e675.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function governance() view returns(address)
func (custodianWalletManager *CustodianWalletManager) PackGovernance() []byte {
	enc, err := custodianWalletManager.abi.Pack("governance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGovernance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5aa6e675.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function governance() view returns(address)
func (custodianWalletManager *CustodianWalletManager) TryPackGovernance() ([]byte, error) {
	return custodianWalletManager.abi.Pack("governance")
}

// UnpackGovernance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5aa6e675.
//
// Solidity: function governance() view returns(address)
func (custodianWalletManager *CustodianWalletManager) UnpackGovernance(data []byte) (common.Address, error) {
	out, err := custodianWalletManager.abi.Unpack("governance", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGovernanceSettings is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x62354e03.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function governanceSettings() view returns(address)
func (custodianWalletManager *CustodianWalletManager) PackGovernanceSettings() []byte {
	enc, err := custodianWalletManager.abi.Pack("governanceSettings")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGovernanceSettings is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x62354e03.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function governanceSettings() view returns(address)
func (custodianWalletManager *CustodianWalletManager) TryPackGovernanceSettings() ([]byte, error) {
	return custodianWalletManager.abi.Pack("governanceSettings")
}

// UnpackGovernanceSettings is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x62354e03.
//
// Solidity: function governanceSettings() view returns(address)
func (custodianWalletManager *CustodianWalletManager) UnpackGovernanceSettings(data []byte) (common.Address, error) {
	out, err := custodianWalletManager.abi.Unpack("governanceSettings", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackIsAllowedWalletOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0df90836.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isAllowedWalletOwner(address _owner) view returns(bool _isAllowed)
func (custodianWalletManager *CustodianWalletManager) PackIsAllowedWalletOwner(owner common.Address) []byte {
	enc, err := custodianWalletManager.abi.Pack("isAllowedWalletOwner", owner)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsAllowedWalletOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0df90836.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isAllowedWalletOwner(address _owner) view returns(bool _isAllowed)
func (custodianWalletManager *CustodianWalletManager) TryPackIsAllowedWalletOwner(owner common.Address) ([]byte, error) {
	return custodianWalletManager.abi.Pack("isAllowedWalletOwner", owner)
}

// UnpackIsAllowedWalletOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0df90836.
//
// Solidity: function isAllowedWalletOwner(address _owner) view returns(bool _isAllowed)
func (custodianWalletManager *CustodianWalletManager) UnpackIsAllowedWalletOwner(data []byte) (bool, error) {
	out, err := custodianWalletManager.abi.Unpack("isAllowedWalletOwner", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackIsExecutor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdebfda30.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isExecutor(address _address) view returns(bool)
func (custodianWalletManager *CustodianWalletManager) PackIsExecutor(address common.Address) []byte {
	enc, err := custodianWalletManager.abi.Pack("isExecutor", address)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsExecutor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdebfda30.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isExecutor(address _address) view returns(bool)
func (custodianWalletManager *CustodianWalletManager) TryPackIsExecutor(address common.Address) ([]byte, error) {
	return custodianWalletManager.abi.Pack("isExecutor", address)
}

// UnpackIsExecutor is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdebfda30.
//
// Solidity: function isExecutor(address _address) view returns(bool)
func (custodianWalletManager *CustodianWalletManager) UnpackIsExecutor(data []byte) (bool, error) {
	out, err := custodianWalletManager.abi.Unpack("isExecutor", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackIsWalletPauser is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd7ecfe4e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isWalletPauser(bytes32 _walletId, address _address) view returns(bool _isPauser)
func (custodianWalletManager *CustodianWalletManager) PackIsWalletPauser(walletId [32]byte, address common.Address) []byte {
	enc, err := custodianWalletManager.abi.Pack("isWalletPauser", walletId, address)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsWalletPauser is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd7ecfe4e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isWalletPauser(bytes32 _walletId, address _address) view returns(bool _isPauser)
func (custodianWalletManager *CustodianWalletManager) TryPackIsWalletPauser(walletId [32]byte, address common.Address) ([]byte, error) {
	return custodianWalletManager.abi.Pack("isWalletPauser", walletId, address)
}

// UnpackIsWalletPauser is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd7ecfe4e.
//
// Solidity: function isWalletPauser(bytes32 _walletId, address _address) view returns(bool _isPauser)
func (custodianWalletManager *CustodianWalletManager) UnpackIsWalletPauser(data []byte) (bool, error) {
	out, err := custodianWalletManager.abi.Unpack("isWalletPauser", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackIsWalletUnpauser is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xef244a09.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isWalletUnpauser(bytes32 _walletId, address _address) view returns(bool _isUnpauser)
func (custodianWalletManager *CustodianWalletManager) PackIsWalletUnpauser(walletId [32]byte, address common.Address) []byte {
	enc, err := custodianWalletManager.abi.Pack("isWalletUnpauser", walletId, address)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsWalletUnpauser is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xef244a09.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isWalletUnpauser(bytes32 _walletId, address _address) view returns(bool _isUnpauser)
func (custodianWalletManager *CustodianWalletManager) TryPackIsWalletUnpauser(walletId [32]byte, address common.Address) ([]byte, error) {
	return custodianWalletManager.abi.Pack("isWalletUnpauser", walletId, address)
}

// UnpackIsWalletUnpauser is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xef244a09.
//
// Solidity: function isWalletUnpauser(bytes32 _walletId, address _address) view returns(bool _isUnpauser)
func (custodianWalletManager *CustodianWalletManager) UnpackIsWalletUnpauser(data []byte) (bool, error) {
	out, err := custodianWalletManager.abi.Unpack("isWalletUnpauser", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackPauseWallets is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7089cca6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function pauseWallets(bytes32[] _walletIds) returns()
func (custodianWalletManager *CustodianWalletManager) PackPauseWallets(walletIds [][32]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("pauseWallets", walletIds)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPauseWallets is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7089cca6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function pauseWallets(bytes32[] _walletIds) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackPauseWallets(walletIds [][32]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("pauseWallets", walletIds)
}

// PackProductionMode is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe17f212e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function productionMode() view returns(bool)
func (custodianWalletManager *CustodianWalletManager) PackProductionMode() []byte {
	enc, err := custodianWalletManager.abi.Pack("productionMode")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProductionMode is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe17f212e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function productionMode() view returns(bool)
func (custodianWalletManager *CustodianWalletManager) TryPackProductionMode() ([]byte, error) {
	return custodianWalletManager.abi.Pack("productionMode")
}

// UnpackProductionMode is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe17f212e.
//
// Solidity: function productionMode() view returns(bool)
func (custodianWalletManager *CustodianWalletManager) UnpackProductionMode(data []byte) (bool, error) {
	out, err := custodianWalletManager.abi.Unpack("productionMode", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackProposeNewOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3ad60dd6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposeNewOwner(bytes32 _walletId, address _newOwner) returns()
func (custodianWalletManager *CustodianWalletManager) PackProposeNewOwner(walletId [32]byte, newOwner common.Address) []byte {
	enc, err := custodianWalletManager.abi.Pack("proposeNewOwner", walletId, newOwner)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposeNewOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3ad60dd6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposeNewOwner(bytes32 _walletId, address _newOwner) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackProposeNewOwner(walletId [32]byte, newOwner common.Address) ([]byte, error) {
	return custodianWalletManager.abi.Pack("proposeNewOwner", walletId, newOwner)
}

// PackRemoveAllowedWalletOwners is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1311edea.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function removeAllowedWalletOwners(address[] _owners) returns()
func (custodianWalletManager *CustodianWalletManager) PackRemoveAllowedWalletOwners(owners []common.Address) []byte {
	enc, err := custodianWalletManager.abi.Pack("removeAllowedWalletOwners", owners)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRemoveAllowedWalletOwners is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1311edea.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function removeAllowedWalletOwners(address[] _owners) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackRemoveAllowedWalletOwners(owners []common.Address) ([]byte, error) {
	return custodianWalletManager.abi.Pack("removeAllowedWalletOwners", owners)
}

// PackRemoveWalletPausers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb128354c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function removeWalletPausers(bytes32 _walletId, address[] _addresses) returns()
func (custodianWalletManager *CustodianWalletManager) PackRemoveWalletPausers(walletId [32]byte, addresses []common.Address) []byte {
	enc, err := custodianWalletManager.abi.Pack("removeWalletPausers", walletId, addresses)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRemoveWalletPausers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb128354c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function removeWalletPausers(bytes32 _walletId, address[] _addresses) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackRemoveWalletPausers(walletId [32]byte, addresses []common.Address) ([]byte, error) {
	return custodianWalletManager.abi.Pack("removeWalletPausers", walletId, addresses)
}

// PackRemoveWalletUnpausers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2d5b52b1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function removeWalletUnpausers(bytes32 _walletId, address[] _addresses) returns()
func (custodianWalletManager *CustodianWalletManager) PackRemoveWalletUnpausers(walletId [32]byte, addresses []common.Address) []byte {
	enc, err := custodianWalletManager.abi.Pack("removeWalletUnpausers", walletId, addresses)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRemoveWalletUnpausers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2d5b52b1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function removeWalletUnpausers(bytes32 _walletId, address[] _addresses) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackRemoveWalletUnpausers(walletId [32]byte, addresses []common.Address) ([]byte, error) {
	return custodianWalletManager.abi.Pack("removeWalletUnpausers", walletId, addresses)
}

// PackSetMultisigThreshold is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x62101d0a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setMultisigThreshold(bytes32 _walletId, uint64 _multisigThreshold) returns()
func (custodianWalletManager *CustodianWalletManager) PackSetMultisigThreshold(walletId [32]byte, multisigThreshold uint64) []byte {
	enc, err := custodianWalletManager.abi.Pack("setMultisigThreshold", walletId, multisigThreshold)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetMultisigThreshold is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x62101d0a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setMultisigThreshold(bytes32 _walletId, uint64 _multisigThreshold) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackSetMultisigThreshold(walletId [32]byte, multisigThreshold uint64) ([]byte, error) {
	return custodianWalletManager.abi.Pack("setMultisigThreshold", walletId, multisigThreshold)
}

// PackSupportsInterface is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x01ffc9a7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (custodianWalletManager *CustodianWalletManager) PackSupportsInterface(interfaceId [4]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("supportsInterface", interfaceId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSupportsInterface is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x01ffc9a7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (custodianWalletManager *CustodianWalletManager) TryPackSupportsInterface(interfaceId [4]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("supportsInterface", interfaceId)
}

// UnpackSupportsInterface is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (custodianWalletManager *CustodianWalletManager) UnpackSupportsInterface(data []byte) (bool, error) {
	out, err := custodianWalletManager.abi.Unpack("supportsInterface", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackSwitchToProductionMode is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf5a98383.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function switchToProductionMode() returns()
func (custodianWalletManager *CustodianWalletManager) PackSwitchToProductionMode() []byte {
	enc, err := custodianWalletManager.abi.Pack("switchToProductionMode")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSwitchToProductionMode is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf5a98383.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function switchToProductionMode() returns()
func (custodianWalletManager *CustodianWalletManager) TryPackSwitchToProductionMode() ([]byte, error) {
	return custodianWalletManager.abi.Pack("switchToProductionMode")
}

// PackUnpauseWallets is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5f85f96f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function unpauseWallets(bytes32[] _walletIds) returns()
func (custodianWalletManager *CustodianWalletManager) PackUnpauseWallets(walletIds [][32]byte) []byte {
	enc, err := custodianWalletManager.abi.Pack("unpauseWallets", walletIds)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUnpauseWallets is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5f85f96f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function unpauseWallets(bytes32[] _walletIds) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackUnpauseWallets(walletIds [][32]byte) ([]byte, error) {
	return custodianWalletManager.abi.Pack("unpauseWallets", walletIds)
}

// PackUpdateContractAddresses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb00c0b76.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function updateContractAddresses(bytes32[] _contractNameHashes, address[] _contractAddresses) returns()
func (custodianWalletManager *CustodianWalletManager) PackUpdateContractAddresses(contractNameHashes [][32]byte, contractAddresses []common.Address) []byte {
	enc, err := custodianWalletManager.abi.Pack("updateContractAddresses", contractNameHashes, contractAddresses)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUpdateContractAddresses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb00c0b76.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function updateContractAddresses(bytes32[] _contractNameHashes, address[] _contractAddresses) returns()
func (custodianWalletManager *CustodianWalletManager) TryPackUpdateContractAddresses(contractNameHashes [][32]byte, contractAddresses []common.Address) ([]byte, error) {
	return custodianWalletManager.abi.Pack("updateContractAddresses", contractNameHashes, contractAddresses)
}

// CustodianWalletManagerAllWalletOwnersAllowed represents a AllWalletOwnersAllowed event raised by the CustodianWalletManager contract.
type CustodianWalletManagerAllWalletOwnersAllowed struct {
	Raw *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerAllWalletOwnersAllowedEventName = "AllWalletOwnersAllowed"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerAllWalletOwnersAllowed) ContractEventName() string {
	return CustodianWalletManagerAllWalletOwnersAllowedEventName
}

// UnpackAllWalletOwnersAllowedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event AllWalletOwnersAllowed()
func (custodianWalletManager *CustodianWalletManager) UnpackAllWalletOwnersAllowedEvent(log *types.Log) (*CustodianWalletManagerAllWalletOwnersAllowed, error) {
	event := "AllWalletOwnersAllowed"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerAllWalletOwnersAllowed)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerAllWalletOwnersDisallowed represents a AllWalletOwnersDisallowed event raised by the CustodianWalletManager contract.
type CustodianWalletManagerAllWalletOwnersDisallowed struct {
	Raw *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerAllWalletOwnersDisallowedEventName = "AllWalletOwnersDisallowed"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerAllWalletOwnersDisallowed) ContractEventName() string {
	return CustodianWalletManagerAllWalletOwnersDisallowedEventName
}

// UnpackAllWalletOwnersDisallowedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event AllWalletOwnersDisallowed()
func (custodianWalletManager *CustodianWalletManager) UnpackAllWalletOwnersDisallowedEvent(log *types.Log) (*CustodianWalletManagerAllWalletOwnersDisallowed, error) {
	event := "AllWalletOwnersDisallowed"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerAllWalletOwnersDisallowed)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerAllowedWalletOwnersAdded represents a AllowedWalletOwnersAdded event raised by the CustodianWalletManager contract.
type CustodianWalletManagerAllowedWalletOwnersAdded struct {
	Owners []common.Address
	Raw    *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerAllowedWalletOwnersAddedEventName = "AllowedWalletOwnersAdded"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerAllowedWalletOwnersAdded) ContractEventName() string {
	return CustodianWalletManagerAllowedWalletOwnersAddedEventName
}

// UnpackAllowedWalletOwnersAddedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event AllowedWalletOwnersAdded(address[] owners)
func (custodianWalletManager *CustodianWalletManager) UnpackAllowedWalletOwnersAddedEvent(log *types.Log) (*CustodianWalletManagerAllowedWalletOwnersAdded, error) {
	event := "AllowedWalletOwnersAdded"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerAllowedWalletOwnersAdded)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerAllowedWalletOwnersRemoved represents a AllowedWalletOwnersRemoved event raised by the CustodianWalletManager contract.
type CustodianWalletManagerAllowedWalletOwnersRemoved struct {
	Owners []common.Address
	Raw    *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerAllowedWalletOwnersRemovedEventName = "AllowedWalletOwnersRemoved"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerAllowedWalletOwnersRemoved) ContractEventName() string {
	return CustodianWalletManagerAllowedWalletOwnersRemovedEventName
}

// UnpackAllowedWalletOwnersRemovedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event AllowedWalletOwnersRemoved(address[] owners)
func (custodianWalletManager *CustodianWalletManager) UnpackAllowedWalletOwnersRemovedEvent(log *types.Log) (*CustodianWalletManagerAllowedWalletOwnersRemoved, error) {
	event := "AllowedWalletOwnersRemoved"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerAllowedWalletOwnersRemoved)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerDiamondCut represents a DiamondCut event raised by the CustodianWalletManager contract.
type CustodianWalletManagerDiamondCut struct {
	DiamondCut []IDiamondFacetCut
	Init       common.Address
	Calldata   []byte
	Raw        *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerDiamondCutEventName = "DiamondCut"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerDiamondCut) ContractEventName() string {
	return CustodianWalletManagerDiamondCutEventName
}

// UnpackDiamondCutEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event DiamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata)
func (custodianWalletManager *CustodianWalletManager) UnpackDiamondCutEvent(log *types.Log) (*CustodianWalletManagerDiamondCut, error) {
	event := "DiamondCut"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerDiamondCut)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerGovernanceCallTimelocked represents a GovernanceCallTimelocked event raised by the CustodianWalletManager contract.
type CustodianWalletManagerGovernanceCallTimelocked struct {
	EncodedCall           []byte
	EncodedCallHash       [32]byte
	AllowedAfterTimestamp *big.Int
	Raw                   *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerGovernanceCallTimelockedEventName = "GovernanceCallTimelocked"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerGovernanceCallTimelocked) ContractEventName() string {
	return CustodianWalletManagerGovernanceCallTimelockedEventName
}

// UnpackGovernanceCallTimelockedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event GovernanceCallTimelocked(bytes encodedCall, bytes32 encodedCallHash, uint256 allowedAfterTimestamp)
func (custodianWalletManager *CustodianWalletManager) UnpackGovernanceCallTimelockedEvent(log *types.Log) (*CustodianWalletManagerGovernanceCallTimelocked, error) {
	event := "GovernanceCallTimelocked"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerGovernanceCallTimelocked)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerGovernanceInitialised represents a GovernanceInitialised event raised by the CustodianWalletManager contract.
type CustodianWalletManagerGovernanceInitialised struct {
	InitialGovernance common.Address
	Raw               *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerGovernanceInitialisedEventName = "GovernanceInitialised"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerGovernanceInitialised) ContractEventName() string {
	return CustodianWalletManagerGovernanceInitialisedEventName
}

// UnpackGovernanceInitialisedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event GovernanceInitialised(address initialGovernance)
func (custodianWalletManager *CustodianWalletManager) UnpackGovernanceInitialisedEvent(log *types.Log) (*CustodianWalletManagerGovernanceInitialised, error) {
	event := "GovernanceInitialised"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerGovernanceInitialised)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerGovernedProductionModeEntered represents a GovernedProductionModeEntered event raised by the CustodianWalletManager contract.
type CustodianWalletManagerGovernedProductionModeEntered struct {
	GovernanceSettings common.Address
	Raw                *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerGovernedProductionModeEnteredEventName = "GovernedProductionModeEntered"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerGovernedProductionModeEntered) ContractEventName() string {
	return CustodianWalletManagerGovernedProductionModeEnteredEventName
}

// UnpackGovernedProductionModeEnteredEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event GovernedProductionModeEntered(address governanceSettings)
func (custodianWalletManager *CustodianWalletManager) UnpackGovernedProductionModeEnteredEvent(log *types.Log) (*CustodianWalletManagerGovernedProductionModeEntered, error) {
	event := "GovernedProductionModeEntered"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerGovernedProductionModeEntered)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerNewOwnerProposed represents a NewOwnerProposed event raised by the CustodianWalletManager contract.
type CustodianWalletManagerNewOwnerProposed struct {
	WalletId [32]byte
	NewOwner common.Address
	Raw      *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerNewOwnerProposedEventName = "NewOwnerProposed"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerNewOwnerProposed) ContractEventName() string {
	return CustodianWalletManagerNewOwnerProposedEventName
}

// UnpackNewOwnerProposedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event NewOwnerProposed(bytes32 indexed walletId, address indexed newOwner)
func (custodianWalletManager *CustodianWalletManager) UnpackNewOwnerProposedEvent(log *types.Log) (*CustodianWalletManagerNewOwnerProposed, error) {
	event := "NewOwnerProposed"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerNewOwnerProposed)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerOwnershipConfirmed represents a OwnershipConfirmed event raised by the CustodianWalletManager contract.
type CustodianWalletManagerOwnershipConfirmed struct {
	WalletId [32]byte
	NewOwner common.Address
	Raw      *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerOwnershipConfirmedEventName = "OwnershipConfirmed"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerOwnershipConfirmed) ContractEventName() string {
	return CustodianWalletManagerOwnershipConfirmedEventName
}

// UnpackOwnershipConfirmedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event OwnershipConfirmed(bytes32 indexed walletId, address indexed newOwner)
func (custodianWalletManager *CustodianWalletManager) UnpackOwnershipConfirmedEvent(log *types.Log) (*CustodianWalletManagerOwnershipConfirmed, error) {
	event := "OwnershipConfirmed"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerOwnershipConfirmed)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerTimelockedGovernanceCallCanceled represents a TimelockedGovernanceCallCanceled event raised by the CustodianWalletManager contract.
type CustodianWalletManagerTimelockedGovernanceCallCanceled struct {
	EncodedCallHash [32]byte
	Raw             *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerTimelockedGovernanceCallCanceledEventName = "TimelockedGovernanceCallCanceled"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerTimelockedGovernanceCallCanceled) ContractEventName() string {
	return CustodianWalletManagerTimelockedGovernanceCallCanceledEventName
}

// UnpackTimelockedGovernanceCallCanceledEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event TimelockedGovernanceCallCanceled(bytes32 encodedCallHash)
func (custodianWalletManager *CustodianWalletManager) UnpackTimelockedGovernanceCallCanceledEvent(log *types.Log) (*CustodianWalletManagerTimelockedGovernanceCallCanceled, error) {
	event := "TimelockedGovernanceCallCanceled"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerTimelockedGovernanceCallCanceled)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerTimelockedGovernanceCallExecuted represents a TimelockedGovernanceCallExecuted event raised by the CustodianWalletManager contract.
type CustodianWalletManagerTimelockedGovernanceCallExecuted struct {
	EncodedCallHash [32]byte
	Raw             *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerTimelockedGovernanceCallExecutedEventName = "TimelockedGovernanceCallExecuted"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerTimelockedGovernanceCallExecuted) ContractEventName() string {
	return CustodianWalletManagerTimelockedGovernanceCallExecutedEventName
}

// UnpackTimelockedGovernanceCallExecutedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event TimelockedGovernanceCallExecuted(bytes32 encodedCallHash)
func (custodianWalletManager *CustodianWalletManager) UnpackTimelockedGovernanceCallExecutedEvent(log *types.Log) (*CustodianWalletManagerTimelockedGovernanceCallExecuted, error) {
	event := "TimelockedGovernanceCallExecuted"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerTimelockedGovernanceCallExecuted)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerWalletCreated represents a WalletCreated event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletCreated struct {
	WalletId    [32]byte
	Owner       common.Address
	KeyType     [32]byte
	SigningAlgo [32]byte
	Raw         *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerWalletCreatedEventName = "WalletCreated"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerWalletCreated) ContractEventName() string {
	return CustodianWalletManagerWalletCreatedEventName
}

// UnpackWalletCreatedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event WalletCreated(bytes32 indexed walletId, address indexed owner, bytes32 keyType, bytes32 signingAlgo)
func (custodianWalletManager *CustodianWalletManager) UnpackWalletCreatedEvent(log *types.Log) (*CustodianWalletManagerWalletCreated, error) {
	event := "WalletCreated"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerWalletCreated)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerWalletEnabled represents a WalletEnabled event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletEnabled struct {
	WalletId [32]byte
	Raw      *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerWalletEnabledEventName = "WalletEnabled"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerWalletEnabled) ContractEventName() string {
	return CustodianWalletManagerWalletEnabledEventName
}

// UnpackWalletEnabledEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event WalletEnabled(bytes32 indexed walletId)
func (custodianWalletManager *CustodianWalletManager) UnpackWalletEnabledEvent(log *types.Log) (*CustodianWalletManagerWalletEnabled, error) {
	event := "WalletEnabled"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerWalletEnabled)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerWalletKeyAdded represents a WalletKeyAdded event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletKeyAdded struct {
	WalletId      [32]byte
	KeyIndex      uint64
	PublicKeyData []byte
	Raw           *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerWalletKeyAddedEventName = "WalletKeyAdded"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerWalletKeyAdded) ContractEventName() string {
	return CustodianWalletManagerWalletKeyAddedEventName
}

// UnpackWalletKeyAddedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event WalletKeyAdded(bytes32 indexed walletId, uint64 indexed keyIndex, bytes publicKeyData)
func (custodianWalletManager *CustodianWalletManager) UnpackWalletKeyAddedEvent(log *types.Log) (*CustodianWalletManagerWalletKeyAdded, error) {
	event := "WalletKeyAdded"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerWalletKeyAdded)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerWalletMultisigThresholdSet represents a WalletMultisigThresholdSet event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletMultisigThresholdSet struct {
	WalletId          [32]byte
	MultisigThreshold uint64
	Raw               *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerWalletMultisigThresholdSetEventName = "WalletMultisigThresholdSet"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerWalletMultisigThresholdSet) ContractEventName() string {
	return CustodianWalletManagerWalletMultisigThresholdSetEventName
}

// UnpackWalletMultisigThresholdSetEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event WalletMultisigThresholdSet(bytes32 indexed walletId, uint64 multisigThreshold)
func (custodianWalletManager *CustodianWalletManager) UnpackWalletMultisigThresholdSetEvent(log *types.Log) (*CustodianWalletManagerWalletMultisigThresholdSet, error) {
	event := "WalletMultisigThresholdSet"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerWalletMultisigThresholdSet)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerWalletPausersAdded represents a WalletPausersAdded event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletPausersAdded struct {
	WalletId  [32]byte
	Addresses []common.Address
	Raw       *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerWalletPausersAddedEventName = "WalletPausersAdded"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerWalletPausersAdded) ContractEventName() string {
	return CustodianWalletManagerWalletPausersAddedEventName
}

// UnpackWalletPausersAddedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event WalletPausersAdded(bytes32 indexed walletId, address[] addresses)
func (custodianWalletManager *CustodianWalletManager) UnpackWalletPausersAddedEvent(log *types.Log) (*CustodianWalletManagerWalletPausersAdded, error) {
	event := "WalletPausersAdded"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerWalletPausersAdded)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerWalletPausersRemoved represents a WalletPausersRemoved event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletPausersRemoved struct {
	WalletId  [32]byte
	Addresses []common.Address
	Raw       *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerWalletPausersRemovedEventName = "WalletPausersRemoved"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerWalletPausersRemoved) ContractEventName() string {
	return CustodianWalletManagerWalletPausersRemovedEventName
}

// UnpackWalletPausersRemovedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event WalletPausersRemoved(bytes32 indexed walletId, address[] addresses)
func (custodianWalletManager *CustodianWalletManager) UnpackWalletPausersRemovedEvent(log *types.Log) (*CustodianWalletManagerWalletPausersRemoved, error) {
	event := "WalletPausersRemoved"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerWalletPausersRemoved)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerWalletUnpausersAdded represents a WalletUnpausersAdded event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletUnpausersAdded struct {
	WalletId  [32]byte
	Addresses []common.Address
	Raw       *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerWalletUnpausersAddedEventName = "WalletUnpausersAdded"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerWalletUnpausersAdded) ContractEventName() string {
	return CustodianWalletManagerWalletUnpausersAddedEventName
}

// UnpackWalletUnpausersAddedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event WalletUnpausersAdded(bytes32 indexed walletId, address[] addresses)
func (custodianWalletManager *CustodianWalletManager) UnpackWalletUnpausersAddedEvent(log *types.Log) (*CustodianWalletManagerWalletUnpausersAdded, error) {
	event := "WalletUnpausersAdded"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerWalletUnpausersAdded)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerWalletUnpausersRemoved represents a WalletUnpausersRemoved event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletUnpausersRemoved struct {
	WalletId  [32]byte
	Addresses []common.Address
	Raw       *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerWalletUnpausersRemovedEventName = "WalletUnpausersRemoved"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerWalletUnpausersRemoved) ContractEventName() string {
	return CustodianWalletManagerWalletUnpausersRemovedEventName
}

// UnpackWalletUnpausersRemovedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event WalletUnpausersRemoved(bytes32 indexed walletId, address[] addresses)
func (custodianWalletManager *CustodianWalletManager) UnpackWalletUnpausersRemovedEvent(log *types.Log) (*CustodianWalletManagerWalletUnpausersRemoved, error) {
	event := "WalletUnpausersRemoved"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerWalletUnpausersRemoved)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerWalletsPaused represents a WalletsPaused event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletsPaused struct {
	WalletIds [][32]byte
	Raw       *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerWalletsPausedEventName = "WalletsPaused"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerWalletsPaused) ContractEventName() string {
	return CustodianWalletManagerWalletsPausedEventName
}

// UnpackWalletsPausedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event WalletsPaused(bytes32[] walletIds)
func (custodianWalletManager *CustodianWalletManager) UnpackWalletsPausedEvent(log *types.Log) (*CustodianWalletManagerWalletsPaused, error) {
	event := "WalletsPaused"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerWalletsPaused)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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

// CustodianWalletManagerWalletsUnpaused represents a WalletsUnpaused event raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletsUnpaused struct {
	WalletIds [][32]byte
	Raw       *types.Log // Blockchain specific contextual infos
}

const CustodianWalletManagerWalletsUnpausedEventName = "WalletsUnpaused"

// ContractEventName returns the user-defined event name.
func (CustodianWalletManagerWalletsUnpaused) ContractEventName() string {
	return CustodianWalletManagerWalletsUnpausedEventName
}

// UnpackWalletsUnpausedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event WalletsUnpaused(bytes32[] walletIds)
func (custodianWalletManager *CustodianWalletManager) UnpackWalletsUnpausedEvent(log *types.Log) (*CustodianWalletManagerWalletsUnpaused, error) {
	event := "WalletsUnpaused"
	if len(log.Topics) == 0 || log.Topics[0] != custodianWalletManager.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CustodianWalletManagerWalletsUnpaused)
	if len(log.Data) > 0 {
		if err := custodianWalletManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range custodianWalletManager.abi.Events[event].Inputs {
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
func (custodianWalletManager *CustodianWalletManager) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["AllWalletOwnersNotAllowedOnMainnet"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackAllWalletOwnersNotAllowedOnMainnetError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["AlreadyInProductionMode"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackAlreadyInProductionModeError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["DuplicatedPublicKey"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackDuplicatedPublicKeyError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["ExtendedKeyRequired"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackExtendedKeyRequiredError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["GovernedAddressZero"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackGovernedAddressZeroError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["GovernedAlreadyInitialized"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackGovernedAlreadyInitializedError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["InvalidAddress"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackInvalidAddressError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["InvalidPublicKey"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackInvalidPublicKeyError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["InvalidPublicKeyData"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackInvalidPublicKeyDataError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["InvalidThreshold"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackInvalidThresholdError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["InvalidWalletStatus"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackInvalidWalletStatusError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["KeyTypeEncodingNotSupported"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackKeyTypeEncodingNotSupportedError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["KeyTypeNetworkMismatch"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackKeyTypeNetworkMismatchError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["NoAddresses"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackNoAddressesError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["NoWalletIds"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackNoWalletIdsError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["NotOwnerOrPauser"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackNotOwnerOrPauserError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["NotOwnerOrUnpauser"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackNotOwnerOrUnpauserError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["OnlyExecutor"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackOnlyExecutorError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["OnlyGovernance"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackOnlyGovernanceError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["OnlyOwner"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackOnlyOwnerError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["OnlyProposedOwner"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackOnlyProposedOwnerError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["OwnerNotAllowed"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackOwnerNotAllowedError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["PublicKeysEmpty"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackPublicKeysEmptyError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["SigningAlgoNotSupported"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackSigningAlgoNotSupportedError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["SigningAlgoNotVerifiableOnChain"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackSigningAlgoNotVerifiableOnChainError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["TimelockCallNotFound"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackTimelockCallNotFoundError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["TimelockNotAllowedYet"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackTimelockNotAllowedYetError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["TimelockValueNotAllowed"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackTimelockValueNotAllowedError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["WalletLevelKeyRequired"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackWalletLevelKeyRequiredError(raw[4:])
	}
	if bytes.Equal(raw[:4], custodianWalletManager.abi.Errors["WalletNotFound"].ID.Bytes()[:4]) {
		return custodianWalletManager.UnpackWalletNotFoundError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// CustodianWalletManagerAllWalletOwnersNotAllowedOnMainnet represents a AllWalletOwnersNotAllowedOnMainnet error raised by the CustodianWalletManager contract.
type CustodianWalletManagerAllWalletOwnersNotAllowedOnMainnet struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error AllWalletOwnersNotAllowedOnMainnet()
func CustodianWalletManagerAllWalletOwnersNotAllowedOnMainnetErrorID() common.Hash {
	return common.HexToHash("0xdd484155e05088e262992c182f9e06ac86c1b25b6d5aabd8c79b6bf9f86c6974")
}

// UnpackAllWalletOwnersNotAllowedOnMainnetError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error AllWalletOwnersNotAllowedOnMainnet()
func (custodianWalletManager *CustodianWalletManager) UnpackAllWalletOwnersNotAllowedOnMainnetError(raw []byte) (*CustodianWalletManagerAllWalletOwnersNotAllowedOnMainnet, error) {
	out := new(CustodianWalletManagerAllWalletOwnersNotAllowedOnMainnet)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "AllWalletOwnersNotAllowedOnMainnet", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerAlreadyInProductionMode represents a AlreadyInProductionMode error raised by the CustodianWalletManager contract.
type CustodianWalletManagerAlreadyInProductionMode struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error AlreadyInProductionMode()
func CustodianWalletManagerAlreadyInProductionModeErrorID() common.Hash {
	return common.HexToHash("0x72a23ec2b1fdbc3de7d5f411b572fcf8ad8409803196930f63ddf40a2a2b2594")
}

// UnpackAlreadyInProductionModeError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error AlreadyInProductionMode()
func (custodianWalletManager *CustodianWalletManager) UnpackAlreadyInProductionModeError(raw []byte) (*CustodianWalletManagerAlreadyInProductionMode, error) {
	out := new(CustodianWalletManagerAlreadyInProductionMode)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "AlreadyInProductionMode", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerDuplicatedPublicKey represents a DuplicatedPublicKey error raised by the CustodianWalletManager contract.
type CustodianWalletManagerDuplicatedPublicKey struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error DuplicatedPublicKey()
func CustodianWalletManagerDuplicatedPublicKeyErrorID() common.Hash {
	return common.HexToHash("0x331771d2d4f943d184fb0d3434bf7865453184a5715d7f280850faacc78cb6d4")
}

// UnpackDuplicatedPublicKeyError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error DuplicatedPublicKey()
func (custodianWalletManager *CustodianWalletManager) UnpackDuplicatedPublicKeyError(raw []byte) (*CustodianWalletManagerDuplicatedPublicKey, error) {
	out := new(CustodianWalletManagerDuplicatedPublicKey)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "DuplicatedPublicKey", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerExtendedKeyRequired represents a ExtendedKeyRequired error raised by the CustodianWalletManager contract.
type CustodianWalletManagerExtendedKeyRequired struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ExtendedKeyRequired()
func CustodianWalletManagerExtendedKeyRequiredErrorID() common.Hash {
	return common.HexToHash("0x7b862027e746ce83a73c8bf0617506249cb7d3a1524210c1a6d2e2d66ed8d312")
}

// UnpackExtendedKeyRequiredError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ExtendedKeyRequired()
func (custodianWalletManager *CustodianWalletManager) UnpackExtendedKeyRequiredError(raw []byte) (*CustodianWalletManagerExtendedKeyRequired, error) {
	out := new(CustodianWalletManagerExtendedKeyRequired)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "ExtendedKeyRequired", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerGovernedAddressZero represents a GovernedAddressZero error raised by the CustodianWalletManager contract.
type CustodianWalletManagerGovernedAddressZero struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error GovernedAddressZero()
func CustodianWalletManagerGovernedAddressZeroErrorID() common.Hash {
	return common.HexToHash("0x695725f6b429bac0cc5a2fa88214e31520e0c69f2fb0e2fb881a7130a564f49f")
}

// UnpackGovernedAddressZeroError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error GovernedAddressZero()
func (custodianWalletManager *CustodianWalletManager) UnpackGovernedAddressZeroError(raw []byte) (*CustodianWalletManagerGovernedAddressZero, error) {
	out := new(CustodianWalletManagerGovernedAddressZero)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "GovernedAddressZero", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerGovernedAlreadyInitialized represents a GovernedAlreadyInitialized error raised by the CustodianWalletManager contract.
type CustodianWalletManagerGovernedAlreadyInitialized struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error GovernedAlreadyInitialized()
func CustodianWalletManagerGovernedAlreadyInitializedErrorID() common.Hash {
	return common.HexToHash("0xb2f0162156d83828197776d56bbfba0a7a9d5936fad70f0a3014ae18cc7aa33c")
}

// UnpackGovernedAlreadyInitializedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error GovernedAlreadyInitialized()
func (custodianWalletManager *CustodianWalletManager) UnpackGovernedAlreadyInitializedError(raw []byte) (*CustodianWalletManagerGovernedAlreadyInitialized, error) {
	out := new(CustodianWalletManagerGovernedAlreadyInitialized)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "GovernedAlreadyInitialized", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerInvalidAddress represents a InvalidAddress error raised by the CustodianWalletManager contract.
type CustodianWalletManagerInvalidAddress struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidAddress()
func CustodianWalletManagerInvalidAddressErrorID() common.Hash {
	return common.HexToHash("0xe6c4247b90bd06996a32d386bb770af9c0018dd1b0ebbb2df2c4499f1eda7b16")
}

// UnpackInvalidAddressError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidAddress()
func (custodianWalletManager *CustodianWalletManager) UnpackInvalidAddressError(raw []byte) (*CustodianWalletManagerInvalidAddress, error) {
	out := new(CustodianWalletManagerInvalidAddress)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "InvalidAddress", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerInvalidPublicKey represents a InvalidPublicKey error raised by the CustodianWalletManager contract.
type CustodianWalletManagerInvalidPublicKey struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidPublicKey()
func CustodianWalletManagerInvalidPublicKeyErrorID() common.Hash {
	return common.HexToHash("0xa2d0fee854985cb3d3a394146b5df1c41d5b4d6fcede7fc57a3c05a49b2f3e73")
}

// UnpackInvalidPublicKeyError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidPublicKey()
func (custodianWalletManager *CustodianWalletManager) UnpackInvalidPublicKeyError(raw []byte) (*CustodianWalletManagerInvalidPublicKey, error) {
	out := new(CustodianWalletManagerInvalidPublicKey)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "InvalidPublicKey", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerInvalidPublicKeyData represents a InvalidPublicKeyData error raised by the CustodianWalletManager contract.
type CustodianWalletManagerInvalidPublicKeyData struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidPublicKeyData()
func CustodianWalletManagerInvalidPublicKeyDataErrorID() common.Hash {
	return common.HexToHash("0x588f18f4692bc7f589c4c99dfae732c755b1465ce9db99dc6639f64393590f02")
}

// UnpackInvalidPublicKeyDataError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidPublicKeyData()
func (custodianWalletManager *CustodianWalletManager) UnpackInvalidPublicKeyDataError(raw []byte) (*CustodianWalletManagerInvalidPublicKeyData, error) {
	out := new(CustodianWalletManagerInvalidPublicKeyData)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "InvalidPublicKeyData", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerInvalidThreshold represents a InvalidThreshold error raised by the CustodianWalletManager contract.
type CustodianWalletManagerInvalidThreshold struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidThreshold()
func CustodianWalletManagerInvalidThresholdErrorID() common.Hash {
	return common.HexToHash("0xaabd5a09991cc5327efcd91d11259139f5e84df65c9346e998897a10eaca0de2")
}

// UnpackInvalidThresholdError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidThreshold()
func (custodianWalletManager *CustodianWalletManager) UnpackInvalidThresholdError(raw []byte) (*CustodianWalletManagerInvalidThreshold, error) {
	out := new(CustodianWalletManagerInvalidThreshold)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "InvalidThreshold", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerInvalidWalletStatus represents a InvalidWalletStatus error raised by the CustodianWalletManager contract.
type CustodianWalletManagerInvalidWalletStatus struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidWalletStatus()
func CustodianWalletManagerInvalidWalletStatusErrorID() common.Hash {
	return common.HexToHash("0xd700120e4896ea7835a5e9e4feb690644ced5cad1c52209afdcbe06b96d91345")
}

// UnpackInvalidWalletStatusError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidWalletStatus()
func (custodianWalletManager *CustodianWalletManager) UnpackInvalidWalletStatusError(raw []byte) (*CustodianWalletManagerInvalidWalletStatus, error) {
	out := new(CustodianWalletManagerInvalidWalletStatus)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "InvalidWalletStatus", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerKeyTypeEncodingNotSupported represents a KeyTypeEncodingNotSupported error raised by the CustodianWalletManager contract.
type CustodianWalletManagerKeyTypeEncodingNotSupported struct {
	KeyType [32]byte
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error KeyTypeEncodingNotSupported(bytes32 keyType)
func CustodianWalletManagerKeyTypeEncodingNotSupportedErrorID() common.Hash {
	return common.HexToHash("0xceb08c456186d17476fcf92086639e7625de76ad8980e4b358ea0f28dd5f7326")
}

// UnpackKeyTypeEncodingNotSupportedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error KeyTypeEncodingNotSupported(bytes32 keyType)
func (custodianWalletManager *CustodianWalletManager) UnpackKeyTypeEncodingNotSupportedError(raw []byte) (*CustodianWalletManagerKeyTypeEncodingNotSupported, error) {
	out := new(CustodianWalletManagerKeyTypeEncodingNotSupported)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "KeyTypeEncodingNotSupported", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerKeyTypeNetworkMismatch represents a KeyTypeNetworkMismatch error raised by the CustodianWalletManager contract.
type CustodianWalletManagerKeyTypeNetworkMismatch struct {
	KeyType [32]byte
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error KeyTypeNetworkMismatch(bytes32 keyType)
func CustodianWalletManagerKeyTypeNetworkMismatchErrorID() common.Hash {
	return common.HexToHash("0xb338b046753816d2d293aa8081efe08fe053477a57233ad9065e1060d7992a11")
}

// UnpackKeyTypeNetworkMismatchError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error KeyTypeNetworkMismatch(bytes32 keyType)
func (custodianWalletManager *CustodianWalletManager) UnpackKeyTypeNetworkMismatchError(raw []byte) (*CustodianWalletManagerKeyTypeNetworkMismatch, error) {
	out := new(CustodianWalletManagerKeyTypeNetworkMismatch)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "KeyTypeNetworkMismatch", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerNoAddresses represents a NoAddresses error raised by the CustodianWalletManager contract.
type CustodianWalletManagerNoAddresses struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NoAddresses()
func CustodianWalletManagerNoAddressesErrorID() common.Hash {
	return common.HexToHash("0xb2e79f05746fa6c9f3d61f9efe85959371cde5030a6c2dd70c92b63578c5cde7")
}

// UnpackNoAddressesError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NoAddresses()
func (custodianWalletManager *CustodianWalletManager) UnpackNoAddressesError(raw []byte) (*CustodianWalletManagerNoAddresses, error) {
	out := new(CustodianWalletManagerNoAddresses)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "NoAddresses", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerNoWalletIds represents a NoWalletIds error raised by the CustodianWalletManager contract.
type CustodianWalletManagerNoWalletIds struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NoWalletIds()
func CustodianWalletManagerNoWalletIdsErrorID() common.Hash {
	return common.HexToHash("0x224f5edc35e78ce6cea3f1e7fbdf67a7b46805bc997e5fd552ef3184117e86bf")
}

// UnpackNoWalletIdsError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NoWalletIds()
func (custodianWalletManager *CustodianWalletManager) UnpackNoWalletIdsError(raw []byte) (*CustodianWalletManagerNoWalletIds, error) {
	out := new(CustodianWalletManagerNoWalletIds)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "NoWalletIds", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerNotOwnerOrPauser represents a NotOwnerOrPauser error raised by the CustodianWalletManager contract.
type CustodianWalletManagerNotOwnerOrPauser struct {
	Caller common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NotOwnerOrPauser(address caller)
func CustodianWalletManagerNotOwnerOrPauserErrorID() common.Hash {
	return common.HexToHash("0x46c0d9af6b895093e022ad2984c54e60192e6e26c5063daf232e825c6e07ff9a")
}

// UnpackNotOwnerOrPauserError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NotOwnerOrPauser(address caller)
func (custodianWalletManager *CustodianWalletManager) UnpackNotOwnerOrPauserError(raw []byte) (*CustodianWalletManagerNotOwnerOrPauser, error) {
	out := new(CustodianWalletManagerNotOwnerOrPauser)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "NotOwnerOrPauser", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerNotOwnerOrUnpauser represents a NotOwnerOrUnpauser error raised by the CustodianWalletManager contract.
type CustodianWalletManagerNotOwnerOrUnpauser struct {
	Caller common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NotOwnerOrUnpauser(address caller)
func CustodianWalletManagerNotOwnerOrUnpauserErrorID() common.Hash {
	return common.HexToHash("0x81e700e8f0bd5ba4a6d6a2ce9a1ad0ac9bb1b1b1e62d921a55cbc4b53f1da649")
}

// UnpackNotOwnerOrUnpauserError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NotOwnerOrUnpauser(address caller)
func (custodianWalletManager *CustodianWalletManager) UnpackNotOwnerOrUnpauserError(raw []byte) (*CustodianWalletManagerNotOwnerOrUnpauser, error) {
	out := new(CustodianWalletManagerNotOwnerOrUnpauser)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "NotOwnerOrUnpauser", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerOnlyExecutor represents a OnlyExecutor error raised by the CustodianWalletManager contract.
type CustodianWalletManagerOnlyExecutor struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error OnlyExecutor()
func CustodianWalletManagerOnlyExecutorErrorID() common.Hash {
	return common.HexToHash("0x7fb6be02aaf40e420b0e7eb67e43a3feee949e8932a3c64e33b591a436670841")
}

// UnpackOnlyExecutorError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error OnlyExecutor()
func (custodianWalletManager *CustodianWalletManager) UnpackOnlyExecutorError(raw []byte) (*CustodianWalletManagerOnlyExecutor, error) {
	out := new(CustodianWalletManagerOnlyExecutor)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "OnlyExecutor", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerOnlyGovernance represents a OnlyGovernance error raised by the CustodianWalletManager contract.
type CustodianWalletManagerOnlyGovernance struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error OnlyGovernance()
func CustodianWalletManagerOnlyGovernanceErrorID() common.Hash {
	return common.HexToHash("0x54348f03bacab21a8a36da53ca12d0f27a67eb02beb85de54c1375a35f4cce45")
}

// UnpackOnlyGovernanceError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error OnlyGovernance()
func (custodianWalletManager *CustodianWalletManager) UnpackOnlyGovernanceError(raw []byte) (*CustodianWalletManagerOnlyGovernance, error) {
	out := new(CustodianWalletManagerOnlyGovernance)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "OnlyGovernance", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerOnlyOwner represents a OnlyOwner error raised by the CustodianWalletManager contract.
type CustodianWalletManagerOnlyOwner struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error OnlyOwner()
func CustodianWalletManagerOnlyOwnerErrorID() common.Hash {
	return common.HexToHash("0x5fc483c5fcd3811670a93392f365a32f0fc9e73013bbed53888646cfd592055f")
}

// UnpackOnlyOwnerError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error OnlyOwner()
func (custodianWalletManager *CustodianWalletManager) UnpackOnlyOwnerError(raw []byte) (*CustodianWalletManagerOnlyOwner, error) {
	out := new(CustodianWalletManagerOnlyOwner)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "OnlyOwner", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerOnlyProposedOwner represents a OnlyProposedOwner error raised by the CustodianWalletManager contract.
type CustodianWalletManagerOnlyProposedOwner struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error OnlyProposedOwner()
func CustodianWalletManagerOnlyProposedOwnerErrorID() common.Hash {
	return common.HexToHash("0x49cb15061ee558e74f66f937f740fd2a3791a89d2d139862222e5c97cabc02cd")
}

// UnpackOnlyProposedOwnerError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error OnlyProposedOwner()
func (custodianWalletManager *CustodianWalletManager) UnpackOnlyProposedOwnerError(raw []byte) (*CustodianWalletManagerOnlyProposedOwner, error) {
	out := new(CustodianWalletManagerOnlyProposedOwner)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "OnlyProposedOwner", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerOwnerNotAllowed represents a OwnerNotAllowed error raised by the CustodianWalletManager contract.
type CustodianWalletManagerOwnerNotAllowed struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error OwnerNotAllowed()
func CustodianWalletManagerOwnerNotAllowedErrorID() common.Hash {
	return common.HexToHash("0x3d5c9996545c6bf4287c26c1c2d8e6b4c39b92f19ba706c3a756720bf9c4fd24")
}

// UnpackOwnerNotAllowedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error OwnerNotAllowed()
func (custodianWalletManager *CustodianWalletManager) UnpackOwnerNotAllowedError(raw []byte) (*CustodianWalletManagerOwnerNotAllowed, error) {
	out := new(CustodianWalletManagerOwnerNotAllowed)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "OwnerNotAllowed", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerPublicKeysEmpty represents a PublicKeysEmpty error raised by the CustodianWalletManager contract.
type CustodianWalletManagerPublicKeysEmpty struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error PublicKeysEmpty()
func CustodianWalletManagerPublicKeysEmptyErrorID() common.Hash {
	return common.HexToHash("0xef028939861e0273d663115dab16a6d0f68a58e104c8b9e5df0cf623a6476fbe")
}

// UnpackPublicKeysEmptyError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error PublicKeysEmpty()
func (custodianWalletManager *CustodianWalletManager) UnpackPublicKeysEmptyError(raw []byte) (*CustodianWalletManagerPublicKeysEmpty, error) {
	out := new(CustodianWalletManagerPublicKeysEmpty)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "PublicKeysEmpty", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerSigningAlgoNotSupported represents a SigningAlgoNotSupported error raised by the CustodianWalletManager contract.
type CustodianWalletManagerSigningAlgoNotSupported struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error SigningAlgoNotSupported()
func CustodianWalletManagerSigningAlgoNotSupportedErrorID() common.Hash {
	return common.HexToHash("0xc6d79a2f35820d5b8724cdb275dfb4af83bea4fd323b401243b85be069d73848")
}

// UnpackSigningAlgoNotSupportedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error SigningAlgoNotSupported()
func (custodianWalletManager *CustodianWalletManager) UnpackSigningAlgoNotSupportedError(raw []byte) (*CustodianWalletManagerSigningAlgoNotSupported, error) {
	out := new(CustodianWalletManagerSigningAlgoNotSupported)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "SigningAlgoNotSupported", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerSigningAlgoNotVerifiableOnChain represents a SigningAlgoNotVerifiableOnChain error raised by the CustodianWalletManager contract.
type CustodianWalletManagerSigningAlgoNotVerifiableOnChain struct {
	SigningAlgo [32]byte
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error SigningAlgoNotVerifiableOnChain(bytes32 signingAlgo)
func CustodianWalletManagerSigningAlgoNotVerifiableOnChainErrorID() common.Hash {
	return common.HexToHash("0x41237a68698a62c3556bb7d9495d7dc0ac7539b4d60faf2718d933e5018361b9")
}

// UnpackSigningAlgoNotVerifiableOnChainError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error SigningAlgoNotVerifiableOnChain(bytes32 signingAlgo)
func (custodianWalletManager *CustodianWalletManager) UnpackSigningAlgoNotVerifiableOnChainError(raw []byte) (*CustodianWalletManagerSigningAlgoNotVerifiableOnChain, error) {
	out := new(CustodianWalletManagerSigningAlgoNotVerifiableOnChain)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "SigningAlgoNotVerifiableOnChain", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerTimelockCallNotFound represents a TimelockCallNotFound error raised by the CustodianWalletManager contract.
type CustodianWalletManagerTimelockCallNotFound struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error TimelockCallNotFound()
func CustodianWalletManagerTimelockCallNotFoundErrorID() common.Hash {
	return common.HexToHash("0x262ac987dd09120380d393a0c52cdef1ca58949d1107dc26d8da9f7b527eb33d")
}

// UnpackTimelockCallNotFoundError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error TimelockCallNotFound()
func (custodianWalletManager *CustodianWalletManager) UnpackTimelockCallNotFoundError(raw []byte) (*CustodianWalletManagerTimelockCallNotFound, error) {
	out := new(CustodianWalletManagerTimelockCallNotFound)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "TimelockCallNotFound", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerTimelockNotAllowedYet represents a TimelockNotAllowedYet error raised by the CustodianWalletManager contract.
type CustodianWalletManagerTimelockNotAllowedYet struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error TimelockNotAllowedYet()
func CustodianWalletManagerTimelockNotAllowedYetErrorID() common.Hash {
	return common.HexToHash("0x6124e5c2c545bec1d02048c68500eebdabeae0cc69995a629ebccf8a62f69083")
}

// UnpackTimelockNotAllowedYetError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error TimelockNotAllowedYet()
func (custodianWalletManager *CustodianWalletManager) UnpackTimelockNotAllowedYetError(raw []byte) (*CustodianWalletManagerTimelockNotAllowedYet, error) {
	out := new(CustodianWalletManagerTimelockNotAllowedYet)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "TimelockNotAllowedYet", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerTimelockValueNotAllowed represents a TimelockValueNotAllowed error raised by the CustodianWalletManager contract.
type CustodianWalletManagerTimelockValueNotAllowed struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error TimelockValueNotAllowed()
func CustodianWalletManagerTimelockValueNotAllowedErrorID() common.Hash {
	return common.HexToHash("0xe8de44898b890bc2e885e91c46f33b0f00b758d608db20a3d83afd946a5cd46a")
}

// UnpackTimelockValueNotAllowedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error TimelockValueNotAllowed()
func (custodianWalletManager *CustodianWalletManager) UnpackTimelockValueNotAllowedError(raw []byte) (*CustodianWalletManagerTimelockValueNotAllowed, error) {
	out := new(CustodianWalletManagerTimelockValueNotAllowed)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "TimelockValueNotAllowed", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerWalletLevelKeyRequired represents a WalletLevelKeyRequired error raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletLevelKeyRequired struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error WalletLevelKeyRequired()
func CustodianWalletManagerWalletLevelKeyRequiredErrorID() common.Hash {
	return common.HexToHash("0xc6bfbdaf44c0774269d6c58b36d8cbbbea039bf532013183aa8ac4465cf33f7b")
}

// UnpackWalletLevelKeyRequiredError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error WalletLevelKeyRequired()
func (custodianWalletManager *CustodianWalletManager) UnpackWalletLevelKeyRequiredError(raw []byte) (*CustodianWalletManagerWalletLevelKeyRequired, error) {
	out := new(CustodianWalletManagerWalletLevelKeyRequired)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "WalletLevelKeyRequired", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CustodianWalletManagerWalletNotFound represents a WalletNotFound error raised by the CustodianWalletManager contract.
type CustodianWalletManagerWalletNotFound struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error WalletNotFound()
func CustodianWalletManagerWalletNotFoundErrorID() common.Hash {
	return common.HexToHash("0x34bcab2a1f4118a36a48db9550ab5ad4db19b7155824703d71d19866b5422f50")
}

// UnpackWalletNotFoundError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error WalletNotFound()
func (custodianWalletManager *CustodianWalletManager) UnpackWalletNotFoundError(raw []byte) (*CustodianWalletManagerWalletNotFound, error) {
	out := new(CustodianWalletManagerWalletNotFound)
	if err := custodianWalletManager.abi.UnpackIntoInterface(out, "WalletNotFound", raw); err != nil {
		return nil, err
	}
	return out, nil
}
