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
	"net/http"
	"sync"
	"time"

	"github.com/ensdomains/go-ens/v5/ccipread"
	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

// Client is the entry point of the library. It binds a contract backend to
// the configuration of the chain it is connected to and exposes the
// version-agnostic read surface: resolution through the Universal Resolver,
// reverse resolution, record reads, resolver and owner discovery and
// migration status. The v1 and v2 packages build their clients on top of it.
type Client struct {
	backend  Backend
	cfg      ChainConfig
	ur       *UniversalResolver
	http     *http.Client
	maxHops  int
	gateways []string

	// block pins every read to one block; nil reads the latest.
	block *big.Int

	// lag is the WithReadYourWrites tolerance.
	lag chain.Lag

	grace *graceCache
}

// graceCache holds the registrar grace period, shared by every pinned copy
// of a Client: it is a contract constant.
type graceCache struct {
	mu    sync.Mutex
	value time.Duration // zero until read successfully
}

// Option configures NewClient.
type Option func(*clientOptions)

type clientOptions struct {
	cfg       *ChainConfig
	chainID   *uint64
	ur        *common.Address
	http      *http.Client
	maxHops   int
	gateways  []string
	skipProbe bool
	lag       chain.Lag
}

// WithChainConfig supplies a full configuration and skips the chain-ID probe.
// Use it for chains without a baked-in table, or to override addresses.
func WithChainConfig(cfg ChainConfig) Option {
	return func(o *clientOptions) { o.cfg = &cfg; o.skipProbe = true }
}

// WithChainID selects a baked-in configuration without probing the backend.
func WithChainID(chainID uint64) Option {
	return func(o *clientOptions) { o.chainID = &chainID; o.skipProbe = true }
}

// WithUniversalResolver overrides the Universal Resolver address the client
// resolves through, for example cfg.V2.UniversalResolverV2 to bypass the
// canonical proxy.
func WithUniversalResolver(addr common.Address) Option {
	return func(o *clientOptions) { o.ur = &addr }
}

// WithHTTPClient sets the HTTP client used for ERC-3668 CCIP-Read gateway
// requests.
func WithHTTPClient(c *http.Client) Option {
	return func(o *clientOptions) { o.http = c }
}

// WithMaxHops caps the number of OffchainLookup redirects a single
// resolution may chain.
func WithMaxHops(n int) Option {
	return func(o *clientOptions) { o.maxHops = n }
}

// WithGatewayURLs overrides the batch gateway URLs the Universal Resolver
// uses, routing reads through resolveWithGateways and reverseWithGateways.
func WithGatewayURLs(urls []string) Option {
	return func(o *clientOptions) { o.gateways = urls }
}

// WithReadYourWrites makes the client tolerate an RPC endpoint whose nodes
// can be behind the chain head, as load-balanced endpoints are: a node that
// has not yet seen the caller's previous transaction answers from state
// before it. With this option a gas estimate that reverts, and a pre-flight
// check that fails in a way such state explains, is retried up to retries
// times, interval apart, before the failure is reported. A genuine failure
// is therefore reported retries*interval later. Without the option nothing
// is retried.
func WithReadYourWrites(retries int, interval time.Duration) Option {
	return func(o *clientOptions) { o.lag = chain.Lag{Retries: retries, Interval: interval} }
}

// NewClient creates a client for the chain reached through backend. Unless
// WithChainConfig or WithChainID is given, it probes the backend's chain ID
// (honouring ctx) and selects the baked-in configuration, returning
// *UnknownChainError when there is none.
func NewClient(ctx context.Context, backend Backend, opts ...Option) (*Client, error) {
	var o clientOptions
	for _, opt := range opts {
		opt(&o)
	}
	var cfg ChainConfig
	switch {
	case o.cfg != nil:
		cfg = *o.cfg
	case o.chainID != nil:
		c, ok := ConfigForChain(*o.chainID)
		if !ok {
			return nil, &UnknownChainError{ChainID: *o.chainID}
		}
		cfg = c
	default:
		id, err := chainID(ctx, backend)
		if err != nil {
			return nil, err
		}
		c, known := ConfigForChain(id.Uint64())
		if !known {
			return nil, &UnknownChainError{ChainID: id.Uint64()}
		}
		cfg = c
	}
	if o.ur != nil {
		cfg.V2.UniversalResolver = *o.ur
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Client{
		backend:  backend,
		cfg:      cfg,
		ur:       newUniversalResolver(backend, cfg.V2.UniversalResolver, o.http, o.maxHops, o.gateways),
		http:     o.http,
		maxHops:  o.maxHops,
		gateways: o.gateways,
		lag:      o.lag,
		grace:    &graceCache{},
	}, nil
}

// At returns a copy of the client whose reads are all made at the given
// block, so that several calls describe one state of the chain. A nil block
// follows the latest block, which is what NewClient returns. The node must
// still hold state for the block: a full node keeps only recent blocks, and
// behind a load balancer a lagging node may not have reached it yet.
//
// Pinning applies to reads. Transactions are always sent against the head.
func (c *Client) At(block *big.Int) *Client {
	pinned := *c
	if block != nil {
		block = new(big.Int).Set(block)
	}
	pinned.block = block
	ur := *c.ur
	ur.block = block
	pinned.ur = &ur
	return &pinned
}

// Block returns the block the client's reads are pinned to, or nil when they
// follow the latest block.
func (c *Client) Block() *big.Int {
	if c.block == nil {
		return nil
	}
	return new(big.Int).Set(c.block)
}

// Call runs an eth_call at the client's block and returns the backend's
// result and error unchanged.
func (c *Client) Call(ctx context.Context, to common.Address, data []byte) ([]byte, error) {
	return c.backend.CallContract(ctx, ethereum.CallMsg{To: &to, Data: data}, c.block)
}

// ChainTime returns the timestamp of the client's block: the chain's own
// clock, which is what contracts compare expiries and commitment ages with.
func (c *Client) ChainTime(ctx context.Context) (time.Time, error) {
	header, err := c.backend.HeaderByNumber(ctx, c.block)
	if err != nil {
		return time.Time{}, fmt.Errorf("ens: read block header: %w", err)
	}
	return time.Unix(int64(header.Time), 0).UTC(), nil
}

// Backend returns the contract backend.
func (c *Client) Backend() Backend { return c.backend }

// Config returns the active chain configuration.
func (c *Client) Config() ChainConfig { return c.cfg }

// ChainID returns the configured chain ID.
func (c *Client) ChainID() uint64 { return c.cfg.ChainID }

// UniversalResolver returns the low-level Universal Resolver wrapper.
func (c *Client) UniversalResolver() *UniversalResolver { return c.ur }

// CCIPOptions returns the ccipread options the client uses, or nil for the
// package defaults.
func (c *Client) CCIPOptions() *ccipread.Options { return c.ur.callOptions() }

// Resolve runs resolve(name, callData) through the Universal Resolver. See
// UniversalResolver.Resolve.
func (c *Client) Resolve(ctx context.Context, name string, callData []byte) ([]byte, common.Address, error) {
	return c.ur.Resolve(ctx, name, callData)
}

// ResolveAddress resolves a name to its Ethereum address (coin type 60).
func (c *Client) ResolveAddress(ctx context.Context, name string) (common.Address, error) {
	return c.ur.ResolveAddress(ctx, name)
}

// MultiAddress resolves the address record for a SLIP-0044 coin type.
func (c *Client) MultiAddress(ctx context.Context, name string, coinType uint64) ([]byte, error) {
	return c.ur.MultiAddress(ctx, name, coinType)
}

// HasAddr reports whether an address record exists for the coin type.
func (c *Client) HasAddr(ctx context.Context, name string, coinType uint64) (bool, error) {
	return c.ur.HasAddr(ctx, name, coinType)
}

// Text resolves a text record.
func (c *Client) Text(ctx context.Context, name, key string) (string, error) {
	return c.ur.Text(ctx, name, key)
}

// Contenthash resolves the raw contenthash record.
func (c *Client) Contenthash(ctx context.Context, name string) ([]byte, error) {
	return c.ur.Contenthash(ctx, name)
}

// ContenthashString resolves the contenthash record as a URI such as
// ipfs://… or an empty string when unset.
func (c *Client) ContenthashString(ctx context.Context, name string) (string, error) {
	raw, err := c.ur.Contenthash(ctx, name)
	if err != nil || len(raw) == 0 {
		return "", err
	}
	return ContenthashToString(raw)
}

// PubKey resolves the public key record.
func (c *Client) PubKey(ctx context.Context, name string) ([32]byte, [32]byte, error) {
	return c.ur.PubKey(ctx, name)
}

// ABI resolves the ABI record for the given content types bitmask.
func (c *Client) ABI(ctx context.Context, name string, contentTypes uint64) (uint64, []byte, error) {
	return c.ur.ABI(ctx, name, contentTypes)
}

// ABIJSON resolves the ABI record as JSON text.
func (c *Client) ABIJSON(ctx context.Context, name string) (string, error) {
	return c.ur.ABIJSON(ctx, name)
}

// InterfaceImplementer resolves the EIP-165 interface implementer record.
func (c *Client) InterfaceImplementer(ctx context.Context, name string, interfaceID [4]byte) (common.Address, error) {
	return c.ur.InterfaceImplementer(ctx, name, interfaceID)
}

// NameRecord resolves the name(bytes32) record.
func (c *Client) NameRecord(ctx context.Context, name string) (string, error) {
	return c.ur.NameRecord(ctx, name)
}

// Data resolves an ENSIP-24 data record.
func (c *Client) Data(ctx context.Context, name, key string) ([]byte, error) {
	return c.ur.Data(ctx, name, key)
}

// Records fetches several records in one Universal Resolver call.
func (c *Client) Records(ctx context.Context, name string, req RecordsRequest) (*Records, error) {
	return c.ur.Records(ctx, name, req)
}

// IsENSv2 reports whether the configured Universal Resolver is
// UniversalResolverV2, that is whether the v2 resolution cutover has reached
// the address the client uses.
func (c *Client) IsENSv2(ctx context.Context) (bool, error) {
	return c.ur.IsENSv2(ctx)
}

// chainID reads the backend's chain ID, returning ctx's error when ctx is
// what stopped the read.
func chainID(ctx context.Context, backend Backend) (*big.Int, error) {
	id, err := backend.ChainID(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("ens: read chain ID: %w", err)
	}
	if id == nil {
		return nil, errors.New("ens: backend returned no chain ID")
	}
	return id, nil
}
