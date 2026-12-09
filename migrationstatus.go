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
	"strings"
	"time"

	"github.com/ensdomains/go-ens/v5/internal/legacy"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ethereum/go-ethereum/common"
)

// MigrationState is where a second-level .eth name stands in the v1 to v2
// migration.
type MigrationState int

const (
	// MigrationStateUnknown: the v2 registry has no record of the label
	// (expiry 0). It was never seeded. On a chain with the v1 contracts,
	// V1Owner, Owner and V1Expiry say whether the v1 registrar holds it.
	MigrationStateUnknown MigrationState = iota
	// MigrationStateAvailable: registrable on v2 once the registrar is enabled.
	MigrationStateAvailable
	// MigrationStateV1Reserved: an unmigrated v1 name. Its owner is in the v1
	// BaseRegistrar or NameWrapper and it renews through ETHRenewerV1.
	MigrationStateV1Reserved
	// MigrationStateV1ReservedGrace: the reservation lapsed less than the
	// grace period ago; still claimable only by its v1 owner.
	MigrationStateV1ReservedGrace
	// MigrationStateMigratedFromV1: registered on v2 and carrying the
	// WAS_RESERVED role, that is migrated from v1.
	MigrationStateMigratedFromV1
	// MigrationStateNativeV2: registered directly on v2.
	MigrationStateNativeV2
	// MigrationStateV2Expired: a v2 registration that lapsed; its former
	// owner may renew within the grace period.
	MigrationStateV2Expired
)

func (s MigrationState) String() string {
	switch s {
	case MigrationStateAvailable:
		return "available"
	case MigrationStateV1Reserved:
		return "v1-reserved"
	case MigrationStateV1ReservedGrace:
		return "v1-reserved-grace"
	case MigrationStateMigratedFromV1:
		return "migrated-from-v1"
	case MigrationStateNativeV2:
		return "native-v2"
	case MigrationStateV2Expired:
		return "v2-expired"
	case MigrationStateUnknown:
		return "unknown"
	default:
		return "unknown"
	}
}

// MigrationStatus describes a second-level .eth name's migration state.
type MigrationStatus struct {
	Label string
	State MigrationState
	// Expiry is the v2 registry expiry (for reserved names the v1 expiry
	// plus the migration bonus); zero when unknown.
	Expiry time.Time
	// GraceEnds is Expiry plus the registrar grace period, when relevant.
	GraceEnds time.Time
	// Owner is the current owner: the v2 token owner for registered names,
	// the v1 owner for reserved ones.
	Owner common.Address
	// LatestOwner is the v2 registry's latest owner, even if expired.
	LatestOwner common.Address
	// TokenID and Resource are the current v2 identifiers; nil unless the
	// name is registered on v2.
	TokenID  *big.Int
	Resource *big.Int

	// V1Owner is BaseRegistrar.ownerOf for reserved names; it equals the
	// NameWrapper when the name is wrapped. ownerOf reverts once the v1
	// registration has expired, so for an unwrapped name in its v1 grace
	// period V1Owner and Owner are zero; a wrapped one is still detected
	// through the v1 registry and reports the NameWrapper owner.
	V1Owner common.Address
	// V1Expiry is when the v1 registrar's registration ends; ETHRenewerV1
	// keeps it in step with Expiry.
	V1Expiry time.Time
	Wrapped  bool
	Fuses    uint32
	// Locked is true when the wrapped name has CANNOT_UNWRAP burned, which
	// routes its migration through the LockedMigrationController.
	Locked bool
}

// Registry status values of IPermissionedRegistry.

// MigrationStatus reports where a second-level .eth name stands in the
// migration. name may be "label" or "label.eth"; anything else returns
// ErrNot2LD.
func (c *Client) MigrationStatus(ctx context.Context, name string) (*MigrationStatus, error) {
	label, err := ethLabel(name)
	if err != nil {
		return nil, err
	}
	reg := c.Registries().ETHRegistry()
	state, err := reg.State(ctx, label)
	if err != nil {
		return nil, fmt.Errorf("eth registry: %w", err)
	}
	st := &MigrationStatus{Label: label, LatestOwner: state.LatestOwner, Expiry: state.Expiry}
	grace, err := c.gracePeriod(ctx)
	if err != nil {
		return nil, err
	}
	if !st.Expiry.IsZero() {
		st.GraceEnds = st.Expiry.Add(grace)
	}
	now, err := c.ChainTime(ctx)
	if err != nil {
		return nil, err
	}

	switch state.Status {
	case registry.StatusRegistered:
		st.TokenID = state.TokenID
		st.Resource = state.Resource
		if st.Owner, err = reg.Owner(ctx, label); err != nil {
			return nil, err
		}
		was, err := reg.HasRoles(ctx, label, registry.NewRoles(registry.RoleWasReserved), st.Owner)
		if err != nil {
			return nil, err
		}
		st.State = MigrationStateNativeV2
		if was {
			st.State = MigrationStateMigratedFromV1
		}
		return st, nil
	case registry.StatusReserved:
		st.State = MigrationStateV1Reserved
		return st, c.fillV1Owner(ctx, st)
	case registry.StatusAvailable:
		switch {
		case st.Expiry.IsZero():
			// Never seeded on v2. The v1 registrar may still hold it: on
			// a chain or fork where reservations were not seeded, or for a
			// name registered on v1 after they were.
			st.State = MigrationStateUnknown
			if c.conn.Config.V1.BaseRegistrar != (common.Address{}) {
				if err := c.fillV1Owner(ctx, st); err != nil {
					return nil, err
				}
				return st, c.dropLapsedV1(ctx, st, now)
			}
		case !now.Before(st.GraceEnds):
			st.State = MigrationStateAvailable
		case state.LatestOwner != (common.Address{}):
			st.State = MigrationStateV2Expired
		default:
			st.State = MigrationStateV1ReservedGrace
			return st, c.fillV1Owner(ctx, st)
		}
		return st, nil
	default:
		return nil, fmt.Errorf("ens: eth registry: unknown status %d for %q", state.Status, label)
	}
}

// fillV1Owner looks the name up in the v1 BaseRegistrar and NameWrapper.
func (c *Client) fillV1Owner(ctx context.Context, st *MigrationStatus) error {
	v1 := legacy.New(&c.conn)
	labelHash, err := names.LabelHash(st.Label)
	if err != nil {
		return err
	}
	node, err := names.NameHash(st.Label + ".eth")
	if err != nil {
		return err
	}
	if st.V1Expiry, err = v1.Expiry(ctx, labelHash); err != nil {
		return err
	}
	wrapper := c.conn.Config.V1.NameWrapper
	owner, err := v1.Registrant(ctx, labelHash)
	if err != nil {
		return err
	}
	if owner == (common.Address{}) {
		// The registrar reports no owner once the v1 registration has
		// expired, including the grace period in which it can still be
		// renewed. The registry still says whether the name is wrapped,
		// and the NameWrapper keeps its data until grace ends.
		controller, err := v1.Owner(ctx, node)
		if err != nil {
			return err
		}
		if wrapper == (common.Address{}) || controller != wrapper {
			return nil
		}
		owner = wrapper
	}
	st.V1Owner = owner
	st.Owner = owner
	if wrapper == (common.Address{}) || owner != wrapper {
		return nil
	}
	st.Wrapped = true
	data, err := v1.Wrapped(ctx, node)
	if err != nil {
		return err
	}
	st.Owner = data.Owner
	st.Fuses = uint32(data.Fuses)
	st.Locked = data.Fuses.Has(legacy.FuseCannotUnwrap)
	return nil
}

// dropLapsedV1 makes a name the v2 registry never saw available once its v1
// registration is past the v1 grace period. The BaseRegistrar keeps the
// expiry of a lapsed name, and the NameWrapper its last owner, for ever.
func (c *Client) dropLapsedV1(ctx context.Context, st *MigrationStatus, now time.Time) error {
	if st.V1Expiry.IsZero() || now.Before(st.V1Expiry) {
		return nil
	}
	grace, err := legacy.New(&c.conn).GracePeriod(ctx)
	if err != nil {
		return err
	}
	if now.Before(st.V1Expiry.Add(grace)) {
		return nil
	}
	st.State = MigrationStateAvailable
	st.Owner, st.V1Owner = common.Address{}, common.Address{}
	st.Wrapped, st.Fuses, st.Locked = false, 0, false
	return nil
}

// gracePeriod reads ETHRegistrar.GRACE_PERIOD and caches it after the first
// successful read: it is a contract constant. A failed read is not cached.
// The lock guards only the cached value, never the RPC.
func (c *Client) gracePeriod(ctx context.Context) (time.Duration, error) {
	c.grace.mu.Lock()
	cached := c.grace.value
	c.grace.mu.Unlock()
	if cached != 0 {
		return cached, nil
	}
	grace, err := c.Registrars().ETHRegistrar().GracePeriod(ctx)
	if err != nil {
		return 0, fmt.Errorf("eth registrar grace period: %w", err)
	}
	c.grace.mu.Lock()
	c.grace.value = grace
	c.grace.mu.Unlock()
	return grace, nil
}

// ethLabel extracts the label of a second-level .eth name ("label" or
// "label.eth"), normalised.
func ethLabel(name string) (string, error) {
	n, err := names.Normalize(strings.TrimSuffix(name, "."))
	if err != nil {
		return "", err
	}
	parts := strings.Split(n, ".")
	switch {
	case len(parts) == 1 && parts[0] != "":
		return parts[0], nil
	case len(parts) == 2 && parts[1] == "eth" && parts[0] != "":
		return parts[0], nil
	default:
		return "", fmt.Errorf("%q: %w", name, ErrNot2LD)
	}
}
