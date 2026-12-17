# SDK4-STORAGE-001 remaining coordinated work

This is an implementation continuation note, not a claim of completed functionality.
It preserves the first genuinely unfinished requirements after the indexed storage
foundation. No additional owner design approval is required. Keep finding OPEN until
these paths and their qualification satisfy the owner's extension.

1. Replace DepositMonitor's full assigned-script map/digest with indexed script
ownership probes and a transactional per-wallet allocation revision/continuation.
Retain historical address assignment recovery and never treat an assigned address
as new/available merely because it is old. Core identity/recovery/accounting/backup
checks remain authoritative. Durable pending-work order must not starve old work.

2. Remove the exchange's dependence on SDK3's lifetime4096 transaction JSON map.
Do not simply raise that number or prune immutable deposit/submission identities.
Use a normalized durable exchange transaction index and bounded active work. Preserve
SDK3 header/reorganization/event interfaces where suitable. Pinned Core supports
getblock hash+txid listing and wallet gettransaction; bounded block/transaction cursor
recovery is a supported candidate for history, avoiding unbounded listsinceblock
responses after long downtime. Core source is read-only authority. Confirmed-body
pruning, incomplete wallet recovery and unknown known-transaction status must hold
accounting. Empty/missing local completion cannot establish remote non-execution.

3. Add durable versioned reconciliation jobs/work queues and exact per-record
contributions/summaries. Process bounded oldest work with transactional revisions,
compare/update and restartable cursors. Reorg changes must invalidate affected
summaries; partial work never opens READY. Independent export-page snapshots are
insufficient: concurrent earlier-key insert/update handling must be explicit.
Consider dirty-record queues plus retained per-record contributions for routine
work, and a separately qualified restartable complete historical audit. SQL bounded
INTEGER aggregate overflow must not silently corrupt cumulative historical totals.
Python exact integer accounting and canonical report bounds remain explicit.

4. Settlement should evaluate bounded dirty/pending/confirmation-boundary work,
with active-chain ancestry and 24-confirmation policy proof; no full-history rewrite
per block. Deep reorganization fails closed. An anchored stable block is not a
promise of absolute finality. Coinbase remains100 candidate/101 wallet selection.
Close gates before bounded eligibility/reconciliation consequence processing.

5. Replace consumer-wide historical acknowledgement resets/scans with durable
per-consumer replay/delivery cursors and stable IDs. Preserve at-least-once redelivery,
explicit acknowledgements, local atomic recognition/outbox and idempotent consumer
contracts. New subscriptions must not turn a million historical rows into an
unbounded write transaction. No external exactly-once or distributed atomicity claim.

6. Extend monitoring to real durable reconciliation record backlog, bounded processing
latency/utilization and storage failures. Keep optional operator row/database quotas,
page/cache/lock/queue backpressure and physical exhaustion rollback protections.
Retention remains RETAIN_ALL. Export pages are not an eviction/archive subsystem;
archive discovery/manifest/import/cross-tier uniqueness requires separate completed
implementation/qualification before any active-history removal.

7. Qualify complete bounded financial paths at representative capacity, process exits
and database failures, plus source/wheel, historical/Core checks and actual Core
fixtures where required. Current storage-only million-workflow benchmark does not
satisfy live Core/accounting throughput. Repeat expensive unchanged tests only when
their inputs actually change. Register coherent correction commits, push/equality.

8. SubmissionJournal has its own100000-operation/262144-page ceiling, shared by
SQLiteEventStore. Replace mandatory lifetime guards with qualified configurable
resource budgets, indexed unresolved/recovery probes and retained submission evidence;
qualify migration, exhaustion, duplicate identity and no-retry protections. Preserve
the existing GLOBAL any-wallet-recovery hold: only the explicitly permitted lock/
unlock/rescan methods on an exactly matching recovery scope may proceed. Replace
full scope enumeration with an any-row probe plus an exact-scope probe, not a
scope-only test that accidentally releases other wallets. This
shared dependency is part of the coordinated correction, not an exemption.

Then continue SDK4.12 consolidation and sweeping with exact internal asset provenance,
source/target wallet identity, retained customer accounting and common transaction
safety; schema versions must advance from the now version9 storage foundation.
Continue all remaining phases through18, mandatory full historical suites at14/17/18,
owner acceptance, no SDK5. Final correction/SDK4 acceptance remains prohibited until
all mandatory gates pass. Independent defect/security corrections stay separate.
