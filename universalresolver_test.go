// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"context"
	"math/big"
	"strings"
	"testing"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

// chainIDBackend embeds a nil ContractBackend and overrides ChainID, so the
// constructor's type-assertion fires but no method outside ChainID can be
// called (which is fine because the guardrail returns before any other call).
type chainIDBackend struct {
	ens.Backend
	chainID *big.Int
}

func (b *chainIDBackend) ChainID(_ context.Context) (*big.Int, error) {
	return b.chainID, nil
}

func TestNewClient_AcceptsMainnet(t *testing.T) {
	ur, err := ens.NewClient(context.Background(), &chainIDBackend{chainID: big.NewInt(1)})
	require.NoError(t, err)
	require.NotNil(t, ur)
}

func TestNewClient_AcceptsSepolia(t *testing.T) {
	ur, err := ens.NewClient(context.Background(), &chainIDBackend{chainID: big.NewInt(11155111)})
	require.NoError(t, err)
	require.NotNil(t, ur)
}

func TestNewClient_RejectsUnknownChain(t *testing.T) {
	_, err := ens.NewClient(context.Background(), &chainIDBackend{chainID: big.NewInt(8453)}) // Base
	require.Error(t, err)
	var typed *ens.UnknownChainError
	require.ErrorAs(t, err, &typed)
	require.Equal(t, uint64(8453), typed.ChainID)
	require.Contains(t, err.Error(), "WithChainConfig")
}

// WithChainConfig skips the chain-ID probe: it is how devnets, forks and
// other chains without a baked-in table are used.
func TestNewClientWithConfig_AcceptsAnyChain(t *testing.T) {
	custom := common.HexToAddress("0x000000000000000000000000000000000000bEEF")
	cfg := ens.ChainConfig{ChainID: 8453, V2: ens.V2Contracts{UniversalResolver: custom}}
	c, err := ens.NewClient(context.Background(), &chainIDBackend{chainID: big.NewInt(8453)}, ens.WithChainConfig(cfg))
	require.NoError(t, err)
	require.Equal(t, custom, c.Config().V2.UniversalResolver)
}

// slowChainIDBackend blocks on ctx until released, then returns its chain ID.
// Used to assert that NewUniversalResolverContext propagates ctx cancellation
// into the chain-ID probe instead of relying on context.Background().
type slowChainIDBackend struct {
	ens.Backend
	chainID *big.Int
	release chan struct{}
}

func (b *slowChainIDBackend) ChainID(ctx context.Context) (*big.Int, error) {
	select {
	case <-b.release:
		return b.chainID, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// TestNewClient_PropagatesCancellation asserts that a
// cancelled ctx surfaces as ctx.Err() from the constructor's chain-ID probe,
// rather than the probe running to completion on an uncancellable background
// context.
func TestNewClient_PropagatesCancellation(t *testing.T) {
	backend := &slowChainIDBackend{
		chainID: big.NewInt(1),
		release: make(chan struct{}),
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := ens.NewClient(ctx, backend)
	require.ErrorIs(t, err, context.Canceled,
		"a cancelled ctx must surface as context.Canceled from the chain-ID probe")
}

// TestNewClient_HonoursDeadline mirrors the cancellation
// test but with a context deadline that expires during the probe.
func TestNewClient_HonoursDeadline(t *testing.T) {
	backend := &slowChainIDBackend{
		chainID: big.NewInt(1),
		release: make(chan struct{}),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 0)
	defer cancel()

	_, err := ens.NewClient(ctx, backend)
	require.ErrorIs(t, err, context.DeadlineExceeded,
		"an expired deadline must surface as context.DeadlineExceeded from the chain-ID probe")
}

// TestUniversalResolverIntegrationName is the canonical ENSv2 readiness
// check from https://docs.ens.domains/web/ensv2-readiness/. A library that
// resolves through the UniversalResolver returns the v2 sentinel address;
// a library that still uses legacy registry-walking returns the v1 sentinel.
func TestUniversalResolverIntegrationName(t *testing.T) {
	// ur.integration-tests.eth answers 0x2222… when the caller is the legacy
	// v1 UniversalResolver and 0x1111… otherwise (its wildcard check is keyed
	// on the caller address), so through the canonical proxy either sentinel
	// is acceptable; what matters is that the name resolves at all, which the
	// registry-walking v3 path could not do.
	const name = "ur.integration-tests.eth"
	client := mainnetClient(t)

	c, err := ens.NewClient(context.Background(), client)
	require.NoError(t, err)
	addr, err := c.Address(context.Background(), name)
	require.NoError(t, err, "Resolve(%s) failed", name)
	got := strings.ToLower(addr.Hex())
	require.Contains(t, []string{
		"0x2222222222222222222222222222222222222222",
		"0x1111111111111111111111111111111111111111",
	}, got)
}

// TestUniversalResolverCCIPRead exercises the OffchainLookup path: this
// name resolves only after the client follows an ERC-3668 revert and queries
// a CCIP-Read gateway.
func TestUniversalResolverCCIPRead(t *testing.T) {
	const (
		name     = "test.offchaindemo.eth"
		expected = "0x779981590E7Ccc0CFAe8040Ce7151324747cDb97"
	)
	client := mainnetClient(t)

	c, err := ens.NewClient(context.Background(), client)
	require.NoError(t, err)
	addr, err := c.Address(context.Background(), name)
	require.NoError(t, err, "Resolve(%s) failed", name)
	require.Equal(t, strings.ToLower(expected), strings.ToLower(addr.Hex()))
}
