// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

// Package registrar is the .eth registration surface of ENS v2: the
// ERC-20 priced ETHRegistrar, the ETHRenewerV1 that renews names still held
// by the v1 registrar, the rent price oracle and the payment tokens.
//
// A Client comes from ens.Client.Registrars. Writes return an unsigned
// chain call or a plan; ens.Client.Send and ens.Client.Execute send them.
package registrar

import (
	"context"

	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ethereum/go-ethereum/common"
)

// Client binds the registrar contracts of a chain.
type Client struct {
	conn       *chain.Conn
	registries *registry.Client
}

// NewClient returns a registrar client over a connection.
func NewClient(conn *chain.Conn) *Client {
	return &Client{conn: conn, registries: registry.NewClient(conn)}
}

// ETHRegistrar returns the .eth registrar.
func (c *Client) ETHRegistrar() *Registrar { return newRegistrar(c, c.conn.Config.V2.ETHRegistrar) }

// RenewerV1 returns the renewer for unmigrated v1 names.
func (c *Client) RenewerV1() *RenewerV1 { return newRenewerV1(c, c.conn.Config.V2.ETHRenewerV1) }

// Oracle returns the rent price oracle the registrar currently uses, read
// from ETHRegistrar.rentPriceOracle().
func (c *Client) Oracle(ctx context.Context) (*Oracle, error) {
	addr, err := c.ETHRegistrar().OracleAddress(ctx)
	if err != nil {
		return nil, err
	}
	return newOracle(c, addr), nil
}

// OracleAt binds a rent price oracle at an address.
func (c *Client) OracleAt(addr common.Address) *Oracle { return newOracle(c, addr) }

// Token binds an ERC-20.
func (c *Client) Token(addr common.Address) *ERC20 { return newERC20(c, addr) }

// RegistrationOpen reports whether the ETHRegistrar holds the registrar
// role on the .eth registry, that is whether v2 registration has been
// enabled by the ENS DAO (migration phase 6).
func (c *Client) RegistrationOpen(ctx context.Context) (bool, error) {
	return c.registries.ETHRegistry().HasRootRoles(ctx, registry.NewRoles(registry.RoleRegistrar), c.conn.Config.V2.ETHRegistrar)
}

// paidCall is call for a transaction that pulls an ERC-20 from the sender.
// The token's own allowance and balance errors do not name the token, so the
// decoded error is given it.
func (c *Client) paidCall(to common.Address, data []byte, token common.Address) chain.Call {
	return chain.NewCall(to, data, nil, func(err error) error { return withPaymentToken(DecodeRevert(err), token) })
}

// view runs an eth_call and decodes a revert into a typed error.
func (c *Client) view(ctx context.Context, to common.Address, data []byte) ([]byte, error) {
	out, err := c.conn.Call(ctx, to, data)
	if err != nil {
		return nil, DecodeRevert(err)
	}
	return out, nil
}

// viewAs runs a view call and decodes its result with unpack, typically a
// binding's Unpack method.
func viewAs[T any](ctx context.Context, c *Client, to common.Address, data []byte, unpack func([]byte) (T, error)) (T, error) {
	return chain.View(ctx, c.conn, to, data, unpack, DecodeRevert)
}

// call builds a Call that decodes reverts into this package's typed errors.
func (c *Client) call(to common.Address, data []byte) chain.Call {
	return chain.NewCall(to, data, nil, DecodeRevert)
}
