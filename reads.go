// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import (
	"context"
	"errors"
	"math/big"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/publicresolver"
	"github.com/ethereum/go-ethereum/common"
)

// profiles packs and unpacks the resolver profile calls the Universal
// Resolver forwards to a name's resolver. The profile selectors are the
// same for every resolver generation: PublicResolverV2 keeps the v1
// selectors and the PermissionedResolver dispatches on them inside
// resolve(bytes,bytes).
var profiles = publicresolver.NewPublicResolverV2()

// profile resolves one resolver profile for name. pack receives the name's
// node. An unset record, for which the resolver answers nothing, yields the
// zero value.
func profile[T any](ctx context.Context, u *UniversalResolver, name string, pack func(node [32]byte) []byte, unpack func([]byte) (T, error)) (T, error) {
	var zero T
	node, err := NameHash(name)
	if err != nil {
		return zero, err
	}
	out, _, err := u.Resolve(ctx, name, pack(node))
	if err != nil || len(out) == 0 {
		return zero, err
	}
	return unpack(out)
}

// Text resolves a text record for a name. It follows ENSIP-10 wildcards and
// ERC-3668 CCIP-Read. An unset record yields "" with no error.
func (u *UniversalResolver) Text(ctx context.Context, name, key string) (string, error) {
	return profile(ctx, u, name, func(node [32]byte) []byte { return profiles.PackText(node, key) }, profiles.UnpackText)
}

// Contenthash resolves the contenthash record for a name. An unset record
// yields nil with no error.
func (u *UniversalResolver) Contenthash(ctx context.Context, name string) ([]byte, error) {
	out, err := profile(ctx, u, name, profiles.PackContenthash, profiles.UnpackContenthash)
	if err != nil || len(out) == 0 {
		return nil, err
	}
	return out, nil
}

// MultiAddress resolves the address of a name for an arbitrary SLIP-0044 coin
// type through the addr(bytes32,uint256) profile. It returns ErrNoAddress
// when the record is unset. For coin type 60 prefer ResolveAddress.
func (u *UniversalResolver) MultiAddress(ctx context.Context, name string, coinType uint64) ([]byte, error) {
	out, err := profile(ctx, u, name, func(node [32]byte) []byte {
		return profiles.PackAddr0(node, new(big.Int).SetUint64(coinType))
	}, profiles.UnpackAddr0)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, ErrNoAddress
	}
	return out, nil
}

// PubKey resolves the SECP256k1 public key record. Unset records yield zero
// values. v2 PermissionedResolvers do not implement the profile and surface
// ErrUnsupportedProfile.
func (u *UniversalResolver) PubKey(ctx context.Context, name string) ([32]byte, [32]byte, error) {
	out, err := profile(ctx, u, name, profiles.PackPubkey, profiles.UnpackPubkey)
	return out.X, out.Y, err
}

// ABI content types as defined by EIP-205.
const (
	ABIContentTypeJSON       = uint64(1)
	ABIContentTypeZlibJSON   = uint64(2)
	ABIContentTypeCBOR       = uint64(4)
	ABIContentTypeURI        = uint64(8)
	abiContentTypesAnyJSON   = ABIContentTypeJSON | ABIContentTypeZlibJSON
	abiMaxDecompressedLength = 1 << 20
)

// ABI resolves the ABI record, asking for any of the given content types
// (a bitmask). It returns the content type served and the raw data; an
// unset record yields 0 and nil.
func (u *UniversalResolver) ABI(ctx context.Context, name string, contentTypes uint64) (uint64, []byte, error) {
	out, err := profile(ctx, u, name, func(node [32]byte) []byte {
		return profiles.PackABI(node, new(big.Int).SetUint64(contentTypes))
	}, profiles.UnpackABI)
	if err != nil || len(out.Arg1) == 0 {
		return 0, nil, err
	}
	return out.Arg0.Uint64(), out.Arg1, nil
}

// ABIJSON resolves the ABI record as JSON text, accepting plain or
// zlib-compressed JSON. An unset record yields "".
func (u *UniversalResolver) ABIJSON(ctx context.Context, name string) (string, error) {
	ct, data, err := u.ABI(ctx, name, abiContentTypesAnyJSON)
	if err != nil || len(data) == 0 {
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
// An unset record yields the zero address with no error.
func (u *UniversalResolver) InterfaceImplementer(ctx context.Context, name string, interfaceID [4]byte) (common.Address, error) {
	return profile(ctx, u, name, func(node [32]byte) []byte {
		return profiles.PackInterfaceImplementer(node, interfaceID)
	}, profiles.UnpackInterfaceImplementer)
}

// NameRecord resolves the name(bytes32) record, which reverse nodes use to
// store a primary name. An unset record yields "".
func (u *UniversalResolver) NameRecord(ctx context.Context, name string) (string, error) {
	return profile(ctx, u, name, profiles.PackName, profiles.UnpackName)
}

// Data resolves an ENSIP-24 data(bytes32,string) record. An unset record
// yields nil.
func (u *UniversalResolver) Data(ctx context.Context, name, key string) ([]byte, error) {
	out, err := profile(ctx, u, name, func(node [32]byte) []byte { return profiles.PackData(node, key) }, profiles.UnpackData)
	if err != nil || len(out) == 0 {
		return nil, err
	}
	return out, nil
}

// HasAddr reports whether an address record exists for the coin type,
// through the v2 hasAddr(bytes32,uint256) profile. Resolvers without the
// profile yield false with no error.
func (u *UniversalResolver) HasAddr(ctx context.Context, name string, coinType uint64) (bool, error) {
	has, err := profile(ctx, u, name, func(node [32]byte) []byte {
		return profiles.PackHasAddr(node, new(big.Int).SetUint64(coinType))
	}, profiles.UnpackHasAddr)
	if errors.Is(err, ErrUnsupportedProfile) {
		return false, nil
	}
	return has, err
}
