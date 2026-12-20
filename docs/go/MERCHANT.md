# Go merchant integration

Use SDK version `1.0.0-dev` on the qualified Linux amd64 Go1.27.5 development
baseline. See [installation](../../sdk/go/README.md),
[independent custody](INDEPENDENT_WALLETS.md), [MercaWeave](MERCAWEAVE.md), and
[exchange integration](EXCHANGE.md). No Python or Node runtime is required.
SQLite-backed merchant state requires CGO and the qualified SQLite library.
Independent private wallets additionally require the explicitly installed,
hash-pinned native library; Core-backed custody uses the configured Core node.

`merchant.NewStore(ctx, exchangeStore, identity)` borrows the existing qualified
exchange database. The caller closes its exchange store, RPC clients, journals,
native library and independent wallet handles. The merchant facade never closes
those resources. Imports and constructors start no worker and authorize no spend.
Zero controller values are invalid; zero invoice and handling policies select
the documented defaults. Amount zero is distinct from an absent URI amount.

## Receiving addresses and invoices

Register an immutable merchant identity with `Store.Register`, then bind its
permanent `WalletBinding`. Four custody modes are available: `RPCBacked`,
`PrivateWallet`, `WatchOnlyWallet`, and `OfflineSigner`. Source identities include
the full network context. A source cannot belong to two merchants. Retirement
does not release prior invoice, address, credit or operation identities.

Choose an explicit owner-side issuer:

| Constructor | Borrowed resources and behavior |
| --- | --- |
| `NewIndependentIssuer` | Existing Standard PQ address manager or MercaWeave group address manager; validates the original wallet/network/group identity. |
| `NewRPCIssuer` | Qualified exchange allocator, wallet alias and original exclusive backup path; validates full Core routing and backup readiness. Use a distinct immutable backup path for each new allocation. |
| `NewWatchOnlyIssuer` | Owner issuer plus an actual public watch-only manager; explicitly mirrors ownership during owner-side issuance. This object retains the owner and must stay out of a deployed public gateway. |
| `NewAddressAllocator` | Merchant store, merchant ID and sealed issuer; permanently reserves invoice/order/operation ownership before issuance. |
| `NewInvoiceService` | Allocator, public blockchain provider and invoice policy; verifies pinned Core compatibility and applicable activation/readiness gates before and after issuance. |

Call `InvoiceService.Create` with a stable invoice ID, order reference, positive
`amounts.Amount`, and explicit `Authorize: true`. The original amount, address,
wallet, creation/expiry timestamps, confirmation policy and handling policy are
immutable. Identical requests return the original record. Changed requests are
rejected. If issuance was interrupted, use `AddressAllocator.Reconcile` to recover
the original operation; it must never issue a replacement destination.

The default invoice lifetime is1800 seconds and settlement requires6
confirmations. At the150-second target interval, six confirmations estimate15
minutes; neither elapsed time nor finality is guaranteed. `InvoicePolicy` permits
explicit positive policy configuration. `HandlingPolicy` independently controls
late and excess payment review (`REVIEW` by default, or explicit `ACCEPT`). ACCEPT
does not authorize fulfillment, spending or a refund.

Use `NewInvoiceReader` for public `Get` and indexed `Page` operations without an
issuer or private wallet. `NewInvoiceLifecycle` provides explicit cancellation
and expiry processing. Cancellation cannot erase a recognized receipt. Expired
and cancelled original obligations remain available for late-payment discovery.

## Standard PQ, MercaWeave and payment requests

`CreateInvoiceOptions.Scheme` selects `STANDARD_PQ` or `MERCAWEAVE`. MercaWeave
groups support eligible shared authorization: related inputs may share a
signature, reducing transaction size, fees and congestion for qualified
structures. Group size, distribution, retirement and consolidation policies are
configurable. An address does not itself prove custody or financial readiness.

Shared authorization also shares custody and recovery responsibilities. Preserve
the original group reservation/member order, permanent issuance/distribution and
retirement evidence, native commitments, recovery attestations and authenticated
backups. Use the qualified canonical bounded group export. The inherited Python
concurrent export restriction still requires serialized Python group completion;
Go retains the canonical behavior. Standard PQ is appropriate when shared group
custody or its recovery responsibilities are unsuitable. Savings are not
universal, including for mixed Standard PQ/MercaWeave transactions.

`Invoice.PaymentRequest` and `NewPaymentURI` produce exact `mercatura:` URIs.
`ParsePaymentURI` verifies the explicit network, exact hundredth-MCA amounts,
UTF8, required parameters, duplicates and bounded text. Literal `+` remains plus.
Unknown required parameters fail. `QRPayload` accepts at most255 UTF8 bytes and
passes exact bytes to a trusted `QRRenderer.Render(ctx, data, options)` callback
with error correction `L` and byte mode `8`. The SDK does not install a QR image
backend or claim scanner qualification. The executable
[merchant example](../../sdk/go/examples/merchant/main.go) constructs public
regtest-only sample requests and performs no financial operation.

## Monitoring, settlement and dispositions

`NewNativeReceiptSource` borrows an independent public synchronizer/database.
`NewCoreReceiptSource` borrows the qualified deposit monitor, matching merchant
store and original source identity. Both sources are sealed read-only adapters;
the private event/proof/acknowledgement/page helpers compose public
`PaymentMonitor.Step` and `SettlementEngine.Step` operations.

Construct `NewPaymentMonitor`, `NewSettlementEngine` and `NewPaymentHandling`.
Advance `PaymentHandling.Step(ctx, maximumRows)` until its returned progress is
complete, then inspect `Snapshot`, `Settlement` and `Totals`. Processing is
bounded and resumable; applications schedule their own context-aware work.
Independent Core consumers share a permanent instance event high-water. When
another wallet advances that high-water, advance affected merchant consumers
again before requiring a current financial snapshot. A matching balance cannot
substitute for source, ownership, history or submission reconciliation.

Totals distinguish historical observed/accounted/confirmed value from current
eligible value. Missing optional values mean unavailable evidence, never zero.
Large exact aggregates use immutable decimal strings beyond signed64; individual
amounts remain checked integer values. Partial, excess, late, orphaned and
unknown receipts retain their original identities and discovery evidence.
Settlement loss reverses current eligibility without deleting history or
automatically recreating a transaction. Coinbase eligibility preserves Core's
100-confirmation candidate versus101-confirmation normal wallet distinction.

## Deployment scopes and application access

`NewProcessor` borrows public storage. `Configure` stores one of
`SingleMerchant`, `NoncustodialProcessor`, `AuthorizedCustodialProcessor` or
`WatchOnlyGateway`. Configuration, custody IDs and roles do not authorize an
operation. `AssignWallet` records ordered role subsets of the immutable binding.
Use `NewAccessAdmin` to explicitly grant or revoke application permissions.
`NewClient` reopens the exact durable grant; each API execution rechecks the
grant, merchant, wallet role and original spending policy.

`NewInvoiceAPI`, `NewMonitorAPI`, `NewEventsAPI`, `NewRefundAPI` and `NewFinanceAPI`
compose scoped capabilities. Financial purposes use explicit typed controllers
and `FinanceAPI.Pipeline` returns a `ScopedOperationAPI` for one original
operation. Grant identifiers are public identities; authenticate requests in the
owning application. These boundaries are not a sandbox against trusted code
already executing in the owner process.

A watch-only gateway requires an actual watch-only source without an encrypted
vault. Public readers, monitor APIs and independent consolidation previews retain
no private wallet owner. Owner-side mirroring and financial controllers cannot be
retained through a watch-only or noncustodial facade. An offline signer remains a
separate explicit owner process using the qualified independent wallet PSBT
workflow or public Core treasury handoff described below.

## Refunds, payouts and treasury

All spending uses the qualified exchange engine, permanent one-time claims,
reservations, original signed bytes and durable submission evidence. Core's
repeated-destination construction restriction does not permit merging outputs.
Financial actions have explicit authorization at each required boundary.

`NewRefundService` combines the invoice settlement engine with the concrete
qualified `exchange.WithdrawalService` and a merchant-owned finance wallet.
`NewRefundAPI` applies execution-boundary grants. Preview grants no authority.
Explicitly authorize the invoice, destination, amount and fee limits; never infer
the refund destination from transaction inputs or refund an excess automatically.
The exact invoice budget reserves all authorized refund amounts permanently;
submitted amounts are a subset of that reservation. A confirmed refund is never
made available to refund again. Partial and full refunds preserve the original
invoice obligation. Reorganizations and unknown execution hold further work.

Advance the bounded merchant monitor/settlement after authorization creates its
local event before requiring a current snapshot for the claim. Use the original
`Claim`, `Reserve`, `Construct`, `Fund`, `Sign`, `Validate`, `Broadcast`, and
`Reconcile` workflow. Persist the returned claim and original operation ID. On
uncertain submission, use `RecoverSubmission` and read-only reconciliation of
the original bytes. Never authorize a replacement transaction as a retry.

`NewPayouts` combines the concrete batch engine with allowed destinations,
immutable configuration and minimum retained liquidity. Explicit individual
payouts may be enqueued, previewed and authorized as an immutable ordered batch.
Each stage rechecks policy and revocation. Repeated destinations retain distinct
recipient associations; exact fee allocation conserves the original network fee.
Schedules and liquidity observations independently authorize no spend.

`NewConsolidation` wraps the actual specialized exchange consolidation engine,
retaining its fixed-input, native grouped-signing and independent target-receipt
checks. The source and target must belong to the same merchant, with proper
financial/monitor roles. Merchant receiving scripts cannot be internal or cold
targets, in either assignment order. `Comparison` describes only the qualified
same-input-count structures. `NewIndependentConsolidation` reconstructs a public
planner graph, drops all private owners, and offers preview only.

`NewColdTreasury` wraps `exchange.TreasuryService` with deterministic
`CustodyIdentity` namespaces. Register an independently reviewed manifest whose
exact backup/recovery and source pins were verified. `ConfiguredOfflineVerifier`
records the operator's isolation assertion; the SDK cannot prove physical
offline isolation. The online service retains no cold wallet RPC or keys.
Explicit hot-to-cold transfers use the original pipeline. Cold-to-hot
`RequestReplenishment` exports a public request; a separately configured
`exchange.OfflineCoreSigner` verifies custody and signs the original PSBT. Claim,
import, validate and broadcast that response through the merchant API, preserving
the original request, claim, signed PSBT and finalized bytes across restarts.

## Events, cancellation and operational limits

`EventIdentity` binds the complete Go network context and merchant identity.
`NewEventStream` borrows public merchant storage and a caller-owned dedicated
`events.Store`. `Publish` atomically records original source cursor/proof with
the durable consumer stream before releasing the bounded outbox page. Recovery
after a release error repeats release without duplicating events. Exact inner
merchant bodies retain `LOCAL_OPERATION`; the shared outer SDK4 event profile
retains its established source contract. Use independent subscriptions,
`Read`, `Acknowledge`, and `CloseSubscription`. Synchronous callbacks must honor
their context; callback failure is not acknowledged. Delivery is at least once.
Webhook authentication/delivery is qualified in SDK10.13 separately.

Close drains already accepted work. Cancellation after dispatch or a committed
database transaction cannot prove nonexecution or rollback. A completed engine
effect followed by a projection failure carries `COMPLETED` outcome and requires
reconciliation; original signed evidence and reservations remain. Inspect typed
SDK errors with `errors.Is`/`errors.As`; do not log wallet contents or credentials.

Queries use indexed bounded pages, with no arbitrary lifetime record ceiling.
Default pending notification capacity is4096; public merchant pages are bounded
by the qualified store policy and notification batches by128. Handle resource
exhaustion by draining/reconciling bounded work, never deleting permanent
duplicate-prevention records. SDK processing bounds do not bound Core's inherited
internal wallet-history RPC cost. Direct simultaneous cross-language access to
one live SQLite database is unqualified; use qualified PSBT, recovery and public
wire formats. Additional platforms, stable publication and final security release
approval remain future milestones.
