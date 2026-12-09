// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import (
	"context"

	"github.com/ethereum/go-ethereum/common"
)

// Owner returns the owner of a name, whichever contracts hold it; see
// Name.Owner. It is the zero address for a name nobody holds. It reads who
// holds the name and nothing about its resolver.
func (c *Client) Owner(ctx context.Context, name string) (common.Address, error) {
	n, err := c.newName(name)
	if err != nil {
		return common.Address{}, err
	}
	if err := n.loadOwnership(ctx); err != nil {
		return common.Address{}, err
	}
	return n.owner, nil
}
