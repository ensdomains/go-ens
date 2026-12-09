// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package namewrapper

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

// NameWrapperMetaData contains all meta data concerning the NameWrapper contract.
var NameWrapperMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractENS\",\"name\":\"_ens\",\"type\":\"address\"},{\"internalType\":\"contractIBaseRegistrar\",\"name\":\"_registrar\",\"type\":\"address\"},{\"internalType\":\"contractIMetadataService\",\"name\":\"_metadataService\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"CannotUpgrade\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"IncompatibleParent\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"IncorrectTargetOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"IncorrectTokenType\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"labelHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"expectedLabelhash\",\"type\":\"bytes32\"}],\"name\":\"LabelMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"label\",\"type\":\"string\"}],\"name\":\"LabelTooLong\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LabelTooShort\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NameIsNotWrapped\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"}],\"name\":\"OperationProhibited\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"Unauthorised\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"approved\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"ApprovalForAll\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"controller\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"name\":\"ControllerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"expiry\",\"type\":\"uint64\"}],\"name\":\"ExpiryExtended\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"fuses\",\"type\":\"uint32\"}],\"name\":\"FusesSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"NameUnwrapped\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"name\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"fuses\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"expiry\",\"type\":\"uint64\"}],\"name\":\"NameWrapped\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"values\",\"type\":\"uint256[]\"}],\"name\":\"TransferBatch\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"TransferSingle\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"URI\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"_tokens\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"fuseMask\",\"type\":\"uint32\"}],\"name\":\"allFusesBurned\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"accounts\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"}],\"name\":\"balanceOfBatch\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"canExtendSubnames\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"canModifyName\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"controllers\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"ens\",\"outputs\":[{\"internalType\":\"contractENS\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"parentNode\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"labelhash\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"expiry\",\"type\":\"uint64\"}],\"name\":\"extendExpiry\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"getApproved\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"getData\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"fuses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"expiry\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"isApprovedForAll\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"parentNode\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"labelhash\",\"type\":\"bytes32\"}],\"name\":\"isWrapped\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"}],\"name\":\"isWrapped\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"metadataService\",\"outputs\":[{\"internalType\":\"contractIMetadataService\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"names\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"onERC721Received\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"ownerOf\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"recoverFunds\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"label\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"wrappedOwner\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"duration\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"resolver\",\"type\":\"address\"},{\"internalType\":\"uint16\",\"name\":\"ownerControlledFuses\",\"type\":\"uint16\"}],\"name\":\"registerAndWrapETH2LD\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"registrarExpiry\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registrar\",\"outputs\":[{\"internalType\":\"contractIBaseRegistrar\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"duration\",\"type\":\"uint256\"}],\"name\":\"renew\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"expires\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"safeBatchTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"setApprovalForAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"parentNode\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"labelhash\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"fuses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"expiry\",\"type\":\"uint64\"}],\"name\":\"setChildFuses\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"controller\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"name\":\"setController\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"},{\"internalType\":\"uint16\",\"name\":\"ownerControlledFuses\",\"type\":\"uint16\"}],\"name\":\"setFuses\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMetadataService\",\"name\":\"_metadataService\",\"type\":\"address\"}],\"name\":\"setMetadataService\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"resolver\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"ttl\",\"type\":\"uint64\"}],\"name\":\"setRecord\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"resolver\",\"type\":\"address\"}],\"name\":\"setResolver\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"parentNode\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"label\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"fuses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"expiry\",\"type\":\"uint64\"}],\"name\":\"setSubnodeOwner\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"parentNode\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"label\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"resolver\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"ttl\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"fuses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"expiry\",\"type\":\"uint64\"}],\"name\":\"setSubnodeRecord\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"node\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"ttl\",\"type\":\"uint64\"}],\"name\":\"setTTL\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractINameWrapperUpgrade\",\"name\":\"_upgradeAddress\",\"type\":\"address\"}],\"name\":\"setUpgradeContract\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"parentNode\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"labelhash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"controller\",\"type\":\"address\"}],\"name\":\"unwrap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"labelhash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"registrant\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"controller\",\"type\":\"address\"}],\"name\":\"unwrapETH2LD\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"name\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"extraData\",\"type\":\"bytes\"}],\"name\":\"upgrade\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"upgradeContract\",\"outputs\":[{\"internalType\":\"contractINameWrapperUpgrade\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"uri\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"name\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"wrappedOwner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"resolver\",\"type\":\"address\"}],\"name\":\"wrap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"label\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"wrappedOwner\",\"type\":\"address\"},{\"internalType\":\"uint16\",\"name\":\"ownerControlledFuses\",\"type\":\"uint16\"},{\"internalType\":\"address\",\"name\":\"resolver\",\"type\":\"address\"}],\"name\":\"wrapETH2LD\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"expiry\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "NameWrapper",
}

// NameWrapper is an auto generated Go binding around an Ethereum contract.
type NameWrapper struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *NameWrapper) GetABI() abi.ABI {
	return c.abi
}

// NewNameWrapper creates a new instance of NameWrapper.
func NewNameWrapper() *NameWrapper {
	parsed, err := NameWrapperMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &NameWrapper{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *NameWrapper) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _ens, address _registrar, address _metadataService) returns()
func (nameWrapper *NameWrapper) PackConstructor(_ens common.Address, _registrar common.Address, _metadataService common.Address) []byte {
	enc, err := nameWrapper.abi.Pack("", _ens, _registrar, _metadataService)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackTokens is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xed70554d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function _tokens(uint256 ) view returns(uint256)
func (nameWrapper *NameWrapper) PackTokens(arg0 *big.Int) []byte {
	enc, err := nameWrapper.abi.Pack("_tokens", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTokens is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xed70554d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function _tokens(uint256 ) view returns(uint256)
func (nameWrapper *NameWrapper) TryPackTokens(arg0 *big.Int) ([]byte, error) {
	return nameWrapper.abi.Pack("_tokens", arg0)
}

// UnpackTokens is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xed70554d.
//
// Solidity: function _tokens(uint256 ) view returns(uint256)
func (nameWrapper *NameWrapper) UnpackTokens(data []byte) (*big.Int, error) {
	out, err := nameWrapper.abi.Unpack("_tokens", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackAllFusesBurned is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xadf4960a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function allFusesBurned(bytes32 node, uint32 fuseMask) view returns(bool)
func (nameWrapper *NameWrapper) PackAllFusesBurned(node [32]byte, fuseMask uint32) []byte {
	enc, err := nameWrapper.abi.Pack("allFusesBurned", node, fuseMask)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAllFusesBurned is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xadf4960a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function allFusesBurned(bytes32 node, uint32 fuseMask) view returns(bool)
func (nameWrapper *NameWrapper) TryPackAllFusesBurned(node [32]byte, fuseMask uint32) ([]byte, error) {
	return nameWrapper.abi.Pack("allFusesBurned", node, fuseMask)
}

// UnpackAllFusesBurned is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xadf4960a.
//
// Solidity: function allFusesBurned(bytes32 node, uint32 fuseMask) view returns(bool)
func (nameWrapper *NameWrapper) UnpackAllFusesBurned(data []byte) (bool, error) {
	out, err := nameWrapper.abi.Unpack("allFusesBurned", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackApprove is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x095ea7b3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function approve(address to, uint256 tokenId) returns()
func (nameWrapper *NameWrapper) PackApprove(to common.Address, tokenId *big.Int) []byte {
	enc, err := nameWrapper.abi.Pack("approve", to, tokenId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackApprove is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x095ea7b3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function approve(address to, uint256 tokenId) returns()
func (nameWrapper *NameWrapper) TryPackApprove(to common.Address, tokenId *big.Int) ([]byte, error) {
	return nameWrapper.abi.Pack("approve", to, tokenId)
}

// PackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x00fdd58e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (nameWrapper *NameWrapper) PackBalanceOf(account common.Address, id *big.Int) []byte {
	enc, err := nameWrapper.abi.Pack("balanceOf", account, id)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x00fdd58e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (nameWrapper *NameWrapper) TryPackBalanceOf(account common.Address, id *big.Int) ([]byte, error) {
	return nameWrapper.abi.Pack("balanceOf", account, id)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (nameWrapper *NameWrapper) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := nameWrapper.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackBalanceOfBatch is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e1273f4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (nameWrapper *NameWrapper) PackBalanceOfBatch(accounts []common.Address, ids []*big.Int) []byte {
	enc, err := nameWrapper.abi.Pack("balanceOfBatch", accounts, ids)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBalanceOfBatch is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e1273f4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (nameWrapper *NameWrapper) TryPackBalanceOfBatch(accounts []common.Address, ids []*big.Int) ([]byte, error) {
	return nameWrapper.abi.Pack("balanceOfBatch", accounts, ids)
}

// UnpackBalanceOfBatch is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (nameWrapper *NameWrapper) UnpackBalanceOfBatch(data []byte) ([]*big.Int, error) {
	out, err := nameWrapper.abi.Unpack("balanceOfBatch", data)
	if err != nil {
		return *new([]*big.Int), err
	}
	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)
	return out0, nil
}

// PackCanExtendSubnames is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0e4cd725.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function canExtendSubnames(bytes32 node, address addr) view returns(bool)
func (nameWrapper *NameWrapper) PackCanExtendSubnames(node [32]byte, addr common.Address) []byte {
	enc, err := nameWrapper.abi.Pack("canExtendSubnames", node, addr)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCanExtendSubnames is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0e4cd725.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function canExtendSubnames(bytes32 node, address addr) view returns(bool)
func (nameWrapper *NameWrapper) TryPackCanExtendSubnames(node [32]byte, addr common.Address) ([]byte, error) {
	return nameWrapper.abi.Pack("canExtendSubnames", node, addr)
}

// UnpackCanExtendSubnames is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0e4cd725.
//
// Solidity: function canExtendSubnames(bytes32 node, address addr) view returns(bool)
func (nameWrapper *NameWrapper) UnpackCanExtendSubnames(data []byte) (bool, error) {
	out, err := nameWrapper.abi.Unpack("canExtendSubnames", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackCanModifyName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x41415eab.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function canModifyName(bytes32 node, address addr) view returns(bool)
func (nameWrapper *NameWrapper) PackCanModifyName(node [32]byte, addr common.Address) []byte {
	enc, err := nameWrapper.abi.Pack("canModifyName", node, addr)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCanModifyName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x41415eab.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function canModifyName(bytes32 node, address addr) view returns(bool)
func (nameWrapper *NameWrapper) TryPackCanModifyName(node [32]byte, addr common.Address) ([]byte, error) {
	return nameWrapper.abi.Pack("canModifyName", node, addr)
}

// UnpackCanModifyName is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x41415eab.
//
// Solidity: function canModifyName(bytes32 node, address addr) view returns(bool)
func (nameWrapper *NameWrapper) UnpackCanModifyName(data []byte) (bool, error) {
	out, err := nameWrapper.abi.Unpack("canModifyName", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackControllers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xda8c229e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function controllers(address ) view returns(bool)
func (nameWrapper *NameWrapper) PackControllers(arg0 common.Address) []byte {
	enc, err := nameWrapper.abi.Pack("controllers", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackControllers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xda8c229e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function controllers(address ) view returns(bool)
func (nameWrapper *NameWrapper) TryPackControllers(arg0 common.Address) ([]byte, error) {
	return nameWrapper.abi.Pack("controllers", arg0)
}

// UnpackControllers is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xda8c229e.
//
// Solidity: function controllers(address ) view returns(bool)
func (nameWrapper *NameWrapper) UnpackControllers(data []byte) (bool, error) {
	out, err := nameWrapper.abi.Unpack("controllers", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackEns is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3f15457f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function ens() view returns(address)
func (nameWrapper *NameWrapper) PackEns() []byte {
	enc, err := nameWrapper.abi.Pack("ens")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEns is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3f15457f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function ens() view returns(address)
func (nameWrapper *NameWrapper) TryPackEns() ([]byte, error) {
	return nameWrapper.abi.Pack("ens")
}

// UnpackEns is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3f15457f.
//
// Solidity: function ens() view returns(address)
func (nameWrapper *NameWrapper) UnpackEns(data []byte) (common.Address, error) {
	out, err := nameWrapper.abi.Unpack("ens", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackExtendExpiry is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6e5d6ad2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function extendExpiry(bytes32 parentNode, bytes32 labelhash, uint64 expiry) returns(uint64)
func (nameWrapper *NameWrapper) PackExtendExpiry(parentNode [32]byte, labelhash [32]byte, expiry uint64) []byte {
	enc, err := nameWrapper.abi.Pack("extendExpiry", parentNode, labelhash, expiry)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExtendExpiry is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6e5d6ad2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function extendExpiry(bytes32 parentNode, bytes32 labelhash, uint64 expiry) returns(uint64)
func (nameWrapper *NameWrapper) TryPackExtendExpiry(parentNode [32]byte, labelhash [32]byte, expiry uint64) ([]byte, error) {
	return nameWrapper.abi.Pack("extendExpiry", parentNode, labelhash, expiry)
}

// UnpackExtendExpiry is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6e5d6ad2.
//
// Solidity: function extendExpiry(bytes32 parentNode, bytes32 labelhash, uint64 expiry) returns(uint64)
func (nameWrapper *NameWrapper) UnpackExtendExpiry(data []byte) (uint64, error) {
	out, err := nameWrapper.abi.Unpack("extendExpiry", data)
	if err != nil {
		return *new(uint64), err
	}
	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)
	return out0, nil
}

// PackGetApproved is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x081812fc.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getApproved(uint256 id) view returns(address operator)
func (nameWrapper *NameWrapper) PackGetApproved(id *big.Int) []byte {
	enc, err := nameWrapper.abi.Pack("getApproved", id)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetApproved is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x081812fc.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getApproved(uint256 id) view returns(address operator)
func (nameWrapper *NameWrapper) TryPackGetApproved(id *big.Int) ([]byte, error) {
	return nameWrapper.abi.Pack("getApproved", id)
}

// UnpackGetApproved is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x081812fc.
//
// Solidity: function getApproved(uint256 id) view returns(address operator)
func (nameWrapper *NameWrapper) UnpackGetApproved(data []byte) (common.Address, error) {
	out, err := nameWrapper.abi.Unpack("getApproved", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetData is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0178fe3f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getData(uint256 id) view returns(address owner, uint32 fuses, uint64 expiry)
func (nameWrapper *NameWrapper) PackGetData(id *big.Int) []byte {
	enc, err := nameWrapper.abi.Pack("getData", id)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetData is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0178fe3f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getData(uint256 id) view returns(address owner, uint32 fuses, uint64 expiry)
func (nameWrapper *NameWrapper) TryPackGetData(id *big.Int) ([]byte, error) {
	return nameWrapper.abi.Pack("getData", id)
}

// GetDataOutput serves as a container for the return parameters of contract
// method GetData.
type GetDataOutput struct {
	Owner  common.Address
	Fuses  uint32
	Expiry uint64
}

// UnpackGetData is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0178fe3f.
//
// Solidity: function getData(uint256 id) view returns(address owner, uint32 fuses, uint64 expiry)
func (nameWrapper *NameWrapper) UnpackGetData(data []byte) (GetDataOutput, error) {
	out, err := nameWrapper.abi.Unpack("getData", data)
	outstruct := new(GetDataOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Owner = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Fuses = *abi.ConvertType(out[1], new(uint32)).(*uint32)
	outstruct.Expiry = *abi.ConvertType(out[2], new(uint64)).(*uint64)
	return *outstruct, nil
}

// PackIsApprovedForAll is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe985e9c5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (nameWrapper *NameWrapper) PackIsApprovedForAll(account common.Address, operator common.Address) []byte {
	enc, err := nameWrapper.abi.Pack("isApprovedForAll", account, operator)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsApprovedForAll is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe985e9c5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (nameWrapper *NameWrapper) TryPackIsApprovedForAll(account common.Address, operator common.Address) ([]byte, error) {
	return nameWrapper.abi.Pack("isApprovedForAll", account, operator)
}

// UnpackIsApprovedForAll is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (nameWrapper *NameWrapper) UnpackIsApprovedForAll(data []byte) (bool, error) {
	out, err := nameWrapper.abi.Unpack("isApprovedForAll", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackIsWrapped is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd9a50c12.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isWrapped(bytes32 parentNode, bytes32 labelhash) view returns(bool)
func (nameWrapper *NameWrapper) PackIsWrapped(parentNode [32]byte, labelhash [32]byte) []byte {
	enc, err := nameWrapper.abi.Pack("isWrapped", parentNode, labelhash)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsWrapped is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd9a50c12.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isWrapped(bytes32 parentNode, bytes32 labelhash) view returns(bool)
func (nameWrapper *NameWrapper) TryPackIsWrapped(parentNode [32]byte, labelhash [32]byte) ([]byte, error) {
	return nameWrapper.abi.Pack("isWrapped", parentNode, labelhash)
}

// UnpackIsWrapped is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd9a50c12.
//
// Solidity: function isWrapped(bytes32 parentNode, bytes32 labelhash) view returns(bool)
func (nameWrapper *NameWrapper) UnpackIsWrapped(data []byte) (bool, error) {
	out, err := nameWrapper.abi.Unpack("isWrapped", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackIsWrapped0 is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfd0cd0d9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isWrapped(bytes32 node) view returns(bool)
func (nameWrapper *NameWrapper) PackIsWrapped0(node [32]byte) []byte {
	enc, err := nameWrapper.abi.Pack("isWrapped0", node)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsWrapped0 is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfd0cd0d9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isWrapped(bytes32 node) view returns(bool)
func (nameWrapper *NameWrapper) TryPackIsWrapped0(node [32]byte) ([]byte, error) {
	return nameWrapper.abi.Pack("isWrapped0", node)
}

// UnpackIsWrapped0 is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfd0cd0d9.
//
// Solidity: function isWrapped(bytes32 node) view returns(bool)
func (nameWrapper *NameWrapper) UnpackIsWrapped0(data []byte) (bool, error) {
	out, err := nameWrapper.abi.Unpack("isWrapped0", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackMetadataService is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x53095467.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function metadataService() view returns(address)
func (nameWrapper *NameWrapper) PackMetadataService() []byte {
	enc, err := nameWrapper.abi.Pack("metadataService")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackMetadataService is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x53095467.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function metadataService() view returns(address)
func (nameWrapper *NameWrapper) TryPackMetadataService() ([]byte, error) {
	return nameWrapper.abi.Pack("metadataService")
}

// UnpackMetadataService is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x53095467.
//
// Solidity: function metadataService() view returns(address)
func (nameWrapper *NameWrapper) UnpackMetadataService(data []byte) (common.Address, error) {
	out, err := nameWrapper.abi.Unpack("metadataService", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x06fdde03.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function name() view returns(string)
func (nameWrapper *NameWrapper) PackName() []byte {
	enc, err := nameWrapper.abi.Pack("name")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x06fdde03.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function name() view returns(string)
func (nameWrapper *NameWrapper) TryPackName() ([]byte, error) {
	return nameWrapper.abi.Pack("name")
}

// UnpackName is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (nameWrapper *NameWrapper) UnpackName(data []byte) (string, error) {
	out, err := nameWrapper.abi.Unpack("name", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackNames is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x20c38e2b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function names(bytes32 ) view returns(bytes)
func (nameWrapper *NameWrapper) PackNames(arg0 [32]byte) []byte {
	enc, err := nameWrapper.abi.Pack("names", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackNames is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x20c38e2b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function names(bytes32 ) view returns(bytes)
func (nameWrapper *NameWrapper) TryPackNames(arg0 [32]byte) ([]byte, error) {
	return nameWrapper.abi.Pack("names", arg0)
}

// UnpackNames is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x20c38e2b.
//
// Solidity: function names(bytes32 ) view returns(bytes)
func (nameWrapper *NameWrapper) UnpackNames(data []byte) ([]byte, error) {
	out, err := nameWrapper.abi.Unpack("names", data)
	if err != nil {
		return *new([]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)
	return out0, nil
}

// PackOnERC721Received is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x150b7a02.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function onERC721Received(address to, address , uint256 tokenId, bytes data) returns(bytes4)
func (nameWrapper *NameWrapper) PackOnERC721Received(to common.Address, arg1 common.Address, tokenId *big.Int, data []byte) []byte {
	enc, err := nameWrapper.abi.Pack("onERC721Received", to, arg1, tokenId, data)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOnERC721Received is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x150b7a02.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function onERC721Received(address to, address , uint256 tokenId, bytes data) returns(bytes4)
func (nameWrapper *NameWrapper) TryPackOnERC721Received(to common.Address, arg1 common.Address, tokenId *big.Int, data []byte) ([]byte, error) {
	return nameWrapper.abi.Pack("onERC721Received", to, arg1, tokenId, data)
}

// UnpackOnERC721Received is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x150b7a02.
//
// Solidity: function onERC721Received(address to, address , uint256 tokenId, bytes data) returns(bytes4)
func (nameWrapper *NameWrapper) UnpackOnERC721Received(data []byte) ([4]byte, error) {
	out, err := nameWrapper.abi.Unpack("onERC721Received", data)
	if err != nil {
		return *new([4]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([4]byte)).(*[4]byte)
	return out0, nil
}

// PackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function owner() view returns(address)
func (nameWrapper *NameWrapper) PackOwner() []byte {
	enc, err := nameWrapper.abi.Pack("owner")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function owner() view returns(address)
func (nameWrapper *NameWrapper) TryPackOwner() ([]byte, error) {
	return nameWrapper.abi.Pack("owner")
}

// UnpackOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (nameWrapper *NameWrapper) UnpackOwner(data []byte) (common.Address, error) {
	out, err := nameWrapper.abi.Unpack("owner", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackOwnerOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6352211e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function ownerOf(uint256 id) view returns(address owner)
func (nameWrapper *NameWrapper) PackOwnerOf(id *big.Int) []byte {
	enc, err := nameWrapper.abi.Pack("ownerOf", id)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOwnerOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6352211e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function ownerOf(uint256 id) view returns(address owner)
func (nameWrapper *NameWrapper) TryPackOwnerOf(id *big.Int) ([]byte, error) {
	return nameWrapper.abi.Pack("ownerOf", id)
}

// UnpackOwnerOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6352211e.
//
// Solidity: function ownerOf(uint256 id) view returns(address owner)
func (nameWrapper *NameWrapper) UnpackOwnerOf(data []byte) (common.Address, error) {
	out, err := nameWrapper.abi.Unpack("ownerOf", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackRecoverFunds is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5d3590d5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function recoverFunds(address _token, address _to, uint256 _amount) returns()
func (nameWrapper *NameWrapper) PackRecoverFunds(token common.Address, to common.Address, amount *big.Int) []byte {
	enc, err := nameWrapper.abi.Pack("recoverFunds", token, to, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRecoverFunds is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5d3590d5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function recoverFunds(address _token, address _to, uint256 _amount) returns()
func (nameWrapper *NameWrapper) TryPackRecoverFunds(token common.Address, to common.Address, amount *big.Int) ([]byte, error) {
	return nameWrapper.abi.Pack("recoverFunds", token, to, amount)
}

// PackRegisterAndWrapETH2LD is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa4014982.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function registerAndWrapETH2LD(string label, address wrappedOwner, uint256 duration, address resolver, uint16 ownerControlledFuses) returns(uint256 registrarExpiry)
func (nameWrapper *NameWrapper) PackRegisterAndWrapETH2LD(label string, wrappedOwner common.Address, duration *big.Int, resolver common.Address, ownerControlledFuses uint16) []byte {
	enc, err := nameWrapper.abi.Pack("registerAndWrapETH2LD", label, wrappedOwner, duration, resolver, ownerControlledFuses)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRegisterAndWrapETH2LD is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa4014982.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function registerAndWrapETH2LD(string label, address wrappedOwner, uint256 duration, address resolver, uint16 ownerControlledFuses) returns(uint256 registrarExpiry)
func (nameWrapper *NameWrapper) TryPackRegisterAndWrapETH2LD(label string, wrappedOwner common.Address, duration *big.Int, resolver common.Address, ownerControlledFuses uint16) ([]byte, error) {
	return nameWrapper.abi.Pack("registerAndWrapETH2LD", label, wrappedOwner, duration, resolver, ownerControlledFuses)
}

// UnpackRegisterAndWrapETH2LD is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa4014982.
//
// Solidity: function registerAndWrapETH2LD(string label, address wrappedOwner, uint256 duration, address resolver, uint16 ownerControlledFuses) returns(uint256 registrarExpiry)
func (nameWrapper *NameWrapper) UnpackRegisterAndWrapETH2LD(data []byte) (*big.Int, error) {
	out, err := nameWrapper.abi.Unpack("registerAndWrapETH2LD", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackRegistrar is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2b20e397.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function registrar() view returns(address)
func (nameWrapper *NameWrapper) PackRegistrar() []byte {
	enc, err := nameWrapper.abi.Pack("registrar")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRegistrar is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2b20e397.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function registrar() view returns(address)
func (nameWrapper *NameWrapper) TryPackRegistrar() ([]byte, error) {
	return nameWrapper.abi.Pack("registrar")
}

// UnpackRegistrar is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2b20e397.
//
// Solidity: function registrar() view returns(address)
func (nameWrapper *NameWrapper) UnpackRegistrar(data []byte) (common.Address, error) {
	out, err := nameWrapper.abi.Unpack("registrar", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackRenew is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc475abff.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function renew(uint256 tokenId, uint256 duration) returns(uint256 expires)
func (nameWrapper *NameWrapper) PackRenew(tokenId *big.Int, duration *big.Int) []byte {
	enc, err := nameWrapper.abi.Pack("renew", tokenId, duration)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRenew is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc475abff.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function renew(uint256 tokenId, uint256 duration) returns(uint256 expires)
func (nameWrapper *NameWrapper) TryPackRenew(tokenId *big.Int, duration *big.Int) ([]byte, error) {
	return nameWrapper.abi.Pack("renew", tokenId, duration)
}

// UnpackRenew is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc475abff.
//
// Solidity: function renew(uint256 tokenId, uint256 duration) returns(uint256 expires)
func (nameWrapper *NameWrapper) UnpackRenew(data []byte) (*big.Int, error) {
	out, err := nameWrapper.abi.Unpack("renew", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackRenounceOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x715018a6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function renounceOwnership() returns()
func (nameWrapper *NameWrapper) PackRenounceOwnership() []byte {
	enc, err := nameWrapper.abi.Pack("renounceOwnership")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRenounceOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x715018a6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function renounceOwnership() returns()
func (nameWrapper *NameWrapper) TryPackRenounceOwnership() ([]byte, error) {
	return nameWrapper.abi.Pack("renounceOwnership")
}

// PackSafeBatchTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2eb2c2d6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function safeBatchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts, bytes data) returns()
func (nameWrapper *NameWrapper) PackSafeBatchTransferFrom(from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int, data []byte) []byte {
	enc, err := nameWrapper.abi.Pack("safeBatchTransferFrom", from, to, ids, amounts, data)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSafeBatchTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2eb2c2d6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function safeBatchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts, bytes data) returns()
func (nameWrapper *NameWrapper) TryPackSafeBatchTransferFrom(from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int, data []byte) ([]byte, error) {
	return nameWrapper.abi.Pack("safeBatchTransferFrom", from, to, ids, amounts, data)
}

// PackSafeTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf242432a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes data) returns()
func (nameWrapper *NameWrapper) PackSafeTransferFrom(from common.Address, to common.Address, id *big.Int, amount *big.Int, data []byte) []byte {
	enc, err := nameWrapper.abi.Pack("safeTransferFrom", from, to, id, amount, data)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSafeTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf242432a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes data) returns()
func (nameWrapper *NameWrapper) TryPackSafeTransferFrom(from common.Address, to common.Address, id *big.Int, amount *big.Int, data []byte) ([]byte, error) {
	return nameWrapper.abi.Pack("safeTransferFrom", from, to, id, amount, data)
}

// PackSetApprovalForAll is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa22cb465.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (nameWrapper *NameWrapper) PackSetApprovalForAll(operator common.Address, approved bool) []byte {
	enc, err := nameWrapper.abi.Pack("setApprovalForAll", operator, approved)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetApprovalForAll is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa22cb465.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (nameWrapper *NameWrapper) TryPackSetApprovalForAll(operator common.Address, approved bool) ([]byte, error) {
	return nameWrapper.abi.Pack("setApprovalForAll", operator, approved)
}

// PackSetChildFuses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x33c69ea9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setChildFuses(bytes32 parentNode, bytes32 labelhash, uint32 fuses, uint64 expiry) returns()
func (nameWrapper *NameWrapper) PackSetChildFuses(parentNode [32]byte, labelhash [32]byte, fuses uint32, expiry uint64) []byte {
	enc, err := nameWrapper.abi.Pack("setChildFuses", parentNode, labelhash, fuses, expiry)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetChildFuses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x33c69ea9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setChildFuses(bytes32 parentNode, bytes32 labelhash, uint32 fuses, uint64 expiry) returns()
func (nameWrapper *NameWrapper) TryPackSetChildFuses(parentNode [32]byte, labelhash [32]byte, fuses uint32, expiry uint64) ([]byte, error) {
	return nameWrapper.abi.Pack("setChildFuses", parentNode, labelhash, fuses, expiry)
}

// PackSetController is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe0dba60f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setController(address controller, bool active) returns()
func (nameWrapper *NameWrapper) PackSetController(controller common.Address, active bool) []byte {
	enc, err := nameWrapper.abi.Pack("setController", controller, active)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetController is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe0dba60f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setController(address controller, bool active) returns()
func (nameWrapper *NameWrapper) TryPackSetController(controller common.Address, active bool) ([]byte, error) {
	return nameWrapper.abi.Pack("setController", controller, active)
}

// PackSetFuses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x402906fc.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setFuses(bytes32 node, uint16 ownerControlledFuses) returns(uint32)
func (nameWrapper *NameWrapper) PackSetFuses(node [32]byte, ownerControlledFuses uint16) []byte {
	enc, err := nameWrapper.abi.Pack("setFuses", node, ownerControlledFuses)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetFuses is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x402906fc.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setFuses(bytes32 node, uint16 ownerControlledFuses) returns(uint32)
func (nameWrapper *NameWrapper) TryPackSetFuses(node [32]byte, ownerControlledFuses uint16) ([]byte, error) {
	return nameWrapper.abi.Pack("setFuses", node, ownerControlledFuses)
}

// UnpackSetFuses is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x402906fc.
//
// Solidity: function setFuses(bytes32 node, uint16 ownerControlledFuses) returns(uint32)
func (nameWrapper *NameWrapper) UnpackSetFuses(data []byte) (uint32, error) {
	out, err := nameWrapper.abi.Unpack("setFuses", data)
	if err != nil {
		return *new(uint32), err
	}
	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)
	return out0, nil
}

// PackSetMetadataService is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1534e177.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setMetadataService(address _metadataService) returns()
func (nameWrapper *NameWrapper) PackSetMetadataService(metadataService common.Address) []byte {
	enc, err := nameWrapper.abi.Pack("setMetadataService", metadataService)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetMetadataService is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1534e177.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setMetadataService(address _metadataService) returns()
func (nameWrapper *NameWrapper) TryPackSetMetadataService(metadataService common.Address) ([]byte, error) {
	return nameWrapper.abi.Pack("setMetadataService", metadataService)
}

// PackSetRecord is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcf408823.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setRecord(bytes32 node, address owner, address resolver, uint64 ttl) returns()
func (nameWrapper *NameWrapper) PackSetRecord(node [32]byte, owner common.Address, resolver common.Address, ttl uint64) []byte {
	enc, err := nameWrapper.abi.Pack("setRecord", node, owner, resolver, ttl)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetRecord is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcf408823.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setRecord(bytes32 node, address owner, address resolver, uint64 ttl) returns()
func (nameWrapper *NameWrapper) TryPackSetRecord(node [32]byte, owner common.Address, resolver common.Address, ttl uint64) ([]byte, error) {
	return nameWrapper.abi.Pack("setRecord", node, owner, resolver, ttl)
}

// PackSetResolver is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1896f70a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setResolver(bytes32 node, address resolver) returns()
func (nameWrapper *NameWrapper) PackSetResolver(node [32]byte, resolver common.Address) []byte {
	enc, err := nameWrapper.abi.Pack("setResolver", node, resolver)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetResolver is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1896f70a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setResolver(bytes32 node, address resolver) returns()
func (nameWrapper *NameWrapper) TryPackSetResolver(node [32]byte, resolver common.Address) ([]byte, error) {
	return nameWrapper.abi.Pack("setResolver", node, resolver)
}

// PackSetSubnodeOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc658e086.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSubnodeOwner(bytes32 parentNode, string label, address owner, uint32 fuses, uint64 expiry) returns(bytes32 node)
func (nameWrapper *NameWrapper) PackSetSubnodeOwner(parentNode [32]byte, label string, owner common.Address, fuses uint32, expiry uint64) []byte {
	enc, err := nameWrapper.abi.Pack("setSubnodeOwner", parentNode, label, owner, fuses, expiry)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetSubnodeOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc658e086.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setSubnodeOwner(bytes32 parentNode, string label, address owner, uint32 fuses, uint64 expiry) returns(bytes32 node)
func (nameWrapper *NameWrapper) TryPackSetSubnodeOwner(parentNode [32]byte, label string, owner common.Address, fuses uint32, expiry uint64) ([]byte, error) {
	return nameWrapper.abi.Pack("setSubnodeOwner", parentNode, label, owner, fuses, expiry)
}

// UnpackSetSubnodeOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc658e086.
//
// Solidity: function setSubnodeOwner(bytes32 parentNode, string label, address owner, uint32 fuses, uint64 expiry) returns(bytes32 node)
func (nameWrapper *NameWrapper) UnpackSetSubnodeOwner(data []byte) ([32]byte, error) {
	out, err := nameWrapper.abi.Unpack("setSubnodeOwner", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackSetSubnodeRecord is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x24c1af44.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSubnodeRecord(bytes32 parentNode, string label, address owner, address resolver, uint64 ttl, uint32 fuses, uint64 expiry) returns(bytes32 node)
func (nameWrapper *NameWrapper) PackSetSubnodeRecord(parentNode [32]byte, label string, owner common.Address, resolver common.Address, ttl uint64, fuses uint32, expiry uint64) []byte {
	enc, err := nameWrapper.abi.Pack("setSubnodeRecord", parentNode, label, owner, resolver, ttl, fuses, expiry)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetSubnodeRecord is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x24c1af44.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setSubnodeRecord(bytes32 parentNode, string label, address owner, address resolver, uint64 ttl, uint32 fuses, uint64 expiry) returns(bytes32 node)
func (nameWrapper *NameWrapper) TryPackSetSubnodeRecord(parentNode [32]byte, label string, owner common.Address, resolver common.Address, ttl uint64, fuses uint32, expiry uint64) ([]byte, error) {
	return nameWrapper.abi.Pack("setSubnodeRecord", parentNode, label, owner, resolver, ttl, fuses, expiry)
}

// UnpackSetSubnodeRecord is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x24c1af44.
//
// Solidity: function setSubnodeRecord(bytes32 parentNode, string label, address owner, address resolver, uint64 ttl, uint32 fuses, uint64 expiry) returns(bytes32 node)
func (nameWrapper *NameWrapper) UnpackSetSubnodeRecord(data []byte) ([32]byte, error) {
	out, err := nameWrapper.abi.Unpack("setSubnodeRecord", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackSetTTL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x14ab9038.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setTTL(bytes32 node, uint64 ttl) returns()
func (nameWrapper *NameWrapper) PackSetTTL(node [32]byte, ttl uint64) []byte {
	enc, err := nameWrapper.abi.Pack("setTTL", node, ttl)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetTTL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x14ab9038.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setTTL(bytes32 node, uint64 ttl) returns()
func (nameWrapper *NameWrapper) TryPackSetTTL(node [32]byte, ttl uint64) ([]byte, error) {
	return nameWrapper.abi.Pack("setTTL", node, ttl)
}

// PackSetUpgradeContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb6bcad26.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setUpgradeContract(address _upgradeAddress) returns()
func (nameWrapper *NameWrapper) PackSetUpgradeContract(upgradeAddress common.Address) []byte {
	enc, err := nameWrapper.abi.Pack("setUpgradeContract", upgradeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetUpgradeContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb6bcad26.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setUpgradeContract(address _upgradeAddress) returns()
func (nameWrapper *NameWrapper) TryPackSetUpgradeContract(upgradeAddress common.Address) ([]byte, error) {
	return nameWrapper.abi.Pack("setUpgradeContract", upgradeAddress)
}

// PackSupportsInterface is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x01ffc9a7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (nameWrapper *NameWrapper) PackSupportsInterface(interfaceId [4]byte) []byte {
	enc, err := nameWrapper.abi.Pack("supportsInterface", interfaceId)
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
func (nameWrapper *NameWrapper) TryPackSupportsInterface(interfaceId [4]byte) ([]byte, error) {
	return nameWrapper.abi.Pack("supportsInterface", interfaceId)
}

// UnpackSupportsInterface is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (nameWrapper *NameWrapper) UnpackSupportsInterface(data []byte) (bool, error) {
	out, err := nameWrapper.abi.Unpack("supportsInterface", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackTransferOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf2fde38b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (nameWrapper *NameWrapper) PackTransferOwnership(newOwner common.Address) []byte {
	enc, err := nameWrapper.abi.Pack("transferOwnership", newOwner)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransferOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf2fde38b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (nameWrapper *NameWrapper) TryPackTransferOwnership(newOwner common.Address) ([]byte, error) {
	return nameWrapper.abi.Pack("transferOwnership", newOwner)
}

// PackUnwrap is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd8c9921a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function unwrap(bytes32 parentNode, bytes32 labelhash, address controller) returns()
func (nameWrapper *NameWrapper) PackUnwrap(parentNode [32]byte, labelhash [32]byte, controller common.Address) []byte {
	enc, err := nameWrapper.abi.Pack("unwrap", parentNode, labelhash, controller)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUnwrap is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd8c9921a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function unwrap(bytes32 parentNode, bytes32 labelhash, address controller) returns()
func (nameWrapper *NameWrapper) TryPackUnwrap(parentNode [32]byte, labelhash [32]byte, controller common.Address) ([]byte, error) {
	return nameWrapper.abi.Pack("unwrap", parentNode, labelhash, controller)
}

// PackUnwrapETH2LD is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8b4dfa75.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function unwrapETH2LD(bytes32 labelhash, address registrant, address controller) returns()
func (nameWrapper *NameWrapper) PackUnwrapETH2LD(labelhash [32]byte, registrant common.Address, controller common.Address) []byte {
	enc, err := nameWrapper.abi.Pack("unwrapETH2LD", labelhash, registrant, controller)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUnwrapETH2LD is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8b4dfa75.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function unwrapETH2LD(bytes32 labelhash, address registrant, address controller) returns()
func (nameWrapper *NameWrapper) TryPackUnwrapETH2LD(labelhash [32]byte, registrant common.Address, controller common.Address) ([]byte, error) {
	return nameWrapper.abi.Pack("unwrapETH2LD", labelhash, registrant, controller)
}

// PackUpgrade is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc93ab3fd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function upgrade(bytes name, bytes extraData) returns()
func (nameWrapper *NameWrapper) PackUpgrade(name []byte, extraData []byte) []byte {
	enc, err := nameWrapper.abi.Pack("upgrade", name, extraData)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUpgrade is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc93ab3fd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function upgrade(bytes name, bytes extraData) returns()
func (nameWrapper *NameWrapper) TryPackUpgrade(name []byte, extraData []byte) ([]byte, error) {
	return nameWrapper.abi.Pack("upgrade", name, extraData)
}

// PackUpgradeContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1f4e1504.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function upgradeContract() view returns(address)
func (nameWrapper *NameWrapper) PackUpgradeContract() []byte {
	enc, err := nameWrapper.abi.Pack("upgradeContract")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUpgradeContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1f4e1504.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function upgradeContract() view returns(address)
func (nameWrapper *NameWrapper) TryPackUpgradeContract() ([]byte, error) {
	return nameWrapper.abi.Pack("upgradeContract")
}

// UnpackUpgradeContract is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1f4e1504.
//
// Solidity: function upgradeContract() view returns(address)
func (nameWrapper *NameWrapper) UnpackUpgradeContract(data []byte) (common.Address, error) {
	out, err := nameWrapper.abi.Unpack("upgradeContract", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackUri is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0e89341c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function uri(uint256 tokenId) view returns(string)
func (nameWrapper *NameWrapper) PackUri(tokenId *big.Int) []byte {
	enc, err := nameWrapper.abi.Pack("uri", tokenId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUri is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0e89341c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function uri(uint256 tokenId) view returns(string)
func (nameWrapper *NameWrapper) TryPackUri(tokenId *big.Int) ([]byte, error) {
	return nameWrapper.abi.Pack("uri", tokenId)
}

// UnpackUri is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0e89341c.
//
// Solidity: function uri(uint256 tokenId) view returns(string)
func (nameWrapper *NameWrapper) UnpackUri(data []byte) (string, error) {
	out, err := nameWrapper.abi.Unpack("uri", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackWrap is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeb8ae530.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function wrap(bytes name, address wrappedOwner, address resolver) returns()
func (nameWrapper *NameWrapper) PackWrap(name []byte, wrappedOwner common.Address, resolver common.Address) []byte {
	enc, err := nameWrapper.abi.Pack("wrap", name, wrappedOwner, resolver)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWrap is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeb8ae530.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function wrap(bytes name, address wrappedOwner, address resolver) returns()
func (nameWrapper *NameWrapper) TryPackWrap(name []byte, wrappedOwner common.Address, resolver common.Address) ([]byte, error) {
	return nameWrapper.abi.Pack("wrap", name, wrappedOwner, resolver)
}

// PackWrapETH2LD is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8cf8b41e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function wrapETH2LD(string label, address wrappedOwner, uint16 ownerControlledFuses, address resolver) returns(uint64 expiry)
func (nameWrapper *NameWrapper) PackWrapETH2LD(label string, wrappedOwner common.Address, ownerControlledFuses uint16, resolver common.Address) []byte {
	enc, err := nameWrapper.abi.Pack("wrapETH2LD", label, wrappedOwner, ownerControlledFuses, resolver)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWrapETH2LD is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8cf8b41e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function wrapETH2LD(string label, address wrappedOwner, uint16 ownerControlledFuses, address resolver) returns(uint64 expiry)
func (nameWrapper *NameWrapper) TryPackWrapETH2LD(label string, wrappedOwner common.Address, ownerControlledFuses uint16, resolver common.Address) ([]byte, error) {
	return nameWrapper.abi.Pack("wrapETH2LD", label, wrappedOwner, ownerControlledFuses, resolver)
}

// UnpackWrapETH2LD is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8cf8b41e.
//
// Solidity: function wrapETH2LD(string label, address wrappedOwner, uint16 ownerControlledFuses, address resolver) returns(uint64 expiry)
func (nameWrapper *NameWrapper) UnpackWrapETH2LD(data []byte) (uint64, error) {
	out, err := nameWrapper.abi.Unpack("wrapETH2LD", data)
	if err != nil {
		return *new(uint64), err
	}
	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)
	return out0, nil
}

// NameWrapperApproval represents a Approval event raised by the NameWrapper contract.
type NameWrapperApproval struct {
	Owner    common.Address
	Approved common.Address
	TokenId  *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const NameWrapperApprovalEventName = "Approval"

// ContractEventName returns the user-defined event name.
func (NameWrapperApproval) ContractEventName() string {
	return NameWrapperApprovalEventName
}

// UnpackApprovalEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Approval(address indexed owner, address indexed approved, uint256 indexed tokenId)
func (nameWrapper *NameWrapper) UnpackApprovalEvent(log *types.Log) (*NameWrapperApproval, error) {
	event := "Approval"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != nameWrapper.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(NameWrapperApproval)
	if len(log.Data) > 0 {
		if err := nameWrapper.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range nameWrapper.abi.Events[event].Inputs {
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

// NameWrapperApprovalForAll represents a ApprovalForAll event raised by the NameWrapper contract.
type NameWrapperApprovalForAll struct {
	Account  common.Address
	Operator common.Address
	Approved bool
	Raw      *types.Log // Blockchain specific contextual infos
}

const NameWrapperApprovalForAllEventName = "ApprovalForAll"

// ContractEventName returns the user-defined event name.
func (NameWrapperApprovalForAll) ContractEventName() string {
	return NameWrapperApprovalForAllEventName
}

// UnpackApprovalForAllEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed operator, bool approved)
func (nameWrapper *NameWrapper) UnpackApprovalForAllEvent(log *types.Log) (*NameWrapperApprovalForAll, error) {
	event := "ApprovalForAll"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != nameWrapper.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(NameWrapperApprovalForAll)
	if len(log.Data) > 0 {
		if err := nameWrapper.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range nameWrapper.abi.Events[event].Inputs {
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

// NameWrapperControllerChanged represents a ControllerChanged event raised by the NameWrapper contract.
type NameWrapperControllerChanged struct {
	Controller common.Address
	Active     bool
	Raw        *types.Log // Blockchain specific contextual infos
}

const NameWrapperControllerChangedEventName = "ControllerChanged"

// ContractEventName returns the user-defined event name.
func (NameWrapperControllerChanged) ContractEventName() string {
	return NameWrapperControllerChangedEventName
}

// UnpackControllerChangedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ControllerChanged(address indexed controller, bool active)
func (nameWrapper *NameWrapper) UnpackControllerChangedEvent(log *types.Log) (*NameWrapperControllerChanged, error) {
	event := "ControllerChanged"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != nameWrapper.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(NameWrapperControllerChanged)
	if len(log.Data) > 0 {
		if err := nameWrapper.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range nameWrapper.abi.Events[event].Inputs {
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

// NameWrapperExpiryExtended represents a ExpiryExtended event raised by the NameWrapper contract.
type NameWrapperExpiryExtended struct {
	Node   [32]byte
	Expiry uint64
	Raw    *types.Log // Blockchain specific contextual infos
}

const NameWrapperExpiryExtendedEventName = "ExpiryExtended"

// ContractEventName returns the user-defined event name.
func (NameWrapperExpiryExtended) ContractEventName() string {
	return NameWrapperExpiryExtendedEventName
}

// UnpackExpiryExtendedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ExpiryExtended(bytes32 indexed node, uint64 expiry)
func (nameWrapper *NameWrapper) UnpackExpiryExtendedEvent(log *types.Log) (*NameWrapperExpiryExtended, error) {
	event := "ExpiryExtended"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != nameWrapper.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(NameWrapperExpiryExtended)
	if len(log.Data) > 0 {
		if err := nameWrapper.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range nameWrapper.abi.Events[event].Inputs {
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

// NameWrapperFusesSet represents a FusesSet event raised by the NameWrapper contract.
type NameWrapperFusesSet struct {
	Node  [32]byte
	Fuses uint32
	Raw   *types.Log // Blockchain specific contextual infos
}

const NameWrapperFusesSetEventName = "FusesSet"

// ContractEventName returns the user-defined event name.
func (NameWrapperFusesSet) ContractEventName() string {
	return NameWrapperFusesSetEventName
}

// UnpackFusesSetEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event FusesSet(bytes32 indexed node, uint32 fuses)
func (nameWrapper *NameWrapper) UnpackFusesSetEvent(log *types.Log) (*NameWrapperFusesSet, error) {
	event := "FusesSet"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != nameWrapper.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(NameWrapperFusesSet)
	if len(log.Data) > 0 {
		if err := nameWrapper.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range nameWrapper.abi.Events[event].Inputs {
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

// NameWrapperNameUnwrapped represents a NameUnwrapped event raised by the NameWrapper contract.
type NameWrapperNameUnwrapped struct {
	Node  [32]byte
	Owner common.Address
	Raw   *types.Log // Blockchain specific contextual infos
}

const NameWrapperNameUnwrappedEventName = "NameUnwrapped"

// ContractEventName returns the user-defined event name.
func (NameWrapperNameUnwrapped) ContractEventName() string {
	return NameWrapperNameUnwrappedEventName
}

// UnpackNameUnwrappedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event NameUnwrapped(bytes32 indexed node, address owner)
func (nameWrapper *NameWrapper) UnpackNameUnwrappedEvent(log *types.Log) (*NameWrapperNameUnwrapped, error) {
	event := "NameUnwrapped"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != nameWrapper.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(NameWrapperNameUnwrapped)
	if len(log.Data) > 0 {
		if err := nameWrapper.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range nameWrapper.abi.Events[event].Inputs {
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

// NameWrapperNameWrapped represents a NameWrapped event raised by the NameWrapper contract.
type NameWrapperNameWrapped struct {
	Node   [32]byte
	Name   []byte
	Owner  common.Address
	Fuses  uint32
	Expiry uint64
	Raw    *types.Log // Blockchain specific contextual infos
}

const NameWrapperNameWrappedEventName = "NameWrapped"

// ContractEventName returns the user-defined event name.
func (NameWrapperNameWrapped) ContractEventName() string {
	return NameWrapperNameWrappedEventName
}

// UnpackNameWrappedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event NameWrapped(bytes32 indexed node, bytes name, address owner, uint32 fuses, uint64 expiry)
func (nameWrapper *NameWrapper) UnpackNameWrappedEvent(log *types.Log) (*NameWrapperNameWrapped, error) {
	event := "NameWrapped"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != nameWrapper.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(NameWrapperNameWrapped)
	if len(log.Data) > 0 {
		if err := nameWrapper.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range nameWrapper.abi.Events[event].Inputs {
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

// NameWrapperOwnershipTransferred represents a OwnershipTransferred event raised by the NameWrapper contract.
type NameWrapperOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           *types.Log // Blockchain specific contextual infos
}

const NameWrapperOwnershipTransferredEventName = "OwnershipTransferred"

// ContractEventName returns the user-defined event name.
func (NameWrapperOwnershipTransferred) ContractEventName() string {
	return NameWrapperOwnershipTransferredEventName
}

// UnpackOwnershipTransferredEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (nameWrapper *NameWrapper) UnpackOwnershipTransferredEvent(log *types.Log) (*NameWrapperOwnershipTransferred, error) {
	event := "OwnershipTransferred"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != nameWrapper.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(NameWrapperOwnershipTransferred)
	if len(log.Data) > 0 {
		if err := nameWrapper.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range nameWrapper.abi.Events[event].Inputs {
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

// NameWrapperTransferBatch represents a TransferBatch event raised by the NameWrapper contract.
type NameWrapperTransferBatch struct {
	Operator common.Address
	From     common.Address
	To       common.Address
	Ids      []*big.Int
	Values   []*big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const NameWrapperTransferBatchEventName = "TransferBatch"

// ContractEventName returns the user-defined event name.
func (NameWrapperTransferBatch) ContractEventName() string {
	return NameWrapperTransferBatchEventName
}

// UnpackTransferBatchEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event TransferBatch(address indexed operator, address indexed from, address indexed to, uint256[] ids, uint256[] values)
func (nameWrapper *NameWrapper) UnpackTransferBatchEvent(log *types.Log) (*NameWrapperTransferBatch, error) {
	event := "TransferBatch"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != nameWrapper.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(NameWrapperTransferBatch)
	if len(log.Data) > 0 {
		if err := nameWrapper.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range nameWrapper.abi.Events[event].Inputs {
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

// NameWrapperTransferSingle represents a TransferSingle event raised by the NameWrapper contract.
type NameWrapperTransferSingle struct {
	Operator common.Address
	From     common.Address
	To       common.Address
	Id       *big.Int
	Value    *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const NameWrapperTransferSingleEventName = "TransferSingle"

// ContractEventName returns the user-defined event name.
func (NameWrapperTransferSingle) ContractEventName() string {
	return NameWrapperTransferSingleEventName
}

// UnpackTransferSingleEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event TransferSingle(address indexed operator, address indexed from, address indexed to, uint256 id, uint256 value)
func (nameWrapper *NameWrapper) UnpackTransferSingleEvent(log *types.Log) (*NameWrapperTransferSingle, error) {
	event := "TransferSingle"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != nameWrapper.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(NameWrapperTransferSingle)
	if len(log.Data) > 0 {
		if err := nameWrapper.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range nameWrapper.abi.Events[event].Inputs {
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

// NameWrapperURI represents a URI event raised by the NameWrapper contract.
type NameWrapperURI struct {
	Value string
	Id    *big.Int
	Raw   *types.Log // Blockchain specific contextual infos
}

const NameWrapperURIEventName = "URI"

// ContractEventName returns the user-defined event name.
func (NameWrapperURI) ContractEventName() string {
	return NameWrapperURIEventName
}

// UnpackURIEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event URI(string value, uint256 indexed id)
func (nameWrapper *NameWrapper) UnpackURIEvent(log *types.Log) (*NameWrapperURI, error) {
	event := "URI"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != nameWrapper.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(NameWrapperURI)
	if len(log.Data) > 0 {
		if err := nameWrapper.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range nameWrapper.abi.Events[event].Inputs {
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
func (nameWrapper *NameWrapper) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], nameWrapper.abi.Errors["CannotUpgrade"].ID.Bytes()[:4]) {
		return nameWrapper.UnpackCannotUpgradeError(raw[4:])
	}
	if bytes.Equal(raw[:4], nameWrapper.abi.Errors["IncompatibleParent"].ID.Bytes()[:4]) {
		return nameWrapper.UnpackIncompatibleParentError(raw[4:])
	}
	if bytes.Equal(raw[:4], nameWrapper.abi.Errors["IncorrectTargetOwner"].ID.Bytes()[:4]) {
		return nameWrapper.UnpackIncorrectTargetOwnerError(raw[4:])
	}
	if bytes.Equal(raw[:4], nameWrapper.abi.Errors["IncorrectTokenType"].ID.Bytes()[:4]) {
		return nameWrapper.UnpackIncorrectTokenTypeError(raw[4:])
	}
	if bytes.Equal(raw[:4], nameWrapper.abi.Errors["LabelMismatch"].ID.Bytes()[:4]) {
		return nameWrapper.UnpackLabelMismatchError(raw[4:])
	}
	if bytes.Equal(raw[:4], nameWrapper.abi.Errors["LabelTooLong"].ID.Bytes()[:4]) {
		return nameWrapper.UnpackLabelTooLongError(raw[4:])
	}
	if bytes.Equal(raw[:4], nameWrapper.abi.Errors["LabelTooShort"].ID.Bytes()[:4]) {
		return nameWrapper.UnpackLabelTooShortError(raw[4:])
	}
	if bytes.Equal(raw[:4], nameWrapper.abi.Errors["NameIsNotWrapped"].ID.Bytes()[:4]) {
		return nameWrapper.UnpackNameIsNotWrappedError(raw[4:])
	}
	if bytes.Equal(raw[:4], nameWrapper.abi.Errors["OperationProhibited"].ID.Bytes()[:4]) {
		return nameWrapper.UnpackOperationProhibitedError(raw[4:])
	}
	if bytes.Equal(raw[:4], nameWrapper.abi.Errors["Unauthorised"].ID.Bytes()[:4]) {
		return nameWrapper.UnpackUnauthorisedError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// NameWrapperCannotUpgrade represents a CannotUpgrade error raised by the NameWrapper contract.
type NameWrapperCannotUpgrade struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error CannotUpgrade()
func NameWrapperCannotUpgradeErrorID() common.Hash {
	return common.HexToHash("0x24c1d6d463bc1cd56f416e10287a5376f1499845647a69c529227522b35abc84")
}

// UnpackCannotUpgradeError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error CannotUpgrade()
func (nameWrapper *NameWrapper) UnpackCannotUpgradeError(raw []byte) (*NameWrapperCannotUpgrade, error) {
	out := new(NameWrapperCannotUpgrade)
	if err := nameWrapper.abi.UnpackIntoInterface(out, "CannotUpgrade", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// NameWrapperIncompatibleParent represents a IncompatibleParent error raised by the NameWrapper contract.
type NameWrapperIncompatibleParent struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error IncompatibleParent()
func NameWrapperIncompatibleParentErrorID() common.Hash {
	return common.HexToHash("0x615a47032df75e235c18db0a81bd412f3b483347269400bfab5ed8a919e73574")
}

// UnpackIncompatibleParentError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error IncompatibleParent()
func (nameWrapper *NameWrapper) UnpackIncompatibleParentError(raw []byte) (*NameWrapperIncompatibleParent, error) {
	out := new(NameWrapperIncompatibleParent)
	if err := nameWrapper.abi.UnpackIntoInterface(out, "IncompatibleParent", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// NameWrapperIncorrectTargetOwner represents a IncorrectTargetOwner error raised by the NameWrapper contract.
type NameWrapperIncorrectTargetOwner struct {
	Owner common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error IncorrectTargetOwner(address owner)
func NameWrapperIncorrectTargetOwnerErrorID() common.Hash {
	return common.HexToHash("0x5949361aeb6320b90589b386785162e751dcd0ec3bfbcaabb3c5c4d523c66d34")
}

// UnpackIncorrectTargetOwnerError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error IncorrectTargetOwner(address owner)
func (nameWrapper *NameWrapper) UnpackIncorrectTargetOwnerError(raw []byte) (*NameWrapperIncorrectTargetOwner, error) {
	out := new(NameWrapperIncorrectTargetOwner)
	if err := nameWrapper.abi.UnpackIntoInterface(out, "IncorrectTargetOwner", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// NameWrapperIncorrectTokenType represents a IncorrectTokenType error raised by the NameWrapper contract.
type NameWrapperIncorrectTokenType struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error IncorrectTokenType()
func NameWrapperIncorrectTokenTypeErrorID() common.Hash {
	return common.HexToHash("0x1931a5385aee8a8b9e72276eed4e17ef4d75f390436da63b79dbfaa567be72b0")
}

// UnpackIncorrectTokenTypeError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error IncorrectTokenType()
func (nameWrapper *NameWrapper) UnpackIncorrectTokenTypeError(raw []byte) (*NameWrapperIncorrectTokenType, error) {
	out := new(NameWrapperIncorrectTokenType)
	if err := nameWrapper.abi.UnpackIntoInterface(out, "IncorrectTokenType", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// NameWrapperLabelMismatch represents a LabelMismatch error raised by the NameWrapper contract.
type NameWrapperLabelMismatch struct {
	LabelHash         [32]byte
	ExpectedLabelhash [32]byte
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error LabelMismatch(bytes32 labelHash, bytes32 expectedLabelhash)
func NameWrapperLabelMismatchErrorID() common.Hash {
	return common.HexToHash("0xc65c3cccd6232149a34fe8ea680274060dc22cbc2a4e768ac4d022effca66b37")
}

// UnpackLabelMismatchError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error LabelMismatch(bytes32 labelHash, bytes32 expectedLabelhash)
func (nameWrapper *NameWrapper) UnpackLabelMismatchError(raw []byte) (*NameWrapperLabelMismatch, error) {
	out := new(NameWrapperLabelMismatch)
	if err := nameWrapper.abi.UnpackIntoInterface(out, "LabelMismatch", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// NameWrapperLabelTooLong represents a LabelTooLong error raised by the NameWrapper contract.
type NameWrapperLabelTooLong struct {
	Label string
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error LabelTooLong(string label)
func NameWrapperLabelTooLongErrorID() common.Hash {
	return common.HexToHash("0xe3ba295f4ace720cbcc7481002ad272090848c31b1738439e522f7f09316947c")
}

// UnpackLabelTooLongError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error LabelTooLong(string label)
func (nameWrapper *NameWrapper) UnpackLabelTooLongError(raw []byte) (*NameWrapperLabelTooLong, error) {
	out := new(NameWrapperLabelTooLong)
	if err := nameWrapper.abi.UnpackIntoInterface(out, "LabelTooLong", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// NameWrapperLabelTooShort represents a LabelTooShort error raised by the NameWrapper contract.
type NameWrapperLabelTooShort struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error LabelTooShort()
func NameWrapperLabelTooShortErrorID() common.Hash {
	return common.HexToHash("0x280dacb6e5d3aff4e7e23f2645a7b3e8ef4a64fe7c61980021eedcbf96c9f5db")
}

// UnpackLabelTooShortError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error LabelTooShort()
func (nameWrapper *NameWrapper) UnpackLabelTooShortError(raw []byte) (*NameWrapperLabelTooShort, error) {
	out := new(NameWrapperLabelTooShort)
	if err := nameWrapper.abi.UnpackIntoInterface(out, "LabelTooShort", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// NameWrapperNameIsNotWrapped represents a NameIsNotWrapped error raised by the NameWrapper contract.
type NameWrapperNameIsNotWrapped struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NameIsNotWrapped()
func NameWrapperNameIsNotWrappedErrorID() common.Hash {
	return common.HexToHash("0x5374b599c99ae5c63935a16053364c1aec2cb3ad069592bface0c9848a148362")
}

// UnpackNameIsNotWrappedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NameIsNotWrapped()
func (nameWrapper *NameWrapper) UnpackNameIsNotWrappedError(raw []byte) (*NameWrapperNameIsNotWrapped, error) {
	out := new(NameWrapperNameIsNotWrapped)
	if err := nameWrapper.abi.UnpackIntoInterface(out, "NameIsNotWrapped", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// NameWrapperOperationProhibited represents a OperationProhibited error raised by the NameWrapper contract.
type NameWrapperOperationProhibited struct {
	Node [32]byte
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error OperationProhibited(bytes32 node)
func NameWrapperOperationProhibitedErrorID() common.Hash {
	return common.HexToHash("0xa2a72013b62a7118f4c5a1ba670bafd247060e63e8ddaebdaaa4e70040a59070")
}

// UnpackOperationProhibitedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error OperationProhibited(bytes32 node)
func (nameWrapper *NameWrapper) UnpackOperationProhibitedError(raw []byte) (*NameWrapperOperationProhibited, error) {
	out := new(NameWrapperOperationProhibited)
	if err := nameWrapper.abi.UnpackIntoInterface(out, "OperationProhibited", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// NameWrapperUnauthorised represents a Unauthorised error raised by the NameWrapper contract.
type NameWrapperUnauthorised struct {
	Node [32]byte
	Addr common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error Unauthorised(bytes32 node, address addr)
func NameWrapperUnauthorisedErrorID() common.Hash {
	return common.HexToHash("0xb455aae831bd55752eb6afb32d4e9cb2a68dea96f26d002fd3a70ae0b019515a")
}

// UnpackUnauthorisedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error Unauthorised(bytes32 node, address addr)
func (nameWrapper *NameWrapper) UnpackUnauthorisedError(raw []byte) (*NameWrapperUnauthorised, error) {
	out := new(NameWrapperUnauthorised)
	if err := nameWrapper.abi.UnpackIntoInterface(out, "Unauthorised", raw); err != nil {
		return nil, err
	}
	return out, nil
}
