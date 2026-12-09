// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package registrar

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/erc20"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/ethregistrar"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/rentpriceoracle"
	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ethereum/go-ethereum/common"
)

// Sentinels for errors.Is.
var (
	ErrNameNotAvailable    = errors.New("ens: name not available")
	ErrCommitmentTooNew    = errors.New("ens: commitment too new")
	ErrCommitmentTooOld    = errors.New("ens: commitment too old")
	ErrUnexpiredCommitment = errors.New("ens: unexpired commitment exists")
	ErrDurationTooShort    = errors.New("ens: duration too short")
	ErrNameNotRenewable    = errors.New("ens: name not renewable")
)

var (
	ErrInsufficientAllowance    = errors.New("ens: insufficient ERC-20 allowance")
	ErrInsufficientBalance      = errors.New("ens: insufficient ERC-20 balance")
	ErrPaymentFailed            = errors.New("ens: ERC-20 payment failed")
	ErrPaymentTokenNotSupported = errors.New("ens: payment token not supported")
	ErrInvalidLabel             = errors.New("ens: label is not valid")
	ErrMixedRenewers            = errors.New("ens: labels route to different renewers")
	ErrCommitmentExpired        = errors.New("ens: commitment expired")
	ErrNoCommitment             = errors.New("ens: no commitment found")
)

// NameNotAvailableError reports that the label is registered, reserved or in grace.
type NameNotAvailableError struct{ Label string }

func (e *NameNotAvailableError) Error() string {
	return fmt.Sprintf("ens: name %q not available", e.Label)
}
func (e *NameNotAvailableError) Unwrap() error { return ErrNameNotAvailable }

// CommitmentTooNewError reports a register call before MIN_COMMITMENT_AGE elapsed.
type CommitmentTooNewError struct {
	Commitment [32]byte
	ValidFrom  time.Time
	BlockTime  time.Time
}

func (e *CommitmentTooNewError) Error() string {
	return fmt.Sprintf("ens: commitment too new: valid from %s (block time %s)", e.ValidFrom.UTC().Format(time.RFC3339), e.BlockTime.UTC().Format(time.RFC3339))
}
func (e *CommitmentTooNewError) Unwrap() error { return ErrCommitmentTooNew }

// CommitmentTooOldError reports a register call after MAX_COMMITMENT_AGE elapsed.
type CommitmentTooOldError struct {
	Commitment [32]byte
	ValidTo    time.Time
	BlockTime  time.Time
}

func (e *CommitmentTooOldError) Error() string {
	return fmt.Sprintf("ens: commitment too old: valid until %s (block time %s)", e.ValidTo.UTC().Format(time.RFC3339), e.BlockTime.UTC().Format(time.RFC3339))
}
func (e *CommitmentTooOldError) Unwrap() error { return ErrCommitmentTooOld }

// UnexpiredCommitmentExistsError reports that the same commitment was made recently.
type UnexpiredCommitmentExistsError struct{ Commitment [32]byte }

func (e *UnexpiredCommitmentExistsError) Error() string {
	return "ens: unexpired commitment exists; use a new secret"
}
func (e *UnexpiredCommitmentExistsError) Unwrap() error { return ErrUnexpiredCommitment }

// DurationTooShortError reports a duration below the registrar minimum.
type DurationTooShortError struct{ Duration, Min time.Duration }

func (e *DurationTooShortError) Error() string {
	return fmt.Sprintf("ens: duration %s is shorter than the minimum %s", e.Duration, e.Min)
}
func (e *DurationTooShortError) Unwrap() error { return ErrDurationTooShort }

// NameNotRenewableError reports that the renewer cannot renew the label in its state.
type NameNotRenewableError struct{ Label string }

func (e *NameNotRenewableError) Error() string {
	return fmt.Sprintf("ens: name %q not renewable", e.Label)
}
func (e *NameNotRenewableError) Unwrap() error { return ErrNameNotRenewable }

// NotValidError reports that the oracle rejects the label.
type NotValidError struct{ Label string }

func (e *NotValidError) Error() string { return fmt.Sprintf("ens: label %q is not valid", e.Label) }
func (e *NotValidError) Unwrap() error { return ErrInvalidLabel }

// PaymentTokenNotSupportedError reports a token the oracle does not price in.
type PaymentTokenNotSupportedError struct{ Token common.Address }

func (e *PaymentTokenNotSupportedError) Error() string {
	return fmt.Sprintf("ens: payment token %s not supported", e.Token.Hex())
}
func (e *PaymentTokenNotSupportedError) Unwrap() error { return ErrPaymentTokenNotSupported }

// SafeERC20FailedOperationError reports a token that returned false on transfer.
type SafeERC20FailedOperationError struct{ Token common.Address }

func (e *SafeERC20FailedOperationError) Error() string {
	return fmt.Sprintf("ens: ERC-20 operation on %s failed", e.Token.Hex())
}
func (e *SafeERC20FailedOperationError) Unwrap() error { return ErrPaymentFailed }

// InsufficientAllowanceError is raised client-side before a payment that
// would fail, or decoded from an OpenZeppelin v5 token revert.
type InsufficientAllowanceError struct {
	Token, Spender common.Address
	Required, Have *big.Int
}

func (e *InsufficientAllowanceError) Error() string {
	return fmt.Sprintf("ens: allowance of %s for %s is %s, need %s", e.Token.Hex(), e.Spender.Hex(), e.Have, e.Required)
}
func (e *InsufficientAllowanceError) Unwrap() error { return ErrInsufficientAllowance }

// InsufficientBalanceError is raised client-side before a payment that
// would fail, or decoded from an OpenZeppelin v5 token revert.
type InsufficientBalanceError struct {
	Token          common.Address
	Required, Have *big.Int
}

func (e *InsufficientBalanceError) Error() string {
	return fmt.Sprintf("ens: balance of %s is %s, need %s", e.Token.Hex(), e.Have, e.Required)
}
func (e *InsufficientBalanceError) Unwrap() error { return ErrInsufficientBalance }

// decoder translates the custom errors of the registrar, the renewer, the
// price oracle and the payment token, and those of the registry.
var decoder = newDecoder()

func newDecoder() *revert.Decoder {
	d := revert.NewDecoder()
	registry.AddErrors(d)
	AddErrors(d)
	return d
}

// AddErrors registers this package's revert errors with a decoder.
func AddErrors(d *revert.Decoder) { addRegistrarErrors(d) }

// DecodeRevert translates a revert error from the registrar, the renewer,
// the price oracle or a payment token into a typed error. Errors without a
// recognised payload are returned unchanged; Error(string) reverts from
// mainnet USDC and DAI about allowance or balance map to
// ErrInsufficientAllowance and ErrInsufficientBalance.
func DecodeRevert(err error) error {
	out := decoder.Translate(err)
	var s *revert.StringRevertError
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

// seconds converts an on-chain duration, capped at the longest a
// time.Duration holds (about 292 years).
func seconds(n uint64) time.Duration {
	if n > uint64(math.MaxInt64/int64(time.Second)) {
		return math.MaxInt64
	}
	return time.Duration(n) * time.Second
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
		func(*ethregistrar.ETHRegistrarInvalidOwner) error { return &registry.InvalidOwnerError{} })
	revert.Add(d, ethregistrar.ETHRegistrarMaxCommitmentAgeTooLowErrorID(), r.UnpackMaxCommitmentAgeTooLowError,
		func(*ethregistrar.ETHRegistrarMaxCommitmentAgeTooLow) error {
			return errors.New("ens: max commitment age too low")
		})
	revert.Add(d, ethregistrar.ETHRegistrarOwnableUnauthorizedAccountErrorID(), r.UnpackOwnableUnauthorizedAccountError,
		func(e *ethregistrar.ETHRegistrarOwnableUnauthorizedAccount) error {
			return &registry.OwnableError{Name: "unauthorized account", Account: e.Account}
		})
	revert.Add(d, ethregistrar.ETHRegistrarOwnableInvalidOwnerErrorID(), r.UnpackOwnableInvalidOwnerError,
		func(e *ethregistrar.ETHRegistrarOwnableInvalidOwner) error {
			return &registry.OwnableError{Name: "invalid owner", Account: e.Owner}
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
}
