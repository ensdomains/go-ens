// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package reverseregistrar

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

// ReverseRegistrarMetaData contains all meta data concerning the ReverseRegistrar contract.
var ReverseRegistrarMetaData = bind.MetaData{
	ABI: "[{\"constant\":false,\"inputs\":[{\"name\":\"owner\",\"type\":\"address\"},{\"name\":\"resolver\",\"type\":\"address\"}],\"name\":\"claimWithResolver\",\"outputs\":[{\"name\":\"node\",\"type\":\"bytes32\"}],\"payable\":false,\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"claim\",\"outputs\":[{\"name\":\"node\",\"type\":\"bytes32\"}],\"payable\":false,\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"ens\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"defaultResolver\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"node\",\"outputs\":[{\"name\":\"ret\",\"type\":\"bytes32\"}],\"payable\":false,\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"name\",\"type\":\"string\"}],\"name\":\"setName\",\"outputs\":[{\"name\":\"node\",\"type\":\"bytes32\"}],\"payable\":false,\"type\":\"function\"},{\"inputs\":[{\"name\":\"ensAddr\",\"type\":\"address\"},{\"name\":\"resolverAddr\",\"type\":\"address\"}],\"payable\":false,\"type\":\"constructor\"}]",
	ID:  "ReverseRegistrar",
}

// ReverseRegistrar is an auto generated Go binding around an Ethereum contract.
type ReverseRegistrar struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *ReverseRegistrar) GetABI() abi.ABI {
	return c.abi
}

// NewReverseRegistrar creates a new instance of ReverseRegistrar.
func NewReverseRegistrar() *ReverseRegistrar {
	parsed, err := ReverseRegistrarMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ReverseRegistrar{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ReverseRegistrar) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address ensAddr, address resolverAddr) returns()
func (reverseRegistrar *ReverseRegistrar) PackConstructor(ensAddr common.Address, resolverAddr common.Address) []byte {
	enc, err := reverseRegistrar.abi.Pack("", ensAddr, resolverAddr)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1e83409a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function claim(address owner) returns(bytes32 node)
func (reverseRegistrar *ReverseRegistrar) PackClaim(owner common.Address) []byte {
	enc, err := reverseRegistrar.abi.Pack("claim", owner)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1e83409a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function claim(address owner) returns(bytes32 node)
func (reverseRegistrar *ReverseRegistrar) TryPackClaim(owner common.Address) ([]byte, error) {
	return reverseRegistrar.abi.Pack("claim", owner)
}

// UnpackClaim is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1e83409a.
//
// Solidity: function claim(address owner) returns(bytes32 node)
func (reverseRegistrar *ReverseRegistrar) UnpackClaim(data []byte) ([32]byte, error) {
	out, err := reverseRegistrar.abi.Unpack("claim", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackClaimWithResolver is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0f5a5466.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function claimWithResolver(address owner, address resolver) returns(bytes32 node)
func (reverseRegistrar *ReverseRegistrar) PackClaimWithResolver(owner common.Address, resolver common.Address) []byte {
	enc, err := reverseRegistrar.abi.Pack("claimWithResolver", owner, resolver)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackClaimWithResolver is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0f5a5466.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function claimWithResolver(address owner, address resolver) returns(bytes32 node)
func (reverseRegistrar *ReverseRegistrar) TryPackClaimWithResolver(owner common.Address, resolver common.Address) ([]byte, error) {
	return reverseRegistrar.abi.Pack("claimWithResolver", owner, resolver)
}

// UnpackClaimWithResolver is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0f5a5466.
//
// Solidity: function claimWithResolver(address owner, address resolver) returns(bytes32 node)
func (reverseRegistrar *ReverseRegistrar) UnpackClaimWithResolver(data []byte) ([32]byte, error) {
	out, err := reverseRegistrar.abi.Unpack("claimWithResolver", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackDefaultResolver is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x828eab0e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function defaultResolver() returns(address)
func (reverseRegistrar *ReverseRegistrar) PackDefaultResolver() []byte {
	enc, err := reverseRegistrar.abi.Pack("defaultResolver")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDefaultResolver is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x828eab0e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function defaultResolver() returns(address)
func (reverseRegistrar *ReverseRegistrar) TryPackDefaultResolver() ([]byte, error) {
	return reverseRegistrar.abi.Pack("defaultResolver")
}

// UnpackDefaultResolver is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x828eab0e.
//
// Solidity: function defaultResolver() returns(address)
func (reverseRegistrar *ReverseRegistrar) UnpackDefaultResolver(data []byte) (common.Address, error) {
	out, err := reverseRegistrar.abi.Unpack("defaultResolver", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackEns is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3f15457f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function ens() returns(address)
func (reverseRegistrar *ReverseRegistrar) PackEns() []byte {
	enc, err := reverseRegistrar.abi.Pack("ens")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEns is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3f15457f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function ens() returns(address)
func (reverseRegistrar *ReverseRegistrar) TryPackEns() ([]byte, error) {
	return reverseRegistrar.abi.Pack("ens")
}

// UnpackEns is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3f15457f.
//
// Solidity: function ens() returns(address)
func (reverseRegistrar *ReverseRegistrar) UnpackEns(data []byte) (common.Address, error) {
	out, err := reverseRegistrar.abi.Unpack("ens", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackNode is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbffbe61c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function node(address addr) returns(bytes32 ret)
func (reverseRegistrar *ReverseRegistrar) PackNode(addr common.Address) []byte {
	enc, err := reverseRegistrar.abi.Pack("node", addr)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackNode is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbffbe61c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function node(address addr) returns(bytes32 ret)
func (reverseRegistrar *ReverseRegistrar) TryPackNode(addr common.Address) ([]byte, error) {
	return reverseRegistrar.abi.Pack("node", addr)
}

// UnpackNode is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xbffbe61c.
//
// Solidity: function node(address addr) returns(bytes32 ret)
func (reverseRegistrar *ReverseRegistrar) UnpackNode(data []byte) ([32]byte, error) {
	out, err := reverseRegistrar.abi.Unpack("node", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackSetName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc47f0027.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setName(string name) returns(bytes32 node)
func (reverseRegistrar *ReverseRegistrar) PackSetName(name string) []byte {
	enc, err := reverseRegistrar.abi.Pack("setName", name)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc47f0027.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setName(string name) returns(bytes32 node)
func (reverseRegistrar *ReverseRegistrar) TryPackSetName(name string) ([]byte, error) {
	return reverseRegistrar.abi.Pack("setName", name)
}

// UnpackSetName is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc47f0027.
//
// Solidity: function setName(string name) returns(bytes32 node)
func (reverseRegistrar *ReverseRegistrar) UnpackSetName(data []byte) ([32]byte, error) {
	out, err := reverseRegistrar.abi.Unpack("setName", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}
