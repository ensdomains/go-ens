// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package registry

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/permissionedregistry"
	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

var registryBinding = permissionedregistry.NewPermissionedRegistry()

// Status is a name's registration status in a registry.
type Status uint8

// Registry statuses.
const (
	StatusAvailable Status = iota
	StatusReserved
	StatusRegistered
)

func (s Status) String() string {
	switch s {
	case StatusAvailable:
		return "available"
	case StatusReserved:
		return "reserved"
	case StatusRegistered:
		return "registered"
	default:
		return fmt.Sprintf("unknown(%d)", uint8(s))
	}
}

// State is a registry's record of a name.
type State struct {
	Status Status
	// Expiry is zero when the registry has no record of the name.
	Expiry time.Time
	// LatestOwner is the most recent holder, even if the name expired.
	LatestOwner common.Address
	// TokenID is the current ERC-1155 id. It changes whenever roles on the
	// name change, so fetch it fresh before any transfer.
	TokenID *big.Int
	// Resource is the EnhancedAccessControl resource the name's roles key on.
	Resource *big.Int
}

// Registry is a PermissionedRegistry: the root registry, the .eth registry,
// a user registry or a wrapper registry. Reads are keyed by label; the
// *ByID variants accept a labelhash, token id or resource.
type Registry struct {
	client *Client
	addr   common.Address
}

func newRegistry(c *Client, addr common.Address) *Registry {
	return &Registry{client: c, addr: addr}
}

// Address returns the registry contract address.
func (r *Registry) Address() common.Address { return r.addr }

func (r *Registry) view(ctx context.Context, data []byte) ([]byte, error) {
	return r.client.view(ctx, r.addr, data)
}

func (r *Registry) call(data []byte) chain.Call { return r.client.call(r.addr, data) }

func labelID(label string) (*big.Int, error) {
	return LabelID(label)
}

// State returns the registry's record of a label.
func (r *Registry) State(ctx context.Context, label string) (*State, error) {
	id, err := labelID(label)
	if err != nil {
		return nil, err
	}
	return r.StateByID(ctx, id)
}

// StateByID returns the record of any id (labelhash, token id or resource).
func (r *Registry) StateByID(ctx context.Context, anyID *big.Int) (*State, error) {
	out, err := r.view(ctx, registryBinding.PackGetState(anyID))
	if err != nil {
		return nil, err
	}
	s, err := registryBinding.UnpackGetState(out)
	if err != nil {
		return nil, fmt.Errorf("unpack getState: %w", err)
	}
	st := &State{Status: Status(s.Status), LatestOwner: s.LatestOwner, TokenID: s.TokenId, Resource: s.Resource}
	if s.Expiry != 0 {
		st.Expiry = expiryTime(s.Expiry)
	}
	return st, nil
}

// Owner returns the owner of a label, or the zero address once it expired.
func (r *Registry) Owner(ctx context.Context, label string) (common.Address, error) {
	id, err := labelID(label)
	if err != nil {
		return common.Address{}, err
	}
	return viewAs(ctx, r.client, r.addr, registryBinding.PackGetOwner(id), registryBinding.UnpackGetOwner)
}

// LatestOwner returns the most recent holder of a label, even if expired.
func (r *Registry) LatestOwner(ctx context.Context, label string) (common.Address, error) {
	st, err := r.State(ctx, label)
	if err != nil {
		return common.Address{}, err
	}
	return st.LatestOwner, nil
}

// Expiry returns the expiry of a label; zero when unknown.
func (r *Registry) Expiry(ctx context.Context, label string) (time.Time, error) {
	st, err := r.State(ctx, label)
	if err != nil {
		return time.Time{}, err
	}
	return st.Expiry, nil
}

// TokenID returns the current ERC-1155 id of a label. Never cache it across
// role changes.
func (r *Registry) TokenID(ctx context.Context, label string) (*big.Int, error) {
	id, err := labelID(label)
	if err != nil {
		return nil, err
	}
	return viewAs(ctx, r.client, r.addr, registryBinding.PackGetTokenId(id), registryBinding.UnpackGetTokenId)
}

// Resource returns the EAC resource id of a label.
func (r *Registry) Resource(ctx context.Context, label string) (*big.Int, error) {
	id, err := labelID(label)
	if err != nil {
		return nil, err
	}
	return viewAs(ctx, r.client, r.addr, registryBinding.PackGetResource(id), registryBinding.UnpackGetResource)
}

// Resolver returns the resolver set for a label in this registry, or zero.
// It is the parent-level record and does not follow wildcards; use
// ens.Client.WritableResolver for the resolver that serves a name.
func (r *Registry) Resolver(ctx context.Context, label string) (common.Address, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return common.Address{}, err
	}
	return viewAs(ctx, r.client, r.addr, registryBinding.PackGetResolver(label), registryBinding.UnpackGetResolver)
}

// Subregistry returns the child registry of a label, or zero.
func (r *Registry) Subregistry(ctx context.Context, label string) (common.Address, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return common.Address{}, err
	}
	return viewAs(ctx, r.client, r.addr, registryBinding.PackGetSubregistry(label), registryBinding.UnpackGetSubregistry)
}

// Parent returns the registry's canonical parent and the label it holds there.
func (r *Registry) Parent(ctx context.Context) (common.Address, string, error) {
	parent, label, err := r.parentRaw(ctx)
	if err != nil {
		return common.Address{}, "", DecodeRevert(err)
	}
	return parent, label, nil
}

// parentRaw is Parent with the backend's error left undecoded.
func (r *Registry) parentRaw(ctx context.Context) (common.Address, string, error) {
	out, err := r.client.conn.Call(ctx, r.addr, registryBinding.PackGetParent())
	if err != nil {
		return common.Address{}, "", err
	}
	p, err := registryBinding.UnpackGetParent(out)
	if err != nil {
		return common.Address{}, "", err
	}
	return p.Parent, p.Label, nil
}

// IsEmancipated reports whether no root-level role can reach the names in
// this registry.
func (r *Registry) IsEmancipated(ctx context.Context) (bool, error) {
	return viewAs(ctx, r.client, r.addr, registryBinding.PackIsEmancipated(), registryBinding.UnpackIsEmancipated)
}

// OwnerOf returns the holder of an exact token id, or zero when the id is
// stale or the name expired.
func (r *Registry) OwnerOf(ctx context.Context, tokenID *big.Int) (common.Address, error) {
	return viewAs(ctx, r.client, r.addr, registryBinding.PackOwnerOf(tokenID), registryBinding.UnpackOwnerOf)
}

// IsApprovedForAll reports whether operator may act on all of owner's names.
func (r *Registry) IsApprovedForAll(ctx context.Context, owner, operator common.Address) (bool, error) {
	return viewAs(ctx, r.client, r.addr, registryBinding.PackIsApprovedForAll(owner, operator), registryBinding.UnpackIsApprovedForAll)
}

// Roles returns the roles an account holds on a label (including those
// inherited from the root resource and from operator approval).
func (r *Registry) Roles(ctx context.Context, label string, account common.Address) (Roles, error) {
	id, err := labelID(label)
	if err != nil {
		return Roles{}, err
	}
	out, err := r.view(ctx, registryBinding.PackRoles(id, account))
	if err != nil {
		return Roles{}, err
	}
	b, err := registryBinding.UnpackRoles(out)
	if err != nil {
		return Roles{}, err
	}
	return RawRoles(b), nil
}

// RootRoles returns the registry-wide roles an account holds.
func (r *Registry) RootRoles(ctx context.Context, account common.Address) (Roles, error) {
	out, err := r.view(ctx, registryBinding.PackRoles(RootResource(), account))
	if err != nil {
		return Roles{}, err
	}
	b, err := registryBinding.UnpackRoles(out)
	if err != nil {
		return Roles{}, err
	}
	return RawRoles(b), nil
}

// HasRoles reports whether an account holds every given role on a label.
func (r *Registry) HasRoles(ctx context.Context, label string, roles Roles, account common.Address) (bool, error) {
	id, err := labelID(label)
	if err != nil {
		return false, err
	}
	return viewAs(ctx, r.client, r.addr, registryBinding.PackHasRoles(id, roles.Big(), account), registryBinding.UnpackHasRoles)
}

// HasRootRoles reports whether an account holds every given role registry-wide.
func (r *Registry) HasRootRoles(ctx context.Context, roles Roles, account common.Address) (bool, error) {
	return viewAs(ctx, r.client, r.addr, registryBinding.PackHasRootRoles(roles.Big(), account), registryBinding.UnpackHasRootRoles)
}

// RoleCounts returns how many accounts hold each role on a label.
func (r *Registry) RoleCounts(ctx context.Context, label string) (RoleCount, error) {
	id, err := labelID(label)
	if err != nil {
		return nil, err
	}
	out, err := r.view(ctx, registryBinding.PackRoleCount(id))
	if err != nil {
		return nil, err
	}
	counts, err := registryBinding.UnpackRoleCount(out)
	if err != nil {
		return nil, err
	}
	return DecodeRoleCounts(counts), nil
}

// IsOnlyAssignee reports whether account is the only holder of every given
// role on the label.
func (r *Registry) IsOnlyAssignee(ctx context.Context, label string, roles Roles, account common.Address) (bool, error) {
	id, err := labelID(label)
	if err != nil {
		return false, err
	}
	return viewAs(ctx, r.client, r.addr, registryBinding.PackIsOnlyAssignee(id, roles.Big(), account), registryBinding.UnpackIsOnlyAssignee)
}

// eip1967ImplementationSlot is bytes32(uint256(keccak256("eip1967.proxy.implementation")) - 1),
// where every VerifiableFactory proxy keeps its implementation.
var eip1967ImplementationSlot = common.HexToHash("0x360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc")

// Implementation returns the implementation behind this registry when it is
// a proxy, or the zero address when it is not (the root and .eth
// registries, or a foreign contract).
//
// The implementation is read from the proxy's ERC-1967 slot, which is what
// the proxy actually delegates to. That does not depend on which
// VerifiableFactory deployed the proxy and does not trust the factory's
// verifyContract answer (GHSA-gfm5-ccc7-cvf9). It does not prove the
// contract is a factory proxy either: any contract can store an address in
// that slot while running its own code. Use Client.VerifyProxy when
// provenance matters. Transport errors are returned, never treated as "not
// a proxy".
func (r *Registry) Implementation(ctx context.Context) (common.Address, error) {
	raw, err := r.client.conn.Backend.StorageAt(ctx, r.addr, eip1967ImplementationSlot, r.client.conn.Block)
	if err != nil {
		return common.Address{}, fmt.Errorf("read implementation slot of %s: %w", r.addr.Hex(), err)
	}
	return common.BytesToAddress(raw), nil
}

// IsAffected reports whether this registry runs a UserRegistry
// implementation affected by a security advisory (see
// chain.Config.AffectedUserRegistryImpls). Such a registry cannot be
// upgraded in place; deploy a new one and copy the names across. A failed
// read is returned as an error, never as "not affected".
func (r *Registry) IsAffected(ctx context.Context) (bool, error) {
	impl, err := r.Implementation(ctx)
	if err != nil {
		return false, err
	}
	return r.client.conn.Config.IsAffectedUserRegistryImpl(impl), nil
}

// IsSuperseded reports whether this registry runs an earlier UserRegistry
// implementation that was replaced but is not on the advisories' affected
// list (see chain.Config.SupersededUserRegistryImpls). Such a registry
// keeps working, but may lack later hardening such as the nested-upgrade
// guard, so trust it only as far as you trust its ROLE_UPGRADE holders.
// New registries should use the current implementation.
func (r *Registry) IsSuperseded(ctx context.Context) (bool, error) {
	impl, err := r.Implementation(ctx)
	if err != nil {
		return false, err
	}
	return r.client.conn.Config.IsSupersededUserRegistryImpl(impl), nil
}

// Writes.

// RegisterParams are the inputs of IStandardRegistry.register: creating a
// name directly in a registry. On user registries this needs the registrar
// role; .eth names are registered through the Registrar instead.
type RegisterParams struct {
	Label       string
	Owner       common.Address // zero with empty Roles creates a reservation
	Subregistry common.Address
	Resolver    common.Address
	Roles       Roles
	// Expiry is required; NoExpiry registers a name that never expires.
	Expiry time.Time
}

// Register packs register(label, owner, subregistry, resolver, roles, expiry).
func (r *Registry) Register(p RegisterParams) (chain.Call, error) {
	label, err := names.NormalizeLabel(p.Label)
	if err != nil {
		return chain.Call{}, err
	}
	expiry, err := expirySeconds(p.Expiry)
	if err != nil {
		return chain.Call{}, err
	}
	data, err := registryBinding.TryPackRegister(label, p.Owner, p.Subregistry, p.Resolver, p.Roles.Big(), expiry)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(data), nil
}

// SetResolver packs setResolver(labelhash, resolver).
func (r *Registry) SetResolver(label string, resolver common.Address) (chain.Call, error) {
	id, err := labelID(label)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(registryBinding.PackSetResolver(id, resolver)), nil
}

// SetSubregistry packs setSubregistry(labelhash, registry).
func (r *Registry) SetSubregistry(label string, sub common.Address) (chain.Call, error) {
	id, err := labelID(label)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(registryBinding.PackSetSubregistry(id, sub)), nil
}

// SetParent packs setParent(parent, label).
func (r *Registry) SetParent(parent common.Address, label string) (chain.Call, error) {
	label, err := names.NormalizeLabel(label)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(registryBinding.PackSetParent(parent, label)), nil
}

// Renew packs renew(labelhash, newExpiry). Expiry is absolute.
func (r *Registry) Renew(label string, newExpiry time.Time) (chain.Call, error) {
	id, err := labelID(label)
	if err != nil {
		return chain.Call{}, err
	}
	expiry, err := expirySeconds(newExpiry)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(registryBinding.PackRenew(id, expiry)), nil
}

// Unregister packs unregister(labelhash).
func (r *Registry) Unregister(label string) (chain.Call, error) {
	id, err := labelID(label)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(registryBinding.PackUnregister(id)), nil
}

// GrantRoles packs grantRoles(labelhash, roles, account). Granting
// regenerates the token id.
func (r *Registry) GrantRoles(label string, roles Roles, account common.Address) (chain.Call, error) {
	id, err := labelID(label)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(registryBinding.PackGrantRoles(id, roles.Big(), account)), nil
}

// RevokeRoles packs revokeRoles(labelhash, roles, account).
func (r *Registry) RevokeRoles(label string, roles Roles, account common.Address) (chain.Call, error) {
	id, err := labelID(label)
	if err != nil {
		return chain.Call{}, err
	}
	return r.call(registryBinding.PackRevokeRoles(id, roles.Big(), account)), nil
}

// GrantRootRoles packs grantRootRoles(roles, account).
func (r *Registry) GrantRootRoles(roles Roles, account common.Address) chain.Call {
	return r.call(registryBinding.PackGrantRootRoles(roles.Big(), account))
}

// RevokeRootRoles packs revokeRootRoles(roles, account).
func (r *Registry) RevokeRootRoles(roles Roles, account common.Address) chain.Call {
	return r.call(registryBinding.PackRevokeRootRoles(roles.Big(), account))
}

// SetApprovalForAll packs setApprovalForAll(operator, approved).
func (r *Registry) SetApprovalForAll(operator common.Address, approved bool) chain.Call {
	return r.call(registryBinding.PackSetApprovalForAll(operator, approved))
}

// Transfers.

// TransferCheck is the result of a pre-flight for a safe transfer.
type TransferCheck struct {
	TokenID     *big.Int
	Owner       common.Address
	Emancipated bool // registry.isEmancipated()
	// OnlyAssignee is true when nobody else holds a role that reaches the
	// name (UnemancipatedRoles), the rule registries deployed after
	// 2026-10-26 apply.
	OnlyAssignee bool
	// OnlyAssigneeStrict is true when nobody else holds any role at all on
	// the name, the rule the mainnet root and .eth registries keep: they
	// predate the relaxation and cannot be replaced.
	OnlyAssigneeStrict bool
	CanTransfer        bool // owner holds ROLE_CAN_TRANSFER_ADMIN
	SafeTransferOK     bool // Emancipated, OnlyAssignee and CanTransfer
}

// CheckTransfer reads what safeTransferFrom will check.
func (r *Registry) CheckTransfer(ctx context.Context, label string) (*TransferCheck, error) {
	st, err := r.State(ctx, label)
	if err != nil {
		return nil, err
	}
	owner, err := r.Owner(ctx, label)
	if err != nil {
		return nil, err
	}
	chk := &TransferCheck{TokenID: st.TokenID, Owner: owner}
	if chk.Emancipated, err = r.IsEmancipated(ctx); err != nil {
		return nil, err
	}
	if chk.OnlyAssignee, err = r.IsOnlyAssignee(ctx, label, UnemancipatedRoles, owner); err != nil {
		return nil, err
	}
	if chk.OnlyAssigneeStrict, err = r.IsOnlyAssignee(ctx, label, AllRoles, owner); err != nil {
		return nil, err
	}
	roles, err := r.Roles(ctx, label, owner)
	if err != nil {
		return nil, err
	}
	chk.CanTransfer = roles.Has(RoleCanTransfer.Admin())
	chk.SafeTransferOK = chk.Emancipated && chk.OnlyAssignee && chk.CanTransfer
	return chk, nil
}

// TransferToken packs safeTransferFrom(from, to, tokenID, 1, data) for a
// token id the caller has just fetched. A nil data is sent as empty.
func (r *Registry) TransferToken(from, to common.Address, tokenID *big.Int, data []byte) chain.Call {
	if data == nil {
		data = []byte{}
	}
	return r.call(registryBinding.PackSafeTransferFrom(from, to, tokenID, big.NewInt(1), data))
}

// Transfer builds the safeTransferFrom that moves a name to another
// account. It reads the current token id and runs CheckTransfer, returning
// *TransferDisallowedError or *TransferUnsafeError for a transfer the
// registry would refuse. The mainnet root and .eth registries apply a
// stricter rule than CheckTransfer refuses on: there any other role holder
// on the name, even one with only the renew role, makes the transaction
// revert with *TransferUnsafeError, and UnsafeTransfer is the way around it.
func (r *Registry) Transfer(ctx context.Context, label string, to common.Address, data []byte) (chain.Call, error) {
	chk, err := r.CheckTransfer(ctx, label)
	if err != nil {
		return chain.Call{}, err
	}
	if !chk.CanTransfer {
		return chain.Call{}, &TransferDisallowedError{TokenID: chk.TokenID, From: chk.Owner}
	}
	if !chk.Emancipated {
		return chain.Call{}, &TransferUnsafeError{Reason: TransferUnsafeNotEmancipated, TokenID: chk.TokenID, From: chk.Owner}
	}
	if !chk.OnlyAssignee {
		return chain.Call{}, &TransferUnsafeError{Reason: TransferUnsafeMultipleAssignees, TokenID: chk.TokenID, From: chk.Owner}
	}
	return r.TransferToken(chk.Owner, to, chk.TokenID, data), nil
}

// UnsafeTransferToken packs unsafeTransfer(to, tokenID, data). A nil data is
// sent as empty.
func (r *Registry) UnsafeTransferToken(to common.Address, tokenID *big.Int, data []byte) chain.Call {
	if data == nil {
		data = []byte{}
	}
	return r.call(registryBinding.PackUnsafeTransfer(to, tokenID, data))
}

// UnsafeTransfer builds the unsafeTransfer that moves a name without the
// emancipation and sole-assignee checks. Roles move with the token, but
// other accounts keep any roles they were granted on the name.
func (r *Registry) UnsafeTransfer(ctx context.Context, label string, to common.Address, data []byte) (chain.Call, error) {
	tokenID, err := r.TokenID(ctx, label)
	if err != nil {
		return chain.Call{}, err
	}
	return r.UnsafeTransferToken(to, tokenID, data), nil
}

// Events.

// LabelRegistered is the registry's registration event.
type LabelRegistered struct {
	TokenID   *big.Int
	LabelHash [32]byte
	Label     string
	Owner     common.Address
	Expiry    time.Time
}

// ParseRegistered finds the LabelRegistered event of this registry in a receipt.
func (r *Registry) ParseRegistered(receipt *types.Receipt) (*LabelRegistered, error) {
	for _, log := range receipt.Logs {
		if log.Address != r.addr {
			continue
		}
		ev, err := registryBinding.UnpackLabelRegisteredEvent(log)
		if chain.IsOtherEvent(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("ens: decode LabelRegistered event: %w", err)
		}
		return &LabelRegistered{TokenID: ev.TokenId, LabelHash: ev.LabelHash, Label: ev.Label, Owner: ev.Owner, Expiry: expiryTime(ev.Expiry)}, nil
	}
	return nil, errors.New("ens: no LabelRegistered event in receipt")
}

// TokenRegenerated records a token id change.
type TokenRegenerated struct {
	OldTokenID, NewTokenID *big.Int
}

// ParseTokenRegenerated finds every TokenRegenerated event of this registry
// in a receipt. A receipt without one gives an empty list.
func (r *Registry) ParseTokenRegenerated(receipt *types.Receipt) ([]TokenRegenerated, error) {
	var out []TokenRegenerated
	for _, log := range receipt.Logs {
		if log.Address != r.addr {
			continue
		}
		ev, err := registryBinding.UnpackTokenRegeneratedEvent(log)
		if chain.IsOtherEvent(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("ens: decode TokenRegenerated event: %w", err)
		}
		out = append(out, TokenRegenerated{OldTokenID: ev.OldTokenId, NewTokenID: ev.NewTokenId})
	}
	return out, nil
}
