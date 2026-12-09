// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/compositeresolver"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/universalresolver"
	"github.com/ensdomains/go-ens/v5/internal/legacy"
	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/registrar"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ensdomains/go-ens/v5/resolver"
	"github.com/ethereum/go-ethereum/common"
)

// ResolverNotFoundError corresponds to the Universal Resolver custom error
// ResolverNotFound(bytes): no resolver is set anywhere up the parent chain
// of the requested name.
type ResolverNotFoundError struct {
	// DNSName is the DNS-encoded name as passed to resolve().
	DNSName []byte
}

func (e *ResolverNotFoundError) Error() string { return "ens: unregistered name" }

// Unwrap returns ErrUnregistered.
func (e *ResolverNotFoundError) Unwrap() error { return ErrUnregistered }

// ResolverNotContractError corresponds to ResolverNotContract(bytes,address):
// the registry pointed at an address that holds no code.
type ResolverNotContractError struct {
	DNSName  []byte
	Resolver common.Address
}

func (e *ResolverNotContractError) Error() string {
	return fmt.Sprintf("ens: resolver address has no code: %s", e.Resolver.Hex())
}

// UnsupportedResolverProfileError corresponds to
// UnsupportedResolverProfile(bytes4): the resolver did not implement the
// requested function selector.
type UnsupportedResolverProfileError struct {
	Selector [4]byte
}

func (e *UnsupportedResolverProfileError) Error() string {
	return fmt.Sprintf("ens: resolver does not implement profile 0x%s", hex.EncodeToString(e.Selector[:]))
}

// Unwrap returns ErrUnsupportedProfile.
func (e *UnsupportedResolverProfileError) Unwrap() error { return ErrUnsupportedProfile }

// ResolverRevertError corresponds to ResolverError(bytes): the downstream
// resolver itself reverted; the inner revert bytes are preserved verbatim.
type ResolverRevertError struct {
	Data []byte
}

func (e *ResolverRevertError) Error() string {
	var unknown *UnknownRevertError
	if inner := e.Inner(); inner != nil && !errors.As(inner, &unknown) {
		return "ens: resolver reverted: " + strings.TrimPrefix(inner.Error(), "ens: ")
	}
	return fmt.Sprintf("ens: resolver reverted: 0x%s", hex.EncodeToString(e.Data))
}

// Inner decodes the nested revert payload with the error tables of every
// contract this module binds. It returns nil when the payload is empty.
func (e *ResolverRevertError) Inner() error {
	if len(e.Data) == 0 {
		return nil
	}
	inner, _ := allDecoder.TranslateData(e.Data)
	return inner
}

// Unwrap exposes the decoded inner error to errors.Is and errors.As.
func (e *ResolverRevertError) Unwrap() error { return e.Inner() }

// EmptyAddressError corresponds to EmptyAddress(): reverse() was given an
// empty address.
type EmptyAddressError struct{}

func (e *EmptyAddressError) Error() string { return "ens: no address" }

// Unwrap returns ErrNotSet.
func (e *EmptyAddressError) Unwrap() error { return ErrNotSet }

// HTTPGatewayError corresponds to HttpError(uint16,string): a CCIP-Read
// gateway returned a non-success status whose body the resolver forwarded.
type HTTPGatewayError struct {
	Status  uint16
	Message string
}

func (e *HTTPGatewayError) Error() string {
	return fmt.Sprintf("ens: ccip-read gateway HTTP %d: %s", e.Status, e.Message)
}

// ReverseAddressMismatchError corresponds to
// ReverseAddressMismatch(string,bytes): the reverse-resolved name's forward
// record does not point back at the queried address.
type ReverseAddressMismatchError struct {
	Name    string
	Address []byte
}

func (e *ReverseAddressMismatchError) Error() string {
	return fmt.Sprintf("ens: reverse name %q does not resolve back to 0x%s", e.Name, hex.EncodeToString(e.Address))
}

// DNSDecodingFailedError corresponds to DNSDecodingFailed(bytes): the
// DNS-encoded name was malformed.
type DNSDecodingFailedError struct{ Data []byte }

func (e *DNSDecodingFailedError) Error() string {
	return fmt.Sprintf("ens: dns decoding failed: 0x%s", hex.EncodeToString(e.Data))
}

// DNSEncodingFailedError corresponds to DNSEncodingFailed(string): a name,
// typically a primary name during reverse resolution, could not be
// DNS-encoded on-chain.
type DNSEncodingFailedError struct{ Name string }

func (e *DNSEncodingFailedError) Error() string {
	return fmt.Sprintf("ens: dns encoding failed: %q", e.Name)
}

// LabelIsEmptyError corresponds to LabelIsEmpty().
type LabelIsEmptyError struct{}

func (e *LabelIsEmptyError) Error() string { return "ens: empty label" }

// Unwrap returns names.ErrEmptyLabel.
func (e *LabelIsEmptyError) Unwrap() error { return names.ErrEmptyLabel }

// InvalidBatchGatewayResponseError corresponds to InvalidBatchGatewayResponse().
type InvalidBatchGatewayResponseError struct{}

func (e *InvalidBatchGatewayResponseError) Error() string {
	return "ens: invalid batch gateway response"
}

// UnsafeBatchGatewayResponseError corresponds to UnsafeBatchGatewayResponse(bytes).
type UnsafeBatchGatewayResponseError struct{ Data []byte }

func (e *UnsafeBatchGatewayResponseError) Error() string { return "ens: unsafe batch gateway response" }

// OffsetOutOfBoundsError corresponds to OffsetOutOfBoundsError(uint256,uint256).
type OffsetOutOfBoundsError struct{ Offset, Length *big.Int }

func (e *OffsetOutOfBoundsError) Error() string {
	return fmt.Sprintf("ens: offset %s out of bounds (length %s)", e.Offset, e.Length)
}

// NormalizationChangedNameError corresponds to
// NormalizationChangedName(bytes,bytes,address), raised by the normalising
// resolve variants when the input was not already normalised. It carries the
// successful result for the normalised name.
type NormalizationChangedNameError struct {
	NormalizedName []byte
	Result         []byte
	Resolver       common.Address
}

func (e *NormalizationChangedNameError) Error() string {
	return "ens: name was changed by normalization"
}

// PrimaryNameNotNormalizedError corresponds to PrimaryNameNotNormalized(string).
type PrimaryNameNotNormalizedError struct{ Name string }

func (e *PrimaryNameNotNormalizedError) Error() string {
	return fmt.Sprintf("ens: primary name %q is not normalized", e.Name)
}

// RegistryRevertError corresponds to ResolutionError(address,bytes): a
// registry reverted while the Universal Resolver, helper or mirror walked
// the v2 tree. The inner revert bytes are preserved verbatim.
type RegistryRevertError struct {
	Registry common.Address
	Data     []byte
}

func (e *RegistryRevertError) Error() string {
	var unknown *UnknownRevertError
	if inner := e.Inner(); inner != nil && !errors.As(inner, &unknown) {
		return fmt.Sprintf("ens: registry %s reverted: %s", e.Registry.Hex(), strings.TrimPrefix(inner.Error(), "ens: "))
	}
	return fmt.Sprintf("ens: registry %s reverted: 0x%s", e.Registry.Hex(), hex.EncodeToString(e.Data))
}

// Inner decodes the nested revert payload; nil when empty.
func (e *RegistryRevertError) Inner() error {
	if len(e.Data) == 0 {
		return nil
	}
	inner, _ := allDecoder.TranslateData(e.Data)
	return inner
}

// Unwrap exposes the decoded inner error to errors.Is and errors.As.
func (e *RegistryRevertError) Unwrap() error { return e.Inner() }

// InvalidOffchainLookupError corresponds to InvalidOffchainLookup(): a
// resolver produced a malformed ERC-3668 OffchainLookup revert.
type InvalidOffchainLookupError struct{}

func (e *InvalidOffchainLookupError) Error() string {
	return "ens: resolver produced an invalid OffchainLookup"
}

func buildURDecoder() *revert.Decoder {
	d := revert.NewDecoder()
	b := universalresolver.NewUniversalResolverV2()
	revert.Add(d, universalresolver.UniversalResolverV2ResolverNotFoundErrorID(), b.UnpackResolverNotFoundError,
		func(e *universalresolver.UniversalResolverV2ResolverNotFound) error {
			return &ResolverNotFoundError{DNSName: e.Name}
		})
	revert.Add(d, universalresolver.UniversalResolverV2ResolverNotContractErrorID(), b.UnpackResolverNotContractError,
		func(e *universalresolver.UniversalResolverV2ResolverNotContract) error {
			return &ResolverNotContractError{DNSName: e.Name, Resolver: e.Resolver}
		})
	revert.Add(d, universalresolver.UniversalResolverV2UnsupportedResolverProfileErrorID(), b.UnpackUnsupportedResolverProfileError,
		func(e *universalresolver.UniversalResolverV2UnsupportedResolverProfile) error {
			return &UnsupportedResolverProfileError{Selector: e.Selector}
		})
	revert.Add(d, universalresolver.UniversalResolverV2ResolverErrorErrorID(), b.UnpackResolverErrorError,
		func(e *universalresolver.UniversalResolverV2ResolverError) error {
			return &ResolverRevertError{Data: e.ErrorData}
		})
	revert.Add(d, universalresolver.UniversalResolverV2EmptyAddressErrorID(), b.UnpackEmptyAddressError,
		func(*universalresolver.UniversalResolverV2EmptyAddress) error { return &EmptyAddressError{} })
	revert.Add(d, universalresolver.UniversalResolverV2HttpErrorErrorID(), b.UnpackHttpErrorError,
		func(e *universalresolver.UniversalResolverV2HttpError) error {
			return &HTTPGatewayError{Status: e.Status, Message: e.Message}
		})
	revert.Add(d, universalresolver.UniversalResolverV2ReverseAddressMismatchErrorID(), b.UnpackReverseAddressMismatchError,
		func(e *universalresolver.UniversalResolverV2ReverseAddressMismatch) error {
			return &ReverseAddressMismatchError{Name: e.Primary, Address: e.PrimaryAddress}
		})
	revert.Add(d, universalresolver.UniversalResolverV2DNSDecodingFailedErrorID(), b.UnpackDNSDecodingFailedError,
		func(e *universalresolver.UniversalResolverV2DNSDecodingFailed) error {
			return &DNSDecodingFailedError{Data: e.Dns}
		})
	revert.Add(d, universalresolver.UniversalResolverV2DNSEncodingFailedErrorID(), b.UnpackDNSEncodingFailedError,
		func(e *universalresolver.UniversalResolverV2DNSEncodingFailed) error {
			return &DNSEncodingFailedError{Name: e.Ens}
		})
	revert.Add(d, universalresolver.UniversalResolverV2LabelIsEmptyErrorID(), b.UnpackLabelIsEmptyError,
		func(*universalresolver.UniversalResolverV2LabelIsEmpty) error { return &LabelIsEmptyError{} })
	revert.Add(d, universalresolver.UniversalResolverV2LabelIsTooLongErrorID(), b.UnpackLabelIsTooLongError,
		func(e *universalresolver.UniversalResolverV2LabelIsTooLong) error {
			return &names.LabelTooLongError{Label: e.Label}
		})
	revert.Add(d, universalresolver.UniversalResolverV2InvalidBatchGatewayResponseErrorID(), b.UnpackInvalidBatchGatewayResponseError,
		func(*universalresolver.UniversalResolverV2InvalidBatchGatewayResponse) error {
			return &InvalidBatchGatewayResponseError{}
		})
	revert.Add(d, universalresolver.UniversalResolverV2UnsafeBatchGatewayResponseErrorID(), b.UnpackUnsafeBatchGatewayResponseError,
		func(e *universalresolver.UniversalResolverV2UnsafeBatchGatewayResponse) error {
			return &UnsafeBatchGatewayResponseError{Data: e.Arg0}
		})
	revert.Add(d, universalresolver.UniversalResolverV2OffsetOutOfBoundsErrorErrorID(), b.UnpackOffsetOutOfBoundsErrorError,
		func(e *universalresolver.UniversalResolverV2OffsetOutOfBoundsError) error {
			return &OffsetOutOfBoundsError{Offset: e.Offset, Length: e.Length}
		})
	revert.Add(d, universalresolver.UniversalResolverV2NormalizationChangedNameErrorID(), b.UnpackNormalizationChangedNameError,
		func(e *universalresolver.UniversalResolverV2NormalizationChangedName) error {
			return &NormalizationChangedNameError{NormalizedName: e.NormalizedName, Result: e.Result, Resolver: e.Resolver}
		})
	revert.Add(d, universalresolver.UniversalResolverV2PrimaryNameNotNormalizedErrorID(), b.UnpackPrimaryNameNotNormalizedError,
		func(e *universalresolver.UniversalResolverV2PrimaryNameNotNormalized) error {
			return &PrimaryNameNotNormalizedError{Name: e.Primary}
		})
	revert.Add(d, universalresolver.UniversalResolverV2ResolutionErrorErrorID(), b.UnpackResolutionErrorError,
		func(e *universalresolver.UniversalResolverV2ResolutionError) error {
			return &RegistryRevertError{Registry: e.Registry, Data: e.ErrorData}
		})
	revert.Add(d, universalresolver.UniversalResolverV2InvalidOffchainLookupErrorID(), b.UnpackInvalidOffchainLookupError,
		func(*universalresolver.UniversalResolverV2InvalidOffchainLookup) error {
			return &InvalidOffchainLookupError{}
		})

	// The mirror resolvers (ENSV1Resolver, ENSV2Resolver, DNSTLDResolver)
	// answer with UnreachableName for a name the system they mirror does
	// not have.
	mirror := compositeresolver.NewCompositeResolver()
	revert.Add(d, compositeresolver.CompositeResolverUnreachableNameErrorID(), mirror.UnpackUnreachableNameError,
		func(e *compositeresolver.CompositeResolverUnreachableName) error {
			return &UnreachableNameError{DNSName: e.Name}
		})
	return d
}

// UnreachableNameError corresponds to UnreachableName(bytes): a mirror
// resolver was asked for a name the registry or DNS zone it mirrors does not
// have. It unwraps to ErrUnregistered.
type UnreachableNameError struct {
	// DNSName is the name in DNS wire format, as the resolver reported it.
	DNSName []byte
}

func (e *UnreachableNameError) Error() string {
	if name, err := names.DNSDecode(e.DNSName); err == nil {
		return fmt.Sprintf("ens: name %q is not reachable through its parent's resolver", name)
	}
	return fmt.Sprintf("ens: name 0x%x is not reachable through its parent's resolver", e.DNSName)
}

// Unwrap returns ErrUnregistered.
func (e *UnreachableNameError) Unwrap() error { return ErrUnregistered }

// allDecoder decodes the custom errors of every contract the module binds.
var allDecoder = func() *revert.Decoder {
	d := buildURDecoder()
	registry.AddErrors(d)
	registrar.AddErrors(d)
	resolver.AddErrors(d)
	legacy.AddErrors(d)
	return d
}()

// DecodeRevert translates a revert error from any contract this module
// binds into a typed error: the Universal Resolver's errors are in this
// package, the others in packages registry, registrar and resolver. An
// error that carries no recognised revert payload is returned unchanged.
// The payment-token reading of an Error(string) revert is left to
// registrar.DecodeRevert, which the registrar's own calls use.
func DecodeRevert(err error) error { return allDecoder.Translate(err) }

// translateURRevert is DecodeRevert under the name the read paths use.
func translateURRevert(err error) error { return DecodeRevert(err) }
