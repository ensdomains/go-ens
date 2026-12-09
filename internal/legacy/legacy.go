// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

// Package legacy binds the ENS v1 contracts that still hold names which have
// not migrated to v2: the registry, the .eth BaseRegistrar, the NameWrapper
// and the reverse registrars. It exists for name routing in package ens;
// v1 registration and renewal are gone from the chain and are not here.
package legacy

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"time"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v1/baseregistrar"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v1/defaultreverseregistrar"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v1/namewrapper"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v1/registry"
	"github.com/ensdomains/go-ens/v5/internal/bindings/v1/reverseregistrar"
	"github.com/ensdomains/go-ens/v5/internal/chain"
	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ethereum/go-ethereum/common"
)

var (
	registryBinding       = registry.NewENSRegistry()
	registrarBinding      = baseregistrar.NewBaseRegistrar()
	wrapperBinding        = namewrapper.NewNameWrapper()
	reverseBinding        = reverseregistrar.NewReverseRegistrar()
	defaultReverseBinding = defaultreverseregistrar.NewDefaultReverseRegistrar()
)

// Fuses is the NameWrapper fuse bitmap of a wrapped name.
type Fuses uint32

// NameWrapper fuses.
const (
	FuseCannotUnwrap          Fuses = 1 << 0
	FuseCannotBurnFuses       Fuses = 1 << 1
	FuseCannotTransfer        Fuses = 1 << 2
	FuseCannotSetResolver     Fuses = 1 << 3
	FuseCannotSetTTL          Fuses = 1 << 4
	FuseCannotCreateSubdomain Fuses = 1 << 5
	FuseCannotApprove         Fuses = 1 << 6
	FuseParentCannotControl   Fuses = 1 << 16
	FuseIsDotETH              Fuses = 1 << 17
	FuseCanExtendExpiry       Fuses = 1 << 18
)

// Has reports whether every fuse in f is burned.
func (b Fuses) Has(f Fuses) bool { return b&f == f }

// Sentinels for errors.Is.
var (
	// ErrUnauthorised is the NameWrapper's refusal of a sender that neither
	// owns the name nor is approved for it.
	ErrUnauthorised = errors.New("ens: sender may not change this wrapped name")
	// ErrOperationProhibited is the NameWrapper's refusal of an operation
	// whose fuse has been burned.
	ErrOperationProhibited = errors.New("ens: a burned fuse forbids this operation")
)

var decoder = func() *revert.Decoder {
	d := revert.NewDecoder()
	AddErrors(d)
	return d
}()

// AddErrors registers this package's revert errors with a decoder.
func AddErrors(d *revert.Decoder) {
	revert.Add(d, namewrapper.NameWrapperUnauthorisedErrorID(), wrapperBinding.UnpackUnauthorisedError,
		func(e *namewrapper.NameWrapperUnauthorised) error {
			return fmt.Errorf("%w: %s", ErrUnauthorised, e.Addr.Hex())
		})
	revert.Add(d, namewrapper.NameWrapperOperationProhibitedErrorID(), wrapperBinding.UnpackOperationProhibitedError,
		func(*namewrapper.NameWrapperOperationProhibited) error { return ErrOperationProhibited })
}

// Client binds the v1 contracts of a chain.
type Client struct {
	conn *chain.Conn
}

// New returns a v1 client over a connection.
func New(conn *chain.Conn) *Client { return &Client{conn: conn} }

func view[T any](ctx context.Context, c *Client, to common.Address, data []byte, unpack func([]byte) (T, error)) (T, error) {
	return chain.View(ctx, c.conn, to, data, unpack, decoder.Translate)
}

func (c *Client) call(to common.Address, data []byte) chain.Call {
	return chain.NewCall(to, data, nil, decoder.Translate)
}

func tokenID(hash [32]byte) *big.Int { return new(big.Int).SetBytes(hash[:]) }

// Owner returns the v1 registry's owner of a node: the account that controls
// its resolver and subnodes, or the NameWrapper for a wrapped name.
func (c *Client) Owner(ctx context.Context, node [32]byte) (common.Address, error) {
	return view(ctx, c, c.conn.Config.V1.Registry, registryBinding.PackOwner(node), registryBinding.UnpackOwner)
}

// Resolver returns the v1 registry's resolver of a node.
func (c *Client) Resolver(ctx context.Context, node [32]byte) (common.Address, error) {
	return view(ctx, c, c.conn.Config.V1.Registry, registryBinding.PackResolver(node), registryBinding.UnpackResolver)
}

// Registrant returns the BaseRegistrar's owner of a .eth label, or the zero
// address when the registration has expired or never existed: ownerOf
// reverts for both.
func (c *Client) Registrant(ctx context.Context, labelHash [32]byte) (common.Address, error) {
	out, err := c.conn.Call(ctx, c.conn.Config.V1.BaseRegistrar, registrarBinding.PackOwnerOf(tokenID(labelHash)))
	if err != nil {
		if revert.IsRevert(err) {
			return common.Address{}, nil
		}
		return common.Address{}, fmt.Errorf("ens: v1 registrar ownerOf: %w", err)
	}
	return registrarBinding.UnpackOwnerOf(out)
}

// Expiry returns when the BaseRegistrar's registration of a .eth label
// ends, or the zero time when it has none.
func (c *Client) Expiry(ctx context.Context, labelHash [32]byte) (time.Time, error) {
	expires, err := view(ctx, c, c.conn.Config.V1.BaseRegistrar, registrarBinding.PackNameExpires(tokenID(labelHash)), registrarBinding.UnpackNameExpires)
	if err != nil || expires.Sign() == 0 {
		return time.Time{}, err
	}
	return time.Unix(expires.Int64(), 0).UTC(), nil
}

// Wrapped is the NameWrapper's record of a wrapped name.
type Wrapped struct {
	Owner  common.Address
	Fuses  Fuses
	Expiry time.Time
}

// Wrapped returns the NameWrapper's record of a node.
func (c *Client) Wrapped(ctx context.Context, node [32]byte) (Wrapped, error) {
	data, err := view(ctx, c, c.conn.Config.V1.NameWrapper, wrapperBinding.PackGetData(tokenID(node)), wrapperBinding.UnpackGetData)
	if err != nil {
		return Wrapped{}, err
	}
	w := Wrapped{Owner: data.Owner, Fuses: Fuses(data.Fuses)}
	if data.Expiry != 0 {
		// The wrapper stores the largest uint64 for a name that never
		// expires, which a time cannot hold.
		w.Expiry = time.Unix(int64(min(data.Expiry, maxExpiry)), 0).UTC()
	}
	return w, nil
}

// maxExpiry is the last second of the year 9999, the latest expiry reported.
const maxExpiry = uint64(253402300799)

// GracePeriod returns the BaseRegistrar's GRACE_PERIOD: how long after its
// expiry a .eth name can still be renewed and by nobody else registered.
func (c *Client) GracePeriod(ctx context.Context) (time.Duration, error) {
	grace, err := view(ctx, c, c.conn.Config.V1.BaseRegistrar, registrarBinding.PackGRACEPERIOD(), registrarBinding.UnpackGRACEPERIOD)
	if err != nil {
		return 0, err
	}
	return time.Duration(grace.Int64()) * time.Second, nil
}

// SetResolver packs the registry's setResolver(node, resolver), which the
// node's registry owner sends.
func (c *Client) SetResolver(node [32]byte, resolver common.Address) chain.Call {
	return c.call(c.conn.Config.V1.Registry, registryBinding.PackSetResolver(node, resolver))
}

// SetOwner packs the registry's setOwner(node, owner).
func (c *Client) SetOwner(node [32]byte, owner common.Address) chain.Call {
	return c.call(c.conn.Config.V1.Registry, registryBinding.PackSetOwner(node, owner))
}

// SetSubnodeRecord packs the registry's setSubnodeRecord(node, label, owner,
// resolver, 0): the subnode, its owner and its resolver in one transaction.
func (c *Client) SetSubnodeRecord(node, labelHash [32]byte, owner, resolver common.Address) chain.Call {
	return c.call(c.conn.Config.V1.Registry, registryBinding.PackSetSubnodeRecord(node, labelHash, owner, resolver, 0))
}

// Reclaim packs the BaseRegistrar's reclaim(id, owner), with which the
// registrant of a .eth label sets its registry owner.
func (c *Client) Reclaim(labelHash [32]byte, owner common.Address) chain.Call {
	return c.call(c.conn.Config.V1.BaseRegistrar, registrarBinding.PackReclaim(tokenID(labelHash), owner))
}

// TransferRegistrant packs the BaseRegistrar's safeTransferFrom(from, to, id).
func (c *Client) TransferRegistrant(from, to common.Address, labelHash [32]byte) chain.Call {
	return c.call(c.conn.Config.V1.BaseRegistrar, registrarBinding.PackSafeTransferFrom(from, to, tokenID(labelHash)))
}

// WrappedSetResolver packs the NameWrapper's setResolver(node, resolver).
func (c *Client) WrappedSetResolver(node [32]byte, resolver common.Address) chain.Call {
	return c.call(c.conn.Config.V1.NameWrapper, wrapperBinding.PackSetResolver(node, resolver))
}

// WrappedTransfer packs the NameWrapper's safeTransferFrom(from, to, id, 1, "").
func (c *Client) WrappedTransfer(from, to common.Address, node [32]byte) chain.Call {
	return c.call(c.conn.Config.V1.NameWrapper, wrapperBinding.PackSafeTransferFrom(from, to, tokenID(node), big.NewInt(1), []byte{}))
}

// WrappedSetSubnode packs the NameWrapper's setSubnodeRecord(parent, label,
// owner, resolver, 0, 0, max): a wrapped subname with no fuses. The wrapper
// caps the expiry at the parent's, so asking for the largest gives the
// subname its parent's expiry.
func (c *Client) WrappedSetSubnode(parent [32]byte, label string, owner, resolver common.Address) chain.Call {
	return c.call(c.conn.Config.V1.NameWrapper, wrapperBinding.PackSetSubnodeRecord(parent, label, owner, resolver, 0, 0, math.MaxUint64))
}

// SetPrimaryName packs the ReverseRegistrar's setName(name), which sets the
// sender's primary name on this chain.
func (c *Client) SetPrimaryName(name string) chain.Call {
	return c.call(c.conn.Config.V1.ReverseRegistrar, reverseBinding.PackSetName(name))
}

// SetDefaultPrimaryName packs the DefaultReverseRegistrar's setName(name),
// which sets the sender's ENSIP-19 default primary name.
func (c *Client) SetDefaultPrimaryName(name string) chain.Call {
	return c.call(c.conn.Config.V1.DefaultReverseRegistrar, defaultReverseBinding.PackSetName(name))
}
