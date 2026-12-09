// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"context"
	"errors"
	"math/big"
	"net/http"
	"testing"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/internal/simchain"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/require"
)

func TestSendOptions(t *testing.T) {
	chain := simchain.New(t)
	ctx := context.Background()
	alice := chain.Alice.Signer()
	call := ens.NewCall(chain.Bob.Address, nil, big.NewInt(1))

	nonce, err := chain.Client.PendingNonceAt(ctx, alice.Address)
	require.NoError(t, err)
	feeCap, tip := big.NewInt(50_000_000_000), big.NewInt(2_000_000_000)
	tx, err := chain.ENS.Send(ctx, alice, call, ens.WithNonce(nonce), ens.WithGasLimit(30_000), ens.WithGasFees(feeCap, tip))
	require.NoError(t, err)
	require.Equal(t, nonce, tx.Nonce())
	require.EqualValues(t, 30_000, tx.Gas())
	require.Equal(t, feeCap, tx.GasFeeCap())
	require.Equal(t, tip, tx.GasTipCap())
	require.Equal(t, big.NewInt(1), tx.Value())
	chain.Wait(t, tx)

	tx, err = chain.ENS.Send(ctx, alice, call, ens.WithGasPrice(feeCap))
	require.NoError(t, err)
	require.EqualValues(t, types.LegacyTxType, tx.Type())
	require.Equal(t, feeCap, tx.GasPrice())
	// Without WithGasLimit the estimate (21,000) gets the margin.
	require.EqualValues(t, 21_000+21_000/4+50_000, tx.Gas())

	_, err = chain.ENS.Send(ctx, alice, ens.Call{})
	require.ErrorIs(t, err, ens.ErrNotConfigured)
}

func TestExecuteNamesTheFailedStep(t *testing.T) {
	chain := simchain.New(t)
	ctx := context.Background()
	var plan ens.Plan
	plan.Add(ens.StepApprove, ens.Call{To: chain.Bob.Address, Value: big.NewInt(1)})
	// The USDC mock has no fallback: plain value to it reverts.
	plan.Add(ens.StepRenew, ens.Call{To: chain.USDC, Value: big.NewInt(1)})
	plan.Add(ens.StepRegister, ens.Call{To: common.Address{}})

	receipts, err := chain.ENS.Execute(ctx, chain.Alice.Signer(), plan)
	require.ErrorContains(t, err, "renew: ")
	require.Len(t, receipts, 1)
}

// Execute passes fee options to every step and counts the nonce up from the
// one given.
func TestExecuteOptions(t *testing.T) {
	chain := simchain.New(t)
	ctx := context.Background()
	alice := chain.Alice.Signer()
	var plan ens.Plan
	plan.Add(ens.StepApprove, ens.NewCall(chain.Bob.Address, nil, big.NewInt(1)))
	plan.Add(ens.StepRenew, ens.NewCall(chain.Bob.Address, nil, big.NewInt(2)))

	nonce, err := chain.Client.PendingNonceAt(ctx, alice.Address)
	require.NoError(t, err)
	feeCap, tip := big.NewInt(50_000_000_000), big.NewInt(2_000_000_000)
	receipts, err := chain.ENS.Execute(ctx, alice, plan, ens.WithGasFees(feeCap, tip), ens.WithNonce(nonce))
	require.NoError(t, err)
	require.Len(t, receipts, 2)
	for i, receipt := range receipts {
		tx, _, err := chain.Client.TransactionByHash(ctx, receipt.TxHash)
		require.NoError(t, err)
		require.Equal(t, nonce+uint64(i), tx.Nonce())
		require.Equal(t, feeCap, tx.GasFeeCap())
		require.Equal(t, tip, tx.GasTipCap())
	}
}

// TestClientOptions checks that the HTTP client and redirect cap reach the
// CCIP-Read options and that gateway URLs switch reads to the
// resolveWithGateways entry point.
func TestClientOptions(t *testing.T) {
	ctx := context.Background()
	httpClient := &http.Client{}
	backend := &fakeBackend{}
	var selector [4]byte
	backend.answer = func(msg ethereum.CallMsg) ([]byte, error) {
		copy(selector[:], msg.Data)
		return nil, errors.New("stop here")
	}
	c, err := ens.NewClient(ctx, backend, ens.WithChainID(ens.ChainIDMainnet),
		ens.WithHTTPClient(httpClient), ens.WithMaxHops(2), ens.WithGatewayURLs([]string{"https://gateway.example/{sender}/{data}"}))
	require.NoError(t, err)
	opts := c.CCIPOptions()
	require.Same(t, httpClient, opts.HTTPClient)
	require.Equal(t, 2, opts.MaxRedirects)
	_, err = c.Address(ctx, "example.eth")
	require.ErrorContains(t, err, "stop here")
	require.Equal(t, ens.Selector("resolveWithGateways(bytes,bytes,string[])"), selector)
}
