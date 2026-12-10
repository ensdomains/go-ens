# ENS v2 as go-ens sees it

This page explains the on-chain model the `registry`, `registrar` and `resolver` packages wrap and what it means for callers. The authoritative design is the [ENSv2 design doc](http://go.ens.xyz/ensv2) and the [contracts-v2](https://github.com/ensdomains/contracts-v2) repository.

## Registries

ENS v2 replaces the flat v1 registry with one registry contract per name, each responsible for its direct children:

```
RootRegistry  --"eth"-->  ETHRegistry  --"example"-->  example.eth's UserRegistry  --"sub"-->  ...
```

Every registry is an ERC-1155 contract (`PermissionedRegistry`) with one token per child name. For each label it stores a status (`available`, `reserved`, `registered`), an expiry, the latest owner, the child registry ("subregistry") and the resolver. `registry.Registry` wraps all of them; `registry.Client.RootRegistry()` and `ETHRegistry()` are the two well-known ones and `UniversalHelper` walks the tree (`Registries`, `ParentRegistry`, `ExactOwner`).

**Ids.** A name's canonical id is its labelhash with the low 32 bits cleared. The ERC-1155 token id and the access-control resource are that canonical id plus a version in the low 32 bits. The version changes on unregistration, on re-registration and when roles change: on the mainnet root and `.eth` registries on every role change, on registries deployed after 2026-11-11 only when a role in `registry.RegenerationRoles` changes. Either way, a token id you cached can stop resolving to an owner at any time. Key everything by label and fetch `Registry.TokenID` right before a transfer. `registry.LabelID`, `CanonicalID`, `WithVersion`, `VersionOf` and `SameName` implement the arithmetic.

**Roles.** There is no registrant/controller split. The token owner holds roles, one nybble each in a 256-bit bitmap, and delegates them with `GrantRoles`. Each role has an admin role (shifted left by 128 bits) that only the owner can hold. `registry.Roles` is the set type; the constants mirror `RegistryRolesLib`. The `.eth` registrar grants new owners `registry.RegistrationRoles` (set resolver, set subregistry, their admins, and the transfer admin), deliberately not `RoleRenew`: `.eth` names renew only through the registrar.

**Transfers.** `safeTransferFrom` refuses unless the registry is emancipated (no root role can reach registered names), the sender holds the transfer admin role and nobody else holds a role that reaches the name (`registry.UnemancipatedRoles`). The mainnet root and `.eth` registries predate that relaxation and cannot be replaced, so there any other role holder on the name, even one that can only renew, blocks safe transfers; `unsafeTransfer` still works. `Registry.Transfer` runs those checks first and returns `*TransferUnsafeError` or `*TransferDisallowedError`; `UnsafeTransfer` skips the first and third.

**Affected and superseded user registries.** The `UserRegistry` implementation was replaced by a security fix on 2026-11-11 (contracts-v2 `v1.0.1`, advisories GHSA-67r7-3h9v-xpwx and GHSA-m38m-f6mf-qm3f). `ens.ChainConfig.V2.UserRegistryImpl` is the current one; `AffectedUserRegistryImpls` lists the earlier, affected ones. Registries running those cannot upgrade in place: deploy a new registry and copy the names. `Registry.IsAffected` detects them and `PlanCreateSubname` refuses to register into one unless `AllowAffectedRegistry` is set. In the fixed implementation, unregistering a name also clears its resolver and subregistry. On mainnet the implementation was replaced again on 2026-11-17 (contracts-v2 #506) to forbid nested upgrades, and in registries deployed from it `ROLE_RENEW` only works on the registry root (#505). Registries on the mainnet 2026-11-11 implementation are not on the advisories' affected list: they are listed in `SupersededUserRegistryImpls`, reported by `Registry.IsSuperseded`, not refused, and keep working. They do lack the nested-upgrade guard, though: an account holding `ROLE_UPGRADE` on one can upgrade to a malicious implementation inside another upgrade, rewrite storage and restore the implementation slot, after which the registry still reads as superseded rather than affected. Trust such a registry only as far as you trust its upgraders, and deploy new registries from the current implementation.

`Registry.Implementation` reads the proxy's ERC-1967 slot, so it does not depend on which `VerifiableFactory` deployed the proxy and does not rely on the factory's `verifyContract` answer (GHSA-gfm5-ccc7-cvf9). The slot shows what the proxy delegates to, not where the contract came from: any contract can store an address there. Use `Client.VerifyProxy` when provenance matters.

**Factories.** The `VerifiableFactory` was replaced (mainnet 2026-11-19, Sepolia 2026-12-07) by one that checks, after initialising a proxy, that it runs the implementation it was deployed with. `ens.ChainConfig.V2.VerifiableFactory` is the current one and go-ens deploys user registries and permissioned resolvers through it; `LegacyVerifiableFactories` lists the earlier ones. A proxy is only known to the factory that deployed it, so `registry.Client.VerifyProxy` asks each in turn and marks a legacy answer, which is only as trustworthy as the account that deployed the proxy. On mainnet the `WrapperRegistryImpl` and the HCA contracts still deploy through the earlier factory.

## Registration

`ETHRegistrar` keeps commit and reveal. The commitment is `keccak256(abi.encode(label, owner, secret, subregistry, resolver, duration, referrer))`; `registrar.Commitment.Hash` computes it locally and the live tests check it against the contract's pure `makeCommitment`. Registration is paid in ERC-20 through `safeTransferFrom`, so the payer must approve the registrar first. On mainnet the `StandardRentPriceOracle` accepts USDC and DAI; prices are quoted in USD × 1e12 and converted per token (`registrar.Oracle`). A year of a five-plus character name is about 8 USD; three and four character names cost more; expired names carry a premium that starts at 100 million USD and halves daily for 21 days after the 28-day grace period.

`registrar.Registrar.CheckRegister` runs the pre-flight the contract would otherwise revert on: non-zero owner, minimum duration, commitment window, availability, allowance and balance. `registrar.Client.RegistrationOpen` reports whether the registrar holds its role on the `.eth` registry; it has on mainnet since the 2026-10-26 go-live.

## Resolvers

Two resolver families exist under v2:

- **`PermissionedResolver`** (one proxy per owner, deployed through `VerifiableFactory`): setters take the DNS-encoded name, so one resolver serves any number of names, and writes are authorised by roles on the resolver, not by name ownership. It has no direct getters; it answers only through `resolve(bytes,bytes)`, which the Universal Resolver calls. It does not implement `pubkey`, DNS records or `zonehash`, and `clearRecords` is replaced by linking a name to record 0. `resolver.PermissionedResolver` wraps it; `resolver.Client.DeployPermissionedResolver` deploys one, optionally with initial records set inside `initialize`.
- **`PublicResolverV2`** (shared, node-keyed, v1-compatible): serves wrapped v1 names migrated with `CANNOT_SET_RESOLVER`. Authorisation goes through the v1 NameWrapper's knowledge of the name plus the v2 owner.

Two read-only mirrors also appear: `ENSV1Resolver` (the resolver the v2 tree points at for names still held in v1) and `ENSV2Resolver` (installed in the v1 registry for `.eth`, so v1 clients reach v2 names). `ens.Client.WritableResolver` unwraps them with `ICompositeResolver.getResolver` and reports the family of the contract that holds the records.

## Resolution

`UniversalResolverV2` keeps the `resolve(bytes,bytes)` and `reverse(bytes,uint256)` entry points of the v1 resolver, walks the v2 tree, enforces ENSIP-10 and follows CCIP-Read through a batch gateway. It does not normalise names; go-ens normalises (ENSIP-15) and DNS-encodes on the client. Labels over 255 bytes cannot be encoded for v2, so `DNSEncode` errors on them.

The canonical proxy `0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe` serves `UniversalResolverV2` on mainnet and Sepolia since the go-live. `Client.IsENSv2` reports it; `WithUniversalResolver(cfg.V2.UniversalResolverV2)` bypasses the proxy.

## Reverse resolution

Primary names stay in the v1 reverse registrars (`addr.reverse`, and `default.reverse` for ENSIP-19 defaults); the v2 root registers `reverse` with `ENSV1Resolver` so lookups mirror into v1. The `reverse` call checks that the name resolves forward to the queried address and reverts `ReverseAddressMismatch` otherwise. `names.EVMCoinType` maps a chain id to its ENSIP-19 coin type and `names.ReverseName` builds the reverse name.

Writes: an externally owned account calls the v1 reverse registrar, which `ens.Client.SetPrimaryName` builds. Contracts use the v2 adapters (`resolver.ReverseAdapters`), authorised as controllers of the v1 registrars since the go-live; `ens.Client.PlanPrimaryName` claims the reverse node with a `PermissionedResolver` and stores the name there.

## Migration of v1 names

Every active v1 `.eth` name was reserved in the `.eth` registry before the cutover with the v1 expiry plus a bonus period and `ENSV1Resolver` as resolver. `ens.Client.MigrationStatus` reads the state:

| State | Meaning |
| --- | --- |
| `V1Reserved` | Unmigrated. Owner in `BaseRegistrar` or `NameWrapper`; renews through `ETHRenewerV1` (`ens.Name.Renew` routes there). |
| `V1ReservedGrace` | Reservation lapsed less than the grace period ago; only its v1 owner can still act. |
| `MigratedFromV1` | Registered on v2 with the `WAS_RESERVED` role. |
| `NativeV2` | Registered directly on v2. |
| `V2Expired` | A v2 registration lapsed; its owner may renew within the grace period. |
| `Available` | Registrable. |
| `Unknown` | The v2 registry never saw the label. |

For a reserved name the reservation's expiry is not the v1 registration's. For the mainnet names sampled on 2026-12-09 it ran 62 days later. `MigrationStatus.V1Expiry` is the registrar's date, and it is the one `ens.Name.Expiry` reports for an unmigrated name; once it passes, the name is in its grace period and can only be renewed.

`ens.Name` routes writes by state. A name in `V1Reserved` is written through the v1 registry, `BaseRegistrar` and NameWrapper; a name in `MigratedFromV1` or `NativeV2` through the v2 registry and its resolver. A migrated name that still points at a v1 resolver cannot have records written until it is given a new resolver: the v1 resolver asks the v1 registry who the owner is.

Transfer-based migration (sending the v1 token to the migration controllers, or batching through `MigrationHelper`) is planned for v5.1. `ens.Name.Wrapped` and `Locked` already report whether a wrapped name is locked, which decides the controller it will go through.

## What is gone from v1

The v1 controllers were removed from the `BaseRegistrar` at migration phase 3, so v1 registration and renewal no longer work and this module does not offer them. The auction registrar, deeds and DNS claiming through the v1 `DNSRegistrar` are retired too. DNS names resolve under v2 through `DNSTLDResolver` with no claim step. What remains of v1 is what unmigrated names need, and it sits behind `ens.Name`.
