// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package v2_test

import (
	"bytes"
	"context"
	"math/big"
	"sync/atomic"
	"testing"
	"time"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/internal/simchain"
	v2 "github.com/ensdomains/go-ens/v5/v2"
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

// TestCommitmentVisibilityLag checks that Register and WaitForCommitment
// ride out a commitment that reads as missing for a few polls, and still
// report ErrNoCommitment for one that never appears.
func TestCommitmentVisibilityLag(t *testing.T) {
	defer v2.SetCommitmentPollingForTest(5*time.Millisecond, 100*time.Millisecond)()
	chain := simchain.New(t)
	ctx := context.Background()
	lag := &laggyBackend{Client: chain.Client}
	client, err := ens.NewClient(ctx, lag, ens.WithChainConfig(chain.Config))
	require.NoError(t, err)
	reg := v2.NewClient(client).ETHRegistrar()
	opts := chain.Alice.Opts(t)

	secret, err := v2.NewSecret()
	require.NoError(t, err)
	params := v2.RegistrationParams{Commitment: v2.Commitment{
		Label: "laggy", Owner: chain.Alice.Address, Secret: secret, Duration: 365 * 24 * time.Hour,
	}}
	tx, h, err := reg.Commit(opts, params.Commitment)
	require.NoError(t, err)
	chain.Wait(t, tx)

	// Two stale reads: Register still sees the commitment (too new).
	lag.hide.Store(2)
	_, err = reg.Register(ctx, opts, params)
	var tooNew *v2.CommitmentTooNewError
	require.ErrorAs(t, err, &tooNew)
	require.Zero(t, lag.hide.Load())

	// WaitForCommitment polls through a longer lag.
	chain.AdvanceTime(t, simchain.MinCommitmentAge+time.Second)
	lag.hide.Store(5)
	require.NoError(t, reg.WaitForCommitment(ctx, h))

	// A commitment that never appears is still reported.
	require.ErrorIs(t, reg.WaitForCommitment(ctx, crypto.Keccak256Hash([]byte("missing"))), v2.ErrNoCommitment)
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

// TestRegisterRidesOutClockLag checks that Register re-reads a block time
// that is a few seconds short of the commitment's valid-from time (a node
// behind the one WaitForCommitment saw) instead of refusing the
// registration as too new.
func TestRegisterRidesOutClockLag(t *testing.T) {
	defer v2.SetCommitmentPollingForTest(5*time.Millisecond, 50*time.Millisecond)()
	chain := simchain.New(t)
	ctx := context.Background()
	lag := &clockLagBackend{Client: chain.Client, lagSeconds: 20}
	client, err := ens.NewClient(ctx, lag, ens.WithChainConfig(chain.Config))
	require.NoError(t, err)
	c := v2.NewClient(client)
	reg := c.ETHRegistrar()
	opts := chain.Alice.Opts(t)

	secret, err := v2.NewSecret()
	require.NoError(t, err)
	params := v2.RegistrationParams{Commitment: v2.Commitment{
		Label: "clocklag", Owner: chain.Alice.Address, Secret: secret, Duration: 365 * 24 * time.Hour,
	}}
	tx, _, err := reg.Commit(opts, params.Commitment)
	require.NoError(t, err)
	chain.Wait(t, tx)
	chain.AdvanceTime(t, simchain.MinCommitmentAge+time.Second)
	price, err := reg.RegisterPrice(ctx, params.Label, params.Duration, common.Address{})
	require.NoError(t, err)
	chain.MintUSDC(t, chain.Alice.Address, price.Total())
	tx, err = c.ApprovePayment(opts, common.Address{}, chain.Config.V2.ETHRegistrar, price.Total())
	require.NoError(t, err)
	chain.Wait(t, tx)

	lag.hide.Store(2)
	tx, err = reg.Register(ctx, opts, params)
	require.NoError(t, err)
	chain.Wait(t, tx)
	require.Zero(t, lag.hide.Load())
}
