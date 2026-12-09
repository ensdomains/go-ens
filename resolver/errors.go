// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package resolver

import (
	"encoding/hex"
	"errors"
	"math/big"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/permissionedresolver"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/reverseregistraradapter"
	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ethereum/go-ethereum/common"
)

// Sentinels for errors.Is.
var (
	ErrInvalidRecord      = errors.New("ens: invalid resolver record")
	ErrInvalidContentType = errors.New("ens: ABI content type must be a single bit")
	ErrInvalidEVMAddress  = errors.New("ens: EVM address must be empty or 20 bytes")
	ErrUnauthorizedNamer  = errors.New("ens: caller may not name this account")
	ErrResolverFamily     = errors.New("ens: resolver is not of the expected family")
)

type InvalidRecordError struct{}

func (e *InvalidRecordError) Error() string { return "ens: invalid resolver record" }
func (e *InvalidRecordError) Unwrap() error { return ErrInvalidRecord }

type InvalidContentTypeError struct{ ContentType *big.Int }

func (e *InvalidContentTypeError) Error() string {
	return "ens: invalid ABI content type " + e.ContentType.String()
}
func (e *InvalidContentTypeError) Unwrap() error { return ErrInvalidContentType }

type InvalidEVMAddressError struct{ Data []byte }

func (e *InvalidEVMAddressError) Error() string {
	return "ens: invalid EVM address 0x" + hex.EncodeToString(e.Data)
}
func (e *InvalidEVMAddressError) Unwrap() error { return ErrInvalidEVMAddress }

type UnauthorizedNamerError struct{ Namer common.Address }

func (e *UnauthorizedNamerError) Error() string {
	return e.Namer.Hex() + "ens:  is not authorised to name this account"
}
func (e *UnauthorizedNamerError) Unwrap() error { return ErrUnauthorizedNamer }

// decoder translates the custom errors of the resolvers and the reverse
// adapters, and the access-control and proxy errors of the registry package.
var decoder = newDecoder()

func newDecoder() *revert.Decoder {
	d := revert.NewDecoder()
	registry.AddErrors(d)
	AddErrors(d)
	return d
}

// AddErrors registers this package's revert errors with a decoder.
func AddErrors(d *revert.Decoder) { addResolverErrors(d) }

// DecodeRevert translates a revert error from a resolver or a reverse
// adapter into a typed error. Errors without a recognised payload are
// returned unchanged.
func DecodeRevert(err error) error { return decoder.Translate(err) }

func addResolverErrors(d *revert.Decoder) {
	r := permissionedresolver.NewPermissionedResolver()
	revert.Add(d, permissionedresolver.PermissionedResolverInvalidRecordErrorID(), r.UnpackInvalidRecordError,
		func(*permissionedresolver.PermissionedResolverInvalidRecord) error { return &InvalidRecordError{} })
	revert.Add(d, permissionedresolver.PermissionedResolverInvalidContentTypeErrorID(), r.UnpackInvalidContentTypeError,
		func(e *permissionedresolver.PermissionedResolverInvalidContentType) error {
			return &InvalidContentTypeError{ContentType: e.ContentType}
		})
	revert.Add(d, permissionedresolver.PermissionedResolverInvalidEVMAddressErrorID(), r.UnpackInvalidEVMAddressError,
		func(e *permissionedresolver.PermissionedResolverInvalidEVMAddress) error {
			return &InvalidEVMAddressError{Data: e.AddressBytes}
		})

	a := reverseregistraradapter.NewReverseRegistrarAdapter()
	revert.Add(d, reverseregistraradapter.ReverseRegistrarAdapterUnauthorizedNamerErrorID(), a.UnpackUnauthorizedNamerError,
		func(e *reverseregistraradapter.ReverseRegistrarAdapterUnauthorizedNamer) error {
			return &UnauthorizedNamerError{Namer: e.Namer}
		})
}
