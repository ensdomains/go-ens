// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"bytes"
	"compress/zlib"
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/internal/revert/reverttest"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ensdomains/go-ens/v5/registrar"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ensdomains/go-ens/v5/resolver"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

func TestErrorMessages(t *testing.T) {
	err := ens.DecodeRevert(revertOf(t, "Panic(uint256)", big.NewInt(0x99)))
	require.EqualError(t, err, "ens: panic 0x99 (unknown)")

	namer := common.HexToAddress("0x00000000000000000000000000000000000000Aa")
	require.EqualError(t, &resolver.UnauthorizedNamerError{Namer: namer},
		"ens: "+namer.Hex()+" is not authorised to name this account")
}

// A registry or resolver error nested in a Universal Resolver revert decodes
// to its typed error, not to an unknown selector.
func TestNestedRevertsDecodeEveryTable(t *testing.T) {
	inner, err := reverttest.Encode("LabelAlreadyRegistered(string)", "taken")
	require.NoError(t, err)

	reg := &ens.RegistryRevertError{Data: inner}
	require.ErrorIs(t, reg, registry.ErrLabelAlreadyRegistered)
	require.Contains(t, reg.Error(), "already registered")
	require.ErrorIs(t, &ens.ResolverRevertError{Data: inner}, registry.ErrLabelAlreadyRegistered)
}

func TestInflateJSONRefusesOversize(t *testing.T) {
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	_, err := w.Write(make([]byte, 1<<20+1))
	require.NoError(t, err)
	require.NoError(t, w.Close())
	_, err = ens.InflateJSONForTest(buf.Bytes())
	require.Error(t, err)
}

func offlineClient(t *testing.T) *ens.Client {
	t.Helper()
	c, err := ens.NewClient(context.Background(), &fakeBackend{}, ens.WithChainID(ens.ChainIDMainnet))
	require.NoError(t, err)
	return c
}

func TestParseRenewedWithoutEvent(t *testing.T) {
	_, err := offlineClient(t).Registrars().RenewerV1().ParseRenewed(&types.Receipt{})
	require.Error(t, err)
	require.NotErrorIs(t, err, registrar.ErrNameNotRenewable)
}

func TestSetRecordsIsDeterministic(t *testing.T) {
	pr := offlineClient(t).Resolvers().PermissionedResolver(common.HexToAddress("0x01"))
	recs := resolver.RecordSet{
		Texts: map[string]string{"a": "1", "b": "2", "c": "3", "d": "4", "e": "5", "f": "6"},
		Coins: map[uint64][]byte{0: {1}, 2: {2}, 3: {3}, 501: {4}},
	}
	first, err := pr.SetRecords("example.eth", recs)
	require.NoError(t, err)
	for range 20 {
		again, err := pr.SetRecords("example.eth", recs)
		require.NoError(t, err)
		require.Equal(t, first.Data, again.Data)
	}

	addr := common.HexToAddress("0x02")
	_, err = pr.SetRecords("example.eth", resolver.RecordSet{ETHAddress: &addr, Coins: map[uint64][]byte{names.CoinTypeETH: addr.Bytes()}})
	require.Error(t, err)
}

func TestPrimaryNameIsStoredNormalised(t *testing.T) {
	res := offlineClient(t).Resolvers()
	account, pr := common.HexToAddress("0x03"), common.HexToAddress("0x04")
	mixed, err := res.PlanPrimaryName(account, pr, "Alice.eth")
	require.NoError(t, err)
	lower, err := res.PlanPrimaryName(account, pr, "alice.eth")
	require.NoError(t, err)
	require.Len(t, mixed.Steps, 2)
	require.Equal(t, lower.Steps[1].Call.Data, mixed.Steps[1].Call.Data)

	a, err := res.ReverseAdapters().SetDefaultName(account, "Alice.eth")
	require.NoError(t, err)
	b, err := res.ReverseAdapters().SetDefaultName(account, "alice.eth")
	require.NoError(t, err)
	require.Equal(t, b.Data, a.Data)
}

// A name where a label belongs is refused, not hashed as a label.
func TestLabelArgumentsRefuseNames(t *testing.T) {
	c := offlineClient(t)
	_, err := (registrar.Commitment{Label: "vitalik.eth", Owner: common.HexToAddress("0x05"), Duration: time.Hour}).Hash()
	require.ErrorIs(t, err, names.ErrNotLabel)
	_, err = c.Registries().ETHRegistry().SetResolver("vitalik.eth", common.Address{})
	require.ErrorIs(t, err, names.ErrNotLabel)
}

func TestEmptySetterScopeIsRefused(t *testing.T) {
	pr := offlineClient(t).Resolvers().PermissionedResolver(common.HexToAddress("0x01"))
	_, err := pr.GrantSetterRoles(resolver.SetterScope{}, common.HexToAddress("0x06"))
	require.Error(t, err)
	_, err = pr.RevokeScopedRoles(resolver.SetterScope{}, common.HexToAddress("0x06"))
	require.Error(t, err)
}

func TestExplainFailedTxWithoutTransaction(t *testing.T) {
	require.Error(t, offlineClient(t).ExplainFailedTx(context.Background(), nil, &types.Receipt{}))
}

func TestPublicResolverV2SetABIContentType(t *testing.T) {
	pr := offlineClient(t).Resolvers().PublicResolverV2()
	_, err := pr.SetABI("example.eth", 3, []byte("{}"))
	require.ErrorIs(t, err, resolver.ErrInvalidContentType)
	_, err = pr.SetABI("example.eth", resolver.ABIContentTypeJSON, []byte("{}"))
	require.NoError(t, err)
}

func TestDeployResolverRefusesInitCallValue(t *testing.T) {
	_, _, err := offlineClient(t).Resolvers().DeployPermissionedResolver(context.Background(), common.HexToAddress("0x06"),
		resolver.DeployResolverParams{Salt: big.NewInt(1), InitCalls: []ens.Call{{Data: []byte{1}, Value: big.NewInt(1)}}})
	require.ErrorContains(t, err, "carries value")
}

// The BaseRegistrar keeps a lapsed name's expiry, and the NameWrapper its
// last owner, for ever. A name the v2 registry never saw, past the v1 grace
// period, is available and has no owner.
func TestUnseededNamePastV1GraceIsAvailable(t *testing.T) {
	cfg := ens.MainnetConfig()
	exOwner := common.HexToAddress("0x00000000000000000000000000000000000000c1")
	sel := func(sig string) string { return string(crypto.Keccak256([]byte(sig))[:4]) }
	word := func(a common.Address) []byte { return common.LeftPadBytes(a.Bytes(), 32) }
	day := int64(24 * 3600)

	for name, lapsedDays := range map[string]int64{"in grace": 30, "past grace": 200} {
		t.Run(name, func(t *testing.T) {
			v1Expiry := time.Now().Unix() - lapsedDays*day
			backend := &fakeBackend{}
			backend.answer = func(msg ethereum.CallMsg) ([]byte, error) {
				s := string(msg.Data[:4])
				switch {
				case *msg.To == cfg.V2.ETHRegistry && s == sel("getState(uint256)"):
					return make([]byte, 5*32), nil
				case *msg.To == cfg.V2.ETHRegistrar && s == sel("GRACE_PERIOD()"):
					return common32(big.NewInt(28 * day)), nil
				case *msg.To == cfg.V1.BaseRegistrar && s == sel("GRACE_PERIOD()"):
					return common32(big.NewInt(90 * day)), nil
				case *msg.To == cfg.V1.BaseRegistrar && s == sel("nameExpires(uint256)"):
					return common32(big.NewInt(v1Expiry)), nil
				case *msg.To == cfg.V1.BaseRegistrar && s == sel("ownerOf(uint256)"):
					return nil, errors.New("execution reverted")
				case *msg.To == cfg.V1.Registry && s == sel("owner(bytes32)"):
					return word(cfg.V1.NameWrapper), nil
				case *msg.To == cfg.V1.NameWrapper && s == sel("getData(uint256)"):
					return append(append(word(exOwner), make([]byte, 32)...), common32(big.NewInt(v1Expiry+90*day))...), nil
				}
				return nil, errors.New("unexpected call")
			}
			c, err := ens.NewClient(context.Background(), backend, ens.WithChainID(ens.ChainIDMainnet))
			require.NoError(t, err)

			st, err := c.MigrationStatus(context.Background(), "example.eth")
			require.NoError(t, err)
			owner, err := c.Owner(context.Background(), "example.eth")
			require.NoError(t, err)
			n, err := c.Name(context.Background(), "example.eth")
			require.NoError(t, err)
			if lapsedDays > 90 {
				require.Equal(t, ens.MigrationStateAvailable, st.State)
				require.Zero(t, st.Owner)
				require.Zero(t, owner)
				require.Equal(t, ens.StateAvailable, n.State())
				return
			}
			require.Equal(t, ens.MigrationStateUnknown, st.State)
			require.Equal(t, ens.StateGrace, n.State())
		})
	}
}

// The v1 registry keeps a subname's record for ever. It counts only while
// v1 still serves the name: not once the parent has a v2 registry, and not
// under a .eth name that v2 holds.
func TestSubnameV1FallbackOnlyWhereV1Serves(t *testing.T) {
	cfg := ens.MainnetConfig()
	stale := common.HexToAddress("0x00000000000000000000000000000000000000d1")
	v2Owner := common.HexToAddress("0x00000000000000000000000000000000000000d2")
	parentRegistry := common.HexToAddress("0x00000000000000000000000000000000000000d3")
	sel := func(sig string) string { return string(crypto.Keccak256([]byte(sig))[:4]) }
	word := func(a common.Address) []byte { return common.LeftPadBytes(a.Bytes(), 32) }
	parentNode, err := names.NameHash("example.eth")
	require.NoError(t, err)
	registered := func() []byte {
		out := common32(big.NewInt(2)) // REGISTERED
		out = append(out, common32(big.NewInt(time.Now().Add(365*24*time.Hour).Unix()))...)
		out = append(out, word(v2Owner)...)
		out = append(out, common32(big.NewInt(7))...)
		return append(out, common32(big.NewInt(7))...)
	}
	owner := func(t *testing.T, answer func(ethereum.CallMsg) ([]byte, error)) common.Address {
		t.Helper()
		c, err := ens.NewClient(context.Background(), &fakeBackend{answer: answer}, ens.WithChainID(ens.ChainIDMainnet))
		require.NoError(t, err)
		got, err := c.Owner(context.Background(), "sub.example.eth")
		require.NoError(t, err)
		return got
	}

	t.Run("parent has a v2 registry", func(t *testing.T) {
		got := owner(t, func(msg ethereum.CallMsg) ([]byte, error) {
			switch {
			case *msg.To == cfg.V2.UniversalHelper:
				return word(parentRegistry), nil
			case *msg.To == parentRegistry && string(msg.Data[:4]) == sel("getState(uint256)"):
				return make([]byte, 5*32), nil // not registered there
			}
			return nil, errors.New("unexpected call") // v1 is not asked
		})
		require.Zero(t, got)
	})

	t.Run("under a name v2 holds", func(t *testing.T) {
		got := owner(t, func(msg ethereum.CallMsg) ([]byte, error) {
			s := string(msg.Data[:4])
			switch {
			case *msg.To == cfg.V2.UniversalHelper:
				return make([]byte, 32), nil // example.eth has no subregistry
			case *msg.To == cfg.V2.ETHRegistrar && s == sel("GRACE_PERIOD()"):
				return common32(big.NewInt(28 * 24 * 3600)), nil
			case *msg.To == cfg.V2.ETHRegistry && s == sel("getState(uint256)"):
				return registered(), nil
			case *msg.To == cfg.V2.ETHRegistry && len(msg.Data) == 4+32:
				return word(v2Owner), nil // getOwner
			case *msg.To == cfg.V2.ETHRegistry:
				return make([]byte, 32), nil // hasRoles
			}
			return nil, errors.New("unexpected call") // v1 is not asked
		})
		require.Zero(t, got)
	})

	t.Run("under an unmigrated name", func(t *testing.T) {
		reserved := reservedNameBackend(&cfg, func() ([]byte, error) { return word(stale), nil }, stale)
		got := owner(t, func(msg ethereum.CallMsg) ([]byte, error) {
			if *msg.To == cfg.V2.UniversalHelper {
				return make([]byte, 32), nil
			}
			return reserved(msg)
		})
		require.Equal(t, stale, got)
	})

	// The wrapper reports no owner for an expired subname its parent gave
	// up control of.
	t.Run("expired emancipated wrapped subname", func(t *testing.T) {
		reserved := reservedNameBackend(&cfg, func() ([]byte, error) { return word(cfg.V1.NameWrapper), nil }, cfg.V1.NameWrapper)
		answer := func(msg ethereum.CallMsg) ([]byte, error) {
			switch {
			case *msg.To == cfg.V2.UniversalHelper:
				return make([]byte, 32), nil
			case *msg.To == cfg.V1.NameWrapper && string(msg.Data[:4]) == sel("getData(uint256)") &&
				!bytes.Equal(msg.Data[4:], parentNode[:]):
				return make([]byte, 3*32), nil
			}
			return reserved(msg)
		}
		require.Zero(t, owner(t, answer))
		c, err := ens.NewClient(context.Background(), &fakeBackend{answer: answer}, ens.WithChainID(ens.ChainIDMainnet))
		require.NoError(t, err)
		st, err := c.MigrationStatus(context.Background(), "example.eth")
		require.NoError(t, err)
		require.NotZero(t, st.Owner, "the parent is still held")
		n, err := c.Name(context.Background(), "sub.example.eth")
		require.NoError(t, err)
		require.Equal(t, ens.StateAvailable, n.State())
		require.False(t, n.Wrapped())
	})
}
