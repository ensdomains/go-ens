// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package resolver

import (
	"errors"
	"math/big"

	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Resolver roles (PermissionedResolverLib).
const (
	RoleSetAddress     registry.Role = 0
	RoleSetText        registry.Role = 1
	RoleSetContenthash registry.Role = 2
	RoleSetABI         registry.Role = 3
	RoleSetInterface   registry.Role = 4
	RoleSetName        registry.Role = 5
	RoleSetData        registry.Role = 6
	RoleLink           registry.Role = 7
	RoleCanName        registry.Role = 30
	RoleUpgrade        registry.Role = 31
)

// AllRoles is every regular and admin role.
var AllRoles = registry.AllRoles

// RoleNames renders a set of resolver roles.
func RoleNames(r registry.Roles) string { return r.Format(resolverRoleNames) }

var resolverRoleNames = map[registry.Role]string{
	RoleSetAddress: "SET_ADDRESS", RoleSetText: "SET_TEXT", RoleSetContenthash: "SET_CONTENTHASH",
	RoleSetABI: "SET_ABI", RoleSetInterface: "SET_INTERFACE", RoleSetName: "SET_NAME",
	RoleSetData: "SET_DATA", RoleLink: "LINK", RoleCanName: "CAN_NAME", RoleUpgrade: "UPGRADE",
}

// setterKind identifies which PermissionedResolver setter a scope covers.
type setterKind int

const (
	setterAddress   setterKind = iota + 1 // setAddress(coinType)
	setterText                            // setText(key)
	setterData                            // setData(key)
	setterABI                             // setABI(contentType)
	setterInterface                       // setInterface(interfaceId)
)

// SetterScope is a scoped resolver permission: one setter, limited to one
// argument. Build one with AddressScope, TextScope, DataScope, ABIScope or
// InterfaceScope. The contenthash, name and link roles have no scope and
// are granted on the root resource.
type SetterScope struct {
	kind        setterKind
	coinType    uint64
	key         string
	contentType uint64
	interfaceID [4]byte
}

// AddressScope covers setAddress for one coin type.
func AddressScope(coinType uint64) SetterScope {
	return SetterScope{kind: setterAddress, coinType: coinType}
}

// TextScope covers setText for one key.
func TextScope(key string) SetterScope { return SetterScope{kind: setterText, key: key} }

// DataScope covers setData for one key.
func DataScope(key string) SetterScope { return SetterScope{kind: setterData, key: key} }

// ABIScope covers setABI for one content type.
func ABIScope(contentType uint64) SetterScope {
	return SetterScope{kind: setterABI, contentType: contentType}
}

// InterfaceScope covers setInterface for one interface id.
func InterfaceScope(interfaceID [4]byte) SetterScope {
	return SetterScope{kind: setterInterface, interfaceID: interfaceID}
}

// Role returns the role the scope corresponds to.
func (s SetterScope) Role() registry.Role {
	switch s.kind {
	case setterAddress:
		return RoleSetAddress
	case setterText:
		return RoleSetText
	case setterData:
		return RoleSetData
	case setterABI:
		return RoleSetABI
	case setterInterface:
	}
	return RoleSetInterface
}

// Resource returns the EAC resource id of the scope, as
// PermissionedResolverLib derives it: keccak256 of the 32-byte word for
// numeric arguments, of the UTF-8 key for strings, of the 4 bytes for
// interface ids.
func (s SetterScope) Resource() *big.Int {
	var h []byte
	switch s.kind {
	case setterAddress:
		h = crypto.Keccak256(common.LeftPadBytes(new(big.Int).SetUint64(s.coinType).Bytes(), 32))
	case setterABI:
		h = crypto.Keccak256(common.LeftPadBytes(new(big.Int).SetUint64(s.contentType).Bytes(), 32))
	case setterText, setterData:
		h = crypto.Keccak256([]byte(s.key))
	case setterInterface:
		h = crypto.Keccak256(s.interfaceID[:])
	}
	return new(big.Int).SetBytes(h)
}

var errEmptyScope = errors.New("ens: empty setter scope; build one with AddressScope, TextScope, DataScope, ABIScope or InterfaceScope")

// EncodeSetter returns the calldata grantSetterRoles expects: the setter
// with a placeholder name (0x00) and an empty value.
func (s SetterScope) EncodeSetter() ([]byte, error) {
	placeholder := []byte{0}
	switch s.kind {
	case setterAddress:
		return resolverBinding.TryPackSetAddress(placeholder, new(big.Int).SetUint64(s.coinType), []byte{})
	case setterText:
		return resolverBinding.TryPackSetText(placeholder, s.key, "")
	case setterData:
		return resolverBinding.TryPackSetData(placeholder, s.key, []byte{})
	case setterABI:
		return resolverBinding.TryPackSetABI(placeholder, new(big.Int).SetUint64(s.contentType), []byte{})
	case setterInterface:
		return resolverBinding.TryPackSetInterface(placeholder, s.interfaceID, common.Address{})
	}
	return nil, errEmptyScope
}

// ABI content types as defined by EIP-205.
const (
	ABIContentTypeJSON     = uint64(1)
	ABIContentTypeZlibJSON = uint64(2)
	ABIContentTypeCBOR     = uint64(4)
	ABIContentTypeURI      = uint64(8)
)
