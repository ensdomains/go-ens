// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math/big"
	"os"
	"testing"
	"time"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/internal/livetest"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/registrar"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ensdomains/go-ens/v5/resolver"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// Sepolia fixtures from contracts-v2 deployments/sepolia/fixtures.md: names
// the pre-migration seeded as RESERVED on the v2 .eth registry.
var sepoliaReservedFixtures = []string{
	"bnmig-0601-fe-address-001-r04", // unwrapped v1 name
	"bnmig-0665-fe-perm-001-r04",    // wrapped, locked v1 name
}

func TestSepoliaCutoverStatus(t *testing.T) {
	c := livetest.Sepolia(t)
	ok, err := c.IsENSv2(context.Background())
	require.NoError(t, err)
	t.Logf("sepolia %s isENSv2=%v", c.Config().V2.UniversalResolver.Hex(), ok)
	v2c := c
	open, err := v2c.Registrars().RegistrationOpen(context.Background())
	require.NoError(t, err)
	t.Logf("sepolia v2 registration open: %v", open)
}

func TestSepoliaV2Reads(t *testing.T) {
	c := livetest.SepoliaV2(t)
	ctx := context.Background()
	ok, err := c.IsENSv2(ctx)
	require.NoError(t, err)
	require.True(t, ok)
	v2c := c
	for _, label := range sepoliaReservedFixtures {
		st, err := v2c.Registries().ETHRegistry().State(ctx, label)
		require.NoError(t, err)
		t.Logf("%s.eth: %s expiry=%s", label, st.Status, st.Expiry)
		ms, err := c.MigrationStatus(ctx, label+".eth")
		require.NoError(t, err)
		t.Logf("%s.eth migration: %s wrapped=%v locked=%v", label, ms.State, ms.Wrapped, ms.Locked)
	}
	parent, label, err := v2c.Registries().ETHRegistry().Parent(ctx)
	require.NoError(t, err)
	require.Equal(t, c.Config().V2.RootRegistry, parent)
	require.Equal(t, "eth", label)
}

// TestSepoliaWritePath registers a throwaway name with mock USDC when a
// funded key is supplied through GO_ENS_TEST_SEPOLIA_KEY and v2
// registration has been enabled on Sepolia. It deploys a resolver with
// records, registers, reads back through UniversalResolverV2, creates a
// subname and unregisters it again.
func TestSepoliaWritePath(t *testing.T) {
	keyHex := os.Getenv(livetest.SepoliaKeyEnv)
	if keyHex == "" {
		t.Skipf("%s not set", livetest.SepoliaKeyEnv)
	}
	key, err := crypto.HexToECDSA(keyHex)
	require.NoError(t, err)
	root := livetest.SepoliaV2(t, livetest.WriteOptions()...)
	ctx := context.Background()
	c := root
	open, err := c.Registrars().RegistrationOpen(ctx)
	require.NoError(t, err)
	if !open {
		t.Skip("v2 registration is not enabled on Sepolia yet")
	}
	signer := ens.NewKeySigner(big.NewInt(int64(ens.ChainIDSepolia)), key)
	me := signer.Address
	from := livetest.Sender{T: t, Client: root, Signer: signer}
	var call ens.Call

	var rnd [6]byte
	_, err = rand.Read(rnd[:])
	require.NoError(t, err)
	label := "go-ens-" + hex.EncodeToString(rnd[:])
	name := label + ".eth"

	// Resolver with initial records.
	salt, err := registry.RandomSalt()
	require.NoError(t, err)
	resolverAddr, err := c.Registries().Factory().PredictProxyAddress(ctx, me, salt)
	require.NoError(t, err)
	pr := c.Resolvers().PermissionedResolver(resolverAddr)
	setAddr, err := pr.SetAddress(name, names.CoinTypeETH, me.Bytes())
	require.NoError(t, err)
	call, _, err = c.Resolvers().DeployPermissionedResolver(ctx, me, resolver.DeployResolverParams{Salt: salt, InitCalls: []ens.Call{setAddr}})
	require.NoError(t, err)
	from.Send(call)

	// Mock USDC: mint, approve.
	price, err := c.Registrars().ETHRegistrar().RegisterPrice(ctx, label, 28*24*time.Hour, common.Address{})
	require.NoError(t, err)
	from.Send(c.Registrars().Token(price.Token).Mint(me, price.Total()))
	approval, err := c.Registrars().PlanApproval(ctx, price.Token, me, c.Config().V2.ETHRegistrar, price.Total())
	require.NoError(t, err)
	from.Execute(approval)

	// Commit, wait, register.
	secret, err := registrar.NewSecret()
	require.NoError(t, err)
	params := registrar.RegistrationParams{Commitment: registrar.Commitment{Label: label, Owner: me, Secret: secret, Resolver: resolverAddr, Duration: 28 * 24 * time.Hour}}
	call, h, err := c.Registrars().ETHRegistrar().Commit(params.Commitment)
	require.NoError(t, err)
	from.Send(call)
	require.NoError(t, c.Registrars().ETHRegistrar().WaitForCommitment(ctx, h))
	require.NoError(t, c.Registrars().ETHRegistrar().CheckRegister(ctx, me, params))
	call, err = c.Registrars().ETHRegistrar().Register(params)
	require.NoError(t, err)
	res, err := c.Registrars().ETHRegistrar().ParseRegistered(from.Send(call))
	require.NoError(t, err)
	require.Equal(t, label, res.Label)

	eventually(t, func() bool {
		addr, err := root.Address(ctx, name)
		return err == nil && addr == me
	}, "registered name resolves")
	eventually(t, func() bool {
		ms, err := root.MigrationStatus(ctx, name)
		return err == nil && ms.State == ens.MigrationStateNativeV2
	}, "registered name is native-v2")

	// Primary name through the v1 reverse registrar (the EOA path).
	call, err = root.SetPrimaryName(name)
	require.NoError(t, err)
	from.Send(call)
	eventually(t, func() bool {
		primary, err := root.PrimaryName(ctx, me)
		return err == nil && primary == name
	}, "primary name via v1 registrar")

	// Primary name through the v2 adapters, stored in the PermissionedResolver.
	claimOK, _, err := c.Resolvers().ReverseAdapters().IsEnabled(ctx)
	require.NoError(t, err)
	if claimOK {
		primary, err := c.PlanPrimaryName(ctx, me, resolverAddr, name)
		require.NoError(t, err)
		require.Len(t, from.Execute(primary), 2)
		eventually(t, func() bool {
			primary, err := root.PrimaryName(ctx, me)
			return err == nil && primary == name
		}, "primary name via adapters")
		res, err := root.Reverse(ctx, me.Bytes(), names.CoinTypeETH)
		require.NoError(t, err)
		t.Logf("reverse via adapters: resolver=%s reverseResolver=%s", res.Resolver.Hex(), res.ReverseResolver.Hex())
	} else {
		t.Log("reverse adapters not enabled on Sepolia; skipped the adapter path")
	}

	// Scoped resolver roles: a delegate may set one text key only.
	delegate := common.HexToAddress("0x000000000000000000000000000000000000d00d")
	scope := resolver.TextScope("com.example")
	call, err = pr.GrantSetterRoles(scope, delegate)
	require.NoError(t, err)
	from.Send(call)
	eventually(t, func() bool {
		has, err := pr.HasRoles(ctx, scope.Resource(), registry.NewRoles(scope.Role()), delegate)
		return err == nil && has
	}, "delegate holds the scoped role")
	hasRoot, err := pr.HasRootRoles(ctx, registry.NewRoles(scope.Role()), delegate)
	require.NoError(t, err)
	require.False(t, hasRoot)
	from.Send(pr.RevokeScopedRoles(scope, delegate))
	eventually(t, func() bool {
		has, err := pr.HasRoles(ctx, scope.Resource(), registry.NewRoles(scope.Role()), delegate)
		return err == nil && !has
	}, "scoped role revoked")

	// Records: set, link to the default record (clears), set again.
	call, err = pr.SetRecords(name, resolver.RecordSet{Texts: map[string]string{"description": "go-ens sepolia"}})
	require.NoError(t, err)
	from.Send(call)
	eventually(t, func() bool {
		desc, err := root.Text(ctx, name, "description")
		return err == nil && desc == "go-ens sepolia"
	}, "text record visible after SetRecords")
	call, err = pr.LinkToRecord(name, nil)
	require.NoError(t, err)
	from.Send(call)
	eventually(t, func() bool {
		_, err := root.Text(ctx, name, "description")
		return errors.Is(err, ens.ErrNotSet)
	}, "linking to record 0 clears the name's records")
	eventually(t, func() bool {
		_, err := root.Address(ctx, name)
		return errors.Is(err, ens.ErrNotSet)
	}, "address cleared with the record")
	call, err = pr.SetAddr(name, me)
	require.NoError(t, err)
	from.Send(call)
	eventually(t, func() bool {
		addr, err := root.Address(ctx, name)
		return err == nil && addr == me
	}, "address set again")

	// The same name through ens.Name, which routes each write from the
	// name's state.
	n, err := root.Name(ctx, name)
	require.NoError(t, err)
	require.Equal(t, ens.StateRegistered, n.State())
	require.Equal(t, me, n.Owner())
	require.Equal(t, me, n.Manager())
	require.Equal(t, resolverAddr, n.Resolver())
	require.Equal(t, ens.ResolverFamilyPermissioned, n.ResolverFamily())

	call, err = n.SetText("url", "https://example.org")
	require.NoError(t, err)
	from.Send(call)
	eventually(t, func() bool {
		url, err := root.Text(ctx, name, "url")
		return err == nil && url == "https://example.org"
	}, "text record set through Name")

	const site = "ipfs://bafybeigdyrzt5sfp7udm7hu76uh7y26nf3efuylqabf3oclgtqy55fbzdi"
	hash, err := names.StringToContenthash(site)
	require.NoError(t, err)
	call, err = n.SetContenthash(hash)
	require.NoError(t, err)
	from.Send(call)
	eventually(t, func() bool {
		got, err := root.ContenthashString(ctx, name)
		return err == nil && got == site
	}, "contenthash set through Name")

	call, err = n.SetResolver(resolverAddr)
	require.NoError(t, err)
	from.Send(call)

	// Renewal: the plan approves the price, then renews through ETHRegistrar.
	from.Send(c.Registrars().Token(price.Token).Mint(me, price.Total()))
	renew, err := n.Renew(ctx, me, 24*time.Hour, common.Address{})
	require.NoError(t, err)
	require.Equal(t, ens.StepRenew, renew.Steps[len(renew.Steps)-1].Kind)
	from.Execute(renew)
	eventually(t, func() bool {
		after, err := root.Name(ctx, name)
		return err == nil && after.Expiry().Equal(n.Expiry().Add(24*time.Hour))
	}, "expiry extended by a day through Name")

	// Subname: deploy and attach a registry, then register.
	subname, err := n.CreateSubname(ctx, me, "sub", me, resolverAddr)
	require.NoError(t, err)
	require.Equal(t, ens.StepRegister, subname.Steps[len(subname.Steps)-1].Kind)
	from.Execute(subname)
	var sub *ens.Name
	eventually(t, func() bool {
		var err error
		sub, err = root.Name(ctx, "sub."+name)
		return err == nil && sub.State() == ens.StateRegistered && sub.Owner() == me
	}, "subname registered through Name")
	call, err = sub.SetText("note", "a subname")
	require.NoError(t, err)
	from.Send(call)
	eventually(t, func() bool {
		note, err := root.Text(ctx, "sub."+name, "note")
		return err == nil && note == "a subname"
	}, "subname text record")

	// Transfer the subname away, then the name itself.
	var rndAddr [20]byte
	_, err = rand.Read(rndAddr[:])
	require.NoError(t, err)
	recipient := common.BytesToAddress(rndAddr[:])
	// The user registry the plan deployed keeps its deployer's root roles,
	// so it is not emancipated and refuses a safe transfer.
	_, err = sub.Transfer(ctx, recipient)
	var unsafeTransfer *registry.TransferUnsafeError
	require.ErrorAs(t, err, &unsafeTransfer)
	require.Equal(t, registry.TransferUnsafeNotEmancipated, unsafeTransfer.Reason)
	transfer, err := sub.UnsafeTransfer(ctx, recipient)
	require.NoError(t, err)
	from.Execute(transfer)
	eventually(t, func() bool {
		owner, err := root.Owner(ctx, "sub."+name)
		return err == nil && owner == recipient
	}, "subname transferred through Name")
	eventually(t, func() bool { return n.Refresh(ctx) == nil && n.Owner() == me }, "name snapshot refreshed")
	transfer, err = n.Transfer(ctx, recipient)
	require.NoError(t, err)
	from.Execute(transfer)
	eventually(t, func() bool {
		owner, err := root.Owner(ctx, name)
		return err == nil && owner == recipient
	}, "name transferred through Name")
	t.Logf("registered and exercised %s", name)
}

// TestSepoliaRenewReservedV1 renews a reserved (unmigrated) v1 fixture through
// ETHRenewerV1, which must extend both the v2 reservation and the v1 registrar
// expiry. Anyone may pay for a renewal, so the fixture's owner is irrelevant.
func TestSepoliaRenewReservedV1(t *testing.T) {
	keyHex := os.Getenv(livetest.SepoliaKeyEnv)
	if keyHex == "" {
		t.Skipf("%s not set", livetest.SepoliaKeyEnv)
	}
	key, err := crypto.HexToECDSA(keyHex)
	require.NoError(t, err)
	root := livetest.SepoliaV2(t, livetest.WriteOptions()...)
	ctx := context.Background()
	c := root
	signer := ens.NewKeySigner(big.NewInt(int64(ens.ChainIDSepolia)), key)
	from := livetest.Sender{T: t, Client: root, Signer: signer}

	const label = "bnmig-0091-leg-rn-003-r04" // "ETHRenewerV1 renews active reserved name in both systems"
	renewer, st, err := c.Registrars().ChooseRenewer(ctx, label)
	require.NoError(t, err)
	require.Equal(t, registry.StatusReserved, st.Status)
	require.Equal(t, c.Config().V2.ETHRenewerV1, renewer.Address())

	before, err := root.MigrationStatus(ctx, label+".eth")
	require.NoError(t, err)
	v1Before := before.V1Expiry

	duration := 24 * time.Hour
	amount, err := renewer.RenewPrice(ctx, label, duration, common.Address{})
	require.NoError(t, err)
	from.Send(c.Registrars().Token(c.Config().DefaultPaymentToken).Mint(signer.Address, amount))
	renew, err := c.Registrars().Renew(ctx, signer.Address, registrar.RenewData{Label: label, Duration: duration}, common.Address{})
	require.NoError(t, err)
	receipts := from.Execute(renew)
	renewals, err := renewer.ParseRenewed(receipts[len(receipts)-1])
	require.NoError(t, err)
	require.Len(t, renewals, 1)
	require.Equal(t, st.Expiry.Add(duration), renewals[0].NewExpiry)

	eventually(t, func() bool {
		after, err := c.Registries().ETHRegistry().State(ctx, label)
		return err == nil && after.Status == registry.StatusReserved && after.Expiry.Equal(st.Expiry.Add(duration))
	}, "renewal extends the reservation and keeps it reserved")
	eventually(t, func() bool {
		after, err := root.MigrationStatus(ctx, label+".eth")
		return err == nil && after.V1Expiry.Equal(v1Before.Add(duration))
	}, "v1 registrar expiry extended too")
	t.Logf("renewed %s.eth by %s through ETHRenewerV1 for %s USDC base units", label, duration, amount)
}

// eventually retries a read for a short while: public Sepolia RPCs are
// load-balanced and a node may lag a block behind the one that returned the
// receipt.
func eventually(t *testing.T, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(90 * time.Second)
	for {
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for: %s", what)
		}
		time.Sleep(3 * time.Second)
	}
}
