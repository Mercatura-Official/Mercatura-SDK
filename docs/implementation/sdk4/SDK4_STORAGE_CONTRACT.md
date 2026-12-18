# SDK4.1 storage and lifecycle contract

SQLite application ID 0x4d455843 identifies exchange databases. Schema version 1 is
created transactionally from an empty private file. Other application IDs, unknown
versions, foreign tables or changed table definitions fail closed. An initialization
failure rolls back all DDL/version changes; no destructive reset or inferred migration
occurs. Future migrations must be explicit, versioned and qualified before adoption.

Tables: ex_instances binds an instance ID to network/genesis/activation/signet/Core
identity; ex_nodes binds (instance,node) to an exact root endpoint; ex_operations
keys (instance,operation) with immutable node/kind/details, state and hashed owner;
ex_history appends state transitions with ordered sequence/timestamps. Foreign keys
enforce node/instance ownership. Reusing IDs with changed details or endpoint/profile
substitution is rejected. Separate exchange namespaces may use the same operation ID
without sharing lifecycle ownership. These tables contain no external trading ledger.

All state writes and claims use BEGIN IMMEDIATE with SQLite FULL synchronization,
DELETE journal mode, foreign keys and transactional compare/update. SQL is parameterized.
SQLite write locking coordinates processes; a process RLock coordinates its shared
connection. Busy waits are bounded at five seconds. Database pages are capped at
262144, instance/node/operation counts at 1000 / 100 per instance / 100000 per instance.
Structured metadata rejects floats, arbitrary objects, excessive depth/node counts
and oversized payloads. Claim tokens and details are hidden in representations.

Only local configuration/observation operations are available in SDK4.1. Their
REQUESTED -> CLAIMED -> COMPLETED or RECONCILIATION_REQUIRED transitions describe local
work, not Core submission or financial execution. Atomic claims use random opaque
tokens; another process cannot reclaim a CLAIMED record merely because its owner
exited or a timeout elapsed. Nonce ownership is checked for transitions. Withdrawal
and external-ledger lifecycles are introduced only in their approved later subphases.

ExchangeStore is the replaceable structural interface. Its implementation must
preserve the same atomicity, uniqueness, identity and failure semantics. Supplied
stores/RPC clients remain caller-owned. Exchange.open explicitly creates the default
SQLite store (or an explicit factory) and closes that store on context exit or binding
failure; it never closes a caller-supplied RPC client. Constructors contact no Core
node and never create/load/unlock wallets. observe/observe_async reuse SDK3 verified
transport and return read-only Core connectivity/sync context; financial readiness
remains false. No financial automation or native cryptography exists in foundation.

The local backend requires a trusted owner-only POSIX directory and regular 0600
file owned by the user. Symlink files and non-private paths fail closed. Directory
creation persistence and FULL-sync commits are requested; hardware/filesystem power
loss and non-POSIX ACL behavior are not claimed qualified. Never put wallet seeds,
RPC secrets, credentials or unnecessary customer identifying information in metadata.
Durability is not distributed atomicity across Core and an external exchange ledger.

## Schema 2 and 3 extensions

Schema 2 adds immutable wallet alias/node/name/public-anchor/roles/custody bindings
and reverified backup metadata. Schema 3 adds allocation requests, allocation records
and customer-current-address pointers. Explicit transactional migrations accept only
the exact qualified prior definitions and preserve operations, history and wallets.

Allocation requests have immutable canonical details and a target allocation. A
preallocation parent has no target; children have individually journaled issuance.
Allocation states RESERVED -> GENERATED -> READY are durable before the next external
boundary. BEGIN IMMEDIATE coordinates customer/pool reservation. An uncertain customer
reservation cannot be displaced by rotation or another request. A pool address changes
from unassigned to one customer atomically and never becomes unassigned again. Rotation
changes only the current pointer; historical customer associations remain intact.
UNIQUE(genesis,script) rejects duplicate scripts even across instances sharing a store.
Allocation/request caps are 100000/200000 per instance, respectively. Backup plans are
persisted before Core backup and cannot change during recovery. Financial crediting
is not implemented by these records. Remote mutation and local persistence remain
non-atomic, requiring explicit label-based reconciliation rather than retries.

## Schema 4: deposit recognition

Explicit schema-3 migration adds monitor policy/status/scan checkpoints, output-level
deposits and notification outbox. Each deposit has a unique genesis/txid/vout key;
allocation, alias, amount and coinbase identity cannot change on observation updates.
Deposit insert/update and outbox insert commit atomically or roll back together,
including resource-cap failures. Repeated identical observations create no new event.
Changed status creates a durable unique event identifier. Customer allocation foreign
keys preserve ownership. Monitor state is held RECONCILING before external polling
and RECONCILIATION_REQUIRED on failure; completed bounded scans retain their digest
and cursor. Notifications are durable before delivery, without distributed atomicity.

## Schema 5: settlement eligibility

Schema 4 migrates transactionally to add immutable wallet settlement policy bindings
and output-keyed eligibility observations, separately from deposits and external
ledger records. Eligibility updates and notification insertion share an atomic local
transaction. Immutable deposit amount and coinbase identity are checked. Loss of
eligibility emits a revocation event. Records retain threshold, amount, observed
confirmations, minimum status and separate 100/101 coinbase facts. A held monitor
causes effective queries to return SUSPENDED/eligible=false, even if full outbox
backpressure prevents an individual durable notification transition. The global
durable monitor gate closes before suspension notifications are attempted. Such
backpressure requires reconciliation and never authorizes external crediting.

## Schema 6: integration accounting and delivery

Schema 5 migrates explicitly to add immutable financial operations, unique deposit
credit requests and operation aliases, accounting gates, event consumers and delivery
acknowledgements. Credit request insertion, uniqueness associations and notification
commit atomically. A deposit cannot gain a second credit request across operation IDs;
aliases preserve the original identity. Pending/settled/reversed/reconciliation-required
states and exact original/reversal receipts record external facts without executing
external mutations. Separate fee/charge columns never change approved deposit amounts.
Withdrawal records are intents until the later reservation/execution schema qualifies.

Consumer deliveries record stable event IDs before returning them; unacknowledged
events replay. Each consumer acknowledges independently. Global outbox backpressure
is released only after every registered consumer acknowledges. Registering another
consumer reopens retained delivery obligations. SQL state changes and acknowledgement
are local atomic operations, never atomic with an external ledger. No automatic
balance correction, external credit retry or financial reversal is implemented.

## Schema 7: authorized withdrawal claims and reservations

Schema 6 migrates explicitly to add immutable instance withdrawal settings, approved
withdrawal lifecycles, globally unique genesis/outpoint reservations and append-only
state history. Owner tokens are hashed; compare/update requires the same claim and
expected state. No automatic lease expiry, owner adoption or input release exists.
Reservation selection and aggregate exposure checks commit atomically. SQL uniqueness
prevents competing input claims. Approved details bind wallet/node/network, amount,
recipient, change anchor, fee limits and authenticated external approval references.

Signed bytes, txid/wtxid and exact recipient-vout mapping persist before submission.
SUBMISSION_PREPARED precedes SDK3 journal preparation/send. Missing completion never
proves non-execution. Ambiguity retains claims, inputs and evidence. Only known
pre-submission cancellation releases input reservations. Confirmation releases pending
fund exposure but retains original input ownership for reorganization safety. Core
presence reconciliation advances the same operation, never creates another payment.

## Schema 8: immutable batches and scheduling

Schema 7 migrates explicitly to add unique active batch membership, a bounded pending
queue, bound batch policy and estimate/measurement evidence. Batch-container
creation and all member attachments commit atomically. An orphan container cannot
pass membership verification. Member approval hashes, original recipient/amount/fee
details and wallet/network scope must match. Each member is excluded from standalone
claims and other batches. Queue entries are removed on attachment, while immutable
container approvals/history retain membership evidence after pre-send cancellation.

The common withdrawal state machine handles construction/funding/signing/verification/
durable preparation/broadcast/reconciliation. Shared submission transitions update
members and approved equal/proportional actual-fee shares atomically. WITHDRAWAL_BATCH containers are
excluded from outgoing financial totals; member WITHDRAWAL amounts/fees are counted
once. Ambiguous batches retain membership, inputs and signed evidence. Only controlled
known pre-send cancellation releases members for explicit requeue/replanning.


SDK4-BATCH-001 separates the configurable byte budget from actual conventional weight.
Legacy policy records retain their explicit byte budget and normalize the absent weight
field to400000. An explicitly authorized revision requires no active/uncertain batch,
uses compare/update against the expected policy and appends an idempotent configuration
operation/history record. Stale workers fail policy comparison before spending. Existing
financial approvals, membership, fees, claims and submission evidence are not rewritten.


SDK4.10 stores payer/allocation/fixed-charge policy and maximum customer debit in
immutable withdrawal approval JSON. Legacy approvals retain exchange/proportional
semantics without identity rewriting. Batch members approve one allocation method;
payers/service charges may differ. Actual network fees remain separate from service
charges and customer-ledger instructions. No recipient amount changes or external
ledger effects occur. Unknown execution/reconciliation suppresses new debit instructions.
No storage schema change was required.


## Schema9 storage scalability foundation (SDK4-STORAGE-001 remains open)

Supersedes earlier lifetime100000/200000 row ceilings and262144-page cap above.
Explicit transactional8->9 migration preserves all version8 tables/identities and
adds ex_storage_counts, transactional INSERT/DELETE counters and operational indexes.
No financial records or original uniqueness/foreign keys are removed. Unknown/changed
schemas, conflicting named indexes/triggers and failed migration remain fail-closed.
Counter initialization scans historical tables once in the migration; routine reopen
does not repeat those counts. Failed/interrupted migration preserves prior state.

StoragePolicy removes mandatory lifetime history quotas, supports optional database-wide
operator row quotas/database-byte cap, minimum disk reserve, connection cache/lock
timeout and warning/critical thresholds. Control-plane fan-out budgets are configurable
separately. Defaults and limitations are in docs/exchange/STORAGE.md. Materializing
compatibility APIs have an explicit per-call budget, fail on excess and never truncate.
New indexed keyset export pages and financial point lookup preserve backend abstraction;
read-only methods use short deferred transactions. Financial writes retain FULL/DELETE/
FK/BEGIN IMMEDIATE and claim/uniqueness semantics. Retention is RETAIN_ALL; export is
not a qualified archive backend. SDK4_STORAGE_AUDIT.md inventories remaining live
monitoring, settlement, reconciliation and consumer replay work. No production-scale
financial workflow acceptance follows solely from a storage capacity benchmark.


## Schema11: durable wallet hold barriers and point eligibility consequences

Explicit version10 migration adds reconciliation_epoch DEFAULT0 to financial rows
and wallet epoch metadata. Earlier schemas migrate explicitly through the equivalent
column addition where financial tables already exist. Strict old-schema validation
and failed-DDL rollback remain enforced; original financial IDs, amounts, approvals,
receipts, signed evidence and historical states are retained.

An accounting failure advances one wallet barrier and closes its accounting gate
instead of rewriting every PENDING/SETTLED historical financial row. Views expose
RECONCILIATION_REQUIRED whenever an operation predates that barrier. READY alone
does not clear those holds; restart preserves them. New operation rows get the current
epoch. Only original verified submitted/confirmed transitions release their specific
operation, including members of a verified batch. Explicit per-operation reconciliation
states remain explicit; cancellation/reversal states are not silently reopened.

An indexed hold-exists query replaces financial-history enumeration before withdrawal.
Loss of deposit eligibility marks its unique credit in the existing atomic settlement
transaction, not a subsequent scan of all credits. Point settlement lookup avoids an
entire history list for a single credit request. These changes do not certify complete
bounded live monitoring, settlement scans or exact incremental wallet reconciliation;
those remain in the coordinated open correction.


## Schema12: bounded local source reconciliation

Four normalized tables hold per-wallet state, FIFO dirty work, per-source contributions
and known-transaction reference counts. Version11 migration only creates metadata and
initializes per-wallet UNINITIALIZED state; it does not scan financial history.
Beginning SourceReconciliation enables lazy indexed DEPOSITS/FINANCIAL bootstrap,
then COMPLETE state. Source changes after activation enqueue or refresh their unique
work key while retaining its FIFO position. Processing deletes transient work, never
financial identities or submission evidence. New keys before a saved cursor cannot
be lost because their source triggers also enqueue them.

A batch atomically commits contribution deltas, known-tx references, pending counters,
source cursor, totals digest and processed revision. Restart/failed transaction
resumes that exact state. Source updates invalidate local completeness until applied.
The pure SDK classifier executes bounded arithmetic under the storage transaction;
no Core RPC or external accounting effects are allowed there. Exact aggregate decimal
strings are bounded at128 digits for memory/processing, with Python integer math.

Local completeness never certifies Core history, active-chain membership, wallet
balance agreement, external ledger state or financial authorization. Those remain
mandatory integration gates. No archive/eviction backend is implemented.


## Schema13 consolidation identity and schedules (qualification in progress)

Explicit12->13 migration appends ex_internal_anchors and ex_consolidation_jobs.
Existing financial rows, source cursors, event sequences/consumer offsets and
submission evidence are unchanged. No historical rewrite or large fixture rebuild.
Table counters/index/trigger definitions remain explicitly checked on reopen.

Internal anchors have permanent(genesis,script) identity and one registered wallet
association. Indexed exclusion guards operate in both directions against deposit
allocations, including preallocations; anchors cannot be updated/deleted. Recording
an anchor is not a Core ownership claim, a customer deposit or spending authority:
the service must independently verify registered wallet identity/ownership first.

Internal source and destination receipt intents commit atomically with authorized
transaction details. INTERNAL_TRANSFER and INTERNAL_RECEIPT are distinct from
DEPOSIT_CREDIT and customer withdrawals. Target amounts require original signed
transaction/output and Core active-chain or mempool proof; same-wallet transfers
reduce expected assets only by actual fee. Verified receipt updates also enqueue
source reconciliation, even when only status changes. Old customer credit identities
and amounts are retained. Source/target receipt uncertainty holds affected operations.

Scheduled jobs retain explicit operation IDs, source alias and immutable deadline.
Due lookup and bounded pending-count guards force the pending partial index rather
than scanning retained completed history. Latest deadline uses the wallet/time index.
Only pending-work capacity uses the configurable batch-queue budget; no lifetime
job count ceiling. Claim/cancellation removes automatic eligibility atomically.
Jobs cannot be deleted or requeued, including across restart and maintenance.

Submitted-claim recovery is explicit compare-and-update against original owner,
state, transaction IDs, signed bytes and journal submission reference. Ownership
rotates into RECONCILIATION_REQUIRED, preserving reservations and all evidence; it
never returns to a broadcasting/funding state. Old in-flight remote execution remains
possible. New claims permit only verification of the original submission. Earlier
interruption without submission evidence stays fail-closed for controlled audit.

This is current implementation work, not completed storage-finding acceptance.
Bounded live history/accounting and complete historical audit remain outstanding.

## Current schema17 continuation

The SDK4.1 limits described above are historical design-stage behavior. The owner-
approved storage correction removes default lifetime financial row quotas. Current
resource policy, retention, normalized history, source/Core identity reconciliation,
and deferred Core-side complexity are maintained in [the storage guide](../../exchange/STORAGE.md).
Schema17's explicit migration preserves financial records and recalculates expanded
source categories by bounded continuation; no historical SDK2 artifacts are changed.
