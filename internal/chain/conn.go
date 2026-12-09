// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package chain

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

// Conn is what every contract handle needs to reach a chain: the backend,
// the chain's contract addresses, the block reads are pinned to and the
// tolerance for a lagging node.
type Conn struct {
	Backend Backend
	Config  Config
	// Block pins every read to one block; nil reads the latest.
	Block *big.Int
	Lag   Lag
}

// Call runs an eth_call at the connection's block and returns the backend's
// result and error unchanged. A zero address is ErrNotConfigured.
func (c *Conn) Call(ctx context.Context, to common.Address, data []byte) ([]byte, error) {
	if to == (common.Address{}) {
		return nil, ErrNotConfigured
	}
	return c.Backend.CallContract(ctx, ethereum.CallMsg{To: &to, Data: data}, c.Block)
}

// View runs an eth_call and decodes its result with unpack, typically a
// binding's Unpack method. decode translates a revert into a typed error.
func View[T any](ctx context.Context, c *Conn, to common.Address, data []byte, unpack func([]byte) (T, error), decode func(error) error) (T, error) {
	out, err := c.Call(ctx, to, data)
	if err != nil {
		var zero T
		return zero, decode(err)
	}
	return unpack(out)
}

// ChainTime returns the timestamp of the connection's block: the chain's
// own clock, which is what contracts compare expiries and commitment ages
// with.
func (c *Conn) ChainTime(ctx context.Context) (time.Time, error) {
	header, err := c.Backend.HeaderByNumber(ctx, c.Block)
	if err != nil {
		return time.Time{}, fmt.Errorf("ens: read block header: %w", err)
	}
	return time.Unix(int64(header.Time), 0).UTC(), nil
}

// HasCode reports whether a contract exists at an address.
func (c *Conn) HasCode(ctx context.Context, addr common.Address) (bool, error) {
	code, err := c.Backend.CodeAt(ctx, addr, c.Block)
	if err != nil {
		return false, err
	}
	return len(code) > 0, nil
}
