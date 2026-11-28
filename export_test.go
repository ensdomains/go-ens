package ens

import (
	"context"
	"math/big"
	"time"
)

// RoleWasReservedForTest exposes the private ROLE_WAS_RESERVED copy to the
// external test package.
func RoleWasReservedForTest() *big.Int { return new(big.Int).Set(roleWasReserved) }

// GracePeriodForTest exposes the cached grace-period read.
func (c *Client) GracePeriodForTest(ctx context.Context) (time.Duration, error) {
	return c.gracePeriod(ctx)
}
