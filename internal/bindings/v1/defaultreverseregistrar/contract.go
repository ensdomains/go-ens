// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package defaultreverseregistrar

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

// DefaultReverseRegistrarMetaData contains all meta data concerning the DefaultReverseRegistrar contract.
var DefaultReverseRegistrarMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"InvalidSignature\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SignatureExpired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SignatureExpiryTooHigh\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"controller\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"ControllerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"NameForAddrChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"controllers\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"nameForAddr\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"controller\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"setController\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"setName\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"setNameForAddr\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"signatureExpiry\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"name\":\"setNameForAddrWithSignature\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceID\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "DefaultReverseRegistrar",
}

// DefaultReverseRegistrar is an auto generated Go binding around an Ethereum contract.
type DefaultReverseRegistrar struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *DefaultReverseRegistrar) GetABI() abi.ABI {
	return c.abi
}

// NewDefaultReverseRegistrar creates a new instance of DefaultReverseRegistrar.
func NewDefaultReverseRegistrar() *DefaultReverseRegistrar {
	parsed, err := DefaultReverseRegistrarMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &DefaultReverseRegistrar{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *DefaultReverseRegistrar) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackControllers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xda8c229e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function controllers(address ) view returns(bool)
func (defaultReverseRegistrar *DefaultReverseRegistrar) PackControllers(arg0 common.Address) []byte {
	enc, err := defaultReverseRegistrar.abi.Pack("controllers", arg0)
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
func (defaultReverseRegistrar *DefaultReverseRegistrar) TryPackControllers(arg0 common.Address) ([]byte, error) {
	return defaultReverseRegistrar.abi.Pack("controllers", arg0)
}

// UnpackControllers is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xda8c229e.
//
// Solidity: function controllers(address ) view returns(bool)
func (defaultReverseRegistrar *DefaultReverseRegistrar) UnpackControllers(data []byte) (bool, error) {
	out, err := defaultReverseRegistrar.abi.Unpack("controllers", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackNameForAddr is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4ec3bd23.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function nameForAddr(address addr) view returns(string name)
func (defaultReverseRegistrar *DefaultReverseRegistrar) PackNameForAddr(addr common.Address) []byte {
	enc, err := defaultReverseRegistrar.abi.Pack("nameForAddr", addr)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackNameForAddr is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4ec3bd23.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function nameForAddr(address addr) view returns(string name)
func (defaultReverseRegistrar *DefaultReverseRegistrar) TryPackNameForAddr(addr common.Address) ([]byte, error) {
	return defaultReverseRegistrar.abi.Pack("nameForAddr", addr)
}

// UnpackNameForAddr is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4ec3bd23.
//
// Solidity: function nameForAddr(address addr) view returns(string name)
func (defaultReverseRegistrar *DefaultReverseRegistrar) UnpackNameForAddr(data []byte) (string, error) {
	out, err := defaultReverseRegistrar.abi.Unpack("nameForAddr", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function owner() view returns(address)
func (defaultReverseRegistrar *DefaultReverseRegistrar) PackOwner() []byte {
	enc, err := defaultReverseRegistrar.abi.Pack("owner")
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
func (defaultReverseRegistrar *DefaultReverseRegistrar) TryPackOwner() ([]byte, error) {
	return defaultReverseRegistrar.abi.Pack("owner")
}

// UnpackOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (defaultReverseRegistrar *DefaultReverseRegistrar) UnpackOwner(data []byte) (common.Address, error) {
	out, err := defaultReverseRegistrar.abi.Unpack("owner", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackRenounceOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x715018a6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function renounceOwnership() returns()
func (defaultReverseRegistrar *DefaultReverseRegistrar) PackRenounceOwnership() []byte {
	enc, err := defaultReverseRegistrar.abi.Pack("renounceOwnership")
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
func (defaultReverseRegistrar *DefaultReverseRegistrar) TryPackRenounceOwnership() ([]byte, error) {
	return defaultReverseRegistrar.abi.Pack("renounceOwnership")
}

// PackSetController is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe0dba60f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setController(address controller, bool enabled) returns()
func (defaultReverseRegistrar *DefaultReverseRegistrar) PackSetController(controller common.Address, enabled bool) []byte {
	enc, err := defaultReverseRegistrar.abi.Pack("setController", controller, enabled)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetController is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe0dba60f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setController(address controller, bool enabled) returns()
func (defaultReverseRegistrar *DefaultReverseRegistrar) TryPackSetController(controller common.Address, enabled bool) ([]byte, error) {
	return defaultReverseRegistrar.abi.Pack("setController", controller, enabled)
}

// PackSetName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc47f0027.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setName(string name) returns()
func (defaultReverseRegistrar *DefaultReverseRegistrar) PackSetName(name string) []byte {
	enc, err := defaultReverseRegistrar.abi.Pack("setName", name)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc47f0027.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setName(string name) returns()
func (defaultReverseRegistrar *DefaultReverseRegistrar) TryPackSetName(name string) ([]byte, error) {
	return defaultReverseRegistrar.abi.Pack("setName", name)
}

// PackSetNameForAddr is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc9119941.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setNameForAddr(address addr, string name) returns()
func (defaultReverseRegistrar *DefaultReverseRegistrar) PackSetNameForAddr(addr common.Address, name string) []byte {
	enc, err := defaultReverseRegistrar.abi.Pack("setNameForAddr", addr, name)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetNameForAddr is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc9119941.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setNameForAddr(address addr, string name) returns()
func (defaultReverseRegistrar *DefaultReverseRegistrar) TryPackSetNameForAddr(addr common.Address, name string) ([]byte, error) {
	return defaultReverseRegistrar.abi.Pack("setNameForAddr", addr, name)
}

// PackSetNameForAddrWithSignature is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x012a67bc.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setNameForAddrWithSignature(address addr, uint256 signatureExpiry, string name, bytes signature) returns()
func (defaultReverseRegistrar *DefaultReverseRegistrar) PackSetNameForAddrWithSignature(addr common.Address, signatureExpiry *big.Int, name string, signature []byte) []byte {
	enc, err := defaultReverseRegistrar.abi.Pack("setNameForAddrWithSignature", addr, signatureExpiry, name, signature)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetNameForAddrWithSignature is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x012a67bc.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setNameForAddrWithSignature(address addr, uint256 signatureExpiry, string name, bytes signature) returns()
func (defaultReverseRegistrar *DefaultReverseRegistrar) TryPackSetNameForAddrWithSignature(addr common.Address, signatureExpiry *big.Int, name string, signature []byte) ([]byte, error) {
	return defaultReverseRegistrar.abi.Pack("setNameForAddrWithSignature", addr, signatureExpiry, name, signature)
}

// PackSupportsInterface is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x01ffc9a7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function supportsInterface(bytes4 interfaceID) view returns(bool)
func (defaultReverseRegistrar *DefaultReverseRegistrar) PackSupportsInterface(interfaceID [4]byte) []byte {
	enc, err := defaultReverseRegistrar.abi.Pack("supportsInterface", interfaceID)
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
func (defaultReverseRegistrar *DefaultReverseRegistrar) TryPackSupportsInterface(interfaceID [4]byte) ([]byte, error) {
	return defaultReverseRegistrar.abi.Pack("supportsInterface", interfaceID)
}

// UnpackSupportsInterface is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceID) view returns(bool)
func (defaultReverseRegistrar *DefaultReverseRegistrar) UnpackSupportsInterface(data []byte) (bool, error) {
	out, err := defaultReverseRegistrar.abi.Unpack("supportsInterface", data)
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
func (defaultReverseRegistrar *DefaultReverseRegistrar) PackTransferOwnership(newOwner common.Address) []byte {
	enc, err := defaultReverseRegistrar.abi.Pack("transferOwnership", newOwner)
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
func (defaultReverseRegistrar *DefaultReverseRegistrar) TryPackTransferOwnership(newOwner common.Address) ([]byte, error) {
	return defaultReverseRegistrar.abi.Pack("transferOwnership", newOwner)
}

// DefaultReverseRegistrarControllerChanged represents a ControllerChanged event raised by the DefaultReverseRegistrar contract.
type DefaultReverseRegistrarControllerChanged struct {
	Controller common.Address
	Enabled    bool
	Raw        *types.Log // Blockchain specific contextual infos
}

const DefaultReverseRegistrarControllerChangedEventName = "ControllerChanged"

// ContractEventName returns the user-defined event name.
func (DefaultReverseRegistrarControllerChanged) ContractEventName() string {
	return DefaultReverseRegistrarControllerChangedEventName
}

// UnpackControllerChangedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ControllerChanged(address indexed controller, bool enabled)
func (defaultReverseRegistrar *DefaultReverseRegistrar) UnpackControllerChangedEvent(log *types.Log) (*DefaultReverseRegistrarControllerChanged, error) {
	event := "ControllerChanged"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != defaultReverseRegistrar.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(DefaultReverseRegistrarControllerChanged)
	if len(log.Data) > 0 {
		if err := defaultReverseRegistrar.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range defaultReverseRegistrar.abi.Events[event].Inputs {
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

// DefaultReverseRegistrarNameForAddrChanged represents a NameForAddrChanged event raised by the DefaultReverseRegistrar contract.
type DefaultReverseRegistrarNameForAddrChanged struct {
	Addr common.Address
	Name string
	Raw  *types.Log // Blockchain specific contextual infos
}

const DefaultReverseRegistrarNameForAddrChangedEventName = "NameForAddrChanged"

// ContractEventName returns the user-defined event name.
func (DefaultReverseRegistrarNameForAddrChanged) ContractEventName() string {
	return DefaultReverseRegistrarNameForAddrChangedEventName
}

// UnpackNameForAddrChangedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event NameForAddrChanged(address indexed addr, string name)
func (defaultReverseRegistrar *DefaultReverseRegistrar) UnpackNameForAddrChangedEvent(log *types.Log) (*DefaultReverseRegistrarNameForAddrChanged, error) {
	event := "NameForAddrChanged"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != defaultReverseRegistrar.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(DefaultReverseRegistrarNameForAddrChanged)
	if len(log.Data) > 0 {
		if err := defaultReverseRegistrar.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range defaultReverseRegistrar.abi.Events[event].Inputs {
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

// DefaultReverseRegistrarOwnershipTransferred represents a OwnershipTransferred event raised by the DefaultReverseRegistrar contract.
type DefaultReverseRegistrarOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           *types.Log // Blockchain specific contextual infos
}

const DefaultReverseRegistrarOwnershipTransferredEventName = "OwnershipTransferred"

// ContractEventName returns the user-defined event name.
func (DefaultReverseRegistrarOwnershipTransferred) ContractEventName() string {
	return DefaultReverseRegistrarOwnershipTransferredEventName
}

// UnpackOwnershipTransferredEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (defaultReverseRegistrar *DefaultReverseRegistrar) UnpackOwnershipTransferredEvent(log *types.Log) (*DefaultReverseRegistrarOwnershipTransferred, error) {
	event := "OwnershipTransferred"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != defaultReverseRegistrar.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(DefaultReverseRegistrarOwnershipTransferred)
	if len(log.Data) > 0 {
		if err := defaultReverseRegistrar.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range defaultReverseRegistrar.abi.Events[event].Inputs {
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
func (defaultReverseRegistrar *DefaultReverseRegistrar) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], defaultReverseRegistrar.abi.Errors["InvalidSignature"].ID.Bytes()[:4]) {
		return defaultReverseRegistrar.UnpackInvalidSignatureError(raw[4:])
	}
	if bytes.Equal(raw[:4], defaultReverseRegistrar.abi.Errors["SignatureExpired"].ID.Bytes()[:4]) {
		return defaultReverseRegistrar.UnpackSignatureExpiredError(raw[4:])
	}
	if bytes.Equal(raw[:4], defaultReverseRegistrar.abi.Errors["SignatureExpiryTooHigh"].ID.Bytes()[:4]) {
		return defaultReverseRegistrar.UnpackSignatureExpiryTooHighError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// DefaultReverseRegistrarInvalidSignature represents a InvalidSignature error raised by the DefaultReverseRegistrar contract.
type DefaultReverseRegistrarInvalidSignature struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidSignature()
func DefaultReverseRegistrarInvalidSignatureErrorID() common.Hash {
	return common.HexToHash("0x8baa579fce362245063d36f11747a89dd489c54795634fc673cc0e0db51fedc5")
}

// UnpackInvalidSignatureError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidSignature()
func (defaultReverseRegistrar *DefaultReverseRegistrar) UnpackInvalidSignatureError(raw []byte) (*DefaultReverseRegistrarInvalidSignature, error) {
	out := new(DefaultReverseRegistrarInvalidSignature)
	if err := defaultReverseRegistrar.abi.UnpackIntoInterface(out, "InvalidSignature", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// DefaultReverseRegistrarSignatureExpired represents a SignatureExpired error raised by the DefaultReverseRegistrar contract.
type DefaultReverseRegistrarSignatureExpired struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error SignatureExpired()
func DefaultReverseRegistrarSignatureExpiredErrorID() common.Hash {
	return common.HexToHash("0x0819bdcd8da3b255f8b8bf8497982cf672847d37ad445f8f2edca874c1fcb6a3")
}

// UnpackSignatureExpiredError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error SignatureExpired()
func (defaultReverseRegistrar *DefaultReverseRegistrar) UnpackSignatureExpiredError(raw []byte) (*DefaultReverseRegistrarSignatureExpired, error) {
	out := new(DefaultReverseRegistrarSignatureExpired)
	if err := defaultReverseRegistrar.abi.UnpackIntoInterface(out, "SignatureExpired", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// DefaultReverseRegistrarSignatureExpiryTooHigh represents a SignatureExpiryTooHigh error raised by the DefaultReverseRegistrar contract.
type DefaultReverseRegistrarSignatureExpiryTooHigh struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error SignatureExpiryTooHigh()
func DefaultReverseRegistrarSignatureExpiryTooHighErrorID() common.Hash {
	return common.HexToHash("0x5e4989ee981a811a6357f9cde2174508086bebe2976ef0b56672e1cda98fe9d3")
}

// UnpackSignatureExpiryTooHighError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error SignatureExpiryTooHigh()
func (defaultReverseRegistrar *DefaultReverseRegistrar) UnpackSignatureExpiryTooHighError(raw []byte) (*DefaultReverseRegistrarSignatureExpiryTooHigh, error) {
	out := new(DefaultReverseRegistrarSignatureExpiryTooHigh)
	if err := defaultReverseRegistrar.abi.UnpackIntoInterface(out, "SignatureExpiryTooHigh", raw); err != nil {
		return nil, err
	}
	return out, nil
}
