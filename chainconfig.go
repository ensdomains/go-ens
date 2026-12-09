// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import (
	"fmt"
	"sort"

	"github.com/ensdomains/go-ens/v5/internal/chain"
)

// Chain IDs with baked-in configuration.
const (
	ChainIDMainnet uint64 = 1
	ChainIDSepolia uint64 = 11155111
)

// UniversalResolverContractAddress is the canonical ENS Universal Resolver
// proxy. The same vanity address is used on Ethereum mainnet and Sepolia and
// it is the DAO-designated entry point for resolution; since the v2 cutover
// it serves UniversalResolverV2 on both chains.
const UniversalResolverContractAddress = "0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe"

// The chain configuration types.
type (
	// ChainConfig holds every contract address the library uses on a chain.
	ChainConfig = chain.Config
	// V1Contracts holds the ENS v1 contracts still needed for unmigrated names.
	V1Contracts = chain.V1Contracts
	// V2Contracts holds the ENS v2 contracts.
	V2Contracts = chain.V2Contracts
	// PaymentToken is an ERC-20 the registrar accepts.
	PaymentToken = chain.PaymentToken
)

// ErrNotConfigured is returned when an operation needs a contract whose
// address is zero in the active ChainConfig.
var ErrNotConfigured = chain.ErrNotConfigured

// ConfigForChain returns the baked-in configuration for a chain ID.
func ConfigForChain(chainID uint64) (ChainConfig, bool) {
	switch chainID {
	case ChainIDMainnet:
		return MainnetConfig(), true
	case ChainIDSepolia:
		return SepoliaConfig(), true
	default:
		return ChainConfig{}, false
	}
}

// KnownChains lists the chain IDs with baked-in configuration, ascending.
func KnownChains() []uint64 {
	ids := []uint64{ChainIDMainnet, ChainIDSepolia}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// UnknownChainError is returned when a backend reports a chain ID without a
// baked-in configuration and the caller supplied none.
type UnknownChainError struct {
	ChainID uint64
}

func (e *UnknownChainError) Error() string {
	return fmt.Sprintf("ens: no configuration for chain ID %d; supply one with WithChainConfig", e.ChainID)
}
