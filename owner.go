// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import (
	"context"

	"github.com/ensdomains/go-ens/v5/internal/revert"
	"github.com/ethereum/go-ethereum/common"
)

// Owner returns the owner of a name, whichever contracts hold it; see
// Name.Owner. It is the zero address for a name nobody holds. It reads who
// holds the name and nothing about its resolver, at one block.
func (c *Client) Owner(ctx context.Context, name string) (common.Address, error) {
	n, err := c.newName(name)
	if err != nil {
		return common.Address{}, err
	}
	at, err := c.pinned(ctx)
	if err != nil {
		return common.Address{}, err
	}
	var owner common.Address
	err = c.conn.Lag.Retry(ctx, func() error {
		read := Name{base: c, client: at, name: n.name, label: n.label, parent: n.parent, node: n.node, labelHash: n.labelHash}
		if err := read.loadOwnership(ctx); err != nil {
			return err
		}
		owner = read.owner
		return nil
	}, func(err error) bool { return !revert.IsRevert(err) })
	return owner, err
}
