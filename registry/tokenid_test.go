// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package registry_test

import (
	"math/big"
	"testing"
	"time"

	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

func TestTokenIDHelpers(t *testing.T) {
	id, err := registry.LabelID("vitalik")
	require.NoError(t, err)
	h, err := names.LabelHash("vitalik")
	require.NoError(t, err)
	require.Equal(t, 0, id.Cmp(new(big.Int).SetBytes(h[:])), "LabelID is the labelhash as uint256")

	// Normalisation applies.
	upper, err := registry.LabelID("VITALIK")
	require.NoError(t, err)
	require.Equal(t, 0, id.Cmp(upper))

	canon := registry.CanonicalID(id)
	require.Equal(t, uint32(0), registry.VersionOf(canon))
	require.Equal(t, 0, new(big.Int).Rsh(canon, 32).Cmp(new(big.Int).Rsh(id, 32)), "high bits untouched")

	v7 := registry.WithVersion(id, 7)
	require.Equal(t, uint32(7), registry.VersionOf(v7))
	require.True(t, registry.SameName(id, v7))
	require.True(t, registry.SameName(canon, v7))
	require.Equal(t, 0, registry.CanonicalID(v7).Cmp(canon))

	// LibLabel.withVersion: anyId ^ uint32(anyId) ^ versionId.
	low := new(big.Int).And(id, big.NewInt(0xffffffff))
	expect := new(big.Int).Xor(id, low)
	expect.Xor(expect, big.NewInt(7))
	require.Equal(t, 0, expect.Cmp(v7))

	other, err := registry.LabelID("nick")
	require.NoError(t, err)
	require.False(t, registry.SameName(id, other))
}

func TestRegisterRejectsExpiryBefore1970(t *testing.T) {
	reg := registry.NewClient(&chain.Conn{}).Registry(common.HexToAddress("0x01"))
	for _, expiry := range []time.Time{time.Unix(-1, 0), time.Date(1969, 1, 1, 0, 0, 0, 0, time.UTC), {}} {
		_, err := reg.Renew("example", expiry)
		require.ErrorIs(t, err, registry.ErrInvalidExpiry, "%s", expiry)
		_, err = reg.Register(registry.RegisterParams{Label: "example", Owner: common.HexToAddress("0x02"), Expiry: expiry})
		require.ErrorIs(t, err, registry.ErrInvalidExpiry, "%s", expiry)
	}
	_, err := reg.Renew("example", registry.NoExpiry)
	require.NoError(t, err)
	_, err = reg.Renew("example", time.Unix(1_900_000_000, 0))
	require.NoError(t, err)
}
