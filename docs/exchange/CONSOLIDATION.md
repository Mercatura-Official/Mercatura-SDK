# Deposit consolidation for exchange operators

SDK4.12 is in progress. `ConsolidationPlanner` produces read-only previews. The
execution service, durable scheduling and internal receipts have passed the SDK4.12
qualification gates; authoritative commit/push acceptance is recorded in the checkpoint. Automatic sweeping defaults
to disabled. A preview authorizes no spending and changes no customer accounting.

Select a registered deposit source and registered hot-wallet destination explicitly.
The destination is the wallet's Core-verified Standard PQ ownership anchor, rather
than a customer address. Both wallets must pass their applicable identity, recovery
and backup checks. A wallet may hold both roles when explicitly registered that way.
Plans use the existing Core-qualified eligible UTXO inventory and exclude withdrawal
reservations, locked, unsafe and immature outputs. Input eligibility and reservations
must be revalidated before any future execution.

```python
from mercatura.amounts import Amount, FeeLimits, FeeRate
from mercatura.exchange import ConsolidationPlanner, ConsolidationPolicy

# registry must already be verified against an isolated development Core node.
planner = ConsolidationPlanner(
    registry, "deposits", "hot",
    policy=ConsolidationPolicy(minimum_inputs=8, maximum_inputs=64),
)
preview = planner.preview(
    rate=FeeRate(1, 1000),
    fee_limits=FeeLimits(Amount(100), FeeRate(1, 1000)),
)
# None means the current inventory cannot satisfy the planning policy.
# A returned preview is non-authorizing and creates no financial operation.
```

## Explicit execution and internal accounting

Construct a `ConsolidationService` with the source `AccountingService` and a target
`AccountingService` bound to the same verified registry. A dedicated hot target uses
`DepositMonitor(..., wallet_role="hot")` and matching
`DepositMonitor.event_identity(..., wallet_role="hot")`; it does not need the deposit
allocation role. Monitoring a wallet grants no spending authority. Existing or
unexplained funds still require explicit reconciliation under the zero-opening policy.

Authorize one immutable operation ID with its preview and explicit `FeeLimits`.
The approved recipient amount is **input total minus the maximum authorized fee**.
Unused fee budget becomes verified change to the registered source anchor. The
preview's estimated receive amount is an estimate, not the approved payout. Review
this distinction before approval. Authorization permanently protects the target
anchor against customer-address allocation and atomically records the source intent
and, for a different target wallet, an internal receipt intent.

Manually execute separate `claim`, `reserve`, `construct`, `fund`, `sign`, `validate`
and `broadcast` steps. Funding, signing and broadcasting retain their explicit
`authorize=True` guards. Inputs are fixed by the approval and must still be eligible
and unreserved when reserved. Core signs and validates; final recipient/change,
integer fees, serialized bytes, conventional weight and verification cost are checked.
The common withdrawal lifecycle persists signed identity and submission evidence
before sending. It never automatically recreates an ambiguous transaction.

An internal receipt is an exchange asset observation, **not a customer deposit or
credit request**. For different wallets, source assets decrease by recipient amount
plus actual fee; target assets increase only after its independently verified Core
receipt. For self-consolidation, net wallet assets decrease only by the actual fee.
Customer deposit identities, amounts and credit records remain intact. Reconciliation
reports expose consolidation fees separately from customer withdrawal fees/charges.
Unknown or inconsistent target evidence holds the source operation and target
accounting; a connection failure never proves non-submission.

## Individually approved scheduled jobs

Passing `not_before=<Unix seconds>` to authorization creates a durable scheduled job.
The interval also respects the source wallet's latest retained scheduled deadline;
concurrent conflicting schedules fail before committing financial intents. `due()`
returns a bounded, deterministic list from the pending-job index. Manual operations
do not become automated jobs. Safe cancellation retains the schedule and ownership
history, and neither cancellation nor expiry requeues an operation.

Automated execution requires **both** `ExchangePolicy(automatic_sweeping=True)` and
`ConsolidationPolicy(automatic_sweeping=True)`, an individually authorized job with
immutable amounts/limits, and `run_scheduled(..., authorize=True)`. Defaults remain
false. No background scheduler, external service or recurring financial authorization
is installed. An integrator may poll due jobs and execute each approved operation
once; successful claim permanently removes it from automatic eligibility. A failed
run remains held for operator reconciliation. Never wrap it in a mutation retry loop.
Protect and monitor the host clock used for scheduled deadlines.

Retain worker claims securely. If a submitted operation's claim is lost, explicit
`recover_submission(operation_id, authorize=True)` rotates ownership into
reconciliation only. It invalidates the old local claim without releasing inputs,
cancelling, rebuilding or enabling another broadcast. Then use `reconcile` to verify
the original transaction against Core. A still-running old worker may already have
submitted remotely; claim rotation never proves otherwise. Recovery before durable
submission evidence requires the controlled failure audit, not this submitted-claim
API or a guessed new transaction. Restart must not automatically re-enter financial
mutation steps.

Defaults select between 2 and 100 inputs, require at least 1 base unit after the
estimated network fee, and independently bound serialized bytes at 400000, conventional
weight at 400000 and verification cost at 16000. The 86400-second interval spaces individually approved scheduled jobs; previews
do not create a schedule. Pending jobs use an indexed, bounded queue. Claimed jobs
leave the queue permanently; restart never automatically retries their mutations. Amount thresholds are configurable. Explicit rate/fee limits are required.
One MCA equals 100 base units. Network fees consume exchange assets and must never
reduce recorded customer deposit credits. Estimates reserve space for recipient and
change outputs and use full-byte fee size without a witness discount. Actual signed
transaction measurements and Core acceptance remain mandatory before submission.

## MercaWeave and deposit fragmentation

MercaWeave lets inputs in a Core-authenticated common authorization group share a
post-quantum signature and public key. Exchanges receiving many eligible grouped
deposits can consolidate more cheaply, reducing authorization overhead, transaction
bytes, block-space use and congestion pressure. This can also improve future
withdrawal batching economics. Standard PQ inputs remain supported, including mixed
plans. The planner favors eligible groups whose estimated witness size benefits from
grouping, then small UTXOs; it does not promise a globally optimal selection.

These estimates compare authorization in the proposed transaction. They do not prove
that consolidation beats leaving eligible grouped UTXOs untouched. The current
recipient and change use Standard PQ anchors; converting a MercaWeave group into
two Standard PQ outputs can increase the signatures needed to spend both later.
Evaluate future batching, custody and liquidity needs before approving consolidation.
Do not consolidate merely because grouped inputs make the current transfer cheaper.

Do not group arbitrary MercaWeave inputs by address type. Core's authenticated group
metadata establishes eligibility. A single MercaWeave input has 33 more witness bytes
than a Standard PQ input; grouping is not automatically cheaper. Paying a MercaWeave
destination does not compress unrelated spending inputs. This preview uses the
registered Standard PQ destination anchor; its savings derive from spending eligible
grouped inputs. Report estimated signatures, groups, complete serialized size,
verification cost and fees separately from measured signed results.

Preserve native Core group state, issued ranges, wallet backups and permanent SDK
address ownership records. A seed or stale backup does not establish recovery
readiness. Never consolidate while authentication, catch-up, recovery, accounting or
submission reconciliation is unresolved, and never recreate a transfer after an
ambiguous send. Consolidation must leave customer deposit identities and external
credit history intact. Ordinary 24-confirmation settlement and the 100/101 coinbase
distinction continue to apply to their respective workflows.

See the [exchange MercaWeave guide](MERCAWEAVE.md), comprehensive
[MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[wallet recovery specification](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md)
and [withdrawal safety guide](WITHDRAWALS.md).

## Current qualification restrictions

The preview and execution boundaries have focused simulated-inventory/local-store
qualification. Four actual isolated Core cases passed: Standard PQ and MercaWeave,
each cross-wallet and self-consolidation. Matched cases paid17 and6 base units
respectively; these are measured fixture results, not production fee guarantees.
The planner examines at most1000 candidates per observation and preserves group
inventory completeness flags. This is a bounded subset, not a global optimum or a
complete liquidity claim. SDK-side history/accounting is bounded and durably
reconciled; Core internal history costs remain deferred. No unrestricted
production scalability, archival functionality or automated sweep readiness is claimed.
