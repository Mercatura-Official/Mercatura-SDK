# Owner-approved SDK4 storage scalability correction

This extends the SDK4 master order. Implement before SDK4.17/18 acceptance;
resume remaining phases autonomously. It does not authorize Core changes, new
runtime dependencies, external databases, public distribution or SDK5.

Audit all lifetime and per-operation guards, insert/lookup/enumeration/reconciliation
paths, indexes/query plans, memory, transaction duration/locking, concurrency,
retention, migrations and recovery. Replace unjustified mandatory lifetime row
ceilings with configurable infrastructure budgets; retain bounded processing.
Use indexed deterministic keyset pages, bounded restartable reconciliation with
persistent continuation and complete exact historical accounting, without starvation
or routine historical materialization/full scans.

Retain permanent customer address ownership, allocated address identities, deposit
and withdrawal identities, duplicate-prevention records, durable signed/submission
evidence and financial/reconciliation history. No deletion to stay below quotas.
Archives must remain verifiably discoverable for correctness/recovery/audit. If full
archival materially expands SDK4, provide safe retention, extensible interfaces and
an explicit production-readiness disposition; do not claim unimplemented archival.

Report database bytes, counts, filesystem capacity, backlog, latency, budgets and
failures with configurable warning/critical thresholds. Exhaustion must roll back
safely and allow recovery without duplicate effects or evidence loss. Preserve the
replaceable backend interface; SQLite is the sole default qualified backend.

Qualify isolated local synthetic representative workflows at100000,250000,1000000
and multiple millions where practical. Cross the former100000 boundary through real
SDK insert/duplicate/ownership paths. Measure insertion, indexed lookups, address
ownership, duplicate detection, withdrawal retrieval, bounded reconciliation and
pagination, concurrent readers/writers, growth, memory, restart and financial totals.
Test exhaustion, process interruption, database errors and failed/interrupted schema
migration with exact identities/accounting/evidence preserved. Document tested sizes
and hardware constraints; never claim unlimited or unmeasured production capacity.

Preserve44a2deb, its confirmed101012-byte evidence and regression coverage. Distinguish
serialized bytes, conventional weight, effective full-byte fee size, verification
cost and row counts. Preserve all original financial, Core, historical and restricted
build safeguards. Register coherent correction commits and qualification evidence,
inspect diffs, push only authoritative origin and verify equality. Final report must
include former/replacement limits, resource policy/defaults, migration/index/page
architecture, measured capacities/performance/resources, retention guarantees,
financial safety, remaining limits, production restrictions and commit/sync evidence.
