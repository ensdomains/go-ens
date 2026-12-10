// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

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
	"github.com/ensdomains/go-ens/v5/registrar"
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
		return 0, &reverttest.DataError{Data: "0x" + hex.EncodeToString(data)}
	}
	return l.Client.EstimateGas(ctx, msg)
}

// TestPaymentVisibilityLag checks that, with WithReadYourWrites, an approve
// that reads as missing for a few polls is ridden out both by CheckRegister
// and by Send's gas estimate, and that a shortfall that persists is still
// reported, naming the token.
func TestPaymentVisibilityLag(t *testing.T) {
	chain := simchain.New(t)
	ctx := context.Background()
	alice := chain.Alice
	lag := &paymentLagBackend{Client: chain.Client, spender: chain.Config.V2.ETHRegistrar}
	client, err := ens.NewClient(ctx, lag, ens.WithChainConfig(chain.Config), ens.WithReadYourWrites(3, time.Millisecond))
	require.NoError(t, err)
	c := client
	reg := c.Registrars().ETHRegistrar()
	duration := 365 * 24 * time.Hour

	labels := []string{"lag-preflight", "lag-estimate", "lag-decoded"}
	params := make(map[string]registrar.RegistrationParams, len(labels))
	total := new(big.Int)
	for _, label := range labels {
		secret, err := registrar.NewSecret()
		require.NoError(t, err)
		p := registrar.RegistrationParams{Commitment: registrar.Commitment{Label: label, Owner: alice.Address, Secret: secret, Duration: duration}}
		commit, _, err := reg.Commit(p.Commitment)
		require.NoError(t, err)
		chain.Send(t, alice, commit)
		params[label] = p
		price, err := reg.RegisterPrice(ctx, label, duration, common.Address{})
		require.NoError(t, err)
		total.Add(total, price.Total())
	}
	chain.AdvanceTime(t, simchain.MinCommitmentAge+time.Second)
	chain.MintUSDC(t, alice.Address, total)
	chain.Send(t, alice, c.Registrars().ApprovePayment(common.Address{}, chain.Config.V2.ETHRegistrar, total))

	// The pre-flight sees a zero allowance twice, then the real one.
	lag.hideAllowance.Store(2)
	require.NoError(t, reg.CheckRegister(ctx, alice.Address, params["lag-preflight"]))
	require.Zero(t, lag.hideAllowance.Load())

	// The gas estimate lags once.
	register, err := reg.Register(params["lag-estimate"])
	require.NoError(t, err)
	lag.failEstimate.Store(1)
	tx, err := client.Send(ctx, alice.Signer(), register)
	require.NoError(t, err)
	chain.Wait(t, tx)
	require.Zero(t, lag.failEstimate.Load())

	// A shortfall that persists is still reported by the pre-flight.
	lag.hideAllowance.Store(100)
	var allowance *registrar.InsufficientAllowanceError
	require.ErrorAs(t, reg.CheckRegister(ctx, alice.Address, params["lag-decoded"]), &allowance)
	require.Equal(t, chain.USDC, allowance.Token)
	lag.hideAllowance.Store(0)

	// One that only the estimate sees is reported decoded, with the token.
	register, err = reg.Register(params["lag-decoded"])
	require.NoError(t, err)
	lag.failEstimate.Store(100)
	_, err = client.Send(ctx, alice.Signer(), register)
	require.ErrorAs(t, err, &allowance)
	require.Equal(t, chain.USDC, allowance.Token)
	require.Equal(t, chain.Config.V2.ETHRegistrar, allowance.Spender)
	require.EqualValues(t, 96, lag.failEstimate.Load(), "one estimate and three retries")

	// Without the option the first lagging estimate is reported.
	plain, err := ens.NewClient(ctx, lag, ens.WithChainConfig(chain.Config))
	require.NoError(t, err)
	lag.failEstimate.Store(1)
	_, err = plain.Send(ctx, alice.Signer(), register)
	require.ErrorIs(t, err, registrar.ErrInsufficientAllowance)
}
