// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package registry

import (
	"context"

	"github.com/ensdomains/go-ens/v5/internal/bindings/v2/universalhelper"
	"github.com/ensdomains/go-ens/v5/names"
	"github.com/ethereum/go-ethereum/common"
)

var helperBinding = universalhelper.NewUniversalHelper()

// UniversalHelper walks the v2 registry tree on-chain: owners, registries
// and canonical names. It sees only the v2 tree; names still held in v1
// appear through their reservation.
type UniversalHelper struct {
	client *Client
	addr   common.Address
}

func newHelper(c *Client, addr common.Address) *UniversalHelper {
	return &UniversalHelper{client: c, addr: addr}
}

// Address returns the helper contract address.
func (h *UniversalHelper) Address() common.Address { return h.addr }

// dnsView is viewAs for a helper function that takes the DNS-encoded name.
func dnsView[T any](ctx context.Context, h *UniversalHelper, name string, pack func([]byte) []byte, unpack func([]byte) (T, error)) (T, error) {
	dnsName, err := names.DNSEncode(name)
	if err != nil {
		var zero T
		return zero, err
	}
	return viewAs(ctx, h.client, h.addr, pack(dnsName), unpack)
}

// ExactOwner returns the owner of exactly this name, or zero.
func (h *UniversalHelper) ExactOwner(ctx context.Context, name string) (common.Address, error) {
	return dnsView(ctx, h, name, helperBinding.PackFindExactOwner, helperBinding.UnpackFindExactOwner)
}

// NearestOwner returns the owner of the nearest owned ancestor and the DNS
// offset at which it was found.
func (h *UniversalHelper) NearestOwner(ctx context.Context, name string) (common.Address, uint64, error) {
	res, err := dnsView(ctx, h, name, helperBinding.PackFindNearestOwner, helperBinding.UnpackFindNearestOwner)
	if err != nil {
		return common.Address{}, 0, err
	}
	return res.Owner, res.Offset.Uint64(), nil
}

// ExactRegistry returns the registry that is this name (holds its
// children), or zero when the name has no subregistry.
func (h *UniversalHelper) ExactRegistry(ctx context.Context, name string) (common.Address, error) {
	return dnsView(ctx, h, name, helperBinding.PackFindExactRegistry, helperBinding.UnpackFindExactRegistry)
}

// ParentRegistry returns the registry that holds this name's label, or zero
// when the parent is not in the v2 tree.
func (h *UniversalHelper) ParentRegistry(ctx context.Context, name string) (common.Address, error) {
	return dnsView(ctx, h, name, helperBinding.PackFindParentRegistry, helperBinding.UnpackFindParentRegistry)
}

// NearestRegistry returns the deepest registry on the path to the name and
// the DNS offset it serves.
func (h *UniversalHelper) NearestRegistry(ctx context.Context, name string) (common.Address, uint64, error) {
	res, err := dnsView(ctx, h, name, helperBinding.PackFindNearestRegistry, helperBinding.UnpackFindNearestRegistry)
	if err != nil {
		return common.Address{}, 0, err
	}
	return res.Registry, res.Offset.Uint64(), nil
}

// Registries returns the registry chain of a name from the name itself
// (index 0, zero if it has no registry) up to the root.
func (h *UniversalHelper) Registries(ctx context.Context, name string) ([]common.Address, error) {
	return dnsView(ctx, h, name, helperBinding.PackFindRegistries, helperBinding.UnpackFindRegistries)
}

// CanonicalName returns the name a registry canonically represents.
func (h *UniversalHelper) CanonicalName(ctx context.Context, registry common.Address) (string, error) {
	dnsName, err := viewAs(ctx, h.client, h.addr, helperBinding.PackFindCanonicalName(registry), helperBinding.UnpackFindCanonicalName)
	if err != nil {
		return "", err
	}
	return names.DNSDecode(dnsName)
}

// CanonicalRegistry returns the registry reached by canonical parents only.
func (h *UniversalHelper) CanonicalRegistry(ctx context.Context, name string) (common.Address, error) {
	return dnsView(ctx, h, name, helperBinding.PackFindCanonicalRegistry, helperBinding.UnpackFindCanonicalRegistry)
}
