// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package resolver

import (
	"context"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/defaultreverseregistraradapter"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/reverseregistraradapter"
	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ethereum/go-ethereum/common"
)

var (
	reverseAdapterBinding        = reverseregistraradapter.NewReverseRegistrarAdapter()
	defaultReverseAdapterBinding = defaultreverseregistraradapter.NewDefaultReverseRegistrarAdapter()
	controllersSelector          = revert.Selector("controllers(address)")
)

// ReverseAdapters are the v2 adapters in front of the v1 reverse registrars.
// Primary names are still stored by the v1 addr.reverse and default.reverse
// registrars; the adapters add authorisation for contracts (Ownable owners
// and IContractNamer) and let a PermissionedResolver hold the reverse record.
// An externally owned account sets its own with ens.Client.SetPrimaryName.
type ReverseAdapters struct {
	client *Client
}

func newReverseAdapters(c *Client) *ReverseAdapters { return &ReverseAdapters{client: c} }

// Claim packs ReverseRegistrarAdapter.claim(account, resolver): the
// sender becomes the owner of <account>.addr.reverse with the given resolver.
func (a *ReverseAdapters) Claim(account, resolver common.Address) chain.Call {
	return a.client.call(a.client.conn.Config.V2.ReverseRegistrarAdapter, reverseAdapterBinding.PackClaim(account, resolver))
}

// SetDefaultName packs DefaultReverseRegistrarAdapter.setName(account, name),
// with the name normalised: the Universal Resolver rejects a primary name
// that is not.
func (a *ReverseAdapters) SetDefaultName(account common.Address, name string) (chain.Call, error) {
	name, err := names.Normalize(name)
	if err != nil {
		return chain.Call{}, err
	}
	data, err := defaultReverseAdapterBinding.TryPackSetName(account, name)
	if err != nil {
		return chain.Call{}, err
	}
	return a.client.call(a.client.conn.Config.V2.DefaultReverseRegistrarAdapter, data), nil
}

// IsEnabled reports whether the v1 reverse registrars have authorised the
// adapters as controllers. This requires the ENS DAO's migration phase-1
// transactions, which have executed on mainnet; it is false on chains or
// forks where they have not.
func (a *ReverseAdapters) IsEnabled(ctx context.Context) (bool, bool, error) {
	claim, err := a.isController(ctx, a.client.conn.Config.V1.ReverseRegistrar, a.client.conn.Config.V2.ReverseRegistrarAdapter)
	if err != nil {
		return false, false, err
	}
	defaultName, err := a.isController(ctx, a.client.conn.Config.V1.DefaultReverseRegistrar, a.client.conn.Config.V2.DefaultReverseRegistrarAdapter)
	return claim, defaultName, err
}

func (a *ReverseAdapters) isController(ctx context.Context, registrar, adapter common.Address) (bool, error) {
	if registrar == (common.Address{}) || adapter == (common.Address{}) {
		return false, nil
	}
	data := make([]byte, 4+32)
	copy(data[:4], controllersSelector[:])
	copy(data[4+12:], adapter.Bytes())
	out, err := a.client.view(ctx, registrar, data)
	if err != nil {
		return false, err
	}
	return len(out) == 32 && out[31] == 1, nil
}

// PlanPrimaryName plans setting the primary name of account in a
// PermissionedResolver: claim the reverse node of account with resolver,
// then store name in that resolver's <account>.addr.reverse record. The
// sender must be allowed to name account and hold ROLE_SET_NAME on the
// resolver. The Universal Resolver rejects a reverse record whose name
// does not resolve forward to account; ens.Client.PlanPrimaryName checks
// that first.
func (c *Client) PlanPrimaryName(account, resolver common.Address, name string) (chain.Plan, error) {
	name, err := names.Normalize(name)
	if err != nil {
		return chain.Plan{}, err
	}
	setName, err := c.PermissionedResolver(resolver).SetName(names.ReverseName(account.Bytes(), names.CoinTypeETH), name)
	if err != nil {
		return chain.Plan{}, err
	}
	var plan chain.Plan
	plan.Add(chain.StepClaimReverse, c.ReverseAdapters().Claim(account, resolver))
	plan.Add(chain.StepSetName, setName)
	return plan, nil
}
