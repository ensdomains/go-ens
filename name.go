// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ensdomains/go-ens/v5/internal/legacy"
	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/registrar"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ensdomains/go-ens/v5/resolver"
	"github.com/ethereum/go-ethereum/common"
)

// NameState says which contracts hold a name, which decides where its
// writes go.
type NameState int

// Name states.
const (
	// StateAvailable: nobody holds the name. For a .eth name it can be
	// registered; another name can be created by its parent's owner.
	StateAvailable NameState = iota
	// StateUnmigrated: the ENS v1 contracts hold the name: the v1 registry,
	// with the .eth registrar or the NameWrapper.
	StateUnmigrated
	// StateRegistered: an ENS v2 registry holds the name, whether it was
	// registered there or migrated from v1.
	StateRegistered
	// StateGrace: a .eth name whose registration has expired but can still
	// be renewed. Only Renew applies.
	StateGrace
)

func (s NameState) String() string {
	switch s {
	case StateAvailable:
		return "available"
	case StateUnmigrated:
		return "unmigrated"
	case StateRegistered:
		return "registered"
	case StateGrace:
		return "grace"
	default:
		return fmt.Sprintf("unknown(%d)", int(s))
	}
}

// Errors of Name.
var (
	// ErrUnsupportedInState is returned by a Name operation that has no
	// route for the name's state. The error is an *UnsupportedInStateError.
	ErrUnsupportedInState = errors.New("ens: operation not supported in the name's state")
	// ErrNoResolver is returned by a record write on a name with no resolver.
	ErrNoResolver = errors.New("ens: name has no resolver")
	// ErrResolverNotWritable is returned by a record write on a name whose
	// resolver is a read-only mirror or of a kind this module cannot write.
	ErrResolverNotWritable = errors.New("ens: resolver is not writable")
	// ErrFuseBurned is the NameWrapper's refusal of an operation whose fuse
	// has been burned on a wrapped name.
	ErrFuseBurned = legacy.ErrOperationProhibited
	// ErrWrapperUnauthorized is the NameWrapper's refusal of a sender that
	// neither owns a wrapped name nor is approved for it.
	ErrWrapperUnauthorized = legacy.ErrUnauthorised
)

// UnsupportedInStateError reports a Name operation with no route for the
// name's state.
type UnsupportedInStateError struct {
	Op    string
	Name  string
	State NameState
}

func (e *UnsupportedInStateError) Error() string {
	return fmt.Sprintf("ens: %s is not supported for %q, which is %s", e.Op, e.Name, e.State)
}

// Unwrap returns ErrUnsupportedInState.
func (e *UnsupportedInStateError) Unwrap() error { return ErrUnsupportedInState }

// Name is a snapshot of one name: who holds it, in which contracts, until
// when, and through which resolver. Client.Name reads it at one block and
// every accessor answers from the snapshot; Refresh reads it again.
//
// The write methods choose the contract from the snapshot, so the caller
// does not need to know whether the name has migrated to ENS v2. They
// return an unsigned Call or a Plan for Client.Send and Client.Execute. An
// operation the name's state has no route for returns an
// *UnsupportedInStateError.
//
// Only the route comes from the snapshot. What a plan has to read to be
// built (the payer's balance and allowance, the registry's transfer
// checks, whether a subregistry exists) is read when the plan is made, at
// the block of the client the name came from.
type Name struct {
	base   *Client // the client the name came from
	client *Client // base pinned to the snapshot block

	name      string
	label     string
	parent    string
	node      [32]byte
	labelHash [32]byte

	state    NameState
	owner    common.Address
	manager  common.Address
	expiry   time.Time
	resolver common.Address
	family   ResolverFamily
	wrapped  bool
	fuses    legacy.Fuses

	// registry holds the label when the name is registered on v2.
	registry *registry.Registry
}

// Name reads a snapshot of a name. When the client is not pinned to a block
// with At, the snapshot is taken at the latest block.
func (c *Client) Name(ctx context.Context, name string) (*Name, error) {
	n, err := c.newName(name)
	if err != nil {
		return nil, err
	}
	return n, n.Refresh(ctx)
}

// newName parses a name without reading the chain.
func (c *Client) newName(name string) (*Name, error) {
	normal, err := names.Normalize(strings.TrimSuffix(name, "."))
	if err != nil {
		return nil, err
	}
	if normal == "" {
		return nil, errors.New("ens: empty name")
	}
	n := &Name{base: c, client: c, name: normal, label: normal}
	if i := strings.IndexByte(normal, '.'); i > 0 {
		n.label, n.parent = normal[:i], normal[i+1:]
	}
	if n.node, err = names.NameHash(normal); err != nil {
		return nil, err
	}
	if n.labelHash, err = names.LabelHash(n.label); err != nil {
		return nil, err
	}
	return n, nil
}

// Refresh reads the snapshot again: at the latest block, or at the block
// the client the name came from is pinned to.
func (n *Name) Refresh(ctx context.Context) error {
	c, err := n.base.pinned(ctx)
	if err != nil {
		return err
	}
	var fresh Name
	// With WithReadYourWrites, a read that fails for another reason than a
	// revert is tried again: a node behind the head does not have the
	// snapshot block yet.
	err = c.conn.Lag.Retry(ctx, func() error {
		fresh = Name{base: n.base, client: c, name: n.name, label: n.label, parent: n.parent, node: n.node, labelHash: n.labelHash}
		return fresh.load(ctx)
	}, func(err error) bool { return !revert.IsRevert(err) })
	if err != nil {
		return err
	}
	*n = fresh
	return nil
}

// pinned returns the client itself when it reads at a fixed block, and
// otherwise one pinned to the latest block, so the reads of one snapshot
// cannot straddle two.
func (c *Client) pinned(ctx context.Context) (*Client, error) {
	if c.conn.Block != nil {
		return c, nil
	}
	header, err := c.conn.Backend.HeaderByNumber(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("ens: read block header: %w", err)
	}
	return c.At(header.Number), nil
}

// is2LD reports a second-level .eth name.
func (n *Name) is2LD() bool { return n.parent == "eth" }

func (n *Name) load(ctx context.Context) error {
	if err := n.loadOwnership(ctx); err != nil {
		return err
	}
	var err error
	switch n.state {
	case StateRegistered:
		n.resolver, err = n.registry.Resolver(ctx, n.label)
	case StateUnmigrated:
		n.resolver, err = legacy.New(&n.client.conn).Resolver(ctx, n.node)
	case StateAvailable, StateGrace:
	}
	if err != nil {
		return err
	}
	n.family, err = n.client.resolverFamily(ctx, n.resolver)
	return err
}

// loadOwnership reads who holds the name and in which contracts: everything
// in the snapshot but the resolver.
func (n *Name) loadOwnership(ctx context.Context) error {
	v1 := legacy.New(&n.client.conn)
	if n.is2LD() {
		return n.load2LD(ctx, v1)
	}
	return n.loadOther(ctx, v1)
}

// load2LD reads a second-level .eth name, whose state the .eth registry
// records for both generations.
func (n *Name) load2LD(ctx context.Context, v1 *legacy.Client) error {
	ms, err := n.client.MigrationStatus(ctx, n.name)
	if err != nil {
		return err
	}
	n.owner, n.manager, n.expiry = ms.Owner, ms.Owner, ms.Expiry
	switch ms.State {
	case MigrationStateNativeV2, MigrationStateMigratedFromV1:
		n.state = StateRegistered
		n.registry = n.client.Registries().ETHRegistry()
	case MigrationStateV1Reserved:
		return n.loadV1Held(ctx, v1, ms)
	case MigrationStateUnknown:
		// Not seeded on v2; the v1 registrar holds it if it has an owner
		// or a registration there.
		if ms.V1Owner != (common.Address{}) || !ms.V1Expiry.IsZero() {
			return n.loadV1Held(ctx, v1, ms)
		}
		n.state = StateAvailable
	case MigrationStateV1ReservedGrace, MigrationStateV2Expired:
		n.state = StateGrace
	case MigrationStateAvailable:
		n.state = StateAvailable
		n.owner, n.manager = common.Address{}, common.Address{}
	}
	return nil
}

// loadV1Held fills the snapshot of a .eth name the v1 registrar holds.
func (n *Name) loadV1Held(ctx context.Context, v1 *legacy.Client, ms *MigrationStatus) error {
	// A reservation's expiry is later than the v1 registration's. What the
	// owner holds ends with the v1 registration: after it the name can
	// only be renewed, and the registrar reports no owner.
	n.expiry = ms.V1Expiry
	now, err := n.client.ChainTime(ctx)
	if err != nil {
		return err
	}
	if !now.Before(ms.V1Expiry) {
		n.state = StateGrace
		return nil
	}
	n.state = StateUnmigrated
	n.wrapped, n.fuses = ms.Wrapped, legacy.Fuses(ms.Fuses)
	if !ms.Wrapped {
		// The registrant owns the token; the registry owner controls the
		// resolver and subnames, and can be someone else.
		if n.manager, err = v1.Owner(ctx, n.node); err != nil {
			return err
		}
	}
	return nil
}

// loadOther reads any other name: a v2 registry holds it when its parent
// has one and the label is registered there; otherwise the v1 registry may.
func (n *Name) loadOther(ctx context.Context, v1 *legacy.Client) error {
	c := n.client
	parent, err := c.Registries().Helper().ParentRegistry(ctx, n.name)
	if err != nil {
		return err
	}
	if parent != (common.Address{}) {
		reg := c.Registries().Registry(parent)
		st, err := reg.State(ctx, n.label)
		if err != nil {
			return err
		}
		if st.Status == registry.StatusRegistered {
			n.state, n.registry, n.expiry = StateRegistered, reg, st.Expiry
			n.owner, err = reg.Owner(ctx, n.label)
			n.manager = n.owner
			return err
		}
	}
	if c.conn.Config.V1.Registry == (common.Address{}) {
		return nil // the chain has no v1 deployment
	}
	// The v1 registry never forgets a record, so one for this name proves
	// nothing unless v1 is still what serves the name.
	served, err := n.servedByV1(ctx, parent)
	if err != nil || !served {
		return err
	}
	controller, err := v1.Owner(ctx, n.node)
	if err != nil || controller == (common.Address{}) {
		return err
	}
	n.state, n.owner, n.manager = StateUnmigrated, controller, controller
	if controller == c.conn.Config.V1.NameWrapper {
		data, err := v1.Wrapped(ctx, n.node)
		if err != nil {
			return err
		}
		if data.Owner == (common.Address{}) {
			// The wrapper reports no owner for an expired name its parent
			// can no longer control: nobody holds it.
			n.state, n.owner, n.manager = StateAvailable, common.Address{}, common.Address{}
			return nil
		}
		n.wrapped, n.fuses, n.expiry = true, data.Fuses, data.Expiry
		n.owner, n.manager = data.Owner, data.Owner
	}
	return nil
}

// servedByV1 reports whether the v1 registry is what holds a name that has
// no registration in the v2 tree. It is not once the tree reaches the
// name's parent, nor under a .eth name that v2 holds: v2 then resolves the
// name through that ancestor, whatever record v1 still keeps. Names outside
// .eth without a v2 parent resolve through the v1 mirrors.
func (n *Name) servedByV1(ctx context.Context, parentRegistry common.Address) (bool, error) {
	if parentRegistry != (common.Address{}) {
		return false, nil
	}
	labels := strings.Split(n.name, ".")
	if len(labels) < 3 || labels[len(labels)-1] != "eth" {
		return true, nil
	}
	ms, err := n.client.MigrationStatus(ctx, labels[len(labels)-2]+".eth")
	if err != nil {
		return false, err
	}
	switch ms.State {
	case MigrationStateV1Reserved, MigrationStateV1ReservedGrace:
		return true, nil
	case MigrationStateUnknown:
		// Not seeded on v2: v1 holds it if it has a registration there.
		return !ms.V1Expiry.IsZero(), nil
	case MigrationStateNativeV2, MigrationStateMigratedFromV1, MigrationStateV2Expired, MigrationStateAvailable:
	}
	return false, nil
}

// String returns the normalised name.
func (n *Name) String() string { return n.name }

// Block returns the block the snapshot was read at.
func (n *Name) Block() *big.Int { return n.client.Block() }

// State returns which contracts hold the name.
func (n *Name) State() NameState { return n.state }

// Owner returns the account that owns the name: the token owner on v2, the
// registrant of an unmigrated .eth name, the wrapped owner of a wrapped
// name, or the v1 registry owner of any other unmigrated name. It is zero
// for a name nobody holds.
func (n *Name) Owner() common.Address { return n.owner }

// Manager returns the account that may change the name's resolver and
// create subnames. It differs from Owner only for an unwrapped, unmigrated
// .eth name, whose registry owner can be another account than its
// registrant.
func (n *Name) Manager() common.Address { return n.manager }

// Expiry returns when the name expires, or the zero time when it does not.
func (n *Name) Expiry() time.Time { return n.expiry }

// Resolver returns the name's own resolver, or zero when it has none.
func (n *Name) Resolver() common.Address { return n.resolver }

// ResolverFamily returns the kind of the name's resolver.
func (n *Name) ResolverFamily() ResolverFamily { return n.family }

// Wrapped reports whether the v1 NameWrapper holds the name.
func (n *Name) Wrapped() bool { return n.wrapped }

// Fuses returns the NameWrapper fuses burned on a wrapped name, and zero
// for any other. A burned fuse makes the wrapper refuse the operation it
// names with ErrFuseBurned.
func (n *Name) Fuses() Fuses { return Fuses(n.fuses) }

// Locked reports a wrapped name that can no longer be unwrapped.
func (n *Name) Locked() bool { return n.wrapped && n.fuses.Has(legacy.FuseCannotUnwrap) }

func (n *Name) unsupported(op string) error {
	return &UnsupportedInStateError{Op: op, Name: n.name, State: n.state}
}

// SetResolver builds the call that sets the name's resolver. Manager sends it.
func (n *Name) SetResolver(resolver common.Address) (Call, error) {
	switch n.state {
	case StateRegistered:
		return n.registry.SetResolver(n.label, resolver)
	case StateUnmigrated:
		v1 := legacy.New(&n.client.conn)
		if n.wrapped {
			return v1.WrappedSetResolver(n.node, resolver), nil
		}
		return v1.SetResolver(n.node, resolver), nil
	case StateAvailable, StateGrace:
	}
	return Call{}, n.unsupported("SetResolver")
}

// records returns the name's resolver as the family that can write to it.
func (n *Name) records(op string) (*resolver.PermissionedResolver, *resolver.PublicResolverV2, error) {
	if n.state != StateRegistered && n.state != StateUnmigrated {
		return nil, nil, n.unsupported(op)
	}
	if n.resolver == (common.Address{}) {
		return nil, nil, fmt.Errorf("%w: %q", ErrNoResolver, n.name)
	}
	switch n.family {
	case ResolverFamilyPermissioned:
		return n.client.Resolvers().PermissionedResolver(n.resolver), nil, nil
	case ResolverFamilyNodeKeyed:
		// A v1 resolver asks the v1 registry who may write, and the v1
		// registry no longer knows the owner of a name held on v2.
		if n.state == StateRegistered && n.resolver != n.client.conn.Config.V2.PublicResolverV2 {
			return nil, nil, fmt.Errorf("%w: %q is held on v2 but still points at the v1 resolver %s; set a new resolver", ErrResolverNotWritable, n.name, n.resolver.Hex())
		}
		return nil, n.client.Resolvers().PublicResolverAt(n.resolver), nil
	case ResolverFamilyMirror, ResolverFamilyUnknown:
	}
	return nil, nil, fmt.Errorf("%w: %s resolver %s of %q", ErrResolverNotWritable, n.family, n.resolver.Hex(), n.name)
}

// SetAddress builds the call that sets the name's address for a coin type
// in its resolver; an empty address clears it. Use names.CoinTypeETH for the
// Ethereum address.
func (n *Name) SetAddress(coinType uint64, address []byte) (Call, error) {
	permissioned, public, err := n.records("SetAddress")
	if err != nil {
		return Call{}, err
	}
	if permissioned != nil {
		return permissioned.SetAddress(n.name, coinType, address)
	}
	return public.SetMultiAddr(n.name, coinType, address)
}

// SetText builds the call that sets a text record in the name's resolver.
func (n *Name) SetText(key, value string) (Call, error) {
	permissioned, public, err := n.records("SetText")
	if err != nil {
		return Call{}, err
	}
	if permissioned != nil {
		return permissioned.SetText(n.name, key, value)
	}
	return public.SetText(n.name, key, value)
}

// SetContenthash builds the call that sets the contenthash in the name's
// resolver; nil clears it.
func (n *Name) SetContenthash(hash []byte) (Call, error) {
	permissioned, public, err := n.records("SetContenthash")
	if err != nil {
		return Call{}, err
	}
	if permissioned != nil {
		return permissioned.SetContenthash(n.name, hash)
	}
	return public.SetContenthash(n.name, hash)
}

// Transfer plans handing the name to another account. Owner sends it.
//
// On v2 it is the registry's safe transfer; see registry.Registry.Transfer
// for when the registry refuses it, and UnsafeTransfer. A wrapped name moves through the
// NameWrapper. An unwrapped .eth name takes two transactions: the registrar
// hands the registry record to the new owner, then the token.
func (n *Name) Transfer(ctx context.Context, to common.Address) (Plan, error) {
	var plan Plan
	switch n.state {
	case StateRegistered:
		call, err := n.base.Registries().Registry(n.registry.Address()).Transfer(ctx, n.label, to, nil)
		if err != nil {
			return Plan{}, err
		}
		plan.Add(StepTransfer, call)
	case StateUnmigrated:
		v1 := legacy.New(&n.client.conn)
		switch {
		case n.wrapped:
			plan.Add(StepTransfer, v1.WrappedTransfer(n.owner, to, n.node))
		case n.is2LD():
			plan.Add(StepSetManager, v1.Reclaim(n.labelHash, to))
			plan.Add(StepTransfer, v1.TransferRegistrant(n.owner, to, n.labelHash))
		default:
			plan.Add(StepTransfer, v1.SetOwner(n.node, to))
		}
	case StateAvailable, StateGrace:
		return Plan{}, n.unsupported("Transfer")
	}
	return plan, nil
}

// UnsafeTransfer plans handing a name held on v2 to another account without
// the registry's emancipation and sole-assignee checks, for when Transfer
// returns a *registry.TransferUnsafeError: a user registry whose deployer
// keeps root roles is not emancipated, and a name on which another account
// holds a role is not solely the owner's. Other accounts keep the roles they
// were granted on the name. Owner sends it.
func (n *Name) UnsafeTransfer(ctx context.Context, to common.Address) (Plan, error) {
	if n.state != StateRegistered {
		return Plan{}, n.unsupported("UnsafeTransfer")
	}
	call, err := n.base.Registries().Registry(n.registry.Address()).UnsafeTransfer(ctx, n.label, to, nil)
	if err != nil {
		return Plan{}, err
	}
	var plan Plan
	plan.Add(StepTransfer, call)
	return plan, nil
}

// CreateSubname plans creating label.<name> for owner with an optional
// resolver. from is the account that will send the plan: the name's
// Manager.
//
// On v2 the plan deploys and attaches a registry for the name when it has
// none, then registers the label; see registry.Client.PlanCreateSubname. A
// wrapped name creates a wrapped subname. An unwrapped v1 name sets the
// subnode's owner and resolver in one transaction.
func (n *Name) CreateSubname(ctx context.Context, from common.Address, label string, owner, resolver common.Address) (Plan, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return Plan{}, err
	}
	if label == "" {
		return Plan{}, names.ErrEmptyLabel
	}
	sub := label + "." + n.name
	var plan Plan
	switch n.state {
	case StateRegistered:
		p, err := n.base.Registries().PlanCreateSubname(ctx, from, registry.SubnameParams{Name: sub, Owner: owner, Resolver: resolver})
		if err != nil {
			return Plan{}, err
		}
		return p.Plan, nil
	case StateUnmigrated:
		v1 := legacy.New(&n.client.conn)
		if n.wrapped {
			plan.Add(StepRegister, v1.WrappedSetSubnode(n.node, label, owner, resolver))
			return plan, nil
		}
		labelHash, err := names.LabelHash(label)
		if err != nil {
			return Plan{}, err
		}
		plan.Add(StepRegister, v1.SetSubnodeRecord(n.node, labelHash, owner, resolver))
		return plan, nil
	case StateAvailable, StateGrace:
	}
	return Plan{}, n.unsupported("CreateSubname")
}

// Renew plans extending a .eth name, paid by payer in token (the zero
// address is the chain's default payment token). The plan approves the
// price first when payer's allowance is short. A name on v2 renews through
// the ETHRegistrar and an unmigrated one through ETHRenewerV1; anyone may
// pay for a renewal.
func (n *Name) Renew(ctx context.Context, payer common.Address, duration time.Duration, token common.Address) (Plan, error) {
	if !n.is2LD() || n.state == StateAvailable {
		return Plan{}, n.unsupported("Renew")
	}
	return n.base.Registrars().Renew(ctx, payer, registrar.RenewData{Label: n.label, Duration: duration}, token)
}

// SetPrimaryName builds the call with which the sender makes name its
// primary name on this chain. Primary names are kept by the v1 reverse
// registrar for every name, migrated or not. The name must resolve to the
// sender for reverse resolution to return it. To name a contract, or to keep
// the reverse record in a PermissionedResolver, use PlanPrimaryName.
func (c *Client) SetPrimaryName(name string) (Call, error) {
	normal, err := names.Normalize(name)
	if err != nil {
		return Call{}, err
	}
	return legacy.New(&c.conn).SetPrimaryName(normal), nil
}

// SetDefaultPrimaryName builds the call with which the sender sets its
// ENSIP-19 default primary name, used on chains where it has set none.
func (c *Client) SetDefaultPrimaryName(name string) (Call, error) {
	normal, err := names.Normalize(name)
	if err != nil {
		return Call{}, err
	}
	return legacy.New(&c.conn).SetDefaultPrimaryName(normal), nil
}

// Fuses is the NameWrapper's fuse bitmap of a wrapped v1 name.
type Fuses uint32

// NameWrapper fuses. The first seven can be burned by the name's owner once
// FuseCannotUnwrap is; the last three are set by the parent or the wrapper.
const (
	FuseCannotUnwrap          = Fuses(legacy.FuseCannotUnwrap)
	FuseCannotBurnFuses       = Fuses(legacy.FuseCannotBurnFuses)
	FuseCannotTransfer        = Fuses(legacy.FuseCannotTransfer)
	FuseCannotSetResolver     = Fuses(legacy.FuseCannotSetResolver)
	FuseCannotSetTTL          = Fuses(legacy.FuseCannotSetTTL)
	FuseCannotCreateSubdomain = Fuses(legacy.FuseCannotCreateSubdomain)
	FuseCannotApprove         = Fuses(legacy.FuseCannotApprove)
	FuseParentCannotControl   = Fuses(legacy.FuseParentCannotControl)
	FuseIsDotETH              = Fuses(legacy.FuseIsDotETH)
	FuseCanExtendExpiry       = Fuses(legacy.FuseCanExtendExpiry)
)

// Has reports whether every fuse in f is burned.
func (b Fuses) Has(f Fuses) bool { return b&f == f }
