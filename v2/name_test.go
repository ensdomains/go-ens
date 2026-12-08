// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package v2_test

import (
	"context"
	"testing"

	ens "github.com/ensdomains/go-ens/v5"
	v2 "github.com/ensdomains/go-ens/v5/v2"
	"github.com/stretchr/testify/require"
)

// TestETHNameRequiresSecondLevel checks that ETHName refuses anything but a
// second-level .eth name. It used to bind "sub.example.eth" to the .eth
// registry with label "sub", so writes addressed sub.eth.
func TestETHNameRequiresSecondLevel(t *testing.T) {
	root, err := ens.NewClient(context.Background(), nil, ens.WithChainID(ens.ChainIDMainnet))
	require.NoError(t, err)
	c := v2.NewClient(root)

	for _, in := range []string{"example", "example.eth", "Example.eth", "example.eth.", "eth"} {
		n, err := c.ETHName(in)
		require.NoError(t, err, in)
		require.True(t, n.IsETH2LD(), in)
		require.Equal(t, n.Label+".eth", n.FQDN, in)
	}
	n, err := c.ETHName("Example.eth")
	require.NoError(t, err)
	require.Equal(t, "example", n.Label)

	for _, in := range []string{"sub.example.eth", "example.eth.eth", "example.com", "a.b", "", ".eth"} {
		_, err := c.ETHName(in)
		require.Error(t, err, in)
	}
	_, err = c.ETHName("sub.example.eth")
	require.ErrorIs(t, err, ens.ErrNot2LD)
}
