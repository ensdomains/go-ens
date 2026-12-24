# go-ens

[![Tag](https://img.shields.io/github/tag/ensdomains/go-ens.svg)](https://github.com/ensdomains/go-ens/releases/)
[![License](https://img.shields.io/github/license/ensdomains/go-ens.svg)](LICENSE)
[![GoDoc](https://pkg.go.dev/badge/github.com/ensdomains/go-ens/v5.svg)](https://pkg.go.dev/github.com/ensdomains/go-ens/v5)
[![CI](https://github.com/ensdomains/go-ens/actions/workflows/ci.yml/badge.svg)](https://github.com/ensdomains/go-ens/actions/workflows/ci.yml)

Go module for the [Ethereum Name Service](https://ens.domains/), with full support for [ENS v2](docs/ensv2.md).

This is the ENS Go library, the continuation of [`wealdtech/go-ens`](https://github.com/wealdtech/go-ens). Import `github.com/ensdomains/go-ens/v5`. Upgrading: [MIGRATION.md](MIGRATION.md). History: [CHANGELOG.md](CHANGELOG.md).

## Layout

| Package | Purpose |
| --- | --- |
| `github.com/ensdomains/go-ens/v5` | The entry point. `Client` resolves names and reads records through the Universal Resolver; `Name` is a snapshot of one name whose writes go to the right contract whether or not the name has migrated to ENS v2; `Send` and `Execute` sign and submit. |
| `…/v5/names` | Everything that needs no chain access: ENSIP-15 normalisation, namehash, DNS encoding, coin types, reverse names, contenthash. No go-ethereum dependency. |
| `…/v5/registry` | ENS v2 registries: state, roles, token ids, subregistries, the UniversalHelper and the proxy factory. |
| `…/v5/registrar` | `.eth` registration and renewal: the ERC-20 priced `ETHRegistrar`, `ETHRenewerV1` for unmigrated names, the price oracle and payment tokens. |
| `…/v5/resolver` | Writable resolvers: `PermissionedResolver`, `PublicResolverV2` and the reverse adapters. |
| `…/v5/ccipread` | ERC-3668 CCIP-Read client. |

The three contract packages are reached from a client (`c.Registries()`, `c.Registrars()`, `c.Resolvers()`) and never import package `ens`. Generated bindings and the v1 contracts that unmigrated names still live in are internal.

## Install

```sh
go get github.com/ensdomains/go-ens/v5
```

Go 1.26 or later.

## Resolution

```go
client, err := ethclient.Dial("https://mainnet.infura.io/v3/SECRET")
c, err := ens.NewClient(ctx, client) // picks the mainnet or Sepolia configuration from the chain ID

address, err := c.Address(ctx, "vitalik.eth")
name, err := c.PrimaryName(ctx, address)
text, err := c.Text(ctx, "vitalik.eth", "url")
if errors.Is(err, ens.ErrNotSet) {
    // the record is unset; the same sentinel for every single-record read
}

optimism, err := names.EVMCoinType(10)
recs, err := c.Records(ctx, "vitalik.eth", ens.RecordsRequest{ // one round trip
    Texts: []string{"url", "com.twitter"}, Coins: []uint64{names.CoinTypeETH, optimism}, Contenthash: true,
})
```

Every read goes through the ENS Universal Resolver, so ENSIP-10 wildcards and ERC-3668 CCIP-Read names resolve like on-chain ones, and names held in the v1 registry resolve through the v2 mirror.

Reverse lookups for other EVM chains follow ENSIP-19:

```go
base, err := names.EVMCoinType(8453)
name, err := c.PrimaryNameFor(ctx, address.Bytes(), base)
```

`c.At(block)` returns a client whose reads are all made at one block.

## Working with a name

Whether a call works depends on the state of the name, not on which contract generation the caller picked. `Name` reads that state once and routes from it:

```go
n, err := c.Name(ctx, "vitalik.eth") // one snapshot, at one block
n.State()    // ens.StateUnmigrated, StateRegistered, StateGrace or StateAvailable
n.Owner()    // registrant, wrapped owner or v2 token owner, whichever applies
n.Manager()  // who may change the resolver and create subnames
n.Expiry()
n.Resolver()

signer := ens.NewKeySigner(chainID, key)

call, err := n.SetText("url", "https://example.org") // built for the resolver that holds the records
tx, err := c.Send(ctx, signer, call)

plan, err := n.Renew(ctx, signer.Address, 365*24*time.Hour, common.Address{}) // approve if needed, then renew
receipts, err := c.Execute(ctx, signer, plan)
```

| Operation | Unmigrated name | Name held on v2 |
| --- | --- | --- |
| `SetResolver` | v1 registry, or the NameWrapper for a wrapped name | v2 registry |
| `SetAddress`, `SetText`, `SetContenthash` | the name's v1 resolver | its `PermissionedResolver` or `PublicResolverV2` |
| `Transfer` | `BaseRegistrar` (reclaim, then transfer), NameWrapper, or v1 registry | v2 registry safe transfer |
| `CreateSubname` | v1 registry or NameWrapper | deploy and attach a registry if needed, then register |
| `Renew` | `ETHRenewerV1` | `ETHRegistrar` |

Every write returns an unsigned `ens.Call`, or an `ens.Plan` when it takes several transactions; `Send` and `Execute` are the only senders, and a `Call` can equally go to a multisig or an offline signer. An operation with no route for the name's state returns an `*ens.UnsupportedInStateError` (`errors.Is(err, ens.ErrUnsupportedInState)`). A name is a snapshot: call `n.Refresh(ctx)` after changing it.

`c.MigrationStatus` gives the detail behind the state of a `.eth` name (reserved, migrated from v1, registered on v2, wrapped, locked), and `c.SetPrimaryName` builds the primary-name call, which the v1 reverse registrar keeps for every name.

## Registering (v2)

```go
reg := c.Registrars().ETHRegistrar()
me := signer.Address

// A resolver for the name, with its first records set during deployment.
resolvers := c.Resolvers()
predicted, err := c.Registries().Factory().PredictProxyAddress(ctx, me, salt)
setAddr, _ := resolvers.PermissionedResolver(predicted).SetAddress("example.eth", names.CoinTypeETH, me.Bytes())
deploy, resolverAddr, err := resolvers.DeployPermissionedResolver(ctx, me, resolver.DeployResolverParams{Salt: salt, InitCalls: []ens.Call{setAddr}})
tx, err := c.Send(ctx, signer, deploy)

// Commit, wait, approve the price, register.
secret, _ := registrar.NewSecret()
params := registrar.RegistrationParams{Commitment: registrar.Commitment{
    Label: "example", Owner: me, Secret: secret, Resolver: resolverAddr, Duration: 365 * 24 * time.Hour,
}}
commit, hash, err := reg.Commit(params.Commitment)
tx, err = c.Send(ctx, signer, commit)
err = reg.WaitForCommitment(ctx, hash)
price, err := reg.RegisterPrice(ctx, "example", params.Duration, common.Address{})
approval, err := c.Registrars().PlanApproval(ctx, price.Token, me, reg.Address(), price.Total())
_, err = c.Execute(ctx, signer, approval)
err = reg.CheckRegister(ctx, me, params) // typed errors before any gas is spent
register, err := reg.Register(params)
tx, err = c.Send(ctx, signer, register)
```

Registration and renewal are paid in ERC-20 (USDC or DAI on mainnet). `CheckRegister` checks the commitment window, availability, allowance and balance and returns typed errors (`errors.Is(err, registrar.ErrInsufficientAllowance)`, `errors.As(err, &tooNew)` for a `*registrar.CommitmentTooNewError`, …); a revert at `Send`'s gas estimate decodes to the same types. `Send` takes `ens.WithNonce`, `ens.WithGasLimit`, `ens.WithGasFees` and `ens.WithGasPrice`.

Behind a load-balanced RPC endpoint a node can be a block behind the one that mined your last transaction, and so report an approval or commitment as missing. `ens.WithReadYourWrites(retries, interval)` on `NewClient` retries a reverting gas estimate and the failed checks that such a node explains. It is off by default: without it the library never sleeps.

## Other chains

Mainnet and Sepolia tables are built in. For a fork or devnet pass a full configuration:

```go
c, err := ens.NewClient(ctx, client, ens.WithChainConfig(cfg))
```

To bypass the canonical proxy and call `UniversalResolverV2` directly:

```go
cfg := ens.MainnetConfig()
c, err := ens.NewClient(ctx, client, ens.WithUniversalResolver(cfg.V2.UniversalResolverV2))
```

## Development

```sh
make test        # unit tests plus the in-process simulated chain
make test-live   # read tests against mainnet (GO_ENS_TEST_RPC, public fallback)
make lint        # golangci-lint v2.15.0, built with the installed Go
make audit       # fails on untested functions, weak types and layering violations
make generate    # re-vendor ABIs from contracts-v2 and regenerate bindings
```

See [docs/contracts.md](docs/contracts.md) for the binding pipeline and [docs/ensv2.md](docs/ensv2.md) for the ENS v2 model as this library sees it.

## Maintainers

[ENS](https://github.com/ensdomains).

Originally written by Jim McDonald ([@mcdee](https://github.com/mcdee)) at Weald Technology.

## Contribute

Contributions welcome. Please check out [the issues](https://github.com/ensdomains/go-ens/issues).

## License

[Apache-2.0](LICENSE) © 2019 Weald Technology Trading Ltd
