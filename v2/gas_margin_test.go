// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package v2_test

import (
	"context"
	"sync/atomic"
	"testing"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/internal/simchain"
	v2 "github.com/ensdomains/go-ens/v5/v2"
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
	c := v2.NewClient(client)
	opts := chain.Alice.Opts(t)

	salt := v2.OwnedResolverSalt(chain.Alice.Address, 7)
	addr, err := c.Factory().PredictProxyAddress(ctx, chain.Alice.Address, salt)
	require.NoError(t, err)
	tx, _, err := c.DeployPermissionedResolver(ctx, opts, v2.DeployResolverParams{Salt: salt})
	require.NoError(t, err)
	chain.Wait(t, tx)
	pr := c.PermissionedResolver(addr)
	delegate := common.HexToAddress("0x000000000000000000000000000000000000d00d")
	scope := v2.SetterScope{Kind: v2.SetterText, Key: "com.example"}

	revoke := pr.BuildRevokeRoles(scope.Resource(), v2.NewRoles(scope.Role()), delegate)
	stale, err := chain.Client.EstimateGas(ctx, revoke.CallMsg(chain.Alice.Address))
	require.NoError(t, err)
	tx, err = pr.GrantSetterRoles(opts, scope, delegate)
	require.NoError(t, err)
	chain.Wait(t, tx)

	backend.stale.Store(stale)
	tx, err = pr.RevokeScopedRoles(opts, scope, delegate)
	require.NoError(t, err)
	require.Zero(t, backend.stale.Load(), "the stale estimate was used")
	receipt := chain.Wait(t, tx)
	t.Logf("stale estimate %d, gas limit %d, gas used %d", stale, tx.Gas(), receipt.GasUsed)
	require.Greater(t, receipt.GasUsed, stale, "the revoke needs more than the stale estimate")
	has, err := pr.HasRoles(ctx, scope.Resource(), v2.NewRoles(scope.Role()), delegate)
	require.NoError(t, err)
	require.False(t, has)
}
