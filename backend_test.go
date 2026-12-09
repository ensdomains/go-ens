// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"context"
	"math/big"
	"sync"
	"testing"
	"time"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/ethclient/simulated"
	"github.com/stretchr/testify/require"
)

// The two backends callers actually use must satisfy ens.Backend.
var (
	_ ens.Backend = (*ethclient.Client)(nil)
	_ ens.Backend = simulated.Client(nil)
)

// blockRecorder answers every read with zeroes and records the block each
// one was made at.
type blockRecorder struct {
	ens.Backend
	mu         sync.Mutex
	callBlocks []*big.Int
	headBlocks []*big.Int
	headTime   uint64
}

func (b *blockRecorder) CallContract(_ context.Context, _ ethereum.CallMsg, block *big.Int) ([]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.callBlocks = append(b.callBlocks, block)
	return make([]byte, 32), nil
}

func (b *blockRecorder) HeaderByNumber(_ context.Context, block *big.Int) (*types.Header, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.headBlocks = append(b.headBlocks, block)
	return &types.Header{Number: big.NewInt(1), Time: b.headTime}, nil
}

// TestClientAtPinsReads checks that a client from At makes its calls and
// its clock read at that block, and that the original keeps following the
// latest block.
func TestClientAtPinsReads(t *testing.T) {
	ctx := context.Background()
	backend := &blockRecorder{headTime: 1_700_000_000}
	latest, err := ens.NewClient(ctx, backend, ens.WithChainID(ens.ChainIDMainnet))
	require.NoError(t, err)
	require.Nil(t, latest.Block())

	block := big.NewInt(21_000_000)
	pinned := latest.At(block)
	require.Equal(t, 0, block.Cmp(pinned.Block()))
	block.SetInt64(1) // the client keeps its own copy
	require.Equal(t, int64(21_000_000), pinned.Block().Int64())
	require.Nil(t, latest.Block(), "At must not change the receiver")

	_, err = pinned.Call(ctx, common.HexToAddress("0x1"), nil)
	require.NoError(t, err)
	_, err = pinned.IsENSv2(ctx)
	require.NoError(t, err)
	_, err = pinned.Registries().ETHRegistry().IsEmancipated(ctx)
	require.NoError(t, err)
	now, err := pinned.ChainTime(ctx)
	require.NoError(t, err)
	require.Equal(t, time.Unix(1_700_000_000, 0).UTC(), now)

	require.Len(t, backend.callBlocks, 3)
	for _, got := range backend.callBlocks {
		require.NotNil(t, got)
		require.Equal(t, int64(21_000_000), got.Int64())
	}
	require.Len(t, backend.headBlocks, 1)
	require.Equal(t, int64(21_000_000), backend.headBlocks[0].Int64())

	backend.callBlocks, backend.headBlocks = nil, nil
	_, err = latest.Call(ctx, common.HexToAddress("0x1"), nil)
	require.NoError(t, err)
	_, err = latest.ChainTime(ctx)
	require.NoError(t, err)
	require.Nil(t, backend.callBlocks[0])
	require.Nil(t, backend.headBlocks[0])
	require.Nil(t, pinned.At(nil).Block())
}
