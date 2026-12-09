// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import (
	"context"
	"fmt"

	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/registrar"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ensdomains/go-ens/v5/resolver"
	"github.com/ethereum/go-ethereum/common"
)

// Registries returns the ENS v2 registries of the client's chain: the root
// and .eth registries, user registries, the UniversalHelper and the proxy
// factory. Its reads are made at the client's block.
func (c *Client) Registries() *registry.Client { return registry.NewClient(&c.conn) }

// Registrars returns the .eth registrar, the renewer for unmigrated names,
// the price oracle and the payment tokens.
func (c *Client) Registrars() *registrar.Client { return registrar.NewClient(&c.conn) }

// Resolvers returns the writable resolvers and the reverse adapters.
func (c *Client) Resolvers() *resolver.Client { return resolver.NewClient(&c.conn) }

// PlanPrimaryName plans setting the primary name of account in the
// PermissionedResolver at resolver; see resolver.Client.PlanPrimaryName. It
// refuses a name that does not resolve forward to account, since the
// Universal Resolver rejects such a reverse record. It is for a contract,
// or an account that keeps its reverse record in its own resolver; an
// externally owned account sets its own primary name with SetPrimaryName.
func (c *Client) PlanPrimaryName(ctx context.Context, account, resolver common.Address, name string) (Plan, error) {
	name, err := names.Normalize(name)
	if err != nil {
		return Plan{}, err
	}
	forward, err := c.Address(ctx, name)
	if err != nil {
		return Plan{}, fmt.Errorf("forward resolution of %q: %w", name, err)
	}
	if forward != account {
		return Plan{}, fmt.Errorf("ens: %q resolves to %s, not %s: the reverse record would be rejected", name, forward.Hex(), account.Hex())
	}
	return c.Resolvers().PlanPrimaryName(account, resolver, name)
}
