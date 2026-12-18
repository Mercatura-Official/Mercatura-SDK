# SDK4-STORAGE-001 coordinated audit and correction disposition

Owner authorization: SDK4_STORAGE_SCALABILITY_REQUIREMENTS.md. Starting source
4fec2cff5d181c322c5179b0018afdc5fd092263. No loss/duplicate execution observed.
Severity MEDIUM: known capacity and availability restriction, with fail-closed
financial gates; not a demonstrated HIGH confidentiality/integrity compromise.
Integrated/final acceptance and unrestricted production readiness remain open until
all dependent work and qualification below is complete.

## Guard inventory and original purpose

The initial storage contract explicitly documented fixed caps as resource bounds;
no measured exchange-lifetime capacity rationale was supplied. Defensive availability
was the intended purpose. That purpose does not justify permanently stopping a busy
exchange at a fixed historical count.

| Guard | Affected paths | Disposition |
| --- | --- | --- |
|100000 local operations|record_operation, audited batch-policy revision|Remove mandatory lifetime ceiling; optional operator quota, transaction counters|
|100000 allocations|reserve_allocation, permanent addresses|Same; never free ownership to reuse capacity|
|200000 requests|preallocation_request, reserve_allocation|Same; idempotency aliases remain retained|
|100000 deposits|recognize_deposit, deposits listing, accounting historical_total|Remove insertion ceiling; bounded page/list adapters; complete consumers use bounded history/settlement/source/Core audit work|
|100000 financial operations|record_financial_operation, credit_request, create_batch|Remove insertion ceiling; retain uniqueness, aliases, receipts, submission evidence and history|
|262144 SQLite pages (normally1GiB)|all durable writes|Optional operator database-byte cap; no mandatory default lifetime byte cap; SQLite/filesystem ceilings remain|
|4096 pending outbox/queue entries|deposit/status/eligibility/credit events, batch queue|Legitimate backpressure, not historical deletion. Outbox budget configurable. Independent durable consumer cursors/replay qualified|
|1000 instances/wallets/consumers;100 nodes|configuration/control-plane lists and subscription fan-out|Explicit current control-plane concurrency/fan-out guards, not financial-history ceilings; configurable control-plane budgets qualified|
|100000 shared submission operations; default1GiB journal|SubmissionJournal identities/evidence/restore holds|Optional quotas/byte policy; durable one-time claims and permanent evidence, no default lifetime ceiling|
|100000 vout;10000 decoded outputs;1000 inputs|single transaction validation/construction|Per-operation protocol/transport safety, unrelated to lifetime rows; preserve|
|metadata262144 bytes/8192 nodes/depth16;lists/batch members/input candidates|single operation|Keep bounded financial metadata, never widen to load history|
|SDK3 events4096 tracked wallet txs,2048 recent headers|RPC poller, JSON event state, accounting known-tx set|Generic SDK3 retained; exchange uses a bounded header stream plus normalized paginated history. Core internal costs explicitly deferred|

## Dependent complexity and indexes

Previous inserts repeatedly COUNTed historical tables inside BEGIN IMMEDIATE, O(n)
per insert, producing O(n²) growth over a long-running instance. Optional lifetime
quotas now consult trigger-maintained counters in O(1), under the same transaction
as the insertion/deletion. Initialization of counters scans old tables once during
the explicit schema8->9 migration. Subsequent opens verify schema/index/trigger
identity and do not recount lifetime rows. Counts cover all version8 tables. A failed
transaction rolls back data and counters together. Counters are capacity metadata,
never customer balances or authorization evidence.

Existing primary/unique keys already protect instance+operation, customer pointer,
genesis+script ownership, genesis+txid+vout deposits/credits/input reservations and
wallet endpoint identity. Added secondary indexes cover wallet deposit keysets,
wallet financial keysets/state/txid, address-pool selection/wallet traversal, pending
outbox, consumer delivery, history by operation, batch container, positive reservation
exposure and credit operation joins. Capacity report retains representative EXPLAIN
QUERY PLAN output and checks no temporary sorting on the exercised keyset paths.

Point ownership/operation/withdrawal lookup uses existing indexes. Fee inspection now
uses a financial operation point lookup instead of enumerating all wallet history.
Read-only store methods use short deferred read transactions instead of taking the
SQLite write reservation. Writes retain FULL/DELETE/FK/BEGIN IMMEDIATE semantics,
parameter binding and process/connection locking. No weakened durability or benchmark
only synchronous/OFF changes. Positive fund-reservation sum uses a partial index.

New export pages order by immutable IDs or(txid,vout), never OFFSET; cursor and page
size are validated. A page releases its read transaction before caller processing.
Default256/max4096 rows, configurable within a bounded65536 implementation safety
ceiling. This bounds rows, not a promise that every row has equal memory cost;
existing metadata-size limits also apply. Legacy materializing APIs fail with a
resource error above their configured limit instead of silently truncating evidence.
They are not the final high-capacity reconciliation API.

## Historical foundation follow-up list (superseded by SDK4.17 closure evidence)

Monitor currently rebuilds assigned-script maps/digests and revisits its bounded
SDK3 transaction map; replace with indexed owned-script probes plus a durable address
revision/continuation protocol. Settlement currently evaluates complete deposit
history per poll; replace with bounded work queues/checkpoints and generation gates.
Accounting currently materializes deposits/financial rows and a historical txid set;
replace with exact indexed incremental/durable reconciliation and a qualified full
historical audit path. Never certify independent keyset pages as one financial
snapshot. Concurrent earlier-key inserts/observation updates require durable revision
or dirty-record handling, not optimistic assumptions. Require safe restart, old-work
fairness and no false READY during incomplete work.

suspend_settlements still enumerates history and needs bounded resumable consequences.
record_accounting_report enumeration is replaced by schema11 wallet hold barriers and
point credit-eligibility consequences; focused component qualification recorded separately.
Consumer rewind/full-history delivery scan RESOLVED in b068dbf: durable per-consumer
positions and stable sequences qualified against1m events and large VACUUM. Queue and outbox budget checks
must avoid repeated lifetime scans. All these remain OPEN, even if storage-only
million-record pages pass. Core polling and financial-path capacity must be qualified
separately before SDK4.17/18 acceptance.

## Retention, archival and backend contract

Default retention is RETAIN_ALL. There is no deletion, address recycling, loss of
idempotency aliases or submission evidence to make room. Original unique constraints
and foreign keys remain, including cross-instance genesis/script and deposit identity
protections. Archive export pages preserve identities and raw stored fields. Export
is not a qualified archive backend: no active-record eviction, archive import,
cryptographic archive manifest or cross-tier duplicate lookup is implemented.
Unrestricted production archival/retention claims are prohibited. A future backend
must preserve globally discoverable uniqueness/ownership/evidence across tiers and
qualify restore/discovery before any active database eviction. Current safe behavior
is expand operator-provisioned disk or halt controlled writes and retain data.

ExchangeStore is structural and backend-neutral. StoragePolicy is SQLite-specific;
page and point-lookup semantics do not expose SQLite connections. SQLite remains the
only supported implementation; PostgreSQL and hosted services are not introduced.
This does not claim horizontal scaling or unlimited SQLite write concurrency.


## Additional shared SDK3 storage dependency found during continuation

Historical observation, RESOLVED component b759f63: SubmissionJournal enforced100000 operations and262144 pages in
sdk/python/src/mercatura/transactions/journal.py. SQLiteEventStore composes that
private storage, so the page cap also affects retained SDK3 event streams. Journal
prepare counts all historical operations before each new operation and scans wallet
recovery scopes; unresolved-state probes need indexing review. These are now explicit
remaining SDK4-STORAGE-001 obligations, not accepted production capacity. Preserve
durable signed/submission evidence, operation uniqueness, recovery holds, explicit
authorization and no-retry behavior while replacing lifetime caps with optional
operator budgets and indexed bounded paths. Historical SDK3 reports/snapshots remain
unchanged; any current SDK3 primitive correction needs separate coherent qualification
and commit. Do not close the coordinated finding while this dependency remains capped.


Other follow-up call bounds: per-operation local/withdrawal histories can grow through
repeated reconciliation/reorganization cycles and need deterministic history pages;
list-returning compatibility adapters must reject oversize rather than materialize.
Wallet role lists have explicit configurable control-plane fan-out budgets. UTXO
selection must request bounded qualified Core results, not first download an
unbounded wallet list before applying the SDK1000-input guard. Core-supported query
options must be verified before use; never fabricate group metadata or globally
optimal selection from a bounded sample. These are concrete remaining coordinated
audit obligations, not claims of qualified scalable live exchange operation.


UTXO follow-up verified: SDK3 blockchain/utxo.py already sends Core maximumCount=
maximum_outputs+1, so RPC response bounding is implemented; do not redo that work.
The strict wallet_unspent completeness API then rejects overflow above its maximum
(up to1000). Exchange callers requiring complete eligible balances/inventory or input
planning therefore need a qualified bounded sample/partition/continuation strategy
without treating samples as complete wallet accounting. Pinned Core coins.cpp
listunspent exposes maximumCount; this is supported RPC behavior, not a Core-change
request. Preserve exact Core validation, maturity/locks/reservations and honest
estimated group counts. This is a remaining operational capacity review, not evidence
of an existing unbounded listunspent response download.


Local backup resource policy review remains: LocalBackupVerifier streams bounded1MiB
chunks, but its configurable byte budget has an absolute1GiB upper bound. Preserve
the default256MiB operational budget and all private-file/header/stability/hash checks;
allow explicitly provisioned larger byte budgets rather than silently blocking growth.
The existing streaming algorithm does not require a new multi-gigabyte benchmark
merely to change validation of the configured maximum. Full Core restore/readiness
claims remain separately qualified, never inferred from a file hash.

## SDK4.17 coordinated closure audit

The current implementation removes mandatory lifetime ceilings from financial/
address/event history and the shared SubmissionJournal. The previous guard table
remains the audit trail; current resource policies, indexes and queue semantics are
in STORAGE.md and SDK4_STORAGE_CLOSURE.json. Native history identities/outputs are
normalized, script ownership uses indexed probes, FIFO dirty work handles earlier
keys and updates, and lazy bounded bootstraps retain durable progress. Settlement,
source accumulation and full Core identity/balance reconciliation no longer call
legacy lifetime list APIs. Pending progress never reports READY. Revision/tip guards
reject stale completion; global wallet recovery/unresolved-operation holds remain.

Legacy list conveniences retain explicit per-operation materialization limits;
wallet/control-plane, active queue, transaction and metadata limits are not lifetime
financial ceilings. Native UTXOs use labeled bounded candidate subsets; partial
liquidity is never a full balance or a reason for automatic replenishment. Native
accounting balances and complete source/identity reconciliation remain mandatory.

All durable identity, address ownership, submission and event audit records retain
RETAIN_ALL behavior. Only applied transient queue work is deleted. Export interfaces
provide no completed archival/eviction backend or additional database backend.
Source/wheel recovery, actual SQLITE_FULL, concurrency, migration, stable sequence/
VACUUM and real process interruption evidence remains applicable; new history
recognition additionally tests atomic outbox failure and process rollback, fenced
leases, migration16, corrupted cursors, missing/unknown identities and stale report
publication. No financial retry/recreation follows expiry, timeout or missing state.

The owner-approved Core-side RPC complexity deferral remains SDK4-HISTORY-001,
not a waiver of SDK bounds, complete accounting or financial authorization. The
new-path100003-payment measurement complements prior1m-workflow/7m-record and
1m-event evidence. Neither is an unrestricted production capacity certification.
Storage closure is conditional on synchronized SDK4.17 acceptance, not this prose.
