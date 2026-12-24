# Migration guides

- [v4 to v5](#migrating-from-v4-to-v5): ENS v2 support, `Client`, `Name`, unsigned calls.
- [v3 to v4](#migrating-from-v3-to-v4): Universal Resolver reads, `context.Context`, ENSIP-15.

# Migrating from v4 to v5

This guide covers upgrading from [v4.0.0](https://github.com/ensdomains/go-ens/releases/tag/v4.0.0) (`github.com/ensdomains/go-ens/v4`) to `github.com/ensdomains/go-ens/v5`.

v5 is a breaking major version. It adds [ENS v2](docs/ensv2.md) and is organised around names instead of contracts: you ask for a name, and the library works out which contracts hold it. The v4 per-contract types (`Registry`, `BaseRegistrar`, `ETHController`, `Resolver`, `ReverseRegistrar`, …) are gone. If you are coming from v5.0.0-rc.4 or earlier, see [From v5.0.0-rc.4](#from-v500-rc4) at the end of this section. v5.0.0 has the same API as rc.5.

## 1. Change the module path

```sh
go get github.com/ensdomains/go-ens/v5
```

```go
import (
    ens "github.com/ensdomains/go-ens/v5"
    "github.com/ensdomains/go-ens/v5/names"     // normalisation, hashing, coin types
    "github.com/ensdomains/go-ens/v5/registrar" // only for registration and renewal details
)
```

Go 1.26.0 or later is required.

## 2. Hold a `Client`

There are no package-level shortcuts. Build one client and keep it:

```go
c, err := ens.NewClient(ctx, backend)          // probes the chain ID, picks mainnet or Sepolia
addr, err := c.Address(ctx, "vitalik.eth")
name, err := c.PrimaryName(ctx, addr)
recs, err := c.Records(ctx, "vitalik.eth", ens.RecordsRequest{Texts: []string{"url"}, Coins: []uint64{60}})
```

`backend` must be an `ens.Backend`: `bind.ContractBackend` plus `ChainID`, `StorageAt` and `TransactionReceipt`. `*ethclient.Client` and the simulated backend are. A wrapper must embed the concrete client or `ens.Backend`.

Options: `WithChainConfig` and `WithChainID` skip the probe, `WithUniversalResolver` overrides the resolver address, `WithGatewayURLs`, `WithHTTPClient` and `WithMaxHops` tune CCIP-Read, and `WithReadYourWrites` tolerates a lagging RPC node.

## 3. Where every v4 symbol went

| v4 | v5 |
| --- | --- |
| `Resolve(ctx, backend, name)` | `Client.Address(ctx, name)`. A literal address is no longer accepted as input; check with `common.IsHexAddress` first. |
| `ReverseResolve`, `Format` | `Client.PrimaryName`, `Client.PrimaryNameFor` (other coin types). `Format` is removed: fall back to `address.Hex()` on `ErrNotSet` yourself. |
| `NewUniversalResolver`, `UniversalResolver`, `Parameter`, `WithAddress`, `WithGateways` | the same reads are methods of `Client`; `WithUniversalResolver`, `WithGatewayURLs` |
| `ErrNoAddress`, an empty string or nil from an unset record | `ErrNotSet`, from every `Client` method that fetches one record or primary name |
| `ErrUnregistered` and the typed Universal Resolver errors | unchanged, plus nine more; all messages start with `ens: ` |
| `Normalize`, `NameHash`, `LabelHash`, `DNSEncode`, `StringToContenthash`, `ContenthashToString`, `CoinTypeETH` | package `names`. `names.EVMCoinType` returns an error for a chain ID it cannot encode; `LabelHash` rejects a dotted name; `DNSEncode` errors on labels over 255 bytes. |
| `NormaliseDomain`, `NormaliseDomainStrict`, `Tld`, `Domain`, `DomainPart`, `DomainLevel`, `UnqualifiedName`, `UnknownAddress` | removed; use `names.Normalize` and `strings` |
| `Name`, `NewName`: owner, expiry, resolver | `Client.Name(ctx, name)`, then `Owner`, `Manager`, `Expiry`, `Resolver`, `State` |
| `Name.SetResolverAddress`, `Registry.SetResolver` | `Name.SetResolver` |
| `Resolver.SetAddress`, `SetText`, `SetContenthash` | `Name.SetAddress`, `Name.SetText`, `Name.SetContenthash` |
| `Name.Transfer`, `BaseRegistrar.Reclaim`, `SetOwner` | `Name.Transfer` |
| `Name.CreateSubdomain`, `Registry.SetSubdomainOwner` | `Name.CreateSubname` |
| `Name.ExtendRegistration`, `Name.RentCost` | `Name.Renew`; prices from `Client.Registrars()` |
| `Name.RegisterStageOne`, `RegisterStageTwo`, `ETHController` | `Client.Registrars().ETHRegistrar()`: `Commit`, `CheckRegister`, `Register`. The v1 controllers no longer register. |
| `ReverseRegistrar.SetName` | `Client.SetPrimaryName`, `Client.SetDefaultPrimaryName` |
| `Resolver` reads | `Client.Text`, `Contenthash`, `MultiAddress`, `PubKey`, `ABI`, `InterfaceImplementer`, `Data`, `Records` |
| `AuctionRegistrar`, `Deed`, `DNSRegistrar`, `DNSResolver`, `DNSSECOracle`, `ReverseResolver`, `DeriveTokenID` | removed: retired contracts. DNS names resolve through `Client`. |
| `*bind.TransactOpts` on every write | writes return an unsigned `ens.Call` or `ens.Plan`; `Client.Send(ctx, signer, call)` and `Client.Execute(ctx, signer, plan)` send them. `ens.NewKeySigner` replaces `util.KeySigner`. |
| `contracts/<pkg>`, `util` | internal, removed |
| `ccipread.*` | unchanged |

## 4. Behaviour changes to check

- **Unset records are errors.** `Text`, `Contenthash`, `PrimaryName` and the other `Client` methods that fetch one record or primary name return `ErrNotSet` instead of a zero value. `Records` leaves unset entries out of its maps, and `HasAddr` returns false. Direct reads on `resolver.PublicResolverV2` return zero values.
- **Names are snapshots.** `Client.Name` reads the name once, at one block. Its accessors and its routing do not change until you call `Refresh`.
- **Writes do not sign.** Nothing is sent until you call `Send` or `Execute`, and a `Call` can go to a multisig instead.
- The resolver address returned by `Resolve` and `Reverse` is the contract the Universal Resolver called. For names still held in v1 that is a read-only mirror. `Name.Resolver` is the name's own resolver, and the `Name` setters write to it.
- `resolve("eth")` has no resolver on v2 (`ErrUnregistered`).
- `PubKey`, DNS records and `zonehash` are not implemented by the v2 `PermissionedResolver`; reads surface `ErrUnsupportedProfile`, and so does `HasAddr` on a resolver without that profile.
- Registration and renewal are paid in ERC-20 (USDC or DAI on mainnet), never ETH.
- A name migrated to v2 that still points at a v1 resolver can be read but not written: the v1 resolver asks the v1 registry who the owner is. The `Name` setters return `ErrResolverNotWritable`; set a new resolver first.
- Token ids regenerate when roles change (on the mainnet root and `.eth` registries on every role change; on registries deployed after 2026-11-11 only for roles in `registry.RegenerationRoles`). Key everything by label.
- User registries deployed before 2026-11-11 run an affected implementation (`ChainConfig.AffectedUserRegistryImpls`). Subname plans return `registry.ErrRegistryAffected` for them; deploy a new registry and copy the names.
- Mainnet user registries deployed between 2026-11-11 and 2026-11-17 run an implementation that was replaced but is not on the affected list (`ChainConfig.SupersededUserRegistryImpls`, `Registry.IsSuperseded`). They keep working but lack the nested-upgrade guard.
- `ContenthashString` / `names.ContenthashToString` return `ipfs://<CIDv1 base32>` and `ipns://<CIDv1 base36>`, as the ENS app shows them. v4 returned `/ipfs/<base36>` and `/ipns/…`; compare decoded bytes rather than strings if you stored the old form.

## 5. Migrating writes

```go
signer := ens.NewKeySigner(chainID, key)

// Works for a name on v1 and for a name on v2.
n, err := c.Name(ctx, "example.eth")
call, err := n.SetText("url", "https://example.org")
tx, err := c.Send(ctx, signer, call)

// Renewal: ETHRegistrar for v2 names, ETHRenewerV1 for unmigrated ones.
// The plan approves the price first when the allowance is short.
renew, err := n.Renew(ctx, signer.Address, 365*24*time.Hour, common.Address{})
receipts, err := c.Execute(ctx, signer, renew)

// Transfer and subnames.
transfer, err := n.Transfer(ctx, newOwner)
subname, err := n.CreateSubname(ctx, signer.Address, "sub", friend, resolverAddr)

// Primary name.
primary, err := c.SetPrimaryName("example.eth")
```

An operation the name's state has no route for returns `ens.ErrUnsupportedInState`: nothing but `Renew` works on a name in its grace period, and nothing at all on a name nobody holds. Registration is in the [README](README.md#registering-v2).

## 6. Checklist

- [ ] Import path is `/v5`; `names` imported where you normalise or hash.
- [ ] One `ens.Client` per chain, built once.
- [ ] Reads of a record or primary name handle `ens.ErrNotSet`.
- [ ] Writes go through `Client.Name` and `Send` or `Execute`; no `*bind.TransactOpts`.
- [ ] Code keyed on v2 token ids is keyed on labels instead.
- [ ] Payment is an ERC-20 approval plus the call, not ETH value.

## From v5.0.0-rc.4

The release candidates up to rc.4 split the API by contract generation (`v1`, `v2`). That split is gone:

| rc.4 | v5.0.0 |
| --- | --- |
| `v2.NewClient(c)` | `c.Registries()`, `c.Registrars()`, `c.Resolvers()` |
| `v2.Registry`, roles, token ids, `Factory`, `UniversalHelper`, `PlanCreateSubname` | package `registry` |
| `v2.Registrar`, `RenewerV1`, `Oracle`, `ERC20`, payment checks, `Renew` | package `registrar` |
| `v2.PermissionedResolver`, `PublicResolverV2`, `ReverseAdapters`, `DeployPermissionedResolver` | package `resolver` |
| `v2.Name`, `v1.Name` | `ens.Name` |
| `v1.*` | removed; what unmigrated names need is behind `ens.Name` |
| `X(opts, …)` and `BuildX(…)` | `X(…)` returns the call; send it with `Client.Send` |
| `v2.SetterScope{Kind: …}` | `resolver.TextScope`, `AddressScope`, `DataScope`, `ABIScope`, `InterfaceScope` |
| zero `Expiry` meaning "never" | `registry.NoExpiry` |
| `ResolveAddress`, `ReverseResolve` | `Address`, `PrimaryName` |
| `ChainConfig.V1.LegacyETHRegistrarController`, `BulkRenewal`, `DNSRegistrar`, `DNSSECImpl` | removed: retired contracts |
| `Registry.ParseTokenRegenerated` returning `[]TokenRegenerated` | returns `([]TokenRegenerated, error)`: a log of the event that does not decode is an error |
| `MigrationStatus.Fuses` as `uint32` | `ens.Fuses`; test it with `Has(ens.FuseCannotUnwrap)` and the other `Fuse` constants |

# Migrating from v3 to v4

This guide covers upgrading from [v3.6.0](https://github.com/ensdomains/go-ens/releases/tag/v3.6.0) (`github.com/wealdtech/go-ens/v3`) to `github.com/ensdomains/go-ens/v4`.

v4 is a breaking major version. The write/management surface is the same; **name reads** now go through the ENS [Universal Resolver](https://docs.ens.domains/web/ensv2-readiness/), take a `context.Context`, and normalise names with [ENSIP-15](https://docs.ens.domains/ensip/15).

Stay on v3 if you need the old registry-walking resolver lookup and do not want wildcards, CCIP-Read, or ENSIP-15.

## 1. Change the module path

```sh
go get github.com/ensdomains/go-ens/v4
```

```go
// v3
import ens "github.com/wealdtech/go-ens/v3"

// v4
import ens "github.com/ensdomains/go-ens/v4"
```

Go 1.25.0 or later is required.

This module depends on `github.com/ethereum/go-ethereum` v1.17.5. If your project still pins geth 1.14.x, `go get` will pull 1.17; `accounts/abi/bind` v1 still works but is deprecated upstream.

## 2. Pass a context into every public read

These signatures now take `ctx` as the first argument:


| Function                | v3                   | v4                        |
| ----------------------- | -------------------- | ------------------------- |
| `Resolve`               | `(backend, input)`   | `(ctx, backend, input)`   |
| `ReverseResolve`        | `(backend, address)` | `(ctx, backend, address)` |
| `Format`                | `(backend, address)` | `(ctx, backend, address)` |
| `PublicResolverAddress` | `(backend)`          | `(ctx, backend)`          |
| `Name.Address`          | `(coinType)`         | `(ctx, coinType)`         |
| `DeriveTokenID`         | `(backend, domain)`  | `(ctx, backend, domain)`  |


```go
ctx := context.Background()

address, err := ens.Resolve(ctx, client, "ethereum.eth")
name, err := ens.ReverseResolve(ctx, client, address)
fmt.Println(ens.Format(ctx, client, address))

n, err := ens.NewName(client, "mydomain.eth")
addr, err := n.Address(ctx, ens.CoinTypeETH)
```

`ctx` is honoured for cancellation and deadlines, including HTTP hops during CCIP-Read. Prefer a request-scoped deadline over `context.Background()` in servers.

Constructors such as `NewName`, `NewResolver`, and `NewRegistry`, and all write methods (`SetAddress`, `SetText`, registration, …), are unchanged and still do not take a context.

## 3. Reads go through the Universal Resolver

`Resolve`, `ReverseResolve`, `Format`, and `Name.Address` no longer walk the registry to find a resolver and call it. They call the Universal Resolver at:

```
0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe
```

That proxy is deployed by the ENS DAO on **Ethereum mainnet (1)** and **Sepolia (11155111)**. The result:

- ENSIP-10 wildcard names resolve.
- ERC-3668 CCIP-Read (offchain / L2) names resolve.
- Reverse resolution requires a **primary name**: the reverse record must forward-resolve back to the same address.

### `Resolver` is still the v3 object

`Resolver.Address`, `Resolver.Text`, `Resolver.Contenthash`, and `Resolver.MultiAddress` call the bound resolver contract directly. They do **not** follow wildcards or CCIP-Read.


| Want…                                                          | Use                                                       |
| -------------------------------------------------------------- | --------------------------------------------------------- |
| Address of any name, including wildcard / CCIP-Read            | `ens.Resolve` or `Name.Address`                           |
| Text / contenthash / multicoin addr with wildcards / CCIP-Read | `UniversalResolver.Text` / `Contenthash` / `MultiAddress` |
| Set records, or read a resolver you already hold               | `Resolver`                                                |


```go
// Wildcard- and CCIP-aware (v4 default).
addr, err := ens.Resolve(ctx, client, "foo.example.eth")

// Legacy on-chain read of one resolver. Offchain names will not resolve here.
r, err := ens.NewResolver(client, "foo.example.eth")
onchain, err := r.Address()
```

### Other chains, forks, and custom deployments

`NewUniversalResolver` checks the backend chain ID when you bind to the canonical address. Unknown chains return `*UnknownChainError`. Pass `WithAddress` to skip the guardrail:

```go
ur, err := ens.NewUniversalResolver(ctx, client,
    ens.WithAddress(customUR),
    ens.WithHTTPClient(httpClient), // optional
    ens.WithMaxHops(4),             // optional; default 4
)
addr, err := ur.ResolveAddress(ctx, "foo.eth")
```

### RPC requirements

CCIP-Read needs the JSON-RPC `data` field on revert responses. Some providers strip it; if offchain names fail with a generic revert and no `OffchainLookup`, switch endpoint. The test default (`https://ethereum.publicnode.com`) surfaces revert data. Override in tests with `GO_ENS_TEST_RPC`.

Live-RPC tests skip under `go test -short`.

## 4. Handle the new errors

v3 returned plain `errors.New("unregistered name")` / `"no resolution"` strings. v4 still produces those messages in the common cases, but the concrete types changed. Prefer `errors.Is` / `errors.As`:

```go
addr, err := ens.Resolve(ctx, client, name)
switch {
case errors.Is(err, ens.ErrUnregistered):
    // no resolver anywhere up the name
case errors.Is(err, ens.ErrNoAddress):
    // resolver exists, address record missing or zero
default:
    var mismatch *ens.ReverseAddressMismatchError
    var httpErr *ens.HTTPGatewayError
    var unknown *ens.UnknownChainError
    _ = mismatch
    _ = httpErr
    _ = unknown
}
```


| Situation                                            | v3                                    | v4                                                  |
| ---------------------------------------------------- | ------------------------------------- | --------------------------------------------------- |
| No resolver                                          | `"unregistered name"`                 | `*ResolverNotFoundError` wrapping `ErrUnregistered` |
| Empty / zero address                                 | often zero address or a generic error | `ErrNoAddress` / `*EmptyAddressError`               |
| Reverse name does not forward-resolve to the address | returned the name                     | `*ReverseAddressMismatchError`                      |
| CCIP-Read gateway HTTP error                         | n/a                                   | `*HTTPGatewayError` or `ccipread.GatewayHTTPError`  |
| Resolver reverted                                    | raw RPC error                         | `*ResolverRevertError`                              |
| Resolver has no code                                 | `"no resolver"`                       | `*ResolverNotContractError`                         |
| Profile not implemented                              | raw revert                            | `*UnsupportedResolverProfileError`                  |


`ReverseResolve` still returns `"no resolution"` when the Universal Resolver succeeds with an empty name.

## 5. ENSIP-15 normalisation

`Normalize`, `NormaliseDomain`, `NameHash`, `LabelHash`, and `DNSEncode` use [ENSIP-15](https://docs.ens.domains/ensip/15) (`github.com/adraffy/go-ens-normalize`). v3 used `golang.org/x/net/idna` with `MapForLookup`, which let through names the on-chain Universal Resolver rejects.

These now **error** (they did not in v3):

- Empty labels: `.eth`, `foo..eth`, `foo.eth.` (via `Normalize` / `NameHash`)
- `XX--` label-extension prefix: `te--st.eth`
- Underscores **inside** a label: `a_b.eth` (`_foo.eth` is still valid)
- Whole-script confusables (for example Cyrillic mimicking Latin)

Arabic-Indic digits are **not** folded to ASCII. `۰۱۲۳۷۸۹.eth` is a different namehash than in v3.

`NormaliseDomainStrict` is unchanged: it is still IDNA with `StrictDomainName=true` (DNS-strict, no underscores). It is **not** ENSIP-15. Use it only when publishing to a DNS-backed registrar.

`DNSEncode` (used by the Universal Resolver) trims a **single** trailing dot before ENSIP-15, so DNS-style `"foo.eth."` still encodes. `Normalize("foo.eth.")` itself still errors.

`NormaliseDomain` still preserves a leading `*.` wildcard prefix.

If you persist namehashes, re-hash any names that contain Arabic-Indic digits or that v3 accepted and v4 rejects.

## 6. What did not change

- Registration, renewals, transfers, controller, subdomains.
- `Resolver.SetAddress` / `SetText` / `SetABI` / `SetContenthash` / `SetMultiAddress` / `SetPubKey`.
- `Registry`, `BaseRegistrar`, `ETHController`, `ReverseRegistrar`, auction/DNS registrar helpers.
- `NewName` (still no context).
- Contenthash encode/decode, token ID derivation logic (aside from the new `ctx` and the fact that `DeriveTokenID` now resolves through the UR).

## 7. Checklist

1. `go get github.com/ensdomains/go-ens/v4` and rewrite imports.
2. Thread `context.Context` into the six read functions above.
3. Use `ens.Resolve` / `Name.Address` / `UniversalResolver` for wildcard and CCIP-Read names; keep `Resolver` for writes.
4. Switch string-matched errors to `errors.Is` / `errors.As`.
5. Re-run anything that hashes or validates names; expect ENSIP-15 rejections and a few hash changes.
6. Confirm the RPC surfaces revert `data`, or CCIP-Read names will fail.
