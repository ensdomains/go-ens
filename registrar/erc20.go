// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package registrar

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/erc20"
	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ethereum/go-ethereum/common"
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

// Approve packs approve(spender, amount).
func (t *ERC20) Approve(spender common.Address, amount *big.Int) chain.Call {
	return t.client.call(t.addr, erc20Binding.PackApprove(spender, amount))
}

// Mint calls mint(to, amount), which only the Sepolia mock tokens expose.
func (t *ERC20) Mint(to common.Address, amount *big.Int) chain.Call {
	return t.client.call(t.addr, erc20Binding.PackMint(to, amount))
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

// isPaymentShortfall reports an allowance or balance that is too low.
func isPaymentShortfall(err error) bool {
	return errors.Is(err, ErrInsufficientAllowance) || errors.Is(err, ErrInsufficientBalance)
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

// checkPayment returns *InsufficientBalanceError or
// *InsufficientAllowanceError when payer cannot pay required through spender.
func (c *Client) checkPayment(ctx context.Context, token, payer, spender common.Address, required *big.Int) error {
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

// ApprovePayment packs the approval that lets spender (the ETHRegistrar or
// ETHRenewerV1) pull amount of token from the sender.
func (c *Client) ApprovePayment(token, spender common.Address, amount *big.Int) chain.Call {
	return c.Token(c.paymentToken(token)).Approve(spender, amount)
}

// planPayment adds an approval of spender for amount to plan unless payer's
// allowance already covers it. It returns *InsufficientBalanceError when
// payer cannot pay amount.
func (c *Client) planPayment(ctx context.Context, plan *chain.Plan, token, payer, spender common.Address, amount *big.Int) error {
	err := c.conn.Lag.Retry(ctx, func() error { return c.checkPayment(ctx, token, payer, spender, amount) },
		func(err error) bool { return errors.Is(err, ErrInsufficientBalance) })
	if errors.Is(err, ErrInsufficientAllowance) {
		plan.Add(chain.StepApprove, c.ApprovePayment(token, spender, amount))
		return nil
	}
	return err
}

// PlanApproval returns the approval payer must send before spender can pull
// amount of token: one step, or none when the allowance already covers it.
// It returns *InsufficientBalanceError when payer cannot pay amount.
func (c *Client) PlanApproval(ctx context.Context, token, payer, spender common.Address, amount *big.Int) (chain.Plan, error) {
	var plan chain.Plan
	err := c.planPayment(ctx, &plan, token, payer, spender, amount)
	return plan, err
}

// paymentToken substitutes the chain default for the zero address.
func (c *Client) paymentToken(token common.Address) common.Address {
	if token == (common.Address{}) {
		return c.conn.Config.DefaultPaymentToken
	}
	return token
}

// FormatPrice renders a price as a decimal amount with the token symbol,
// using the configured decimals when known and reading them otherwise.
func (c *Client) FormatPrice(ctx context.Context, p Price) (string, error) {
	var symbol string
	var decimals uint8
	if pt, ok := c.conn.Config.PaymentTokenByAddress(p.Token); ok {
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
