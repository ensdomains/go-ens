// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package names_test

import (
	"testing"

	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

func TestEVMCoinType(t *testing.T) {
	require.Equal(t, uint64(60), names.EVMCoinType(1))
	require.Equal(t, uint64(0x8000000a), names.EVMCoinType(10))       // Optimism
	require.Equal(t, uint64(0x80002105), names.EVMCoinType(8453))     // Base
	require.Equal(t, uint64(0x80aa36a7), names.EVMCoinType(11155111)) // Sepolia

	require.True(t, names.IsEVMCoinType(60))
	require.True(t, names.IsEVMCoinType(names.CoinTypeDefault))
	require.True(t, names.IsEVMCoinType(0x8000000a))
	require.False(t, names.IsEVMCoinType(0))   // BTC
	require.False(t, names.IsEVMCoinType(501)) // SOL

	id, ok := names.ChainIDFromCoinType(60)
	require.True(t, ok)
	require.Equal(t, uint64(1), id)
	id, ok = names.ChainIDFromCoinType(0x8000000a)
	require.True(t, ok)
	require.Equal(t, uint64(10), id)
	_, ok = names.ChainIDFromCoinType(names.CoinTypeDefault)
	require.False(t, ok)
	_, ok = names.ChainIDFromCoinType(0)
	require.False(t, ok)
}

func TestReverseName(t *testing.T) {
	addr := common.HexToAddress("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")
	const hex = "d8da6bf26964af9d7eed9e03e53415d37aa96045"
	require.Equal(t, hex+".addr.reverse", names.ReverseName(addr.Bytes(), names.CoinTypeETH))
	require.Equal(t, hex+".default.reverse", names.ReverseName(addr.Bytes(), names.CoinTypeDefault))
	require.Equal(t, hex+".8000000a.reverse", names.ReverseName(addr.Bytes(), names.EVMCoinType(10)))
	require.Equal(t, hex+".0.reverse", names.ReverseName(addr.Bytes(), 0))

	// The reverse name must namehash cleanly so it can be resolved.
	_, err := names.NameHash(names.ReverseName(addr.Bytes(), names.EVMCoinType(10)))
	require.NoError(t, err)
}

func TestDNSDecode(t *testing.T) {
	enc, err := names.DNSEncode("foo.example.eth")
	require.NoError(t, err)
	dec, err := names.DNSDecode(enc)
	require.NoError(t, err)
	require.Equal(t, "foo.example.eth", dec)

	dec, err = names.DNSDecode([]byte{0})
	require.NoError(t, err)
	require.Equal(t, "", dec)

	_, err = names.DNSDecode([]byte{3, 'e', 't'})
	require.Error(t, err)
	_, err = names.DNSDecode([]byte{3, 'e', 't', 'h'})
	require.Error(t, err)
}
