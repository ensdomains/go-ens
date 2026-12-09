// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package registry

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/permissionedregistry"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/verifiablefactory"
	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ethereum/go-ethereum/common"
)

// Sentinels for errors.Is.
var (
	ErrUnauthorized           = errors.New("ens: account lacks the required roles")
	ErrInvalidRoles           = errors.New("ens: invalid role bitmap")
	ErrTransferDisallowed     = errors.New("ens: transfer disallowed")
	ErrTransferUnsafe         = errors.New("ens: transfer unsafe; use UnsafeTransfer")
	ErrInvalidOwner           = errors.New("ens: invalid owner")
	ErrLabelAlreadyRegistered = errors.New("ens: label already registered")
	ErrLabelAlreadyReserved   = errors.New("ens: label already reserved")
	ErrLabelExpired           = errors.New("ens: label expired")
	ErrInvalidExpiry          = errors.New("ens: invalid expiry")
	ErrVerificationFailed     = errors.New("ens: proxy verification failed")
	ErrInitializationFailed   = errors.New("ens: proxy did not initialise to the requested implementation")
	ErrSaltInUse              = errors.New("ens: proxy salt already used by this deployer")
	ErrNoSubregistry          = errors.New("ens: name has no subregistry")
	ErrNotV2Name              = errors.New("ens: name is not held in a v2 registry")
	ErrSubnameExists          = errors.New("ens: subname already registered")
	ErrRegistryAffected       = errors.New("ens: registry runs an implementation affected by a security advisory; copy its names into a new registry")
)

type LabelAlreadyRegisteredError struct{ Label string }

func (e *LabelAlreadyRegisteredError) Error() string {
	return fmt.Sprintf("ens: label %q already registered", e.Label)
}
func (e *LabelAlreadyRegisteredError) Unwrap() error { return ErrLabelAlreadyRegistered }

type LabelAlreadyReservedError struct{ Label string }

func (e *LabelAlreadyReservedError) Error() string {
	return fmt.Sprintf("ens: label %q already reserved", e.Label)
}
func (e *LabelAlreadyReservedError) Unwrap() error { return ErrLabelAlreadyReserved }

type LabelExpiredError struct{ TokenID *big.Int }

func (e *LabelExpiredError) Error() string { return "ens: label expired" }
func (e *LabelExpiredError) Unwrap() error { return ErrLabelExpired }

type CannotReduceExpiryError struct{ Old, New time.Time }

func (e *CannotReduceExpiryError) Error() string {
	return fmt.Sprintf("ens: cannot reduce expiry from %s to %s", e.Old.UTC().Format(time.RFC3339), e.New.UTC().Format(time.RFC3339))
}
func (e *CannotReduceExpiryError) Unwrap() error { return ErrInvalidExpiry }

type CannotSetPastExpiryError struct{ Expiry time.Time }

func (e *CannotSetPastExpiryError) Error() string {
	return fmt.Sprintf("ens: cannot set expiry in the past (%s)", e.Expiry.UTC().Format(time.RFC3339))
}
func (e *CannotSetPastExpiryError) Unwrap() error { return ErrInvalidExpiry }

type InvalidOwnerError struct{}

func (e *InvalidOwnerError) Error() string { return "ens: invalid owner" }
func (e *InvalidOwnerError) Unwrap() error { return ErrInvalidOwner }

// TransferDisallowedError reports that the sender lacks ROLE_CAN_TRANSFER_ADMIN.
type TransferDisallowedError struct {
	TokenID *big.Int
	From    common.Address
}

func (e *TransferDisallowedError) Error() string {
	return "ens: transfer disallowed: sender cannot transfer this name"
}
func (e *TransferDisallowedError) Unwrap() error { return ErrTransferDisallowed }

// TransferUnsafeReason explains why safeTransferFrom refused.
type TransferUnsafeReason int

const (
	TransferUnsafeNotEmancipated TransferUnsafeReason = iota + 1
	TransferUnsafeMultipleAssignees
)

// TransferUnsafeError reports that safeTransferFrom refused because the registry is
// not emancipated or other accounts hold roles on the name; UnsafeTransfer
// skips these checks.
type TransferUnsafeError struct {
	Reason  TransferUnsafeReason
	TokenID *big.Int
	From    common.Address
}

func (e *TransferUnsafeError) Error() string {
	switch e.Reason {
	case TransferUnsafeNotEmancipated:
		return "ens: transfer unsafe until the registry is emancipated"
	case TransferUnsafeMultipleAssignees:
		return "ens: transfer unsafe: other accounts hold roles on this name"
	default:
		return "ens: transfer unsafe: other accounts hold roles on this name"
	}
}
func (e *TransferUnsafeError) Unwrap() error { return ErrTransferUnsafe }

// ERC1155Error is any OpenZeppelin ERC-1155 custom error.
type ERC1155Error struct {
	Name string
	// Data is the error's ABI-encoded arguments.
	Data []byte
}

func (e *ERC1155Error) Error() string { return "ens: erc1155: " + e.Name }

// EAC errors.

// UnauthorizedRolesError is EACUnauthorizedAccountRoles.
type UnauthorizedRolesError struct {
	Resource *big.Int
	Roles    Roles
	Account  common.Address
}

func (e *UnauthorizedRolesError) Error() string {
	return fmt.Sprintf("ens: account %s lacks roles %s on resource 0x%s", e.Account.Hex(), e.Roles, e.Resource.Text(16))
}
func (e *UnauthorizedRolesError) Unwrap() error { return ErrUnauthorized }

type CannotGrantRolesError struct {
	Resource *big.Int
	Roles    Roles
	Account  common.Address
}

func (e *CannotGrantRolesError) Error() string {
	return fmt.Sprintf("ens: cannot grant roles %s to %s", e.Roles, e.Account.Hex())
}
func (e *CannotGrantRolesError) Unwrap() error { return ErrUnauthorized }

type CannotRevokeRolesError struct {
	Resource *big.Int
	Roles    Roles
	Account  common.Address
}

func (e *CannotRevokeRolesError) Error() string {
	return fmt.Sprintf("ens: cannot revoke roles %s from %s", e.Roles, e.Account.Hex())
}
func (e *CannotRevokeRolesError) Unwrap() error { return ErrUnauthorized }

type RootResourceNotAllowedError struct{}

func (e *RootResourceNotAllowedError) Error() string {
	return "ens: root resource not allowed here; use the root-role functions"
}

type MaxAssigneesError struct{ Resource, Role *big.Int }

func (e *MaxAssigneesError) Error() string {
	return "ens: a role already has the maximum of 15 assignees"
}

type MinAssigneesError struct{ Resource, Role *big.Int }

func (e *MinAssigneesError) Error() string { return "ens: a role cannot lose its last assignee" }

type InvalidRoleBitmapError struct{ Bitmap *big.Int }

func (e *InvalidRoleBitmapError) Error() string {
	return "ens: invalid role bitmap 0x" + e.Bitmap.Text(16)
}
func (e *InvalidRoleBitmapError) Unwrap() error { return ErrInvalidRoles }

type InvalidAccountError struct{}

func (e *InvalidAccountError) Error() string { return "ens: invalid account" }

type VerificationFailedError struct{ Proxy common.Address }

func (e *VerificationFailedError) Error() string {
	return "ens: proxy " + e.Proxy.Hex() + " failed verification"
}
func (e *VerificationFailedError) Unwrap() error { return ErrVerificationFailed }

// ProxyError is any OpenZeppelin proxy/initializer/UUPS custom error.
type ProxyError struct {
	Name string
	// Data is the error's ABI-encoded arguments.
	Data []byte
}

func (e *ProxyError) Error() string { return "ens: proxy: " + e.Name }

// OwnableError is an OpenZeppelin Ownable custom error.
type OwnableError struct {
	Name    string
	Account common.Address
}

func (e *OwnableError) Error() string { return "ens: ownable: " + e.Name + " " + e.Account.Hex() }

// decoder translates the custom errors of the registries, the access
// control they share with resolvers, and the proxy factory.
var decoder = newDecoder()

func newDecoder() *revert.Decoder {
	d := revert.NewDecoder()
	AddErrors(d)
	return d
}

// AddErrors registers this package's revert errors with a decoder.
func AddErrors(d *revert.Decoder) {
	addRegistryErrors(d)
	addAccessControlErrors(d)
	addFactoryErrors(d)
}

// DecodeRevert translates a revert error from a registry or the proxy
// factory into a typed error. Errors without a recognised payload are
// returned unchanged.
func DecodeRevert(err error) error { return decoder.Translate(err) }

func unixTime(seconds uint64) time.Time { return time.Unix(int64(seconds), 0).UTC() }

func addRegistryErrors(d *revert.Decoder) {
	r := permissionedregistry.NewPermissionedRegistry()
	revert.Add(d, permissionedregistry.PermissionedRegistryLabelAlreadyRegisteredErrorID(), r.UnpackLabelAlreadyRegisteredError,
		func(e *permissionedregistry.PermissionedRegistryLabelAlreadyRegistered) error {
			return &LabelAlreadyRegisteredError{Label: e.Label}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryLabelAlreadyReservedErrorID(), r.UnpackLabelAlreadyReservedError,
		func(e *permissionedregistry.PermissionedRegistryLabelAlreadyReserved) error {
			return &LabelAlreadyReservedError{Label: e.Label}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryLabelExpiredErrorID(), r.UnpackLabelExpiredError,
		func(e *permissionedregistry.PermissionedRegistryLabelExpired) error {
			return &LabelExpiredError{TokenID: e.TokenId}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryCannotReduceExpiryErrorID(), r.UnpackCannotReduceExpiryError,
		func(e *permissionedregistry.PermissionedRegistryCannotReduceExpiry) error {
			return &CannotReduceExpiryError{Old: unixTime(e.OldExpiry), New: unixTime(e.NewExpiry)}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryCannotSetPastExpiryErrorID(), r.UnpackCannotSetPastExpiryError,
		func(e *permissionedregistry.PermissionedRegistryCannotSetPastExpiry) error {
			return &CannotSetPastExpiryError{Expiry: unixTime(e.Expiry)}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryTransferDisallowedErrorID(), r.UnpackTransferDisallowedError,
		func(e *permissionedregistry.PermissionedRegistryTransferDisallowed) error {
			return &TransferDisallowedError{TokenID: e.TokenId, From: e.From}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryTransferUnsafeUntilRegistryIsEmancipatedErrorID(), r.UnpackTransferUnsafeUntilRegistryIsEmancipatedError,
		func(*permissionedregistry.PermissionedRegistryTransferUnsafeUntilRegistryIsEmancipated) error {
			return &TransferUnsafeError{Reason: TransferUnsafeNotEmancipated}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryTransferUnsafeWithMultipleAssigneesErrorID(), r.UnpackTransferUnsafeWithMultipleAssigneesError,
		func(e *permissionedregistry.PermissionedRegistryTransferUnsafeWithMultipleAssignees) error {
			return &TransferUnsafeError{Reason: TransferUnsafeMultipleAssignees, TokenID: e.TokenId, From: e.From}
		})
	for _, sig := range []string{
		"ERC1155InsufficientBalance(address,uint256,uint256,uint256)", "ERC1155InvalidSender(address)",
		"ERC1155InvalidReceiver(address)", "ERC1155MissingApprovalForAll(address,address)",
		"ERC1155InvalidApprover(address)", "ERC1155InvalidOperator(address)", "ERC1155InvalidArrayLength(uint256,uint256)",
	} {
		name := sig[:strings.IndexByte(sig, '(')]
		d.AddNamed(sig, func(args []byte) error { return &ERC1155Error{Name: name, Data: args} })
	}

	// UnauthorizedCaller(address) is raised by the migration controllers and
	// the wrapper registry, for which there is no binding.
	d.AddNamed("UnauthorizedCaller(address)", func(args []byte) error {
		return fmt.Errorf("%w: caller %s", ErrUnauthorized, common.BytesToAddress(args).Hex())
	})
}

// addAccessControlErrors covers EnhancedAccessControl, which registries and
// resolvers share.
func addAccessControlErrors(d *revert.Decoder) {
	r := permissionedregistry.NewPermissionedRegistry()
	revert.Add(d, permissionedregistry.PermissionedRegistryEACUnauthorizedAccountRolesErrorID(), r.UnpackEACUnauthorizedAccountRolesError,
		func(e *permissionedregistry.PermissionedRegistryEACUnauthorizedAccountRoles) error {
			return &UnauthorizedRolesError{Resource: e.Resource, Roles: RawRoles(e.RoleBitmap), Account: e.Account}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryEACCannotGrantRolesErrorID(), r.UnpackEACCannotGrantRolesError,
		func(e *permissionedregistry.PermissionedRegistryEACCannotGrantRoles) error {
			return &CannotGrantRolesError{Resource: e.Resource, Roles: RawRoles(e.RoleBitmap), Account: e.Account}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryEACCannotRevokeRolesErrorID(), r.UnpackEACCannotRevokeRolesError,
		func(e *permissionedregistry.PermissionedRegistryEACCannotRevokeRoles) error {
			return &CannotRevokeRolesError{Resource: e.Resource, Roles: RawRoles(e.RoleBitmap), Account: e.Account}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryEACRootResourceNotAllowedErrorID(), r.UnpackEACRootResourceNotAllowedError,
		func(*permissionedregistry.PermissionedRegistryEACRootResourceNotAllowed) error {
			return &RootResourceNotAllowedError{}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryEACMaxAssigneesErrorID(), r.UnpackEACMaxAssigneesError,
		func(e *permissionedregistry.PermissionedRegistryEACMaxAssignees) error {
			return &MaxAssigneesError{Resource: e.Resource, Role: e.Role}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryEACMinAssigneesErrorID(), r.UnpackEACMinAssigneesError,
		func(e *permissionedregistry.PermissionedRegistryEACMinAssignees) error {
			return &MinAssigneesError{Resource: e.Resource, Role: e.Role}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryEACInvalidRoleBitmapErrorID(), r.UnpackEACInvalidRoleBitmapError,
		func(e *permissionedregistry.PermissionedRegistryEACInvalidRoleBitmap) error {
			return &InvalidRoleBitmapError{Bitmap: e.RoleBitmap}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryEACInvalidAccountErrorID(), r.UnpackEACInvalidAccountError,
		func(*permissionedregistry.PermissionedRegistryEACInvalidAccount) error { return &InvalidAccountError{} })
}

// addFactoryErrors covers the VerifiableFactory and the OpenZeppelin proxy,
// initializer and UUPS errors its proxies raise.
func addFactoryErrors(d *revert.Decoder) {
	f := verifiablefactory.NewVerifiableFactory()
	revert.Add(d, verifiablefactory.VerifiableFactoryVerificationFailedErrorID(), f.UnpackVerificationFailedError,
		func(e *verifiablefactory.VerifiableFactoryVerificationFailed) error {
			return &VerificationFailedError{Proxy: e.Proxy}
		})
	revert.Add(d, verifiablefactory.VerifiableFactoryInitializationFailedErrorID(), f.UnpackInitializationFailedError,
		func(*verifiablefactory.VerifiableFactoryInitializationFailed) error { return ErrInitializationFailed })
	for _, sig := range []string{
		"InvalidInitialization()", "NotInitializing()", "FailedCall()", "FailedDeployment()", "AddressEmptyCode(address)",
		"ERC1967InvalidImplementation(address)", "ERC1967NonPayable()", "UUPSUnauthorizedCallContext()",
		"UUPSUnsupportedProxiableUUID(bytes32)",
	} {
		name := sig[:strings.IndexByte(sig, '(')]
		d.AddNamed(sig, func(args []byte) error { return &ProxyError{Name: name, Data: args} })
	}
}
