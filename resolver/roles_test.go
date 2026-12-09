// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package resolver_test

import (
	"encoding/hex"
	"math/big"
	"sort"
	"strings"
	"testing"

	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ensdomains/go-ens/v5/resolver"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// TestRoleConstants pins every role to the numeric value in
// RegistryRolesLib.sol and PermissionedResolverLib.sol so an upstream
// renumbering fails loudly.
func TestRoleConstants(t *testing.T) {
	one := big.NewInt(1)
	cases := []struct {
		role registry.Role
		bit  *big.Int
	}{
		{registry.RoleRegistrar, new(big.Int).Lsh(one, 0)},
		{registry.RoleRegisterReserved, new(big.Int).Lsh(one, 4)},
		{registry.RoleSetParent, new(big.Int).Lsh(one, 8)},
		{registry.RoleUnregister, new(big.Int).Lsh(one, 12)},
		{registry.RoleRenew, new(big.Int).Lsh(one, 16)},
		{registry.RoleSetSubregistry, new(big.Int).Lsh(one, 20)},
		{registry.RoleSetResolver, new(big.Int).Lsh(one, 24)},
		{registry.RoleCanTransfer.Admin(), new(big.Int).Lsh(one, 28+128)},
		{registry.RoleWasReserved, new(big.Int).Lsh(one, 32)},
		{registry.RoleSetURI, new(big.Int).Lsh(one, 36)},
		{registry.RoleCanName, new(big.Int).Lsh(one, 120)},
		{registry.RoleUpgrade, new(big.Int).Lsh(one, 124)},
		{resolver.RoleSetAddress, new(big.Int).Lsh(one, 0)},
		{resolver.RoleSetText, new(big.Int).Lsh(one, 4)},
		{resolver.RoleSetContenthash, new(big.Int).Lsh(one, 8)},
		{resolver.RoleSetABI, new(big.Int).Lsh(one, 12)},
		{resolver.RoleSetInterface, new(big.Int).Lsh(one, 16)},
		{resolver.RoleSetName, new(big.Int).Lsh(one, 20)},
		{resolver.RoleSetData, new(big.Int).Lsh(one, 24)},
		{resolver.RoleLink, new(big.Int).Lsh(one, 28)},
		{resolver.RoleCanName, new(big.Int).Lsh(one, 120)},
		{resolver.RoleUpgrade, new(big.Int).Lsh(one, 124)},
	}
	for _, tc := range cases {
		require.Equal(t, 0, tc.bit.Cmp(tc.role.Bit()), "role %d", tc.role)
		require.Equal(t, 0, tc.bit.Cmp(registry.NewRoles(tc.role).Big()))
	}
	// Admin role = role << 128.
	require.Equal(t, 0, new(big.Int).Lsh(registry.RoleSetResolver.Bit(), 128).Cmp(registry.RoleSetResolver.Admin().Bit()))
	require.True(t, registry.RoleSetResolver.Admin().IsAdmin())
	require.Equal(t, registry.RoleSetResolver, registry.RoleSetResolver.Admin().Base())
}

func TestRolesSetOperations(t *testing.T) {
	all := registry.AllRoles.Big()
	require.Equal(t, strings.Repeat("1", 64), all.Text(16), "ALL_ROLES is 0x1111…1111")

	r := registry.NewRoles(registry.RoleSetResolver, registry.RoleRenew)
	require.True(t, r.Has(registry.RoleSetResolver))
	require.True(t, r.Has(registry.RoleRenew))
	require.False(t, r.Has(registry.RoleUnregister))
	require.True(t, r.HasAll(registry.NewRoles(registry.RoleRenew)))
	require.False(t, r.HasAll(registry.NewRoles(registry.RoleRenew, registry.RoleUnregister)))
	require.Equal(t, []registry.Role{registry.RoleRenew, registry.RoleSetResolver}, r.List())
	require.Equal(t, "RENEW|SET_RESOLVER", r.String())

	withAdmins := r.WithAdmins()
	require.True(t, withAdmins.Has(registry.RoleRenew.Admin()))
	require.True(t, withAdmins.Has(registry.RoleSetResolver.Admin()))
	require.Equal(t, "RENEW|SET_RESOLVER|RENEW_ADMIN|SET_RESOLVER_ADMIN", withAdmins.String())

	require.False(t, r.Without(registry.RoleRenew).Has(registry.RoleRenew))
	require.True(t, registry.Roles{}.IsZero())
	require.Equal(t, "none", registry.Roles{}.String())

	// Round trip through the on-chain representation.
	back, err := registry.RolesFromBig(withAdmins.Big())
	require.NoError(t, err)
	require.True(t, back.HasAll(withAdmins))
	_, err = registry.RolesFromBig(big.NewInt(2))
	require.Error(t, err, "bit 1 is not a role nybble's low bit")

	// What the registrar grants: resolver and subregistry control with
	// admins, and the transfer admin, but no renew role.
	require.True(t, registry.RegistrationRoles.Has(registry.RoleSetResolver.Admin()))
	require.True(t, registry.RegistrationRoles.Has(registry.RoleCanTransfer.Admin()))
	require.False(t, registry.RegistrationRoles.Has(registry.RoleRenew))
	require.Equal(t, "SET_SUBREGISTRY|SET_RESOLVER|SET_SUBREGISTRY_ADMIN|SET_RESOLVER_ADMIN|CAN_TRANSFER_ADMIN", registry.RegistrationRoles.String())
}

func TestDecodeRoleCounts(t *testing.T) {
	// Two holders of SET_RESOLVER (nybble 6) and one of RENEW (nybble 4).
	counts := new(big.Int).Lsh(big.NewInt(2), 24)
	counts.Or(counts, new(big.Int).Lsh(big.NewInt(1), 16))
	rc := registry.DecodeRoleCounts(counts)
	require.Equal(t, uint8(2), rc[registry.RoleSetResolver])
	require.Equal(t, uint8(1), rc[registry.RoleRenew])
	require.Len(t, rc, 2)
}

func TestSetterScopeResource(t *testing.T) {
	// coin type: keccak256(uint256 as 32-byte word)
	coin := resolver.AddressScope(60)
	var word [32]byte
	word[31] = 60
	require.Equal(t, hex.EncodeToString(crypto.Keccak256(word[:])), coin.Resource().Text(16))
	require.Equal(t, resolver.RoleSetAddress, coin.Role())

	// text key: keccak256(utf8)
	text := resolver.TextScope("com.twitter")
	require.Equal(t, new(big.Int).SetBytes(crypto.Keccak256([]byte("com.twitter"))).Text(16), text.Resource().Text(16))
	require.Equal(t, resolver.RoleSetText, text.Role())

	// interface id: keccak256(4 bytes)
	iface := resolver.InterfaceScope([4]byte{0x3b, 0x3b, 0x57, 0xde})
	require.Equal(t, new(big.Int).SetBytes(crypto.Keccak256([]byte{0x3b, 0x3b, 0x57, 0xde})).Text(16), iface.Resource().Text(16))

	// The setter payload starts with the setter selector and a 0x00 name.
	setter, err := coin.EncodeSetter()
	require.NoError(t, err)
	require.Equal(t, "b4436dde", hex.EncodeToString(setter[:4]), "setAddress(bytes,uint256,bytes) selector")
}

// TestRoleIndexOutOfRange checks that an index past 63 has no bit. The
// shift was computed in uint8, so Role(64) wrapped onto ROLE_REGISTRAR and
// the admin of an admin role onto its base role.
func TestRoleIndexOutOfRange(t *testing.T) {
	for _, r := range []registry.Role{64, 65, 71, 127, 128, 255} {
		require.False(t, r.Valid(), "role %d", r)
		require.Zero(t, r.Bit().Sign(), "role %d", r)
		require.True(t, registry.NewRoles(r).IsZero(), "role %d", r)
		require.False(t, registry.AllRoles.Has(r), "role %d", r)
		require.Equal(t, registry.RegistrationRoles, registry.RegistrationRoles.With(r), "role %d", r)
		require.Equal(t, registry.AllRoles, registry.AllRoles.Without(r), "role %d", r)
	}
	require.True(t, registry.Role(63).Valid())
	require.Equal(t, 0, registry.Role(63).Bit().Cmp(new(big.Int).Lsh(big.NewInt(1), 252)))

	admin := registry.RoleCanTransfer.Admin()
	require.Equal(t, admin, admin.Admin())
	require.Equal(t, registry.NewRoles(admin), registry.NewRoles(admin.Admin()))
	require.False(t, registry.NewRoles(admin.Admin()).Has(registry.RoleCanTransfer))
}

func TestSetterScopesAndRoleNames(t *testing.T) {
	data := resolver.DataScope("avatar")
	require.Equal(t, resolver.RoleSetData, data.Role())
	require.Equal(t, resolver.TextScope("avatar").Resource(), data.Resource(), "a text and a data scope of one key share a resource")
	abi := resolver.ABIScope(resolver.ABIContentTypeJSON)
	require.Equal(t, resolver.RoleSetABI, abi.Role())
	require.Equal(t, resolver.AddressScope(1).Resource(), abi.Resource(), "numeric arguments hash the same way")
	for _, scope := range []resolver.SetterScope{data, abi, resolver.InterfaceScope([4]byte{1, 2, 3, 4})} {
		setter, err := scope.EncodeSetter()
		require.NoError(t, err)
		require.Greater(t, len(setter), 4)
	}

	roles := registry.NewRoles(resolver.RoleSetText, resolver.RoleSetAddress.Admin())
	require.Equal(t, "SET_ADDRESS_ADMIN|SET_TEXT", sortedNames(resolver.RoleNames(roles)))
	require.Equal(t, "none", resolver.RoleNames(registry.Roles{}))
}

func sortedNames(joined string) string {
	parts := strings.Split(joined, "|")
	sort.Strings(parts)
	return strings.Join(parts, "|")
}
