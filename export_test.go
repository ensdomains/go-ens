package ens

import (
	"context"
	"math/big"
	"time"
)

// RoleWasReservedForTest exposes the private ROLE_WAS_RESERVED copy to the
// external test package.
func RoleWasReservedForTest() *big.Int { return new(big.Int).Set(roleWasReserved) }

// RegistryStatusesForTest exposes the private copies of the
// IPermissionedRegistry status values to the external test package.
func RegistryStatusesForTest() (available, reserved, registered uint8) {
	return registryStatusAvailable, registryStatusReserved, registryStatusRegistered
}

// FuseCannotUnwrapForTest exposes the private copy of the NameWrapper
// CANNOT_UNWRAP fuse to the external test package.
func FuseCannotUnwrapForTest() uint32 { return fuseCannotUnwrap }

// GracePeriodForTest exposes the cached grace-period read.
func (c *Client) GracePeriodForTest(ctx context.Context) (time.Duration, error) {
	return c.gracePeriod(ctx)
}
