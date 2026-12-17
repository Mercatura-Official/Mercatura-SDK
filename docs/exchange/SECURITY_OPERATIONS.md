# Exchange monitoring and financial execution controls

Use Core-backed readiness, durable reconciliation and explicit approvals together.
Operational observations never authorize a payment or customer credit. SDK4.15
provides synchronous `OperationalMonitor.collect()` and asynchronous
`collect_async()` snapshots without requiring an external monitoring service.

## Bounded monitoring

Construct the monitor with the existing `AccountingService`, optional qualified
`LiquidityMonitor` and `MonitoringPolicy`. The defaults sample100 records per pending
or held state, warn at100 sampled pending records, flag observations older than600
seconds and flag collection latency above5 seconds. Each backlog state uses an
indexed range and at most the configured sample plus one row. Truncated values are
lower bounds, including the sampled withdrawal count; they are not exact queue totals.

Snapshots report Core connectivity/synchronization, wallet readiness, native and
MercaWeave recovery readiness, verified backup status, monitor age, pending/held
samples, journal/accounting holds, emergency suspension and optional hot liquidity.
Storage observations include database bytes, filesystem availability, bounded
transaction timing, resource utilization and retained record counts. Existing
`StoragePolicy` controls warning/critical percentages and explicit infrastructure
budgets. Disk availability remains advisory; concurrent processes can consume it.

The snapshot JSON contains selected scalar metrics, fixed alert codes and SDK error
codes. It excludes RPC URLs/cookies, wallet paths, customer identifiers, destinations,
raw transactions, signed PSBTs, worker capabilities and arbitrary exception/remote
text. Pass this JSON to an existing operator-controlled logger/metrics adapter.
Do not log application objects or add private details to operational metric labels.
Alerts request operator action; they never unlock, replenish, sweep or transfer funds.

Only one collection can run per monitor. Concurrent calls fail before queueing more
work. Cancelling an asynchronous observer does not release exclusion while its
underlying reads are still running. `close()` rejects new observations; Core clients,
journals and databases remain explicitly caller-owned. Drain in-flight work before
closing shared resources. The transport's finite RPC timeouts continue to apply;
the latency warning is an observation, not a preemptive I/O deadline.

## Durable emergency suspension

`ExecutionControl(exchange).suspend(operation_id, actor=..., reason='SECURITY',
authorize=True)` commits an instance-wide financial execution barrier and immutable
administrative action. Other supported reasons are `OPERATOR_REQUEST`, `STORAGE`,
`RECONCILIATION` and `SHUTDOWN`. Use a unique durable administrative operation ID.
The control survives process restart and applies to all wallets in that instance.

The barrier blocks new exchange withdrawal claims, reservations, funding/signing
paths and atomic submission preparation, including batches, consolidation and
online treasury import/broadcast. Core and external signers remain separately
administered systems; this SDK control is not a Core RPC access-control mechanism.

Already authorized submission work may be in flight when suspension commits. Keep
its original signed identity, journal and reservations, allow completion evidence
to be written, and reconcile it. Suspension does not claim that every in-flight RPC
was cancelled or that missing local completion proves non-execution. Reconciliation,
external accounting receipts and read-only monitoring remain available. No evidence
is erased and no compensating transaction is generated.

Resume explicitly with a new operation ID and `expected_generation` from the current
control. Concurrent/stale resumes cannot override a newer suspension. Retrying an old
administrative operation returns current status and never reapplies its old effect;
inspect the returned `suspended` value. Clearing this barrier does not clear financial,
wallet recovery, journal, confirmation or backup holds. All normal readiness and
authorization checks still run for each financial operation.

Missing/inconsistent barrier audit evidence fails closed. Schema15 adds explicit
current control and immutable action tables with atomic migration from schema14;
financial and event identities remain unchanged. Retain the audit permanently.
If storage cannot commit a suspension, treat the action as failed, stop the affected
execution workers and retain their evidence for recovery. Do not report suspension
as successful merely because an alert was emitted.

## Deployment and restart

Use separate service identities, private filesystem permissions and least-privilege
RPC access for monitoring versus online/offline signing. Bind local Core RPC to
loopback, protect its cookie and use qualified encrypted transport when remote.
Pin network genesis/activation identity and wallet ownership anchors; connectivity
alone does not prove identity or spending readiness. Unlock only under explicit
policy and owner authorization. Keep cold private material outside online services.

Before maintenance, explicitly suspend new execution, stop accepting work, drain or
retain claims, save reconciliation cursors and close owned resources. Reopen the
same durable stores, verify Core/wallet synchronization and recovery, inspect the
retained operations, then explicitly resume the execution barrier if appropriate.
Never reset journal/event files or recreate ambiguous withdrawals during restart.
See [failure recovery](RECOVERY.md) and [treasury boundaries](TREASURY.md).

SDK3-RPC-001 and SDK3-NET-002 regressions remain mandatory: no hidden HTTP reconnect
mutation replay and fresh signet challenge verification on every connection.
SDK3-BUILD-001 remains a MEDIUM restricted-build finding. Retain pinned offline
builders, explicit package enumeration, `include-package-data=false`, approved data,
exact duplicate-free wheel inventories and artifact/provenance verification. No
unrestricted distribution, source-distribution qualification or stable release is
granted. The exact SDK4 wheel inventory grows as approved modules are added.

## MercaWeave security and operations

MercaWeave lets eligible post-quantum inputs share authorization, reducing repeated
signature overhead, transaction bytes, potential fees and block-space/congestion
pressure. Monitor its native authentication/catch-up and backup readiness alongside
queue and liquidity conditions. A compression opportunity never overrides an
execution suspension, recovery error or uncertain submission.

For exchange operators, preserve group-aware UTXO metadata and issued address ranges
through backup drills and restarts. Group only Core-qualified compatible inputs in
future batching/consolidation; arbitrary MercaWeave inputs may belong to different
groups. Paying a MercaWeave destination does not compress current input authorization.
Keep estimated and measured signature counts, total bytes, verification cost and fees
separate in economic reports. Do not put group recovery material into logs or metrics.
See the [exchange MercaWeave guide](MERCAWEAVE.md),
[comprehensive specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[consolidation guide](CONSOLIDATION.md) and [storage limitations](STORAGE.md).
