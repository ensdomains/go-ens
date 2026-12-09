// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"context"
	"testing"
	"time"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/internal/livetest"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

// TestLiveOffchainRecords resolves CCIP-Read names through the canonical
// Universal Resolver. UniversalResolverV2 batches offchain lookups through
// the local batch gateway (x-batch-gateway:true), so this covers both the
// single-record and the batched Records path.
func TestLiveOffchainRecords(t *testing.T) {
	c := livetest.Mainnet(t)
	livetest.RequireENSv2(t, c)
	for _, name := range []string{
		"jesse.base.eth",     // Basenames, resolved on Base via CCIP-Read
		"brian.cb.id",        // Coinbase offchain names
		"1.offchaindemo.eth", // ENS offchain demo resolver
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			addr, err := c.Address(ctx, name)
			require.NoError(t, err)
			require.NotEqual(t, common.Address{}, addr)
			recs, err := c.Records(ctx, name, ens.RecordsRequest{Texts: []string{"url"}, Coins: []uint64{names.CoinTypeETH}})
			require.NoError(t, err)
			require.Empty(t, recs.Errors)
			require.Equal(t, addr.Bytes(), recs.Coins[names.CoinTypeETH])
		})
	}
}

// TestLiveMigrationStatusWrappedAfterV1Expiry checks a wrapped name whose v1
// registration expired (2026-10-28) but is still reserved on v2: ownerOf
// reverts, and the name must still be reported as wrapped with an owner.
// The fixture leaves the reserved state when its v1 grace ends (2027-01-26).
func TestLiveMigrationStatusWrappedAfterV1Expiry(t *testing.T) {
	c := livetest.Mainnet(t)
	st, err := c.MigrationStatus(context.Background(), "winoptiongame-dev.eth")
	require.NoError(t, err)
	if st.State != ens.MigrationStateV1Reserved && st.State != ens.MigrationStateV1ReservedGrace {
		t.Skipf("fixture is %s now; pick another wrapped name in its v1 grace period", st.State)
	}
	require.True(t, st.Wrapped)
	require.Equal(t, c.Config().V1.NameWrapper, st.V1Owner)
	require.NotEqual(t, common.Address{}, st.Owner)
}
