# Exchange storage capacity, retention and operational budgets

This guide covers exchange operators retaining customer ownership, deposit identities,
withdrawal approvals and submission evidence in the default local SQLite backend.
SDK4-STORAGE-001 has qualified bounded SDK monitoring/reconciliation evidence; the
maintained acceptance checkpoint records its synchronized closure. Core-side RPC
limitations and workload-specific deployment qualification still restrict production readiness.

## Configure local budgets

```python
from mercatura.exchange import SQLiteExchangeStore, StoragePolicy

# Use an existing private owner-only directory and a disposable development DB.
policy = StoragePolicy(
    page_size=256,
    maximum_page_size=4096,
    maximum_materialized=4096,
    maximum_pending_events=4096,
    maximum_batch_queue=4096,
    maximum_database_bytes=None,  # Provision and monitor local filesystem capacity.
    minimum_free_bytes=64 * 1024 * 1024,
    warning_used_percent=80,
    critical_used_percent=95,
    busy_timeout_ms=5000,
    cache_kib=8192,
)
# store = SQLiteExchangeStore(private_directory / 'exchange.sqlite', policy=policy)
```

There is no default lifetime row quota for operations, allocations, allocation
requests, deposits or financial operations. Operators may explicitly set database-wide
quotas, for example `record_quotas=(('ex_deposits', 2000000),)`. Quotas reject new
records; they never delete existing records. Idempotent lookups remain available at
a full quota. Quotas count all instances in this database, not individual customers.
Changing connection policy is an operator provisioning action, not financial authority.
All workers must use the intended shared operational policy. A local policy does not
rewrite withdrawal approvals, batch budgets, ownership, fees or authorization limits.

Control-plane defaults remain1000 instances,100 nodes per instance,1000 wallets per
instance and1000 consumers per instance. Corresponding `maximum_*` policy fields are
configurable with explicit bounded safety ceilings. They bound fan-out/configuration,
not lifetime financial history. Page/materialization/event/control-plane budgets must
be integer1..65536; page size must not exceed the configured maximum. Metadata and
transaction bounds remain independently enforced. There are no monetary float values.

## Indexed pages and point lookups

`store.page('deposits', instance, alias, after=cursor, limit=256)` returns bounded,
ordered stored rows. Each row carries a tuple `cursor=(txid,vout)`; resume after the
last cursor, stopping on an empty page. `operations`, `allocations` and
`financial_operations` support immutable-ID cursors. Wallet-scoped kinds require an
alias; operation pages are instance-scoped. Pages preserve raw stored fields and
JSON strings; they do not authorize execution or return private Core keys.

`financial_operation(instance, operation)` and `withdrawal(instance, operation)` are
indexed point queries. Customer address lookup continues to verify the permanent
customer pointer/allocation, independent of historical counts. A duplicate financial
operation is never made new by paging, restart or a new consumer.

Pages have independent short read snapshots. They do not collectively prove an
atomic historical financial snapshot: concurrent earlier-key inserts and updates
require the separate durable reconciliation protocol. Do not replace that protocol
with a partial page sum or mark incomplete accounting READY. Legacy list-returning
APIs reject an over-budget result; they never silently truncate it.

## Capacity signals and exhaustion

`storage_status()` reports allocated database bytes, reusable pages, available
filesystem bytes, configured/SQLite capacity, transactional per-table record counts,
quota utilization, pending events, counts of monitor states and connection-local
transaction latency/failure counters. Monitor-state counts describe wallet readiness rather than a financial-record
backlog. Transactional `record_counts` for `ex_recon_work`,
`ex_settlement_queue`, `ex_core_audit_work` and `ex_history_addresses` expose durable
work backlog; native/source cursor state distinguishes unfinished bootstrap work
from an empty dirty queue. `OK`, `WARNING` and `CRITICAL` use configured capacity-utilization
thresholds and the minimum available-space reserve. With no byte cap, filesystem
utilization is used. With explicit row quotas, their utilization also affects status.
Metrics contain no customer IDs, RPC credentials, transaction bytes or claim tokens.

The8MiB default SQLite cache is per connection, not a process-wide memory promise.
Page memory also depends on bounded row metadata size. Temporary SQLite work uses
files. Busy lock waits have a configurable bounded timeout. Reads use deferred read
transactions; financial writes and claims retain FULL synchronization, DELETE journal,
foreign keys and BEGIN IMMEDIATE. SQLite still serializes writers; no horizontal
write-scaling claim is made.

Preflight available space is advisory: another process can consume it afterward.
SQLite FULL/IOERR and lock failures roll back local transactions and raise sanitized
resource errors. Provision capacity and investigate before resuming. Never infer
Core non-execution from a storage failure, expire a withdrawal claim into a retry,
remove submission evidence or recreate an uncertain withdrawal. The source and
installed-wheel tests include actual SQLITE_FULL rollback and migration interruption.

## Retention, backup and future archival

Current retention is RETAIN_ALL. Keep permanent customer/address associations,
allocation/request identities, genesis/txid/vout records, financial operation/credit
aliases, reservations and required signed/submission/audit evidence. Do not delete
completed financial history or recycle deposit addresses to free capacity.

Bounded export pages are an interface for audit/export, not a completed archive
backend. No eviction/import/distributed uniqueness or verifiable archive manifest is
qualified. A future archive must preserve discoverability and duplicate/ownership
checks before any active-tier eviction. Until qualified, expand provisioned storage
or suspend controlled writes while retaining existing data. Use qualified database
backup/recovery procedures; copying a live DB file arbitrarily is not a backup proof.
SQLite remains the supported default; the replaceable ExchangeStore contract does
not require external services or third-party Python runtime dependencies.

## MercaWeave considerations for exchange storage operators

MercaWeave groups eligible post-quantum spending authorization, reducing repeated
signature overhead. For eligible fragmented exchange inputs, measured group-aware
withdrawals can use fewer bytes and signatures, lower verification cost and fees,
and reduce block-space use and congestion pressure. A payment to a MercaWeave address
does not by itself compress the current transaction's unrelated input authorizations.
See [measured exchange examples and practical APIs](MERCAWEAVE.md) and the
[comprehensive pinned MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).

Storage operators must retain authenticated authorization-group metadata and issued
address-range recovery records alongside permanent deposit ownership. These records
can be substantially larger than the small synthetic metadata used in a storage
benchmark; provision and measure representative real metadata before predicting disk
capacity. Do not infer that arbitrary addresses share one group, discard group
information after consolidation, or distribute addresses before backup/recovery
readiness. Use `MercaWeaveOptimizer.inventory`/`plan_inputs` and qualified batch APIs
for eligible economic plans; a preview neither reserves nor spends funds. Consolidation
execution has its own authorization and recovery gates. Retaining deposit identities
remains mandatory even when many UTXOs are economically consolidated into one output.

MercaWeave reduces blockchain authorization overhead, not the exchange's need to
retain individual customer liabilities, output mappings and duplicate-prevention
records. Never merge repeated withdrawal destinations or customer accounting records
to imitate blockchain compression. Follow the [allocation recovery](ADDRESSES.md),
[batching](BATCHING.md) and [wallet backup](WALLETS.md) guidance. Core remains the
cryptographic authority; this storage module implements no native PQ cryptography.


## Stable financial event sequences and consumer recovery

Schema10 retains existing UUID `event_id` values and adds explicit positive SQLite
INTEGER PRIMARY KEY AUTOINCREMENT positions. Public events also expose `sequence`.
Position allocation, event insert, counter updates and high-water advancement share
the same durable transaction. Sequence records cannot be updated/deleted through the
supported database schema; no history eviction is implemented. Positions survive
VACUUM, explicit schema migration and restart. Signed63-bit sequence exhaustion
rejects the complete affected transaction; it never wraps or reuses an old value.
Do not infer financial non-execution or recreate a withdrawal from a storage error.

Each consumer owns a durable cursor and accidental-corruption checksum plus retained
delivery/acknowledgement records. The checksum detects accidental cursor damage; it
is not authentication against a database owner. New subscriptions replay retained
events without rewriting historical ack flags. Delivery advances an indexed cursor
atomically with pending records. Unacknowledged events are redelivered before newer
work, with `replay=True`; this is intentional at-least-once delivery. Persist UUID
event IDs idempotently in the external consumer before any effect. No external
exactly-once execution or distributed transaction is promised.

Use `AccountingService.acknowledge_batch(consumer, tuple_of_event_ids)` for bounded
atomic local acknowledgements. A batch cannot exceed the configured maximum page
size; an unrelated/undelivered event rejects the entire batch. Duplicate acknowledgements
are idempotent. Never acknowledge by a guessed sequence or another consumer's ID.
A process exit before ack commit leaves redelivery pending; exit after commit
preserves the acknowledgement. Header/chain and customer-ledger reconciliation
remain separate requirements; successful replay does not prove a financial ledger.

Constant-size metadata/index boundary checks fail closed on detected missing position
records, bad high-water evidence or invalid cursor boundaries. Per-consumer cursor
checksums are verified before delivery/ack. Detected sequence inconsistency blocks
financial storage operations and records a reconciliation-required guard where safe.
Stop affected processing and preserve the original database/evidence for operator
recovery; never repair counts, reset cursors or delete records just to reopen a gate.
Complete checkpointed historical mapping/financial audit is still part of the open
coordinated correction; these bounded probes do not claim full physical corruption
validation or protection against an administrator rewriting a database.

For high-volume MercaWeave exchanges, a grouped blockchain authorization still
represents individual customer deposits, withdrawals and output mappings. Retain
their separate stable event IDs and recovery evidence even when batching/consolidation
saves signatures, fees and block space. Event-sequence compaction is not MercaWeave
compression. Follow the group/backup and economic guidance above and in the
[exchange MercaWeave guide](MERCAWEAVE.md).

## Shared submission-journal capacity

`SubmissionJournal(path, storage_policy=JournalStoragePolicy(...))` now uses explicit
schema3 migration from supported earlier journals. Default lifetime operation and
database-byte quotas are `None`; optional `maximum_operations` and
`maximum_database_bytes` are operator provisioning limits. Default disk reserve is
64MiB, connection cache8MiB, busy timeout5s and warning/critical utilization80/95%.
The17MiB individual evidence bound remains independent. `storage_status()` reports
counts, bytes, free space, utilization, unresolved state and retention without signed
bytes or credentials. `SQLiteEventStore(..., storage_policy=...)` accepts the same
optional policy for its shared journal storage. No new dependency/backend is added.

A transaction-maintained metadata counter replaces historical counts on each claim;
partial unresolved-state and exact recovery-scope indexes avoid full-history work.
An unresolved claim still blocks every new financial mutation in that journal. Any
wallet recovery still blocks all wallets, except the original explicitly permitted
lock/unlock/rescan methods on the exact recovering scope. No automatic unlocking,
expiry, recreation or financial retries are introduced. Claims remain one-time;
completed IDs and original evidence cannot be overwritten/deleted through the schema.
Actual SQLite exhaustion rolls back the affected local write and preserves prior
evidence; restore capacity and reconcile remote uncertainty before financial action.

A new targeted fixture verified100001 retained operations, crossing the former100000
ceiling, plus duplicate exclusion, digest lookups, restart/migration and unresolved
holds. This is stored synthetic signing metadata, not Core transaction throughput.
Existing multi-million SQLite/event evidence is reused; no unexecuted million-journal
or above1GiB journal performance claim is made. Historical retention is permanent;
a complete archive/eviction workflow remains unimplemented and unqualified.

For MercaWeave exchange batches, grouped authorization can reduce the final raw
transaction bytes and fees, but it does not remove individual withdrawal approvals,
output mappings or submission evidence. Provision journal capacity for retained
funding/signing/broadcast records and group recovery requirements. Never delete old
claims or rebuild an uncertain grouped batch to reclaim space. Use the group-aware
safety and measured comparisons in [MercaWeave exchange operations](MERCAWEAVE.md)
and the [pinned comprehensive specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).

## Bounded wallet reconciliation holds

Schema11 records a wallet hold barrier instead of rewriting historical operations.
Operations approved before a barrier remain reconciliation-required after restart
and after wallet readiness returns. New operations use the current epoch; a verified
transaction-presence transition releases only its original operation. Individual
credit eligibility losses hold that deposit's unique credit in the same transaction.
No external ledger reversal, money adjustment or new financial submission is implied.

This component was checked on the retained1,000,003-operation fixture using two
bookkeeping writes, plus focused source/installed financial regressions. It does
not complete the remaining bounded monitoring, settlement or full reconciliation
pipeline. A grouped MercaWeave batch still retains each member's independent approval,
output mapping and hold disposition; grouping never authorizes releasing unrelated
customer operations or discarding old financial evidence.

## Resumable local source totals

`SourceReconciliation(store, instance, alias).advance(maximum_rows=128)` progresses
local source totals without loading complete history. Each call handles at most128
bootstrap records and128 queued contributions; both are bounded separately. Returned
`local_complete` means source bookkeeping is caught up at its revision. It never
means the wallet is financially ready: `financial_authorization` is always false.
Core identity, recovery, complete history, active-chain and exact wallet-balance
reconciliation remain required. AccountingService now combines this component with
bounded complete native identity coverage, the Core identity audit and native wallet
balances before granting financial readiness.

Totals use lossless base-unit decimal strings; use Python `int(...)` for arithmetic.
FIFO dirty work, durable cursors and per-source deltas prevent repeated counting
across updates, rollback or restart. New earlier-sorting records are still enqueued.
Source and financial audit records are retained; only applied transient work is removed.
For grouped MercaWeave activity, each deposit/output/withdrawal remains a distinct
source contribution even when Core compresses authorization witnesses in one batch.

## SDK4.17 normalized live history and reconciliation

Schema17 adds indexed wallet transaction identities and native outputs, durable
history/reorganization/address-work cursors and an incremental Core identity audit.
Schema16 already provides FIFO settlement continuation. Financial contributions
and exact integer totals are retained; only applied transient work is removed. New
records and receipt changes enqueue work atomically, including earlier-sorting IDs.
A bounded read-only monitor lease fences stale workers; it is never a financial
claim and its expiry never proves non-submission. Migrations preserve financial
identities and rebuild extended totals through bounded continuation.

The Core-backed accounting service requires complete history, exact native balance
comparison, complete local contributions and no unresolved identity or financial
discrepancies. In-progress work reports RECONCILING and cannot authorize credits or
withdrawals. Final report persistence checks current source/history revisions,
settlement work and monitor tip in one local transaction. External Core/ledger
boundaries remain non-atomic; at-least-once consumer contracts still apply.

The SDK bounds returned Core pages and its own allocations. Pinned Core1.0.4
`listtransactions` internally constructs a count+skip prefix; `listsinceblock`
scans wallet history and `getchaintips` scans block-index data. SDK4-HISTORY-001 is
MEDIUM, deferred by explicit owner decision until the entire SDK is complete. A
future Core maintenance order must supply stable bounded identity pagination,
including inactive/wallet-only records, snapshot/change and restart semantics. SDK
adaptation, joint compatibility audit and runtime/concurrency/reorganization
qualification must follow before changing the pinned compatibility baseline.

Operators must measure Core latency, wallet-lock contention and memory on their
actual wallet histories and provision controlled operational domains. SQLite
synthetic capacity is not Core throughput. Neither SDK bounds nor the owner-approved
Core deferral grants unrestricted production scalability. Full archival and other
database backends remain unimplemented; RETAIN_ALL and controlled suspension apply.

UTXO selection uses bounded candidate subsets rather than requiring the whole
wallet to fit1000 entries. `UTXOClient.wallet_candidates` returns `outputs`,
`complete` and `maximum_outputs`; legacy `wallet_unspent` still rejects incomplete
results. Partial liquidity is a labeled lower bound, never an exact total or proof
that replenishment is required. Group previews carry completeness flags. Native
accounting reconciliation remains mandatory regardless of the candidate subset.

## Qualified settings and measured new-path capacity

Use maximum_page_size>=128 for financial services whose internal readiness checks
use the default128-row budget. Smaller page maxima are usable only with explicitly
matched bounded calls and are not qualified for the common financial execution
workflow. Individual transaction/input/candidate limits remain separate from lifetime
record counts; current active Core wallet-lock observations are limited to1000.

The new schema17 history/source/Core-identity path was separately exercised with
100003 synthetic repeated payments and600018 linked records:290586624 database
bytes,37452KiB peak process RSS,62.696s bulk insertion and102.636s complete bounded
source/identity reconciliation in102 calls of at most1000 rows per category. Median
combined batch latency was0.997s, maximum2.368s on the shared development machine.
Exact incoming totals were700021 base units; indexed pagination and restart passed.
This SQL-loaded fixture is not Core transaction throughput or public API insertion
throughput. Earlier1m-workflow/7,000,157-linked-record foundation and1,000,003-event
replay/VACUUM evidence is retained rather than repeated. No larger new-path capacity
or hardware power-loss behavior is claimed. Measure deployment-specific real
metadata, Core history costs, disk behavior and concurrency before production use.
