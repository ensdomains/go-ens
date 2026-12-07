// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package ens

import "github.com/ethereum/go-ethereum/common"

// SepoliaConfig returns the Sepolia testnet configuration.
//
// v2 addresses come from contracts-v2 deployments/sepolia (the fresh
// deployment of 2026-12-07, which retired the 2026-10-01 one; it is the current
// namespace; the dated directories beside it are immutable archives) and are
// cross-checked by chains_test.go. The v1 set is taken from ensjs
// clients/chain.ts, which is the only published source for it. Payment
// tokens are the mock USDC and DAI the Sepolia oracle accepts, plus Circle USDC.
func SepoliaConfig() ChainConfig {
	usdc := common.HexToAddress("0xf1ec463d35890e30a0cc58250db3d10da59966d6")
	return ChainConfig{
		ChainID: ChainIDSepolia,
		Name:    "sepolia",
		V1: V1Contracts{
			Registry:                     common.HexToAddress("0x00000000000C2E074eC69A0dFb2997BA6C7d2e1e"),
			BaseRegistrar:                common.HexToAddress("0x57f1887a8BF19b14fC0dF6Fd9B2acc9Af147eA85"),
			ETHRegistrarController:       common.HexToAddress("0xfed6a969aaa60e4961fcd3ebf1a2e8913ac65b72"), // the wrapped controller ETHRenewerV1 syncs with; ensjs lists an older one
			LegacyETHRegistrarController: common.HexToAddress("0x7e02892cfc2Bfd53a75275451d73cF620e793fc0"),
			NameWrapper:                  common.HexToAddress("0x0635513f179D50A207757E05759CbD106d7dFcE8"),
			PublicResolver:               common.HexToAddress("0x8FADE66B79cC9f707aB26799354482EB93a5B7dD"),
			ReverseRegistrar:             common.HexToAddress("0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6"),
			DefaultReverseRegistrar:      common.HexToAddress("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47"),
			DefaultReverseResolver:       common.HexToAddress("0x9DC60e7BD81cCc96774C55214fF389D42Ae5E9Ac"),
			BulkRenewal:                  common.HexToAddress("0x7f86d816165BaF4fD68bFd9A0706601cDD666ac4"),
			DNSRegistrar:                 common.HexToAddress("0x5a07C75Ae469Bf3ee2657B588e8E6ABAC6741b4f"),
			DNSSECImpl:                   common.HexToAddress("0xe62E4b6cE018Ad6e916fcC24545e20a33b9d8653"),
		},
		V2: V2Contracts{
			UniversalResolver:        common.HexToAddress(UniversalResolverContractAddress),
			ManagedUniversalResolver: common.HexToAddress("0x6d80f2172cfdec5730fe683860c33d26fc42e6f1"),
			UniversalResolverV2:      common.HexToAddress("0x9dbc433205fb8611bd8a31d1b7d851e29a3e02ee"),
			UniversalHelper:          common.HexToAddress("0x11965c28990f0004ee4bc83a00421bd6e1b8e4f1"),

			RootRegistry:    common.HexToAddress("0x256e2630f8d137066320be9c5cd8fa9766e428f0"),
			ETHRegistry:     common.HexToAddress("0x8883ad83d864b980e4e59616064435a3e4e13da0"),
			ETHRegistrar:    common.HexToAddress("0xcb652d346b20cddeccae9083bcf4b3a0a7999e4c"),
			ETHRenewerV1:    common.HexToAddress("0x1deb5c9fbaeeaf507a812c955c62f456f439561c"),
			RentPriceOracle: common.HexToAddress("0xf8ab1ff8590e48577aa37932efe504a68af79998"),

			VerifiableFactory:        common.HexToAddress("0x85dd30ad2f0ab38a1e30512ca086f2b64c37ec2e"),
			UserRegistryImpl:         common.HexToAddress("0xfbf40d9eb1938c88609144c0307343a0ff42d1f1"),
			WrapperRegistryImpl:      common.HexToAddress("0x5e3f47539c2f3792a8ebf71e420f957ddf07f5dc"),
			PermissionedResolverImpl: common.HexToAddress("0x2d686e0a740e7bae291e2ebb342f0222a1ccfe9c"),
			PublicResolverV2:         common.HexToAddress("0x744da9061f3bfb2e4fbfbc76d312b590126b471c"),

			ENSV1Resolver:  common.HexToAddress("0x551480f1492c616526badad2c84ae3e13524c9f6"),
			ENSV2Resolver:  common.HexToAddress("0x81cdbb344f99a3467f0c1e00a6a14b4998a68b11"),
			DNSTLDResolver: common.HexToAddress("0x03c022ad16fac585aa876572dc57834dbfddb51f"),
			LabelStore:     common.HexToAddress("0xe27be035df66c5b480f518b583a80b154a6d70a8"),

			ReverseRegistrarAdapter:        common.HexToAddress("0xd882ee8e4fae38eb6ba86dfb7c858c57a7548550"),
			DefaultReverseRegistrarAdapter: common.HexToAddress("0x5acba9ec61155bb73399fd10db66dd480419b9fa"),

			BatchRegistrar:              common.HexToAddress("0xd8b9a9238df9b3624089dec79ddd2ebe43f668b9"),
			MigrationHelper:             common.HexToAddress("0x20abfac81b953bf291422e167bd30de978c9a0af"),
			LockedMigrationController:   common.HexToAddress("0x9d922711a70a824c56aeebf23cee08b016779d7f"),
			UnlockedMigrationController: common.HexToAddress("0x2ef97622168416501795149d14ca7c7ae9f5bd47"),
			Graveyard:                   common.HexToAddress("0x561645a7a1a12da2224fcafbce6f53ba12aa38d6"),
		},
		PaymentTokens: []PaymentToken{
			{Symbol: "USDC", Address: usdc, Decimals: 6},
			{Symbol: "DAI", Address: common.HexToAddress("0x2a1bbd2b307672e848de4b3de9360b0e3407155e"), Decimals: 18},
			// Circle's Sepolia USDC is accepted too; the mock is the default
			// because it exposes mint() for tests.
			{Symbol: "CircleUSDC", Address: common.HexToAddress("0x1c7D4B196Cb0C7B01d743Fbc6116a902379C7238"), Decimals: 6},
		},
		DefaultPaymentToken: usdc,
		LegacyVerifiableFactories: []common.Address{
			common.HexToAddress("0xda70306c98e97ece36f997a21368e53298572991"),
		},
		AffectedUserRegistryImpls: []common.Address{
			common.HexToAddress("0x9bd8a88719068d09ecee662f36c0e3856708366a"),
		},
		SupersededUserRegistryImpls: []common.Address{
			common.HexToAddress("0x0822d199699f0a9d378617817a1439663234a126"),
		},
	}
}
