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
	"testing"
	"time"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ethereum/go-ethereum"
	"github.com/stretchr/testify/require"
)

// TestGracePeriodRetriesAfterFailure checks that a failed GRACE_PERIOD read
// is not cached for the life of the client.
func TestGracePeriodRetriesAfterFailure(t *testing.T) {
	failures := 1
	backend := &fakeBackend{}
	backend.answer = func(ethereum.CallMsg) ([]byte, error) {
		if failures > 0 {
			failures--
			return nil, errors.New("connection reset")
		}
		return common32(big.NewInt(90 * 24 * 3600)), nil
	}
	c, err := ens.NewClient(context.Background(), backend, ens.WithChainID(ens.ChainIDMainnet))
	require.NoError(t, err)

	_, err = c.GracePeriodForTest(context.Background())
	require.Error(t, err)
	got, err := c.GracePeriodForTest(context.Background())
	require.NoError(t, err)
	require.Equal(t, 90*24*time.Hour, got)

	// Cached after success: a failing backend no longer matters.
	backend.answer = func(ethereum.CallMsg) ([]byte, error) { return nil, errors.New("down") }
	got, err = c.GracePeriodForTest(context.Background())
	require.NoError(t, err)
	require.Equal(t, 90*24*time.Hour, got)
}

func common32(v *big.Int) []byte {
	out := make([]byte, 32)
	v.FillBytes(out)
	return out
}

// TestIsENSv2SeparatesRevertsFromFailures checks that a revert (a legacy
// resolver without isENSv2) means "not v2" while a transport failure is an
// error.
func TestIsENSv2SeparatesRevertsFromFailures(t *testing.T) {
	backend := &fakeBackend{}
	c, err := ens.NewClient(context.Background(), backend, ens.WithChainID(ens.ChainIDMainnet))
	require.NoError(t, err)

	backend.answer = func(ethereum.CallMsg) ([]byte, error) { return nil, errors.New("execution reverted") }
	v2, err := c.IsENSv2(context.Background())
	require.NoError(t, err)
	require.False(t, v2)

	backend.answer = func(ethereum.CallMsg) ([]byte, error) { return nil, errors.New("429 Too Many Requests") }
	_, err = c.IsENSv2(context.Background())
	require.ErrorContains(t, err, "429")

	backend.answer = func(ethereum.CallMsg) ([]byte, error) { return common32(big.NewInt(1)), nil }
	v2, err = c.IsENSv2(context.Background())
	require.NoError(t, err)
	require.True(t, v2)
}

// slowBackend answers eth_call after delay, or when ctx is done.
type slowBackend struct {
	fakeBackend
	delay time.Duration
}

func (s *slowBackend) CallContract(ctx context.Context, _ ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(s.delay):
		return nil, errors.New("node unavailable")
	}
}

// TestGracePeriodHonoursCallerDeadline checks that a caller with a short
// deadline is not held behind another caller's slow read.
func TestGracePeriodHonoursCallerDeadline(t *testing.T) {
	backend := &slowBackend{delay: 2 * time.Second}
	c, err := ens.NewClient(context.Background(), backend, ens.WithChainID(ens.ChainIDMainnet))
	require.NoError(t, err)

	go func() { _, _ = c.GracePeriodForTest(context.Background()) }()
	time.Sleep(50 * time.Millisecond) // let the slow read start

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err = c.GracePeriodForTest(ctx)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Less(t, time.Since(start), time.Second)
}
