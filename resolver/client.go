// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

// Package resolver is the writable resolver surface of ENS v2: the
// PermissionedResolver a name owner deploys, the shared PublicResolverV2
// that serves wrapped, locked v1 names, and the reverse-registrar adapters.
// Record reads go through ens.Client, which resolves any name through the
// Universal Resolver.
//
// A Client comes from ens.Client.Resolvers. Writes return an unsigned chain
// call; ens.Client.Send sends them.
package resolver

import (
	"context"
	"errors"
	"fmt"

	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ensdomains/go-ens/v5/registry"
	"github.com/ethereum/go-ethereum/common"
)

// Client binds the resolver contracts of a chain.
type Client struct {
	conn       *chain.Conn
	registries *registry.Client
}

// NewClient returns a resolver client over a connection.
func NewClient(conn *chain.Conn) *Client {
	return &Client{conn: conn, registries: registry.NewClient(conn)}
}

// PermissionedResolver binds a PermissionedResolver proxy.
func (c *Client) PermissionedResolver(addr common.Address) *PermissionedResolver {
	return newPermissionedResolver(c, addr)
}

// PublicResolverV2 returns the shared PublicResolverV2.
func (c *Client) PublicResolverV2() *PublicResolverV2 {
	return newPublicResolverV2(c, c.conn.Config.V2.PublicResolverV2)
}

// PublicResolverAt binds a resolver that speaks the node-keyed public
// resolver interface, which the v1 PublicResolver shares with
// PublicResolverV2.
func (c *Client) PublicResolverAt(addr common.Address) *PublicResolverV2 {
	return newPublicResolverV2(c, addr)
}

// ReverseAdapters returns the reverse-registrar adapters.
func (c *Client) ReverseAdapters() *ReverseAdapters { return newReverseAdapters(c) }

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

// multicallData returns the calldata of calls for a resolver's multicall,
// refusing a call that targets another contract or carries value.
func multicallData(resolver common.Address, calls []chain.Call) ([][]byte, error) {
	datas := make([][]byte, 0, len(calls))
	for _, c := range calls {
		if c.To != resolver {
			return nil, fmt.Errorf("ens: multicall item targets %s, not resolver %s", c.To.Hex(), resolver.Hex())
		}
		if c.Value != nil && c.Value.Sign() != 0 {
			return nil, errors.New("ens: multicall item carries value")
		}
		datas = append(datas, c.Data)
	}
	return datas, nil
}
