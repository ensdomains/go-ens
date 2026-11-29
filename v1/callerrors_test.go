// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package v1

import (
	"bytes"
	"compress/zlib"
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ensdomains/go-ens/v5/contracts/v1/baseregistrar"
	"github.com/ensdomains/go-ens/v5/contracts/v1/resolver"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

// stubBackend answers every eth_call with answer.
type stubBackend struct {
	bind.ContractBackend
	answer func() ([]byte, error)
}

func (s *stubBackend) CallContract(context.Context, ethereum.CallMsg, *big.Int) ([]byte, error) {
	return s.answer()
}

func (s *stubBackend) CodeAt(context.Context, common.Address, *big.Int) ([]byte, error) {
	return []byte{1}, nil
}

var stubAddr = common.HexToAddress("0x00000000000000000000000000000000000000dd")

// TestPriorAuctionContractSeparatesRevertsFromFailures checks that only a
// revert of previousRegistrar() means "no prior registrar".
func TestPriorAuctionContractSeparatesRevertsFromFailures(t *testing.T) {
	backend := &stubBackend{}
	contract, err := baseregistrar.NewContract(stubAddr, backend)
	require.NoError(t, err)
	r := &BaseRegistrar{backend: backend, domain: "eth", Contract: contract, ContractAddr: stubAddr}

	backend.answer = func() ([]byte, error) { return nil, errors.New("execution reverted") }
	prior, err := r.PriorAuctionContract()
	require.NoError(t, err)
	require.Nil(t, prior)

	backend.answer = func() ([]byte, error) { return nil, errors.New("connection reset") }
	_, err = r.PriorAuctionContract()
	require.ErrorContains(t, err, "connection reset")
}

func packABIRecord(t *testing.T, contentType int64, data []byte) []byte {
	t.Helper()
	uintT, err := abi.NewType("uint256", "", nil)
	require.NoError(t, err)
	bytesT, err := abi.NewType("bytes", "", nil)
	require.NoError(t, err)
	out, err := abi.Arguments{{Type: uintT}, {Type: bytesT}}.Pack(big.NewInt(contentType), data)
	require.NoError(t, err)
	return out
}

func zlibBytes(t *testing.T, data []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	_, err := w.Write(data)
	require.NoError(t, err)
	require.NoError(t, w.Close())
	return b.Bytes()
}

// TestResolverABIErrors checks that Resolver.ABI returns RPC failures and
// oversized compressed records as errors, and still reads a revert as "no
// ABI".
func TestResolverABIErrors(t *testing.T) {
	backend := &stubBackend{}
	contract, err := resolver.NewContract(stubAddr, backend)
	require.NoError(t, err)
	r := &Resolver{Contract: contract, ContractAddr: stubAddr, domain: "example.eth"}

	backend.answer = func() ([]byte, error) { return nil, errors.New("connection reset") }
	_, err = r.ABI("example.eth")
	require.ErrorContains(t, err, "connection reset")

	backend.answer = func() ([]byte, error) { return nil, errors.New("execution reverted") }
	got, err := r.ABI("example.eth")
	require.NoError(t, err)
	require.Empty(t, got)

	backend.answer = func() ([]byte, error) { return packABIRecord(t, 1, []byte(`[{"type":"function"}]`)), nil }
	got, err = r.ABI("example.eth")
	require.NoError(t, err)
	require.Equal(t, `[{"type":"function"}]`, got)

	backend.answer = func() ([]byte, error) { return packABIRecord(t, 2, zlibBytes(t, []byte(`[]`))), nil }
	got, err = r.ABI("example.eth")
	require.NoError(t, err)
	require.Equal(t, `[]`, got)

	bomb := zlibBytes(t, make([]byte, maxABIDecompressedLength+1))
	backend.answer = func() ([]byte, error) { return packABIRecord(t, 2, bomb), nil }
	_, err = r.ABI("example.eth")
	require.ErrorContains(t, err, "exceeds")
}
