package ens

import (
	"context"
	"time"
)

// GracePeriodForTest exposes the cached grace-period read.
func (c *Client) GracePeriodForTest(ctx context.Context) (time.Duration, error) {
	return c.gracePeriod(ctx)
}

// InflateJSONForTest exposes the ABI record decompressor.
var InflateJSONForTest = inflateJSON
