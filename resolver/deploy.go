// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package resolver

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ethereum/go-ethereum/common"
)

// DeployResolverParams configures DeployPermissionedResolver.
type DeployResolverParams struct {
	// Grants are the initial root-role holders; empty means
	// [{deployer, AllRoles}].
	Grants []registry.Grant
	// Salt is the CREATE2 salt; nil means registry.RandomSalt().
	Salt *big.Int
	// InitCalls are setter calls (built with a PermissionedResolver bound to
	// the predicted address) that run inside initialize without role checks.
	InitCalls []chain.Call
}

// DeployPermissionedResolver builds the deployment of a PermissionedResolver
// proxy that deployer will send and returns the address it will have.
func (c *Client) DeployPermissionedResolver(ctx context.Context, deployer common.Address, p DeployResolverParams) (chain.Call, common.Address, error) {
	if c.conn.Config.V2.PermissionedResolverImpl == (common.Address{}) {
		return chain.Call{}, common.Address{}, chain.ErrNotConfigured
	}
	grants := p.Grants
	if len(grants) == 0 {
		grants = []registry.Grant{{Account: deployer, Roles: AllRoles}}
	}
	salt := p.Salt
	if salt == nil {
		var err error
		if salt, err = registry.RandomSalt(); err != nil {
			return chain.Call{}, common.Address{}, err
		}
	}
	calls := make([][]byte, 0, len(p.InitCalls))
	for i, call := range p.InitCalls {
		if call.Value != nil && call.Value.Sign() != 0 {
			return chain.Call{}, common.Address{}, fmt.Errorf("ens: init call %d carries value, which initialize cannot forward", i)
		}
		calls = append(calls, call.Data)
	}
	init, err := EncodePermissionedResolverInit(grants, calls)
	if err != nil {
		return chain.Call{}, common.Address{}, err
	}
	return c.registries.Factory().Deploy(ctx, deployer, c.conn.Config.V2.PermissionedResolverImpl, salt, init)
}
