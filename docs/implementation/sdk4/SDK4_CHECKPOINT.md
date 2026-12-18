# SDK4 execution checkpoint

Read SDK4_RESUME.md first for current compact state; subsequent sections retain
chronological evidence and superseded intermediate statuses.

Starting/accepted SDK3 commit: e3f942e6174fec9a3d54f209ec517f6b0a3ac431.
Pinned Core: a2e485bfa85c621a9dbace3e6a587544ac3fafdd, v1.0.4.
Authoritative origin: https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK; main.

Initial audit: clean working tree; local/origin/authoritative equality; noninteractive
fetch authenticated; historical SDK3 snapshot 139 files and all 110 historical hashes
verified. Core tracked files/binary digests intact. Existing qualification evidence
reused for unchanged inputs. SDK3 accepted by owner in SDK4 order; old report's
pending-owner wording is historical, not an unresolved acceptance condition.

Original SDK4 order recorded verbatim. SDK4_TRACEABILITY.json tracks all 18 approved
subphases, weights and 268 letter requirements. Current exchange requirements record
the explicit 24-confirmation supersession without changing SDK2 artifacts.

SDK4.1 complete and synchronized at 0178b76851657ea5985ef9cce20b76f8fdbc930f.
SDK4.2 complete and synchronized at 0ba3a86a4921c4fa2947bc7d12108d6cf9d1db42.
SDK4.3 complete and synchronized at 9f7442c56a270af0b1a35b7fd265dfa4e80a2b9f.
SDK4.4 complete and synchronized at d4cf8d38ee3a0497e439ddf2606e1cfdf9f968a3.
SDK4.5 accepted and synchronized at 0321ef60721b3bf466c88455c1129a13d21fd540.
SDK4.6 complete and synchronized at 6e3bc0a21f3b418a1768238adead1405e3e56394.
SDK4.7 complete and synchronized at 7302bca5daa719f8db46136a9a519572394fb186.
SDK4.8 complete and synchronized at 295a748841d0bf0669f519bb457678788c0ca52f.
SDK4.9 accepted and synchronized at7fb8b401f0892b094625bd5a1c122cc6aa2b766b.
SDK4-BATCH-001 accepted/synchronized at44a2debe75400765736ddd9f4a7be880be3494ad.
SDK4.10 accepted/synchronized at1f9461fbf672540df672a61205ce3c3db9a2b7f4.
SDK4.11 accepted/synchronized at4fec2cff5d181c322c5179b0018afdc5fd092263.
SDK4-STORAGE-001 owner-approved correction in progress before SDK4.12. Current interrupted work is the owner-approved storage correction before SDK4.12.
SDK4.1–11 implementations are retained; SDK4.12–18 remain pending. No SDK5 work.

Verified SDK4 progress: 65%; overall SDK: 30.20%. Count progress only after each required
test/audit/commit/push/equality gate passes. Mandatory full historical reruns at
SDK4.8/.14/.17/.18 and whenever relevant inputs/environment change. Accumulated units,
historical hashes and Core integrity at every numbered boundary. Preserve medium
builder controls and requalify exact expanded wheel inventory at each addition.


## SDK4.1 qualification

Implemented exchange namespace, immutable instance/network policy (24 deposit
confirmations; automated finance disabled), exact bounded metadata, replaceable
ExchangeStore and private SQLite schema 1/application ID MEXC. Durable operation
identity/conflict checks, atomic process claims, local audit history, instance/node
profile/endpoint binding, default owned-store factory and synchronous/asynchronous
read-only observations reuse qualified SDK3. No financial mutation is exposed.

Five foundation units added: accumulated source suite 93 passed; same 93 passed
in a fresh isolated wheel-only venv. Two disposable Core nodes qualified independent
instances/nodes, sync/async observations, store ownership and no wallet/state mutation.
Migration failure rollback, unknown-schema rejection, reopen/idempotency, immutable
conflicts, cross-instance isolation and two-process single-owner claims passed.
Historical 110 hashes, unchanged historical inputs, pinned Core source/binaries and
139-file immutable SDK3 snapshot passed. Unchanged 3840/0 historical evidence reused.
Build expanded deliberately to exact 35 files (three exchange modules), with explicit
package/data configuration and no runtime dependencies. Seven dependency versions,
494 RECORD files and 21 licenses reverified; MEDIUM restrictions retained, no upgrade.
Packaging evidence: SDK4_1_PACKAGE_QUALIFICATION.json.

Current mutable Python guide distinguishes generic SDK3 six-event threshold from
SDK4 ordinary exchange settlement at 24; frozen SDK2 artifacts remain unchanged.
Traceability SDK4.1.A–L locally qualified. Containing implementation commit completes
only after audited push/equality. Then SDK4 3%, overall 25.24%; immediately resume
SDK4.2 wallet roles, identity, recovery and health. SDK5 remains prohibited.


## SDK4.2 implementation/qualification in progress

Schema 2 adds immutable wallet role/anchor bindings with transactional version-1
migration and cross-instance same-endpoint/wallet exclusion. WalletRegistry delegates
explicit Core create/load/lock/unlock/backup to SDK3, uses Standard PQ public anchors
for locked-wallet identity checks, supports combined/multiple roles, reports exact
confirmed/pending/immature/locked/eligible balances and conservative recovery/backup/
journal readiness. Cold role labels never claim offline isolation. Local backup
preflight/permission/header/hash checks and health-time re-verification are bounded;
external backup attestation is an explicitly unqualified application extension.
SDK3 journal gains a read-only has_unresolved query; no retry or claim-release rule
is changed. New journal visibility regression plus three wallet tests: current
accumulated units 97 passed. The first fixture attempted restore into an existing
wallet directory; corrected to a distinct name without deletion/overwrite. A complete
fixture pass covers encrypted roles, identity rejection, explicit unlock policy,
backup/restore and 100/101-policy eligible vs immature/locked balances. Final updated
fixture adds missing-backup and pending-journal suspension; live rerun and final
installed-wheel qualification are underway. No SDK4.2 acceptance/progress claimed yet.


## SDK4.2 qualification complete locally

Final live fixture passed encrypted create/load, multiple/combined roles, wrong-wallet
anchor rejection, default-denied/bounded explicit unlocks, backup preflight/hash,
missing-backup suspension, restored-wallet rescan gate, mature/immature/locked/available
balances, and pending submission-journal suspension. All disposable resources cleaned.
Three exchange-wallet units plus one journal visibility unit added: accumulated source
and freshly installed isolated-wheel suites each passed 97 tests, zero skips/failures.
Schema 1->2 migration preserves existing operations and history; initial migration
failure/unknown schema regressions still pass. Expanded inventory exactly 36 files;
no new dependencies. Seven pins / 494 RECORD files / 21 licenses reverified. All 110
historical hashes, pinned Core source/binaries and immutable 139-file SDK3 snapshot
passed; unchanged 3840/0 historical evidence reused.

Guide docs/exchange/WALLETS.md explains Core's absent native UUID, v2 public ownership
anchor scope/limits, no cold-isolation inference, exact overlapping balance categories,
local vs externally attested backup verification, MercaWeave economics/group eligibility,
backup/recovery and the 24 vs 100/101 policy distinction. The backup hash is not
misrepresented as a full restoration proof; an actual fixture restore separately
passed. No automated unlocking/spending, Core changes or unrelated file/process changes.
After audited push/equality, SDK4.2 accepted: SDK4 8%, overall 25.64%. Immediately
continue SDK4.3 customer allocation/rotation/preallocation and recovery-safe distribution.


## SDK4.3 qualification complete locally

Durable address requests, opaque operation labels, permanent customer associations,
explicit rotation and one-time preallocation are implemented over schema 3. Core
issuance is never retried. Distribution requires unique owned-script evidence,
qualified authenticated MercaWeave metadata where applicable, durable association
and a new verified local Core backup. Explicit lost-reply reconciliation can release
only the matching address-issuance journal claim after association; it cannot release
signing, broadcasting, backup or other mutations. Missing labels remain UNKNOWN and
reserved. Interrupted/ambiguous backups hold distribution; no inferred non-execution.
Shared local Core filesystem is required for this qualified allocation backup path.

Five added units cover reservation/reopen/conflict/rotation, pool non-reassignment,
concurrent customer reservation, version-2 migration and address-only reconciliation.
102 accumulated source and isolated installed-wheel tests passed; targeted migration
preservation rerun passed after strengthening its existing-wallet fixture. Live Core
Standard PQ/MercaWeave issuance, authenticated group records, permanent lookup,
rotation, pool consumption, lost actual RPC reply, failed post-RPC local persistence,
explicit reconciliation, unknown-label hold and database reopening all passed. No
skips or substituted mocks in the live fixture. All temporary resources cleaned.

Exact expanded wheel inventory: 37 files. Seven pins / 494 RECORD files / 21 license
digests reverified; zero runtime dependencies; MEDIUM builder restrictions retained.
110 historical baseline hashes, unchanged historical inputs, Core source/binaries
and immutable 139-file SDK3 snapshot passed. Unchanged 3840-check historical evidence
reused. Reviewed current diff and package inventory; frozen SDK2 artifacts unchanged.
Address guide includes role-specific MercaWeave economics, groups, UTXOs/batching,
issued-range backup/recovery and operational limits. SDK5 not started.

Containing commit is accepted only after push and origin equality. Then SDK4.3 is
13% cumulative SDK4 / 26.04% overall. Immediately proceed to SDK4.4 deposit detection
with durable output identity, historical recovery and fail-closed monitoring.


## SDK4.4 qualification complete locally

Schema 4 and DepositMonitor implement durable genesis/txid/vout recognition, exact
amounts, retained customer allocation linkage and an atomic notification outbox over
SDK3 durable RPC polling. Confirmation/active-chain checks, conflict/replacement
metadata, UNKNOWN vs absence distinction, bounded catch-up/revisit checkpoints,
pruning/synchronization/recovery gates, duplicate suppression and conservative monitor
status are implemented. Pool assignment changes trigger a bounded history revisit.
No external ledger credit or financial mutation is performed. Current qualified
history starts at genesis; nonzero/pruned starts fail closed rather than inventing
allocation birth-height evidence. Documented caps: 4096 SDK3 tracked wallet txs,
2048 recent headers, 128 exchange events/history revisit txs per call, 10000 outputs
per transaction, 100000 deposits and 4096 pending notifications. Cap failure suspends
monitoring and preserves records for reconciliation.

106 accumulated source tests and 106 fresh isolated-wheel tests passed. Four new
deposit units cover output identity/exactness/status deduplication, actual SQL outbox
fault rollback, monitor policy/reopen/suspension and schema-3 migration preservation.
Schema-2 migration fixture adjusted to remove all later tables before replaying its
migration; no historical source change. Live isolated Core passed mixed Standard PQ/
MercaWeave multi-output deposits, mempool detection, repeated address payments,
confirmation loss/reconsideration, injected read-only UNKNOWN status, held readiness,
durable reopen and downtime recovery. An initial fixture idle connection failed after
mining; fixture now uses the already-qualified bounded read-only retry setting of 2.
Controlled financial mutations still never retry. Final live fixture passed and
cleaned only its own temporary resources.

Exact wheel inventory 38 files; zero runtime dependencies; 7 pins / 494 RECORD files /
21 licenses reverified. Restricted-build MEDIUM controls retained. All 110 historical
hashes, unchanged historical inputs, Core source/binaries and SDK3 139-file snapshot
passed; unchanged 3840-check historical result reused. Reviewed current diff and
role-specific MercaWeave monitoring guide. No SDK5, Core or frozen SDK2 changes.

Containing commit awaits push/equality. Once synchronized: SDK4.4 cumulative 20%,
overall 26.60%. Immediately continue SDK4.5 confirmation/settlement eligibility,
24-confirmation default and exact minimum/tier/coinbase distinctions.


## SDK4.5 qualification complete locally

ConfirmationPolicy and SettlementEngine separate detection, current eligibility and
external customer-ledger crediting. Ordinary default24, strictly increasing amount
tiers with nondecreasing confirmations, zero-confirmation rejection, configurable
exact minimum, retained below-minimum units, active-chain checks and suspension on
unreliable accounting are implemented. Coinbase records independently expose100
next-candidate consensus eligibility and101 normal wallet selection; default credit
eligibility conservatively requires at least101 (and any higher amount tier).
No Core behavior or compatibility baseline change. Schema5 migrates from4 and adds
immutable settlement policy plus output-keyed eligibility. Updates/outbox are atomic;
revocation events identify eligibility loss. Effective queries return suspended when
the durable monitor gate is held, including full-outbox backpressure. No external
ledger credit, financial reversal or exactly-once/distributed-atomicity claim.

112 accumulated source and112 freshly installed wheel tests passed. Four policy
units and two durable eligibility/migration units added. Actual isolated Core fixture
passed23/24/25 ordinary boundaries, exact minimum/amount-tier evaluation of live
deposits, two-block reorganization below settlement, durable revocation, reattachment,
incomplete-accounting suspension and recovery. It reuses the qualified deposit fixture
rather than duplicating mining/setup code. Coinbase100/101 policy units supplement
the unchanged prior actual Core maturity evidence. No test skipped or marked passed
without execution. All owned temporary Core processes/datadirs cleaned.

Exact wheel39 files, zero runtime dependencies, seven pins /494 RECORD files /21
license digests reverified. MEDIUM restricted-build conditions retained.110 baseline
hashes, unchanged historical inputs, pinned Core source/binaries and SDK3 immutable
139-file snapshot passed.3840 unchanged historical checks reused. Reviewed diff and
role-specific MercaWeave settlement guide: grouping does not change confirmations,
finality or recovery gates. No SDK5 or frozen SDK2 changes.

Containing commit awaits authoritative push/equality. Then SDK4.5 cumulative25%,
overall27.00%. Immediately continue SDK4.6 exact accounting, idempotent external
credit requests, durable event acknowledgements and Core reconciliation reports.


## SDK4.6 partial implementation inventory

Uncommitted schema6 financial operation/unique credit request/operation alias tables,
accounting gates, per-consumer durable delivery and acknowledgement tables, plus
accounting.py service/protocol/report models. Credit requests require fresh Core-backed
eligibility and exact reconciliation; duplicates map to one operation/event. External
receipts/reversal receipts record explicit owner-attested effects without invoking
external financial mutation. Withdrawal accounting intents are durable only; execution
and reservations remain SDK4.7. Reconciliation compares exact known flows against
Core trusted/pending/immature balances and wallet history; unexplained/missing/conflicted
transactions close the accounting gate. Reports do not conceal discrepancies through
adjustments. Existing nonzero unexplained wallet balances require operator reconciliation.
Six unit cases drafted (five initially passed; strengthened reversal/migration rerun
pending). Live accounting extension, final accumulated/wheel tests, documentation,
audit, commit and push remain. No SDK4.6 acceptance claimed; resume those gates.


## SDK4.6 qualification complete locally (supersedes partial inventory)

AccountingService, explicit idempotent consumer protocol, redacted operation/report
models and schema6 implement exact integration accounting separate from trading
ledgers. Unique deposit credit requests/aliases and immutable withdrawal accounting
intents preserve operation identity. Credits require refreshed eligibility and Core
reconciliation. No SDK external-ledger execution or automatic retry occurs. Explicit
credit/reversal receipts retain owner-attested external facts; reversal records never
perform or presume recovery. Reconciliation holds do not auto-clear with a later
matching report. Network fees/customer charges remain separate. Per-consumer durable
at-least-once delivery/replay/acks preserve event IDs and independent obligations.

Reports compare Core trusted/pending/immature totals and tracked history with exact
recognized flows; missing/unexpected/conflicted/unknown evidence or differences hold
affected finance. Historical turnover uses SDK3 bounded historical integers. Reports
export bounded transaction summaries and no customer identity/credential fields.
Zero unexplained opening balance is the current accounting baseline; nonzero unexplained
existing-wallet funds require explicit qualified provenance, never balance adjustment.
Withdrawal intents do not execute/reserve funds until SDK4.7. Treasury integration
and controlled operator recovery remain their later approved subphases.

118 accumulated source and118 isolated installed-wheel tests passed. Six accounting
units cover concurrent unique credits, immutable receipts/reversals, independent
consumer replay/reopen/acks, exact discrepancy holds, actual SQL outbox fault rollback
and schema5 migration. Final actual isolated Core fixture passed exact423-unit Core
balance/history reconciliation, unique credit requests/aliases, explicitly synthetic
idempotent external consumer/receipt (not a real exchange ledger), independent acks,
credited-deposit reorg hold without automatic external reversal, persistent hold after
reattachment and unexpected10-unit owned-address payment causing exact discrepancy/
new-credit suspension. Initial fixture report assertion incorrectly matched the
customer-charge field as identity data; corrected assertion, complete rerun passed.
All temporary resources cleaned. No skipped/unexecuted cases counted.

Exact wheel40 files; zero runtime dependencies. Seven pins /494 RECORD files /21
license digests reverified. MEDIUM restricted-builder conditions retained.110 historical
hashes, unchanged historical inputs, pinned Core source/binaries and139-file SDK3
snapshot passed; unchanged3840 historical checks reused. Reviewed diff/SQL financial
boundaries and role-specific MercaWeave accounting guide. No SDK5/Core/frozen SDK2 changes.

Containing commit pending authoritative push/equality. Then SDK4.6 cumulative32%,
overall27.56%. Immediately resume SDK4.7 explicit withdrawal authorization, immutable
approved details, atomic claims/input+fund reservations and separated SDK3-backed
construct/fund/sign/verify/durable submission/broadcast/reconciliation APIs. Do not
release claims/reservations on timeout or recreate ambiguous submissions.


## SDK4.7 partial implementation inventory

Uncommitted schema7 adds immutable withdrawal settings/approvals, claim-owned lifecycle,
exact reserved input/fund records and durable state history. withdrawals.py delegates
construct/fund/sign/verify/broadcast to SDK3 in explicit steps. Signed raw identity,
output mapping and SUBMISSION_PREPARED persist before send; ambiguous execution holds
inputs/claims and cannot be cancelled/recreated. Explicit Core-presence reconciliation
verifies exact signed identity, active confirmation evidence and no automatic resend.
Input reservations persist after broadcast/confirmation; only known pre-send cancellation
releases them. Claims have no automatic timeout recovery. External approval adapter gets
immutable details and returns distinct authenticated approver references; only a digest
of bounded evidence is stored. Instance-wide limits/policy settings are immutable.

WithdrawalService requires AccountingService for the same registry/wallet, refreshes
Core-backed reconciliation before spending and checks Core wallet/backup readiness.
Qualified current pattern combines deposit/hot roles; dedicated hot funding provenance
is completed through later treasury workflows rather than silently accepting unexplained
funds. Change currently uses the registered owned Standard PQ public anchor, avoiding
new unbacked group issuance during funding. Resource/input/fee safety stays in SDK3.
Five SQL lifecycle/claim/reservation/cancellation/migration tests initially passed.
Live fixture sdk4_withdrawal_qualify.py in progress; approval-input immutability guard
added during review, requiring final live/source/wheel qualification. No SDK4.7 gate
or progress claimed yet. Final docs, audit, traceability, commit/push remain.


## SDK4.7 qualification complete locally (supersedes partial inventory)

Six withdrawal units plus final accumulated suite:124 source and124 freshly installed
wheel tests passed. Schema6 migration, immutable settings, exclusive durable worker
claims, concurrent claim contention, unique input reservations, aggregate exposure,
known pre-send cancellation, signed identity before submission and ambiguity retaining
claims/inputs/evidence passed. Approval adapter receives immutable request/evidence;
raw external evidence is not stored. Default explicit authorization and external
multi-person authenticated-provider contracts are distinct and documented.

Final actual isolated Core fixture passed Standard PQ and MercaWeave recipients and
spending inputs, verified external two-approver contract, immutable payout guard,
explicit construct/fund/sign/validate/broadcast, exact recipient/change/input/fee
verification, signed raw/txid/wtxid/output mapping persistence, cancellation after
signing before send, exactly one send with dropped actual successful Core reply,
held cancellation/recreation, presence reconciliation, confirmation, reorg hold and
reattachment without recreation. Core wallet accounting reconciled after three actual
withdrawals. External approver authentication is explicitly fixture-owned/synthetic,
not claimed SDK identity cryptography. All temporary resources cleaned. Final live
rerun covers the immutable adapter guard; no skipped/unexecuted tests counted.

Exact wheel41 files, zero runtime dependencies; seven pins /494 RECORD files /21
license digests reverified. Restricted-build MEDIUM controls retained.110 baseline
hashes, unchanged historical inputs/validators, pinned Core source/binaries and SDK3
139-file snapshot passed. Unchanged3840 historical checks reused; complete rerun is
mandatory at SDK4.8 next. Reviewed financial diff and withdrawal/MercaWeave guide.
No SDK5/Core/frozen SDK2 change. Current change is the registered Standard PQ anchor;
current complete role pattern combines deposit/hot with proven incoming provenance.
Later treasury workflows qualify dedicated hot funding rather than guessing opening
balances. No automatic unlocking, retries, lease expiry or financial compensation.

Containing commit awaits authoritative push/equality. Then SDK4.7 cumulative39%,
overall28.12%. Immediately start SDK4.8 reusable ordered unsigned raw construction,
qualified funding/raw signing and Core PSBT conversion/processing/finalization with
repeated identical/different/multiple/mixed outputs and exact index mapping. Keep the
primitive outside exchange-specific code. Do not close repeated-destination backlog
until dedicated actual raw+PSBT qualification and full historical suite pass.


## SDK4.8 partial implementation inventory

transactions/ordered.py provides bounded ordered unsigned native wire serialization
without independent cryptography, repeated outputs preserved, plus exact final/funded
recipient index verification. TransactionClient.construct_ordered delegates Core decode;
psbt_convert uses Core converttopsbt (signature data forbidden), then explicitly
non-signing walletprocesspsbt metadata enrichment with a journal record tagged sign=false.
Normal SDK3 PSBT processing/finalization and fee/acceptance/broadcast gates remain.
No joinpsbts, standalone utility or Core modification. Two initial serializer units
passed. Dedicated actual raw+PSBT repeated-destination/mixed input+output/change-index
fixture running; full3840 historical gate running. Final source/wheel qualification,
expanded42-file inventory, documentation, closure of backlog only after proof, final
audit/traceability/commit/push remain. No SDK4.8 acceptance/progress claimed yet.


## SDK4.8 qualification complete locally (supersedes partial inventory)

Reusable ordered_unsigned/construct_ordered and verify_ordered_outputs live outside
exchange abstractions. Every requested output remains separate and ordered, including
identical/different repeated destination amounts. Core funding validates exact inputs,
recipients/change/fees; direct Core raw signing or converttopsbt plus explicitly
non-signing walletprocesspsbt metadata enrichment feeds existing Core PSBT processing/
finalization. PSBT conversion rejects existing signatures, zero/excessive inputs and
excessive outputs before wallet processing. Journal evidence tags metadata enrichment
sign=false; no independent cryptography, signature discard, automatic mutation retry,
joinpsbts ordering, standalone utility, Core change or silent output merging.

128 accumulated source and128 fresh isolated installed-wheel tests passed. Four
ordered units cover exact repeated integer outputs, input/sequence/locktime, duplicate/
signed/coinbase/wrong-network/resource rejection and early PSBT conversion guards.
Final exact source actual-Core fixture passed four raw+PSBT cases: identical outputs,
different repeated amounts, multiple repeated destinations, mixed Standard PQ/MercaWeave
inputs+outputs, change at beginning/middle/end and exact caller-vout mapping. Both
raw and PSBT broadcasts were confirmed. Changed recipient amounts and incorrect change
mapping were rejected. Metadata-only PSBTs remained unfinalizable until explicit Core
signing. Initial mixed-case fixture reused a Standard PQ UTXO spent by an earlier
case; missing-prevout rejection correctly held the journal. Isolated fixture lock
now protects that dedicated input until its case, then explicitly unlocks it. No
SDK financial validation was weakened. Final rerun after the resource guard passed.
All owned temporary resources cleaned; no skipped/unexecuted cases counted.

Mandatory complete historical rerun passed3840 checks /16 suites /0 failures;
SDK4_8_HISTORICAL_QUALIFICATION.json records validator hashes and private logs.110
historical hashes, unchanged frozen inputs/validators, Core source/binaries and SDK3
139-file snapshot passed. Exact wheel42 files, no runtime dependencies; seven pins /
494 RECORD files /21 licenses reverified. Restricted-build MEDIUM remains mitigated
open; source distributions/public publication remain unqualified/unauthorized.

Current patch register records repeated-destination runtime resolution: restriction
is Core RPC ParseOutputs, not consensus. Original SDK3 RPC constructors retain their
restriction; new ordered API is explicit. Historical SDK3 report/SDK2 baseline remain
unchanged. Compatibility matrix and role-specific exchange ordered/MercaWeave guide
record current qualification and economic/recovery limits. Coinbase100/101 and deferred
Core review remain unchanged. Reviewed final financial diff and exact inventory.

Containing commit awaits authoritative push/equality. Then SDK4.8 cumulative45%,
overall28.60%. Immediately resume SDK4.9 batched withdrawals with durable immutable
membership, separate repeated outputs, exact operation-vout mappings, shared safety
primitives, explicit batching enablement and no replanning after ambiguous submission.
Do not begin SDK5. Mandatory next full historical rerun at SDK4.14 (and17/18).


## SDK4.9 partial implementation inventory

Uncommitted exchange/fees.py provides exact deterministic largest-remainder proportional
network-fee attribution needed for batching (broader fee policies remain SDK4.10).
exchange/selection.py drafts bounded economic input plans using existing Core-authenticated
MercaWeave metadata and pinned witness/cost constants; no independent cryptography or
assumption that all v3 inputs share a group. Initial uncommitted schema8 adds batch
membership, queue, immutable policy and selection evidence; generic withdrawal transition/
hold/cancel hooks synchronize member states/fees, but batching is NOT yet wired or tested.

Resume by completing atomic batch-container creation+membership, then extend common
WithdrawalService recipient verification/construction for ordered multiple outputs,
per-member fee caps and membership proof. Reuse the exact same fund/sign/validate/
durable prepare/broadcast/reconcile path. Batch financial container kind must remain
WITHDRAWAL_BATCH (excluded from outgoing totals); each member WITHDRAWAL gets its share
of the actual network fee and same txid so accounting sums payout/fee once. Keep durable
unique membership preventing single execution or rebatching after ambiguity. Cancel only
known pre-send containers; preserve immutable membership in container approval/history.
Queue entries should be removed at attachment so its4096 cap is active rather than lifetime.
Atomic create must avoid an executable orphan container if member attachment fails.

Then implement batches.py explicit enablement, bounded max-size/interval/urgency planning,
deterministic splitting and resource bounds before submission; conservative SDK serialized
bytes100000 (guarantees conventional weight<=400000; full-byte fees remain distinct), maximum
verification cost16000 (MAX_BLOCK_SIGOPS_COST80000 /5). Core final acceptance stays authority.
Source constants not baseline modifications. Initial economic selector returns selected
candidates; store reservation rechecks uniqueness atomically. Common single withdrawal
behavior must remain qualified. Add unit, actual mixed/repeated and larger-batch fixtures,
source/wheel accumulated and110/Core gates; requalify expanded exact wheel inventory.
No SDK4.9 acceptance yet. SDK4.10+ unstarted; no SDK5. No running resources recorded here;
all SDK4.8 Core fixtures ended and cleaned before SDK4.9 edits.


## SDK4.9 qualification complete locally (supersedes partial inventory)

Resume audit recovered HEAD/origin/main/authoritative FETCH_HEAD295a748 exactly,
noninteractive authentication working, no staged/unexpected files and no owned live
SDK4 workers or temporary Core daemons. All partial implementation preserved. Completed
interrupted source/wheel results were collected without rerunning unchanged expensive
fixtures:139 accumulated source tests and139 freshly installed-wheel tests passed.
Full110 historical hash/pinned Core integrity reverified after resume; unchanged3840
SDK4.8 historical result reused. SDK3 immutable139-file snapshot remains valid.

Schema8 and BatchWithdrawalService add explicit enablement/authorization, immutable
atomic container+membership, separate recipient outputs, deterministic queued priority/
timestamp/identifier scheduling and bounded chunking. Original approval hashes and
scope/amount/destination/fee details are rechecked. Members cannot execute alone or
join another batch. Generic withdrawal steps retain all Core/journal/claim/reservation
protections. Actual network fees are attributed exactly by proportional largest
remainders without payout deductions; container totals are not double-counted.
MercaWeave group metadata comes from existing authenticated Core proofs; bounded
input plans compare economic input overhead and never claim global optimality.
Public witness measurement counts signatures/groups/bytes/cost; Core alone validates
cryptographic authorization. Estimated/final resource and fee limits remain separate.

Final actual-Core fixture passed all previous single-withdrawal scenarios plus a
250-member batch with repeated Standard PQ/MercaWeave destinations and varied20–24
base-unit payouts (5500 total), unique per-operation vout mapping, exact per-member
fee totals, deterministic scheduling/splitting, reserved Standard PQ large input and
an economical two-input MercaWeave group with one actual authorization signature.
A dropped successful batch-send reply caused one send, all members held, no rebatch/
standalone execution, then same-transaction reconciliation/confirmation. Final Core
wallet balance/history reconciliation passed. All owned temporary nodes/datadirs
cleaned. No skipped/unexecuted cases counted. Synthetic external two-person approval
provider remains explicitly a fixture contract, not SDK identity cryptography.

An early fixture assertion assumed insertion order; actual scheduling correctly used
persisted priority/time/identifier order, returning all250 operations in64/64/64/58
chunks. Corrected the assertion and added a public scheduler test with deliberately
non-monotonic stored timestamps. No production financial safeguard was weakened.
Docs now precisely distinguish the conservative SDK100000-byte cap from Core's
400000 conventional-weight ceiling and full-byte fee accounting (no fee witness
 discount). Core16000 verification-cost policy remains separately checked.

Exact45-file wheel qualified, zero runtime dependencies; seven pins/494 RECORD files/
21 license digests reverified. Restricted-build MEDIUM remains open/mitigated, no
builder upgrade or public distribution. Role-specific MercaWeave batching guide and
storage/compatibility/patch records updated; historical SDK2/Core source/binaries
unchanged. Reviewed actual financial/SQL diff and inventory. No SDK5 work.

Containing commit awaits push/equality. Then SDK4.9 cumulative52%, overall29.16%.
Immediately continue SDK4.10 fee policy/estimation/allocation, preserving approved
payouts, exact integer accounting and explicit customer fee authorization.


## SDK4.9 accepted / independent resource correction

SDK4.9 committed and pushed as7fb8b401f0892b094625bd5a1c122cc6aa2b766b; HEAD/origin
were equal and tree clean before the correction. Last accepted weighted52% /29.16%
overall. Owner asked why100k: investigation confirmed it was an overly conservative
SDK guard, not a mandated Core serialized-size ceiling. Independent LOW functional
finding SDK4-BATCH-001 removes that restriction without introducing fee discounting.

Uncommitted correction adds default400000-byte separately configurable budget (existing
transport bound), actual400000 conventional-weight guard and existing16000 cost guard.
Estimates and final pre-broadcast measurements check byte and weight limits separately.
Existing stored budgets remain unchanged; explicit audited reconfiguration is permitted
only without active/uncertain batches. Stale workers reject the changed policy. Legacy
missing maximum_weight normalizes to400000 without weakening stored byte budgets.

Actual pinned Core fixture sdk4_batch_resource_qualify.py passed:101012 serialized
bytes,103766 conventional weight,19 PQ signatures, Core full-byte fee_size101012,
confirmed same batch and exact final wallet reconciliation. Explicit policy revision
was exercised. All temporary fixture resources cleaned. Focused policy/revision/resource
unit tests pass. Final accumulated source/wheel runs are being collected; then audit,
commit this correction separately, push/equality and resume SDK4.10 immediately.
Do not repeat unchanged SDK4.9 large-batch or historical3840 qualification unnecessarily.


SDK4-BATCH-001 final source and fresh isolated-wheel suites each passed141 tests,
zero skips/failures. Exact45-file inventory, seven pins/494 RECORD/21 licenses,
110 baseline hashes, Core source/binaries and SDK3 snapshot passed. Complete3840
historical result unchanged/reused. Reviewed actual byte/weight/configuration diff;
no fee discount or financial accounting change. Containing independent corrective
commit awaits push/equality; immediately continue SDK4.10 after synchronization.


## SDK4.10 partial implementation inventory

Uncommitted fees.py adds explicit exchange/customer payer and equal/proportional
allocation policies, separate fixed service charges and maximum customer debit,
Core relay/mempool/estimate quotes with no unavailable-estimate fallback, full-byte/
verification-cost fee sizing, Core-validated signed-candidate measurement and honest
estimated/measured comparison. Customer-paid fees are separate authorized external
ledger charge instructions; recipient payouts remain immutable. No automatic external
ledger mutation or payout deduction. Fee summaries distinguish funded estimates from
known submission fee shares and suspend debit instructions during reconciliation.

Withdrawal approvals now bind fee policy/debit ceiling; unchanged legacy approvals
retain default exchange/proportional semantics and identity. Batch approvals require
one allocation method, preserve each member payer/service charge and original approval
hash, and allocate exact fee totals through the same common lifecycle. Original
accounting outgoing totals remain unaffected; reports separate customer-network-charge
instructions from proof of external ledger execution. No schema/Core/dependency change.

Five fee units passed, including1000 deterministic generated largest-remainder
conservation/rounding/permutation cases. Live sdk4_fee_qualify.py running: matched
19-input PQ and same-group MercaWeave signed/confirmed batches, Core quote/relay,
explicit customer/equal vs exchange charges, fixed charges, payout preservation and
measured fee comparison. Final accumulated source/wheel, documentation, audit,
traceability/commit/push remain. SDK4.10 not accepted. Existing accepted52% /29.16%
overall retained; SDK4.11+ unstarted. Do not begin SDK5.


## SDK4.10 qualification complete locally (supersedes partial inventory)

FeePolicy/Manager/Quote/Measurement and charge summaries implement exact Core-backed
fee estimation/relay policy, no witness fee discount, applicable cost sizing, absolute/
rate limits, default exchange-paid fees, explicit customer-paid extra ledger charges,
fixed service charges, equal/proportional largest-remainder allocation and exact totals.
Recipient payouts stay immutable. Funded estimates, Core-validated signed-candidate
fees, known submission shares and external ledger effects are distinct. Held operations
suppress new customer debit instructions. Quotes with unavailable Core estimates stay
unavailable; explicit rates must satisfy relay/mempool policy. No automatic fallback,
financial mutation retry, payout deduction or external customer-ledger execution.

147 accumulated source tests and147 fresh isolated-wheel tests passed. Six fee tests
include1000 deterministic allocation property cases (seed410): conservation, exact
Fraction rounding bounds and permutation invariance. Added node-substitution rejection
and reconciliation debit-instruction guards. Legacy default approvals remain immutable.
Equal/proportional fee caps are rechecked through common funding/signing/validation/
pre-broadcast guards; customer/service charges stay separate from actual network cost.

Final exact-source actual Core fixture passed relay/explicit quote and honest unavailable
Core-estimate handling, mixed customer/exchange payer policy, equal shares, separate2/3
fixed charges, unchanged1750-unit payouts, known-vs-estimated fee summaries and matched
19-input Standard PQ/MercaWeave signed/confirmed transactions. Standard:101012 bytes,
19 signatures,76 cost,102 fee units. MercaWeave:6923 bytes,1 signature/group,23 cost,
7 fee units. Measured savings94089 bytes,53 cost and95 base units; not future guarantees.
Both transactions confirmed and wallet accounting reconciled. Machine evidence stored
in SDK4_10_LIVE_FEE_QUALIFICATION.json for later reuse. No skipped/unexecuted cases
counted; no unavailable estimator result was counted as a successful estimate. All
owned temporary resources cleaned.

Exact45-file restricted wheel, zero runtime dependencies; seven pins/494 RECORD/21
license digests reverified.110 historical hashes, Core source/binaries and SDK3 immutable
snapshot passed. Unchanged3840 historical result reused. Reviewed financial/policy/
compatibility diff and role-specific fee/MercaWeave guide. No SDK5/Core/frozen SDK2
changes. Containing commit awaits authoritative push/equality. Then SDK4.10 cumulative
57%, overall29.56%. Immediately continue SDK4.11 expanded MercaWeave optimization,
qualified group/input plans, measured matched workloads and recovery/economic limits.


## SDK4.11 partial implementation inventory

Uncommitted mercaweave.py exposes Core-qualified group/UTXO inventory, economic input
plans and beneficial group consolidation previews, preserving wallet identity, backup,
signer/accounting/recovery/journal, locked/immature/local reservation gates. It reuses
existing Core metadata proofs, selection and witness/cost arithmetic; no native crypto
or financial mutation/authorization occurs. Inputs/estimates are immutable and hidden
from ordinary representations. Batch economic planning/measured authorization already
qualified in9/10 remains the execution foundation. No arbitrary group membership claims.

Two focused preview/gate units passed. Live sdk4_mercaweave_qualify.py running matched
fragmented UTXO workloads1/2/8/64 for Standard PQ and MercaWeave, eight actual confirmed
batches with exact size/signature/cost/fee measurement and wallet reconciliation; the
unchanged verified19-input SDK4.10 result will be reused with file hash, not recounted
as newly executed. Separate group inventories, backups and safe previews are exercised.
Final accumulated/wheel tests, expanded46-file inventory, economic/backup/limitations
guide, audit, traceability/commit/push remain. SDK4.11 not accepted. SDK4.12+ unstarted;
no SDK5. Accepted57% /29.56% overall retained.


## SDK4.11 qualification complete locally (supersedes partial inventory)

MercaWeaveOptimizer provides authenticated Core group inventory, exact eligible UTXO
and economical input previews, beneficial group consolidation candidates and immutable
estimates. It preserves identity, confirmed/native wallet selection, locked/immature/
unsafe/local reservations, backup/recovery/accounting/signer/journal gates. It does
not authorize, reserve or move funds. Actual group-aware execution uses the existing
qualified withdrawal/batch path; consolidation execution is the next approved SDK4.12
subphase. Core remains cryptographic authority; no grouping is inferred from arbitrary
v3 labels or unavailable metadata, and no native crypto was implemented.

149 accumulated source and149 fresh isolated-wheel tests passed. Two optimizer units
cover backup/signer/accounting/journal gates, authenticated matching-group previews,
economic consolidation, input limits and immutable/non-authorizing plans. Existing
selection tests prove a cheaper Standard PQ input wins over unconditional MercaWeave
preference and distinct/unknown groups are not silently combined. Mixed input/output
raw/PSBT Core evidence from SDK4.8 remains unchanged and qualified.

Actual pinned Core matched fragmented-UTXO workloads1/2/8/64 passed eight signed,
broadcast, confirmed and wallet-reconciled batches, with per-wallet backup, group
inventory, economic previews and measured exact serialization/signatures/cost/fees.
One input: PQ5407 bytes/1sig/4cost/8fee vs MW5440/1/5/8 (no fee benefit,33 bytes
larger). Two:10716/2/8/16 vs5563/1/6/6. Eight:42613/8/32/43 vs6043/1/12/7.
64:339917/64/256/340 vs10523/1/68/11. Fees are integer base units. The verified
19-input SDK4.10 result is reused with its file SHA, explicitly not newly executed.
Benchmark models controlled fragmented UTXOs, not production throughput/arrival rates;
Core timing is diagnostic. Full results/limits in SDK4_11_MERCAWEAVE_QUALIFICATION.json.
No skipped/unexecuted cases counted; all owned temporary resources cleaned.

Exact46-file wheel qualified, zero runtime dependencies; seven pins/494 RECORD/21
license digests reverified. Restricted-build MEDIUM retained.110 baseline hashes,
Core source/binaries and SDK3 immutable snapshot passed; unchanged3840 full historical
SDK4.8 result reused. Role-specific MercaWeave optimizer/economic/recovery/limitations
guide reviewed. No Core/frozen SDK2/SDK5 changes. Containing commit awaits push/equality.
Then SDK4.11 cumulative65%, overall30.20%. Immediately continue SDK4.12 explicit
consolidation/sweeping policies and previews/execution over shared financial safety,
exact internal asset provenance and unchanged customer deposit accounting.


## Owner-approved storage correction: recovered execution checkpoint

Authenticated fetch confirms HEAD=origin/main=FETCH_HEAD at4fec2cff5d181c322c5179b0018afdc5fd092263; clean tree before this correction. SDK4.11 qualifies149 source/wheel tests,46-file wheel and its live workload report; accepted after verified push. SDK4.12 not started. Existing byte-budget correction44a2deb and101012-byte confirmation evidence retained unchanged. No owned interrupted test fixture found in targeted recovery inspection.

SDK4-STORAGE-001 is OPEN, not accepted: additional owner requirements persisted in SDK4_STORAGE_SCALABILITY_REQUIREMENTS.md and traceability. Initial audit finds lifetime guards in local operations, allocations/requests, deposits and financial operations; full-history consumers in monitor, settlement, accounting, consumer replay and report updates; SDK3 event snapshot lifetime4096 also requires coordinated treatment. Removing SQL insertion guards alone cannot qualify scalable exchange operation.

Partial implementation: schema9 transaction-maintained counts, secondary indexes, keyset export pages, optional operator record/database quotas, bounded legacy materialization, disk reserve/cache/busy-timeout/threshold policy, sanitized storage metrics. Need focused migration/error/cursor tests, representative progressive capacity benchmarks, bounded history/reconciliation consumers, retained event replay design, installed-wheel and accumulated gates, diff audit and correction commits/push. No completed archival feature is claimed. Retain all immutable identities and financial/submission evidence. Approved SDK4.12–18 remain pending and SDK5 prohibited. No increase in accepted weighted progress for partial correction.


## SDK4-STORAGE-001 foundation qualified; coordinated correction still OPEN

Schema9 indexed storage foundation is locally qualified:154 accumulated source tests
and154 fresh isolated-wheel tests, exact46-file approved inventory;7 dependency pins,
494 RECORD files and21 license digests verified. All110 baseline hashes, unchanged
historical inputs/validators, pinned Core source/binaries and139-file SDK3 snapshot
passed. Existing3840 full historical SDK4.8 result reused for unchanged historical
inputs. Medium restricted builder controls remain; no dependency upgrades.

Five added storage tests cover optional quota/idempotency/recovery, deterministic
keyset pages/query plans, exact schema8 upgrade and failed-DDL rollback, actual child
process exit before migration commit/hot-journal recovery, low-space preflight and
actual SQLITE_FULL data/counter rollback with durable prior claim preserved. Adjacent
exchange regression suite passed60 tests before the fifth new storage test was added;
final accumulated154 source/wheel results include all five. No skipped tests counted.

Frozen foundation capacity preliminary run passed100000/250000/1000000 synthetic
workflows per affected table, up to7000130 linked records and2605645824 database bytes.
This is SQL historical bulk loading plus public lookup/operation/duplicate checks,
not live Core throughput. Final source-hashed fixture adds public allocation/deposit/
financial insertion beyond each boundary, concurrent withdrawal ownership and largest
dataset schema8 migration. It is currently RUNNING; do not count its unexecuted final
gates as passed. Active owned PID/start ticks/temp files recorded in
SDK4_ACTIVE_QUALIFICATION_RESOURCES.json. Poll the existing owned job rather than
recreate/repeat completed datasets; persist final report and clean only its resources.

No mandatory lifetime row/default database-byte cap remains for affected financial
history tables. Explicit operator quotas and bounded page/materialization/backpressure/
cache/lock/disk reserve policies are documented; counters/indexes preserve O(1) quota
checks and indexed lookups. Legacy history consumers remain bounded/fail-closed, not
production-scalable yet. No archival/eviction or complete capacity correction accepted.
SDK4_STORAGE_AUDIT.md and SDK4_STORAGE_CONTINUATION_DESIGN.md give exact remaining
monitoring/reconciliation/replay work. Source/wheel foundation inputs are frozen;
future changes require appropriate new evidence. No Core/SDK2/SDK5 changes.

Reviewed implementation/identity/transaction/migration/diff and transaction-size
correction44a2deb unchanged; its confirmed101012-byte evidence report SHA256 is
09cb6020994ecb9bffc882b9350ad51000f1563147acbdedba9e095a746cec90.

Containing commit is an independently qualified FOUNDATION of SDK4-STORAGE-001, not
its closure or a completed numbered subphase. Commit/push/equality next; continue
remaining correction, then SDK4.12–18. Accepted SDK4 stays65%, overall30.20%.


## SDK4-STORAGE-001 active continuation: stable sequence/replay, not accepted

Foundation commit0e765ff1d73cfda543da00831ea460ced2102d4e is pushed; HEAD/origin equality verified. Latest owner extension explicitly requires stable immutable/exhaustion-safe sequence allocation, invalid/missing mapping holds, VACUUM/maintenance/concurrency/migration/crash/ack/replay qualification; preserve all financial IDs and at-least-once contracts.

Uncommitted schema10 adds explicit AUTOINCREMENT ex_event_positions(event FK/unique), per-consumer durable offsets and bounded pending-replay bookkeeping. It replaces consumer-wide historical ack resets and repeated full-history delivery scans. Original UUID event IDs and ex_event_delivery evidence remain. Legacy global pending preview merges three bounded indexed sources. Four focused replay tests passed: independent historical replay without ack rewrites, VACUUM sequence preservation, out-of-order/idempotent ack,9->10 acknowledged/pending migration, and actual process exit after delivery commit with stable redelivery. Existing six accounting tests passed. Accumulated158-test run currently active, not yet counted. Guard/immutable/exhaustion/corruption checks and large replay qualification still required before accepting schema10.

Capacity foundation final run still active in session47689 (owned PID45158/start ticks7460782). It already passed100000/250000 workflows with added public allocation/deposit/financial boundary inserts and concurrent withdrawal exclusion; do not count final1m/migration until report PASS and process success. A hard link retains this synthetic DB for follow-up qualification; see active-resources file. Do NOT open retained link before job completion/hot-journal resolution. This is synthetic fixture reuse, not a production backup procedure. Source-hashed report targets frozen foundation0e765ff, not later uncommitted schema10.

Schema10 small capacity smoke encountered a controlled SQLite busy-timeout under concurrent benchmark I/O. Original traceback sanitized the SQLite cause; exact cause was not retained and must not be asserted. Fixture now recognizes only explicit SQLITE locked causes and reports controlled lock-budget failures explicitly (no financial retries) and requires actual reader/writer successes; all other storage errors remain failures. Updated10/20 smoke reached both sizes; final migration/result still being collected. Do not present local storage capacity as live Core throughput.

Remaining coordinated live monitor/settlement/accounting/reconciliation work remains as in audit/continuation design. SDK4-STORAGE-001 OPEN; SDK4.12–18 pending; accepted65%/overall30.20%; no SDK5.


## Foundation capacity qualification complete; stable replay correction active

Final SDK4_STORAGE_CAPACITY_QUALIFICATION.json PASS matches exact store source blob
at0e765ff.100000/250000/1000000 workflows per affected table, final7000157 linked
records,2605363200 bytes,38628KiB peak RSS,4.963s complete bounded deposit scan,
17.179s largest schema8 migration. All public former-boundary insertion/ownership/
duplicate/withdrawal claim and preserved evidence/reopen checks passed. Added750000
workflow insertion took775.019s under concurrent local qualification I/O; this is
synthetic historical loading, not live Core or public financial throughput. Owned
process45158/session47689 exited0, original temporary directory cleaned. Retained
fixture is now safe for reuse, recorded in active-resources manifest; schema9/read-only
identity and1000003 deposits verified after completion. Do not reseed this dataset.

Uncommitted schema10 stable replay now also has explicit high-water guard, immutable
positions, positive sequence check, global counter/index boundary integrity checks,
durable hold on detected sequence corruption, cursor accidental-corruption digests,
related-event ack verification, bounded atomic acknowledgement batches, public stable
sequence values and AUTOINCREMENT exhaustion rollback. Original UUID financial event
IDs preserved; no external exactly-once claim. Ten focused replay tests passed before
public sequence field addition. Source accumulated164-test qualification is currently
running (session19349); do not count it or installed wheel until completion. Prior
intermediate158-source run passed before these final safeguards, not final schema10.

New scripts/sdk4_storage_replay_qualify.py reuses retained fixture, migrates9->10,
seeds representative historical events in512-row transactions at100k/250k/1m, verifies
256-row exact sequential replay/acknowledgement, independent consumers, restart and
large VACUUM. It is written but not yet executed. It has source-hash/report resume
checks, deterministic seed identities and durable cursor recovery; inspect/smoke it
before large execution. This benchmark qualifies event replay only, not complete
financial reconciliation or live Core. Original SDK4-STORAGE-001 remains OPEN.

Uncommitted source/tests/scripts and current registers must be preserved. Coherent
capacity evidence commit/push pending, followed by final stable replay qualification
and its own commit. Then finish bounded live monitor/settlement/accounting/recovery
work before closing correction; SDK4.12–18 remain pending. Accepted65%/30.20%.


## Final sequence/replay qualification started (latest active state)

Final accumulated source164 tests passed in36.381s, with all110 historical hashes,
pinned Core, unchanged historical inputs and139-file SDK3 snapshot intact. Stable
sequence/replay source is frozen for qualification. Fresh46-file installed-wheel
qualification running session77058; do not count until successful completion.

Retained capacity DB migrated9->10 and replay smoke100/250 historical events passed,
253 cumulative exact sequential deliveries, independent consumer and restart
continuation checks. Smoke intentionally did not repeat large VACUUM; machine report
statusINCOMPLETE, not final PASS. The full100000/250000/1000000 event replay run is now
active against /tmp/sdk4-storage-retained-tq0n3h15/exchange.sqlite with output
SDK4_STORAGE_REPLAY_QUALIFICATION.json. It resumes existing seed/cursors/points and
will run large VACUUM once after all required sizes; reuse this owned job/data.

New source/schema10/tests still uncommitted pending large-fixture, wheel and final
audit. Capacity foundation evidence0e765ff is independently complete and may be
committed separately. Overall storage finding remains OPEN because bounded live
monitor/settlement/accounting reconciliation and complete historical audit are not
implemented/qualified yet. Do not start SDK4.12 until coherent correction closure.


## Latest owned benchmark/process and source status

Capacity evidence/checkpoint commit389ec88afc64acc5de38829886ac6751969193c6 pushed;
HEAD=origin/main verified. Final replay source164 and installed-wheel164 passed;
46-file inventory,7 pins/494 RECORD/21 licenses and integrity preserved. These do not
close the overall finding. Live large replay session66443 has passed100000/250000
historical events, exact cumulative100003/250003 sequential deliveries, bounded256
row pages, independent consumers and durable restart;1m/final VACUUM still running.
Owned PID/start ticks and retained DB/report in active-resources manifest. Never
reseed or reset its cursors; script resumes deterministic seeds/durable acknowledgements.

Additional audit found SDK3 SubmissionJournal100000-operation and262144-page caps
(shared event storage), historical operation counts and recovery-scope enumeration.
Must correct/qualify these as part of SDK4-STORAGE-001 before resolution. Audit and
continuation note updated. Preserve all journal submission/claim/recovery/no-retry
semantics; don't change frozen SDK3 reports/SDK2 or Core. Stable replay code/tests,
benchmark scripts/reports and audit updates remain valid uncommitted work pending
large-fixture completion and final diff/commit/push. AcceptedSDK4 remains65%/30.20%.


## Large replay complete; maintenance/final165 gate pending

Large fixture reached1000000 historical seed events and1000003 exact sequential
deliveries,50500021 units,10000219 linked DB records,3392622592 allocated bytes,
36444KiB peak replay RSS. Additional750000-event processing201.576s; report remains
INCOMPLETE while final large VACUUM runs, so do not mark final PASS yet. Session66443
active; preserve owned retained DB and durable consumer checkpoints.

Eleventh focused replay test adds actual0/-1/fractional sequence insertion rejection
with whole-event/counter rollback: focused11 passed. Final accumulated165 source run
session20995 still active. Installed-wheel165 session31321 failed by harness180s
TimeoutExpired during heavy host I/O; no final165 pass counted. Earlier164 source/
wheel results remain valid for their executed tests and unchanged SDK source. Let
maintenance finish, inspect owned leftovers, then rerun installed165 with original
criteria on the quiescent fixture environment. Preserve timeout evidence; do not
misreport165 tests or relax financial/security acceptance. No unexpected user changes.

Additional source audit confirms SDK3 listunspent already has Core maximumCount
response bound; avoid reimplementing it. Strict1000-UTXO completeness overflow still
needs an exchange-scalable bounded/partitioned strategy, without inventing full
wallet balances or group metadata from samples. Update in storage audit.


## Stable replay large qualification PASS; final gate retry status

SDK4_STORAGE_REPLAY_QUALIFICATION.json now PASS, exact current SDK store source hash.
1000000 seed events/1000003 ordered deliveries,50500021 exact units,10000219 total
linked records,3392622592 allocated bytes,36444KiB peak replay RSS;259.274s large
VACUUM preserved stable sequence high water, cursor checksums and independent replay.
Original process session66443 exited0; owned retained schema10 fixture remains for
subsequent safe qualification. No archival/eviction/production or live Core claims.

Final source165 attempt FAILED one concurrent-init ResourceError during overlapping
VACUUM; wheel165 initial attempt timed out180s. Both failures explicitly preserved in
SDK4_STORAGE_REPLAY_TEST_FAILURES.json and not counted as passes. Focused original
five foundation tests then passed2.501s after maintenance. Fresh isolated-wheel165
rerun PASSED with unchanged acceptance/timeouts,46 files,7 pins/494 RECORD/21 licenses.
Full source165 rerun session71739 active on quiescent environment; require final pass
plus integrity before commit. No source acceptance criteria were weakened.

Eleven focused replay tests passed, covering invalid0/-1/fractional sequence values
and atomic rollback in addition to concurrency/migration/VACUUM/corruption/exhaustion/
process exits/ack identity/idempotency. Documentation, compatibility and traceability
updates still pending final acceptance wording/diff/commit. Existing SDK4 source/
reports beyond this coherent replay correction remain open, particularly SDK3 journal
lifetime guards and bounded live accounting/history paths. Do not close parent finding.


## Stable event sequence and bounded consumer replay qualified (latest checkpoint)

Final source165 PASS43.387s, fresh installed165 PASS,11 focused replay tests; exact46
wheel files,7 pins/494 RECORD/21 licenses,110 baseline hashes,139-file SDK3 snapshot
and pinned Core integrity passed. Failed overloaded165/timeout attempts retained and
not counted. Original5 initialization tests passed2.501s quiescent, no criteria or
default5s busy budget changes. Current schema10 helper capacity smoke25/50 PASS,
including explicit8->10 migration and current guards; source inputs unchanged.

Stable sequence/replay large qualification PASS:1000003 retained events,1000003 exact
ordered primary deliveries,50500021 units,10000219 linked records,3392622592 bytes,
36444KiB peak replay RSS; large VACUUM259.274s preserved IDs/cursors. Source hashes
match current SDK implementation; metadata/sequence/cursor guards, related-event ack,
exhaustion/invalid-value rollback, real process-exit/ack recovery and independent
consumers qualified. Tables/UUID financial identities/evidence retained.

Containing coherent replay commit awaits push/equality. This accepts only stable
sequence and consumer replay portions, not SDK4-STORAGE-001 closure or a numbered
SDK4 subphase. Continue immediately with SubmissionJournal lifetime/page/counted-scan
correction (global recovery hold unchanged), then bounded live monitor/settlement/
accounting/complete historical reconciliation and remaining call-budget audit. Reuse
retained schema10 synthetic fixture and report, do not reseed/replay unchanged
expensive qualification. Data path/owner markers in active-resources manifest.

SDK4.11 remains last accepted numbered phase; accepted65%/overall30.20%. SDK4.12–18
remain authorized but pending coordinated correction; no SDK5. Current journal source
and Core are unchanged. No active Core fixture or large benchmark remains.


## Allowance-efficient continuation recovery (owner supersession)

Recovered HEAD/origin b068dbfc4d697564923bf2184ee00cafee9f3a31; authenticated fetch
in progress/verify FETCH_HEAD next. No further commits before interruption. Existing
large foundation/replay reports PASS; exchange/store.py digest unchanged. Reuse
7000157 foundation/10000219 combined records,1m workflows,1000003 deliveries, large
VACUUM and migration evidence. Do not reseed or rerun unchanged benchmarks.

Preserved uncommitted shared journal schema3 correction in transactions/journal.py,
transactions/__init__.py and events/store.py plus six new journal-storage tests. Prior
tool results source171 PASS56.703s with integrity; fresh wheel171 PASS46 files,7 pins/
494 RECORD/21 licenses. Machine wheel report recovered PASS; no SDK source edit
since those results, so reuse. Focused journal6, transaction8, wallet5 and escalated
event10 tests passed. One event test was sandbox-stalled, explicitly interrupted
only its exact PID/start ticks and rerun with required async capability, not counted
as passed initially. No active background benchmark was launched before interruption;
background supervisor script exists but was not started. Preserve valid helper.

Owner now explicitly prioritizes focused tests during development, accumulated suites
at numbered boundaries and comprehensive source/wheel at17/18; no repeated large
fixtures absent changed assumptions. Preserve mandatory14/17/18 historical suites and
all financial/security gates. Serial heavy disk jobs; record runtime/rationale.

Next journal boundary fixture:100000 historical rows plus public SDK claim crosses
former100000 ceiling. Expected roughly10–60s, not a fresh million-row run. Necessary
new-component boundary/identity/recovery/index proof; old SQLite platform million-row
evidence reused.1m journal throughput is nonmandatory/deferred, not claimed. Preserve
no default byte cap proof through configured PRAGMA and small actual SQLITE_FULL/
recovery tests. After boundary passes, inspect diff, trace/compatibility/checkpoint,
commit/push this coherent correction. Parent SDK4-STORAGE-001 stays OPEN for bounded
live monitoring/settlement/accounting/reconciliation and remaining call-bound audit.
AcceptedSDK4 remains65%/30.20%; no SDK5.


## Shared journal component qualified; efficient cadence applied (latest)

Authenticated fetch confirms HEAD=origin/main=FETCH_HEAD b068dbf. No active background
qualification had been launched before interruption. Prior source171 PASS56.703s and
fresh wheel171 PASS recovered/reused; SDK inputs unchanged.6 new journal tests cover
optional quota/identity/retained immutable evidence, exact global recovery exceptions,
v2->3 failed-DDL rollback and actual process exit during migration, pending hold,
actual SQLITE_FULL rollback/operator capacity recovery and invalid policy values.
Adjacent transaction8/wallet5/event10 passed; async sandbox-stalled run excluded,
only its exact owned PID interrupted, elevated rerun passed.171 accumulated tests,
46-file wheel,7 dependency pins/494 RECORD/21 licenses,110 historical hashes,139-file
SDK3 snapshot and pinned Core verified. No repeated large fixture or suite this resume.

Targeted100000-history journal fixture passed8.346s,100001 retained operations,
139153408 bytes,~29.4us median indexed unresolved probe, digest/duplicate proofs,
concurrent one-owner exclusion, reopen and v2 migration preserving PREPARED hold.
No new million-row throughput or >1GiB journal physical-load claim. Owner's updated
cadence recorded SDK4_QUALIFICATION_CADENCE.md; original mandatory numbered/major
gates preserved. Safe retention remains RETAIN_ALL, no completed archive backend.

Journal schema3 removes mandatory100000-operation/1GiB ceilings, uses optional
JournalStoragePolicy, transaction-counted quota metadata, indexed unresolved/exact
recovery probes, immutable evidence and resource metrics. GLOBAL recovery hold and
uncertain submission safety unchanged. SDK3 event store accepts optional shared
policy and composes this storage. Current SDK3 journal source deliberately corrected;
frozen historical reports/SDK2 and pinned Core unchanged.

Containing journal correction awaits commit/push/equality. Continue immediately with
bounded live monitor/settlement/accounting/reconciliation, durable work checkpoints,
remaining call-bound/UTXO review and full historical audit. Parent finding OPEN;
SDK4.11 remains last accepted numbered phase65%/overall30.20%; SDK4.12–18 pending.
No SDK5. Background helper exists but is not running; no active owned Core fixture.


## Current bounded financial-hold work (not yet committed)

Journal component committed/pushed b759f63e25415f3f9bd9a24097d067403469181f; HEAD/origin
equality verified before this work. Parent storage finding still OPEN; accepted65%.

Uncommitted schema11 removes history-wide financial row rewrites on accounting holds
using a durable wallet epoch plus indexed per-operation epoch. Existing holds remain
effective after READY/restart; only existing verified submitted/confirmed transitions
release their specific operation. Eligibility loss holds its unique credit inside the
existing settlement transaction. New point settlement lookup and indexed hold-exists
replace two historical enumerations. Live monitor/settlement/accounting totals still
need bounded resumable processing; this is not full correction closure.

4 new epoch tests passed (durable/non-clearing holds, targeted revocation, operation-
specific release and actual10->11 migration/failed-DDL rollback/evidence preservation).
6 existing accounting and6 withdrawal tests passed. Old downgrade-by-table-truncation
fixtures became invalid after the added column; replaced6/7/9 predecessor construction
with exact old-schema fixtures, preserving original financial/delivery data rather
than weakening strict schema validation. No production downgrade API introduced.

Restricted wheel requalified with exact46 files,7 pins/494 RECORD/21 licenses and48
FOCUSED installed tests (epoch/accounting/withdrawal/storage/replay/batch/fee).
SDK4_STORAGE_001_FINANCIAL_HOLDS_PACKAGE_QUALIFICATION.json explicitly labels focused
scope; full171 prior evidence is not claimed as a new full run. Packaging helper now
supports nonempty disjoint --tests-pattern arguments per owner cadence.

Next: reuse retained original schema10 large synthetic DB for targeted10->11 migration
and prove constant-size hold writes/indexed lookup at1m financial records; do not
reseed or redo replay/VACUUM. Record runtime rationale first. Inspect/audit then
commit/push this coherent component before continuing durable live reconciliation.


## Schema11 bounded-hold component qualified (latest)

4 new financial-epoch tests,6 accounting and6 withdrawal source tests passed. Exact
46-file restricted wheel passed48 FOCUSED installed tests covering epochs/accounting/
withdrawal/storage/replay/batch/fees,7 pins/494 RECORD/21 licenses. No new full suite
is claimed. Cheap baseline/Core check passed110 hashes and unchanged historical
inputs/validators;3840 original evidence reused. Prior171 full source/wheel applies
to prior journal commit, not claimed as a fresh full schema11 run.

Retained million-operation fixture reused without seeding/replay/VACUUM:1000003
financial records and all original history counts retained; wallet-wide hold required
2 bookkeeping writes and persisted after READY/restart. Indexed lookup and sample
immutable details verified. An initial probe assertion mistakenly rejected the newly
created accounting-gate bookkeeping row; corrected fixture expectation recorded in
SDK4_FINANCIAL_HOLD_TEST_FINDINGS.json. Original10->11 large upgrade occurred before
that assertion; its timing was not retained and is NOT claimed. Rerun reports only
warm schema11 opening. Actual10->11 migration/failed-DDL rollback with signed evidence
was separately tested on exact small predecessor; no large migration rerun for timing.

Schema11 changes preserve prior financial holds, add point settlement/hold lookup,
and release only original Core-verified operation transitions. Full live monitor/
settlement/accounting history processing remains pending and parent finding OPEN.
Containing component awaits audited commit/push/equality, then continue durable
bounded reconciliation/monitoring and remaining identified capacity guards.
SDK4.11 last accepted numbered phase65%/overall30.20%; no SDK5, no active owned test.


## Final schema11 safeguards/qualification (supersedes earlier48/four-test counts)

Per-wallet hold metadata is now initialized for every wallet, retained against deletion
and monotonic against rollback. Global constant-size counter checks fail closed on
missing hold metadata; per-operation epochs are validated.5 focused new source tests
PASS (includes missing/decreasing evidence),5 original foundation tests PASS2.606s.
Final restricted wheel has46 files and49 FOCUSED installed financial/migration/replay/
fee/batch tests PASS,7 pins/494 RECORD/21 license checks. No full suite rerun or claim.
Reused million-operation hold proof rerun after these relevant guards:1000003 rows,
2 bookkeeping writes, original history counts/details retained, READY/restart cannot
clear prior holds. Only warm existing11 open timing reported, not a fresh10 migration.
110 baseline/Core check passed; historical semantics unchanged/reused.

All active tests completed. Audit/commit/push now; then continue durable bounded live
monitor/settlement/accounting work. Next remaining helper restrictions include strict
complete-UTXO overflow and configurable streamed backup capacity, without weakening
Core ownership, MercaWeave recovery or financial authorization. Parent finding OPEN.


## Follow-up backup provisioning bound (latest)

Bounded financial-hold component8b71a54a50e8cd9187cb9e621e26b74702e4222a pushed;
HEAD/origin equality verified. Parent storage finding OPEN, acceptedSDK4 still65%.

LocalBackupVerifier absolute1GiB configurable-budget ceiling removed; default256MiB
and all1MiB streaming/private file/no-symlink/header/stability/hash checks unchanged.
Finite explicit operator budget up to signed64-bit file-size range.4 source wallet
tests PASS0.373s; exact46-file restricted wheel4 FOCUSED installed tests PASS,7pins/
494 RECORD/21 licenses preserved. No multi-gigabyte read/mining/restore repetition:
streaming algorithm unchanged, targeted test uses a small synthetic SQLite-header
file with an explicit4GiB budget and confirms private-file rejection. No actual
large-wallet throughput or new restore proof claimed. Component commit/push next.

Next main work: bounded durable live transaction/deposit recognition, settlement and
accounting totals; current EventPoller4096 lifetime map and whole-history consumers
remain unresolved. SDK3 listunspent is already RPC-bounded; add a truthful bounded
candidate workflow instead of calling a sample a complete eligible balance. Pinned
Core receive.cpp GetBalance does NOT exclude locked outputs; do not substitute its
trusted total for exact eligible/available funds. Keep100/101 maturity and all
selected-input Core proofs. No active benchmark or owned Core fixture; no SDK5.


## Source reconciliation accumulator: focused qualification complete locally

Uncommitted schema12 adds local reconciliation state, FIFO dirty work, per-source
contributions and known-tx reference counts. Lazy indexed bootstrap handles old rows
in configurable batches; changes before a saved cursor are captured by triggers.
Each advance bounds source bootstrap and queued application independently (default
128 per stage, maximum4096), with atomic progress/totals and no RPC under write lock.
Per-source deltas and128-digit bounded decimal storage preserve exact Python integer
accounting; the result is explicitly local_complete, financial_authorization=False.
Existing AccountingService financial readiness has not been switched to this module.

7 focused source tests PASS7.734s: exact/idempotent totals, restart and earlier-key
insert, fee/charge separation, atomic fault rollback, corrupt-cursor fail-closed,
actual process exit before progress commit,100 deterministic status-update cases.
Fresh focused installed wheel34 tests PASS, exact47-file allowlist expanded explicitly
for reconciliation.py,7 pins/494 RECORD/21 licenses, zero runtime dependencies.
No million-data rebuild, full replay or full suite repeated.

Parent SDK4-STORAGE-001 remains OPEN: bounded Core history/settlement/live accounting
integration and full audit are not satisfied by this local accumulator. Inspect diff,
update trace/compatibility, commit/push/equality current component, then continue.
SDK4_RESUME.md summarizes remaining exact paths and preserved datasets. No SDK5.


## Monitor catch-up correction and owner execution clarification

Source accumulator23cd2286f3879d9c5d49fb5e4f2153cbb16cd50d verified pushed, clean
HEAD/origin equality after fresh authenticated fetch. No active benchmark or owned
Core fixture found. SDK4-STORAGE-001 remains OPEN; acceptedSDK4=65%, overall30.20%.

DepositMonitor now drains already committed bounded events before producing more
headers and processes events while checkpoints remain unready. READY requires the
checkpoint itself ready. Failed transaction recognition leaves the event replayable.
3 focused simulated-chain/durable-store tests PASS29.030s;16 adjacent source tests
PASS11.330s. Fresh restricted47-file wheel3 final focused tests PASS;16 unchanged
adjacent installed regressions reused from prior18-test artifact. Saved checkpoint
hash/height must also equal the current tip before readiness.110 baseline
hashes/historical input/Core checks PASS; expensive historical suite not repeated.
Initial5000-header fixture interrupted deliberately(exit130, NOT PASS), replaced by
equivalent500-header/128-pending/64-header-chunk boundary with restart and16-event
consumer budgets. No capacity benchmark or actual Core throughput claim.

Owner now explicitly permits independent remaining subphase implementation alongside
storage work, with dependent gates held and mandatory closure by17/18. Begin12
consolidation planning after this coherent correction commit/push; do not wait for
nonessential tuning/archive implementation. Existing bounded Core history, live
settlement/accounting, strict UTXO completeness overflow remain OPEN. Retain-all is
the safe archival disposition; no new backend or enterprise infrastructure. Numbered
phase acceptance and final readiness still require every applicable mandatory gate.


## SDK4.12 independent implementation begun: preview component

Catch-up correctionfcbbd042b5c52e39c59dc14b825c1709a5033fa9 pushed, HEAD/origin equal.
Owner-approved dependency-based continuation applied; SDK4.12 now IN_PROGRESS, not
accepted. SDK4.11 remains last accepted65%, overall30.20%; STORAGE001 remains OPEN.

ConsolidationPlanner read-only previews reuse qualified Core identity/backup/UTXO/
reservation/group proofs. Explicit deposit source/hot target, owned Standard PQ
anchor; configurable input/balance/resource limits, full-byte integer fee estimates,
economical MercaWeave grouping and deterministic small-UTXO selection. No financial
records/reservations/funding/signing/broadcast/customer-credit changes. Automation
disabled; interval is policy data, not a qualified durable scheduler. Inherited strict
1000-UTXO complete-inventory overflow remains fail-closed and documented.

6 new/2 adjacent source tests PASS;48-file freshly installed restricted wheel8 focused
tests PASS.110 baseline/Core checks PASS. Tests include19 PQ inputs exceeding100000
estimated serialized bytes while respecting separate400000-weight/cost limits. This
is NOT a new signed/live-Core transaction claim;44a2deb101012-byte actual confirmation
evidence preserved. Initial development API error corrected, not counted as pass.
No full source/wheel suite, historical semantics, million-row rebuild or mining run.

Next12 work: common transaction execution and durable internal-transfer accounting
(source-to-target versus self-consolidation, fee-only net balance effect for self),
fixed approved inputs/reservations, exact recipient/change/final fees, explicit
authorization, permanent submission evidence and ambiguity holds; durable schedules
and explicitly authorized automation. Existing WithdrawalService is hot-only and
AccountingService counts external payouts: do not simply label internal transfers as
ordinary withdrawals or fabricate destination deposits/customer credits. Qualify
actual Core plus numbered accumulated gates before accepting12. Independent later
planning/documentation may proceed while storage-dependent final gates remain open.
No active background benchmark or Core fixture. Commit/push coherent preview next.


## Active SDK4.12 continuation (uncommitted execution work)

76ab8dafe932ababf7a99451bf4de5eb4732b11e preview component pushed; HEAD/origin
equality verified. Current working tree deliberately contains subsequent valid12
work, not accepted: schema13 internal anchors exclude customer allocation, atomic
source/target internal intent records, distinct INTERNAL_TRANSFER/INTERNAL_RECEIPT
accounting, explicit ConsolidationService reusing WithdrawalService lifecycle, fixed
inputs, actual signed resource checks, separate Core-verified target receipts and
fail-closed dual-wallet holds. Default DepositMonitor API unchanged; explicit
wallet_role permits registered hot/cold/monitoring accounting without customer
allocation privileges. New service is not yet exported/qualified as complete.

6 internal identity/migration tests PASS4.736s,18 adjacent storage/accounting/source
reconciliation tests PASS13.299s before later transfer changes; rerun directly
affected tests after current changes. Current internal accounting tests running or
awaiting collection, session54266; do not count as pass until result checked. No
Core fixture or capacity benchmark. Need service guard/pipeline tests, cancellation/
ambiguity and target-receipt evidence tests, schedule/automation policy, source/wheel
and diff audit. New internal anchors prevent a transfer being misclassified as a
customer deposit and preserve permanent ownership; this is approved financial safety,
not an archival/backend expansion. Existing million-row history fixtures untouched.
STORAGE001 remains OPEN; SDK4 accepted65%, overall30.20%. Continue exact partial work.


## Active isolated Core consolidation qualification

Started detached supervisor56677; exact ownership/start ticks/log/result
paths in SDK4_ACTIVE_QUALIFICATION_RESOURCES.json. Expected180–360s based on prior
shared fixture173s; mining operation timeout600s preserved. Necessary new runtime
composition: Standard PQ/MercaWeave, dedicated cross-wallet and self-consolidation,
scheduled one-time execution, exact source/target accounting and lost submitted
claim recovery. One mature synthetic chain shared by4 cases; no capacity benchmark.
Core helper loopback-only/listen0/connect0; finally cleans only its own node/datadir.
Supervisor/result/log persist independently of AI allowance while local host remains
available. Recover results before rerunning. Current changes still uncommitted;
new45-test focused batch pending final recovery test completion. No phase acceptance
claim until source/wheel/diff/integrity/synchronization gates complete.


## SDK4.12 final local qualification; ready for numbered commit/push

Recovered fresh authoritative fetch:76ab8da preview synchronized. All partial source
work preserved. Independent SDK4-SUBMIT-001 global handoff correction4223840 now
committed/pushed/equality verified, separately qualified against exact staged schema12
source export:13 source/13 installed tests,48 exact files. Initial export omitted
VERSION and correctly failed inventory as0.0.0; restored exact tree VERSION, no
allowlist or dependency change. Usage-limit review failure interrupted diagnosis;
after owner resume the same diagnostic/qualification completed successfully.

SDK4.12 core results recovered: all4 cases PASS;95.262s supervisor wall elapsed,
106.759s monotonic qualification elapsed (distinct clocks retained, no evidence
replacement). Standard PQ17/MercaWeave6 base-unit fees for matched3-input cases.
Cross/self exact asset balances, original customer identities/amounts/credits,
manual/scheduled execution and submitted-claim recovery verified on actual Core.
One shared synthetic chain, loopback only; supervisor57693 exited0 and owned node/
datadirs cleaned. No active qualification/background Core resources. Earlier two
failures retained, not counted: foundation flag restriction before execution and
unqualified getmempoolentry read after submission. Corrected policy opt-in and
qualified positive gettxout evidence; no blind send retries.

213 accumulated source tests PASS98.678s before final narrow corrections; focused
policy5, final receipt/accounting/handoff13, purpose-boundary6 source tests passed.
Current unique inventory216.63 unique installed tests across composable focused
reports (45 initial,18 final and22 purpose/withdrawal/batch checks, overlaps excluded),
exact48-file restricted wheel; no new complete installed-suite claim. Final guards
include stale-claim receipt rejection, atomic source/target proof, indexed durable
unverified-receipt hold even when explicit hold write fails, always-ambiguous error
metadata after send, and purpose segregation from ordinary withdrawals/batches.
Unchanged Core RPC/wire/fee paths reuse4 live cases after local guard changes.
110 baseline/Core and139-file historical SDK3 snapshot checks PASS;3840 semantic
suite reused unchanged, mandatory next14. No million-record repetition.

All13 letter requirements implemented/qualified within current fail-closed budgets.
Parent STORAGE001 OPEN; no unrestricted production scalability. Cold/native offline
workflow belongs13, comprehensive recovery14, monitoring15, documentation16, full
integrated source/wheel/live/Core/history/dependency gates17/18. Retain-all archival,
no new backend, no Core edits, no stable publication or SDK5. Inspect/stage only
coherent12 files, commit/push/equality; then record accepted70%, overall30.60% and
immediately begin13. SDK4_RESUME.md is the concise continuation entry.


## SDK4.12 accepted and synchronized; SDK4.13 begins

Implementationd273f4796e8668963dc1eda2241c1735e3b0be1f pushed only to authorized origin/main;
HEAD/origin equality verified and working tree clean before this acceptance record.
All13 numbered12 letter requirements accepted within documented qualified scope.
SDK4 weighted70%, overall30.60%. Parent STORAGE001 still OPEN; no unrestricted
production/deployment approval. Current216 source inventory uses213 accumulated
run plus focused post-change checks,63 unique installed checks; actual Core4 cases
PASS. See SDK4_12_QUALIFICATION.json for exact provenance/reuse and restrictions.

Immediately began13 capability audit: SDK3 Core-backed PSBT conversion/processing/
finalization available; inspect actual offline/watch-only/native PQ limitations,
implement hot liquidity/allowlists/separate treasury intents without exposing cold
private material to online service. No label-only cold isolation claim. No background
Core/test fixture currently active; preserve pinned Core/historical inputs.


## SDK4.13 implementation in progress (preserve partial work)

Accepted12 implementationd273f47, acceptanceabe8782 pushed/equality verified clean.
Accepted70%, overall30.60%.13 now implements treasury.py: bounded hot liquidity
alerts, public offline custody manifests, explicitly provisioned verification,
separate offline Core PSBT signer with pinned hot-destination allowlist/backup hash
reverification, immutable JSON handoff envelopes, hot-to-cold treasury and signed
cold-to-hot replenishment. Cold RPC/private data are absent from online service.
Network-disabled Core plus operator-provisioned isolation/restore evidence is required;
software does not claim physical airgap certification. No native crypto/key engine.

Schema14 appends versioned public custody profiles and permanent public address
ownership; indexed active profiles, treasury proof holds, exact signed-input
reservations and separate TREASURY_OUT/IN accounting. Cold scripts excluded from
ordinary withdrawal/consolidation/liquidity candidates even if imported into an
online wallet.13->14 migration explicit; old financial/event records unchanged.
Public manifest/envelope preflight PASS. Initial6 treasury tests had one wrong test
exception expectation (FinancialSafetyError correctly raised); fixed, not counted
as pass. Current treasury/migration/storage/source regressions running; collect
results. No Core fixture/live treasury test started yet. Need focused signer/online
boundary tests, prerequisite preflight and one shared two-node synthetic offline
Core workflow qualification, then accumulated numbered gates/diff/trace/commit/push.
Private signer must run in a separate offline process; online imports public
manifest and signed PSBT only. Use existing qualified wallet/PSBT/transaction paths.
STORAGE001 remains OPEN with mandatory bounded live/history/reconciliation by17.
No old large capacity evidence or fixtures regenerated. No SDK5.


SDK4.13 detached live qualification started: supervisor62867; ownership/
start ticks, paths/results in active resource register. Expected3–6min, two isolated
Core nodes, one shared chain. Separate online/offline workers; online config has
no cold RPC credential/backup path. Native actual backup/restore, public manifest,
PQ/MercaWeave offline PSBT replenishment, allowlisted hot-to-cold, exact balances
and no customer credits. Functional isolation test, not physical airgap certification.
Current10 new treasury/guard tests and24 affected migration/storage checks pass.
Recover detached results before repeating; never terminate unrelated Core nodes.


## Latest: SDK4.13 qualification completed; final commit/sync pending

SDK4-RESCAN-001 independently qualified19 source/19 isolated-wheel tests,
48-file staged snapshot, actual native Core restore; pushed9267ddf. No mutation
retries; finite read-only wait for scheduled catch-up, all readiness guards intact.
SDK4.13 live3 treasury flows PASS111.486s: PQ replenishment520/fee17, hot-to-cold
200/fee6, MercaWeave replenishment520/fee6; final hot834; no customer credits.
Separate online/offline workers; actual native backup/restore; no cold credentials
online. Functional same-host isolation is not physical airgap certification.
Source233 PASS124.792s + final13 focused PASS (current235 unique inventory).
110 baseline hashes, pinned Core, historical139-file SDK3 snapshot PASS.
Fresh installed-wheel final31 focused tests PASS; exact49-file inventory.
Schema14 preserves custody address ownership and financial evidence. Separate
claim-bound receipts, immutable treasury terms and exact cold-input reservations.
Read SDK4_13_QUALIFICATION.json; finish diff/commit/push then mark13 accepted75%,
overall31.00%. Current accepted12=70%,30.60% until mandatory sync.
No owned live Core fixture active. Storage001 stays OPEN; bounded monitoring,
settlement and live accounting mandatory by17, independent14 implementation next.
No old capacity benchmarks repeated; no Core/dependency changes or SDK5.


## SDK4.13 accepted and synchronized

Implementation7924baa6779533701ed2b35f549d49fee7731c32 pushed; HEAD/origin main
equality verified.13 ACCEPTED75%, overall31.00%. Source233 accumulated +13final
focused; fresh installed31; exact49 wheel files;3 live Core treasury workflows PASS.
STORAGE001 remains OPEN, required by17; BUILD001 restricted-build MEDIUM retained.
Immediately beginning14: audit existing reorg/cursor/hold primitives, add explicit
operator recovery orchestration and process-interruption qualification at required
boundaries. Mandatory complete3840-check historical suite due14. No active owned
Core/tests, no unrelated resources touched, no SDK5.


## SDK4.14 final qualification in progress

See compact SDK4_RESUME.md and SDK4_14_QUALIFICATION.json. New bounded recovery
review, explicit original-submission claim rotation, ten actual process/SQLite crash
boundaries; separate actual Core crash/reorg flow PASS95.129s, one broadcast.
Fresh wheel27 focused/exact50 files PASS; mandatory historical3840/16 PASS.
Accumulated source session92225 still needs collection and final commit/sync.
Accepted13 remains75%,31.00% until14 synchronized. Parent storage finding OPEN
by17; no old capacity benchmark repeated, no new dependency/Core edits/SDK5.

Final accumulated gate238 PASS147.675s, historical139-file SDK3 snapshot and
110 baseline hashes/pinned Core PASS. All14 numbered qualification collected;
final audited implementation commit/push pending, then accept82%,31.56%.


Latest accepted14 implementation9e9d97daa476b1ade22cd72fa35640589b5c8654
pushed; HEAD/origin main equality verified. SDK4=82%, overall31.56%.
All238 source/27 focused installed,50-file wheel,3840 historical checks PASS.
Actual Core process crash/reorg95.129s PASS;10 local process/SQLite scenarios PASS.
No active owned test/Core jobs. Immediately begin15 operational monitoring/security:
bounded sanitized metrics/alerts, persistent emergency execution barrier, explicit
shutdown/restart and least-privilege documentation. No new hosted service/dependency.
STORAGE001 still OPEN by17; preserve all existing capacity and integrity evidence.


## SDK4.15 operational/security qualification underway

Preserve current monitoring.py, schema15 execution barrier/audit tables, atomic
claim/reservation/submission-preparation checks, explicit generation-safe resume,
qualified service integration and role-specific operations guide. Focused7 source
PASS4.924s; fresh installed46/exact51-file wheel PASS, zero runtime dependencies.
Small actual Core one-block monitor/native MercaWeave readiness/empty-hot liquidity/
emergency rejection and resume PASS; zero financial transfers. No mature mining
or capacity benchmark repeated. Initial constructor typo and sandbox async fixture
issue corrected; incomplete original test not counted. All background Core cleaned.
Accumulated source session80459/log/tmp/sdk415-source-gate.log still collect before
final15 diff/commit/push. Source modified substantially in new migration/guard paths,
so this numbered regression run is mandatory; expensive storage fixtures unchanged.
Accepted14=82%, overall31.56%;15 pending. STORAGE001 remains OPEN by17.
Next16 documentation,17 integrated/storage closure,18 final audit. No SDK5.

Final15 accumulated245 PASS131.436s;110 historical hashes,139-file SDK3 snapshot
and pinned Core integrity PASS. All15 gates collected, final commit/sync pending.
No active owned tests/Core. After push/equality accept87%,31.96%; begin16.


Latest15 accepted: implementation64df3ce47604fb187b7527ace86fe86cef25641c
pushed/equality verified. SDK4=87%, overall31.96%.245 accumulated source,46 focused
installed/exact51-file wheel, small actual Core monitor/emergency test PASS6.883s.
110 historical hashes/139-file SDK3 snapshot/pinned Core PASS;3840 semantic14
evidence unchanged, next mandatory17/18. No active owned tests/Core.
Immediately begin16: audit existing exchange guides/examples/listing facts, fill
quickstart/Core install/Python install/API/troubleshooting/listing gaps, ensure
role-specific MercaWeave in every integration guide and safe runnable examples.
STORAGE001 stays OPEN;17 must complete bounded live histories/settlement/Core
accounting and integrated qualification. No speculative backend/archive/SDK5.


## Owner stop instruction — autonomous execution suspended

Latest owner instruction requests stop after14 and overrides continuation.14 was
already accepted7c2fca2;15 had also completed64df3ce/5ef5e97 before that instruction
arrived. Owner informed explicitly; published history preserved. No further development.
Partial16 documentation(16 files) saved locally in git stash
326a2635704b3efda7c9dd65fb884532e52b17b6, unaccepted/unpublished.
See SDK4_OWNER_PAUSE.json and rewritten SDK4_RESUME.md. STORAGE001 remains OPEN by17;
BUILD001 restricted MEDIUM and deferred Core100/101 review preserved. No active
owned Core/test jobs. Pause/checkpoint changes only; no more implementation or tests.


## Owner reauthorization: SDK4.16 documentation only

Latest scope explicitly permits16 only; stop after synchronized16 acceptance. No17/18
implementation or qualification. Preserved stash326a263 restored with apply, not
dropped; all valid draft work retained. SDK4.15 remains last accepted until16 sync.
22 exchange guides,182 local links,3 examples, current API/listing inventories audit
PASS. Five new actual-signature/financial-boundary example tests PASS; fresh installed
5 tests/exact51 wheel files/7 pins494 RECORD21 licenses PASS. Small owned one-block
actual Core allocation(PQ/MercaWeave), backup, monitor/accounting/claim handoff and
unfunded-abort qualification PASS4.830s; zero transfers. Prior13/14 happy-path
financial and SDK3 unchanged read/event example evidence reused explicitly, not
counted as freshly rerun. No mature chain or large capacity fixture repeated.
Accumulated source gate session66098; log/tmp/sdk416-source-gate.log must collect
before final audit/trace/commit/push. No runtime SDK or pinned Core change.
STORAGE001 OPEN, mandatory17 bounded live histories/settlement/Core reconciliation
and truthful bounded UTXO accounting. BUILD001 restricted MEDIUM persists.
After16 synchronized acceptance91%,32.28%original/38.20%owner-revised, STOP.


## SDK4.16 accepted; SDK4.17 now authorized separately

16 implementationb83a197 pushed/equality verified;91%,32.28%original/38.20%revised.
Latest owner authorizes17 ONLY, stop before18. See rewritten SDK4_RESUME.md and
SDK4_17_OWNER_AUTHORIZATION.json. Storage parent OPEN; prioritize unfinished live
history/settlement/Core accounting and bounded UTXO closure, preserve evidence.
No expensive capacity rerun. All16 qualification complete; no active owned fixtures.


## SDK4.17 bounded settlement component qualified (parent OPEN)

Schema16 adds lazy durable bootstrap cursor and FIFO dirty-output work with counters,
atomic eligibility/event/progress commit, point/global holds, and constant-history
suspension with a durable all-wallet notice even under full outbox. advance default
128 rows; legacy poll materializes only within configured budget. No eager million-
row queue migration. All history/financial/event identities retained.
7 source +6 adjacent source tests PASS;36 focused installed +final7 enhanced(same
tests, not43unique) PASS, exact51 wheel files; small one-block Core helper PASS, no
transfer.41 records/budget8 proves bounded behavior without another large benchmark.
Full17 historical3840/16 PASS; generated4000 base properties +1000 fee cases PASS.
SDK4.17 checklist10%(2/20 B,H verified), accepted17 remains0; acceptedSDK4=91%.
Parent STORAGE001 OPEN: normalized bounded live history/monitoring, complete Core
accounting, truthful bounded UTXO and final integrated/source/wheel/coverage gates
remain. See SDK4_17_SETTLEMENT_COMPONENT_QUALIFICATION.json and progress register.
Collect sessions17014/99372 complete; no owned live fixture active. Commit coherent
component and push before further work; no SDK4.18/SDK5.


## SDK4.17 genuine bounded-Core-history capability blocker

Latest owner reauthorized17+18 to fullSDK4, superseding pauses. Restored local pause
note and verified5e8df10 origin equality/authentication. No completed work restarted.
Read-only source/catalogue audit and tiny isolated two-block probe3.478s establish
SDK4-HISTORY-001. Active-chain/mempool indexing omits wallet-retained orphan records;
Core listtransactions count+skip materializes prefix, listsinceblock scans mapWallet
without bounded page parameters, getchaintips scans BlockIndex. Existing fail-closed
SDK safeguards preserved. Strict end-to-end Core bounds vs explicit Core-side cost
exception requires owner decision; no routine design approval, Core edit or silent
mandatory-gate weakening. Evidence/source digests and precise options recorded in
SDK4_17_CORE_HISTORY_FINDING.json. Initial probe confirmation assumption fixed0 vs
negative; failed run not counted. Parent storage OPEN;17 checklist2/20=10%, acceptance0.
All owned Core/datadirs cleaned, no large benchmark or financial transfer. Last
accepted SDK4=91%;16 b83a197/6ac792d;settlement component5e8df10 preserved.


LATEST OWNER RESOLUTION: history capability/resource decision resolved explicitly.
Proceed17+18 with bounded SDK resources and complete reconciliation; Core internal
RPC prefix/scan costs are DEFERRED_OWNER_APPROVED_CORE_RPC_LIMITATION alongside
existing tracked compatibility matters. Core modifications deferred until entire
SDK complete, then new cursor API + SDK integration/joint qualification required.
No financial weakening or unrestricted scalability claim. Resume implementation.
