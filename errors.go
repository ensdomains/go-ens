// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import (
	"errors"

	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ensdomains/go-ens/v5/registrar"
)

// Sentinel errors. Compare with errors.Is; the typed errors in this package
// and in the v1 and v2 packages unwrap to them.
var (
	// ErrUnregistered is returned when a name has no resolver anywhere up its
	// parent chain.
	ErrUnregistered = errors.New("ens: unregistered name")
	// ErrNotSet is returned by a read of something that is not set: a
	// record a resolver has no value for, or the primary name of an address
	// that has none.
	ErrNotSet = errors.New("ens: not set")
	// ErrUnsupportedProfile is returned when the resolver does not implement
	// the requested record profile (for example pubkey on a v2
	// PermissionedResolver).
	ErrUnsupportedProfile = errors.New("ens: resolver profile not supported")
	// ErrNot2LD is returned when an operation that only applies to
	// second-level .eth names is given another name.
	ErrNot2LD = errors.New("ens: name is not a second-level .eth name")
	// ErrNotENSv2 is returned when the configured Universal Resolver is not
	// UniversalResolverV2.
	ErrNotENSv2 = errors.New("ens: universal resolver is not ENSv2")
)

// Registrar sentinels, re-exported from package registrar.
var (
	ErrNameNotAvailable    = registrar.ErrNameNotAvailable
	ErrCommitmentTooNew    = registrar.ErrCommitmentTooNew
	ErrCommitmentTooOld    = registrar.ErrCommitmentTooOld
	ErrUnexpiredCommitment = registrar.ErrUnexpiredCommitment
	ErrDurationTooShort    = registrar.ErrDurationTooShort
	ErrNameNotRenewable    = registrar.ErrNameNotRenewable
)

// Re-exported revert error types, so callers do not need the internal package.
type (
	// StringRevertError is a revert carrying Error(string).
	StringRevertError = revert.StringRevertError
	// PanicError is a revert carrying Panic(uint256).
	PanicError = revert.PanicError
	// EmptyRevertError is a revert with no payload.
	EmptyRevertError = revert.EmptyRevertError
	// UnknownRevertError is a revert whose selector no decoder recognises.
	UnknownRevertError = revert.UnknownRevertError
)
