# TypeScript exchange integration

This development interface ports the accepted Python exchange architecture to
Node.js. Use the supported Linux Node22.24.0 or24.24.0 baseline, pinned Core1.0.4
and an explicitly configured network. The SDK never starts a node or signs on
import. Consult the SDK9 acceptance records for qualified gates; availability of
an interface does not establish production readiness.

## Ownership and configuration

Create an explicit `RPCClient`, `SubmissionJournal`, `SQLiteExchangeStore`,
`ExchangeIdentity` and `Exchange`. Keep each database and backup in a private,
persistent local directory. `Exchange` binds its identity, node endpoint and
network to permanent records. Construct `WalletRegistry` with that exchange and
journal. Register only wallets whose Standard PQ anchor has been verified as
owned by the selected Core wallet. Assign explicit `deposit`, `hot`, `cold` or
`monitoring` roles and `online_signer` or `watch_only` custody as applicable.

A watch-only wallet must report disabled private keys. It can monitor owned
receipts; signing requires a separately established signer. Registry permissions,
financial approval and fresh accounting evidence have separate responsibilities.
An `OperationalSnapshot` always reports `financiallyReady: false`; telemetry is
never a spending authorization.

`ExchangePolicy` defaults to24 confirmations. `ConfirmationPolicy` supports
explicit requirements and increasing amount tiers. Merchant policy remains6.
At150-second target spacing these correspond to approximately60 and15 minutes,
respectively; neither duration nor finality is guaranteed. Observed mempool
payments, confirmation, settlement eligibility and consensus maturity remain
separate. Coinbase candidate eligibility begins at100 confirmations, while normal
Core wallet selection requires101.

All amounts use `Amount` and `bigint`: one MCA equals100 base units. Use
`JSONRPCCodec`, `toJSONString()` or the documented export formats for exact JSON;
ordinary `JSON.stringify` cannot serialize arbitrary bigint records. Historical
aggregate accounting can exceed a single transaction's monetary limit and is
preserved as exact decimal strings where required.

## Receiving and monitoring

`AddressAllocator.allocate(customer, alias, options)` requires explicit issuance
authorization, a permanent operation ID and a private Core backup destination.
It releases an address only after ownership proof, journaled issuance and verified
backup. Identical customer requests recover the original assignment. Rotation
creates a new permanent assignment without removing historical ownership.
Preallocated addresses remain hidden until assigned. Reusing a conflicting
operation ID fails. After an uncertain issuance, call `reconcile` with the
original ID and backup path; a missing Core label does not authorize another
issuance.

Use `DepositMonitor.eventIdentity` to bind a `SQLiteEventStore`, then
`DepositMonitor.open`. Construct `SettlementEngine` over the monitor and
`AccountingService` over the engine. Advance bounded work through
`accounting.reconcile({maximumRows:128})` until the report is ready. Persist all
checkpoints. A process restart reopens the same databases and original identities;
it must not clear holds, consumer state or original financial evidence.

The normalized history store uses indexed pages rather than a lifetime wallet
map. Core's inherited count/skip wallet RPC can still incur internal historical
costs (`SDK4-HISTORY-001`). Configure work budgets and caller cancellation. A
missing authoritative transaction, changed history count or incomplete recovery
holds readiness closed. Reorganizations reevaluate threshold crossings even
when a receipt's own block remains active.

Settlement eligibility alone performs no external ledger credit. Establish a
permanent credit identity with `AccountingService`, make the separately authorized
idempotent application-ledger change, and record its actual receipt. If an
executed credit loses eligibility, preserve the receipt and explicit reversal
requirement. Never erase credited ownership or infer exactly-once distributed
execution from local deduplication.

## Withdrawals and repeated destinations

`WithdrawalService` takes the registry and established accounting service.
Authorize an exact destination, amount, maximum network fee and maximum fee rate
using a permanent operation ID. An external approval policy may provide bounded,
immutable approval evidence. A default explicit approval is still a financial
action; a timer, callback, event or preview cannot supply it.

The explicit lifecycle is `authorize`, `claim`, `reserve`, `construct`, `fund`,
`sign`, `validate`, `broadcast`, then `reconcile`. Funding, signing and broadcasting
require `authorize: true`. Keep the opaque `ExchangeOperationClaim` private.
Every spending step rechecks network, wallet, backup, recovery and accounting
readiness. Permanent claims and input reservations never expire merely because a
worker stopped.

Enable batching in `ExchangePolicy` before using `BatchWithdrawalService`.
Members retain their original approval identities and immutable exact recipients.
`enqueue` and `preview` schedule work; `authorizeBatch` is a separate financial
action. Repeated destinations remain ordered individual outputs using the
qualified SDK construction path. Exact largest-remainder allocation distributes
network fees without reducing promised recipient amounts. Customer-charge policy
and network transaction fees are separately reported.

A timeout or cancellation after a possible submission is ambiguous. Preserve the
original raw bytes, transaction IDs, mapping, journal entry, reservation and
financial intent. `RecoveryService` can rotate ownership of an original submitted
operation and reconcile it. It cannot create replacement payments or expire lost
pre-submission financial claims. An absent mempool entry is insufficient evidence
to recreate a transaction.

## MercaWeave and consolidation

MercaWeave is appropriate for eligible shared authorization within an explicitly
approved custody boundary. `MercaWeaveOptimizer` reports authenticated group
inventory and bounded economic input plans. `ConsolidationService.planner`
compares exact quantities, estimated serialized bytes, conventional weight,
verification cost and fee-accounting size. These are distinct measures.

Grouping can reduce signatures, transaction size, fees, storage and network
congestion when actual inputs and transaction structure permit it. Savings are
not universal. Standard PQ remains the independent-authorization alternative.
Never group across unauthorized custody or customer/merchant boundaries. Preserve
group distribution, retirement, issuance, backups and recovery evidence. Configure
minimum inputs, size limits, thresholds and sweep policy explicitly.

An approved consolidation preview is bound to its original inputs and treasury
destination. Fresh readiness, explicit approval, reservations and the common
withdrawal lifecycle still apply. A schedule is not permission. Cross-wallet
consolidation requires independently verified target receipt evidence and both
accounting views; missing post-send proof retains the original bytes and holds
both sides for reconciliation.

## Treasury and offline custody

`TreasuryService` binds an `OfflineCustodyManifest` and a trusted
`OfflineCustodyVerifier`. `ConfiguredOfflineVerifier` records an operator's
out-of-band assertion tied to an exact manifest and completed recovery test; it
does not prove physical air-gapping. The online service owns no cold RPC handle.
Cold addresses must not belong to the online wallet. Original custody-address
ownership remains permanent after a manifest revision.

Hot-to-cold transfers require explicit approved destinations, sufficient liquidity
and the common financial lifecycle. Replenishment uses a `TreasuryEnvelope`
request and an independently operated `OfflineCoreSigner`. Provision the offline
Core wallet explicitly, disable its network activity, verify zero connections,
verify backup/recovery evidence and pin allowed hot destinations. The offline
signer exports a signed PSBT and never broadcasts. The online service imports the
original signed artifact, verifies linkage, fees, inputs and exact recipients,
and submits those original bytes with separate authorization. It never signs or
reconstructs the cold transaction. Retain public envelopes and sensitive backups
in appropriate separate private durable locations.

## Events, operations and recovery

`AccountingService.subscribe`, `events`, `acknowledge` and `acknowledgeBatch`
support permanent consumer IDs, bounded polling, acknowledgement and replay. Consumers retain independent positions across
restarts. Notifications carry observations; they never authorize money movement.
The shared `SQLiteEventStore` adds an auxiliary sequence/subscription index to its
existing event schema for bounded retention. `pruneAcknowledged` is explicit and
resumable; it cannot prune unacknowledged financial evidence. Financial journal
and ownership records have no lifetime deletion policy.

`ExecutionControl.suspend` records an actor, reason and generation. Resume needs
explicit authorization and the current generation. An old idempotent resume
cannot override a later suspension. `OperationalMonitor` exposes selected fixed
alerts and secret-safe bounded samples; truncated backlog samples are lower
bounds, not exact historical queue sizes. Storage latency is connection-local
integer microseconds and is not durable financial evidence.

Explicitly close monitors, event stores, journals, exchange stores and root RPC
clients after work drains. Caller-owned shared resources remain the caller's
responsibility. Supported portable formats do not qualify direct concurrent
Python/TypeScript live-database interchange. Preserve the existing build,
coinbase, repeated-destination and Core history maintenance restrictions.
