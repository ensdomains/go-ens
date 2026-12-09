// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package resolver

import (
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

// SetterKind identifies which PermissionedResolver setter a scope covers.
type SetterKind int

// Setter kinds that accept scoped (per-argument) roles.
const (
	SetterAddress   SetterKind = iota // setAddress(coinType)
	SetterText                        // setText(key)
	SetterData                        // setData(key)
	SetterABI                         // setABI(contentType)
	SetterInterface                   // setInterface(interfaceId)
)

// SetterScope describes a scoped resolver permission: a setter plus the
// argument it is limited to. Contenthash, name and link roles have no
// scope and must be granted on the root resource.
type SetterScope struct {
	Kind        SetterKind
	CoinType    uint64 // SetterAddress
	Key         string // SetterText, SetterData
	ContentType uint64 // SetterABI
	InterfaceID [4]byte
}

// Role returns the role the scope corresponds to.
func (s SetterScope) Role() registry.Role {
	switch s.Kind {
	case SetterAddress:
		return RoleSetAddress
	case SetterText:
		return RoleSetText
	case SetterData:
		return RoleSetData
	case SetterABI:
		return RoleSetABI
	case SetterInterface:
		return RoleSetInterface
	default:
		return RoleSetInterface
	}
}

// Resource returns the EAC resource id of the scope, as
// PermissionedResolverLib derives it: keccak256 of the 32-byte word for
// numeric arguments, of the UTF-8 key for strings, of the 4 bytes for
// interface ids.
func (s SetterScope) Resource() *big.Int {
	var h []byte
	switch s.Kind {
	case SetterAddress:
		h = crypto.Keccak256(common.LeftPadBytes(new(big.Int).SetUint64(s.CoinType).Bytes(), 32))
	case SetterABI:
		h = crypto.Keccak256(common.LeftPadBytes(new(big.Int).SetUint64(s.ContentType).Bytes(), 32))
	case SetterText, SetterData:
		h = crypto.Keccak256([]byte(s.Key))
	case SetterInterface:
		h = crypto.Keccak256(s.InterfaceID[:])
	default:
		h = crypto.Keccak256(s.InterfaceID[:])
	}
	return new(big.Int).SetBytes(h)
}

// EncodeSetter returns the calldata grantSetterRoles expects: the setter
// with a placeholder name (0x00) and an empty value.
func (s SetterScope) EncodeSetter() ([]byte, error) {
	placeholder := []byte{0}
	switch s.Kind {
	case SetterAddress:
		return resolverBinding.TryPackSetAddress(placeholder, new(big.Int).SetUint64(s.CoinType), []byte{})
	case SetterText:
		return resolverBinding.TryPackSetText(placeholder, s.Key, "")
	case SetterData:
		return resolverBinding.TryPackSetData(placeholder, s.Key, []byte{})
	case SetterABI:
		return resolverBinding.TryPackSetABI(placeholder, new(big.Int).SetUint64(s.ContentType), []byte{})
	case SetterInterface:
		return resolverBinding.TryPackSetInterface(placeholder, s.InterfaceID, common.Address{})
	default:
		return resolverBinding.TryPackSetInterface(placeholder, s.InterfaceID, common.Address{})
	}
}

// ABI content types as defined by EIP-205.
const (
	ABIContentTypeJSON     = uint64(1)
	ABIContentTypeZlibJSON = uint64(2)
	ABIContentTypeCBOR     = uint64(4)
	ABIContentTypeURI      = uint64(8)
)
