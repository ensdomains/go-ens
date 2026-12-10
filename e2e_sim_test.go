// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/internal/revert/reverttest"
	"github.com/ensdomains/go-ens/v5/internal/simchain"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/registrar"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ensdomains/go-ens/v5/resolver"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient/simulated"
	"github.com/stretchr/testify/require"
)

// TestSimulatedEndToEnd runs the whole v2 write path on an in-process chain
// built from the vendored mainnet bytecode: register example.eth with USDC
// after deploying a PermissionedResolver with initial records, read the
// records back through UniversalResolverV2, renew, create a subname with a
// user registry, change roles and observe the token id regenerate, and
// transfer the name.
func TestSimulatedEndToEnd(t *testing.T) {
	chain := simchain.New(t)
	ctx := context.Background()
	c := chain.ENS
	alice := chain.Alice

	// A failed oracle lookup is not cached: the next call succeeds.
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, err := c.Registrars().Oracle(cancelled)
	require.Error(t, err)
	_, err = c.Registrars().Oracle(ctx)
	require.NoError(t, err)

	ok, err := chain.ENS.IsENSv2(ctx)
	require.NoError(t, err)
	require.True(t, ok)
	open, err := c.Registrars().RegistrationOpen(ctx)
	require.NoError(t, err)
	require.True(t, open)

	reg := c.Registrars().ETHRegistrar()
	// A failed constants read is not cached either.
	_, err = reg.Constants(cancelled)
	require.Error(t, err)
	consts, err := reg.Constants(ctx)
	require.NoError(t, err)
	require.Equal(t, simchain.MinCommitmentAge, consts.MinCommitmentAge)

	// Resolver first, with initial records set inside initialize().
	salt := registry.OwnedResolverSalt(alice.Address, 0)
	resolverAddr, err := c.Registries().Factory().PredictProxyAddress(ctx, alice.Address, salt)
	require.NoError(t, err)
	pr := c.Resolvers().PermissionedResolver(resolverAddr)
	setAddr, err := pr.SetAddress("example.eth", names.CoinTypeETH, alice.Address.Bytes())
	require.NoError(t, err)
	setText, err := pr.SetText("example.eth", "description", "hello from go-ens")
	require.NoError(t, err)
	deploy, predicted, err := c.Resolvers().DeployPermissionedResolver(ctx, alice.Address, resolver.DeployResolverParams{Salt: salt, InitCalls: []ens.Call{setAddr, setText}})
	require.NoError(t, err)
	require.Equal(t, resolverAddr, predicted)
	ev, err := c.Registries().Factory().ParseProxyDeployed(chain.Send(t, alice, deploy))
	require.NoError(t, err)
	require.Equal(t, resolverAddr, ev.Proxy)
	require.Equal(t, alice.Address, ev.Sender)
	impl, err := c.Registries().Factory().VerifyContract(ctx, resolverAddr)
	require.NoError(t, err)
	require.Equal(t, chain.Config.V2.PermissionedResolverImpl, impl)
	// VerifyProxy names the factory that vouches for a proxy and marks an
	// earlier factory as legacy.
	verified, err := c.Registries().VerifyProxy(ctx, resolverAddr)
	require.NoError(t, err)
	require.Equal(t, &registry.ProxyVerification{Factory: chain.Config.V2.VerifiableFactory, Implementation: impl}, verified)
	legacyCfg := chain.Config
	legacyCfg.LegacyVerifiableFactories = []common.Address{chain.Config.V2.VerifiableFactory}
	legacyCfg.V2.VerifiableFactory = common.Address{}
	legacyENS, err := ens.NewClient(ctx, chain.Client, ens.WithChainConfig(legacyCfg))
	require.NoError(t, err)
	verified, err = legacyENS.Registries().VerifyProxy(ctx, resolverAddr)
	require.NoError(t, err)
	require.True(t, verified.Legacy)
	require.Equal(t, impl, verified.Implementation)
	var notVerified *registry.VerificationFailedError
	_, err = c.Registries().VerifyProxy(ctx, chain.Config.V2.ETHRegistry)
	require.ErrorAs(t, err, &notVerified)
	_, err = c.Registries().VerifyProxy(ctx, alice.Address)
	require.ErrorAs(t, err, &notVerified)
	hasRoot, err := pr.HasRootRoles(ctx, resolver.AllRoles, alice.Address)
	require.NoError(t, err)
	require.True(t, hasRoot)

	// Price and payment.
	available, err := reg.IsAvailable(ctx, "example")
	require.NoError(t, err)
	require.True(t, available)
	price, err := reg.RegisterPrice(ctx, "example", 365*24*time.Hour, common.Address{})
	require.NoError(t, err)
	require.Equal(t, chain.USDC, price.Token)
	require.True(t, price.Base.Sign() > 0)
	require.Equal(t, 0, price.Premium.Sign())
	t.Logf("example.eth for a year: %s USDC base units", price.Total())

	secret, err := registrar.NewSecret()
	require.NoError(t, err)
	params := registrar.RegistrationParams{Commitment: registrar.Commitment{
		Label: "example", Owner: alice.Address, Secret: secret, Resolver: resolverAddr, Duration: 365 * 24 * time.Hour,
	}}

	// The pre-flight refuses a registration before any commitment.
	require.ErrorIs(t, reg.CheckRegister(ctx, alice.Address, params), registrar.ErrNoCommitment)

	commit, h, err := reg.Commit(params.Commitment)
	require.NoError(t, err)
	chain.Send(t, alice, commit)
	onchain, err := reg.MakeCommitmentOnChain(ctx, params.Commitment)
	require.NoError(t, err)
	require.Equal(t, onchain, h)
	at, err := reg.CommitmentAt(ctx, h)
	require.NoError(t, err)
	require.False(t, at.IsZero())

	// Too new: the pre-flight says when the commitment becomes valid.
	err = reg.CheckRegister(ctx, alice.Address, params)
	var tooNew *registrar.CommitmentTooNewError
	require.ErrorAs(t, err, &tooNew)
	chain.AdvanceTime(t, simchain.MinCommitmentAge+time.Second)

	// No balance, then no allowance.
	require.ErrorIs(t, reg.CheckRegister(ctx, alice.Address, params), registrar.ErrInsufficientBalance)
	_, err = c.Registrars().PlanApproval(ctx, common.Address{}, alice.Address, chain.Config.V2.ETHRegistrar, price.Total())
	require.ErrorIs(t, err, registrar.ErrInsufficientBalance)
	chain.MintUSDC(t, alice.Address, new(big.Int).Mul(price.Total(), big.NewInt(10)))
	err = reg.CheckRegister(ctx, alice.Address, params)
	var allowance *registrar.InsufficientAllowanceError
	require.ErrorAs(t, err, &allowance)
	require.Equal(t, chain.Config.V2.ETHRegistrar, allowance.Spender)
	approval, err := c.Registrars().PlanApproval(ctx, common.Address{}, alice.Address, chain.Config.V2.ETHRegistrar, price.Total())
	require.NoError(t, err)
	require.Equal(t, []ens.StepKind{ens.StepApprove}, stepKinds(approval))
	chain.Execute(t, alice, approval)
	approval, err = c.Registrars().PlanApproval(ctx, common.Address{}, alice.Address, chain.Config.V2.ETHRegistrar, price.Total())
	require.NoError(t, err)
	require.Empty(t, approval.Steps, "allowance already sufficient")

	// Register.
	require.NoError(t, reg.CheckRegister(ctx, alice.Address, params))
	register, err := reg.Register(params)
	require.NoError(t, err)
	receipt := chain.Send(t, alice, register)
	res, err := reg.ParseRegistered(receipt)
	require.NoError(t, err)
	require.Equal(t, "example", res.Label)
	require.Equal(t, alice.Address, res.Owner)
	require.Equal(t, resolverAddr, res.Resolver)
	require.Equal(t, 0, res.Base.Cmp(price.Base))

	ethReg := c.Registries().ETHRegistry()
	emancipated, err := ethReg.IsEmancipated(ctx)
	require.NoError(t, err)
	require.True(t, emancipated, "harness must emancipate the .eth registry like mainnet")
	st, err := ethReg.State(ctx, "example")
	require.NoError(t, err)
	require.Equal(t, registry.StatusRegistered, st.Status)
	require.Equal(t, alice.Address, st.LatestOwner)
	require.Equal(t, 0, st.TokenID.Cmp(res.TokenID))
	owner, err := ethReg.Owner(ctx, "example")
	require.NoError(t, err)
	require.Equal(t, alice.Address, owner)
	roles, err := ethReg.Roles(ctx, "example", alice.Address)
	require.NoError(t, err)
	require.True(t, roles.HasAll(registry.RegistrationRoles))
	require.False(t, roles.Has(registry.RoleRenew))

	// Reads through UniversalResolverV2 land on the PermissionedResolver.
	addr, err := chain.ENS.Address(ctx, "example.eth")
	require.NoError(t, err)
	require.Equal(t, alice.Address, addr)
	text, err := chain.ENS.Text(ctx, "example.eth", "description")
	require.NoError(t, err)
	require.Equal(t, "hello from go-ens", text)
	recs, err := chain.ENS.Records(ctx, "example.eth", ens.RecordsRequest{Texts: []string{"description", "missing"}, Coins: []uint64{60}, Contenthash: true})
	require.NoError(t, err)
	require.Equal(t, "hello from go-ens", recs.Texts["description"])
	require.NotContains(t, recs.Texts, "missing")
	require.Equal(t, alice.Address.Bytes(), recs.Coins[60])
	require.Empty(t, recs.Errors)
	// pubkey is not a PermissionedResolver profile.
	_, _, err = chain.ENS.PubKey(ctx, "example.eth")
	require.ErrorIs(t, err, ens.ErrUnsupportedProfile)
	info, err := chain.ENS.WritableResolver(ctx, "example.eth")
	require.NoError(t, err)
	require.Equal(t, resolverAddr, info.Underlying)
	require.Equal(t, ens.ResolverFamilyPermissioned, info.Family)
	require.True(t, info.Writable)
	v2owner, err := chain.ENS.Owner(ctx, "example.eth")
	require.NoError(t, err)
	require.Equal(t, alice.Address, v2owner)

	// Wildcard: a subname without its own records resolves through the
	// parent's resolver, which has no record for it.
	_, err = chain.ENS.Address(ctx, "sub.example.eth")
	require.ErrorIs(t, err, ens.ErrNotSet)

	// More records through SetRecords, then a multicoin address.
	setRecords, err := pr.SetRecords("example.eth", resolver.RecordSet{Texts: map[string]string{"url": "https://example.org"}, Coins: map[uint64][]byte{evmCoin(t, 10): alice.Address.Bytes()}})
	require.NoError(t, err)
	chain.Send(t, alice, setRecords)
	op, err := chain.ENS.MultiAddress(ctx, "example.eth", evmCoin(t, 10))
	require.NoError(t, err)
	require.Equal(t, alice.Address.Bytes(), op)
	_, err = pr.SetAddress("example.eth", evmCoin(t, 10), []byte{1, 2, 3})
	require.ErrorIs(t, err, resolver.ErrInvalidEVMAddress)

	// Migration status of a native v2 registration.
	ms, err := chain.ENS.MigrationStatus(ctx, "example.eth")
	require.NoError(t, err)
	require.Equal(t, ens.MigrationStateNativeV2, ms.State)
	require.Equal(t, alice.Address, ms.Owner)

	// Renewal routes to the registrar.
	renewer, _, err := c.Registrars().ChooseRenewer(ctx, "example")
	require.NoError(t, err)
	require.Equal(t, chain.Config.V2.ETHRegistrar, renewer.Address())
	before := st.Expiry
	renewal := registrar.RenewData{Label: "example", Duration: 365 * 24 * time.Hour}
	renew, err := c.Registrars().Renew(ctx, alice.Address, renewal, common.Address{})
	require.NoError(t, err)
	require.Equal(t, []ens.StepKind{ens.StepApprove, ens.StepRenew}, stepKinds(renew))
	// Once the price is approved the plan is the renewal alone.
	chain.Send(t, alice, renew.Steps[0].Call)
	renew, err = c.Registrars().Renew(ctx, alice.Address, renewal, common.Address{})
	require.NoError(t, err)
	require.Equal(t, []ens.StepKind{ens.StepRenew}, stepKinds(renew))
	renewals, err := renewer.ParseRenewed(chain.Execute(t, alice, renew)[0])
	require.NoError(t, err)
	require.Len(t, renewals, 1)
	require.Equal(t, before.Add(365*24*time.Hour), renewals[0].NewExpiry)

	// Subname with a user registry: plan, execute, read back.
	n, err := c.Name(ctx, "example.eth")
	require.NoError(t, err)
	require.Equal(t, ens.StateRegistered, n.State())
	require.Equal(t, alice.Address, n.Owner())
	require.Equal(t, alice.Address, n.Manager())
	require.Equal(t, resolverAddr, n.Resolver())
	require.Equal(t, ens.ResolverFamilyPermissioned, n.ResolverFamily())
	require.False(t, n.Wrapped())
	// Name routes record writes to the PermissionedResolver.
	setNote, err := n.SetText("note", "set through Name")
	require.NoError(t, err)
	chain.Send(t, alice, setNote)
	note, err := chain.ENS.Text(ctx, "example.eth", "note")
	require.NoError(t, err)
	require.Equal(t, "set through Name", note)
	noSub, err := ethReg.Subregistry(ctx, "example")
	require.NoError(t, err)
	require.Equal(t, common.Address{}, noSub)
	plan, err := c.Registries().PlanCreateSubname(ctx, alice.Address, registry.SubnameParams{Name: "sub.example.eth", Owner: chain.Bob.Address, Resolver: resolverAddr})
	require.NoError(t, err)
	require.Equal(t, []ens.StepKind{ens.StepDeployRegistry, ens.StepSetSubregistry, ens.StepSetParent, ens.StepRegister}, stepKinds(plan.Plan))
	require.Len(t, chain.Execute(t, alice, plan.Plan), 4)
	subRegAddr, err := ethReg.Subregistry(ctx, "example")
	require.NoError(t, err)
	require.Equal(t, plan.ParentRegistry, subRegAddr)
	subReg := c.Registries().Registry(subRegAddr)
	parent, label, err := subReg.Parent(ctx)
	require.NoError(t, err)
	require.Equal(t, chain.Config.V2.ETHRegistry, parent)
	require.Equal(t, "example", label)
	subOwner, err := subReg.Owner(ctx, "sub")
	require.NoError(t, err)
	require.Equal(t, chain.Bob.Address, subOwner)
	subName, err := c.Name(ctx, "sub.example.eth")
	require.NoError(t, err)
	require.Equal(t, ens.StateRegistered, subName.State())
	require.Equal(t, chain.Bob.Address, subName.Owner())
	// With the registry in place, Name plans a further subname as one step.
	another, err := n.CreateSubname(ctx, alice.Address, "another", chain.Bob.Address, common.Address{})
	require.NoError(t, err)
	require.Equal(t, []ens.StepKind{ens.StepRegister}, stepKinds(another))
	// The subname's registry keeps its deployer's root roles: a safe
	// transfer is refused and the unsafe one is planned instead.
	_, err = subName.Transfer(ctx, alice.Address)
	var notEmancipated *registry.TransferUnsafeError
	require.ErrorAs(t, err, &notEmancipated)
	require.Equal(t, registry.TransferUnsafeNotEmancipated, notEmancipated.Reason)
	unsafeMove, err := subName.UnsafeTransfer(ctx, alice.Address)
	require.NoError(t, err)
	require.Equal(t, []ens.StepKind{ens.StepTransfer}, stepKinds(unsafeMove))
	// A name nobody holds has no route for writes.
	missing, err := c.Name(ctx, "missing.example.eth")
	require.NoError(t, err)
	require.Equal(t, ens.StateAvailable, missing.State())
	_, err = missing.SetResolver(resolverAddr)
	var unsupported *ens.UnsupportedInStateError
	require.ErrorAs(t, err, &unsupported)
	_, err = missing.UnsafeTransfer(ctx, alice.Address)
	require.ErrorIs(t, err, ens.ErrUnsupportedInState)
	regs, err := c.Registries().Helper().Registries(ctx, "sub.example.eth")
	require.NoError(t, err)
	require.Equal(t, []common.Address{{}, subReg.Address(), chain.Config.V2.ETHRegistry, chain.Config.V2.RootRegistry}, regs)
	// Re-planning is idempotent: the registry exists, only the register
	// step remains and it fails because the subname exists.
	_, err = c.Registries().PlanCreateSubname(ctx, alice.Address, registry.SubnameParams{Name: "sub.example.eth", Owner: chain.Bob.Address})
	require.ErrorIs(t, err, registry.ErrSubnameExists)
	// Overwrite only touches the fields that are set: an unchanged resolver
	// needs no step and the subregistry is left alone (not cleared).
	over, err := c.Registries().PlanCreateSubname(ctx, alice.Address, registry.SubnameParams{Name: "sub.example.eth", Owner: chain.Bob.Address, Resolver: resolverAddr, Overwrite: true})
	require.NoError(t, err)
	require.Empty(t, over.Steps)
	other := common.HexToAddress("0x000000000000000000000000000000000000bEEF")
	over, err = c.Registries().PlanCreateSubname(ctx, alice.Address, registry.SubnameParams{Name: "sub.example.eth", Owner: chain.Bob.Address, Resolver: other, Overwrite: true})
	require.NoError(t, err)
	require.Equal(t, []ens.StepKind{ens.StepSetResolver}, stepKinds(over.Plan))
	plan2, err := c.Registries().PlanCreateSubname(ctx, alice.Address, registry.SubnameParams{Name: "other.example.eth", Owner: chain.Bob.Address})
	require.NoError(t, err)
	require.Equal(t, []ens.StepKind{ens.StepRegister}, stepKinds(plan2.Plan))
	// A registry running a superseded implementation is detected and
	// refused unless the caller opts in.
	subImpl, err := subReg.Implementation(ctx)
	require.NoError(t, err)
	require.Equal(t, chain.Config.V2.UserRegistryImpl, subImpl)
	ethImpl, err := ethReg.Implementation(ctx)
	require.NoError(t, err)
	require.Equal(t, common.Address{}, ethImpl)
	affected, err := subReg.IsAffected(ctx)
	require.NoError(t, err)
	require.False(t, affected)
	flaggedCfg := chain.Config
	flaggedCfg.AffectedUserRegistryImpls = []common.Address{subImpl}
	flaggedENS, err := ens.NewClient(ctx, chain.Client, ens.WithChainConfig(flaggedCfg))
	require.NoError(t, err)
	flagged := flaggedENS
	affected, err = flagged.Registries().Registry(subReg.Address()).IsAffected(ctx)
	require.NoError(t, err)
	require.True(t, affected)
	_, err = flagged.Registries().PlanCreateSubname(ctx, alice.Address, registry.SubnameParams{Name: "other.example.eth", Owner: chain.Bob.Address})
	require.ErrorIs(t, err, registry.ErrRegistryAffected)
	// A superseded (not affected) implementation is reported but not refused.
	supersededCfg := chain.Config
	supersededCfg.SupersededUserRegistryImpls = []common.Address{subImpl}
	supersededENS, err := ens.NewClient(ctx, chain.Client, ens.WithChainConfig(supersededCfg))
	require.NoError(t, err)
	superseded := supersededENS
	isSuperseded, err := superseded.Registries().Registry(subReg.Address()).IsSuperseded(ctx)
	require.NoError(t, err)
	require.True(t, isSuperseded)
	_, err = superseded.Registries().PlanCreateSubname(ctx, alice.Address, registry.SubnameParams{Name: "other.example.eth", Owner: chain.Bob.Address})
	require.NoError(t, err)
	// A custom-error revert from getParent is a revert, not a transport
	// failure: the plan skips the parent check instead of failing.
	parentENS, err := ens.NewClient(ctx, parentReverts{chain.Client}, ens.WithChainConfig(chain.Config))
	require.NoError(t, err)
	_, err = parentENS.Registries().PlanCreateSubname(ctx, alice.Address, registry.SubnameParams{Name: "other.example.eth", Owner: chain.Bob.Address})
	require.NoError(t, err)
	// A registry already deployed at the predicted address (same deployer
	// and salt) is checked before the plan attaches it.
	bob := chain.Bob
	deepSalt, err := registry.UserRegistrySalt("sub.example.eth", 0)
	require.NoError(t, err)
	deployRegistry, _, err := c.Registries().DeployUserRegistry(ctx, bob.Address, registry.DeployRegistryParams{Salt: deepSalt})
	require.NoError(t, err)
	chain.Send(t, bob, deployRegistry)
	_, _, err = c.Registries().DeployUserRegistry(ctx, bob.Address, registry.DeployRegistryParams{Salt: deepSalt})
	require.ErrorIs(t, err, registry.ErrSaltInUse)
	deep, err := c.Registries().PlanCreateSubname(ctx, bob.Address, registry.SubnameParams{Name: "deep.sub.example.eth", Owner: bob.Address})
	require.NoError(t, err)
	require.NotContains(t, stepKinds(deep.Plan), ens.StepDeployRegistry)
	_, err = flagged.Registries().PlanCreateSubname(ctx, bob.Address, registry.SubnameParams{Name: "deep.sub.example.eth", Owner: bob.Address})
	require.ErrorIs(t, err, registry.ErrRegistryAffected)
	// A failed implementation read is an error, never "not affected".
	brokenENS, err := ens.NewClient(ctx, failingStorage{chain.Client}, ens.WithChainConfig(flaggedCfg))
	require.NoError(t, err)
	_, err = brokenENS.Registries().Registry(subReg.Address()).IsAffected(ctx)
	require.ErrorContains(t, err, "storage unavailable")
	_, err = brokenENS.Registries().PlanCreateSubname(ctx, alice.Address, registry.SubnameParams{Name: "other.example.eth", Owner: chain.Bob.Address})
	require.ErrorContains(t, err, "storage unavailable")
	plan3, err := flagged.Registries().PlanCreateSubname(ctx, alice.Address, registry.SubnameParams{Name: "other.example.eth", Owner: chain.Bob.Address, AllowAffectedRegistry: true})
	require.NoError(t, err)
	require.Equal(t, []ens.StepKind{ens.StepRegister}, stepKinds(plan3.Plan))
	// Bob owns the subname and can set its records on a resolver he
	// controls; here he cannot write to Alice's resolver.
	bobText, err := pr.SetText("sub.example.eth", "x", "y")
	require.NoError(t, err)
	_, err = chain.ENS.Send(ctx, bob.Signer(), bobText)
	require.ErrorIs(t, err, registry.ErrUnauthorized)

	// Roles: granting regenerates the token id; the transfer helper
	// refuses while another account holds roles, UnsafeTransfer works.
	tokenBefore, err := ethReg.TokenID(ctx, "example")
	require.NoError(t, err)
	grant, err := ethReg.GrantRoles("example", registry.NewRoles(registry.RoleSetResolver), chain.Bob.Address)
	require.NoError(t, err)
	receipt = chain.Send(t, alice, grant)
	regen, err := ethReg.ParseTokenRegenerated(receipt)
	require.NoError(t, err)
	require.Len(t, regen, 1)
	require.Equal(t, 0, regen[0].OldTokenID.Cmp(tokenBefore))
	tokenAfter, err := ethReg.TokenID(ctx, "example")
	require.NoError(t, err)
	require.NotEqual(t, 0, tokenAfter.Cmp(tokenBefore))
	require.True(t, registry.SameName(tokenBefore, tokenAfter))
	stale, err := ethReg.OwnerOf(ctx, tokenBefore)
	require.NoError(t, err)
	require.Equal(t, common.Address{}, stale, "stale token id has no owner")
	bobHas, err := ethReg.HasRoles(ctx, "example", registry.NewRoles(registry.RoleSetResolver), chain.Bob.Address)
	require.NoError(t, err)
	require.True(t, bobHas)

	require.NoError(t, n.Refresh(ctx))
	_, err = n.Transfer(ctx, chain.Bob.Address)
	var unsafe *registry.TransferUnsafeError
	require.ErrorAs(t, err, &unsafe)
	require.Equal(t, registry.TransferUnsafeMultipleAssignees, unsafe.Reason)
	revoke, err := ethReg.RevokeRoles("example", registry.NewRoles(registry.RoleSetResolver), chain.Bob.Address)
	require.NoError(t, err)
	chain.Send(t, alice, revoke)
	// The transfer checks are read when the plan is made, so the revoke is
	// seen without a refresh; the snapshot's accessors are not.
	transfer, err := n.Transfer(ctx, chain.Bob.Address)
	require.NoError(t, err)
	require.Equal(t, []ens.StepKind{ens.StepTransfer}, stepKinds(transfer))
	chain.Execute(t, alice, transfer)
	require.NoError(t, n.Refresh(ctx))
	require.Equal(t, chain.Bob.Address, n.Owner())

	// Alice can no longer act; the revert decodes to a typed error.
	setResolver, err := n.SetResolver(common.Address{})
	require.NoError(t, err)
	_, err = chain.ENS.Send(ctx, alice.Signer(), setResolver)
	require.True(t, errors.Is(err, registry.ErrUnauthorized), "%v", err)
}

func stepKinds(p ens.Plan) []ens.StepKind {
	var out []ens.StepKind
	for _, s := range p.Steps {
		out = append(out, s.Kind)
	}
	return out
}

// failingStorage is a simulated backend whose StorageAt always fails, as a
// rate-limited or unreachable node would.
type failingStorage struct{ simulated.Client }

func (failingStorage) StorageAt(context.Context, common.Address, common.Hash, *big.Int) ([]byte, error) {
	return nil, errors.New("storage unavailable")
}

// parentReverts makes getParent() revert with a registered custom error.
type parentReverts struct{ simulated.Client }

var getParentSelector = crypto.Keccak256([]byte("getParent()"))[:4]

func (p parentReverts) CallContract(ctx context.Context, msg ethereum.CallMsg, block *big.Int) ([]byte, error) {
	if len(msg.Data) >= 4 && bytes.Equal(msg.Data[:4], getParentSelector) {
		data := append(crypto.Keccak256([]byte("UnexpiredCommitmentExists(bytes32)"))[:4:4], make([]byte, 32)...)
		return nil, &reverttest.DataError{Data: data}
	}
	return p.Client.CallContract(ctx, msg, block)
}

func evmCoin(t *testing.T, chainID uint64) uint64 {
	t.Helper()
	coinType, err := names.EVMCoinType(chainID)
	require.NoError(t, err)
	return coinType
}
