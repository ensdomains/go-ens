// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/publicresolver"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/resolver"
	"github.com/ethereum/go-ethereum/common"
)

// profiles packs and unpacks the resolver profile calls the Universal
// Resolver forwards to a name's resolver. The profile selectors are the
// same for every resolver generation: PublicResolverV2 keeps the v1
// selectors and the PermissionedResolver dispatches on them inside
// resolve(bytes,bytes).
var profiles = publicresolver.NewPublicResolverV2()

// profile resolves one resolver profile for name. pack receives the name's
// node. A record the resolver has no answer for is ErrNotSet.
func profile[T any](ctx context.Context, c *Client, name string, pack func(node [32]byte) []byte, unpack func([]byte) (T, error)) (T, error) {
	var zero T
	node, err := names.NameHash(name)
	if err != nil {
		return zero, err
	}
	out, _, err := c.Resolve(ctx, name, pack(node))
	if err != nil {
		return zero, err
	}
	if len(out) == 0 {
		return zero, notSet(name)
	}
	return unpack(out)
}

// notSet is ErrNotSet naming the name.
func notSet(name string) error { return fmt.Errorf("%w: %q", ErrNotSet, name) }

// Address resolves the Ethereum address of a name through the Universal
// Resolver, following ENSIP-10 wildcards and ERC-3668 CCIP-Read. It returns
// ErrNotSet when the name has no address record or a zero one.
func (c *Client) Address(ctx context.Context, name string) (common.Address, error) {
	addr, err := profile(ctx, c, name, profiles.PackAddr, profiles.UnpackAddr)
	if err == nil && addr == (common.Address{}) {
		err = notSet(name)
	}
	return addr, err
}

// Text resolves a text record. It returns ErrNotSet when the record is unset.
func (c *Client) Text(ctx context.Context, name, key string) (string, error) {
	text, err := profile(ctx, c, name, func(node [32]byte) []byte { return profiles.PackText(node, key) }, profiles.UnpackText)
	if err == nil && text == "" {
		err = notSet(name)
	}
	return text, err
}

// Contenthash resolves the contenthash record. It returns ErrNotSet when
// the record is unset.
func (c *Client) Contenthash(ctx context.Context, name string) ([]byte, error) {
	hash, err := profile(ctx, c, name, profiles.PackContenthash, profiles.UnpackContenthash)
	if err == nil && len(hash) == 0 {
		err = notSet(name)
	}
	return hash, err
}

// ContenthashString resolves the contenthash record as a URI such as
// ipfs://…. It returns ErrNotSet when the record is unset.
func (c *Client) ContenthashString(ctx context.Context, name string) (string, error) {
	raw, err := c.Contenthash(ctx, name)
	if err != nil {
		return "", err
	}
	return names.ContenthashToString(raw)
}

// MultiAddress resolves the address of a name for a SLIP-0044 coin type
// through the addr(bytes32,uint256) profile. It returns ErrNotSet when the
// record is unset.
func (c *Client) MultiAddress(ctx context.Context, name string, coinType uint64) ([]byte, error) {
	addr, err := profile(ctx, c, name, func(node [32]byte) []byte {
		return profiles.PackAddr0(node, new(big.Int).SetUint64(coinType))
	}, profiles.UnpackAddr0)
	if err == nil && len(addr) == 0 {
		err = notSet(name)
	}
	return addr, err
}

// PubKey resolves the SECP256k1 public key record. It returns ErrNotSet
// when the record is unset. A v2 PermissionedResolver does not implement
// the profile and returns ErrUnsupportedProfile.
func (c *Client) PubKey(ctx context.Context, name string) ([32]byte, [32]byte, error) {
	key, err := profile(ctx, c, name, profiles.PackPubkey, profiles.UnpackPubkey)
	if err == nil && key.X == ([32]byte{}) && key.Y == ([32]byte{}) {
		err = notSet(name)
	}
	return key.X, key.Y, err
}

// ABI content types as defined by EIP-205.
const (
	ABIContentTypeJSON       = resolver.ABIContentTypeJSON
	ABIContentTypeZlibJSON   = resolver.ABIContentTypeZlibJSON
	ABIContentTypeCBOR       = resolver.ABIContentTypeCBOR
	ABIContentTypeURI        = resolver.ABIContentTypeURI
	abiContentTypesAnyJSON   = ABIContentTypeJSON | ABIContentTypeZlibJSON
	abiMaxDecompressedLength = 1 << 20
)

// ABI resolves the ABI record, asking for any of the given content types (a
// bitmask). It returns the content type served and the raw data, or
// ErrNotSet when there is none.
func (c *Client) ABI(ctx context.Context, name string, contentTypes uint64) (uint64, []byte, error) {
	out, err := profile(ctx, c, name, func(node [32]byte) []byte {
		return profiles.PackABI(node, new(big.Int).SetUint64(contentTypes))
	}, profiles.UnpackABI)
	if err != nil {
		return 0, nil, err
	}
	if len(out.Arg1) == 0 {
		return 0, nil, notSet(name)
	}
	return out.Arg0.Uint64(), out.Arg1, nil
}

// ABIJSON resolves the ABI record as JSON text, accepting plain or
// zlib-compressed JSON. It returns ErrNotSet when there is none.
func (c *Client) ABIJSON(ctx context.Context, name string) (string, error) {
	ct, data, err := c.ABI(ctx, name, abiContentTypesAnyJSON)
	if err != nil {
		return "", err
	}
	return abiJSON(ct, data)
}

// abiJSON returns an ABI record of a JSON content type as text.
func abiJSON(contentType uint64, data []byte) (string, error) {
	if contentType == ABIContentTypeZlibJSON {
		return inflateJSON(data)
	}
	return string(data), nil
}

// InterfaceImplementer resolves the EIP-165 interface implementer record.
// It returns ErrNotSet when the record is unset.
func (c *Client) InterfaceImplementer(ctx context.Context, name string, interfaceID [4]byte) (common.Address, error) {
	impl, err := profile(ctx, c, name, func(node [32]byte) []byte {
		return profiles.PackInterfaceImplementer(node, interfaceID)
	}, profiles.UnpackInterfaceImplementer)
	if err == nil && impl == (common.Address{}) {
		err = notSet(name)
	}
	return impl, err
}

// NameRecord resolves the name(bytes32) record, which reverse nodes use to
// store a primary name. It returns ErrNotSet when the record is unset.
func (c *Client) NameRecord(ctx context.Context, name string) (string, error) {
	record, err := profile(ctx, c, name, profiles.PackName, profiles.UnpackName)
	if err == nil && record == "" {
		err = notSet(name)
	}
	return record, err
}

// Data resolves an ENSIP-24 data(bytes32,string) record. It returns
// ErrNotSet when the record is unset.
func (c *Client) Data(ctx context.Context, name, key string) ([]byte, error) {
	data, err := profile(ctx, c, name, func(node [32]byte) []byte { return profiles.PackData(node, key) }, profiles.UnpackData)
	if err == nil && len(data) == 0 {
		err = notSet(name)
	}
	return data, err
}

// HasAddr reports whether an address record exists for the coin type,
// through the v2 hasAddr(bytes32,uint256) profile. A resolver without the
// profile returns ErrUnsupportedProfile.
func (c *Client) HasAddr(ctx context.Context, name string, coinType uint64) (bool, error) {
	return profile(ctx, c, name, func(node [32]byte) []byte {
		return profiles.PackHasAddr(node, new(big.Int).SetUint64(coinType))
	}, profiles.UnpackHasAddr)
}
