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

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// writableResolverBackend answers findResolver with resolver and every
// supportsInterface probe with probe.
func writableResolverBackend(cfg *ens.ChainConfig, resolver common.Address, probe func(id []byte) ([]byte, error)) func(ethereum.CallMsg) ([]byte, error) {
	findResolver := string(crypto.Keccak256([]byte("findResolver(bytes)"))[:4])
	supports := string(crypto.Keccak256([]byte("supportsInterface(bytes4)"))[:4])
	return func(msg ethereum.CallMsg) ([]byte, error) {
		switch {
		case *msg.To == cfg.V2.UniversalResolver && string(msg.Data[:4]) == findResolver:
			var out []byte
			out = append(out, common.LeftPadBytes(resolver.Bytes(), 32)...)
			out = append(out, make([]byte, 32)...) // node
			out = append(out, common32(big.NewInt(0))...)
			return out, nil
		case *msg.To == resolver && string(msg.Data[:4]) == supports:
			return probe(msg.Data[4:8])
		}
		return nil, errors.New("unexpected call")
	}
}

// TestWritableResolverProbeFailure checks that a failed ERC-165 probe is an
// error rather than "unsupported", which would report a resolver of unknown
// family as writable.
func TestWritableResolverProbeFailure(t *testing.T) {
	cfg := ens.MainnetConfig()
	resolver := common.HexToAddress("0x00000000000000000000000000000000000000cc")
	backend := &fakeBackend{}
	c, err := ens.NewClient(context.Background(), backend, ens.WithChainID(ens.ChainIDMainnet))
	require.NoError(t, err)

	backend.answer = writableResolverBackend(&cfg, resolver, func([]byte) ([]byte, error) {
		return nil, errors.New("429 Too Many Requests")
	})
	_, err = c.WritableResolver(context.Background(), "example.eth")
	require.ErrorContains(t, err, "429")

	// Fail only the PermissionedResolver probe, after the composite one.
	backend.answer = writableResolverBackend(&cfg, resolver, func(id []byte) ([]byte, error) {
		if string(id) == string(ens.InterfaceIDPermissionedResolver[:]) {
			return nil, errors.New("connection reset")
		}
		return common32(big.NewInt(0)), nil
	})
	_, err = c.WritableResolver(context.Background(), "example.eth")
	require.ErrorContains(t, err, "connection reset")

	// Reverting probes still mean "unsupported".
	backend.answer = writableResolverBackend(&cfg, resolver, func([]byte) ([]byte, error) {
		return nil, errors.New("execution reverted")
	})
	info, err := c.WritableResolver(context.Background(), "example.eth")
	require.NoError(t, err)
	require.False(t, info.Composite)
	require.Equal(t, ens.ResolverFamilyUnknown, info.Family)

	// So does an empty answer (no ERC-165), and a supported probe classifies.
	backend.answer = writableResolverBackend(&cfg, resolver, func(id []byte) ([]byte, error) {
		if string(id) == string(ens.InterfaceIDPermissionedResolver[:]) {
			return common32(big.NewInt(1)), nil
		}
		return nil, nil
	})
	info, err = c.WritableResolver(context.Background(), "example.eth")
	require.NoError(t, err)
	require.Equal(t, ens.ResolverFamilyPermissioned, info.Family)
	require.True(t, info.Writable)
}
