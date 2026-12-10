// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"context"
	"sync/atomic"
	"testing"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/internal/simchain"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ensdomains/go-ens/v5/resolver"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient/simulated"
	"github.com/stretchr/testify/require"
)

// staleEstimateBackend answers the next gas estimate with a fixed value, as
// a lagging RPC node that estimates against older state would.
type staleEstimateBackend struct {
	simulated.Client
	stale atomic.Uint64
}

func (b *staleEstimateBackend) EstimateGas(ctx context.Context, msg ethereum.CallMsg) (uint64, error) {
	if v := b.stale.Swap(0); v != 0 {
		return v, nil
	}
	return b.Client.EstimateGas(ctx, msg)
}

// TestSendGasMarginCoversStaleEstimate revokes a just-granted resolver role
// with the gas estimate taken before the grant, as happened on Sepolia
// behind a load-balanced RPC (the revoke ran out of gas). The revoke needs
// about 1.7 times that estimate; Send's margin must cover it.
func TestSendGasMarginCoversStaleEstimate(t *testing.T) {
	chain := simchain.New(t)
	ctx := context.Background()
	backend := &staleEstimateBackend{Client: chain.Client}
	client, err := ens.NewClient(ctx, backend, ens.WithChainConfig(chain.Config))
	require.NoError(t, err)
	c := client
	alice := chain.Alice

	salt := registry.OwnedResolverSalt(chain.Alice.Address, 7)
	addr, err := c.Registries().Factory().PredictProxyAddress(ctx, chain.Alice.Address, salt)
	require.NoError(t, err)
	deploy, _, err := c.Resolvers().DeployPermissionedResolver(ctx, alice.Address, resolver.DeployResolverParams{Salt: salt})
	require.NoError(t, err)
	chain.Send(t, alice, deploy)
	pr := c.Resolvers().PermissionedResolver(addr)
	delegate := common.HexToAddress("0x000000000000000000000000000000000000d00d")
	scope := resolver.TextScope("com.example")

	revoke := pr.RevokeRoles(scope.Resource(), registry.NewRoles(scope.Role()), delegate)
	stale, err := chain.Client.EstimateGas(ctx, revoke.CallMsg(chain.Alice.Address))
	require.NoError(t, err)
	grant, err := pr.GrantSetterRoles(scope, delegate)
	require.NoError(t, err)
	chain.Send(t, alice, grant)

	backend.stale.Store(stale)
	revokeScoped, err := pr.RevokeScopedRoles(scope, delegate)
	require.NoError(t, err)
	tx, err := client.Send(ctx, alice.Signer(), revokeScoped)
	require.NoError(t, err)
	require.Zero(t, backend.stale.Load(), "the stale estimate was used")
	receipt := chain.Wait(t, tx)
	t.Logf("stale estimate %d, gas limit %d, gas used %d", stale, tx.Gas(), receipt.GasUsed)
	require.Greater(t, receipt.GasUsed, stale, "the revoke needs more than the stale estimate")
	has, err := pr.HasRoles(ctx, scope.Resource(), registry.NewRoles(scope.Role()), delegate)
	require.NoError(t, err)
	require.False(t, has)
}
