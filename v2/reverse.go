// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package v2

import (
	"context"
	"fmt"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/contracts/v2/defaultreverseregistraradapter"
	"github.com/ensdomains/go-ens/v5/contracts/v2/reverseregistraradapter"
	"github.com/ethereum/go-ethereum/common"
)

var (
	reverseAdapterBinding        = reverseregistraradapter.NewReverseRegistrarAdapter()
	defaultReverseAdapterBinding = defaultreverseregistraradapter.NewDefaultReverseRegistrarAdapter()
	controllersSelector          = ens.Selector("controllers(address)")
)

// ReverseAdapters are the v2 adapters in front of the v1 reverse registrars.
// Primary names are still stored by the v1 addr.reverse and default.reverse
// registrars; the adapters add authorisation for contracts (Ownable owners
// and IContractNamer) and let a PermissionedResolver hold the reverse record.
// An externally owned account can keep using v1.ReverseRegistrar.SetName.
type ReverseAdapters struct {
	client *Client
}

func newReverseAdapters(c *Client) *ReverseAdapters { return &ReverseAdapters{client: c} }

// Claim packs ReverseRegistrarAdapter.claim(account, resolver): the
// sender becomes the owner of <account>.addr.reverse with the given resolver.
func (a *ReverseAdapters) Claim(account, resolver common.Address) ens.Call {
	return a.client.call(a.client.cfg.V2.ReverseRegistrarAdapter, reverseAdapterBinding.PackClaim(account, resolver))
}

// SetDefaultName packs DefaultReverseRegistrarAdapter.setName(account, name).
func (a *ReverseAdapters) SetDefaultName(account common.Address, name string) (ens.Call, error) {
	data, err := defaultReverseAdapterBinding.TryPackSetName(account, name)
	if err != nil {
		return ens.Call{}, err
	}
	return a.client.call(a.client.cfg.V2.DefaultReverseRegistrarAdapter, data), nil
}

// IsEnabled reports whether the v1 reverse registrars have authorised the
// adapters as controllers. This requires the ENS DAO's migration phase-1
// transactions, which have executed on mainnet; it is false on chains or
// forks where they have not.
func (a *ReverseAdapters) IsEnabled(ctx context.Context) (bool, bool, error) {
	claim, err := a.isController(ctx, a.client.cfg.V1.ReverseRegistrar, a.client.cfg.V2.ReverseRegistrarAdapter)
	if err != nil {
		return false, false, err
	}
	defaultName, err := a.isController(ctx, a.client.cfg.V1.DefaultReverseRegistrar, a.client.cfg.V2.DefaultReverseRegistrarAdapter)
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
// resolver. It refuses a name that does not resolve forward to account,
// since the Universal Resolver rejects such a reverse record.
func (c *Client) PlanPrimaryName(ctx context.Context, account, resolver common.Address, name string) (ens.Plan, error) {
	forward, err := c.ens.ResolveAddress(ctx, name)
	if err != nil {
		return ens.Plan{}, fmt.Errorf("forward resolution of %q: %w", name, err)
	}
	if forward != account {
		return ens.Plan{}, fmt.Errorf("%q resolves to %s, not %s: the reverse record would be rejected", name, forward.Hex(), account.Hex())
	}
	setName, err := c.PermissionedResolver(resolver).SetName(ens.ReverseName(account.Bytes(), ens.CoinTypeETH), name)
	if err != nil {
		return ens.Plan{}, err
	}
	var plan ens.Plan
	plan.Add(ens.StepClaimReverse, c.ReverseAdapters().Claim(account, resolver))
	plan.Add(ens.StepSetName, setName)
	return plan, nil
}
