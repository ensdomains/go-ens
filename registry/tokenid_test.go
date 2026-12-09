// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package registry_test

import (
	"math/big"
	"testing"

	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/registry"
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
