// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

// Package registry is the ENS v2 registry surface: the hierarchical
// PermissionedRegistry contracts, their roles, token ids and subregistries,
// the UniversalHelper that walks them, and the VerifiableFactory that
// deploys user registries and resolvers.
//
// A Client comes from ens.Client.Registries. Writes return an unsigned
// chain call or a plan; ens.Client.Send and ens.Client.Execute send them.
package registry

import (
	"context"

	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ethereum/go-ethereum/common"
)

// Client binds the registries of a chain.
type Client struct {
	conn *chain.Conn
}

// NewClient returns a registry client over a connection.
func NewClient(conn *chain.Conn) *Client { return &Client{conn: conn} }

// RootRegistry returns the root registry.
func (c *Client) RootRegistry() *Registry { return c.Registry(c.conn.Config.V2.RootRegistry) }

// ETHRegistry returns the .eth registry.
func (c *Client) ETHRegistry() *Registry { return c.Registry(c.conn.Config.V2.ETHRegistry) }

// Registry binds any PermissionedRegistry (root, .eth, user or wrapper).
func (c *Client) Registry(addr common.Address) *Registry { return newRegistry(c, addr) }

// Factory returns the VerifiableFactory.
func (c *Client) Factory() *Factory { return newFactory(c, c.conn.Config.V2.VerifiableFactory) }

// FactoryAt binds a VerifiableFactory at an address, for example one of the
// chain configuration's LegacyVerifiableFactories.
func (c *Client) FactoryAt(addr common.Address) *Factory { return newFactory(c, addr) }

// Helper returns the UniversalHelper.
func (c *Client) Helper() *UniversalHelper { return newHelper(c, c.conn.Config.V2.UniversalHelper) }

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
