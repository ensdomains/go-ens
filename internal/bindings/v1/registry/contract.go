// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package registry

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

// ENSRegistryMetaData contains all meta data concerning the ENSRegistry contract.
var ENSRegistryMetaData = bind.MetaData{
	ABI: "[{\"constant\":true,\"inputs\":[{\"name\":\"node\",\"type\":\"bytes32\"}],\"name\":\"resolver\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"node\",\"type\":\"bytes32\"}],\"name\":\"owner\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"node\",\"type\":\"bytes32\"},{\"name\":\"label\",\"type\":\"bytes32\"},{\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"setSubnodeOwner\",\"outputs\":[],\"payable\":false,\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"node\",\"type\":\"bytes32\"},{\"name\":\"label\",\"type\":\"bytes32\"},{\"name\":\"owner\",\"type\":\"address\"},{\"name\":\"resolver\",\"type\":\"address\"},{\"name\":\"ttl\",\"type\":\"uint64\"}],\"name\":\"setSubnodeRecord\",\"outputs\":[],\"payable\":false,\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"node\",\"type\":\"bytes32\"},{\"name\":\"ttl\",\"type\":\"uint64\"}],\"name\":\"setTTL\",\"outputs\":[],\"payable\":false,\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"node\",\"type\":\"bytes32\"}],\"name\":\"ttl\",\"outputs\":[{\"name\":\"\",\"type\":\"uint64\"}],\"payable\":false,\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"node\",\"type\":\"bytes32\"},{\"name\":\"resolver\",\"type\":\"address\"}],\"name\":\"setResolver\",\"outputs\":[],\"payable\":false,\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"node\",\"type\":\"bytes32\"},{\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"setOwner\",\"outputs\":[],\"payable\":false,\"type\":\"function\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"node\",\"type\":\"bytes32\"},{\"indexed\":false,\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"node\",\"type\":\"bytes32\"},{\"indexed\":true,\"name\":\"label\",\"type\":\"bytes32\"},{\"indexed\":false,\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"NewOwner\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"node\",\"type\":\"bytes32\"},{\"indexed\":false,\"name\":\"resolver\",\"type\":\"address\"}],\"name\":\"NewResolver\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"node\",\"type\":\"bytes32\"},{\"indexed\":false,\"name\":\"ttl\",\"type\":\"uint64\"}],\"name\":\"NewTTL\",\"type\":\"event\"}]",
	ID:  "ENSRegistry",
}

// ENSRegistry is an auto generated Go binding around an Ethereum contract.
type ENSRegistry struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *ENSRegistry) GetABI() abi.ABI {
	return c.abi
}

// NewENSRegistry creates a new instance of ENSRegistry.
func NewENSRegistry() *ENSRegistry {
	parsed, err := ENSRegistryMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ENSRegistry{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ENSRegistry) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x02571be3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function owner(bytes32 node) returns(address)
func (eNSRegistry *ENSRegistry) PackOwner(node [32]byte) []byte {
	enc, err := eNSRegistry.abi.Pack("owner", node)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x02571be3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function owner(bytes32 node) returns(address)
func (eNSRegistry *ENSRegistry) TryPackOwner(node [32]byte) ([]byte, error) {
	return eNSRegistry.abi.Pack("owner", node)
}

// UnpackOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x02571be3.
//
// Solidity: function owner(bytes32 node) returns(address)
func (eNSRegistry *ENSRegistry) UnpackOwner(data []byte) (common.Address, error) {
	out, err := eNSRegistry.abi.Unpack("owner", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackResolver is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0178b8bf.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function resolver(bytes32 node) returns(address)
func (eNSRegistry *ENSRegistry) PackResolver(node [32]byte) []byte {
	enc, err := eNSRegistry.abi.Pack("resolver", node)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackResolver is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0178b8bf.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function resolver(bytes32 node) returns(address)
func (eNSRegistry *ENSRegistry) TryPackResolver(node [32]byte) ([]byte, error) {
	return eNSRegistry.abi.Pack("resolver", node)
}

// UnpackResolver is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0178b8bf.
//
// Solidity: function resolver(bytes32 node) returns(address)
func (eNSRegistry *ENSRegistry) UnpackResolver(data []byte) (common.Address, error) {
	out, err := eNSRegistry.abi.Unpack("resolver", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackSetOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5b0fc9c3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setOwner(bytes32 node, address owner) returns()
func (eNSRegistry *ENSRegistry) PackSetOwner(node [32]byte, owner common.Address) []byte {
	enc, err := eNSRegistry.abi.Pack("setOwner", node, owner)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5b0fc9c3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setOwner(bytes32 node, address owner) returns()
func (eNSRegistry *ENSRegistry) TryPackSetOwner(node [32]byte, owner common.Address) ([]byte, error) {
	return eNSRegistry.abi.Pack("setOwner", node, owner)
}

// PackSetResolver is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1896f70a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setResolver(bytes32 node, address resolver) returns()
func (eNSRegistry *ENSRegistry) PackSetResolver(node [32]byte, resolver common.Address) []byte {
	enc, err := eNSRegistry.abi.Pack("setResolver", node, resolver)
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
func (eNSRegistry *ENSRegistry) TryPackSetResolver(node [32]byte, resolver common.Address) ([]byte, error) {
	return eNSRegistry.abi.Pack("setResolver", node, resolver)
}

// PackSetSubnodeOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x06ab5923.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSubnodeOwner(bytes32 node, bytes32 label, address owner) returns()
func (eNSRegistry *ENSRegistry) PackSetSubnodeOwner(node [32]byte, label [32]byte, owner common.Address) []byte {
	enc, err := eNSRegistry.abi.Pack("setSubnodeOwner", node, label, owner)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetSubnodeOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x06ab5923.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setSubnodeOwner(bytes32 node, bytes32 label, address owner) returns()
func (eNSRegistry *ENSRegistry) TryPackSetSubnodeOwner(node [32]byte, label [32]byte, owner common.Address) ([]byte, error) {
	return eNSRegistry.abi.Pack("setSubnodeOwner", node, label, owner)
}

// PackSetSubnodeRecord is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5ef2c7f0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSubnodeRecord(bytes32 node, bytes32 label, address owner, address resolver, uint64 ttl) returns()
func (eNSRegistry *ENSRegistry) PackSetSubnodeRecord(node [32]byte, label [32]byte, owner common.Address, resolver common.Address, ttl uint64) []byte {
	enc, err := eNSRegistry.abi.Pack("setSubnodeRecord", node, label, owner, resolver, ttl)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetSubnodeRecord is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5ef2c7f0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setSubnodeRecord(bytes32 node, bytes32 label, address owner, address resolver, uint64 ttl) returns()
func (eNSRegistry *ENSRegistry) TryPackSetSubnodeRecord(node [32]byte, label [32]byte, owner common.Address, resolver common.Address, ttl uint64) ([]byte, error) {
	return eNSRegistry.abi.Pack("setSubnodeRecord", node, label, owner, resolver, ttl)
}

// PackSetTTL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x14ab9038.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setTTL(bytes32 node, uint64 ttl) returns()
func (eNSRegistry *ENSRegistry) PackSetTTL(node [32]byte, ttl uint64) []byte {
	enc, err := eNSRegistry.abi.Pack("setTTL", node, ttl)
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
func (eNSRegistry *ENSRegistry) TryPackSetTTL(node [32]byte, ttl uint64) ([]byte, error) {
	return eNSRegistry.abi.Pack("setTTL", node, ttl)
}

// PackTtl is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x16a25cbd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function ttl(bytes32 node) returns(uint64)
func (eNSRegistry *ENSRegistry) PackTtl(node [32]byte) []byte {
	enc, err := eNSRegistry.abi.Pack("ttl", node)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTtl is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x16a25cbd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function ttl(bytes32 node) returns(uint64)
func (eNSRegistry *ENSRegistry) TryPackTtl(node [32]byte) ([]byte, error) {
	return eNSRegistry.abi.Pack("ttl", node)
}

// UnpackTtl is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x16a25cbd.
//
// Solidity: function ttl(bytes32 node) returns(uint64)
func (eNSRegistry *ENSRegistry) UnpackTtl(data []byte) (uint64, error) {
	out, err := eNSRegistry.abi.Unpack("ttl", data)
	if err != nil {
		return *new(uint64), err
	}
	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)
	return out0, nil
}

// ENSRegistryNewOwner represents a NewOwner event raised by the ENSRegistry contract.
type ENSRegistryNewOwner struct {
	Node  [32]byte
	Label [32]byte
	Owner common.Address
	Raw   *types.Log // Blockchain specific contextual infos
}

const ENSRegistryNewOwnerEventName = "NewOwner"

// ContractEventName returns the user-defined event name.
func (ENSRegistryNewOwner) ContractEventName() string {
	return ENSRegistryNewOwnerEventName
}

// UnpackNewOwnerEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event NewOwner(bytes32 indexed node, bytes32 indexed label, address owner)
func (eNSRegistry *ENSRegistry) UnpackNewOwnerEvent(log *types.Log) (*ENSRegistryNewOwner, error) {
	event := "NewOwner"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != eNSRegistry.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(ENSRegistryNewOwner)
	if len(log.Data) > 0 {
		if err := eNSRegistry.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range eNSRegistry.abi.Events[event].Inputs {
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

// ENSRegistryNewResolver represents a NewResolver event raised by the ENSRegistry contract.
type ENSRegistryNewResolver struct {
	Node     [32]byte
	Resolver common.Address
	Raw      *types.Log // Blockchain specific contextual infos
}

const ENSRegistryNewResolverEventName = "NewResolver"

// ContractEventName returns the user-defined event name.
func (ENSRegistryNewResolver) ContractEventName() string {
	return ENSRegistryNewResolverEventName
}

// UnpackNewResolverEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event NewResolver(bytes32 indexed node, address resolver)
func (eNSRegistry *ENSRegistry) UnpackNewResolverEvent(log *types.Log) (*ENSRegistryNewResolver, error) {
	event := "NewResolver"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != eNSRegistry.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(ENSRegistryNewResolver)
	if len(log.Data) > 0 {
		if err := eNSRegistry.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range eNSRegistry.abi.Events[event].Inputs {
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

// ENSRegistryNewTTL represents a NewTTL event raised by the ENSRegistry contract.
type ENSRegistryNewTTL struct {
	Node [32]byte
	Ttl  uint64
	Raw  *types.Log // Blockchain specific contextual infos
}

const ENSRegistryNewTTLEventName = "NewTTL"

// ContractEventName returns the user-defined event name.
func (ENSRegistryNewTTL) ContractEventName() string {
	return ENSRegistryNewTTLEventName
}

// UnpackNewTTLEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event NewTTL(bytes32 indexed node, uint64 ttl)
func (eNSRegistry *ENSRegistry) UnpackNewTTLEvent(log *types.Log) (*ENSRegistryNewTTL, error) {
	event := "NewTTL"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != eNSRegistry.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(ENSRegistryNewTTL)
	if len(log.Data) > 0 {
		if err := eNSRegistry.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range eNSRegistry.abi.Events[event].Inputs {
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

// ENSRegistryTransfer represents a Transfer event raised by the ENSRegistry contract.
type ENSRegistryTransfer struct {
	Node  [32]byte
	Owner common.Address
	Raw   *types.Log // Blockchain specific contextual infos
}

const ENSRegistryTransferEventName = "Transfer"

// ContractEventName returns the user-defined event name.
func (ENSRegistryTransfer) ContractEventName() string {
	return ENSRegistryTransferEventName
}

// UnpackTransferEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Transfer(bytes32 indexed node, address owner)
func (eNSRegistry *ENSRegistry) UnpackTransferEvent(log *types.Log) (*ENSRegistryTransfer, error) {
	event := "Transfer"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != eNSRegistry.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(ENSRegistryTransfer)
	if len(log.Data) > 0 {
		if err := eNSRegistry.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range eNSRegistry.abi.Events[event].Inputs {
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
