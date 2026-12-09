// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package registry

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ethereum/go-ethereum/common"
)

// SubnamePlan is the plan that creates a subname, with what it found out
// about the parent on the way.
type SubnamePlan struct {
	// Plan holds the transactions, in the order they must be mined.
	chain.Plan

	// Name is the subname being created.
	Name string
	// Label is its first label; Parent the rest.
	Label  string
	Parent string
	// ParentRegistry is the registry that will hold Label: existing, or the
	// predicted address of the one the plan deploys.
	ParentRegistry common.Address
	// GrandparentRegistry is the registry holding Parent's label.
	GrandparentRegistry common.Address
	ParentLabel         string
}

// SubnameParams configures PlanCreateSubname.
type SubnameParams struct {
	// Name is the subname, e.g. "sub.example.eth".
	Name  string
	Owner common.Address
	// Resolver and Subregistry for the new name; zero for none.
	Resolver    common.Address
	Subregistry common.Address
	// Roles granted to Owner; empty means AllRoles.
	Roles Roles
	// Expiry of the subname; the zero time means NoExpiry.
	Expiry time.Time
	// RegistrySalt is used if the parent needs a registry deployed; nil
	// means UserRegistrySalt(parent, 0), which keeps the plan idempotent.
	RegistrySalt *big.Int
	// RegistryGrants are the root-role holders of a deployed registry;
	// empty means [{from, AllRoles}].
	RegistryGrants []Grant
	// Overwrite lets the plan update an existing subname instead of failing
	// with ErrSubnameExists. It updates the resolver and the subregistry
	// only, and each only when it is set and differs from the chain: a zero
	// Resolver or Subregistry leaves the existing value in place (use
	// Registry.SetResolver or Registry.SetSubregistry to clear one). The
	// owner, roles and expiry of an existing subname are not changed.
	Overwrite bool
	// AllowAffectedRegistry lets the plan register into, or attach, a
	// parent registry that runs an implementation affected by a security
	// advisory (see Registry.IsAffected) instead of failing with
	// ErrRegistryAffected.
	AllowAffectedRegistry bool
}

// PlanCreateSubname inspects the chain and returns the transactions that
// from must send to create the subname. It checks that the parent is
// registered in a v2 registry and that from may set its subregistry.
func (c *Client) PlanCreateSubname(ctx context.Context, from common.Address, p SubnameParams) (*SubnamePlan, error) {
	name, err := names.Normalize(p.Name)
	if err != nil {
		return nil, err
	}
	i := strings.IndexByte(name, '.')
	if i <= 0 || i == len(name)-1 {
		return nil, fmt.Errorf("ens: %q is not a subname", p.Name)
	}
	label, parent := name[:i], name[i+1:]
	j := strings.IndexByte(parent, '.')
	parentLabel := parent
	if j > 0 {
		parentLabel = parent[:j]
	}
	regs, err := c.Helper().Registries(ctx, parent)
	if err != nil {
		return nil, err
	}
	if len(regs) < 2 || regs[1] == (common.Address{}) {
		return nil, fmt.Errorf("%q: %w", parent, ErrNotV2Name)
	}
	grandparent := c.Registry(regs[1])
	st, err := grandparent.State(ctx, parentLabel)
	if err != nil {
		return nil, err
	}
	if st.Status != StatusRegistered {
		return nil, fmt.Errorf("%q is %s in its registry: %w", parent, st.Status, ErrNotV2Name)
	}
	plan := &SubnamePlan{Name: name, Label: label, Parent: parent, GrandparentRegistry: regs[1], ParentLabel: parentLabel}
	parentReg := regs[0]
	if parentReg == (common.Address{}) {
		if parentReg, err = c.planNewParentRegistry(ctx, from, p, plan, grandparent); err != nil {
			return nil, err
		}
	} else if err := c.planExistingParentRegistry(ctx, p, plan, parentReg); err != nil {
		return nil, err
	}
	plan.ParentRegistry = parentReg
	roles := p.Roles
	if roles.IsZero() {
		roles = AllRoles
	}
	reg := c.Registry(parentReg)
	existing := StatusAvailable
	if regs[0] != (common.Address{}) {
		est, err := reg.State(ctx, label)
		if err != nil {
			return nil, err
		}
		existing = est.Status
	}
	if existing == StatusRegistered {
		if !p.Overwrite {
			return nil, fmt.Errorf("%q: %w", name, ErrSubnameExists)
		}
		if err := planOverwrite(ctx, reg, label, p, plan); err != nil {
			return nil, err
		}
		return plan, nil
	}
	expiry := p.Expiry
	if expiry.IsZero() {
		expiry = NoExpiry
	}
	register, err := reg.Register(RegisterParams{Label: label, Owner: p.Owner, Subregistry: p.Subregistry, Resolver: p.Resolver, Roles: roles, Expiry: expiry})
	if err != nil {
		return nil, err
	}
	plan.Add(chain.StepRegister, register)
	return plan, nil
}

// planNewParentRegistry adds the steps that deploy a user registry for the
// parent, attach it and point it at its parent, and returns its predicted
// address.
func (c *Client) planNewParentRegistry(ctx context.Context, from common.Address, p SubnameParams, plan *SubnamePlan, grandparent *Registry) (common.Address, error) {
	ok, err := grandparent.HasRoles(ctx, plan.ParentLabel, NewRoles(RoleSetSubregistry), from)
	if err != nil {
		return common.Address{}, err
	}
	if !ok {
		return common.Address{}, fmt.Errorf("%s cannot set the subregistry of %q: %w", from.Hex(), plan.Parent, ErrUnauthorized)
	}
	salt := p.RegistrySalt
	if salt == nil {
		if salt, err = UserRegistrySalt(plan.Parent, 0); err != nil {
			return common.Address{}, err
		}
	}
	predicted, err := c.Factory().PredictProxyAddress(ctx, from, salt)
	if err != nil {
		return common.Address{}, err
	}
	grants := p.RegistryGrants
	if len(grants) == 0 {
		grants = []Grant{{Account: from, Roles: AllRoles}}
	}
	init, err := EncodeUserRegistryInit(grants)
	if err != nil {
		return common.Address{}, err
	}
	deployed, err := c.conn.HasCode(ctx, predicted)
	if err != nil {
		return common.Address{}, err
	}
	// Code at the predicted address comes from an earlier deploy with this
	// salt, possibly from an implementation that has since been found
	// affected; check it before attaching it.
	if deployed && !p.AllowAffectedRegistry {
		affected, err := c.Registry(predicted).IsAffected(ctx)
		if err != nil {
			return common.Address{}, err
		}
		if affected {
			return common.Address{}, fmt.Errorf("registry %s already deployed at the predicted address for %q: %w", predicted.Hex(), plan.Parent, ErrRegistryAffected)
		}
	}
	if !deployed {
		plan.Add(chain.StepDeployRegistry, c.Factory().DeployProxy(c.conn.Config.V2.UserRegistryImpl, salt, init))
	}
	attach, err := grandparent.SetSubregistry(plan.ParentLabel, predicted)
	if err != nil {
		return common.Address{}, err
	}
	plan.Add(chain.StepSetSubregistry, attach)
	setParent, err := c.Registry(predicted).SetParent(plan.GrandparentRegistry, plan.ParentLabel)
	if err != nil {
		return common.Address{}, err
	}
	plan.Add(chain.StepSetParent, setParent)
	return predicted, nil
}

// planExistingParentRegistry refuses an affected parent registry and adds a
// setParent step when its parent pointer is stale.
func (c *Client) planExistingParentRegistry(ctx context.Context, p SubnameParams, plan *SubnamePlan, parentReg common.Address) error {
	if !p.AllowAffectedRegistry {
		affected, err := c.Registry(parentReg).IsAffected(ctx)
		if err != nil {
			return err
		}
		if affected {
			return fmt.Errorf("registry %s of %q: %w", parentReg.Hex(), plan.Parent, ErrRegistryAffected)
		}
	}
	curParent, curLabel, err := c.Registry(parentReg).parentRaw(ctx)
	if err != nil {
		if revert.IsRevert(err) {
			return nil // no getParent: nothing to repair
		}
		return DecodeRevert(err)
	}
	if curParent == plan.GrandparentRegistry && curLabel == plan.ParentLabel {
		return nil
	}
	setParent, err := c.Registry(parentReg).SetParent(plan.GrandparentRegistry, plan.ParentLabel)
	if err != nil {
		return err
	}
	plan.Add(chain.StepSetParent, setParent)
	return nil
}

// planOverwrite adds the resolver and subregistry updates of an existing
// subname, only for the fields that are set, skipping unchanged values.
func planOverwrite(ctx context.Context, reg *Registry, label string, p SubnameParams, plan *SubnamePlan) error {
	if p.Resolver != (common.Address{}) {
		cur, err := reg.Resolver(ctx, label)
		if err != nil {
			return err
		}
		if cur != p.Resolver {
			setRes, err := reg.SetResolver(label, p.Resolver)
			if err != nil {
				return err
			}
			plan.Add(chain.StepSetResolver, setRes)
		}
	}
	if p.Subregistry != (common.Address{}) {
		cur, err := reg.Subregistry(ctx, label)
		if err != nil {
			return err
		}
		if cur != p.Subregistry {
			setSub, err := reg.SetSubregistry(label, p.Subregistry)
			if err != nil {
				return err
			}
			plan.Add(chain.StepSetSubregistry, setSub)
		}
	}
	return nil
}
