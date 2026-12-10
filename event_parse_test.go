// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"testing"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/ethregistrar"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/ethrenewerv1"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/permissionedregistry"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/verifiablefactory"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/require"
)

// eventID returns the signature topic of a binding's event.
func eventID(t *testing.T, md *bind.MetaData, event string) common.Hash {
	t.Helper()
	parsed, err := md.ParseABI()
	require.NoError(t, err)
	ev, ok := parsed.Events[event]
	require.True(t, ok, event)
	return ev.ID
}

// The receipt parsers skip logs of other events, but a log of the event
// they look for that does not decode is an error, not a missing event.
func TestParseEventsSurfaceDecodeErrors(t *testing.T) {
	c := offlineClient(t)
	ethRegistrar := c.Registrars().ETHRegistrar()
	renewer := c.Registrars().RenewerV1()
	ethRegistry := c.Registries().ETHRegistry()
	factory := c.Registries().Factory()

	other := common.HexToHash("0x01")
	receipt := func(addr common.Address, topic common.Hash) *types.Receipt {
		return &types.Receipt{Logs: []*types.Log{
			{Address: addr, Topics: []common.Hash{other}},
			{Address: addr},
			{Address: addr, Topics: []common.Hash{topic}, Data: []byte{1}},
		}}
	}
	cases := []struct {
		name  string
		addr  common.Address
		topic common.Hash
		parse func(*types.Receipt) error
	}{
		{
			"Registrar.ParseRegistered", ethRegistrar.Address(), eventID(t, &ethregistrar.ETHRegistrarMetaData, "NameRegistered"),
			func(r *types.Receipt) error { _, err := ethRegistrar.ParseRegistered(r); return err },
		},
		{
			"Registrar.ParseRenewed", ethRegistrar.Address(), eventID(t, &ethregistrar.ETHRegistrarMetaData, "NameRenewed"),
			func(r *types.Receipt) error { _, err := ethRegistrar.ParseRenewed(r); return err },
		},
		{
			"RenewerV1.ParseRenewed", renewer.Address(), eventID(t, &ethrenewerv1.ETHRenewerV1MetaData, "NameRenewed"),
			func(r *types.Receipt) error { _, err := renewer.ParseRenewed(r); return err },
		},
		{
			"Registry.ParseRegistered", ethRegistry.Address(), eventID(t, &permissionedregistry.PermissionedRegistryMetaData, "LabelRegistered"),
			func(r *types.Receipt) error { _, err := ethRegistry.ParseRegistered(r); return err },
		},
		{
			"Registry.ParseTokenRegenerated", ethRegistry.Address(), eventID(t, &permissionedregistry.PermissionedRegistryMetaData, "TokenRegenerated"),
			func(r *types.Receipt) error { _, err := ethRegistry.ParseTokenRegenerated(r); return err },
		},
		{
			"Factory.ParseProxyDeployed", factory.Address(), eventID(t, &verifiablefactory.VerifiableFactoryMetaData, "ProxyDeployed"),
			func(r *types.Receipt) error { _, err := factory.ParseProxyDeployed(r); return err },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.parse(receipt(tc.addr, tc.topic))
			require.ErrorContains(t, err, "decode")
		})
	}

	regen, err := ethRegistry.ParseTokenRegenerated(&types.Receipt{Logs: []*types.Log{{Address: ethRegistry.Address(), Topics: []common.Hash{other}}}})
	require.NoError(t, err)
	require.Empty(t, regen)
}
