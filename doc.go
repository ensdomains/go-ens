// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

// Package ens is a client for the Ethereum Name Service, covering names
// held by the ENS v1 contracts and names held by ENS v2.
//
// A Client resolves names and reads records through the Universal
// Resolver, which follows ENSIP-10 wildcards and ERC-3668 CCIP-Read:
//
//	c, err := ens.NewClient(ctx, backend)
//	addr, err := c.Address(ctx, "vitalik.eth")
//	name, err := c.PrimaryName(ctx, addr)
//
// A read of something that is not set returns ErrNotSet.
//
// Whether a write works depends on the state of the name: most names are
// still held by the v1 contracts, and the rest by v2 registries. Name is a
// snapshot of one name, read at one block, whose write methods choose the
// contract from that state:
//
//	n, err := c.Name(ctx, "vitalik.eth")
//	call, err := n.SetText("url", "https://example.org")
//	tx, err := c.Send(ctx, signer, call)
//
// Every write in the module returns an unsigned Call, or a Plan when it
// takes several transactions. Client.Send and Client.Execute sign and
// submit them; a Call can equally be handed to a multisig or an offline
// signer. A revert is decoded into a typed error, at the gas estimate and
// from an eth_call alike.
//
// The contracts behind Name are in packages registry, registrar and
// resolver, reached through Client.Registries, Client.Registrars and
// Client.Resolvers. Package names holds what needs no chain: normalisation,
// hashing, DNS encoding, coin types and contenthashes.
package ens
