// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"context"
	"errors"
	"testing"
	"time"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/internal/livetest"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/registrar"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

// routingSamples are mainnet names that, when this list was made on
// 2026-12-09, covered every route: unmigrated and unwrapped, wrapped, a v1
// subname, registered on v2, migrated from v1, a migrated name that
// still points at a v1 resolver, a .eth name in its grace period and a name nobody holds.
// Names migrate, so the test checks coverage rather than each name's state.
var routingSamples = []string{
	"vitalik.eth", "picaxe.eth", "docs.ens.eth", "slicewallet.eth", "manulion.eth", "sngll.eth", "nba.eth", "sub.nick.eth",
}

// TestLiveNameRouting is the guard on Name's routing table. For mainnet
// names in every state it builds every write and simulates it from the
// account entitled to send it: each must simulate, or be refused with
// ErrUnsupportedInState (or, for a record write, ErrResolverNotWritable).
// Nothing is signed or sent.
func TestLiveNameRouting(t *testing.T) {
	c := livetest.Mainnet(t)
	ctx := context.Background()
	recipient := common.HexToAddress("0x000000000000000000000000000000000000dEaD")
	states := map[ens.NameState]int{}
	for _, sample := range routingSamples {
		t.Run(sample, func(t *testing.T) {
			n, err := c.Name(ctx, sample)
			require.NoError(t, err)
			t.Logf("%s at block %s: %s owner=%s manager=%s resolver=%s (%s) wrapped=%v locked=%v expiry=%s",
				n, n.Block(), n.State(), n.Owner().Hex(), n.Manager().Hex(), n.Resolver().Hex(), n.ResolverFamily(), n.Wrapped(), n.Locked(), n.Expiry().Format(time.DateOnly))
			states[n.State()]++
			pinned := c.At(n.Block())
			simulate := func(what string, from common.Address, call ens.Call, err error) {
				t.Helper()
				if errors.Is(err, ens.ErrUnsupportedInState) || errors.Is(err, ens.ErrResolverNotWritable) {
					t.Logf("%s: %v", what, err)
					return
				}
				require.NoError(t, err, what)
				_, err = pinned.Simulate(ctx, from, call)
				require.NoError(t, err, "%s from %s", what, from.Hex())
				t.Logf("%s: simulates to %s", what, call.To.Hex())
			}
			plan := func(what string, from common.Address, p ens.Plan, err error) {
				t.Helper()
				if errors.Is(err, ens.ErrUnsupportedInState) {
					t.Logf("%s: %v", what, err)
					return
				}
				require.NoError(t, err, what)
				require.NotEmpty(t, p.Steps, what)
				// Later steps depend on earlier ones being mined; the first
				// is the one a simulation can check.
				simulate(what+" ("+string(p.Steps[0].Kind)+")", from, p.Steps[0].Call, nil)
			}

			call, err := n.SetResolver(n.Resolver())
			simulate("SetResolver", n.Manager(), call, err)
			call, err = n.SetText("com.github.go-ens.probe", "1")
			simulate("SetText", n.Manager(), call, err)
			call, err = n.SetAddress(names.CoinTypeETH, n.Owner().Bytes())
			simulate("SetAddress", n.Manager(), call, err)
			p, err := n.Transfer(ctx, recipient)
			plan("Transfer", n.Owner(), p, err)
			p, err = n.CreateSubname(ctx, n.Manager(), "go-ens-probe", n.Manager(), common.Address{})
			plan("CreateSubname", n.Manager(), p, err)
			p, err = n.Renew(ctx, n.Owner(), 24*time.Hour, common.Address{})
			if errors.Is(err, registrar.ErrInsufficientBalance) {
				t.Logf("Renew: routed, but the owner holds too little of the payment token to simulate: %v", err)
			} else {
				plan("Renew", n.Owner(), p, err)
			}
		})
	}
	require.NotZero(t, states[ens.StateUnmigrated], "no sample is unmigrated any more: add one")
	require.NotZero(t, states[ens.StateRegistered], "no sample is registered on v2")
}
