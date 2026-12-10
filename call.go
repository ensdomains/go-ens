// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math/big"
	"slices"

	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ensdomains/go-ens/v5/registrar"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// abiEmpty is the ABI handed to bound contracts that only send raw calldata.
var abiEmpty abi.ABI

// Call is an unsigned contract call, which is what every write in this
// module returns. It can be sent with Client.Send, simulated with
// Client.Simulate, or handed to a multisig, batcher or offline signer.
type Call = chain.Call

// NewCall builds a Call whose reverts decode to the Universal Resolver's
// typed errors.
func NewCall(to common.Address, data []byte, value *big.Int) Call {
	return chain.NewCall(to, data, value, DecodeRevert)
}

// Gas margin added to an estimate. A node that lags the chain can estimate
// against state from before a just-mined write, and each storage slot it saw
// as unchanged costs about 20,000 more. A percentage alone does not cover
// that (revoking a just-granted resolver role needs 1.7 times its stale
// estimate), so the margin has a fixed part. Unused gas is not charged.
const (
	gasMarginPercent = 25
	gasMarginFixed   = 50_000
)

// withGasMargin returns estimate plus the gas margin.
func withGasMargin(estimate uint64) uint64 {
	return estimate + estimate*gasMarginPercent/100 + gasMarginFixed
}

// Signer is an account and the function that signs its transactions.
type Signer struct {
	Address common.Address
	Sign    bind.SignerFn
}

// NewKeySigner returns a Signer for a private key on the given chain; a
// client reports its chain with ChainID.
func NewKeySigner(chainID uint64, key *ecdsa.PrivateKey) Signer {
	signer := types.LatestSignerForChainID(new(big.Int).SetUint64(chainID))
	address := crypto.PubkeyToAddress(key.PublicKey)
	return Signer{
		Address: address,
		Sign: func(from common.Address, tx *types.Transaction) (*types.Transaction, error) {
			if from != address {
				return nil, bind.ErrNotAuthorized
			}
			return types.SignTx(tx, signer, key)
		},
	}
}

// SendOption overrides what Send otherwise asks the backend for.
type SendOption func(*bind.TransactOpts)

// WithNonce sends with the given nonce instead of the account's pending one.
func WithNonce(nonce uint64) SendOption {
	return func(o *bind.TransactOpts) { o.Nonce = new(big.Int).SetUint64(nonce) }
}

// WithGasLimit sends with an exact gas limit and skips the gas estimate.
func WithGasLimit(gas uint64) SendOption {
	return func(o *bind.TransactOpts) { o.GasLimit = gas }
}

// WithGasFees sets the EIP-1559 fee cap and priority fee per gas.
func WithGasFees(feeCap, tip *big.Int) SendOption {
	return func(o *bind.TransactOpts) { o.GasFeeCap, o.GasTipCap = feeCap, tip }
}

// WithGasPrice sends a legacy transaction at the given gas price.
func WithGasPrice(price *big.Int) SendOption {
	return func(o *bind.TransactOpts) { o.GasPrice = price }
}

// Send signs and submits the call. A revert at gas estimation is returned as
// a typed error and nothing is sent. Unless WithGasLimit is given, the
// estimate is raised by 25% plus 50,000 gas. With WithReadYourWrites, an
// estimate that reverts is retried before the revert is reported.
func (c *Client) Send(ctx context.Context, s Signer, call Call, opts ...SendOption) (*types.Transaction, error) {
	if call.To == (common.Address{}) {
		return nil, ErrNotConfigured
	}
	o := &bind.TransactOpts{From: s.Address, Signer: s.Sign, Context: ctx, Value: call.Value}
	for _, opt := range opts {
		opt(o)
	}
	if o.GasLimit == 0 {
		var estimate uint64
		err := c.conn.Lag.Retry(ctx, func() error {
			var err error
			estimate, err = c.conn.Backend.EstimateGas(ctx, call.CallMsg(s.Address))
			return err
		}, revert.IsRevert)
		if err != nil {
			return nil, call.Decode(fmt.Errorf("estimate gas: %w", err))
		}
		o.GasLimit = withGasMargin(estimate)
	}
	contract := bind.NewBoundContract(call.To, abiEmpty, c.conn.Backend, c.conn.Backend, c.conn.Backend)
	tx, err := contract.RawTransact(o, call.Data)
	if err != nil {
		return nil, call.Decode(err)
	}
	return tx, nil
}

// StepKind names what one transaction of a Plan does.
type StepKind = chain.StepKind

// Step kinds.
const (
	StepApprove        = chain.StepApprove
	StepRenew          = chain.StepRenew
	StepDeployRegistry = chain.StepDeployRegistry
	StepSetSubregistry = chain.StepSetSubregistry
	StepSetParent      = chain.StepSetParent
	StepRegister       = chain.StepRegister
	StepSetResolver    = chain.StepSetResolver
	StepClaimReverse   = chain.StepClaimReverse
	StepSetName        = chain.StepSetName
	StepTransfer       = chain.StepTransfer
	StepSetManager     = chain.StepSetManager
)

// Step is one transaction of a Plan.
type Step = chain.Step

// Plan is an ordered list of transactions that together make one change. A
// plan holds only what still has to be sent: an empty plan means the chain
// already has the change.
type Plan = chain.Plan

// Execute sends the steps of a plan in order, waiting for each to be mined
// before sending the next. It returns the receipts of the steps that were
// mined; an error names the step that failed.
//
// The options apply to every step: WithGasFees and WithGasPrice set what
// each pays, WithNonce gives the nonce of the first step and each later
// step takes the next, and WithGasLimit is the limit of each step.
func (c *Client) Execute(ctx context.Context, s Signer, plan Plan, opts ...SendOption) ([]*types.Receipt, error) {
	var given bind.TransactOpts
	for _, opt := range opts {
		opt(&given)
	}
	receipts := make([]*types.Receipt, 0, len(plan.Steps))
	for i, step := range plan.Steps {
		stepOpts := opts
		if given.Nonce != nil {
			stepOpts = append(slices.Clone(opts), WithNonce(given.Nonce.Uint64()+uint64(i)))
		}
		tx, err := c.Send(ctx, s, step.Call, stepOpts...)
		if err != nil {
			return receipts, fmt.Errorf("%s: %w", step.Kind, err)
		}
		receipt, err := WaitMinedOK(ctx, c.conn.Backend, tx)
		if err != nil {
			return receipts, fmt.Errorf("%s: %w", step.Kind, err)
		}
		receipts = append(receipts, receipt)
	}
	return receipts, nil
}

// RetryStale runs fn under the client's WithReadYourWrites tolerance: while
// fn returns an error that stale reports as one a lagging node can cause, it
// is run again. Without the option fn runs once.
func (c *Client) RetryStale(ctx context.Context, fn func() error, stale func(error) bool) error {
	return c.conn.Lag.Retry(ctx, fn, stale)
}

// Simulate executes the call with eth_call from the given sender, at the
// client's block, and returns the raw result, decoding reverts into typed
// errors.
func (c *Client) Simulate(ctx context.Context, from common.Address, call Call) ([]byte, error) {
	if call.To == (common.Address{}) {
		return nil, ErrNotConfigured
	}
	out, err := c.conn.Backend.CallContract(ctx, call.CallMsg(from), c.conn.Block)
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
	if receipt.BlockNumber == nil || receipt.BlockNumber.Sign() <= 0 {
		return errors.New("ens: receipt has no block number")
	}
	block := new(big.Int).Sub(receipt.BlockNumber, big.NewInt(1))
	_, err = c.conn.Backend.CallContract(ctx, ethereum.CallMsg{From: from, To: tx.To(), Data: tx.Data(), Value: tx.Value(), Gas: tx.Gas()}, block)
	return err
}

// ExplainFailedTx is ReplayFailedTx with the revert decoded into a typed
// error.
func (c *Client) ExplainFailedTx(ctx context.Context, tx *types.Transaction, receipt *types.Receipt) error {
	err := DecodeRevert(c.ReplayFailedTx(ctx, tx, receipt))
	if err == nil || tx == nil {
		return err
	}
	if to := tx.To(); to != nil && (*to == c.conn.Config.V2.ETHRegistrar || *to == c.conn.Config.V2.ETHRenewerV1) {
		// These pay in ERC-20, whose failures are Error(string) reverts.
		return registrar.DecodeRevert(err)
	}
	return err
}

// WaitMinedOK waits for tx to be mined and returns an error if it failed.
func WaitMinedOK(ctx context.Context, backend Backend, tx *types.Transaction) (*types.Receipt, error) {
	receipt, err := bind.WaitMined(ctx, backend, tx)
	if err != nil {
		return nil, err
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return receipt, fmt.Errorf("ens: transaction %s failed", tx.Hash().Hex())
	}
	return receipt, nil
}
