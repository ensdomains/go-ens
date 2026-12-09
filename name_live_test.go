// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"context"
	"errors"
	"strings"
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
// account entitled to send it. Which writes a name must support is derived
// from its snapshot: a supported write must be built and must simulate, and
// an unsupported one must be refused with the expected error.
// Nothing is signed or sent.
func TestLiveNameRouting(t *testing.T) {
	states := probeRouting(t, livetest.Mainnet(t), routingSamples)
	require.NotZero(t, states[ens.StateUnmigrated], "no sample is unmigrated any more: add one")
	require.NotZero(t, states[ens.StateRegistered], "no sample is registered on v2")
}

// TestSepoliaNameRouting runs the same guard on the Sepolia fixtures, which
// include what mainnet has no stable sample of: a wrapped, locked name.
func TestSepoliaNameRouting(t *testing.T) {
	states := probeRouting(t, livetest.SepoliaV2(t), []string{
		"bnmig-0601-fe-address-001-r04.eth", // unwrapped v1 name
		"bnmig-0665-fe-perm-001-r04.eth",    // wrapped, locked v1 name
		"bnmig-0091-leg-rn-003-r04.eth",     // reserved v1 name the renewal test renews
	})
	require.Equal(t, 3, states[ens.StateUnmigrated], "the fixtures are unmigrated v1 names")
}

// probeRouting builds every Name write for each sample and simulates it,
// returning how many samples were in each state.
func probeRouting(t *testing.T, c *ens.Client, samples []string) map[ens.NameState]int {
	t.Helper()
	ctx := context.Background()
	recipient := common.HexToAddress("0x000000000000000000000000000000000000dEaD")
	states := map[ens.NameState]int{}
	for _, sample := range samples {
		t.Run(sample, func(t *testing.T) {
			n, err := c.Name(ctx, sample)
			require.NoError(t, err)
			t.Logf("%s at block %s: %s owner=%s manager=%s resolver=%s (%s) wrapped=%v locked=%v expiry=%s",
				n, n.Block(), n.State(), n.Owner().Hex(), n.Manager().Hex(), n.Resolver().Hex(), n.ResolverFamily(), n.Wrapped(), n.Locked(), n.Expiry().Format(time.DateOnly))
			states[n.State()]++
			require.Equal(t, n.Locked(), n.Fuses().Has(ens.FuseCannotUnwrap))
			pinned := c.At(n.Block())
			// What must work is decided here, from the snapshot, so that a
			// regression which refuses every write cannot pass.
			held := n.State() == ens.StateUnmigrated || n.State() == ens.StateRegistered
			renewable := strings.HasSuffix(sample, ".eth") && strings.Count(sample, ".") == 1 && n.State() != ens.StateAvailable
			var recordRefusal error // the only refusal a record write may meet
			switch {
			case !held:
				recordRefusal = ens.ErrUnsupportedInState
			case n.Resolver() == (common.Address{}):
				recordRefusal = ens.ErrNoResolver
			case n.ResolverFamily() != ens.ResolverFamilyPermissioned && n.ResolverFamily() != ens.ResolverFamilyNodeKeyed:
				recordRefusal = ens.ErrResolverNotWritable
			case n.State() == ens.StateRegistered && n.ResolverFamily() == ens.ResolverFamilyNodeKeyed && n.Resolver() != c.Config().V2.PublicResolverV2:
				recordRefusal = ens.ErrResolverNotWritable // a v1 resolver left on a migrated name
			}
			unsupported := func(supported bool) error {
				if supported {
					return nil
				}
				return ens.ErrUnsupportedInState
			}
			// refused reports a refusal, after checking it is the expected one.
			refused := func(what string, err, expected error) bool {
				t.Helper()
				if expected == nil {
					require.NoError(t, err, "%s must be routed for a name that is %s", what, n.State())
					return false
				}
				require.ErrorIs(t, err, expected, what)
				t.Logf("%s: %v", what, err)
				return true
			}
			simulate := func(what string, from common.Address, call ens.Call, err, expected error) {
				t.Helper()
				if refused(what, err, expected) {
					return
				}
				_, err = pinned.Simulate(ctx, from, call)
				require.NoError(t, err, "%s from %s", what, from.Hex())
				t.Logf("%s: simulates to %s", what, call.To.Hex())
			}
			plan := func(what string, from common.Address, p ens.Plan, err, expected error) {
				t.Helper()
				if refused(what, err, expected) {
					return
				}
				require.NotEmpty(t, p.Steps, what)
				// Later steps depend on earlier ones being mined; the first
				// is the one a simulation can check.
				simulate(what+" ("+string(p.Steps[0].Kind)+")", from, p.Steps[0].Call, nil, nil)
			}

			call, err := n.SetResolver(n.Resolver())
			simulate("SetResolver", n.Manager(), call, err, unsupported(held))
			call, err = n.SetText("com.github.go-ens.probe", "1")
			simulate("SetText", n.Manager(), call, err, recordRefusal)
			call, err = n.SetAddress(names.CoinTypeETH, n.Owner().Bytes())
			simulate("SetAddress", n.Manager(), call, err, recordRefusal)
			p, err := n.Transfer(ctx, recipient)
			plan("Transfer", n.Owner(), p, err, unsupported(held))
			p, err = n.CreateSubname(ctx, n.Manager(), "go-ens-probe", n.Manager(), n.Resolver())
			plan("CreateSubname", n.Manager(), p, err, unsupported(held))
			p, err = n.Renew(ctx, n.Owner(), 24*time.Hour, common.Address{})
			if renewable && errors.Is(err, registrar.ErrInsufficientBalance) {
				t.Logf("Renew: routed, but the owner holds too little of the payment token to simulate: %v", err)
			} else {
				plan("Renew", n.Owner(), p, err, unsupported(renewable))
			}
		})
	}
	return states
}
