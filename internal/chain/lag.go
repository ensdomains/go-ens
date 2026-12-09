// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package chain

import (
	"context"
	"time"
)

// Lag is the tolerance for an RPC node that is behind the chain head. Behind
// a load balancer the node that answers a read or a gas estimate can be a
// block or two behind the one that mined the caller's previous transaction.
// The zero value tolerates none.
type Lag struct {
	Retries  int
	Interval time.Duration
}

// Retry runs fn, and runs it again, Interval apart and up to Retries more
// times, while it returns an error that stale reports as one stale state can
// cause.
func (l Lag) Retry(ctx context.Context, fn func() error, stale func(error) bool) error {
	for attempt := 0; ; attempt++ {
		err := fn()
		if err == nil || attempt >= l.Retries || !stale(err) {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(l.Interval):
		}
	}
}
