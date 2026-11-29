// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package v2

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	ens "github.com/ensdomains/go-ens/v5"
	"github.com/ensdomains/go-ens/v5/contracts/v2/erc20"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

var erc20Binding = erc20.NewERC20()

// ERC20 is a minimal token handle for registration payments.
type ERC20 struct {
	client *Client
	addr   common.Address
}

func newERC20(c *Client, addr common.Address) *ERC20 { return &ERC20{client: c, addr: addr} }

// Address returns the token contract address.
func (t *ERC20) Address() common.Address { return t.addr }

// Allowance returns how much spender may pull from owner.
func (t *ERC20) Allowance(ctx context.Context, owner, spender common.Address) (*big.Int, error) {
	return viewAs(ctx, t.client, t.addr, erc20Binding.PackAllowance(owner, spender), erc20Binding.UnpackAllowance)
}

// BalanceOf returns the balance of an account.
func (t *ERC20) BalanceOf(ctx context.Context, account common.Address) (*big.Int, error) {
	return viewAs(ctx, t.client, t.addr, erc20Binding.PackBalanceOf(account), erc20Binding.UnpackBalanceOf)
}

// Decimals returns the token's decimals.
func (t *ERC20) Decimals(ctx context.Context) (uint8, error) {
	return viewAs(ctx, t.client, t.addr, erc20Binding.PackDecimals(), erc20Binding.UnpackDecimals)
}

// Symbol returns the token's symbol.
func (t *ERC20) Symbol(ctx context.Context) (string, error) {
	return viewAs(ctx, t.client, t.addr, erc20Binding.PackSymbol(), erc20Binding.UnpackSymbol)
}

// BuildApprove packs approve(spender, amount).
func (t *ERC20) BuildApprove(spender common.Address, amount *big.Int) ens.Call {
	return t.client.call(t.addr, erc20Binding.PackApprove(spender, amount))
}

// Approve lets spender pull up to amount from the sender.
func (t *ERC20) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return t.client.send(opts, t.BuildApprove(spender, amount))
}

// Mint calls mint(to, amount), which only the Sepolia mock tokens expose.
func (t *ERC20) Mint(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return t.client.send(opts, t.client.call(t.addr, erc20Binding.PackMint(to, amount)))
}

// PaymentCheck is the outcome of a payment pre-flight.
type PaymentCheck struct {
	Token               common.Address
	Required            *big.Int
	Allowance           *big.Int
	Balance             *big.Int
	NeedsApproval       bool
	InsufficientBalance bool
}

// CheckPayment reads the allowance payer granted spender and payer's
// balance for a required amount.
func (c *Client) CheckPayment(ctx context.Context, token, payer, spender common.Address, required *big.Int) (*PaymentCheck, error) {
	token = c.paymentToken(token)
	t := c.Token(token)
	allowance, err := t.Allowance(ctx, payer, spender)
	if err != nil {
		return nil, err
	}
	balance, err := t.BalanceOf(ctx, payer)
	if err != nil {
		return nil, err
	}
	return &PaymentCheck{
		Token: token, Required: required, Allowance: allowance, Balance: balance,
		NeedsApproval:       allowance.Cmp(required) < 0,
		InsufficientBalance: balance.Cmp(required) < 0,
	}, nil
}

// Payment visibility. On a load-balanced RPC the node that answers a read or
// a gas estimate can be a block or two behind the one that mined an approve
// (or a token transfer), so a sufficient allowance or balance can read as too
// low for a few seconds.
var (
	paymentPollInterval = 2 * time.Second
	// paymentVisibilityRetries is how many extra attempts the payment
	// pre-flight and the send make before reporting a shortfall.
	paymentVisibilityRetries = 3
)

// isPaymentShortfall reports an allowance or balance that is too low.
func isPaymentShortfall(err error) bool {
	return errors.Is(err, ErrInsufficientAllowance) || errors.Is(err, ErrInsufficientBalance)
}

// isLagRetryable reports a gas-estimate revert that a lagging node can
// produce after the pre-flight passed: a payment shortfall, or (for
// register) a commitment that its older block time sees as too new.
func isLagRetryable(err error) bool {
	return isPaymentShortfall(err) || errors.Is(err, ens.ErrCommitmentTooNew)
}

// waitPaymentPoll waits one payment poll interval or until ctx is done.
func waitPaymentPoll(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(paymentPollInterval):
		return nil
	}
}

// checkPayment is CheckPayment as a pre-flight that returns typed errors. A
// shortfall is re-read paymentVisibilityRetries times, paymentPollInterval
// apart, before it is reported, so an approve mined just before the call is
// not refused because of RPC lag. A genuine shortfall therefore takes a few
// seconds to report; bound ctx to fail sooner.
func (c *Client) checkPayment(ctx context.Context, token, payer, spender common.Address, required *big.Int) error {
	if payer == (common.Address{}) {
		return nil // no sender to check against (for example building offline)
	}
	for attempt := 0; ; attempt++ {
		err := c.checkPaymentOnce(ctx, token, payer, spender, required)
		if !isPaymentShortfall(err) || attempt >= paymentVisibilityRetries {
			return err
		}
		if err := waitPaymentPoll(ctx); err != nil {
			return err
		}
	}
}

// sendPaid sends a call that pulls token from the sender. When the gas
// estimate fails with the token's allowance or balance error, or with
// CommitmentTooNew, although the pre-flight passed, the estimating node is
// lagging; nothing was sent (the estimate precedes signing), so the send is
// retried. Decoded token errors do not name the token, so it is filled in.
func (c *Client) sendPaid(ctx context.Context, token common.Address, send func() (*types.Transaction, error)) (*types.Transaction, error) {
	for attempt := 0; ; attempt++ {
		tx, err := send()
		if err == nil {
			return tx, nil
		}
		if !isLagRetryable(err) || attempt >= paymentVisibilityRetries {
			return nil, withPaymentToken(err, token)
		}
		if err := waitPaymentPoll(ctx); err != nil {
			return nil, err
		}
	}
}

// withPaymentToken sets the token on a decoded allowance or balance error
// that does not carry one.
func withPaymentToken(err error, token common.Address) error {
	var allowance *InsufficientAllowanceError
	if errors.As(err, &allowance) && allowance.Token == (common.Address{}) {
		allowance.Token = token
	}
	var balance *InsufficientBalanceError
	if errors.As(err, &balance) && balance.Token == (common.Address{}) {
		balance.Token = token
	}
	return err
}

func (c *Client) checkPaymentOnce(ctx context.Context, token, payer, spender common.Address, required *big.Int) error {
	chk, err := c.CheckPayment(ctx, token, payer, spender, required)
	if err != nil {
		return err
	}
	if chk.InsufficientBalance {
		return &InsufficientBalanceError{Token: chk.Token, Required: required, Have: chk.Balance}
	}
	if chk.NeedsApproval {
		return &InsufficientAllowanceError{Token: chk.Token, Spender: spender, Required: required, Have: chk.Allowance}
	}
	return nil
}

// ApprovePayment approves spender (the ETHRegistrar or ETHRenewerV1) to
// pull amount of token from the sender.
func (c *Client) ApprovePayment(opts *bind.TransactOpts, token, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return c.Token(c.paymentToken(token)).Approve(opts, spender, amount)
}

// EnsureAllowance approves spender for amount unless the sender's allowance
// already covers it, in which case it returns a nil transaction.
func (c *Client) EnsureAllowance(ctx context.Context, opts *bind.TransactOpts, token, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	chk, err := c.CheckPayment(ctx, token, opts.From, spender, amount)
	if err != nil {
		return nil, err
	}
	if !chk.NeedsApproval {
		return nil, nil
	}
	return c.ApprovePayment(opts, token, spender, amount)
}

// paymentToken substitutes the chain default for the zero address.
func (c *Client) paymentToken(token common.Address) common.Address {
	if token == (common.Address{}) {
		return c.cfg.DefaultPaymentToken
	}
	return token
}

// FormatPrice renders a price as a decimal amount with the token symbol,
// using the configured decimals when known and reading them otherwise.
func (c *Client) FormatPrice(ctx context.Context, p Price) (string, error) {
	var symbol string
	var decimals uint8
	if pt, ok := c.cfg.PaymentTokenByAddress(p.Token); ok {
		symbol, decimals = pt.Symbol, pt.Decimals
	} else {
		t := c.Token(p.Token)
		var err error
		if decimals, err = t.Decimals(ctx); err != nil {
			return "", err
		}
		if symbol, err = t.Symbol(ctx); err != nil {
			return "", err
		}
	}
	return FormatAmount(p.Total(), decimals) + " " + symbol, nil
}

// FormatAmount renders a token amount as a decimal string.
func FormatAmount(amount *big.Int, decimals uint8) string {
	if amount == nil {
		return "0"
	}
	s := amount.String()
	if decimals == 0 {
		return s
	}
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for len(s) <= int(decimals) {
		s = "0" + s
	}
	cut := len(s) - int(decimals)
	frac := strings.TrimRight(s[cut:], "0")
	out := s[:cut]
	if frac != "" {
		out += "." + frac
	}
	if neg {
		out = "-" + out
	}
	return out
}

// String renders the quote for logs.
func (p Price) String() string {
	return fmt.Sprintf("base=%s premium=%s token=%s", p.Base, p.Premium, p.Token.Hex())
}
