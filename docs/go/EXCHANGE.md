# Go exchange integration

The development SDK implements the accepted exchange architecture through explicit
Go controllers, durable SQLite state and a pinned Core connection. Applications
need Go and the documented native SQLite installation; exchange applications do
not run Python, Node or a helper service. Independent Go wallet custody and native
signing are described in [independent wallets](INDEPENDENT_WALLETS.md) and
[MercaWeave wallets](MERCAWEAVE.md). The exchange controllers described here use
explicit Core wallet roles, as in the accepted exchange integration architecture.

Use `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange`.
The current development platform, compiler, CGO, native installation and deployment
restrictions are listed in the [Go installation guide](../../sdk/go/README.md).
This guide documents SDK10.11 implementation. Its acceptance evidence is recorded
separately; implementation and a successful preview do not establish readiness.

## Own the integration resources

Open a private mode0700 directory. SQLite databases, journals and backup files
must be owned regular mode0600 files with one hard link. Create an RPC endpoint
with the complete network identity, including custom signet challenge and
activation heights. RPC verifies every new physical connection. Use explicit
credentials or an owned cookie; HTTPS validates certificates and hostnames.

```go
identity, err := exchange.NewIdentity("my-exchange", profile)
if err != nil { return err }
store, err := exchange.OpenStore(ctx, databasePath, exchange.StoragePolicy{})
if err != nil { return err }
defer store.Close()
journal, err := transactions.NewJournal(ctx, journalPath, transactions.JournalPolicy{})
if err != nil { return err }
defer journal.Close()
integration, err := exchange.NewExchange(ctx, identity, store, rootRPC,
    "my-core-node", exchange.Policy{EnableBatching: true})
if err != nil { return err }
defer integration.Close()
registry, err := exchange.NewWalletRegistry(ctx, integration, journal,
    exchange.UnlockPolicy{})
if err != nil { return err }
```

`NewExchange` borrows RPC and storage. `OpenExchange` owns its newly opened Store.
Close drains accepted operations; callers still close borrowed RPC, journals and
stores. Registry, accounting, fee, withdrawal and treasury controllers borrow
their documented resources. Imports and constructors start no financial worker.
Zero-value integration controllers are invalid or closed. Monetary zero values
are valid zero amounts. A context controls each operation; cancellation after
possible dispatch does not prove that signing, submission or a database commit
did not happen. Inspect structured SDK errors and permanent operation evidence.

Register every wallet explicitly with `WalletRegistry.Register`, including its
Core name, Standard PQ ownership anchor and roles (`deposit`, `hot`, `cold` or
`monitoring`). There is no role fallback. Watch-only registration requires Core
to report private keys disabled. Unlocking is disabled by default; opt in with a
bounded `UnlockPolicy`, and explicitly authorize each unlock and lock operation.
Core must finish its own recovery/catch-up before financial readiness is possible.

## Allocate and monitor customer deposits

`NewAddressAllocator(registry)` provides `Allocate`, `Reconcile` and bounded
`Preallocate`. Use permanent idempotency IDs, an explicit wallet/customer and
`StandardPQ` or `MercaWeave` policy. Allocation records ownership before issuance;
uncertain issuance is reconciled through its original label and journal, never
by requesting another address. A customer address is released only after backup
readiness. `NewLocalBackupVerifier(true, maximumBytes)` asserts that Core's backup
path is local; it checks the original owned SQLite file and its exact SHA256.
Remote deployments must supply an appropriate explicit verifier.
Passing no verifier to `WalletRegistry.Backup` records only `COPY_REPORTED` and
does not establish withdrawal readiness. Pass an explicit verifier when creating
the next backup; an existing file is never silently overwritten.

MercaWeave addresses share group authorization. Eligible inputs from the same
authenticated group can reduce transaction bytes, fees and congestion. The SDK
checks Core group ownership and authentication metadata, compares qualified
structures, and keeps group/member identities permanent. Savings depend on the
actual inputs and outputs; a single Standard PQ input can be cheaper. Shared
authorization means shared custody and group recovery responsibilities. Plan
distribution, retirement and recovery using the
[MercaWeave lifecycle guide](MERCAWEAVE.md). Standard PQ remains available as an
independent alternative. An address policy or optimizer preview never authorizes
spending.

Build `DepositEventIdentity(ctx, registry, alias, "deposit")`, open an
`events.Store` with that identity, then call `NewDepositMonitor`. Supply that
monitor to `NewSettlementEngine` and `NewAccountingService`. Drive bounded
`Poll`, `Advance` or `Reconcile` calls from an application-owned worker. Each
operation honors its context; queue limits and resource errors are explicit.
The SDK installs no uncontrolled goroutine or automatic trading-ledger adapter.

The default exchange settlement is **24 confirmations**. At a150-second target
block interval this estimates about60 minutes, without promising wall-clock
settlement or finality. `ConfirmationPolicy` supports the accepted configurable
amount tiers. Coinbase candidate eligibility is100 confirmations; normal Core
wallet selection requires101. Do not substitute one rule for the other.

The monitor persists complete normalized wallet history in bounded indexed steps,
with revision-fenced worker ownership, unknown/orphaned evidence, reorganization
work and address backfill. The SDK's bounded processing does not bound Core's
inherited internal wallet-history RPC cost. A matching balance alone never
establishes complete ownership, history, submission or financial reconciliation.

## Record ledger effects explicitly

`AccountingService.RequestCredit` requires eligible current settlement and
permanently deduplicates the genesis/transaction/output identity, including across
operation aliases. It records an instruction; the SDK does not call your ledger.
After your application performs an authorized idempotent ledger effect, record
its exact immutable `LedgerReceipt` with `RecordCreditReceipt`.

An already-executed external receipt is retained even when cancellation or loss
of observations makes readiness unavailable. It remains held. Recording the
same receipt again is idempotent and cannot replace it or silently clear a hold.
After independent operator review, `ReconcileCreditReceipts` can revalidate up
to128 unchanged original receipts against current complete settlement, history,
Core identity audit, source accounting, exact balances and original journal
evidence. It clears only the reviewed receipt holds. It creates no credit,
reversal or transaction. Incomplete evidence fails closed. Explicit
`RecordCreditReversalReceipt` attests a whole external reversal already performed
under the application's policy; it does not execute a reversal.

Reports use integer base units (one MCA equals100 units), checked arithmetic and
immutable exact aggregates. Historical sums outside signed64 serialize as exact
decimal strings. Reports distinguish the wallet's reconciled funds from a complete
exchange trading ledger. Fees, customer service charges and customer network-fee
instructions remain separate; the SDK never silently deducts recipient amounts.

## Authorize and execute withdrawals

Use `NewWithdrawalService` with explicit transaction/pending budgets and an
`ApprovalPolicy`. The default `ExplicitApprovalPolicy` requires the caller's
explicit authorization. External policies receive copied immutable intent and
evidence, name their approvers and must honor context cancellation. One approval
callback runs at a time, with at most256 waiting calls; no unbounded executor is
created.

The explicit stages are `Authorize`, `Claim`, `Reserve`, `Construct`, `Fund`,
`Sign`, `Validate`, `Broadcast` and `Reconcile`. Keep the claim secret. Each stage
checks immutable network/node/wallet/purpose, readiness, backup, operation owner
and reservations. Funding cannot add unapproved inputs. Core validates the exact
fee and signed transaction before submission. Signed bytes, transaction IDs,
recipient mapping, fee and submission identity remain bound to the original.

Never replay a failed financial call just because it returned an error.
`RecoveryService.Review` supplies bounded required actions. Explicit
`RecoverSubmission` rotates a stale worker only when original signed submission
evidence exists; `Reconcile` observes that same transaction without recreating or
resending it. Cancel requires a valid current claim and evidence proving the
pre-submission state. Expired worker time, missing completion and context
cancellation are not proof of non-execution.

For batching, opt in through `Policy.EnableBatching` and use
`NewBatchWithdrawalService`. Enqueue and preview are read-only planning. An
explicit `AuthorizeBatch` fixes member approvals, recipient order and fee limits.
Membership cannot overlap, members cannot escape a live batch, and policy changes
are fenced while batches are active. Repeated destinations retain separate
ordered outputs. Exact deterministic fee shares conserve the actual fee. Core's
repeated-destination construction restriction is handled through the qualified
ordered SDK path; destinations are never silently merged.

## Consolidation, hot/cold treasury and offline handoff

`MercaWeaveOptimizer.Inventory`, `PlanInputs` and `ConsolidationCandidates` are
bounded observations. `ConsolidationPlanner.Preview` creates no reservation or
financial authority. `ConsolidationService.Authorize` fixes exact owned inputs,
recipient, resource ceilings and fee budget. Scheduled consolidation additionally
requires both exchange and source opt-in, an explicitly approved due time and a
permanent one-time claim. A schedule or liquidity alert never independently
authorizes spending. Source and target receipt evidence remain distinct, and
internal destinations cannot become customer deposit allocations.

`LiquidityMonitor` reports complete or explicitly lower-bound availability and
fixed alerts. `TreasuryService` borrows online integration resources and pins an
immutable public `OfflineCustodyManifest` with `ConfiguredOfflineVerifier`.
The operator separately verifies physical isolation and actual recovery; the SDK
does not claim to prove them. The online service retains no cold-wallet RPC or
private key handle.

Use `OfflineCoreSigner` in the explicit offline custody process, with its own
wallet-scoped RPC, journal and allowed hot destinations. Core must report its
network disabled and zero peers. Export a manifest only after backup and recovery
verification. An explicitly approved `RequestReplenishment` produces a bounded
public `TreasuryEnvelope`; offline `SignReplenishment` returns the original signed
PSBT handoff. Online `ClaimReplenishment`, `ImportReplenishment` and
`BroadcastReplenishment` validate original request/manifest digests, ownership,
fresh previous outputs, ordered recipients, fees and Core acceptance. They do not
reconstruct or resign an uncertain transaction. Treasury publications without
positive recipient evidence remain held with original bytes intact.

## Events, operations and deployment restrictions

Accounting delivery provides independent `Subscribe`, `Events`, `Acknowledge`
and `AcknowledgeBatch` cursors with permanent event IDs and bounded replay.
An `IdempotentLedgerConsumer` is an application interface; delivery does not grant
financial authority. Receiver effects must deduplicate by permanent identity.
Delivery is at least once; distributed exactly-once delivery is not claimed.

`OperationalMonitor.Collect` exposes only selected numeric/boolean metrics and
fixed alerts. Overlapping collection fails with a resource error; Close drains
active collection without closing borrowed resources. `ExecutionController`
provides explicit suspend/resume with generation fencing. Resuming does not
override independent custody, history, accounting, submission or recovery gates.

Portable transaction, PSBT, recovery and event formats are interoperability
boundaries. Direct simultaneous live SQLite sharing between languages is not
qualified. The Go event store has its own dedicated schema using the accepted
SQLite engine; it preserves shared observable event semantics and wire formats.
Normal application builds require no reference language installation. Security
finalization, additional platform qualification, stable publication and release
authorization remain later milestones. All six inherited maintenance matters
remain in the tracked [restriction register](../implementation/sdk10/SDK10_FINDINGS_REGISTER.json).
