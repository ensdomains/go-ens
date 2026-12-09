// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import (
	"context"
	"fmt"

	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ethereum/go-ethereum/common"
)

// ReverseResult is the outcome of a reverse lookup.
type ReverseResult struct {
	// Name is the primary name.
	Name string
	// Resolver is the resolver that answered the forward check. After the
	// v2 cutover it may be a read-only mirror; do not write to it.
	Resolver common.Address
	// ReverseResolver is the resolver of the reverse node.
	ReverseResolver common.Address
}

// Reverse looks up the primary name of an address for a coin type through
// the Universal Resolver, which verifies that the name resolves forward to
// the same address and otherwise returns *ReverseAddressMismatchError. It
// returns ErrNotSet when the address has no primary name. Use
// names.EVMCoinType to derive the coin type of an EVM chain.
func (c *Client) Reverse(ctx context.Context, address []byte, coinType uint64) (*ReverseResult, error) {
	name, resolver, reverseResolver, err := c.reverse(ctx, address, coinType)
	if err != nil {
		return nil, err
	}
	if name == "" {
		return nil, fmt.Errorf("%w: primary name of 0x%x", ErrNotSet, address)
	}
	return &ReverseResult{Name: name, Resolver: resolver, ReverseResolver: reverseResolver}, nil
}

// PrimaryName returns the primary name of an Ethereum address. It returns
// ErrNotSet when the address has none.
func (c *Client) PrimaryName(ctx context.Context, address common.Address) (string, error) {
	return c.PrimaryNameFor(ctx, address.Bytes(), names.CoinTypeETH)
}

// PrimaryNameFor returns the primary name of an address for a coin type. It
// returns ErrNotSet when the address has none.
func (c *Client) PrimaryNameFor(ctx context.Context, address []byte, coinType uint64) (string, error) {
	res, err := c.Reverse(ctx, address, coinType)
	if err != nil {
		return "", err
	}
	return res.Name, nil
}
