// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package baseregistrar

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

// BaseRegistrarMetaData contains all meta data concerning the BaseRegistrar contract.
var BaseRegistrarMetaData = bind.MetaData{
	ABI: "[{\"constant\":true,\"inputs\":[{\"name\":\"interfaceID\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"getApproved\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"to\",\"type\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"from\",\"type\":\"address\"},{\"name\":\"to\",\"type\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"id\",\"type\":\"uint256\"},{\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"reclaim\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"ens\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"from\",\"type\":\"address\"},{\"name\":\"to\",\"type\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"transferPeriodEnds\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"resolver\",\"type\":\"address\"}],\"name\":\"setResolver\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"ownerOf\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"MIGRATION_LOCK_PERIOD\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"isOwner\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"available\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"to\",\"type\":\"address\"},{\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"setApprovalForAll\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"controller\",\"type\":\"address\"}],\"name\":\"addController\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"previousRegistrar\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"from\",\"type\":\"address\"},{\"name\":\"to\",\"type\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\"},{\"name\":\"_data\",\"type\":\"bytes\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"GRACE_PERIOD\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"id\",\"type\":\"uint256\"},{\"name\":\"duration\",\"type\":\"uint256\"}],\"name\":\"renew\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"nameExpires\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"\",\"type\":\"address\"}],\"name\":\"controllers\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"baseNode\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"owner\",\"type\":\"address\"},{\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"isApprovedForAll\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"label\",\"type\":\"bytes32\"},{\"name\":\"deed\",\"type\":\"address\"},{\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"acceptRegistrarTransfer\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"controller\",\"type\":\"address\"}],\"name\":\"removeController\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"id\",\"type\":\"uint256\"},{\"name\":\"owner\",\"type\":\"address\"},{\"name\":\"duration\",\"type\":\"uint256\"}],\"name\":\"register\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"name\":\"_ens\",\"type\":\"address\"},{\"name\":\"_previousRegistrar\",\"type\":\"address\"},{\"name\":\"_baseNode\",\"type\":\"bytes32\"},{\"name\":\"_transferPeriodEnds\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"controller\",\"type\":\"address\"}],\"name\":\"ControllerAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"controller\",\"type\":\"address\"}],\"name\":\"ControllerRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":true,\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"expires\",\"type\":\"uint256\"}],\"name\":\"NameMigrated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":true,\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"expires\",\"type\":\"uint256\"}],\"name\":\"NameRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"expires\",\"type\":\"uint256\"}],\"name\":\"NameRenewed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"to\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"approved\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"ApprovalForAll\",\"type\":\"event\"}]",
	ID:  "BaseRegistrar",
}

// BaseRegistrar is an auto generated Go binding around an Ethereum contract.
type BaseRegistrar struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *BaseRegistrar) GetABI() abi.ABI {
	return c.abi
}

// NewBaseRegistrar creates a new instance of BaseRegistrar.
func NewBaseRegistrar() *BaseRegistrar {
	parsed, err := BaseRegistrarMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &BaseRegistrar{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *BaseRegistrar) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _ens, address _previousRegistrar, bytes32 _baseNode, uint256 _transferPeriodEnds) returns()
func (baseRegistrar *BaseRegistrar) PackConstructor(_ens common.Address, _previousRegistrar common.Address, _baseNode [32]byte, _transferPeriodEnds *big.Int) []byte {
	enc, err := baseRegistrar.abi.Pack("", _ens, _previousRegistrar, _baseNode, _transferPeriodEnds)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGRACEPERIOD is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1a287e2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function GRACE_PERIOD() view returns(uint256)
func (baseRegistrar *BaseRegistrar) PackGRACEPERIOD() []byte {
	enc, err := baseRegistrar.abi.Pack("GRACE_PERIOD")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGRACEPERIOD is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1a287e2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function GRACE_PERIOD() view returns(uint256)
func (baseRegistrar *BaseRegistrar) TryPackGRACEPERIOD() ([]byte, error) {
	return baseRegistrar.abi.Pack("GRACE_PERIOD")
}

// UnpackGRACEPERIOD is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc1a287e2.
//
// Solidity: function GRACE_PERIOD() view returns(uint256)
func (baseRegistrar *BaseRegistrar) UnpackGRACEPERIOD(data []byte) (*big.Int, error) {
	out, err := baseRegistrar.abi.Unpack("GRACE_PERIOD", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackMIGRATIONLOCKPERIOD is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6b1bd1c5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function MIGRATION_LOCK_PERIOD() view returns(uint256)
func (baseRegistrar *BaseRegistrar) PackMIGRATIONLOCKPERIOD() []byte {
	enc, err := baseRegistrar.abi.Pack("MIGRATION_LOCK_PERIOD")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackMIGRATIONLOCKPERIOD is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6b1bd1c5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function MIGRATION_LOCK_PERIOD() view returns(uint256)
func (baseRegistrar *BaseRegistrar) TryPackMIGRATIONLOCKPERIOD() ([]byte, error) {
	return baseRegistrar.abi.Pack("MIGRATION_LOCK_PERIOD")
}

// UnpackMIGRATIONLOCKPERIOD is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6b1bd1c5.
//
// Solidity: function MIGRATION_LOCK_PERIOD() view returns(uint256)
func (baseRegistrar *BaseRegistrar) UnpackMIGRATIONLOCKPERIOD(data []byte) (*big.Int, error) {
	out, err := baseRegistrar.abi.Unpack("MIGRATION_LOCK_PERIOD", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackAcceptRegistrarTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xea9e107a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function acceptRegistrarTransfer(bytes32 label, address deed, uint256 ) returns()
func (baseRegistrar *BaseRegistrar) PackAcceptRegistrarTransfer(label [32]byte, deed common.Address, arg2 *big.Int) []byte {
	enc, err := baseRegistrar.abi.Pack("acceptRegistrarTransfer", label, deed, arg2)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAcceptRegistrarTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xea9e107a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function acceptRegistrarTransfer(bytes32 label, address deed, uint256 ) returns()
func (baseRegistrar *BaseRegistrar) TryPackAcceptRegistrarTransfer(label [32]byte, deed common.Address, arg2 *big.Int) ([]byte, error) {
	return baseRegistrar.abi.Pack("acceptRegistrarTransfer", label, deed, arg2)
}

// PackAddController is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa7fc7a07.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function addController(address controller) returns()
func (baseRegistrar *BaseRegistrar) PackAddController(controller common.Address) []byte {
	enc, err := baseRegistrar.abi.Pack("addController", controller)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAddController is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa7fc7a07.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function addController(address controller) returns()
func (baseRegistrar *BaseRegistrar) TryPackAddController(controller common.Address) ([]byte, error) {
	return baseRegistrar.abi.Pack("addController", controller)
}

// PackApprove is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x095ea7b3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function approve(address to, uint256 tokenId) returns()
func (baseRegistrar *BaseRegistrar) PackApprove(to common.Address, tokenId *big.Int) []byte {
	enc, err := baseRegistrar.abi.Pack("approve", to, tokenId)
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
func (baseRegistrar *BaseRegistrar) TryPackApprove(to common.Address, tokenId *big.Int) ([]byte, error) {
	return baseRegistrar.abi.Pack("approve", to, tokenId)
}

// PackAvailable is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x96e494e8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function available(uint256 id) view returns(bool)
func (baseRegistrar *BaseRegistrar) PackAvailable(id *big.Int) []byte {
	enc, err := baseRegistrar.abi.Pack("available", id)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAvailable is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x96e494e8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function available(uint256 id) view returns(bool)
func (baseRegistrar *BaseRegistrar) TryPackAvailable(id *big.Int) ([]byte, error) {
	return baseRegistrar.abi.Pack("available", id)
}

// UnpackAvailable is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x96e494e8.
//
// Solidity: function available(uint256 id) view returns(bool)
func (baseRegistrar *BaseRegistrar) UnpackAvailable(data []byte) (bool, error) {
	out, err := baseRegistrar.abi.Unpack("available", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (baseRegistrar *BaseRegistrar) PackBalanceOf(owner common.Address) []byte {
	enc, err := baseRegistrar.abi.Pack("balanceOf", owner)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (baseRegistrar *BaseRegistrar) TryPackBalanceOf(owner common.Address) ([]byte, error) {
	return baseRegistrar.abi.Pack("balanceOf", owner)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (baseRegistrar *BaseRegistrar) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := baseRegistrar.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackBaseNode is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xddf7fcb0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function baseNode() view returns(bytes32)
func (baseRegistrar *BaseRegistrar) PackBaseNode() []byte {
	enc, err := baseRegistrar.abi.Pack("baseNode")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBaseNode is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xddf7fcb0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function baseNode() view returns(bytes32)
func (baseRegistrar *BaseRegistrar) TryPackBaseNode() ([]byte, error) {
	return baseRegistrar.abi.Pack("baseNode")
}

// UnpackBaseNode is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xddf7fcb0.
//
// Solidity: function baseNode() view returns(bytes32)
func (baseRegistrar *BaseRegistrar) UnpackBaseNode(data []byte) ([32]byte, error) {
	out, err := baseRegistrar.abi.Unpack("baseNode", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackControllers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xda8c229e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function controllers(address ) view returns(bool)
func (baseRegistrar *BaseRegistrar) PackControllers(arg0 common.Address) []byte {
	enc, err := baseRegistrar.abi.Pack("controllers", arg0)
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
func (baseRegistrar *BaseRegistrar) TryPackControllers(arg0 common.Address) ([]byte, error) {
	return baseRegistrar.abi.Pack("controllers", arg0)
}

// UnpackControllers is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xda8c229e.
//
// Solidity: function controllers(address ) view returns(bool)
func (baseRegistrar *BaseRegistrar) UnpackControllers(data []byte) (bool, error) {
	out, err := baseRegistrar.abi.Unpack("controllers", data)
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
func (baseRegistrar *BaseRegistrar) PackEns() []byte {
	enc, err := baseRegistrar.abi.Pack("ens")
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
func (baseRegistrar *BaseRegistrar) TryPackEns() ([]byte, error) {
	return baseRegistrar.abi.Pack("ens")
}

// UnpackEns is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3f15457f.
//
// Solidity: function ens() view returns(address)
func (baseRegistrar *BaseRegistrar) UnpackEns(data []byte) (common.Address, error) {
	out, err := baseRegistrar.abi.Unpack("ens", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetApproved is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x081812fc.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getApproved(uint256 tokenId) view returns(address)
func (baseRegistrar *BaseRegistrar) PackGetApproved(tokenId *big.Int) []byte {
	enc, err := baseRegistrar.abi.Pack("getApproved", tokenId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetApproved is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x081812fc.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getApproved(uint256 tokenId) view returns(address)
func (baseRegistrar *BaseRegistrar) TryPackGetApproved(tokenId *big.Int) ([]byte, error) {
	return baseRegistrar.abi.Pack("getApproved", tokenId)
}

// UnpackGetApproved is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x081812fc.
//
// Solidity: function getApproved(uint256 tokenId) view returns(address)
func (baseRegistrar *BaseRegistrar) UnpackGetApproved(data []byte) (common.Address, error) {
	out, err := baseRegistrar.abi.Unpack("getApproved", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackIsApprovedForAll is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe985e9c5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isApprovedForAll(address owner, address operator) view returns(bool)
func (baseRegistrar *BaseRegistrar) PackIsApprovedForAll(owner common.Address, operator common.Address) []byte {
	enc, err := baseRegistrar.abi.Pack("isApprovedForAll", owner, operator)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsApprovedForAll is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe985e9c5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isApprovedForAll(address owner, address operator) view returns(bool)
func (baseRegistrar *BaseRegistrar) TryPackIsApprovedForAll(owner common.Address, operator common.Address) ([]byte, error) {
	return baseRegistrar.abi.Pack("isApprovedForAll", owner, operator)
}

// UnpackIsApprovedForAll is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address owner, address operator) view returns(bool)
func (baseRegistrar *BaseRegistrar) UnpackIsApprovedForAll(data []byte) (bool, error) {
	out, err := baseRegistrar.abi.Unpack("isApprovedForAll", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackIsOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8f32d59b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isOwner() view returns(bool)
func (baseRegistrar *BaseRegistrar) PackIsOwner() []byte {
	enc, err := baseRegistrar.abi.Pack("isOwner")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8f32d59b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isOwner() view returns(bool)
func (baseRegistrar *BaseRegistrar) TryPackIsOwner() ([]byte, error) {
	return baseRegistrar.abi.Pack("isOwner")
}

// UnpackIsOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8f32d59b.
//
// Solidity: function isOwner() view returns(bool)
func (baseRegistrar *BaseRegistrar) UnpackIsOwner(data []byte) (bool, error) {
	out, err := baseRegistrar.abi.Unpack("isOwner", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackNameExpires is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd6e4fa86.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function nameExpires(uint256 id) view returns(uint256)
func (baseRegistrar *BaseRegistrar) PackNameExpires(id *big.Int) []byte {
	enc, err := baseRegistrar.abi.Pack("nameExpires", id)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackNameExpires is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd6e4fa86.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function nameExpires(uint256 id) view returns(uint256)
func (baseRegistrar *BaseRegistrar) TryPackNameExpires(id *big.Int) ([]byte, error) {
	return baseRegistrar.abi.Pack("nameExpires", id)
}

// UnpackNameExpires is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd6e4fa86.
//
// Solidity: function nameExpires(uint256 id) view returns(uint256)
func (baseRegistrar *BaseRegistrar) UnpackNameExpires(data []byte) (*big.Int, error) {
	out, err := baseRegistrar.abi.Unpack("nameExpires", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function owner() view returns(address)
func (baseRegistrar *BaseRegistrar) PackOwner() []byte {
	enc, err := baseRegistrar.abi.Pack("owner")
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
func (baseRegistrar *BaseRegistrar) TryPackOwner() ([]byte, error) {
	return baseRegistrar.abi.Pack("owner")
}

// UnpackOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (baseRegistrar *BaseRegistrar) UnpackOwner(data []byte) (common.Address, error) {
	out, err := baseRegistrar.abi.Unpack("owner", data)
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
// Solidity: function ownerOf(uint256 tokenId) view returns(address)
func (baseRegistrar *BaseRegistrar) PackOwnerOf(tokenId *big.Int) []byte {
	enc, err := baseRegistrar.abi.Pack("ownerOf", tokenId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOwnerOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6352211e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function ownerOf(uint256 tokenId) view returns(address)
func (baseRegistrar *BaseRegistrar) TryPackOwnerOf(tokenId *big.Int) ([]byte, error) {
	return baseRegistrar.abi.Pack("ownerOf", tokenId)
}

// UnpackOwnerOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6352211e.
//
// Solidity: function ownerOf(uint256 tokenId) view returns(address)
func (baseRegistrar *BaseRegistrar) UnpackOwnerOf(data []byte) (common.Address, error) {
	out, err := baseRegistrar.abi.Unpack("ownerOf", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackPreviousRegistrar is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xab14ec59.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function previousRegistrar() view returns(address)
func (baseRegistrar *BaseRegistrar) PackPreviousRegistrar() []byte {
	enc, err := baseRegistrar.abi.Pack("previousRegistrar")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPreviousRegistrar is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xab14ec59.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function previousRegistrar() view returns(address)
func (baseRegistrar *BaseRegistrar) TryPackPreviousRegistrar() ([]byte, error) {
	return baseRegistrar.abi.Pack("previousRegistrar")
}

// UnpackPreviousRegistrar is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xab14ec59.
//
// Solidity: function previousRegistrar() view returns(address)
func (baseRegistrar *BaseRegistrar) UnpackPreviousRegistrar(data []byte) (common.Address, error) {
	out, err := baseRegistrar.abi.Unpack("previousRegistrar", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackReclaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x28ed4f6c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function reclaim(uint256 id, address owner) returns()
func (baseRegistrar *BaseRegistrar) PackReclaim(id *big.Int, owner common.Address) []byte {
	enc, err := baseRegistrar.abi.Pack("reclaim", id, owner)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackReclaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x28ed4f6c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function reclaim(uint256 id, address owner) returns()
func (baseRegistrar *BaseRegistrar) TryPackReclaim(id *big.Int, owner common.Address) ([]byte, error) {
	return baseRegistrar.abi.Pack("reclaim", id, owner)
}

// PackRegister is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfca247ac.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function register(uint256 id, address owner, uint256 duration) returns(uint256)
func (baseRegistrar *BaseRegistrar) PackRegister(id *big.Int, owner common.Address, duration *big.Int) []byte {
	enc, err := baseRegistrar.abi.Pack("register", id, owner, duration)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRegister is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfca247ac.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function register(uint256 id, address owner, uint256 duration) returns(uint256)
func (baseRegistrar *BaseRegistrar) TryPackRegister(id *big.Int, owner common.Address, duration *big.Int) ([]byte, error) {
	return baseRegistrar.abi.Pack("register", id, owner, duration)
}

// UnpackRegister is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfca247ac.
//
// Solidity: function register(uint256 id, address owner, uint256 duration) returns(uint256)
func (baseRegistrar *BaseRegistrar) UnpackRegister(data []byte) (*big.Int, error) {
	out, err := baseRegistrar.abi.Unpack("register", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackRemoveController is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf6a74ed7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function removeController(address controller) returns()
func (baseRegistrar *BaseRegistrar) PackRemoveController(controller common.Address) []byte {
	enc, err := baseRegistrar.abi.Pack("removeController", controller)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRemoveController is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf6a74ed7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function removeController(address controller) returns()
func (baseRegistrar *BaseRegistrar) TryPackRemoveController(controller common.Address) ([]byte, error) {
	return baseRegistrar.abi.Pack("removeController", controller)
}

// PackRenew is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc475abff.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function renew(uint256 id, uint256 duration) returns(uint256)
func (baseRegistrar *BaseRegistrar) PackRenew(id *big.Int, duration *big.Int) []byte {
	enc, err := baseRegistrar.abi.Pack("renew", id, duration)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRenew is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc475abff.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function renew(uint256 id, uint256 duration) returns(uint256)
func (baseRegistrar *BaseRegistrar) TryPackRenew(id *big.Int, duration *big.Int) ([]byte, error) {
	return baseRegistrar.abi.Pack("renew", id, duration)
}

// UnpackRenew is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc475abff.
//
// Solidity: function renew(uint256 id, uint256 duration) returns(uint256)
func (baseRegistrar *BaseRegistrar) UnpackRenew(data []byte) (*big.Int, error) {
	out, err := baseRegistrar.abi.Unpack("renew", data)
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
func (baseRegistrar *BaseRegistrar) PackRenounceOwnership() []byte {
	enc, err := baseRegistrar.abi.Pack("renounceOwnership")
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
func (baseRegistrar *BaseRegistrar) TryPackRenounceOwnership() ([]byte, error) {
	return baseRegistrar.abi.Pack("renounceOwnership")
}

// PackSafeTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x42842e0e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId) returns()
func (baseRegistrar *BaseRegistrar) PackSafeTransferFrom(from common.Address, to common.Address, tokenId *big.Int) []byte {
	enc, err := baseRegistrar.abi.Pack("safeTransferFrom", from, to, tokenId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSafeTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x42842e0e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId) returns()
func (baseRegistrar *BaseRegistrar) TryPackSafeTransferFrom(from common.Address, to common.Address, tokenId *big.Int) ([]byte, error) {
	return baseRegistrar.abi.Pack("safeTransferFrom", from, to, tokenId)
}

// PackSafeTransferFrom0 is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb88d4fde.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId, bytes _data) returns()
func (baseRegistrar *BaseRegistrar) PackSafeTransferFrom0(from common.Address, to common.Address, tokenId *big.Int, data []byte) []byte {
	enc, err := baseRegistrar.abi.Pack("safeTransferFrom0", from, to, tokenId, data)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSafeTransferFrom0 is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb88d4fde.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId, bytes _data) returns()
func (baseRegistrar *BaseRegistrar) TryPackSafeTransferFrom0(from common.Address, to common.Address, tokenId *big.Int, data []byte) ([]byte, error) {
	return baseRegistrar.abi.Pack("safeTransferFrom0", from, to, tokenId, data)
}

// PackSetApprovalForAll is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa22cb465.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setApprovalForAll(address to, bool approved) returns()
func (baseRegistrar *BaseRegistrar) PackSetApprovalForAll(to common.Address, approved bool) []byte {
	enc, err := baseRegistrar.abi.Pack("setApprovalForAll", to, approved)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetApprovalForAll is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa22cb465.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setApprovalForAll(address to, bool approved) returns()
func (baseRegistrar *BaseRegistrar) TryPackSetApprovalForAll(to common.Address, approved bool) ([]byte, error) {
	return baseRegistrar.abi.Pack("setApprovalForAll", to, approved)
}

// PackSetResolver is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e543b26.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setResolver(address resolver) returns()
func (baseRegistrar *BaseRegistrar) PackSetResolver(resolver common.Address) []byte {
	enc, err := baseRegistrar.abi.Pack("setResolver", resolver)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetResolver is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e543b26.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setResolver(address resolver) returns()
func (baseRegistrar *BaseRegistrar) TryPackSetResolver(resolver common.Address) ([]byte, error) {
	return baseRegistrar.abi.Pack("setResolver", resolver)
}

// PackSupportsInterface is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x01ffc9a7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function supportsInterface(bytes4 interfaceID) view returns(bool)
func (baseRegistrar *BaseRegistrar) PackSupportsInterface(interfaceID [4]byte) []byte {
	enc, err := baseRegistrar.abi.Pack("supportsInterface", interfaceID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSupportsInterface is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x01ffc9a7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function supportsInterface(bytes4 interfaceID) view returns(bool)
func (baseRegistrar *BaseRegistrar) TryPackSupportsInterface(interfaceID [4]byte) ([]byte, error) {
	return baseRegistrar.abi.Pack("supportsInterface", interfaceID)
}

// UnpackSupportsInterface is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceID) view returns(bool)
func (baseRegistrar *BaseRegistrar) UnpackSupportsInterface(data []byte) (bool, error) {
	out, err := baseRegistrar.abi.Unpack("supportsInterface", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b872dd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transferFrom(address from, address to, uint256 tokenId) returns()
func (baseRegistrar *BaseRegistrar) PackTransferFrom(from common.Address, to common.Address, tokenId *big.Int) []byte {
	enc, err := baseRegistrar.abi.Pack("transferFrom", from, to, tokenId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b872dd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transferFrom(address from, address to, uint256 tokenId) returns()
func (baseRegistrar *BaseRegistrar) TryPackTransferFrom(from common.Address, to common.Address, tokenId *big.Int) ([]byte, error) {
	return baseRegistrar.abi.Pack("transferFrom", from, to, tokenId)
}

// PackTransferOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf2fde38b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (baseRegistrar *BaseRegistrar) PackTransferOwnership(newOwner common.Address) []byte {
	enc, err := baseRegistrar.abi.Pack("transferOwnership", newOwner)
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
func (baseRegistrar *BaseRegistrar) TryPackTransferOwnership(newOwner common.Address) ([]byte, error) {
	return baseRegistrar.abi.Pack("transferOwnership", newOwner)
}

// PackTransferPeriodEnds is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4ae05da7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transferPeriodEnds() view returns(uint256)
func (baseRegistrar *BaseRegistrar) PackTransferPeriodEnds() []byte {
	enc, err := baseRegistrar.abi.Pack("transferPeriodEnds")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransferPeriodEnds is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4ae05da7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transferPeriodEnds() view returns(uint256)
func (baseRegistrar *BaseRegistrar) TryPackTransferPeriodEnds() ([]byte, error) {
	return baseRegistrar.abi.Pack("transferPeriodEnds")
}

// UnpackTransferPeriodEnds is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4ae05da7.
//
// Solidity: function transferPeriodEnds() view returns(uint256)
func (baseRegistrar *BaseRegistrar) UnpackTransferPeriodEnds(data []byte) (*big.Int, error) {
	out, err := baseRegistrar.abi.Unpack("transferPeriodEnds", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// BaseRegistrarApproval represents a Approval event raised by the BaseRegistrar contract.
type BaseRegistrarApproval struct {
	Owner    common.Address
	Approved common.Address
	TokenId  *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const BaseRegistrarApprovalEventName = "Approval"

// ContractEventName returns the user-defined event name.
func (BaseRegistrarApproval) ContractEventName() string {
	return BaseRegistrarApprovalEventName
}

// UnpackApprovalEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Approval(address indexed owner, address indexed approved, uint256 indexed tokenId)
func (baseRegistrar *BaseRegistrar) UnpackApprovalEvent(log *types.Log) (*BaseRegistrarApproval, error) {
	event := "Approval"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != baseRegistrar.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(BaseRegistrarApproval)
	if len(log.Data) > 0 {
		if err := baseRegistrar.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseRegistrar.abi.Events[event].Inputs {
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

// BaseRegistrarApprovalForAll represents a ApprovalForAll event raised by the BaseRegistrar contract.
type BaseRegistrarApprovalForAll struct {
	Owner    common.Address
	Operator common.Address
	Approved bool
	Raw      *types.Log // Blockchain specific contextual infos
}

const BaseRegistrarApprovalForAllEventName = "ApprovalForAll"

// ContractEventName returns the user-defined event name.
func (BaseRegistrarApprovalForAll) ContractEventName() string {
	return BaseRegistrarApprovalForAllEventName
}

// UnpackApprovalForAllEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ApprovalForAll(address indexed owner, address indexed operator, bool approved)
func (baseRegistrar *BaseRegistrar) UnpackApprovalForAllEvent(log *types.Log) (*BaseRegistrarApprovalForAll, error) {
	event := "ApprovalForAll"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != baseRegistrar.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(BaseRegistrarApprovalForAll)
	if len(log.Data) > 0 {
		if err := baseRegistrar.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseRegistrar.abi.Events[event].Inputs {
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

// BaseRegistrarControllerAdded represents a ControllerAdded event raised by the BaseRegistrar contract.
type BaseRegistrarControllerAdded struct {
	Controller common.Address
	Raw        *types.Log // Blockchain specific contextual infos
}

const BaseRegistrarControllerAddedEventName = "ControllerAdded"

// ContractEventName returns the user-defined event name.
func (BaseRegistrarControllerAdded) ContractEventName() string {
	return BaseRegistrarControllerAddedEventName
}

// UnpackControllerAddedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ControllerAdded(address indexed controller)
func (baseRegistrar *BaseRegistrar) UnpackControllerAddedEvent(log *types.Log) (*BaseRegistrarControllerAdded, error) {
	event := "ControllerAdded"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != baseRegistrar.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(BaseRegistrarControllerAdded)
	if len(log.Data) > 0 {
		if err := baseRegistrar.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseRegistrar.abi.Events[event].Inputs {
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

// BaseRegistrarControllerRemoved represents a ControllerRemoved event raised by the BaseRegistrar contract.
type BaseRegistrarControllerRemoved struct {
	Controller common.Address
	Raw        *types.Log // Blockchain specific contextual infos
}

const BaseRegistrarControllerRemovedEventName = "ControllerRemoved"

// ContractEventName returns the user-defined event name.
func (BaseRegistrarControllerRemoved) ContractEventName() string {
	return BaseRegistrarControllerRemovedEventName
}

// UnpackControllerRemovedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ControllerRemoved(address indexed controller)
func (baseRegistrar *BaseRegistrar) UnpackControllerRemovedEvent(log *types.Log) (*BaseRegistrarControllerRemoved, error) {
	event := "ControllerRemoved"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != baseRegistrar.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(BaseRegistrarControllerRemoved)
	if len(log.Data) > 0 {
		if err := baseRegistrar.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseRegistrar.abi.Events[event].Inputs {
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

// BaseRegistrarNameMigrated represents a NameMigrated event raised by the BaseRegistrar contract.
type BaseRegistrarNameMigrated struct {
	Id      *big.Int
	Owner   common.Address
	Expires *big.Int
	Raw     *types.Log // Blockchain specific contextual infos
}

const BaseRegistrarNameMigratedEventName = "NameMigrated"

// ContractEventName returns the user-defined event name.
func (BaseRegistrarNameMigrated) ContractEventName() string {
	return BaseRegistrarNameMigratedEventName
}

// UnpackNameMigratedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event NameMigrated(uint256 indexed id, address indexed owner, uint256 expires)
func (baseRegistrar *BaseRegistrar) UnpackNameMigratedEvent(log *types.Log) (*BaseRegistrarNameMigrated, error) {
	event := "NameMigrated"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != baseRegistrar.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(BaseRegistrarNameMigrated)
	if len(log.Data) > 0 {
		if err := baseRegistrar.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseRegistrar.abi.Events[event].Inputs {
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

// BaseRegistrarNameRegistered represents a NameRegistered event raised by the BaseRegistrar contract.
type BaseRegistrarNameRegistered struct {
	Id      *big.Int
	Owner   common.Address
	Expires *big.Int
	Raw     *types.Log // Blockchain specific contextual infos
}

const BaseRegistrarNameRegisteredEventName = "NameRegistered"

// ContractEventName returns the user-defined event name.
func (BaseRegistrarNameRegistered) ContractEventName() string {
	return BaseRegistrarNameRegisteredEventName
}

// UnpackNameRegisteredEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event NameRegistered(uint256 indexed id, address indexed owner, uint256 expires)
func (baseRegistrar *BaseRegistrar) UnpackNameRegisteredEvent(log *types.Log) (*BaseRegistrarNameRegistered, error) {
	event := "NameRegistered"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != baseRegistrar.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(BaseRegistrarNameRegistered)
	if len(log.Data) > 0 {
		if err := baseRegistrar.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseRegistrar.abi.Events[event].Inputs {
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

// BaseRegistrarNameRenewed represents a NameRenewed event raised by the BaseRegistrar contract.
type BaseRegistrarNameRenewed struct {
	Id      *big.Int
	Expires *big.Int
	Raw     *types.Log // Blockchain specific contextual infos
}

const BaseRegistrarNameRenewedEventName = "NameRenewed"

// ContractEventName returns the user-defined event name.
func (BaseRegistrarNameRenewed) ContractEventName() string {
	return BaseRegistrarNameRenewedEventName
}

// UnpackNameRenewedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event NameRenewed(uint256 indexed id, uint256 expires)
func (baseRegistrar *BaseRegistrar) UnpackNameRenewedEvent(log *types.Log) (*BaseRegistrarNameRenewed, error) {
	event := "NameRenewed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != baseRegistrar.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(BaseRegistrarNameRenewed)
	if len(log.Data) > 0 {
		if err := baseRegistrar.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseRegistrar.abi.Events[event].Inputs {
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

// BaseRegistrarOwnershipTransferred represents a OwnershipTransferred event raised by the BaseRegistrar contract.
type BaseRegistrarOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           *types.Log // Blockchain specific contextual infos
}

const BaseRegistrarOwnershipTransferredEventName = "OwnershipTransferred"

// ContractEventName returns the user-defined event name.
func (BaseRegistrarOwnershipTransferred) ContractEventName() string {
	return BaseRegistrarOwnershipTransferredEventName
}

// UnpackOwnershipTransferredEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (baseRegistrar *BaseRegistrar) UnpackOwnershipTransferredEvent(log *types.Log) (*BaseRegistrarOwnershipTransferred, error) {
	event := "OwnershipTransferred"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != baseRegistrar.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(BaseRegistrarOwnershipTransferred)
	if len(log.Data) > 0 {
		if err := baseRegistrar.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseRegistrar.abi.Events[event].Inputs {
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

// BaseRegistrarTransfer represents a Transfer event raised by the BaseRegistrar contract.
type BaseRegistrarTransfer struct {
	From    common.Address
	To      common.Address
	TokenId *big.Int
	Raw     *types.Log // Blockchain specific contextual infos
}

const BaseRegistrarTransferEventName = "Transfer"

// ContractEventName returns the user-defined event name.
func (BaseRegistrarTransfer) ContractEventName() string {
	return BaseRegistrarTransferEventName
}

// UnpackTransferEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 indexed tokenId)
func (baseRegistrar *BaseRegistrar) UnpackTransferEvent(log *types.Log) (*BaseRegistrarTransfer, error) {
	event := "Transfer"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != baseRegistrar.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(BaseRegistrarTransfer)
	if len(log.Data) > 0 {
		if err := baseRegistrar.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseRegistrar.abi.Events[event].Inputs {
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
