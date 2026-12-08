// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package util_test

import (
	"math/big"
	"testing"

	"github.com/ensdomains/go-ens/v5/util"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// TestKeySignerSignsEveryTxType checks legacy and EIP-1559 transactions; the
// latter is what bind builds on any chain with a base fee.
func TestKeySignerSignsEveryTxType(t *testing.T) {
	key, err := crypto.GenerateKey()
	require.NoError(t, err)
	from := crypto.PubkeyToAddress(key.PublicKey)
	chainID := big.NewInt(1)
	sign := util.KeySigner(chainID, key)
	to := common.HexToAddress("0x1")

	for name, inner := range map[string]types.TxData{
		"legacy":  &types.LegacyTx{To: &to, Gas: 21000, GasPrice: big.NewInt(1)},
		"eip1559": &types.DynamicFeeTx{ChainID: chainID, To: &to, Gas: 21000, GasFeeCap: big.NewInt(1), GasTipCap: big.NewInt(1)},
	} {
		signed, err := sign(from, types.NewTx(inner))
		require.NoError(t, err, name)
		sender, err := types.Sender(types.LatestSignerForChainID(chainID), signed)
		require.NoError(t, err, name)
		require.Equal(t, from, sender, name)
	}

	_, err = sign(to, types.NewTx(&types.LegacyTx{To: &to}))
	require.Error(t, err, "signing for another account")
}
