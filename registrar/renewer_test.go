// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package registrar_test

import (
	"testing"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/ethregistrar"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/ethrenewerv1"
	"github.com/stretchr/testify/require"
)

// TestRenewerABIsMatch guards the shared Renewer implementation, which packs
// and decodes ETHRenewerV1's IETHRenewer calls with the ETHRegistrar binding.
func TestRenewerABIsMatch(t *testing.T) {
	registrarABI, err := ethregistrar.ETHRegistrarMetaData.ParseABI()
	require.NoError(t, err)
	renewerABI, err := ethrenewerv1.ETHRenewerV1MetaData.ParseABI()
	require.NoError(t, err)

	for _, name := range []string{"isRenewable", "getRenewPrice", "getRemainingGracePeriod", "GRACE_PERIOD", "renew", "renewBatch"} {
		want, ok := registrarABI.Methods[name]
		require.True(t, ok, name)
		got, ok := renewerABI.Methods[name]
		require.True(t, ok, name)
		require.Equal(t, want.Sig, got.Sig, name)
		require.Equal(t, want.Outputs.NonIndexed(), got.Outputs.NonIndexed(), name)
	}
	want, ok := registrarABI.Events["NameRenewed"]
	require.True(t, ok)
	got, ok := renewerABI.Events["NameRenewed"]
	require.True(t, ok)
	require.Equal(t, want.ID, got.ID)
	require.Equal(t, want.Inputs, got.Inputs)
}
