// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"context"
	"testing"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

// TestResolveLiteralAddress checks that input without a dot is accepted only
// as a full 40-digit address. Short hex used to be left-padded, so a
// mistyped name such as "cafe" or "eth" came back as an address.
func TestResolveLiteralAddress(t *testing.T) {
	ctx := context.Background()
	want := common.HexToAddress("0xb8c2C29ee19D8307cb7255e1Cd9CbDE883A267d5")
	for _, in := range []string{
		"0xb8c2C29ee19D8307cb7255e1Cd9CbDE883A267d5",
		"0Xb8c2c29ee19d8307cb7255e1cd9cbde883a267d5",
		"b8c2C29ee19D8307cb7255e1Cd9CbDE883A267d5",
	} {
		got, err := ens.Resolve(ctx, nil, in)
		require.NoError(t, err, in)
		require.Equal(t, want, got, in)
	}
	for _, in := range []string{
		"", "0", "0x", "0x1", "cafe", "dead", "eth", "abc", "12zz", "vitalik",
		"0xb8c2C29ee19D8307cb7255e1Cd9CbDE883A267d",    // 39 digits
		"0xb8c2C29ee19D8307cb7255e1Cd9CbDE883A267dz",   // 40 characters, not hex
		"0xb8c2C29ee19D8307cb7255e1Cd9CbDE883A267d500", // too long
		"0x0000000000000000000000000000000000000000",
	} {
		got, err := ens.Resolve(ctx, nil, in)
		require.Error(t, err, in)
		require.Equal(t, common.Address{}, got, in)
	}
}
