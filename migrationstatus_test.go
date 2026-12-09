// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens_test

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// reservedNameBackend answers the calls MigrationStatus makes for a v1
// name reserved on v2, with ownerOf and the v1 registry pluggable.
func reservedNameBackend(cfg *ens.ChainConfig, ownerOf func() ([]byte, error), registryOwner common.Address) func(ethereum.CallMsg) ([]byte, error) {
	sel := func(sig string) string { return string(crypto.Keccak256([]byte(sig))[:4]) }
	word := func(v *big.Int) []byte { return common32(v) }
	addrWord := func(a common.Address) []byte { return common.LeftPadBytes(a.Bytes(), 32) }
	expiry := big.NewInt(time.Now().Add(30 * 24 * time.Hour).Unix())
	return func(msg ethereum.CallMsg) ([]byte, error) {
		s := string(msg.Data[:4])
		switch {
		case *msg.To == cfg.V2.ETHRegistry && s == sel("getState(uint256)"):
			var out []byte
			out = append(out, word(big.NewInt(1))...) // RESERVED
			out = append(out, word(expiry)...)
			out = append(out, addrWord(common.Address{})...)
			out = append(out, word(big.NewInt(7))...)
			out = append(out, word(big.NewInt(7))...)
			return out, nil
		case *msg.To == cfg.V2.ETHRegistrar && s == sel("GRACE_PERIOD()"):
			return word(big.NewInt(28 * 24 * 3600)), nil
		case *msg.To == cfg.V1.BaseRegistrar && s == sel("nameExpires(uint256)"):
			return word(expiry), nil
		case *msg.To == cfg.V1.BaseRegistrar && s == sel("ownerOf(uint256)"):
			return ownerOf()
		case *msg.To == cfg.V1.Registry && s == sel("owner(bytes32)"):
			return addrWord(registryOwner), nil
		case *msg.To == cfg.V1.NameWrapper && s == sel("getData(uint256)"):
			var out []byte
			out = append(out, addrWord(common.HexToAddress("0x00000000000000000000000000000000000000aa"))...)
			out = append(out, word(big.NewInt(1))...) // CANNOT_UNWRAP
			out = append(out, word(expiry)...)
			return out, nil
		}
		return nil, errors.New("unexpected call")
	}
}

// TestMigrationStatusV1OwnerFailure checks that a transport failure on the
// v1 ownerOf read is an error, not "unowned".
func TestMigrationStatusV1OwnerFailure(t *testing.T) {
	cfg := ens.MainnetConfig()
	backend := &fakeBackend{}
	backend.answer = reservedNameBackend(&cfg, func() ([]byte, error) { return nil, errors.New("connection reset") }, common.Address{})
	c, err := ens.NewClient(context.Background(), backend, ens.WithChainID(ens.ChainIDMainnet))
	require.NoError(t, err)
	_, err = c.MigrationStatus(context.Background(), "example.eth")
	require.ErrorContains(t, err, "connection reset")
}

// TestMigrationStatusWrappedInV1Grace checks that a wrapped name whose v1
// registration expired (ownerOf reverts) is still reported as wrapped and
// locked, with the NameWrapper owner.
func TestMigrationStatusWrappedInV1Grace(t *testing.T) {
	cfg := ens.MainnetConfig()
	backend := &fakeBackend{}
	reverted := func() ([]byte, error) { return nil, errors.New("execution reverted") }
	backend.answer = reservedNameBackend(&cfg, reverted, cfg.V1.NameWrapper)
	c, err := ens.NewClient(context.Background(), backend, ens.WithChainID(ens.ChainIDMainnet))
	require.NoError(t, err)
	st, err := c.MigrationStatus(context.Background(), "example.eth")
	require.NoError(t, err)
	require.Equal(t, ens.MigrationStateV1Reserved, st.State)
	require.True(t, st.Wrapped)
	require.True(t, st.Locked)
	require.Equal(t, cfg.V1.NameWrapper, st.V1Owner)
	require.Equal(t, common.HexToAddress("0x00000000000000000000000000000000000000aa"), st.Owner)

	// Unwrapped and expired in v1: unowned, no error.
	backend.answer = reservedNameBackend(&cfg, reverted, common.HexToAddress("0x00000000000000000000000000000000000000bb"))
	st, err = c.MigrationStatus(context.Background(), "example.eth")
	require.NoError(t, err)
	require.False(t, st.Wrapped)
	require.Equal(t, common.Address{}, st.Owner)
}

// TestMigrationStatusUnknownRegistryStatus checks that a registry status
// outside AVAILABLE, RESERVED and REGISTERED is an error, not "available".
func TestMigrationStatusUnknownRegistryStatus(t *testing.T) {
	cfg := ens.MainnetConfig()
	backend := &fakeBackend{}
	getState := string(crypto.Keccak256([]byte("getState(uint256)"))[:4])
	backend.answer = func(msg ethereum.CallMsg) ([]byte, error) {
		switch {
		case *msg.To == cfg.V2.ETHRegistry && string(msg.Data[:4]) == getState:
			var out []byte
			out = append(out, common32(big.NewInt(3))...) // no such status
			out = append(out, common32(big.NewInt(time.Now().Add(-time.Hour).Unix()))...)
			out = append(out, make([]byte, 32)...)
			out = append(out, common32(big.NewInt(7))...)
			out = append(out, common32(big.NewInt(7))...)
			return out, nil
		case *msg.To == cfg.V2.ETHRegistrar:
			return common32(big.NewInt(28 * 24 * 3600)), nil
		}
		return nil, errors.New("unexpected call")
	}
	c, err := ens.NewClient(context.Background(), backend, ens.WithChainID(ens.ChainIDMainnet))
	require.NoError(t, err)
	_, err = c.MigrationStatus(context.Background(), "example.eth")
	require.ErrorContains(t, err, "unknown status 3")
}

// TestUnseededNameHeldByV1 checks that a .eth name the v2 registry never
// saw, but which the v1 registrar holds, is reported with its v1 owner and
// as unmigrated rather than available.
func TestUnseededNameHeldByV1(t *testing.T) {
	cfg := ens.MainnetConfig()
	registrant := common.HexToAddress("0x00000000000000000000000000000000000000c1")
	manager := common.HexToAddress("0x00000000000000000000000000000000000000c2")
	sel := func(sig string) string { return string(crypto.Keccak256([]byte(sig))[:4]) }
	word := func(a common.Address) []byte { return common.LeftPadBytes(a.Bytes(), 32) }
	v1Expiry := time.Now().Add(90 * 24 * time.Hour).Unix()
	backend := &fakeBackend{}
	backend.answer = func(msg ethereum.CallMsg) ([]byte, error) {
		s := string(msg.Data[:4])
		switch {
		case *msg.To == cfg.V2.ETHRegistry && s == sel("getState(uint256)"):
			return make([]byte, 5*32), nil // AVAILABLE, expiry 0: never seeded
		case *msg.To == cfg.V2.ETHRegistrar && s == sel("GRACE_PERIOD()"):
			return common32(big.NewInt(28 * 24 * 3600)), nil
		case *msg.To == cfg.V1.BaseRegistrar && s == sel("nameExpires(uint256)"):
			return common32(big.NewInt(v1Expiry)), nil
		case *msg.To == cfg.V1.BaseRegistrar && s == sel("ownerOf(uint256)"):
			return word(registrant), nil
		case *msg.To == cfg.V1.Registry && s == sel("owner(bytes32)"):
			return word(manager), nil
		}
		return nil, errors.New("unexpected call")
	}
	c, err := ens.NewClient(context.Background(), backend, ens.WithChainID(ens.ChainIDMainnet))
	require.NoError(t, err)

	st, err := c.MigrationStatus(context.Background(), "example.eth")
	require.NoError(t, err)
	require.Equal(t, ens.MigrationStateUnknown, st.State)
	require.Equal(t, registrant, st.V1Owner)
	require.Equal(t, registrant, st.Owner)

	// Owner reads who holds the name and nothing about its resolver: the
	// backend answers no resolver call.
	owner, err := c.Owner(context.Background(), "example.eth")
	require.NoError(t, err)
	require.Equal(t, registrant, owner)
}
