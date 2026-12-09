// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// abiEmpty is the ABI handed to bound contracts that only send raw calldata.
var abiEmpty abi.ABI

// Call is an unsigned contract call: the output of every Build* function in
// the v1 and v2 packages. It can be sent with Client.Send, simulated with
// Client.Simulate, or handed to a multisig, batcher or offline signer.
type Call = chain.Call

// NewCall builds a Call whose reverts decode to the Universal Resolver's
// typed errors.
func NewCall(to common.Address, data []byte, value *big.Int) Call {
	return chain.NewCall(to, data, value, DecodeRevert)
}

// Gas margin added to an estimate. On a load-balanced RPC the node that
// estimates can lag the chain, and a write estimated against state from
// before a just-mined write can need more gas than estimated: each storage
// slot the stale estimate saw as unchanged costs about 20,000 more. A
// percentage alone does not cover that (revoking a just-granted resolver
// role needs 1.7 times its stale estimate), so the margin has a fixed part.
// Unused gas is not charged.
const (
	gasMarginPercent = 25
	gasMarginFixed   = 50_000
)

// withGasMargin returns estimate plus the gas margin.
func withGasMargin(estimate uint64) uint64 {
	return estimate + estimate*gasMarginPercent/100 + gasMarginFixed
}

// Send signs and submits the call. Gas estimation reverts surface as typed
// errors. opts.Value, if set, overrides call.Value. When opts.GasLimit is
// zero the estimate is raised by 25% plus 50,000 gas so that an estimate
// from a lagging RPC node does not leave the transaction short of gas; set
// opts.GasLimit to send with an exact limit.
func (c *Client) Send(opts *bind.TransactOpts, call Call) (*types.Transaction, error) {
	if opts == nil {
		return nil, errors.New("ens: nil transact opts")
	}
	o := *opts
	if o.Value == nil {
		o.Value = call.Value
	}
	if o.GasLimit == 0 {
		ctx := o.Context
		if ctx == nil {
			ctx = context.Background()
		}
		msg := call.CallMsg(o.From)
		msg.Value = o.Value
		estimate, err := c.backend.EstimateGas(ctx, msg)
		if err != nil {
			return nil, call.Decode(fmt.Errorf("estimate gas: %w", err))
		}
		o.GasLimit = withGasMargin(estimate)
	}
	contract := bind.NewBoundContract(call.To, abiEmpty, c.backend, c.backend, c.backend)
	tx, err := contract.RawTransact(&o, call.Data)
	if err != nil {
		return nil, call.Decode(err)
	}
	return tx, nil
}

// Simulate executes the call with eth_call from the given sender and
// returns the raw result, decoding reverts into typed errors.
func (c *Client) Simulate(ctx context.Context, from common.Address, call Call) ([]byte, error) {
	out, err := c.backend.CallContract(ctx, call.CallMsg(from), nil)
	if err != nil {
		return nil, call.Decode(err)
	}
	return out, nil
}

// ReplayFailedTx re-executes a mined, failed transaction as an eth_call at
// the block before it was mined and returns the backend's error, or nil if
// the replay succeeds.
func (c *Client) ReplayFailedTx(ctx context.Context, tx *types.Transaction, receipt *types.Receipt) error {
	if receipt == nil || tx == nil {
		return errors.New("ens: nil transaction or receipt")
	}
	if receipt.Status == types.ReceiptStatusSuccessful {
		return nil
	}
	from, err := types.Sender(types.LatestSignerForChainID(tx.ChainId()), tx)
	if err != nil {
		return fmt.Errorf("recover sender: %w", err)
	}
	block := new(big.Int).Sub(receipt.BlockNumber, big.NewInt(1))
	_, err = c.backend.CallContract(ctx, ethereum.CallMsg{From: from, To: tx.To(), Data: tx.Data(), Value: tx.Value(), Gas: tx.Gas()}, block)
	return err
}

// ExplainFailedTx is ReplayFailedTx with the revert decoded into a typed
// error. The v2 package has its own, which also knows the v2 contracts'
// errors.
func (c *Client) ExplainFailedTx(ctx context.Context, tx *types.Transaction, receipt *types.Receipt) error {
	return DecodeRevert(c.ReplayFailedTx(ctx, tx, receipt))
}

// WaitMinedOK waits for tx to be mined and returns an error if it failed.
func WaitMinedOK(ctx context.Context, backend Backend, tx *types.Transaction) (*types.Receipt, error) {
	receipt, err := bind.WaitMined(ctx, backend, tx)
	if err != nil {
		return nil, err
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return receipt, fmt.Errorf("transaction %s failed", tx.Hash().Hex())
	}
	return receipt, nil
}
