// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"bytes"
	"context"
	"math/big"
	"sync/atomic"
	"testing"
	"time"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/internal/simchain"
	"github.com/ensdomains/go-ens/v5/registrar"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient/simulated"
	"github.com/stretchr/testify/require"
)

// laggyBackend answers the next hide commitmentAt reads with zero, as a
// load-balanced RPC node that has not seen the commit block yet would.
type laggyBackend struct {
	simulated.Client
	hide atomic.Int32
}

var commitmentAtSelector = crypto.Keccak256([]byte("commitmentAt(bytes32)"))[:4]

func (l *laggyBackend) CallContract(ctx context.Context, msg ethereum.CallMsg, block *big.Int) ([]byte, error) {
	if len(msg.Data) >= 4 && bytes.Equal(msg.Data[:4], commitmentAtSelector) && l.hide.Load() > 0 {
		l.hide.Add(-1)
		return make([]byte, 32), nil
	}
	return l.Client.CallContract(ctx, msg, block)
}

// TestCommitmentVisibilityLag checks that, with WithReadYourWrites,
// CheckRegister and WaitForCommitment ride out a commitment that reads as
// missing for a few polls and still report one that never appears, and that
// without the option nothing is retried.
func TestCommitmentVisibilityLag(t *testing.T) {
	chain := simchain.New(t)
	ctx := context.Background()
	alice := chain.Alice
	lag := &laggyBackend{Client: chain.Client}
	client, err := ens.NewClient(ctx, lag, ens.WithChainConfig(chain.Config), ens.WithReadYourWrites(5, time.Millisecond))
	require.NoError(t, err)
	reg := client.Registrars().ETHRegistrar()

	secret, err := registrar.NewSecret()
	require.NoError(t, err)
	params := registrar.RegistrationParams{Commitment: registrar.Commitment{
		Label: "laggy", Owner: alice.Address, Secret: secret, Duration: 365 * 24 * time.Hour,
	}}
	commit, h, err := reg.Commit(params.Commitment)
	require.NoError(t, err)
	chain.Send(t, alice, commit)

	// Two stale reads: the pre-flight still sees the commitment (too new).
	lag.hide.Store(2)
	var tooNew *registrar.CommitmentTooNewError
	require.ErrorAs(t, reg.CheckRegister(ctx, alice.Address, params), &tooNew)
	require.Zero(t, lag.hide.Load())

	// WaitForCommitment polls through a longer lag.
	chain.AdvanceTime(t, simchain.MinCommitmentAge+time.Second)
	lag.hide.Store(5)
	require.NoError(t, reg.WaitForCommitment(ctx, h))

	// A commitment that never appears is still reported.
	require.ErrorIs(t, reg.WaitForCommitment(ctx, crypto.Keccak256Hash([]byte("missing"))), registrar.ErrNoCommitment)

	// Without the option one stale read is reported at once.
	plain, err := ens.NewClient(ctx, lag, ens.WithChainConfig(chain.Config))
	require.NoError(t, err)
	lag.hide.Store(1)
	require.ErrorIs(t, plain.Registrars().ETHRegistrar().WaitForCommitment(ctx, h), registrar.ErrNoCommitment)
	require.Zero(t, lag.hide.Load())
}

// clockLagBackend reports the head block's time lagSeconds behind for the
// next hide header reads, as a load-balanced RPC node a block or two behind
// would.
type clockLagBackend struct {
	simulated.Client
	hide       atomic.Int32
	lagSeconds uint64
}

func (l *clockLagBackend) HeaderByNumber(ctx context.Context, number *big.Int) (*types.Header, error) {
	h, err := l.Client.HeaderByNumber(ctx, number)
	if err != nil || l.hide.Load() <= 0 {
		return h, err
	}
	l.hide.Add(-1)
	lagged := types.CopyHeader(h)
	lagged.Time -= l.lagSeconds
	return lagged, nil
}

// TestCheckRegisterRidesOutClockLag checks that, with WithReadYourWrites,
// CheckRegister re-reads a block time that is short of the commitment's
// valid-from time (a node behind the one WaitForCommitment saw) instead of
// refusing the registration as too new.
func TestCheckRegisterRidesOutClockLag(t *testing.T) {
	chain := simchain.New(t)
	ctx := context.Background()
	alice := chain.Alice
	lag := &clockLagBackend{Client: chain.Client, lagSeconds: 20}
	client, err := ens.NewClient(ctx, lag, ens.WithChainConfig(chain.Config), ens.WithReadYourWrites(3, time.Millisecond))
	require.NoError(t, err)
	c := client
	reg := c.Registrars().ETHRegistrar()

	secret, err := registrar.NewSecret()
	require.NoError(t, err)
	params := registrar.RegistrationParams{Commitment: registrar.Commitment{
		Label: "clocklag", Owner: alice.Address, Secret: secret, Duration: 365 * 24 * time.Hour,
	}}
	commit, _, err := reg.Commit(params.Commitment)
	require.NoError(t, err)
	chain.Send(t, alice, commit)
	chain.AdvanceTime(t, simchain.MinCommitmentAge+time.Second)
	price, err := reg.RegisterPrice(ctx, params.Label, params.Duration, common.Address{})
	require.NoError(t, err)
	chain.MintUSDC(t, alice.Address, price.Total())
	chain.Send(t, alice, c.Registrars().ApprovePayment(common.Address{}, chain.Config.V2.ETHRegistrar, price.Total()))

	lag.hide.Store(2)
	require.NoError(t, reg.CheckRegister(ctx, alice.Address, params))
	require.Zero(t, lag.hide.Load())
}
