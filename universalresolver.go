// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ensdomains/go-ens/v5/ccipread"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/universalresolver"
	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

var urBinding = universalresolver.NewUniversalResolverV2()

// CCIPOptions returns the ERC-3668 options the client reads with: its HTTP
// client, redirect cap and pinned block.
func (c *Client) CCIPOptions() *ccipread.Options {
	if c.http == nil && c.maxHops == 0 && c.conn.Block == nil {
		return nil
	}
	return &ccipread.Options{HTTPClient: c.http, MaxRedirects: c.maxHops, BlockNumber: c.conn.Block}
}

// call runs a CCIP-Read aware eth_call against the resolver and translates
// its custom errors.
func (c *Client) call(ctx context.Context, input []byte) ([]byte, error) {
	out, err := ccipread.Call(ctx, c.conn.Backend, c.conn.Config.V2.UniversalResolver, input, c.CCIPOptions())
	if err != nil {
		return nil, translateURRevert(err)
	}
	return out, nil
}

// view runs a plain eth_call (no CCIP-Read) for view functions.
func (c *Client) view(ctx context.Context, input []byte) ([]byte, error) {
	out, err := c.conn.Backend.CallContract(ctx, ethereum.CallMsg{To: &c.conn.Config.V2.UniversalResolver, Data: input}, c.conn.Block)
	if err != nil {
		return nil, translateURRevert(err)
	}
	return out, nil
}

// Resolve performs resolve(name, callData), DNS-encoding and normalising the
// name first and transparently following any OffchainLookup reverts. The
// returned bytes are the ABI-encoded return value of the downstream resolver
// call (for addr(bytes32) they decode as address); resolver is the contract
// the Universal Resolver called, which after the v2 cutover may be a
// read-only mirror such as ENSV1Resolver rather than a writable resolver.
func (c *Client) Resolve(ctx context.Context, name string, callData []byte) ([]byte, common.Address, error) {
	dnsName, err := names.DNSEncode(name)
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("dns-encode %q: %w", name, err)
	}
	return c.ResolveDNS(ctx, dnsName, callData)
}

// ResolveDNS is Resolve for a name that is already DNS-encoded.
func (c *Client) ResolveDNS(ctx context.Context, dnsName, callData []byte) ([]byte, common.Address, error) {
	var input []byte
	var err error
	if len(c.gateways) > 0 {
		input, err = urBinding.TryPackResolveWithGateways(dnsName, callData, c.gateways)
	} else {
		input, err = urBinding.TryPackResolve(dnsName, callData)
	}
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("pack resolve: %w", err)
	}
	out, err := c.call(ctx, input)
	if err != nil {
		return nil, common.Address{}, err
	}
	res, err := urBinding.UnpackResolve(out)
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("unpack resolve: %w", err)
	}
	return res.Arg0, res.Arg1, nil
}

// Reverse performs reverse(lookupAddress, coinType) and returns the primary
// name, the resolver that answered the forward check and the reverse
// resolver. An address with no primary name yields an empty string and no
// error. CCIP-Read is followed transparently.
func (c *Client) reverse(ctx context.Context, address []byte, coinType uint64) (string, common.Address, common.Address, error) {
	ct := new(big.Int).SetUint64(coinType)
	var input []byte
	var err error
	if len(c.gateways) > 0 {
		input, err = urBinding.TryPackReverseWithGateways(address, ct, c.gateways)
	} else {
		input, err = urBinding.TryPackReverse(address, ct)
	}
	if err != nil {
		return "", common.Address{}, common.Address{}, fmt.Errorf("pack reverse: %w", err)
	}
	out, err := c.call(ctx, input)
	if err != nil {
		return "", common.Address{}, common.Address{}, err
	}
	res, err := urBinding.UnpackReverse(out)
	if err != nil {
		return "", common.Address{}, common.Address{}, fmt.Errorf("unpack reverse: %w", err)
	}
	return res.Arg0, res.Arg1, res.Arg2, nil
}

// FindResolver performs findResolver(name): the resolver the Universal
// Resolver would use for the name, the node it matched and the byte offset
// into the DNS-encoded name at which the match was made (non-zero means a
// parent's resolver, that is a wildcard). The resolver is zero when none is
// set anywhere up the chain.
func (c *Client) findResolver(ctx context.Context, name string) (common.Address, [32]byte, uint64, error) {
	dnsName, err := names.DNSEncode(name)
	if err != nil {
		return common.Address{}, [32]byte{}, 0, fmt.Errorf("dns-encode %q: %w", name, err)
	}
	out, err := c.view(ctx, urBinding.PackFindResolver(dnsName))
	if err != nil {
		return common.Address{}, [32]byte{}, 0, err
	}
	res, err := urBinding.UnpackFindResolver(out)
	if err != nil {
		return common.Address{}, [32]byte{}, 0, fmt.Errorf("unpack findResolver: %w", err)
	}
	return res.Resolver, res.Node, res.Offset.Uint64(), nil
}

// IsENSv2 reports whether the configured Universal Resolver is
// UniversalResolverV2. The legacy v1 implementation has no isENSv2() and
// reverts, which is false; any other failure is an error.
func (c *Client) IsENSv2(ctx context.Context) (bool, error) {
	out, err := c.conn.Call(ctx, c.conn.Config.V2.UniversalResolver, urBinding.PackIsENSv2())
	if err != nil {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		if revert.IsRevert(err) {
			return false, nil
		}
		return false, fmt.Errorf("ens: isENSv2: %w", err)
	}
	if len(out) == 0 {
		return false, nil // a contract with a fallback that answers nothing
	}
	v2, err := urBinding.UnpackIsENSv2(out)
	if err != nil {
		return false, fmt.Errorf("ens: isENSv2: %w", err)
	}
	return v2, nil
}
