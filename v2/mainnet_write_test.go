// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package v2_test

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
	v1 "github.com/ensdomains/go-ens/v5/v1"
	v2 "github.com/ensdomains/go-ens/v5/v2"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// mainnetWriteGasBudget is a generous upper bound on the gas the whole
// mainnet write path uses (two proxy deployments, commit/register, two
// primary-name paths, roles, records and a subname).
const mainnetWriteGasBudget = 4_000_000

// TestMainnetWritePath runs the v2 write path on mainnet with real funds. It
// only runs when GO_ENS_TEST_MAINNET_KEY is set; it registers a throwaway
// name for 28 days, paid in USDC from the key's balance. Before sending
// anything it checks that the wallet holds the USDC price and enough ETH for
// mainnetWriteGasBudget at the current fee cap, and stops otherwise. Set
// GO_ENS_TEST_MAINNET_DRYRUN=1 to run only those checks.
func TestMainnetWritePath(t *testing.T) {
	keyHex := os.Getenv(livetest.MainnetKeyEnv)
	if keyHex == "" {
		t.Skipf("%s not set", livetest.MainnetKeyEnv)
	}
	key, err := crypto.HexToECDSA(keyHex)
	require.NoError(t, err)
	root := livetest.Mainnet(t)
	ctx := context.Background()
	livetest.RequireENSv2(t, root)
	c := v2.NewClient(root)
	open, err := c.RegistrationOpen(ctx)
	require.NoError(t, err)
	require.True(t, open, "v2 registration is not open on mainnet")
	opts, err := bind.NewKeyedTransactorWithChainID(key, big.NewInt(int64(ens.ChainIDMainnet)))
	require.NoError(t, err)
	me := opts.From
	wait := c.DefaultWait()

	var rnd [6]byte
	_, err = rand.Read(rnd[:])
	require.NoError(t, err)
	label := "go-ens-" + hex.EncodeToString(rnd[:])
	name := label + ".eth"
	duration := 28 * 24 * time.Hour

	// Pre-flight: price, balances, fees.
	price, err := c.ETHRegistrar().RegisterPrice(ctx, label, duration, common.Address{})
	require.NoError(t, err)
	priceText, err := c.FormatPrice(ctx, price)
	require.NoError(t, err)
	usdcBal, err := c.Token(price.Token).BalanceOf(ctx, me)
	require.NoError(t, err)
	backend := livetest.MainnetRPC(t)
	ethBal, err := backend.BalanceAt(ctx, me, nil)
	require.NoError(t, err)
	head, err := backend.HeaderByNumber(ctx, nil)
	require.NoError(t, err)
	tip, err := backend.SuggestGasTipCap(ctx)
	require.NoError(t, err)
	feeCap := new(big.Int).Add(new(big.Int).Mul(head.BaseFee, big.NewInt(2)), tip) // what bind uses
	expected := new(big.Int).Mul(new(big.Int).Add(head.BaseFee, tip), big.NewInt(mainnetWriteGasBudget))
	worst := new(big.Int).Mul(feeCap, big.NewInt(mainnetWriteGasBudget))
	t.Logf("wallet %s: %s wei ETH, %s USDC base units", me.Hex(), ethBal, usdcBal)
	t.Logf("register %s for %s: %s", name, duration, priceText)
	t.Logf("fees: base %s wei, tip %s wei; gas budget %d -> expected %s wei, worst case %s wei",
		head.BaseFee, tip, mainnetWriteGasBudget, expected, worst)
	require.GreaterOrEqual(t, usdcBal.Cmp(price.Total()), 0, "wallet cannot pay the registration")
	require.GreaterOrEqual(t, ethBal.Cmp(worst), 0, "wallet cannot cover the gas budget at the current fee cap")
	if os.Getenv("GO_ENS_TEST_MAINNET_DRYRUN") != "" {
		t.Skip("dry run: pre-flight passed, nothing sent")
	}

	// Resolver with an initial address record.
	salt, err := v2.RandomSalt()
	require.NoError(t, err)
	resolverAddr, err := c.Factory().PredictProxyAddress(ctx, me, salt)
	require.NoError(t, err)
	pr := c.PermissionedResolver(resolverAddr)
	setAddr, err := pr.BuildSetAddress(name, ens.CoinTypeETH, me.Bytes())
	require.NoError(t, err)
	tx, _, err := c.DeployPermissionedResolver(ctx, opts, v2.DeployResolverParams{Salt: salt, InitCalls: []ens.Call{setAddr}})
	require.NoError(t, err)
	_, err = wait(ctx, tx)
	require.NoError(t, err)
	t.Logf("resolver %s deployed in %s", resolverAddr.Hex(), tx.Hash().Hex())

	// Approve USDC, commit, wait, register.
	tx, err = c.EnsureAllowance(ctx, opts, price.Token, c.Config().V2.ETHRegistrar, price.Total())
	require.NoError(t, err)
	if tx != nil {
		_, err = wait(ctx, tx)
		require.NoError(t, err)
	}
	secret, err := v2.NewSecret()
	require.NoError(t, err)
	params := v2.RegistrationParams{Commitment: v2.Commitment{Label: label, Owner: me, Secret: secret, Resolver: resolverAddr, Duration: duration}}
	tx, h, err := c.ETHRegistrar().Commit(opts, params.Commitment)
	require.NoError(t, err)
	_, err = wait(ctx, tx)
	require.NoError(t, err)
	require.NoError(t, c.ETHRegistrar().WaitForCommitment(ctx, h))
	tx, err = c.ETHRegistrar().Register(ctx, opts, params)
	require.NoError(t, err)
	res, err := c.ETHRegistrar().WaitRegistered(ctx, tx)
	require.NoError(t, err)
	require.Equal(t, label, res.Label)
	t.Logf("registered %s in %s", name, tx.Hash().Hex())

	eventually(t, func() bool {
		addr, err := root.ResolveAddress(ctx, name)
		return err == nil && addr == me
	}, "address resolves through the canonical Universal Resolver")
	ms, err := root.MigrationStatus(ctx, name)
	require.NoError(t, err)
	require.Equal(t, ens.MigrationStateNativeV2, ms.State)

	// Primary name through the v1 reverse registrar (the EOA path).
	rr, err := v1.NewClient(root).ReverseRegistrar()
	require.NoError(t, err)
	tx, err = rr.SetName(opts, name)
	require.NoError(t, err)
	_, err = wait(ctx, tx)
	require.NoError(t, err)
	eventually(t, func() bool {
		primary, err := root.ReverseResolve(ctx, me)
		return err == nil && primary == name
	}, "primary name via v1 registrar")

	// Primary name through the v2 adapters, stored in the PermissionedResolver.
	claimOK, _, err := c.ReverseAdapters().IsEnabled(ctx)
	require.NoError(t, err)
	if claimOK {
		txs, err := c.SetPrimaryNameWithPermissionedResolver(ctx, opts, me, resolverAddr, name, wait)
		require.NoError(t, err)
		require.Len(t, txs, 2)
		eventually(t, func() bool {
			primary, err := root.ReverseResolve(ctx, me)
			return err == nil && primary == name
		}, "primary name via adapters")
	} else {
		t.Log("reverse adapters not enabled on mainnet; skipped the adapter path")
	}

	// Scoped resolver roles: a delegate may set one text key only.
	delegate := common.HexToAddress("0x000000000000000000000000000000000000d00d")
	scope := v2.SetterScope{Kind: v2.SetterText, Key: "com.example"}
	tx, err = pr.GrantSetterRoles(opts, scope, delegate)
	require.NoError(t, err)
	_, err = wait(ctx, tx)
	require.NoError(t, err)
	eventually(t, func() bool {
		has, err := pr.HasRoles(ctx, scope.Resource(), v2.NewRoles(scope.Role()), delegate)
		return err == nil && has
	}, "delegate holds the scoped role")
	hasRoot, err := pr.HasRootRoles(ctx, v2.NewRoles(scope.Role()), delegate)
	require.NoError(t, err)
	require.False(t, hasRoot)
	tx, err = pr.RevokeScopedRoles(opts, scope, delegate)
	require.NoError(t, err)
	_, err = wait(ctx, tx)
	require.NoError(t, err)

	// Records.
	tx, err = pr.SetRecords(opts, name, v2.RecordSet{Texts: map[string]string{"description": "go-ens mainnet test"}})
	require.NoError(t, err)
	_, err = wait(ctx, tx)
	require.NoError(t, err)
	eventually(t, func() bool {
		desc, err := root.Text(ctx, name, "description")
		return err == nil && desc == "go-ens mainnet test"
	}, "text record visible after SetRecords")

	// Subname on a fresh user registry (current UserRegistryImpl), then clean up.
	receipts, err := c.CreateSubname(ctx, opts, v2.SubnameParams{Name: "sub." + name, Owner: me, Resolver: resolverAddr}, wait)
	require.NoError(t, err)
	require.NotEmpty(t, receipts)
	n, err := c.Name(ctx, "sub."+name)
	require.NoError(t, err)
	tx, err = n.Unregister(opts)
	require.NoError(t, err)
	_, err = wait(ctx, tx)
	require.NoError(t, err)

	ethAfter, err := backend.BalanceAt(ctx, me, nil)
	require.NoError(t, err)
	usdcAfter, err := c.Token(price.Token).BalanceOf(ctx, me)
	require.NoError(t, err)
	t.Logf("done: %s; spent %s wei ETH and %s USDC base units", name,
		new(big.Int).Sub(ethBal, ethAfter), new(big.Int).Sub(usdcBal, usdcAfter))
}

// TestMainnetNameLifecycle continues on a name TestMainnetWritePath
// registered (GO_ENS_TEST_MAINNET_LABEL, owned by the key): one-day renewal
// through ETHRegistrar, a role grant on the .eth registry (which regenerates
// the token id there), the strict safe-transfer rule refusing while another
// account holds a role, record linking, and finally a transfer away. It
// also renews a reserved v1 name (GO_ENS_TEST_MAINNET_V1_LABEL) by one day
// through ETHRenewerV1. The name is given away at the end, so each label
// can be used once.
func TestMainnetNameLifecycle(t *testing.T) {
	keyHex := os.Getenv(livetest.MainnetKeyEnv)
	label := os.Getenv("GO_ENS_TEST_MAINNET_LABEL")
	v1Label := os.Getenv("GO_ENS_TEST_MAINNET_V1_LABEL")
	if keyHex == "" || label == "" || v1Label == "" {
		t.Skipf("%s, GO_ENS_TEST_MAINNET_LABEL and GO_ENS_TEST_MAINNET_V1_LABEL must be set", livetest.MainnetKeyEnv)
	}
	key, err := crypto.HexToECDSA(keyHex)
	require.NoError(t, err)
	root := livetest.Mainnet(t)
	ctx := context.Background()
	c := v2.NewClient(root)
	opts, err := bind.NewKeyedTransactorWithChainID(key, big.NewInt(int64(ens.ChainIDMainnet)))
	require.NoError(t, err)
	me := opts.From
	wait := c.DefaultWait()
	reg := c.ETHRegistry()
	name := label + ".eth"
	owner, err := reg.Owner(ctx, label)
	require.NoError(t, err)
	require.Equal(t, me, owner, "the key must own %s", name)

	// Renew one day through ETHRegistrar.
	before, err := reg.Expiry(ctx, label)
	require.NoError(t, err)
	renewer, st, err := c.ChooseRenewer(ctx, label)
	require.NoError(t, err)
	require.Equal(t, v2.StatusRegistered, st.Status)
	require.Equal(t, c.Config().V2.ETHRegistrar, renewer.Address())
	amount, err := renewer.RenewPrice(ctx, label, 24*time.Hour, common.Address{})
	require.NoError(t, err)
	tx, err := c.EnsureAllowance(ctx, opts, common.Address{}, renewer.Address(), amount)
	require.NoError(t, err)
	if tx != nil {
		_, err = wait(ctx, tx)
		require.NoError(t, err)
	}
	tx, err = c.Renew(ctx, opts, v2.RenewData{Label: label, Duration: 24 * time.Hour}, common.Address{})
	require.NoError(t, err)
	_, err = wait(ctx, tx)
	require.NoError(t, err)
	eventually(t, func() bool {
		after, err := reg.Expiry(ctx, label)
		return err == nil && after.Equal(before.Add(24*time.Hour))
	}, "expiry extended by one day")
	t.Logf("renewed %s by one day for %s USDC base units", name, amount)

	// Grant a role to a delegate: the .eth registry regenerates the token id
	// on any role change, and its strict rule then refuses a safe transfer.
	delegate := common.HexToAddress("0x000000000000000000000000000000000000d00d")
	idBefore, err := reg.TokenID(ctx, label)
	require.NoError(t, err)
	tx, err = reg.GrantRoles(opts, label, v2.NewRoles(v2.RoleSetResolver), delegate)
	require.NoError(t, err)
	receipt, err := wait(ctx, tx)
	require.NoError(t, err)
	regen := reg.ParseTokenRegenerated(receipt)
	t.Logf("grant: %d TokenRegenerated events", len(regen))
	eventually(t, func() bool {
		id, err := reg.TokenID(ctx, label)
		return err == nil && id.Cmp(idBefore) != 0
	}, "token id regenerated after the grant")
	var chk *v2.TransferCheck
	eventually(t, func() bool {
		var err error
		chk, err = reg.CheckTransfer(ctx, label)
		return err == nil && !chk.OnlyAssigneeStrict
	}, "the delegate's role is visible to the transfer check")
	t.Logf("check with a delegate: onlyAssignee=%v strict=%v safeOK=%v", chk.OnlyAssignee, chk.OnlyAssigneeStrict, chk.SafeTransferOK)
	require.False(t, chk.OnlyAssigneeStrict)
	nonce, err := livetest.MainnetRPC(t).PendingNonceAt(ctx, me)
	require.NoError(t, err)
	_, err = reg.Transfer(ctx, opts, label, delegate, nil)
	require.Error(t, err, "the .eth registry must refuse a safe transfer while another account holds a role")
	var unsafe *v2.TransferUnsafeError
	require.ErrorAs(t, err, &unsafe, "refusal should decode to TransferUnsafeError, got %v", err)
	nonceAfter, err := livetest.MainnetRPC(t).PendingNonceAt(ctx, me)
	require.NoError(t, err)
	require.Equal(t, nonce, nonceAfter, "a refused transfer must not send a transaction")
	tx, err = reg.RevokeRoles(opts, label, v2.NewRoles(v2.RoleSetResolver), delegate)
	require.NoError(t, err)
	_, err = wait(ctx, tx)
	require.NoError(t, err)

	// Record linking on the name's PermissionedResolver: link to record 0
	// clears the records, setting the address restores it.
	n, err := c.Name(ctx, name)
	require.NoError(t, err)
	pr, err := n.PermissionedResolver(ctx)
	require.NoError(t, err)
	tx, err = pr.LinkToRecord(opts, name, nil)
	require.NoError(t, err)
	_, err = wait(ctx, tx)
	require.NoError(t, err)
	eventually(t, func() bool {
		_, err := root.ResolveAddress(ctx, name)
		return errors.Is(err, ens.ErrNoAddress)
	}, "address cleared by linking to record 0")
	tx, err = pr.SetAddr(opts, name, me)
	require.NoError(t, err)
	_, err = wait(ctx, tx)
	require.NoError(t, err)
	eventually(t, func() bool {
		addr, err := root.ResolveAddress(ctx, name)
		return err == nil && addr == me
	}, "address set again")

	// Now a safe transfer goes through.
	eventually(t, func() bool {
		chk, err := reg.CheckTransfer(ctx, label)
		return err == nil && chk.OnlyAssigneeStrict
	}, "sole assignee again after the revoke")
	var rnd [20]byte
	_, err = rand.Read(rnd[:])
	require.NoError(t, err)
	recipient := common.BytesToAddress(rnd[:])
	tx, err = reg.Transfer(ctx, opts, label, recipient, nil)
	require.NoError(t, err)
	_, err = wait(ctx, tx)
	require.NoError(t, err)
	eventually(t, func() bool {
		o, err := reg.Owner(ctx, label)
		return err == nil && o == recipient
	}, "owner is the recipient")
	t.Logf("transferred %s to %s", name, recipient.Hex())

	// Renew a reserved v1 name by one day through ETHRenewerV1.
	v1r, v1st, err := c.ChooseRenewer(ctx, v1Label)
	require.NoError(t, err)
	require.Equal(t, v2.StatusReserved, v1st.Status)
	require.Equal(t, c.Config().V2.ETHRenewerV1, v1r.Address())
	br, err := v1.NewClient(root).BaseRegistrar()
	require.NoError(t, err)
	v1Before, err := br.Expiry(v1Label + ".eth")
	require.NoError(t, err)
	amount, err = v1r.RenewPrice(ctx, v1Label, 24*time.Hour, common.Address{})
	require.NoError(t, err)
	tx, err = c.EnsureAllowance(ctx, opts, common.Address{}, v1r.Address(), amount)
	require.NoError(t, err)
	if tx != nil {
		_, err = wait(ctx, tx)
		require.NoError(t, err)
	}
	tx, err = c.Renew(ctx, opts, v2.RenewData{Label: v1Label, Duration: 24 * time.Hour}, common.Address{})
	require.NoError(t, err)
	_, err = wait(ctx, tx)
	require.NoError(t, err)
	eventually(t, func() bool {
		after, err := c.ETHRegistry().State(ctx, v1Label)
		return err == nil && after.Status == v2.StatusReserved && after.Expiry.Equal(v1st.Expiry.Add(24*time.Hour))
	}, "v2 reservation extended by one day")
	eventually(t, func() bool {
		v1After, err := br.Expiry(v1Label + ".eth")
		return err == nil && new(big.Int).Sub(v1After, v1Before).Int64() == int64((24*time.Hour)/time.Second)
	}, "v1 registrar expiry extended by one day")
	t.Logf("renewed %s.eth by one day through ETHRenewerV1 for %s USDC base units", v1Label, amount)
}
