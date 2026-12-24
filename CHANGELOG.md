# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

This is the continuation of [`wealdtech/go-ens`](https://github.com/wealdtech/go-ens). The last v3 release in this repository is [v3.6.0](https://github.com/ensdomains/go-ens/releases/tag/v3.6.0) (`github.com/wealdtech/go-ens/v3`). v4 lives at `github.com/ensdomains/go-ens/v4`, v5 at `github.com/ensdomains/go-ens/v5`. Step-by-step upgrades are in [MIGRATION.md](MIGRATION.md).

## [5.0.0] - 2026-12-25

ENS v2 support, and a new API organised around names instead of contracts. You ask for a name, and the library works out whether v1 or v2 holds it.

This is a breaking major version relative to [v4.0.0](https://github.com/ensdomains/go-ens/releases/tag/v4.0.0). [MIGRATION.md](MIGRATION.md) maps every v4 symbol to its replacement, and [docs/ensv2.md](docs/ensv2.md) explains the v2 model. The library code is the same as in v5.0.0-rc.5; the detailed history is in the release candidate sections below.

### Added

- `ens.Client`: one client per chain, built with `NewClient`. It has every read: addresses, text records, contenthash, primary names, ABI, and `Records` to fetch many in one round trip. `Client.At(block)` reads everything at one block.
- `ens.Name`: a snapshot of a name with its state, owner, manager, expiry and resolver. Its writes (`SetResolver`, `SetAddress`, `SetText`, `SetContenthash`, `Transfer`, `CreateSubname`, `Renew`) go to the right contract for unmigrated and v2 names.
- Packages `registry`, `registrar` and `resolver` for direct work with the v2 contracts: roles and subregistries, registration and renewal paid in USDC or DAI, and `PermissionedResolver` and `PublicResolverV2`.
- Built-in contract addresses for mainnet and Sepolia, matching contracts-v2 [v2.0.2](https://github.com/ensdomains/contracts-v2/releases/tag/v2.0.2). `WithChainConfig` sets them for a fork or devnet.
- `Client.MigrationStatus` reports where a `.eth` name stands in the move from v1 to v2.
- Primary names on other EVM chains (ENSIP-19), with `Client.PrimaryNameFor` and the coin type helpers in `names`.
- Typed errors for the custom errors of every contract the library calls, and `ens.DecodeRevert` to decode them.
- `ens.WithReadYourWrites` retries what a lagging RPC node explains. It is off by default.

### Changed

- **Module path:** `github.com/ensdomains/go-ens/v4` → `github.com/ensdomains/go-ens/v5`.
- **Go 1.26 or later is required.**
- **Writes do not sign.** They return an unsigned `ens.Call`, or an `ens.Plan` when several transactions are needed. `Client.Send` and `Client.Execute` send them.
- **Unset records are errors.** `Client` methods that fetch one record or primary name return `ErrNotSet` when it is unset. `Records` leaves unset entries out, and `HasAddr` returns false. Direct reads on `PublicResolverV2` still return zero values.
- Normalisation, hashing, DNS encoding, coin types and contenthash are in package `names`, which does not import go-ethereum.
- Contenthashes print as the ENS app shows them: `ipfs://<CIDv1 base32>` and `ipns://<CIDv1 base36>`. v4 printed `/ipfs/<base36>`.
- `ccipread` runs batched lookups itself when the Universal Resolver asks for it, so offchain names such as Basenames resolve through ENS v2.
- go-ethereum is v1.17.10 (was v1.17.5).

### Removed

- The v4 contract types (`Registry`, `BaseRegistrar`, `ETHController`, `Resolver`, `ReverseRegistrar`, …), the auction, deed and DNS registrar helpers, package `util`, and the exported bindings under `contracts/`.
- The package-level `Resolve`, `ReverseResolve` and `Format`, and the `UniversalResolver` type.

### Security

- Subname plans refuse a registry that runs a `UserRegistryImpl` affected by contracts-v2 advisories GHSA-67r7-3h9v-xpwx and GHSA-m38m-f6mf-qm3f, and return `registry.ErrRegistryAffected`. `Registry.IsAffected` and `Registry.IsSuperseded` check a registry directly.

### Known limitations

- Normalisation follows Unicode 17. Names that use characters added in Unicode 18 may be rejected until go-ens moves to a go-ens-normalize release that supports it.

## [5.0.0-rc.5] - 2026-12-10

**The library is restructured around names instead of contract generations, and rc.5 is not source-compatible with rc.4.** The `v1` and `v2` packages are gone. [MIGRATION.md](MIGRATION.md#from-v500-rc4) maps the rc.4 API to the new one. The sections for rc.4 and earlier use the old package names.

Why: whether a call works depends on the state of the name, and with packages split by contract generation the wrong choice did not fail. Measured on mainnet, `v1.Name.Expires` reported 2026-12-18 for a migrated name that runs to 2033, `v1.ETHController.IsAvailable` returned true for a name registered on v2, and every `v2.Registry` write failed for an unmigrated name, as most names are.

Chain changes:

- **Sepolia redeployed:** ENS v2 was deployed afresh on Sepolia on 2026-12-07 and the previous deployment was retired. Every v2 address in `SepoliaConfig` changed except the Universal Resolver proxies, and the mock payment tokens moved (USDC `0xf1ec…66d6`, DAI `0x2a1b…155e`). With rc.4, Sepolia reads still work but registration, renewal, subnames and the reverse adapters target retired contracts. The Sepolia `UserRegistryImpl` of 2026-11-11 (`0x0822…a126`) is now on `SupersededUserRegistryImpls`.
- **New `VerifiableFactory`:** mainnet `0x6b9b…053f` and Sepolia `0x85dd…ec2e`. It checks that a proxy ends up on the implementation it was deployed with and reverts with `InitializationFailed` otherwise, decoded as `registry.ErrInitializationFailed`. `DeployUserRegistry`, `DeployPermissionedResolver` and subname plans deploy through it. Proxy addresses depend on the factory, so a salt predicts a different address than it did under rc.4: a subname plan for a parent whose registry was planned but not yet deployed will deploy a new registry at the new address.
- `ChainConfig.LegacyVerifiableFactories` lists the earlier factories, `registry.Client.FactoryAt` binds one, and `registry.Client.VerifyProxy` asks the current factory and then the legacy ones, reporting which vouches for a proxy. A legacy factory's answer is only as trustworthy as the account that deployed the proxy.
- contracts-v2 pinned at `2d1a5f27`, the head of contracts-v2 PR #511 before it merged. It records the Sepolia deployment and includes #508, the mainnet factory.

New design:

- **`ens.Name`:** `Client.Name(ctx, name)` reads a snapshot of a name at one block: `State` (unmigrated, registered on v2, in grace, available), `Owner`, `Manager`, `Expiry`, `Resolver`, `ResolverFamily`, `Wrapped`, `Locked`. `SetResolver`, `SetAddress`, `SetText`, `SetContenthash`, `Transfer`, `CreateSubname` and `Renew` go to the contract that holds the name: the v2 registry and resolvers, or the v1 registry, `BaseRegistrar`, NameWrapper and `ETHRenewerV1`. An operation with no route returns `*UnsupportedInStateError` (`ErrUnsupportedInState`). `Refresh` reads the snapshot again.
- A `Name` plan reads what it needs (the payer's balance and allowance, the registry's transfer checks, whether a subregistry exists) when it is made, not at the snapshot block; the snapshot only decides the route. `Name.UnsafeTransfer` is the explicit alternative when the registry refuses a safe transfer, as a user registry whose deployer keeps root roles does.
- **Packages:** `registry` (registries, roles, token ids, helper, proxy factory, subname plans), `registrar` (registration, renewal, pricing, payment) and `resolver` (`PermissionedResolver`, `PublicResolverV2`, reverse adapters) replace `v2`. They are reached with `Client.Registries()`, `Client.Registrars()` and `Client.Resolvers()` and do not import package `ens`. Package `names` holds the chain-independent code and does not import go-ethereum; package `ens` no longer forwards to it.
- **One way to send:** every write returns an unsigned `ens.Call`, or an `ens.Plan` when it takes several transactions. `Client.Send(ctx, signer, call, opts...)` and `Client.Execute(ctx, signer, plan)` are the only senders. The 74 methods that took `*bind.TransactOpts` and the `Build` prefix are gone. `ens.Signer` (`ens.NewKeySigner`) replaces `*bind.TransactOpts`; nonce, gas limit and fees are per-send options (`WithNonce`, `WithGasLimit`, `WithGasFees`, `WithGasPrice`).
- **Plans:** `Name.Renew`, `registrar.Client.Renew` and `RenewBatch` return the approval of the price, when the payer's allowance is short, then the renewal. `registrar.Client.PlanApproval`, `ens.Client.PlanPrimaryName` and `registry.Client.PlanCreateSubname` have the same shape. Steps carry a typed `ens.StepKind`, and a plan lists only what still has to be sent.
- **Pre-flights are separate reads:** `registrar.Registrar.CheckRegister(ctx, payer, params)` returns the typed errors the registrar would revert with.
- **One read surface:** reads are methods of `Client`. `ResolveAddress` is `Address` and `ReverseResolve` is `PrimaryName`. The `UniversalResolver` type, `NewUniversalResolver`, `Parameter`, `WithAddress`, `WithGateways` and the package-level `Resolve`, `ReverseResolve` and `Format` are removed.
- **`ErrNotSet`:** a read of an unset record or primary name returns `ErrNotSet`. `ErrNoAddress` and `ErrNoPrimaryName` are removed, and `Text`, `Contenthash` and the other reads no longer return a zero value with a nil error. Every public error message starts with `ens: `.
- **`ens.Backend`:** `NewClient` takes `bind.ContractBackend` plus `ChainID`, `StorageAt` and `TransactionReceipt`. `*ethclient.Client` and `simulated.Client` satisfy it; a wrapper must embed the concrete client or `ens.Backend`. Before, a backend without `ChainID` was given the mainnet address table, so a wrapped Sepolia or fork client sent every write to mainnet addresses.
- **`Client.At(block)`** returns a client whose reads are all made at one block. `Client.Block`, `Client.Call` and `Client.ChainTime` expose the pin, a raw `eth_call` at it and its timestamp.
- **Lag retries are opt-in:** the retries that rode out a lagging RPC node (up to a minute in `WaitForCommitment`, 30 seconds in `Register`) were unexported package variables. `ens.WithReadYourWrites(retries, interval)` turns them on for a client: a reverting gas estimate, a missing or too-new commitment, a payment shortfall and a name snapshot that fails to read are then retried. Without it the library never sleeps.
- **Revert decoding** uses the typed decoders the bindings generate. `ens.DecodeRevert(err)` knows every contract the module binds; `registry`, `registrar` and `resolver` each have their own. `NewCall` takes `to`, `data` and `value`. A payload whose arguments do not decode is an unknown revert, not a typed error with zero-valued fields.

Removed:

- **Packages `v1` and `util`.** The v1 controllers no longer register or renew on mainnet, and the auction registrar, deeds, `DNSRegistrar` and `DNSSECOracle` are retired. What unmigrated names still need (registry, `BaseRegistrar`, NameWrapper, reverse registrars) is internal and reached through `ens.Name` and `Client.SetPrimaryName`.
- **`contracts/…`:** the generated bindings are internal (`internal/bindings`). pkg.go.dev lists no importer of the v4 binding packages outside this module.
- The `ChainConfig.V1` addresses of retired contracts nothing in the module calls: `LegacyETHRegistrarController`, `BulkRenewal`, `DNSRegistrar` and `DNSSECImpl`.
- The v3 naming helpers `NormaliseDomain`, `NormaliseDomainStrict`, `Tld`, `Domain`, `DomainPart`, `DomainLevel` and `UnqualifiedName`, with the `golang.org/x/net/idna` dependency; `UnknownAddress`; `RevertData`; `Client.NearestOwner`; `Client.Format` and `FormatCoin`.
- `ExecutePlan`, `CreateSubname`, `DeleteSubname`, `WaitFunc`, `DefaultWait`, `EnsureAllowance`, `SetPrimaryNameWithPermissionedResolver`, `WaitRegistered`, `WaitDeployed`, `ETHName`, `ErrImplementationUnknown`, `ErrValueNotAllowed`, `URDecoder`.

Fixed:

- `Client.ExplainFailedTx` panicked on a nil transaction; it returns the error `ReplayFailedTx` does.
- `PermissionedResolver.RevokeScopedRoles` now returns `(Call, error)` and refuses the zero `SetterScope`, which it turned into a revocation on the root resource.
- An expired wrapped v1 subname whose parent gave up control (`PARENT_CANNOT_CONTROL`) reads as `StateAvailable` with no owner, instead of unmigrated with a zero owner.
- `Name.CreateSubname` reports `names.ErrNotLabel` or `names.ErrEmptyLabel` for a bad label, `PublicResolverV2.SetABI` refuses a content type that is not a single bit, and `DeployPermissionedResolver` refuses an init call that carries value.
- `Client.Owner` returned the zero address for unmigrated names. It now answers through `Name` for any name.
- A registry expiry of `type(uint64).max` read as 1969-12-31. It reads as `registry.NoExpiry`, which is also how `Register` and `Renew` are told a name never expires; the zero time is an error instead of meaning "never".
- A role index above 63 has no bit. The bit position was computed in `uint8`, so `Role(64)` was `ROLE_REGISTRAR` and the admin of an admin role was its base role.
- `MigrationStatus` and renewer routing compare expiries with the chain's clock, not the local one. `MigrationStatus.V1Expiry` reports the v1 registrar's expiry, which differs from the v2 reservation's.
- An unknown resolver family was reported as writable. Fallbacks that hid a failure are errors: `HasAddr` on a resolver without the profile, an undecodable `isENSv2` answer, a label `IsValid` cannot normalise, an unknown registry status.
- A setter scope with an unknown kind was treated as an interface scope. Scopes are built with `resolver.TextScope`, `AddressScope`, `DataScope`, `ABIScope` and `InterfaceScope`, so an invalid one cannot be expressed.
- `names.EVMCoinType` returns an error for a chain ID ENSIP-11 cannot encode instead of a colliding coin type. `LabelHash` rejects a dotted name. `NameHash` ignores one trailing dot, as `DNSEncode` does. `DNSDecode` rejects a label holding a dot, and an onion contenthash must be base32.
- A mirror resolver's `UnreachableName(bytes)` is decoded as `*UnreachableNameError`, which unwraps to `ErrUnregistered`. A DNS name without a record under a synced TLD, or a name the v1 mirror does not have, was reported as `resolver reverted: 0x5fe9a5df…`. `ResolverRevertError` prints the decoded inner error when it has one.
- `Client.Config` returns a copy that shares no slice with the client.
- `Send` raises a gas estimate by 25% plus 50,000 gas unless `WithGasLimit` is given: a node that lags the chain can estimate a write against state from before a just-mined one.
- A `.eth` name the v2 registry never saw, whose v1 registration lapsed more than the v1 grace period ago, is available and has no owner. The v1 registrar keeps the expiry of a lapsed name, and the NameWrapper its last owner, so such a name read as in grace for ever, with a stale owner if it had been wrapped.
- `Name.CreateSubname` under a wrapped name gives the subname its parent's expiry; it asked for an expiry of zero. `PlanPrimaryName` and `ReverseAdapters.SetDefaultName` store the name normalised, as the Universal Resolver requires.
- Arguments that are a single label (`registry.Registry`, `registrar.Registrar`, `RenewerV1`, `Oracle`, `Commitment`) refuse a name such as `vitalik.eth` with `names.ErrNotLabel` instead of hashing it as a label. `names.NormalizeLabel` is the check.
- A registry or resolver error nested in a Universal Resolver revert, or in a `Records` item, decodes to its typed error. `RenewerV1.ParseRenewed` on a receipt without the event no longer returns `ErrNameNotRenewable`. `WritableResolver` decodes a mirror resolver's `UnreachableName`.
- `ens.DecodeRevert` no longer reads any `Error(string)` that mentions an allowance or a balance as a payment failure; `registrar.DecodeRevert`, which the registrar's calls use, still does, and so does `ExplainFailedTx` for a registrar or renewer transaction.
- `PermissionedResolver.SetRecords` packs text keys and coin types in ascending order, so the same record set always produces the same calldata, and refuses a set that gives the coin type 60 address twice. Both resolvers' `Multicall` refuse an item for another contract or with value; `PublicResolverV2.SetMultiAddr` checks EVM address length.
- `Registrar.WaitForCommitment` reads the head clock on a client pinned to a block, where it could not finish. `Client.Owner` reads at one block and honours `WithReadYourWrites`. A zlib ABI record over 1 MiB is an error, not a truncated string. `names.EVMCoinType(0)` and a DNS name with bytes after its terminator are errors. An event duration over 292 years is capped instead of wrapping negative.
- Removed four sentinels nothing returned: `ens.ErrNotENSv2`, `registrar.ErrRegistrationClosed`, `registry.ErrNoSubregistry`, `resolver.ErrResolverFamily`.
- `Client.Execute` takes the `Send` options: fees apply to every step and `WithNonce` gives the first step's nonce. `Name.CreateSubname` under an unwrapped v1 name is one `setSubnodeRecord` transaction; it was up to three, with the sender owning the subname in between.
- `NewKeySigner` takes the chain ID as `uint64`, as `Client.ChainID` returns it. `Name.Fuses` reports the fuses of a wrapped name (`ens.Fuses`, `FuseCannotTransfer`, …), and `MigrationStatus.Fuses` has the same `ens.Fuses` type instead of `uint32`. `registry.RootResource` is a function, so no caller can change the value. `registrar.Constants` no longer holds the price oracle, which the registrar's owner can replace: read `Registrar.OracleAddress`.
- `Client.Reverse` returns `ErrNotSet` for an address without a primary name, like `PrimaryName`; it returned a result with an empty name. An onion contenthash stored in upper case, as earlier releases wrote it, decodes to the lower-case address.
- A subname with no v2 registration is read from the v1 registry only while v1 still serves it: not when its parent has a v2 registry, and not under a `.eth` name that v2 holds. The v1 registry keeps records for ever, so such a name was reported with its obsolete v1 owner and its writes went to the obsolete record.
- The receipt parsers (`Registrar.ParseRegistered`, `ParseRenewed`, `RenewerV1.ParseRenewed`, `Registry.ParseRegistered`, `ParseTokenRegenerated`, `Factory.ParseProxyDeployed`) skip only logs of other events. A log of the event that does not decode is an error; before, it was skipped and reported as a receipt without the event. `Registry.ParseTokenRegenerated` now returns `([]TokenRegenerated, error)`.

Development:

- `make audit` fails on a function no test reaches, a weak type (`any`, `interface{}`) in hand-written code, or an import that breaks the package layering; CI runs it. All three counts are zero.
- `TestLiveNameRouting` simulates every `Name` write on mainnet for names in each state, from the account entitled to send it. `TestSepoliaNameRouting` does the same for the Sepolia fixtures, including a wrapped, locked name, and `TestSepoliaWritePath` sends the `Name` writes for real.
- The five v1 bindings that remain are generated with abigen `--v2`.
- Dependencies: `github.com/pion/dtls/v3` v3.1.16 (was v3.1.5), which fixes six advisories including two critical DTLS authentication bypasses (GHSA-hhpj-h56m-9f2p, GHSA-7c2r-jhm9-43vf). It is an indirect dependency reached only through go-ethereum's simulated backend in the test harness; no package of this module that callers import uses it.

## [5.0.0-rc.4] - 2026-11-29

- **Fixed:** offchain (CCIP-Read) names now resolve fully through `UniversalResolverV2`. It batches offchain lookups and asks the client to run the batch itself (`x-batch-gateway:true`); `ccipread` now does so, as viem and ethers do, so `Records` and `ResolveAddress` work for Basenames, `cb.id`, `uni.eth` and other offchain names, which failed in rc.3. `ccipread.LocalBatchGatewayURL` names the URL; nested batches are limited to two levels.
- **Fixed:** `MigrationStatus` for v1 names whose v1 registration expired but which are still reserved on v2 (the v1 grace period). `BaseRegistrar.ownerOf` reverts for them, and rc.3 reported every such name as unwrapped and unlocked, without an owner. Wrapped names are now detected through the v1 registry and report the NameWrapper owner, fuses and `Locked`; an RPC failure on the v1 owner read is returned instead of read as "unowned".
- ABI decoding in `Records`, `Data` and the v2 revert decoders checks types, counts and argument indexes and returns an error instead of an empty value. CCIP-Read gateway body-read errors name the gateway.
- Development only, no library changes: golangci-lint v2.12.2 → v2.15.0, run by `make lint` through `go run` so it is always built with the installed Go. v2.12.2 could not lint under Go 1.27 (its `golang.org/x/tools` could not read Go 1.27 export data), which is why rc.3 pinned lint and generation to Go 1.26.11; that pin is gone. `.golangci.yml` disables `exhaustruct_v5` as well as the deprecated `exhaustruct`. CI lints on Go 1.26.x and stable.
- RPC failures are returned as errors where rc.3 read them as a negative answer. `Client.WritableResolver` no longer treats a failed ERC-165 probe as "unsupported", which could classify a resolver as Unknown and writable. `v1.BaseRegistrar.PriorAuctionContract` no longer reads any error as "no prior registrar". `v1.Resolver.ABI` no longer returns `""` for any failed call. A revert keeps its old meaning in all three. `v1.Resolver.ABI` also refuses a zlib record that decompresses beyond 1 MiB. `MigrationStatus` returns an error for a `.eth` registry status other than AVAILABLE, RESERVED or REGISTERED. v1 controller and auction-registrar errors wrap their cause.

## [5.0.0-rc.3] - 2026-11-28

- **Breaking:** `ContenthashToString` prints the form the ENS app and ensjs show: `ipfs://<CIDv1 base32>`, `ipns://<CIDv1 base36>`, `bzz://`, `onion://`, `onion3://`, `sia://`, `ar://`, `adnl://`, `tonstorage://` (rc.2 printed `/ipfs/<base36>` and `/ipns/…`). `StringToContenthash` stores IPNS names as CIDv1 `libp2p-key`, rejects DNSLink-style IPNS names, accepts base58 peer IDs and adds Arweave, ADNL and TON Storage; the `/ipfs/` and `/ipns/` input forms still parse. Errors wrap `ErrInvalidContenthash`. A legacy inlined DNSLink record decodes to `ipns://<name>` (as in ensjs) but cannot be encoded again.
- **Breaking:** `v1.Client.Name` requires a second-level `.eth` name and `v1.NewName` a second-level name; deeper names return `v1.ErrNotSecondLevel`, including for the registry-only methods (`SetController`, `CreateSubdomain`, `SetResolverAddress`) that rc.2 allowed; use `v1.Registry` for subnames. rc.2 bound `foo.bar.eth` to the registrar token of `foo.eth`.
- Mainnet `UserRegistryImpl` updated to `0x3269…e2df` (see Security); contracts-v2 pinned at `post-audit-2` `b2a640de`. In registries deployed from it `ROLE_RENEW` is checked on the registry root only (contracts-v2 #505).
- `IsENSv2` and `v2.Registry.Implementation` / `IsAffected` return RPC failures as errors; rc.2 reported them as "not v2" and "not affected".
- A failed `GRACE_PERIOD` or `Registrar.Constants` read is no longer cached for the life of the client.
- `Registrar.WaitForCommitment` polls a commitment that is not visible yet for up to a minute, and `Register` re-reads it twice (about four seconds), so load-balanced RPCs no longer produce a spurious `ErrNoCommitment` right after the commit. A commitment that was never made or was already consumed now takes that long to report; bound `ctx` to fail sooner.
- `PlanCreateSubname` with `Overwrite` only updates the fields that are set and skips unchanged ones; rc.2 always sent `setSubregistry`, clearing the subregistry when only the resolver was given.
- `v1.ReverseResolver` and its constructors carry `Deprecated:` markers.
- `github.com/wealdtech/go-multicodec` is no longer a dependency, and `github.com/pkg/errors` is no longer imported.
- **Go 1.26 or later is required** (rc.2 accepted 1.25, which is out of upstream support): the patched `go.opentelemetry.io/otel` v1.47.0 and the current `golang.org/x` modules need it.
- Dependencies: go-ethereum v1.17.10 (abigen too; the regenerated v1 bindings skip logs whose event signature does not match), `golang.org/x/crypto` v0.59.0, `golang.org/x/net` v0.63.0, go-cid v0.6.2, go-multibase v0.3.0, go-multihash v0.3.0. Indirect dependencies raised past known vulnerabilities: `klauspost/compress` v1.20.5, `pion/dtls/v3` v3.1.5, `pion/stun/v3` v3.1.7, `go.opentelemetry.io/otel/trace` v1.47.0, and `gorilla/websocket` at the untagged commit that fixes GO-2026-6278 (no release carries the fix yet). CI runs `govulncheck`.

## [5.0.0-rc.2] - 2026-11-18

Covers rc.1 and rc.2, compared with v4.0.0. Later candidates amended some entries. Much of the API named here was replaced in rc.5.

### Added

- `ens.Client`: `NewClient(ctx, backend, opts...)` resolves the chain configuration once (`WithChainConfig`, `WithChainID`, `WithUniversalResolver`, `WithGatewayURLs`, `WithHTTPClient`, `WithMaxHops`) and exposes every version-agnostic read: `ResolveAddress`, `MultiAddress`, `HasAddr`, `Text`, `Contenthash`, `ContenthashString`, `PubKey`, `ABI`, `ABIJSON`, `InterfaceImplementer`, `NameRecord`, `Data`, batched `Records` (one `multicall` round trip), `Reverse`, `ReverseResolve`, `ReverseResolveCoin`, `Format`, `FormatCoin`, `FindResolver`, `WritableResolver`, `Owner`, `NearestOwner`, `MigrationStatus`, `IsENSv2`, `Send`, `Simulate`, `ExplainFailedTx`.
- `ens.ChainConfig` with baked-in tables for Ethereum mainnet and Sepolia (`MainnetConfig`, `SepoliaConfig`, `ConfigForChain`), covering the v2 deployment, the v1 contracts still in use and the accepted payment tokens. A test pins every address to the vendored deployment artifacts.
- `ens.Call`: every write in `v1` and `v2` has a `Build*` twin that returns the unsigned call for batching, multisigs or offline signing.
- ENSIP-19 helpers: `CoinTypeDefault`, `EVMCoinType`, `IsEVMCoinType`, `ChainIDFromCoinType`, `ReverseName`; `DNSDecode`.
- `ens.MigrationStatus` reports where a `.eth` name stands in the v1 to v2 migration (`V1Reserved`, `V1ReservedGrace`, `MigratedFromV1`, `NativeV2`, `V2Expired`, `Available`, `Unknown`) including the v1 owner, NameWrapper fuses and whether the name is locked.
- Typed Universal Resolver errors for the v2 custom errors: `DNSDecodingFailedError`, `DNSEncodingFailedError`, `LabelIsEmptyError`, `LabelTooLongError`, `InvalidBatchGatewayResponseError`, `UnsafeBatchGatewayResponseError`, `OffsetOutOfBoundsError`, `NormalizationChangedNameError`, `PrimaryNameNotNormalizedError`, `RegistryRevertError` (`ResolutionError`, a registry reverting during a tree walk), `InvalidOffchainLookupError`; `ResolverRevertError` and `RegistryRevertError` unwrap to the decoded inner error. Sentinels `ErrUnsupportedProfile`, `ErrNoPrimaryName`, `ErrLabelTooLong`, `ErrEmptyLabel`, `ErrNotConfigured`, `ErrNot2LD`, `ErrNotENSv2`, and the registrar sentinels shared by `v1` and `v2`.
- `v2` package: `Client`; `Registry` (reads, writes, roles, safe and unsafe transfers, events) for root, `.eth`, user and wrapper registries; `Registrar` (commit and reveal with a locally computed, contract-verified commitment hash, ERC-20 pricing, client-side pre-flight for the commitment window, availability, allowance and balance); `RenewerV1`, the `Renewer` interface and state-routed `Client.Renew` / `RenewBatch`; `Oracle`; `ERC20` with `CheckPayment`, `ApprovePayment`, `EnsureAllowance`, `FormatPrice`; `PermissionedResolver` (DNS-name keyed setters, `SetRecords`, `Multicall`, record linking, root and scoped roles); `PublicResolverV2`; `Factory` with `DeployPermissionedResolver` and `DeployUserRegistry`; `UniversalHelper`; `ReverseAdapters` and `SetPrimaryNameWithPermissionedResolver`; `PlanCreateSubname` / `ExecutePlan` / `CreateSubname`; a thin `Name` handle; `Role`, `Roles`, `SetterScope` and the registry and resolver role constants; `LabelID`, `CanonicalID`, `WithVersion`, `VersionOf`, `SameName`; `DecodeRevert` with typed errors for every registrar, registry, access-control, resolver, factory and adapter custom error.
- `v1` package: `Client`, `NameWrapper` reads with a `Fuses` type, `DefaultReverseRegistrar`, `NewBaseRegistrarAt`.
- Bindings generated with abigen `--v2` under `contracts/v2`, vendored from `ensdomains/contracts-v2` at a pinned revision by `internal/cmd/vendorabi`, with `make check-generated` in CI.
- An in-process simulated chain (`internal/simchain`) that deploys the real v2 bytecode so the whole write path is tested offline by `go test -short`.
- Live tests against mainnet and Sepolia and a nightly Sepolia workflow. The canonical Universal Resolver serves v2 on both chains, so the nightly cutover watch is gone. Mainnet went live on v2 on 2026-10-26; the tables track the 2026-10-18, 2026-10-26 and later ad-hoc contract replacements (contracts-v2 `post-audit-2`).
- `v2.UnemancipatedRoles`, the roles that reach a name; `Registry.CheckTransfer` applies the relaxed safe-transfer rule of registries deployed after 2026-10-26 and also reports the strict one the mainnet root and `.eth` registries keep.

### Security

- The baked-in mainnet `UserRegistryImpl` is the implementation deployed on 2026-11-17 (contracts-v2 #506, which forbids nested upgrades); Sepolia's is the 2026-11-11 one. Both carry the upstream security fixes (contracts-v2 `v1.0.1`, advisories GHSA-67r7-3h9v-xpwx and GHSA-m38m-f6mf-qm3f). `ChainConfig.AffectedUserRegistryImpls` lists the implementations those advisories affect, `v2.Registry.Implementation` / `IsAffected` detect them, and `PlanCreateSubname` returns `ErrRegistryAffected` rather than register into such a registry. `ChainConfig.SupersededUserRegistryImpls` and `Registry.IsSuperseded` cover implementations that were replaced but are not on the affected list (mainnet `0x8601…25cb`); those are not refused, but they lack the nested-upgrade guard, so an account holding `ROLE_UPGRADE` on such a registry can still tamper with it. `PlanCreateSubname` also checks a registry that already exists at its predicted address before attaching it.
- `v2.Registry.Implementation` reads the proxy's ERC-1967 implementation slot instead of asking the `VerifiableFactory`, so it works for proxies from any factory and does not rely on the factory's `verifyContract` answer (GHSA-gfm5-ccc7-cvf9). The slot does not prove where a contract came from; use `Factory.VerifyContract` for that. Backends without `StorageAt` fall back to the factory and get `ErrImplementationUnknown` for contracts it does not recognise.
- Reverts from every v2 write are decoded into typed errors before gas estimation, and `Registrar.Register` refuses to send when the commitment window, availability, allowance or balance would make the transaction fail.

### Fixed

- `v1.ETHController`, `v1.NewName` and `v1.Client.Controller` bind the legacy v1 controller (`ChainConfig.V1.LegacyETHRegistrarController`), whose ABI they speak. In v5.0.0-rc.1 they bound the wrapped controller, which rejects the legacy `makeCommitment` and `register`.
- `v1.Client.Name` uses the client's chain configuration instead of rediscovering contracts from the backend.
- `v1.NameWrapper.IsWrapped` asks the contract, which also checks registry custody, instead of inferring it from the token owner.
- `Client.WritableResolver` follows CCIP-Read when unwrapping a composite resolver and returns the error when unwrapping fails, instead of reporting the mirror as the underlying resolver.
- `v2.Client.Oracle` no longer caches a failed lookup.
- CI runs every non-short test against mainnet.

### Changed

- **Module path:** `github.com/ensdomains/go-ens/v4` → `github.com/ensdomains/go-ens/v5`.
- **Package layout mirrors ensjs:** the root package is version-agnostic; the v1-era name management (`Name`, `Registry`, `BaseRegistrar`, `ETHController`, `Resolver`, `ReverseRegistrar`, `ReverseResolver`, auction, deed and DNS helpers, `DeriveTokenID`) moved unchanged to the `v1` package, and bindings moved from `contracts/<pkg>` to `contracts/v1/<pkg>`.
- `Resolve`, `ReverseResolve` and `Format` remain as package-level shortcuts and construct a throwaway `Client`.
- `ReverseResolve` returns `ErrNoPrimaryName` (message unchanged, `"no resolution"`) instead of an ad-hoc error.
- `DNSEncode` returns `*LabelTooLongError` for labels over 255 bytes instead of substituting a bracketed labelhash, which `UniversalResolverV2` cannot decode.
- `NewUniversalResolver` keeps its signature; `Parameter` is now an alias of `Option`, and `WithAddress` also skips the chain-ID probe. The binding is regenerated from `UniversalResolverV2`, adding `FindResolver`, `IsENSv2`, `ResolveDNS` and gateway overrides.
- `UnknownChainError.ChainID` is a `uint64`.
- `v1.NewETHController` takes the controller address from the chain configuration instead of the `.eth` resolver's interface-implementer record, which stops working once the ENS DAO repoints that resolver at the v2 mirror. `v1.NewName` no longer calls `IsValid`.
- `v1.Name` and `v1.ReverseResolver` are deprecated: v1 registration and renewal stop working at migration phase 3, and direct `name(bytes32)` reads fail against a `PermissionedResolver`.
- `make lint` runs golangci-lint v2.15.0 through `go run`, so it is built by the installed Go and works on Go 1.26 and 1.27; `make generate` needs no toolchain pin either.

### Removed

- `github.com/pkg/errors` dependency.
- `contracts/universalresolver` (the two-function v1 ABI); use `contracts/v2/universalresolver`.
- The `ur.integration-tests.eth` wildcard fixtures that depended on the legacy resolver's caller address.

## [4.0.0] - 2026-08-17

First release of the ENS-maintained Go library. Package-level **reads** go through the [Universal Resolver](https://docs.ens.domains/web/ensv2-readiness/), so ENSIP-10 wildcards and ERC-3668 CCIP-Read work. Write and management APIs are unchanged.

This is a breaking major version relative to [v3.6.0](https://github.com/ensdomains/go-ens/releases/tag/v3.6.0).

### Added

- Universal Resolver client (`NewUniversalResolver`) bound to the canonical proxy `0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe` on Ethereum mainnet and Sepolia.
- Functional options: `WithAddress`, `WithHTTPClient`, `WithMaxHops`.
- `UniversalResolver` read helpers: `Resolve`, `ResolveAddress`, `Reverse`, `Text`, `Contenthash`, `MultiAddress`.
- `ccipread` package: ERC-3668 client that follows `OffchainLookup` reverts (GET `{data}`/`{sender}` or POST JSON), with a 4-hop cap aligned with viem/ethers.
- Typed Universal Resolver errors: `ResolverNotFoundError`, `ResolverNotContractError`, `UnsupportedResolverProfileError`, `ResolverRevertError`, `EmptyAddressError`, `HTTPGatewayError`, `ReverseAddressMismatchError`, plus sentinels `ErrUnregistered` and `ErrNoAddress`.
- `UnknownChainError` when the default constructor is used on a chain without a known UR deployment.
- `DNSEncode` for the DNS wire format the Universal Resolver expects (ENSIP-10).
- ENSIP-15 normalisation via `github.com/adraffy/go-ens-normalize` (Unicode 17.0.0).
- `CoinTypeETH` (`60`) constant.

### Changed

- **Module path:** `github.com/wealdtech/go-ens/v3` → `github.com/ensdomains/go-ens/v4`.
- **`context.Context` is required** on `Resolve`, `ReverseResolve`, `Format`, `PublicResolverAddress`, `Name.Address`, and `DeriveTokenID`. Cancellation and deadlines flow through CCIP-Read hops.
- `Resolve` / `ReverseResolve` / `Format` / `Name.Address` resolve through the Universal Resolver instead of walking the registry.
- `Normalize`, `NormaliseDomain`, `NameHash`, `LabelHash`, and `DNSEncode` use ENSIP-15. Empty labels, the `XX--` label-extension prefix, mid-label underscores, and whole-script confusables now error. Arabic-Indic digits are no longer folded to ASCII, so some namehashes differ from v3.6.0.
- `DNSEncode` allows labels up to 255 bytes; longer labels are replaced with `[hex(keccak256(label))]`. There is no 255-octet cap on the total encoded name (ENSIP-10). A single trailing dot is trimmed before normalisation.
- Reverse resolution now goes through `UniversalResolver.reverse`, which checks that the primary name forward-resolves back to the queried address. A reverse record that fails that check returns `ReverseAddressMismatchError` instead of the name.
- Minimum Go version is 1.25.0 (required by patched `golang.org/x/crypto` / `golang.org/x/net`).
- `github.com/ethereum/go-ethereum` is 1.17.5 (was 1.14.12 in v3.6.0).

### Fixed

- `Resolver.SetABI` reports an error if closing the zlib writer fails.

### Security

- CCIP-Read gateway URLs (untrusted contract input) are restricted to `http`/`https`.
- Gateway redirects are not followed by default, to block SSRF via `Location`.
- Gateway response bodies are capped at 16 MiB and decoded only when `Content-Type` is JSON.
- Bump `golang.org/x/crypto` to 0.55.0, `golang.org/x/net` to 0.58.0, and `github.com/consensys/gnark-crypto` to 0.18.1.

### Removed

- Travis CI (`.travis.yml`). Tests and lint run on GitHub Actions (`main`).

[5.0.0]: https://github.com/ensdomains/go-ens/compare/v4.0.0...v5.0.0
[5.0.0-rc.5]: https://github.com/ensdomains/go-ens/compare/v5.0.0-rc.4...v5.0.0-rc.5
[5.0.0-rc.4]: https://github.com/ensdomains/go-ens/compare/v5.0.0-rc.3...v5.0.0-rc.4
[5.0.0-rc.3]: https://github.com/ensdomains/go-ens/compare/v5.0.0-rc.2...v5.0.0-rc.3
[5.0.0-rc.2]: https://github.com/ensdomains/go-ens/compare/v4.0.0...v5.0.0-rc.2
[4.0.0]: https://github.com/ensdomains/go-ens/compare/v3.6.0...v4.0.0
