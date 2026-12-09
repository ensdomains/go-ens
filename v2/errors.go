// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package v2

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/contracts/v2/erc20"
	"github.com/ensdomains/go-ens/v5/contracts/v2/ethregistrar"
	"github.com/ensdomains/go-ens/v5/contracts/v2/permissionedregistry"
	"github.com/ensdomains/go-ens/v5/contracts/v2/permissionedresolver"
	"github.com/ensdomains/go-ens/v5/contracts/v2/rentpriceoracle"
	"github.com/ensdomains/go-ens/v5/contracts/v2/reverseregistraradapter"
	"github.com/ensdomains/go-ens/v5/contracts/v2/verifiablefactory"
	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ethereum/go-ethereum/common"
)

// Sentinels for errors.Is. Registrar sentinels shared with v1 live in the
// ens package (ens.ErrNameNotAvailable and friends).
var (
	ErrUnauthorized             = errors.New("account lacks the required roles")
	ErrInvalidRoles             = errors.New("invalid role bitmap")
	ErrTransferDisallowed       = errors.New("transfer disallowed")
	ErrTransferUnsafe           = errors.New("transfer unsafe; use UnsafeTransfer")
	ErrInsufficientAllowance    = errors.New("insufficient ERC-20 allowance")
	ErrInsufficientBalance      = errors.New("insufficient ERC-20 balance")
	ErrPaymentFailed            = errors.New("ERC-20 payment failed")
	ErrPaymentTokenNotSupported = errors.New("payment token not supported")
	ErrInvalidLabel             = errors.New("label is not valid")
	ErrInvalidOwner             = errors.New("invalid owner")
	ErrLabelAlreadyRegistered   = errors.New("label already registered")
	ErrLabelAlreadyReserved     = errors.New("label already reserved")
	ErrLabelExpired             = errors.New("label expired")
	ErrInvalidExpiry            = errors.New("invalid expiry")
	ErrInvalidRecord            = errors.New("invalid resolver record")
	ErrInvalidContentType       = errors.New("ABI content type must be a single bit")
	ErrInvalidEVMAddress        = errors.New("EVM address must be empty or 20 bytes")
	ErrVerificationFailed       = errors.New("proxy verification failed")
	ErrInitializationFailed     = errors.New("proxy did not initialise to the requested implementation")
	ErrSaltInUse                = errors.New("proxy salt already used by this deployer")
	ErrUnauthorizedNamer        = errors.New("caller may not name this account")
	ErrNoSubregistry            = errors.New("name has no subregistry")
	ErrNotV2Name                = errors.New("name is not held in a v2 registry")
	ErrResolverFamily           = errors.New("resolver is not of the expected family")
	ErrRegistrationClosed       = errors.New("v2 registration is not enabled")
	ErrMixedRenewers            = errors.New("labels route to different renewers")
	ErrSubnameExists            = errors.New("subname already registered")
	ErrRegistryAffected         = errors.New("registry runs an implementation affected by a security advisory; copy its names into a new registry")
	ErrCommitmentExpired        = errors.New("commitment expired")
	ErrNoCommitment             = errors.New("no commitment found")
	ErrValueNotAllowed          = errors.New("v2 registration is paid in ERC-20; do not send ETH")
)

// Registrar errors.

// NameNotAvailableError reports that the label is registered, reserved or in grace.
type NameNotAvailableError struct{ Label string }

func (e *NameNotAvailableError) Error() string { return fmt.Sprintf("name %q not available", e.Label) }
func (e *NameNotAvailableError) Unwrap() error { return ens.ErrNameNotAvailable }

// CommitmentTooNewError reports a register call before MIN_COMMITMENT_AGE elapsed.
type CommitmentTooNewError struct {
	Commitment [32]byte
	ValidFrom  time.Time
	BlockTime  time.Time
}

func (e *CommitmentTooNewError) Error() string {
	return fmt.Sprintf("commitment too new: valid from %s (block time %s)", e.ValidFrom.UTC().Format(time.RFC3339), e.BlockTime.UTC().Format(time.RFC3339))
}
func (e *CommitmentTooNewError) Unwrap() error { return ens.ErrCommitmentTooNew }

// CommitmentTooOldError reports a register call after MAX_COMMITMENT_AGE elapsed.
type CommitmentTooOldError struct {
	Commitment [32]byte
	ValidTo    time.Time
	BlockTime  time.Time
}

func (e *CommitmentTooOldError) Error() string {
	return fmt.Sprintf("commitment too old: valid until %s (block time %s)", e.ValidTo.UTC().Format(time.RFC3339), e.BlockTime.UTC().Format(time.RFC3339))
}
func (e *CommitmentTooOldError) Unwrap() error { return ens.ErrCommitmentTooOld }

// UnexpiredCommitmentExistsError reports that the same commitment was made recently.
type UnexpiredCommitmentExistsError struct{ Commitment [32]byte }

func (e *UnexpiredCommitmentExistsError) Error() string {
	return "unexpired commitment exists; use a new secret"
}
func (e *UnexpiredCommitmentExistsError) Unwrap() error { return ens.ErrUnexpiredCommitment }

// DurationTooShortError reports a duration below the registrar minimum.
type DurationTooShortError struct{ Duration, Min time.Duration }

func (e *DurationTooShortError) Error() string {
	return fmt.Sprintf("duration %s is shorter than the minimum %s", e.Duration, e.Min)
}
func (e *DurationTooShortError) Unwrap() error { return ens.ErrDurationTooShort }

// NameNotRenewableError reports that the renewer cannot renew the label in its state.
type NameNotRenewableError struct{ Label string }

func (e *NameNotRenewableError) Error() string { return fmt.Sprintf("name %q not renewable", e.Label) }
func (e *NameNotRenewableError) Unwrap() error { return ens.ErrNameNotRenewable }

// NotValidError reports that the oracle rejects the label.
type NotValidError struct{ Label string }

func (e *NotValidError) Error() string { return fmt.Sprintf("label %q is not valid", e.Label) }
func (e *NotValidError) Unwrap() error { return ErrInvalidLabel }

// PaymentTokenNotSupportedError reports a token the oracle does not price in.
type PaymentTokenNotSupportedError struct{ Token common.Address }

func (e *PaymentTokenNotSupportedError) Error() string {
	return fmt.Sprintf("payment token %s not supported", e.Token.Hex())
}
func (e *PaymentTokenNotSupportedError) Unwrap() error { return ErrPaymentTokenNotSupported }

// SafeERC20FailedOperationError reports a token that returned false on transfer.
type SafeERC20FailedOperationError struct{ Token common.Address }

func (e *SafeERC20FailedOperationError) Error() string {
	return fmt.Sprintf("ERC-20 operation on %s failed", e.Token.Hex())
}
func (e *SafeERC20FailedOperationError) Unwrap() error { return ErrPaymentFailed }

// InsufficientAllowanceError is raised client-side before a payment that
// would fail, or decoded from an OpenZeppelin v5 token revert.
type InsufficientAllowanceError struct {
	Token, Spender common.Address
	Required, Have *big.Int
}

func (e *InsufficientAllowanceError) Error() string {
	return fmt.Sprintf("allowance of %s for %s is %s, need %s", e.Token.Hex(), e.Spender.Hex(), e.Have, e.Required)
}
func (e *InsufficientAllowanceError) Unwrap() error { return ErrInsufficientAllowance }

// InsufficientBalanceError is raised client-side before a payment that
// would fail, or decoded from an OpenZeppelin v5 token revert.
type InsufficientBalanceError struct {
	Token          common.Address
	Required, Have *big.Int
}

func (e *InsufficientBalanceError) Error() string {
	return fmt.Sprintf("balance of %s is %s, need %s", e.Token.Hex(), e.Have, e.Required)
}
func (e *InsufficientBalanceError) Unwrap() error { return ErrInsufficientBalance }

// Registry errors.

type LabelAlreadyRegisteredError struct{ Label string }

func (e *LabelAlreadyRegisteredError) Error() string {
	return fmt.Sprintf("label %q already registered", e.Label)
}
func (e *LabelAlreadyRegisteredError) Unwrap() error { return ErrLabelAlreadyRegistered }

type LabelAlreadyReservedError struct{ Label string }

func (e *LabelAlreadyReservedError) Error() string {
	return fmt.Sprintf("label %q already reserved", e.Label)
}
func (e *LabelAlreadyReservedError) Unwrap() error { return ErrLabelAlreadyReserved }

type LabelExpiredError struct{ TokenID *big.Int }

func (e *LabelExpiredError) Error() string { return "label expired" }
func (e *LabelExpiredError) Unwrap() error { return ErrLabelExpired }

type CannotReduceExpiryError struct{ Old, New time.Time }

func (e *CannotReduceExpiryError) Error() string {
	return fmt.Sprintf("cannot reduce expiry from %s to %s", e.Old.UTC().Format(time.RFC3339), e.New.UTC().Format(time.RFC3339))
}
func (e *CannotReduceExpiryError) Unwrap() error { return ErrInvalidExpiry }

type CannotSetPastExpiryError struct{ Expiry time.Time }

func (e *CannotSetPastExpiryError) Error() string {
	return fmt.Sprintf("cannot set expiry in the past (%s)", e.Expiry.UTC().Format(time.RFC3339))
}
func (e *CannotSetPastExpiryError) Unwrap() error { return ErrInvalidExpiry }

type InvalidOwnerError struct{}

func (e *InvalidOwnerError) Error() string { return "invalid owner" }
func (e *InvalidOwnerError) Unwrap() error { return ErrInvalidOwner }

// TransferDisallowedError reports that the sender lacks ROLE_CAN_TRANSFER_ADMIN.
type TransferDisallowedError struct {
	TokenID *big.Int
	From    common.Address
}

func (e *TransferDisallowedError) Error() string {
	return "transfer disallowed: sender cannot transfer this name"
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
		return "transfer unsafe until the registry is emancipated"
	case TransferUnsafeMultipleAssignees:
		return "transfer unsafe: other accounts hold roles on this name"
	default:
		return "transfer unsafe: other accounts hold roles on this name"
	}
}
func (e *TransferUnsafeError) Unwrap() error { return ErrTransferUnsafe }

// ERC1155Error is any OpenZeppelin ERC-1155 custom error.
type ERC1155Error struct {
	Name string
	// Data is the error's ABI-encoded arguments.
	Data []byte
}

func (e *ERC1155Error) Error() string { return "erc1155: " + e.Name }

// EAC errors.

// UnauthorizedRolesError is EACUnauthorizedAccountRoles.
type UnauthorizedRolesError struct {
	Resource *big.Int
	Roles    Roles
	Account  common.Address
}

func (e *UnauthorizedRolesError) Error() string {
	return fmt.Sprintf("account %s lacks roles %s on resource 0x%s", e.Account.Hex(), e.Roles, e.Resource.Text(16))
}
func (e *UnauthorizedRolesError) Unwrap() error { return ErrUnauthorized }

type CannotGrantRolesError struct {
	Resource *big.Int
	Roles    Roles
	Account  common.Address
}

func (e *CannotGrantRolesError) Error() string {
	return fmt.Sprintf("cannot grant roles %s to %s", e.Roles, e.Account.Hex())
}
func (e *CannotGrantRolesError) Unwrap() error { return ErrUnauthorized }

type CannotRevokeRolesError struct {
	Resource *big.Int
	Roles    Roles
	Account  common.Address
}

func (e *CannotRevokeRolesError) Error() string {
	return fmt.Sprintf("cannot revoke roles %s from %s", e.Roles, e.Account.Hex())
}
func (e *CannotRevokeRolesError) Unwrap() error { return ErrUnauthorized }

type RootResourceNotAllowedError struct{}

func (e *RootResourceNotAllowedError) Error() string {
	return "root resource not allowed here; use the root-role functions"
}

type MaxAssigneesError struct{ Resource, Role *big.Int }

func (e *MaxAssigneesError) Error() string { return "a role already has the maximum of 15 assignees" }

type MinAssigneesError struct{ Resource, Role *big.Int }

func (e *MinAssigneesError) Error() string { return "a role cannot lose its last assignee" }

type InvalidRoleBitmapError struct{ Bitmap *big.Int }

func (e *InvalidRoleBitmapError) Error() string { return "invalid role bitmap 0x" + e.Bitmap.Text(16) }
func (e *InvalidRoleBitmapError) Unwrap() error { return ErrInvalidRoles }

type InvalidAccountError struct{}

func (e *InvalidAccountError) Error() string { return "invalid account" }

// Resolver errors.

type InvalidRecordError struct{}

func (e *InvalidRecordError) Error() string { return "invalid resolver record" }
func (e *InvalidRecordError) Unwrap() error { return ErrInvalidRecord }

type InvalidContentTypeError struct{ ContentType *big.Int }

func (e *InvalidContentTypeError) Error() string {
	return "invalid ABI content type " + e.ContentType.String()
}
func (e *InvalidContentTypeError) Unwrap() error { return ErrInvalidContentType }

type InvalidEVMAddressError struct{ Data []byte }

func (e *InvalidEVMAddressError) Error() string {
	return "invalid EVM address 0x" + hex.EncodeToString(e.Data)
}
func (e *InvalidEVMAddressError) Unwrap() error { return ErrInvalidEVMAddress }

// Factory and proxy errors.

type VerificationFailedError struct{ Proxy common.Address }

func (e *VerificationFailedError) Error() string {
	return "proxy " + e.Proxy.Hex() + " failed verification"
}
func (e *VerificationFailedError) Unwrap() error { return ErrVerificationFailed }

// ProxyError is any OpenZeppelin proxy/initializer/UUPS custom error.
type ProxyError struct {
	Name string
	// Data is the error's ABI-encoded arguments.
	Data []byte
}

func (e *ProxyError) Error() string { return "proxy: " + e.Name }

// Reverse errors.

type UnauthorizedNamerError struct{ Namer common.Address }

func (e *UnauthorizedNamerError) Error() string {
	return e.Namer.Hex() + " is not authorised to name this account"
}
func (e *UnauthorizedNamerError) Unwrap() error { return ErrUnauthorizedNamer }

// OwnableError is an OpenZeppelin Ownable custom error.
type OwnableError struct {
	Name    string
	Account common.Address
}

func (e *OwnableError) Error() string { return "ownable: " + e.Name + " " + e.Account.Hex() }

// decoder translates the custom errors of the v2 contracts.
var decoder = buildDecoder()

// translate decodes a revert from a v2 contract, then from the Universal
// Resolver and helper, whose errors the root package owns.
func translate(err error) error {
	return ens.DecodeRevert(decoder.Translate(err))
}

// DecodeRevert translates a revert error from any v2 contract into a typed
// error. Errors without a recognised payload are returned unchanged;
// Error(string) reverts from mainnet USDC and DAI about allowance or balance
// map to ErrInsufficientAllowance and ErrInsufficientBalance.
func DecodeRevert(err error) error {
	out := translate(err)
	var s *ens.StringRevertError
	if errors.As(out, &s) {
		switch {
		case strings.Contains(s.Reason, "allowance"):
			return fmt.Errorf("%w: %s", ErrInsufficientAllowance, s.Reason)
		case strings.Contains(s.Reason, "balance"):
			return fmt.Errorf("%w: %s", ErrInsufficientBalance, s.Reason)
		}
	}
	return out
}

func unixTime(seconds uint64) time.Time { return time.Unix(int64(seconds), 0).UTC() }

func buildDecoder() *revert.Decoder {
	d := revert.NewDecoder()
	addRegistrarErrors(d)
	addRegistryErrors(d)
	addAccessControlErrors(d)
	addResolverErrors(d)
	addFactoryErrors(d)
	return d
}

// addRegistrarErrors covers the registrar, the v1 renewer (which shares the
// registrar's errors), the rent price oracle and the payment token.
func addRegistrarErrors(d *revert.Decoder) {
	r := ethregistrar.NewETHRegistrar()
	revert.Add(d, ethregistrar.ETHRegistrarUnexpiredCommitmentExistsErrorID(), r.UnpackUnexpiredCommitmentExistsError,
		func(e *ethregistrar.ETHRegistrarUnexpiredCommitmentExists) error {
			return &UnexpiredCommitmentExistsError{Commitment: e.Commitment}
		})
	revert.Add(d, ethregistrar.ETHRegistrarCommitmentTooNewErrorID(), r.UnpackCommitmentTooNewError,
		func(e *ethregistrar.ETHRegistrarCommitmentTooNew) error {
			return &CommitmentTooNewError{Commitment: e.Commitment, ValidFrom: unixTime(e.ValidFrom), BlockTime: unixTime(e.BlockTimestamp)}
		})
	revert.Add(d, ethregistrar.ETHRegistrarCommitmentTooOldErrorID(), r.UnpackCommitmentTooOldError,
		func(e *ethregistrar.ETHRegistrarCommitmentTooOld) error {
			return &CommitmentTooOldError{Commitment: e.Commitment, ValidTo: unixTime(e.ValidTo), BlockTime: unixTime(e.BlockTimestamp)}
		})
	revert.Add(d, ethregistrar.ETHRegistrarNameNotAvailableErrorID(), r.UnpackNameNotAvailableError,
		func(e *ethregistrar.ETHRegistrarNameNotAvailable) error {
			return &NameNotAvailableError{Label: e.Label}
		})
	revert.Add(d, ethregistrar.ETHRegistrarDurationTooShortErrorID(), r.UnpackDurationTooShortError,
		func(e *ethregistrar.ETHRegistrarDurationTooShort) error {
			return &DurationTooShortError{Duration: time.Duration(e.Duration) * time.Second, Min: time.Duration(e.MinDuration) * time.Second}
		})
	revert.Add(d, ethregistrar.ETHRegistrarNameNotRenewableErrorID(), r.UnpackNameNotRenewableError,
		func(e *ethregistrar.ETHRegistrarNameNotRenewable) error {
			return &NameNotRenewableError{Label: e.Label}
		})
	revert.Add(d, ethregistrar.ETHRegistrarSafeERC20FailedOperationErrorID(), r.UnpackSafeERC20FailedOperationError,
		func(e *ethregistrar.ETHRegistrarSafeERC20FailedOperation) error {
			return &SafeERC20FailedOperationError{Token: e.Token}
		})
	revert.Add(d, ethregistrar.ETHRegistrarInvalidOwnerErrorID(), r.UnpackInvalidOwnerError,
		func(*ethregistrar.ETHRegistrarInvalidOwner) error { return &InvalidOwnerError{} })
	revert.Add(d, ethregistrar.ETHRegistrarMaxCommitmentAgeTooLowErrorID(), r.UnpackMaxCommitmentAgeTooLowError,
		func(*ethregistrar.ETHRegistrarMaxCommitmentAgeTooLow) error {
			return errors.New("max commitment age too low")
		})
	revert.Add(d, ethregistrar.ETHRegistrarOwnableUnauthorizedAccountErrorID(), r.UnpackOwnableUnauthorizedAccountError,
		func(e *ethregistrar.ETHRegistrarOwnableUnauthorizedAccount) error {
			return &OwnableError{Name: "unauthorized account", Account: e.Account}
		})
	revert.Add(d, ethregistrar.ETHRegistrarOwnableInvalidOwnerErrorID(), r.UnpackOwnableInvalidOwnerError,
		func(e *ethregistrar.ETHRegistrarOwnableInvalidOwner) error {
			return &OwnableError{Name: "invalid owner", Account: e.Owner}
		})

	o := rentpriceoracle.NewStandardRentPriceOracle()
	revert.Add(d, rentpriceoracle.StandardRentPriceOracleNotValidErrorID(), o.UnpackNotValidError,
		func(e *rentpriceoracle.StandardRentPriceOracleNotValid) error { return &NotValidError{Label: e.Label} })
	revert.Add(d, rentpriceoracle.StandardRentPriceOraclePaymentTokenNotSupportedErrorID(), o.UnpackPaymentTokenNotSupportedError,
		func(e *rentpriceoracle.StandardRentPriceOraclePaymentTokenNotSupported) error {
			return &PaymentTokenNotSupportedError{Token: e.PaymentToken}
		})

	t := erc20.NewERC20()
	revert.Add(d, erc20.ERC20ERC20InsufficientAllowanceErrorID(), t.UnpackERC20InsufficientAllowanceError,
		func(e *erc20.ERC20ERC20InsufficientAllowance) error {
			return &InsufficientAllowanceError{Spender: e.Spender, Have: e.Allowance, Required: e.Needed}
		})
	revert.Add(d, erc20.ERC20ERC20InsufficientBalanceErrorID(), t.UnpackERC20InsufficientBalanceError,
		func(e *erc20.ERC20ERC20InsufficientBalance) error {
			return &InsufficientBalanceError{Have: e.Balance, Required: e.Needed}
		})

	a := reverseregistraradapter.NewReverseRegistrarAdapter()
	revert.Add(d, reverseregistraradapter.ReverseRegistrarAdapterUnauthorizedNamerErrorID(), a.UnpackUnauthorizedNamerError,
		func(e *reverseregistraradapter.ReverseRegistrarAdapterUnauthorizedNamer) error {
			return &UnauthorizedNamerError{Namer: e.Namer}
		})

	// UnauthorizedCaller(address) is raised by the migration controllers and
	// the wrapper registry, for which this package has no binding.
	d.AddNamed("UnauthorizedCaller(address)", func(args []byte) error {
		return fmt.Errorf("%w: caller %s", ErrUnauthorized, common.BytesToAddress(args).Hex())
	})
}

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
}

// addAccessControlErrors covers EnhancedAccessControl, which registries and
// resolvers share.
func addAccessControlErrors(d *revert.Decoder) {
	r := permissionedregistry.NewPermissionedRegistry()
	revert.Add(d, permissionedregistry.PermissionedRegistryEACUnauthorizedAccountRolesErrorID(), r.UnpackEACUnauthorizedAccountRolesError,
		func(e *permissionedregistry.PermissionedRegistryEACUnauthorizedAccountRoles) error {
			return &UnauthorizedRolesError{Resource: e.Resource, Roles: mustRoles(e.RoleBitmap), Account: e.Account}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryEACCannotGrantRolesErrorID(), r.UnpackEACCannotGrantRolesError,
		func(e *permissionedregistry.PermissionedRegistryEACCannotGrantRoles) error {
			return &CannotGrantRolesError{Resource: e.Resource, Roles: mustRoles(e.RoleBitmap), Account: e.Account}
		})
	revert.Add(d, permissionedregistry.PermissionedRegistryEACCannotRevokeRolesErrorID(), r.UnpackEACCannotRevokeRolesError,
		func(e *permissionedregistry.PermissionedRegistryEACCannotRevokeRoles) error {
			return &CannotRevokeRolesError{Resource: e.Resource, Roles: mustRoles(e.RoleBitmap), Account: e.Account}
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
