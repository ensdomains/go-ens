// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package resolver

import (
	"bytes"
	"compress/zlib"
	"context"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"math/bits"
	"slices"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/permissionedresolver"
	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ethereum/go-ethereum/common"
)

var resolverBinding = permissionedresolver.NewPermissionedResolver()

// PermissionedResolver is a write and role handle on a v2 PermissionedResolver
// proxy. Record reads go through ens.Client, which resolves through the
// Universal Resolver; this contract has no direct record getters.
//
// Setters take a DNS-encoded name, which the resolver namehashes itself, so
// a single resolver can hold records for any number of names. Writes are
// authorised by roles on the resolver (see registry.Roles), not by name ownership.
type PermissionedResolver struct {
	client *Client
	addr   common.Address
}

func newPermissionedResolver(c *Client, addr common.Address) *PermissionedResolver {
	return &PermissionedResolver{client: c, addr: addr}
}

// Address returns the resolver contract address.
func (r *PermissionedResolver) Address() common.Address { return r.addr }

func (r *PermissionedResolver) view(ctx context.Context, data []byte) ([]byte, error) {
	return r.client.view(ctx, r.addr, data)
}

func (r *PermissionedResolver) call(data []byte) chain.Call { return r.client.call(r.addr, data) }

// Resolve calls resolve(name, data) on the resolver directly, bypassing the
// Universal Resolver. It does not follow CCIP-Read.
func (r *PermissionedResolver) Resolve(ctx context.Context, name string, callData []byte) ([]byte, error) {
	dnsName, err := names.DNSEncode(name)
	if err != nil {
		return nil, err
	}
	return viewAs(ctx, r.client, r.addr, resolverBinding.PackResolve(dnsName, callData), resolverBinding.UnpackResolve)
}

// RecordID returns the record a node is linked to (0 means the default).
func (r *PermissionedResolver) RecordID(ctx context.Context, node [32]byte) (*big.Int, error) {
	return viewAs(ctx, r.client, r.addr, resolverBinding.PackGetRecordId(node), resolverBinding.UnpackGetRecordId)
}

// RecordCount returns how many records the resolver holds.
func (r *PermissionedResolver) RecordCount(ctx context.Context) (*big.Int, error) {
	return viewAs(ctx, r.client, r.addr, resolverBinding.PackGetRecordCount(), resolverBinding.UnpackGetRecordCount)
}

// Setters.

// SetAddress packs setAddress(name, coinType, addressBytes). For EVM
// coin types the address must be empty (to clear) or 20 bytes.
func (r *PermissionedResolver) SetAddress(name string, coinType uint64, address []byte) (chain.Call, error) {
	if names.IsEVMCoinType(coinType) && len(address) != 0 && len(address) != 20 {
		return chain.Call{}, &InvalidEVMAddressError{Data: address}
	}
	dnsName, err := names.DNSEncode(name)
	if err != nil {
		return chain.Call{}, err
	}
	if address == nil {
		address = []byte{}
	}
	data, err := resolverBinding.TryPackSetAddress(dnsName, new(big.Int).SetUint64(coinType), address)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// SetAddr sets the Ethereum address (coin type 60) of a name.
func (r *PermissionedResolver) SetAddr(name string, address common.Address) (chain.Call, error) {
	return r.SetAddress(name, names.CoinTypeETH, address.Bytes())
}

// ClearAddress removes the address record of a name for a coin type.
func (r *PermissionedResolver) ClearAddress(name string, coinType uint64) (chain.Call, error) {
	return r.SetAddress(name, coinType, nil)
}

// SetText packs setText(name, key, value).
func (r *PermissionedResolver) SetText(name, key, value string) (chain.Call, error) {
	dnsName, err := names.DNSEncode(name)
	if err != nil {
		return chain.Call{}, err
	}
	data, err := resolverBinding.TryPackSetText(dnsName, key, value)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// SetContenthash packs setContenthash(name, hash). Use
// names.StringToContenthash to encode an ipfs:// or similar URI.
func (r *PermissionedResolver) SetContenthash(name string, hash []byte) (chain.Call, error) {
	dnsName, err := names.DNSEncode(name)
	if err != nil {
		return chain.Call{}, err
	}
	if hash == nil {
		hash = []byte{}
	}
	data, err := resolverBinding.TryPackSetContenthash(dnsName, hash)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// SetABI packs setABI(name, contentType, data). contentType must be a
// single bit (ABIContentTypeJSON and friends).
func (r *PermissionedResolver) SetABI(name string, contentType uint64, abiData []byte) (chain.Call, error) {
	if contentType == 0 || bits.OnesCount64(contentType) != 1 {
		return chain.Call{}, &InvalidContentTypeError{ContentType: new(big.Int).SetUint64(contentType)}
	}
	dnsName, err := names.DNSEncode(name)
	if err != nil {
		return chain.Call{}, err
	}
	if abiData == nil {
		abiData = []byte{}
	}
	data, err := resolverBinding.TryPackSetABI(dnsName, new(big.Int).SetUint64(contentType), abiData)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// SetABIJSON sets a JSON ABI, zlib-compressed when compress is true.
func (r *PermissionedResolver) SetABIJSON(name, abiJSON string, compress bool) (chain.Call, error) {
	if !compress {
		return r.SetABI(name, ABIContentTypeJSON, []byte(abiJSON))
	}
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	if _, err := w.Write([]byte(abiJSON)); err != nil {
		return chain.Call{}, err
	}
	if err := w.Close(); err != nil {
		return chain.Call{}, err
	}
	return r.SetABI(name, ABIContentTypeZlibJSON, buf.Bytes())
}

// SetName packs setName(name, primaryName): the reverse record stored
// on <hex>.addr.reverse names.
func (r *PermissionedResolver) SetName(name, primaryName string) (chain.Call, error) {
	dnsName, err := names.DNSEncode(name)
	if err != nil {
		return chain.Call{}, err
	}
	data, err := resolverBinding.TryPackSetName(dnsName, primaryName)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// SetInterface packs setInterface(name, interfaceId, implementer).
func (r *PermissionedResolver) SetInterface(name string, interfaceID [4]byte, implementer common.Address) (chain.Call, error) {
	dnsName, err := names.DNSEncode(name)
	if err != nil {
		return chain.Call{}, err
	}
	data, err := resolverBinding.TryPackSetInterface(dnsName, interfaceID, implementer)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// SetData packs setData(name, key, value) (ENSIP-24).
func (r *PermissionedResolver) SetData(name, key string, value []byte) (chain.Call, error) {
	dnsName, err := names.DNSEncode(name)
	if err != nil {
		return chain.Call{}, err
	}
	if value == nil {
		value = []byte{}
	}
	data, err := resolverBinding.TryPackSetData(dnsName, key, value)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// LinkToRecord packs linkToRecord(name, recordId). Record 0 unlinks
// the name so it falls back to the resolver's default record; this is the
// v2 replacement for clearRecords.
func (r *PermissionedResolver) LinkToRecord(name string, recordID *big.Int) (chain.Call, error) {
	dnsName, err := names.DNSEncode(name)
	if err != nil {
		return chain.Call{}, err
	}
	if recordID == nil {
		recordID = new(big.Int)
	}
	data, err := resolverBinding.TryPackLinkToRecord(dnsName, recordID)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// LinkToNode packs linkToNode(name, targetNode): the name shares the
// record of the target node.
func (r *PermissionedResolver) LinkToNode(name string, target [32]byte) (chain.Call, error) {
	dnsName, err := names.DNSEncode(name)
	if err != nil {
		return chain.Call{}, err
	}
	data, err := resolverBinding.TryPackLinkToNode(dnsName, target)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// Multicall packs multicall(bytes[]) from calls that all target this
// resolver. The resolver reverts the whole batch on the first failure.
func (r *PermissionedResolver) Multicall(calls []chain.Call) (chain.Call, error) {
	datas := make([][]byte, 0, len(calls))
	for _, c := range calls {
		if c.To != r.addr {
			return chain.Call{}, fmt.Errorf("ens: multicall item targets %s, not resolver %s", c.To.Hex(), r.addr.Hex())
		}
		if c.Value != nil && c.Value.Sign() != 0 {
			return chain.Call{}, errors.New("ens: multicall item carries value")
		}
		datas = append(datas, c.Data)
	}
	data, err := resolverBinding.TryPackMulticall(datas)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// RecordSet is a batch of records for SetRecords.
type RecordSet struct {
	// ETHAddress, when non-nil, sets the coin type 60 address; a pointer to
	// the zero address clears it.
	ETHAddress *common.Address
	// Coins sets multicoin addresses by coin type; empty values clear.
	Coins map[uint64][]byte
	// Texts sets text records; empty values clear.
	Texts map[string]string
	// Contenthash, when non-nil, sets the contenthash; empty clears.
	Contenthash []byte
	// Name, when non-nil, sets the name record.
	Name *string
}

// SetRecords packs the record set as one setter or a multicall, text keys
// and coin types in ascending order so the same set always packs the same.
func (r *PermissionedResolver) SetRecords(name string, recs RecordSet) (chain.Call, error) {
	if _, both := recs.Coins[names.CoinTypeETH]; both && recs.ETHAddress != nil {
		return chain.Call{}, errors.New("ens: record set gives the coin type 60 address twice")
	}
	var calls []chain.Call
	add := func(c chain.Call, err error) error {
		if err != nil {
			return err
		}
		calls = append(calls, c)
		return nil
	}
	if recs.Contenthash != nil {
		if err := add(r.SetContenthash(name, recs.Contenthash)); err != nil {
			return chain.Call{}, err
		}
	}
	for _, key := range slices.Sorted(maps.Keys(recs.Texts)) {
		if err := add(r.SetText(name, key, recs.Texts[key])); err != nil {
			return chain.Call{}, err
		}
	}
	if recs.ETHAddress != nil {
		addr := recs.ETHAddress.Bytes()
		if *recs.ETHAddress == (common.Address{}) {
			addr = nil
		}
		if err := add(r.SetAddress(name, names.CoinTypeETH, addr)); err != nil {
			return chain.Call{}, err
		}
	}
	for _, coin := range slices.Sorted(maps.Keys(recs.Coins)) {
		if err := add(r.SetAddress(name, coin, recs.Coins[coin])); err != nil {
			return chain.Call{}, err
		}
	}
	if recs.Name != nil {
		if err := add(r.SetName(name, *recs.Name)); err != nil {
			return chain.Call{}, err
		}
	}
	switch len(calls) {
	case 0:
		return chain.Call{}, errors.New("ens: no records to set")
	case 1:
		return calls[0], nil
	default:
		return r.Multicall(calls)
	}
}

// Roles.

// Roles returns the roles an account holds on a resource (registry.RootResource() or
// a SetterScope.Resource()).
func (r *PermissionedResolver) Roles(ctx context.Context, resource *big.Int, account common.Address) (registry.Roles, error) {
	out, err := r.view(ctx, resolverBinding.PackRoles(resource, account))
	if err != nil {
		return registry.Roles{}, err
	}
	b, err := resolverBinding.UnpackRoles(out)
	if err != nil {
		return registry.Roles{}, err
	}
	return registry.RawRoles(b), nil
}

// RootRoles returns the resolver-wide roles of an account.
func (r *PermissionedResolver) RootRoles(ctx context.Context, account common.Address) (registry.Roles, error) {
	return r.Roles(ctx, registry.RootResource(), account)
}

// HasRoles reports whether an account holds every role on a resource.
func (r *PermissionedResolver) HasRoles(ctx context.Context, resource *big.Int, roles registry.Roles, account common.Address) (bool, error) {
	return viewAs(ctx, r.client, r.addr, resolverBinding.PackHasRoles(resource, roles.Big(), account), resolverBinding.UnpackHasRoles)
}

// HasRootRoles reports whether an account holds every role resolver-wide.
func (r *PermissionedResolver) HasRootRoles(ctx context.Context, roles registry.Roles, account common.Address) (bool, error) {
	return viewAs(ctx, r.client, r.addr, resolverBinding.PackHasRootRoles(roles.Big(), account), resolverBinding.UnpackHasRootRoles)
}

// GrantRootRoles packs grantRootRoles(roles, account).
func (r *PermissionedResolver) GrantRootRoles(roles registry.Roles, account common.Address) chain.Call {
	return r.call(resolverBinding.PackGrantRootRoles(roles.Big(), account))
}

// RevokeRootRoles packs revokeRootRoles(roles, account).
func (r *PermissionedResolver) RevokeRootRoles(roles registry.Roles, account common.Address) chain.Call {
	return r.call(resolverBinding.PackRevokeRootRoles(roles.Big(), account))
}

// GrantSetterRoles packs grantSetterRoles(setter, account): the role
// for one setter, limited to one argument (a coin type, a text key, …).
func (r *PermissionedResolver) GrantSetterRoles(scope SetterScope, account common.Address) (chain.Call, error) {
	setter, err := scope.EncodeSetter()
	if err != nil {
		return chain.Call{}, err
	}
	data, err := resolverBinding.TryPackGrantSetterRoles(setter, account)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// RevokeRoles packs revokeRoles(resource, roles, account), which is
// how scoped setter roles are revoked.
func (r *PermissionedResolver) RevokeRoles(resource *big.Int, roles registry.Roles, account common.Address) chain.Call {
	return r.call(resolverBinding.PackRevokeRoles(resource, roles.Big(), account))
}

// RevokeScopedRoles revokes the role of a setter scope. The zero SetterScope
// is refused: its resource would be the root.
func (r *PermissionedResolver) RevokeScopedRoles(scope SetterScope, account common.Address) (chain.Call, error) {
	if scope.kind == 0 {
		return chain.Call{}, errEmptyScope
	}
	return r.RevokeRoles(scope.Resource(), registry.NewRoles(scope.Role()), account), nil
}

// EncodePermissionedResolverInit packs initialize(grants, calls) for deploying a
// PermissionedResolver proxy through the factory. calls run inside the
// initializer without role checks.
func EncodePermissionedResolverInit(grants []registry.Grant, calls [][]byte) ([]byte, error) {
	gs := make([]permissionedresolver.Grant, 0, len(grants))
	for _, g := range grants {
		gs = append(gs, permissionedresolver.Grant{Account: g.Account, RoleBitmap: g.Roles.Big()})
	}
	if calls == nil {
		calls = [][]byte{}
	}
	return resolverBinding.TryPackInitialize(gs, calls)
}
