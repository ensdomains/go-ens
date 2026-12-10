// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package resolver

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"math/bits"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/publicresolver"
	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ethereum/go-ethereum/common"
)

var publicResolverBinding = publicresolver.NewPublicResolverV2()

// PublicResolverV2 is the shared, node-keyed v2 resolver. It keeps the v1
// PublicResolver setters and getters, and authorises writes through the v1
// NameWrapper's record of the name plus the v2 owner, so it serves wrapped
// names migrated with CANNOT_SET_RESOLVER rather than native v2 names,
// which use a PermissionedResolver.
type PublicResolverV2 struct {
	client *Client
	addr   common.Address
}

func newPublicResolverV2(c *Client, addr common.Address) *PublicResolverV2 {
	return &PublicResolverV2{client: c, addr: addr}
}

// Address returns the resolver contract address.
func (r *PublicResolverV2) Address() common.Address { return r.addr }

func (r *PublicResolverV2) view(ctx context.Context, data []byte) ([]byte, error) {
	return r.client.view(ctx, r.addr, data)
}

func (r *PublicResolverV2) call(data []byte) chain.Call { return r.client.call(r.addr, data) }

func node(name string) ([32]byte, error) { return names.NameHash(name) }

// CanModifyName reports whether an account may write records for a name.
func (r *PublicResolverV2) CanModifyName(ctx context.Context, name string, account common.Address) (bool, error) {
	n, err := node(name)
	if err != nil {
		return false, err
	}
	return viewAs(ctx, r.client, r.addr, publicResolverBinding.PackCanModifyName(n, account), publicResolverBinding.UnpackCanModifyName)
}

// IsApprovedFor reports whether delegate may write records for owner's name.
func (r *PublicResolverV2) IsApprovedFor(ctx context.Context, owner common.Address, name string, delegate common.Address) (bool, error) {
	n, err := node(name)
	if err != nil {
		return false, err
	}
	return viewAs(ctx, r.client, r.addr, publicResolverBinding.PackIsApprovedFor(owner, n, delegate), publicResolverBinding.UnpackIsApprovedFor)
}

// IsApprovedForAll reports whether operator may write records for all of
// owner's names.
func (r *PublicResolverV2) IsApprovedForAll(ctx context.Context, owner, operator common.Address) (bool, error) {
	return viewAs(ctx, r.client, r.addr, publicResolverBinding.PackIsApprovedForAll(owner, operator), publicResolverBinding.UnpackIsApprovedForAll)
}

// Approve lets delegate write records for one of the sender's names.
func (r *PublicResolverV2) Approve(name string, delegate common.Address, approved bool) (chain.Call, error) {
	n, err := node(name)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(publicResolverBinding.PackApprove(n, delegate, approved)), nil
}

// SetApprovalForAll lets operator write records for all of the sender's names.
func (r *PublicResolverV2) SetApprovalForAll(operator common.Address, approved bool) chain.Call {
	return r.call(publicResolverBinding.PackSetApprovalForAll(operator, approved))
}

// Direct reads (no wildcard or CCIP-Read handling).

// Addr returns the Ethereum address record.
func (r *PublicResolverV2) Addr(ctx context.Context, name string) (common.Address, error) {
	n, err := node(name)
	if err != nil {
		return common.Address{}, err
	}
	return viewAs(ctx, r.client, r.addr, publicResolverBinding.PackAddr(n), publicResolverBinding.UnpackAddr)
}

// MultiAddr returns the address record of a coin type.
func (r *PublicResolverV2) MultiAddr(ctx context.Context, name string, coinType uint64) ([]byte, error) {
	n, err := node(name)
	if err != nil {
		return nil, err
	}
	return viewAs(ctx, r.client, r.addr, publicResolverBinding.PackAddr0(n, new(big.Int).SetUint64(coinType)), publicResolverBinding.UnpackAddr0)
}

// Text returns a text record.
func (r *PublicResolverV2) Text(ctx context.Context, name, key string) (string, error) {
	n, err := node(name)
	if err != nil {
		return "", err
	}
	return viewAs(ctx, r.client, r.addr, publicResolverBinding.PackText(n, key), publicResolverBinding.UnpackText)
}

// Contenthash returns the contenthash record.
func (r *PublicResolverV2) Contenthash(ctx context.Context, name string) ([]byte, error) {
	n, err := node(name)
	if err != nil {
		return nil, err
	}
	return viewAs(ctx, r.client, r.addr, publicResolverBinding.PackContenthash(n), publicResolverBinding.UnpackContenthash)
}

// Pubkey returns the public key record.
func (r *PublicResolverV2) Pubkey(ctx context.Context, name string) ([32]byte, [32]byte, error) {
	var x, y [32]byte
	n, err := node(name)
	if err != nil {
		return x, y, err
	}
	out, err := r.view(ctx, publicResolverBinding.PackPubkey(n))
	if err != nil {
		return x, y, err
	}
	pk, err := publicResolverBinding.UnpackPubkey(out)
	if err != nil {
		return x, y, err
	}
	return pk.X, pk.Y, nil
}

// RecordVersion returns the record version, which clearRecords bumps.
func (r *PublicResolverV2) RecordVersion(ctx context.Context, name string) (uint64, error) {
	n, err := node(name)
	if err != nil {
		return 0, err
	}
	return viewAs(ctx, r.client, r.addr, publicResolverBinding.PackRecordVersions(n), publicResolverBinding.UnpackRecordVersions)
}

// Node-keyed setters.

// SetAddr packs setAddr(node, address).
func (r *PublicResolverV2) SetAddr(name string, address common.Address) (chain.Call, error) {
	n, err := node(name)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(publicResolverBinding.PackSetAddr0(n, address)), nil
}

// SetMultiAddr packs setAddr(node, coinType, address).
func (r *PublicResolverV2) SetMultiAddr(name string, coinType uint64, address []byte) (chain.Call, error) {
	if names.IsEVMCoinType(coinType) && len(address) != 0 && len(address) != 20 {
		return chain.Call{}, &InvalidEVMAddressError{Data: address}
	}
	n, err := node(name)
	if err != nil {
		return chain.Call{}, err
	}
	if address == nil {
		address = []byte{}
	}
	data, err := publicResolverBinding.TryPackSetAddr(n, new(big.Int).SetUint64(coinType), address)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// SetText packs setText(node, key, value).
func (r *PublicResolverV2) SetText(name, key, value string) (chain.Call, error) {
	n, err := node(name)
	if err != nil {
		return chain.Call{}, err
	}
	data, err := publicResolverBinding.TryPackSetText(n, key, value)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// SetContenthash packs setContenthash(node, hash).
func (r *PublicResolverV2) SetContenthash(name string, hash []byte) (chain.Call, error) {
	n, err := node(name)
	if err != nil {
		return chain.Call{}, err
	}
	if hash == nil {
		hash = []byte{}
	}
	data, err := publicResolverBinding.TryPackSetContenthash(n, hash)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// SetABI packs setABI(node, contentType, data). contentType must be a
// single bit (ABIContentTypeJSON and friends).
func (r *PublicResolverV2) SetABI(name string, contentType uint64, abiData []byte) (chain.Call, error) {
	if contentType == 0 || bits.OnesCount64(contentType) != 1 {
		return chain.Call{}, &InvalidContentTypeError{ContentType: new(big.Int).SetUint64(contentType)}
	}
	n, err := node(name)
	if err != nil {
		return chain.Call{}, err
	}
	if abiData == nil {
		abiData = []byte{}
	}
	data, err := publicResolverBinding.TryPackSetABI(n, new(big.Int).SetUint64(contentType), abiData)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// SetPubkey sets the public key record.
func (r *PublicResolverV2) SetPubkey(name string, x, y [32]byte) (chain.Call, error) {
	n, err := node(name)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(publicResolverBinding.PackSetPubkey(n, x, y)), nil
}

// SetName sets the name record.
func (r *PublicResolverV2) SetName(name, primaryName string) (chain.Call, error) {
	n, err := node(name)
	if err != nil {
		return chain.Call{}, err
	}
	data, err := publicResolverBinding.TryPackSetName(n, primaryName)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// SetInterface sets an interface implementer record.
func (r *PublicResolverV2) SetInterface(name string, interfaceID [4]byte, implementer common.Address) (chain.Call, error) {
	n, err := node(name)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(publicResolverBinding.PackSetInterface(n, interfaceID, implementer)), nil
}

// SetData sets a data record.
func (r *PublicResolverV2) SetData(name, key string, value []byte) (chain.Call, error) {
	n, err := node(name)
	if err != nil {
		return chain.Call{}, err
	}
	if value == nil {
		value = []byte{}
	}
	data, err := publicResolverBinding.TryPackSetData(n, key, value)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// ClearRecords bumps the record version, invalidating every record of the name.
func (r *PublicResolverV2) ClearRecords(name string) (chain.Call, error) {
	n, err := node(name)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(publicResolverBinding.PackClearRecords(n)), nil
}

// Multicall packs multicallWithNodeCheck(node, calls), which rejects
// any inner call for a different node.
func (r *PublicResolverV2) Multicall(name string, calls []chain.Call) (chain.Call, error) {
	n, err := node(name)
	if err != nil {
		return chain.Call{}, err
	}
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
	data, err := publicResolverBinding.TryPackMulticallWithNodeCheck(n, datas)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}
