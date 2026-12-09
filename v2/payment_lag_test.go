// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package v2_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"math/big"
	"sync/atomic"
	"testing"
	"time"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/internal/revert/reverttest"
	"github.com/ensdomains/go-ens/v5/internal/simchain"
	v2 "github.com/ensdomains/go-ens/v5/v2"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient/simulated"
	"github.com/stretchr/testify/require"
)

var allowanceSelector = crypto.Keccak256([]byte("allowance(address,address)"))[:4]

// paymentLagBackend imitates a load-balanced RPC whose nodes lag behind an
// approve: the next hideAllowance allowance reads return zero, and the next
// failEstimate gas estimates revert with ERC20InsufficientAllowance.
type paymentLagBackend struct {
	simulated.Client
	hideAllowance atomic.Int32
	failEstimate  atomic.Int32
	spender       common.Address
}

func (l *paymentLagBackend) CallContract(ctx context.Context, msg ethereum.CallMsg, block *big.Int) ([]byte, error) {
	if len(msg.Data) >= 4 && bytes.Equal(msg.Data[:4], allowanceSelector) && l.hideAllowance.Load() > 0 {
		l.hideAllowance.Add(-1)
		return make([]byte, 32), nil
	}
	return l.Client.CallContract(ctx, msg, block)
}

func (l *paymentLagBackend) EstimateGas(ctx context.Context, msg ethereum.CallMsg) (uint64, error) {
	if l.failEstimate.Load() > 0 {
		l.failEstimate.Add(-1)
		data, err := reverttest.Encode("ERC20InsufficientAllowance(address,uint256,uint256)", l.spender, big.NewInt(0), big.NewInt(1))
		if err != nil {
			return 0, err
		}
		return 0, &rpcErr{data: "0x" + hex.EncodeToString(data)}
	}
	return l.Client.EstimateGas(ctx, msg)
}

// TestPaymentVisibilityLag checks that Register rides out an approve that
// reads as missing for a few polls, both in the pre-flight and in the gas
// estimate, and still reports a shortfall that persists, naming the token.
func TestPaymentVisibilityLag(t *testing.T) {
	defer v2.SetCommitmentPollingForTest(5*time.Millisecond, 50*time.Millisecond)()
	defer v2.SetPaymentPollingForTest(time.Millisecond, 3)()
	chain := simchain.New(t)
	ctx := context.Background()
	lag := &paymentLagBackend{Client: chain.Client, spender: chain.Config.V2.ETHRegistrar}
	client, err := ens.NewClient(ctx, lag, ens.WithChainConfig(chain.Config))
	require.NoError(t, err)
	c := v2.NewClient(client)
	reg := c.ETHRegistrar()
	opts := chain.Alice.Opts(t)
	duration := 365 * 24 * time.Hour

	labels := []string{"lag-preflight", "lag-estimate", "lag-missing", "lag-decoded"}
	params := make(map[string]v2.RegistrationParams, len(labels))
	total := new(big.Int)
	for _, label := range labels {
		secret, err := v2.NewSecret()
		require.NoError(t, err)
		p := v2.RegistrationParams{Commitment: v2.Commitment{Label: label, Owner: chain.Alice.Address, Secret: secret, Duration: duration}}
		tx, _, err := reg.Commit(opts, p.Commitment)
		require.NoError(t, err)
		chain.Wait(t, tx)
		params[label] = p
		price, err := reg.RegisterPrice(ctx, label, duration, common.Address{})
		require.NoError(t, err)
		total.Add(total, price.Total())
	}
	chain.AdvanceTime(t, simchain.MinCommitmentAge+time.Second)
	chain.MintUSDC(t, chain.Alice.Address, total)
	tx, err := c.ApprovePayment(opts, common.Address{}, chain.Config.V2.ETHRegistrar, total)
	require.NoError(t, err)
	chain.Wait(t, tx)

	// The pre-flight sees a zero allowance twice, then the real one.
	lag.hideAllowance.Store(2)
	tx, err = reg.Register(ctx, opts, params["lag-preflight"])
	require.NoError(t, err)
	chain.Wait(t, tx)
	require.Zero(t, lag.hideAllowance.Load())

	// The pre-flight passes but the gas estimate lags once.
	lag.failEstimate.Store(1)
	tx, err = reg.Register(ctx, opts, params["lag-estimate"])
	require.NoError(t, err)
	chain.Wait(t, tx)
	require.Zero(t, lag.failEstimate.Load())

	// A shortfall that persists is still reported by the pre-flight.
	lag.hideAllowance.Store(100)
	_, err = reg.Register(ctx, opts, params["lag-missing"])
	var allowance *v2.InsufficientAllowanceError
	require.ErrorAs(t, err, &allowance)
	require.Equal(t, chain.USDC, allowance.Token)
	lag.hideAllowance.Store(0)

	// One that only the estimate sees is reported decoded, with the token.
	lag.failEstimate.Store(100)
	_, err = reg.Register(ctx, opts, params["lag-decoded"])
	require.ErrorAs(t, err, &allowance)
	require.Equal(t, chain.USDC, allowance.Token)
	require.Equal(t, chain.Config.V2.ETHRegistrar, allowance.Spender)
}
