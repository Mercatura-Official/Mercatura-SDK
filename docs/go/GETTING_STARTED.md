# Mercatura Go SDK developer guide

Use development version `1.0.0-dev` with pinned Core1.0.4
(`a2e485bfa85c621a9dbace3e6a587544ac3fafdd`). This SDK implements independent
Standard PQ and MercaWeave wallets as well as RPC, exchange and merchant workflows.
The qualified Linux environment is Ubuntu 22.04 under WSL2 on x86-64 with Go
1.27.5, GCC 11.4.0 and glibc 2.35. The module declares Go 1.25 as its language
minimum. Toolchain qualification covers Go 1.27.5. For other targets and the
approved limitations, see the [platform qualification matrix](../implementation/sdk11/SDK11_PLATFORM_MATRIX.md).

## Install and consume a checkout

Obtain the authorized SDK checkout and its qualified native installation through
your project access. The module is the `sdk/go` subdirectory, not the repository
root. Use your Go1.27.5 executable, or maintainers' `scripts/sdk10_go.sh`, which
selects the pinned project-private compiler, caches and `GOTOOLCHAIN=local`.
The SDK does not replace system Go or install a toolchain at application runtime.

For an isolated development consumer, replace `/absolute/path` explicitly:

```sh
mkdir mercatura-example
cd mercatura-example
go mod init example.local/mercatura-consumer
go mod edit -require=git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go@v0.0.0
go mod edit -replace=git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go=/absolute/path/Mercatura-SDK/sdk/go
GOTOOLCHAIN=local go build ./...
```

There are no external Go module dependencies. Normal applications do not require
Python, Node, TypeScript, JavaScript subprocesses or hidden helper services.
Maintainer-only cross-language verification uses the accepted reference SDKs.

`CGO_ENABLED=0` supports exact primitives, network/address/public transaction/PSBT
formats, RPC and notification authentication/HTTPS. Native custody and SQLite
opens return `DEPENDENCY_UNAVAILABLE`; a cgo-disabled build cannot persist an
independent wallet, exchange or merchant inbox.

Windows x64 qualifies the Go RPC path with cgo disabled, including application
credentials and certificate verification. Windows cookie credentials fail
closed. The Go native binding, independent wallet custody, and SQLite-backed
wallet, exchange and merchant operations are unsupported on Windows. The
separately qualified limited C DLL does not enable those Go capabilities.

`CGO_ENABLED=1` requires the qualified C compiler and SQLite development headers
and library. The qualified engine is Ubuntu SQLite3.37.2-2ubuntu0.10, public domain;
the SDK's in-repository cgo adapter is MIT. It reuses the accepted schemas and all36
historical migration semantics. No third-party Go SQLite provider is downloaded.

Native wallets additionally require the existing qualified `libmercatura.so.1.0.0`
and its normal shared-library dependencies. The existing installation has11
artifacts and48 C ABI exports. `native.Open` receives the absolute library path;
it verifies the pinned artifact digest, ABI65536 and capability contract. Loading
is explicit, with a sealed verified library snapshot on this Linux baseline.
The application does not find a different cryptographic engine via a helper
language or service. See the [native binding contract](../implementation/sdk10/SDK10_7_NATIVE_BINDING.md)
and [dependency inventory](../implementation/sdk10/SDK10_MODULE_AND_DEPENDENCY_INVENTORY.json).
Do not substitute an arbitrary native binary and call it qualified compatibility.

## First verified RPC connection

The [first-rpc example](../../sdk/go/examples/first-rpc/main.go) validates regtest
configuration by default without connecting. Explicit `-read`, owned `-cookie`
and `-port` flags perform one read-only request. For the owned qualification node,
`-mercaweave-height 0` matches its explicit override. Other nodes require their
actual full network configuration. Never infer challenge, genesis or activation
identity from a network name alone.

```go
profile, err := network.New(network.Regtest, network.Options{})
if err != nil { return err }
endpoint, err := rpc.NewEndpoint(profile, rpc.EndpointOptions{Host: "127.0.0.1", Port: 27773})
if err != nil { return err }
cookie, err := rpc.NewCookieCredentials("/absolute/owned/regtest/.cookie")
if err != nil { return err }
client, err := rpc.New(endpoint, cookie, rpc.Config{DisableRetries: true})
if err != nil { return err }
defer client.Close()
value, err := client.Call(ctx, "getblockcount", nil)
```

`rpc.New` is lazy. Every new physical connection independently checks chain,
genesis, Core version and applicable signet challenge/activation evidence. A
replaced socket cannot bypass verification. HTTPS validates certificates and
hostname. Non-loopback plain HTTP requires explicit private-tunnel configuration;
the SDK does not attest the tunnel. Cookie credentials require an owned private
regular file with no symlink components or extra hard links. Environment and
context-aware callback credentials are explicit alternatives; never log them.
Root and wallet-specific scopes are distinct. `Call` and ordinary batches admit
only audited read-only methods; typed controllers carry financial authorization.
See [RPC details](../implementation/sdk10/SDK10_RPC.md) and
[network/API reference](api/network.md).

Mainnet, testnet, regtest and supported default/custom signet profiles are explicit
`network.New` choices. No global network or wallet exists. Custom signet must
include its actual challenge; a matching name or reported balance is insufficient.
Activation pointers distinguish unscheduled activation from height zero.

## Exact monetary and transaction values

One MCA is100 integer base units. Use `amounts.Parse("12.34")`, `amounts.New(1234)`
and checked `Add`, `Subtract`, fee rates and fee-size calculations. Never convert
accounting through float32/float64. Signed values are separate from nonnegative
individual amounts. Individually valid amounts and exact larger aggregate ledgers
have different contracts; bounded aggregate values do not expose mutable big.Int.
RPC monetary JSON numbers and base-unit string wire records are distinct. The
RPC codec preserves `json.Number`; duplicate keys and malformed numeric tokens
are rejected. Do not decode financial JSON into default floating-point `any`.

`transactions` and `transactions/wire` retain exact output order and recipient
mapping. The [PSBT example](../../sdk/go/examples/psbt/main.go) round-trips a
synthetic unsigned PSBT with two separate outputs to one destination. It neither
signs nor broadcasts. Actual signing validates original previous outputs, explicit
authority and immutable obligations. Serialized bytes, witness weight,
verification cost and fee-accounting size are different quantities; use the
qualified resource model rather than guessing fees from one length.
Mining interfaces are typed and explicitly authorized where required; ordinary
Core wallet selection uses101 confirmations for coinbase, although consensus
candidate-block eligibility begins at100. Do not change wallet policy to match
candidate eligibility.

## Wallets and integrations

Follow the complete guides for actual interfaces and execution order:

| Goal | Guide and safe example |
| --- | --- |
| Independent creation, encrypted custody, lock/unlock, import, addresses, balances | [Independent wallets](INDEPENDENT_WALLETS.md), [creation example](../../sdk/go/examples/independent-wallet/main.go) |
| MercaWeave groups, distribution, retirement, mixed transactions, offline PSBT | [MercaWeave](MERCAWEAVE.md), [group example](../../sdk/go/examples/mercaweave/main.go) |
| Watch-only, offline signing, authenticated backup and restoration holds | [Independent wallets](INDEPENDENT_WALLETS.md), [recovery and concurrency](LIFECYCLE_AND_RECOVERY.md) |
| Deposits,24-confirmation settlement, withdrawals, batching, consolidation, hot/cold treasury | [Exchange](EXCHANGE.md), [planning example](../../sdk/go/examples/exchange/main.go) |
| Invoices,6-confirmation settlement, payment processing, refunds, multi-merchant grants and payouts | [Merchant](MERCHANT.md), [request example](../../sdk/go/examples/merchant/main.go) |
| Durable consumers, restart, exact HMAC framing, TLS, retry and receiver dedup | [Events/webhooks](EVENTS_AND_WEBHOOKS.md), [local example](../../sdk/go/examples/notifications/main.go) |
| Every exported signature and constructor | [Public API index](API_REFERENCE.md), [machine inventory](../implementation/sdk10/SDK10_API_INVENTORY.json) |

Default24 and6 confirmations estimate about60 and15minutes at a150second target
block interval. They do not guarantee wall-clock settlement or finality. Policies
are configurable within the established bounds. Refunds require an explicitly
authorized destination; transaction inputs do not establish it. Excess/partial/
late payments never independently authorize automatic refunds.

MercaWeave uses eligible shared authorization. Appropriate grouped structures can
save transaction bytes and fees and reduce congestion; savings depend on actual
inputs, outputs and verification-cost rules. Shared custody entails distribution,
retirement, issuance-ledger and group-recovery responsibilities. Standard PQ is
the alternative for separate authorization. Keep configurable integration policies
explicit; a notification, preview, schedule or liquidity alert never authorizes
spending. Every wallet and integration guide explains these tradeoffs.
