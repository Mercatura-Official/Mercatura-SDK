# SDK3 implementation checkpoint

SDK2 starting commit: a774a53994a798c2a8c2775647551bc64cd1f732.
Core reference: a2e485bfa85c621a9dbace3e6a587544ac3fafdd (v1.0.4).

SDK3.1–SDK3.16 implementation and qualification complete; final containing-commit
push/equality verification is required before reporting the execution checkpoint done.
Final project-owner acceptance remains pending. SDK3 weighted completion 100%;
overall SDK planning completion 25% after that verified final synchronization.
SDK3-NET-002 / SDK3-RPC-001 RESOLVED. SDK3-GIT-AUTH-003 RESOLVED.
Latest report: SDK3_COMPLETION_REPORT.md; final machine evidence:
SDK3_16_QUALIFICATION.json. Preserve this versioned SDK3 snapshot; do not begin SDK4.
Original master order and later decisions remain in SDK3_MASTER_WORK_ORDER.md and
SDK3_MAINTAINED_REQUIREMENTS.md. SDK3.12 partial-work preservation inventory remains
SDK3_12_RESUME_INVENTORY.json. Historical progress/stop entries below are superseded
by the final audit evidence and the restored gates.
Historical blocked records below are superseded by the resolution evidence.

SDK3.1 evidence (2026-12-15):

- Added root pyproject.toml; source initializer, version mirror and py.typed;
  Python README; four standard-library foundation tests; exact build requirements
  and component-level build qualification record.
- Editable install passed; wheel build and isolated installation passed. Four
  tests passed against each installation, including outside-tree isolated imports.
  These are four unique unit tests, repeated for two installation modes.
- Wheel contains exactly eight allowed files, including MIT license and typing
  marker. No runtime requirements or unimplemented namespace packages included.
- All 16 historical validators passed: 3,840 checks, zero failures.
- All 110 historical SHA-256 entries matched. Pinned Core HEAD and both binary
  hashes matched; no tracked Core changes (including staging).
- Existing untracked Core resources were present before work and remain untouched.
- Origin URL verified; remote main equals initial local HEAD. Initial sandbox DNS
  failure resolved using authorized network execution.
- Qualified build scope and medium finding disposition are recorded in
  packaging/python-build-qualification.json. No platform qualification beyond
  Linux CPython 3.10.12; no stable release qualification.
- Temporary logs and build tools: /tmp/mercatura-sdk3-audit and
  /tmp/mercatura-sdk3-build. No daemon started; .regtest untouched.

## SDK3.2 evidence

Immutable Network and NetworkParameters profiles, recursively immutable generated
protocol reference, explicit identity verification, canonical genesis bytes,
custom signet challenge verification/message-start derivation, supported regtest
profiles, activation predicates and bounded capacity calculations implemented.
Consensus and policy namespaces remain distinct. No consensus engine implemented.

Eight new network unit tests; full suite 12 passed. Generation drift check passed.
All 16 historical validators passed (3,840 checks, zero failures); all 110 baseline
hashes, pinned Core HEAD, tracked-file integrity and binary hashes passed.
Wheel inventory expanded to ten files and checked; build qualification disposition
updated for the explicit package inventory. No runtime dependency additions.

## SDK3.3 evidence

SDK3.2 checkpoint: edcf1b7a9900ac253e90577ccf0b69fff21fcf2c, synchronized.
SDK3.3 implements Amount/SignedAmount, exact RPC decoding, rational FeeRate,
FeeSize/FeeQuote, checked Balance/accounting, FeeLimits and bounded historical
aggregation. All 183 permanent monetary vectors exercised through production
code; 3 new unit tests with subtests, 15 accumulated tests passed. Wheel inventory
11 files passed. All 110 historical hashes and unchanged historical validator
inputs verified; reuse SDK3.2's 3840 passing checks under revised owner policy.
Pinned Core, tracked files and binary hashes passed. No runtime dependencies.

Containing SDK3.3 commit is checkpoint after verified push equality. Cumulative
SDK3 planning progress: 12%; overall estimate 16.2%. Next: SDK3.4 structured errors.
Owner revision: continue immediately after each checkpoint; resource stops must
identify a genuine observable limitation, not anticipated next-subphase effort.

## SDK3.4 evidence

SDK3.3 synchronized checkpoint: ce25f6eb0c505f74638b7a1e0a5368ed8d035c1a.
Generated registry covers all 124 approved codes. Implemented category exception
hierarchy, separate Core codes, execution metadata, explicit retry constraints,
financial reconciliation semantics and sanitized machine-readable serialization.
Untrusted messages are discarded. Four new tests; accumulated suite 19 passed.
Schema shape checked with stdlib; full metaschema qualification remains SDK3.9/15.
Wheel allowlist expanded to 13 files. Baseline 110 hashes and Core integrity pass;
unchanged historical evidence reused (3840 passing checks). No dependencies added.
Containing SDK3.4 commit is completed after push equality verification.
Cumulative SDK3 planning progress 16%; overall estimate 16.6%. Next SDK3.5 codec.

## SDK3.5 evidence

SDK3.4 synchronized checkpoint: 8fc0ed6e8477c182bcfdddc274aa38d1fdec7d60.
Standalone JSONRPCCodec with exact monetary emission, Decimal decoding, strict
UTF-8/duplicate-key/protocol checks, null-result distinction, pre-parser nesting
and numeric bounds, request/response limits, correlated bounded batches and UUID
request IDs. Unknown remote error data is retained as an explicit redaction marker;
raw message/data never enter diagnostic exceptions. Forward top-level fields kept.
Seven new tests, accumulated 26 passed, including applicable permanent codec
vectors, concurrent identifier generation and bounded malformed-input cases.
Wheel inventory 15 files; historical hashes/input stability and Core gates pass;
3840 prior historical passing checks reused. No runtime dependency additions.
Containing SDK3.5 commit is completed after verified remote equality.
Cumulative SDK3 planning progress 22%; overall estimate 17.2%. Next SDK3.6 auth.

## SDK3.6 evidence

SDK3.5 synchronized checkpoint: 7722379c9a133ef567451fa1b911d4211111223f.
Immutable explicit Endpoint, root/wallet routing, URL credential rejection,
verified TLS context, private-CA configuration and explicit tunnel assertion.
Lazy static, environment, application and cookie credential providers with
redacted representations; bounded POSIX cookie permissions/type checks and rotation.
Non-POSIX cookie providers fail closed pending ACL qualification; other providers
remain portable. No credentials accessed or connections made during construction.
Five new tests, accumulated 31 passed, zero skipped on this Linux environment.
Wheel inventory 16 files; historical integrity and Core gates passed; 3840 prior
historical checks reused. No runtime dependencies. HTTP redirects and credential
forwarding will be controlled by transport in SDK3.7; no transport yet advertised.
Containing SDK3.6 commit completed after push equality. Cumulative SDK3 27%;
overall estimate 17.7%. Next SDK3.7 HTTP transport.

## SDK3.7 evidence

SDK3.6 synchronized checkpoint: 38b5c14a4c71fb95495ffba58626f1fc6aedd6f7.
Injectable HTTP transport protocol and http.client implementation: verified TLS,
4-connection/256-queue ceilings, persistent reuse/idle expiration, size limits,
connection/inactivity/pool/overall budgets, cooperative cancellation, no redirects,
no retries and conservative execution uncertainty. Context manager and close tested.
Eight local transport tests; accumulated suite 39 tests. Tests require elevated
loopback socket permission in this sandbox. TLS fixture uses existing Ubuntu-patched
OpenSSL; package provenance/security scope recorded in build qualification JSON.
No system packages installed or changed. Temporary TLS resources cleaned by tests.
Hard wall-clock deadlines are not claimed; resolver and stdlib internal read-loop
limitations and cooperative cancellation are documented in Python README.
Containing SDK3.7 commit completed after verified push equality. Cumulative SDK3
35%; overall estimate 18.5%. Next SDK3.8 public RPC client and full historical rerun.

## SDK3.8 evidence

SDK3.7 synchronized checkpoint: 0ef75368c524037126b0a16f077008fd4b6ba6a5.
Public RPCClient, separate connectivity/synchronization/financial states, pinned
Core version and explicit network verification before application RPC on each new
HTTP connection, minimal explicit method classifications, bounded read-only retries,
wallet scopes sharing resources, read-only batches, method timeout overrides,
cooperative cancellation, definitive cookie rejection refresh and explicit admin
mutation authorization. Unknown and financial mutations fail closed until the
journal-backed SDK3.12 workflows exist; they are not advertised as operational.

Six new controlled client tests; accumulated 45 unit tests passed. Reproducible
read-only existing-regtest smoke passed (height 0, READY, unsynchronized, financially
not ready). Existing node/data unchanged. Complete 16 historical validators rerun:
3840 passed, zero failed. Separate durable historical evidence JSON records validator
hashes/environment. All 110 baseline hashes and Core integrity passed. Wheel inventory
18 files; no runtime dependencies added. TLS/deadline platform limits remain as
previously documented. No Windows/macOS execution qualification claimed.

Cumulative SDK3 planning progress after synchronization: 44%; overall estimate 19.4%.
Next SDK3.9 typed methods/models, runtime capabilities and schema qualification.

## SDK3.9 blocked checkpoint / SDK3-RPC-001

Stop reason: confirmed HIGH network-identity verification defect. A local test
closes the HTTP connection immediately before send; http.client silently reopens
it without the SDK connection verifier. The application RPC proceeds against a
fixture with changed chain identity. Regression fails on the current implementation.
No external system was targeted and no financial mutation was enabled.

Current complete implementation suite: 51 tests, 50 passed, 1 failed. Failure:
ClientTests.test_closed_socket_cannot_reconnect_without_verification. Historical
integrity: all 110 hashes pass; SDK3.8 full reference evidence remains 3840/0.
Core HEAD unchanged and no tracked Core modifications. Existing .regtest preserved.

Proposed smallest fix (not applied): disable implicit auto-open on HTTP connections
so every reconnect enters the explicit verified path. Qualify the race regression,
all accumulated tests, lifecycle checks and isolated Core interoperability before
restoring SDK3.8 acceptance or completing SDK3.9. Do not silently accept the risk.

Partial SDK3.9 work remains in the working tree and is inventoried with SHA-256
in SDK3_BLOCKED_WORKTREE.json. It includes generated public catalogue metadata,
explicit wallet-scope checks, typed request/response models, capability/error mapping,
schema qualification scripts, and the failing regression. No SDK3.9 completion or
implementation commit is claimed. Six development-only schema dependencies were
qualified and installed offline from exact hash-verified artifacts; records and pins
are preserved in packaging/python-schema-qualification.json and requirements file.

Local qualifications before stop: 21 metaschemas, 124 error instances, 7 method
metadata instances; 8 typed Core model integrations and 7 result-schema instances
passed in a dedicated temporary regtest datadir (including one mined fixture block
and explicitly created fixture wallet). All temporary daemons/datadirs cleaned.
The CLI fixture initially mishandled plain-text strings; that fixture defect was
corrected and the complete integration rerun passed. No Core files were changed.

Security finding record: SDK3_RPC_SECURITY_FINDING.json. Only checkpoint/evidence
documents are committed at this stop; partial production/test work remains intact
and uncommitted. Continue with remediation and SDK3.9, not a restart of SDK3.1–7.

## Approved security remediation / restored SDK3.8

Correction commit: ddfc1a5e02fd8e48111c8f257ecbec67f2ad931c. Only transport auto_open=0 and the
17-line regression were committed; no SDK3.9 implementation was mixed into it.
All 14 inventoried files matched their original hashes before this commit.
Clean corrective SDK3.8 wheel passed 46 tests; complete current workspace passed
51 tests. All 16 historical validators passed 3840 checks, zero failures; 110 hashes,
pinned Core and read-only isolated-regtest smoke passed. No Core modifications.
Security finding register now records RESOLVED with verified evidence; no waiver.
Resume SDK3.9 immediately using preserved source and dependency qualifications.

## SDK3.9 evidence

SDK3-RPC-001 corrective commit ddfc1a5 and resolution commit 6862121 pushed and
verified separately before resuming. Preserved SDK3.9 source was reused intact.
Generated public catalogue metadata covers 160 Core methods; hidden methods are
excluded. Explicit execution/domain/wallet classifications retain conservative
unknown handling. Unsafe/unqualified financial methods are not operational APIs.
Typed requests, node/block/UTXO/wallet response models, exact field-level monetary
validation, forward fields, missing/null distinction, capability detection and Core
error mapping implemented. TypedCall provides a typed extension boundary sharing
the same execution gate; custom decoders do not imply SDK qualification.
Seven built-in typed method contracts have qualified metadata; subsequent interface
phases extend their domain coverage. Unknown methods cannot bypass execution safety.

Six new model tests; 52 accumulated tests passed. Eight typed Core integrations and
seven result-schema instances passed on pinned temporary isolated regtest (fixture
wallet and one block only); temporary daemon/datadir removed. Schema qualification:
21 metaschemas, 124 SDK error instances, seven method definitions passed offline.
Six exact hash-pinned development-only schema dependencies qualified; no SDK runtime
requirements added. Platform qualification limited to Linux CPython 3.10.12.
All 110 historical hashes and Core integrity pass; fresh full 3840/0 historical
remediation evidence reused under owner policy. Wheel allowlist now 21 files.
Cumulative SDK3 planning progress 52%; overall estimate 20.2%. Next SDK3.10.

## SDK3.10 evidence

SDK3.9 synchronized checkpoint: bd4556b4ab3760685c1471820faa96a2cc46ccfc.
BlockchainClient adds typed chain observations, height/hash/header/raw/decoded block
retrieval, statistics, difficulty/chainwork, active membership and confirmations,
synchronization/pruning context, peer/mempool/mining/deployment inspection, bounded
range iteration and authoritative getemissioninfo subsidy (integer base units).
Multi-call observations carry tip context and explicitly do not claim atomicity;
changed tips fail closed. Native activation/capacity calculations identify their
configured-profile source. Historical BODY_EXPECTED is not proof of availability.
Explicit max_response_bytes enables larger finite operator-selected response budgets;
ordinary 64 MiB defaults, JSON nesting/numeric bounds and secure reconnection remain.

Three new unit tests; accumulated 55 passed. One dedicated isolated Core blockchain
inspection scenario passed, including raw/decoded verbosity 0–3, emission, mining,
one fixture block and confirmations. Temporary resources cleaned; existing SDK node
unchanged. Historical 110 hashes and Core integrity pass; full 3840/0 evidence reused.
Wheel inventory 22 files; no mandatory runtime dependencies. Large scheduled block
sizes and non-Linux execution are not runtime qualified; bounds remain explicit.
Containing SDK3.10 commit completes after verified push equality. Cumulative SDK3
planning 58%; overall estimate 20.8%. Next SDK3.11 addresses and UTXOs.

## SDK3.11 stop / SDK3-NET-002

Default signet identity accepts a custom challenge. Pinned Core uses the same
signet genesis independently of challenge selection, while SDK default profile
leaves signet_challenge=None and RPCClient verifies challenge only when non-null.
A temporary loopback-only Core custom-signet node reached READY under the default
SDK signet profile. No funds, wallet creation, mining or external peers were used.
The process was stopped and its temporary datadir removed.

New regression test_default_signet_rejects_custom_challenge fails. Full current
suite: 59 tests, 58 passed, 1 failed. All 110 SDK2 hashes match; Core remains pinned
and tracked files unmodified. SDK3-RPC-001 remains fixed and its regression passes.

Proposed minimum correction, not applied: pin the authoritative default signet
challenge from Core; require matching RPC challenge for default and custom signet;
decode evidence for every signet connection. Preserve Core's fixed default message
start and separately derived custom message start. Validate positive default/custom
connections and cross-challenge rejection before restoring acceptance.

Eight pending source/test/metadata files are preserved and hashed in
SDK3_11_BLOCKED_WORKTREE.json. Partial SDK3.11 includes native Bech32m addresses,
script/outpoint/UTXO types, conservative maturity/eligibility, wallet lock observations,
bounded wallet UTXO retrieval and explicitly authorized Core scan wrappers. Three
new static unit tests pass; Core address/UTXO parity and full SDK3.11 qualification
have NOT been completed. Encoding attribution/license notice is preserved alongside
packaging changes. No SDK3.11 implementation commit or completion is claimed.

Continue with the new security correction and SDK3.11 after the Section 28 stop
is addressed. Do not redo completed SDK3.9/10 work or discard pending files.

## Approved SDK3-NET-002 correction

Security correction commit: f7dfd46e06f52c0b38191227519b9b1aead079e7. SDK3.11 implementation was not
mixed into this commit; only network/client verification and dedicated tests/fixture.
All eight original inventoried files were verified before changes; pending work
was preserved and the security-related regression was committed with the fix.
Pinned default challenge and explicit custom expectations are never learned from
the connected node. Strict evidence is required on every new signet connection.
Default fixed message-start and custom-derived behavior remain unchanged.
Clean corrective wheel: 61 tests passed; current workspace: 64 passed. Five real
signet scenarios and live regtest smoke passed. Full historical rerun: 3840/0;
110 hashes and pinned Core source/binaries intact. Temporary fixtures cleaned.
Resume SDK3.11 immediately; no approval pause or risk waiver.

## SDK3.11 evidence

Security correction f7dfd46 and resolution 75d2d1b were pushed separately before
resuming preserved work. Native address/script types, canonical outpoints,
source-aware UTXO observations, candidate maturity, conservative wallet eligibility,
wallet locks, bounded enumeration/aggregation, set statistics and explicit Core
scan controls implemented. Unknown outputs never become proven spent or zero funds.
Coinbase maturity and Core wallet policy remain separate: candidate maturity at
100 confirmations; normal pinned Core wallet selection observed at 101. SDK uses
Core's selection evidence instead of overriding that policy. Core source evidence:
src/wallet/wallet.cpp GetTxBlocksToMaturity; src/wallet/spend.cpp AvailableCoins.

Four address/UTXO unit tests (including permanent maturity/state/recognition vectors);
accumulated suite 65 passed at the final gate. One isolated Core scenario passed:
native address parity/uppercase/negative checksum, observed UTXOs, scanning, wallet
bounds, actual lock observations and 100/101 maturity/selection boundary. Fixture
mining has explicit 600-second timeout and approved read-only retries for stale
idle connections; no mutation retries added. Temporary resources cleaned.
Core encoding attribution and MIT license notice packaged; no new runtime deps.
All historical hashes/Core integrity remain mandatory; unchanged 3840/0 evidence
reused. Wheel allowlist 25 files. Cumulative SDK3 progress after synchronization:
63%; overall estimate 21.3%. Next SDK3.12 controlled transaction lifecycle.

## SDK3.12 resumption in progress

Remote main verified equal to aa11963 before any resumed edits. All 65 existing
tests, 110 baseline hashes and pinned source/binary checks passed. Preserved partial
work adds four transaction modules, controlled internal RPC calls and packaging.
Original prompt history supplied the complete approved work order; no subphase
design has been restarted. New owner documentation and deferred maturity decisions
are maintained separately from the frozen historical baseline.

Six transaction unit tests and one controlled one-shot client regression added.
Initial live Standard PQ funding/signing/policy/broadcast and mempool reconciliation
passed. Expanded fixture passed Standard PQ plus grouped MercaWeave spends; PSBT
signing initially used ALL, which native Core explicitly rejects. Corrected to
the authoritative DEFAULT mode (src/psbt.cpp); full fixture rerun in progress.
The first grouped fixture also required explicit regtest activation; fixture now
sets -mercaweaveheight=0 and the identical explicit SDK profile. No Core changes.
One misplaced assertion in the new test was corrected; no historical test removed.

Repeated destination RPC construction remains disabled. Investigated ParseOutputs
and alternative joinpsbts; the latter shuffles outputs. Exact limitation and SDK4
implications are recorded in SDK3_TRANSACTION_LIMITATIONS.md. No silent merging,
ordering relaxation or independent constructor was introduced. No completion gate
or SDK3.12 implementation commit is yet claimed.


## SDK3.12 acceptance evidence

Typed transaction/witness identities, independently correlated wire/hash container,
spent-output/metrics/status observations, explicit ordered construction and change,
exact fee gates, Core signing, PSBT creation/funding/processing/finalization,
policy testing, durable SQLite operation evidence and conservative reconciliation
implemented. Scripts/witnesses and coinbase distinction are preserved. One-shot
controlled RPC boundaries never retry financial operations. Post-execution decoder
or follow-up read failure remains ambiguous and blocks subsequent journal mutations.
No transaction recreation/replacement or silent destination coalescing occurs.

Seven new tests (six transaction tests plus client no-retry regression); accumulated
72 passed. Isolated installed wheel also passed all 72 tests from outside the source
tree; exact 29-file wheel inventory/runtime dependency/license gate passed. Existing
qualified build dependencies reused; standard-library system SQLite qualification
added to packaging record. Non-POSIX journal use remains fail-closed pending ACL and
filesystem qualification; actual hardware power-loss testing is not claimed.

One complete isolated transaction scenario passed, including Standard PQ raw lifecycle,
ordered three-output batch/change, grouped two-input MercaWeave raw and PSBT signing,
Standard PQ PSBT processing/finalization/broadcast, current acceptance, confirmation,
authorization rejection, persisted bytes and restart evidence. Explicit temporary
regtest MercaWeave activation matched SDK profile; all fixture resources cleaned.
Native PQ PSBT signing uses Core's required DEFAULT mode. Core's complete=False
under finalize=False is retained; extraction is a separate finalization result.

Historical 110 hashes/unchanged validator inputs and pinned Core source/binary gates
passed; unchanged 3840/0 historical evidence reused. Existing SDK regtest untouched.
Repeated destination construction path is explicitly unavailable with its exact
Core limitation and SDK4 batching implications documented. Deferred Core wallet
maturity review and mandatory all-role MercaWeave guide acceptance recorded separately
from SDK2. Python developer documentation now includes applicable MercaWeave guidance.
After verified push: SDK3 73%, overall estimate 22.3%. Next SDK3.13 wallet interfaces.


## Section 28 stop — SDK3-GIT-AUTH-003

SDK3.12 implementation commit: b301b79270d5300009bd5efb31ac11cfbf4901c4.
`git push origin main` failed because Git could not obtain an HTTPS password.
The configured cache helper has no available password and no askpass is configured.
No credentials were displayed or searched for in unrelated files. Remote main was
verified unchanged at aa1196334a73ce4f38e2232396e21d0069d7b5c4 after failure.
Local implementation tree was clean after commit. No security finding is inferred;
this is a blocking repository-access/acceptance-gate failure.

Section 26 prohibits beginning the next subphase before the push/equality checkpoint
passes. SDK3.13–16 therefore remain unstarted. Completion is SDK3 63%, overall
estimate 21.3%; SDK3.12 will raise those to 73%/22.3% only after synchronization.
The exact evidence, qualification results, preservation and minimal corrective action
are in SDK3_GIT_AUTH_BLOCKER.json. Restore the existing origin's authentication via
the owner's trusted credential setup, push these existing commits without rewriting
history, verify equality, record resolution and immediately resume SDK3.13. No need
to repeat qualified SDK3.12 tests unless underlying inputs or environment change.

This checkpoint is committed locally. Synchronization itself remains blocked by
that same unavailable credential; no alternate remote or transport was substituted.


## Git authentication resolution and SDK3.12 restoration

Noninteractive fetch and authoritative ls-remote confirm exact equality at
9e86ebae70ac644161833415124c6b98f5dd6b47; working tree clean. All 110 historical
hashes and pinned Core source/binaries reverified unchanged. The 72 passing unit
and installed-wheel tests and live Standard PQ/MercaWeave raw/PSBT qualification
remain valid; underlying implementation inputs have not changed. SDK3-GIT-AUTH-003
is RESOLVED. SDK3.12 accepted after synchronization; resume SDK3.13 immediately.


## SDK3.13 evidence

SDK3.12 restoration c8859aa synchronized before implementation. Explicit scoped
WalletClient adds inventory, create/load/unload, typed info and capabilities,
confirmed/trusted/pending/immature/unavailable balances, bounded signed history,
Standard PQ and opt-in recovery-ready MercaWeave issuance, address info, readiness,
lock/unlock, full Core backup/restore and explicit rescan/progress/abort. No private
key export or independent wallet storage. Passphrases excluded from journal evidence.
All wallet mutations are one-shot, explicitly authorized and durably journaled.

Restore sets a durable recovery gate before RPC execution. Core key-accounting
completeness does not prove ordinary historical rescan completion: restored encrypted
fixture balances recovered only after explicit unlock and full rescan. Until then
SDK balances remain unavailable, readiness false and financial mutations blocked.
Gate survives restart; scoped unlock/lock/rescan remain possible. Schema 2 migrates
existing submission journals and makes older implementations reject the new schema.
Root restorewallet metadata corrected when enabling its previously unavailable API.

Five new wallet tests, accumulated 77 passed. Isolated encrypted Core wallet scenario
passed inventory, lifecycle, exact immature/confirmed balances, Standard PQ/v3 issuance,
lock/readiness, history, backup, restore and full rescans; all temporary resources
cleaned. 30-file wheel allowlist passed; no new dependencies. Historical 110 hashes
and pinned source/binary checks passed; unchanged 3840/0 evidence reused. Python
wallet/custody documentation covers group-aware usage, issuance backups, recovery,
benefits, limits and comprehensive MercaWeave links. Deferred maturity review intact.
After verified synchronization: SDK3 81%, overall estimate 23.1%. Next SDK3.14.


## SDK3.14 evidence

SDK3.13 synchronized at 6eb7fb8 before starting. RPC polling, normalized envelopes,
network/source/wallet-bound streams, replaceable CheckpointStore, SQLite checkpoints,
atomic event/checkpoint commits, durable IDs/uint64 decimal sequences, subscription
lifecycle, contiguous acknowledgements, callback outcomes, at-least-once replay,
30-day acknowledged-only pruning, bounded queues/batches/payloads and synchronous/
asynchronous scheduling implemented. Ordered disconnections/connections use retained
verified ancestry. Same-height/shorter/deep forks, reversible confirmation thresholds,
wallet cursors, unknown/conflicted observations and changed-tip detection fail closed.
Initial catch-up chunks preserve the original wallet cursor. No financial mutations
or exchange/merchant business events. Optional ZMQ discovery/hint protocol only;
actual ZMQ transport not implemented or claimed. Without the shared submission
journal, wallet accounting remains conservatively false in checkpoints.

Ten new event tests, accumulated 87 passed. Tests cover replay/restart, callback
failure, acknowledgement continuity, duplicate suppression, backpressure, deep forks,
threshold loss/recovery, uint64 exhaustion, initial cursor preservation, changed tips,
async shutdown, identity rejection and atomic storage-failure rollback. Sandbox
asyncio wakeups require the same local socket/thread permissions as transport tests;
full qualified gate passed with those permissions; two stalled restricted test
processes were stopped, without touching unrelated processes.

One live isolated Core event scenario passed reorganization [3,2] disconnects and
[2,3,4] connects, wallet threshold loss, checkpoint/envelope schemas, restart/replay
and duplicate suppression. Replacement coinbases use a distinct destination so the
fixture actually exercises transaction confirmation loss rather than identical
coinbase transactions reappearing on the new branch. Temporary resources cleaned.

All 16 historical validators rerun: 3840 passed, zero failed; per-suite and validator
hash evidence in SDK3_14_HISTORICAL_VALIDATION.json. All 110 historical hashes and
pinned Core integrity passed. Wheel exact 32-file allowlist passed; no dependencies
added. Python event/monitoring/explorer guidance includes applicable MercaWeave
benefits, grouping limits, exact identities, recovery and comprehensive links.
Tracked wallet IDs capped at 4096; deep or capacity-exceeding reconciliation requires
an explicit operator recovery plan, never silent history/data loss. After verified
push: SDK3 90%, overall estimate 24.0%. Next SDK3.15 integrated qualification.


## SDK3.15 qualification in progress

SDK3.14 remote equality verified at 7561b45. Reusable integrated qualification
runner adds deterministic generated properties, line coverage and resource baselines,
all isolated integration scripts, full historical validators, schemas, dependency
inventory and fresh wheel-only venv tests. Import-safety audit now includes every
implemented namespace. New abrupt-process-exit journal regression passes; accumulated
suite is 88 tests. Controlled live transaction fixture now drops a successful Core
broadcast reply and requires durable ambiguity/restart reconciliation; event fixture
adds abrupt child exit after durable delivery. No production implementation change
is mixed into this qualification subphase. Full integrated gate is running; no
SDK3.15 completion or progress increment is claimed until all results are recorded
and its commit is synchronized.


## SDK3.15 evidence

Integrated gate passed on Linux WSL2 x86-64 / CPython 3.10.12. Accumulated and fresh
wheel-only isolated-venv suites each passed the same 88 tests, zero skips/failures.
Four generated properties x 1000 cases passed (4000 cases, counted separately).
Seven isolated scenario scripts passed: typed RPC/schema parity, blockchain, address/
UTXO and 100/101 maturity boundaries, Standard PQ/MercaWeave raw/PSBT lifecycle,
encrypted wallet recovery, live event reorganization/crash/replay, and five default/
custom signet identity scenarios. Live accepted-broadcast reply loss was submitted
once, persisted as AMBIGUOUS, blocked further mutation and reconciled the original
transaction after journal restart. Abrupt PREPARED and delivered-event process exits
preserved claims/identities. Existing TLS/auth/redaction, bounds, network mismatch,
concurrency and reconnect regressions pass. Security/fault unit subset is 46 of 88,
not 46 additional tests. All temporary nodes/datadirs cleaned.

Schemas: 21 metaschemas, 124 errors, 7 method contracts, 7 live RPC results, 40 event
envelopes and 1 checkpoint. Full historical rerun: 3840/0, all 16 validators; 110
hashes and pinned Core source/binaries passed. Exact 32-file wheel, MIT notices and
zero third-party Python runtime requirements passed. Seven installed dependency
versions, 494 RECORD files and 21 qualified license digests verified; unchanged
provenance/security qualifications reused. MEDIUM restricted-build disposition
retained; HIGH findings remain resolved. No unresolved blocker accepted or waived.

Line coverage: 2664/2783 hand-maintained production executable lines, 95.72%; excludes
generated registries, subprocess imports and Core/native internals, with no branch
coverage claim. Diagnostic property resource baseline: 5.47 seconds / 183410 peak
traced Python bytes under instrumentation, no invented performance target. ZMQ runtime
UNAVAILABLE; optional delivery not implemented or claimed. Non-Linux execution,
hardware power-loss, scheduled maximum-size blocks and hard wall-clock transport
deadlines remain unqualified, as documented.

Full machine evidence: SDK3_15_QUALIFICATION.json; consolidated scope/limitations:
SDK3_INTEGRATED_QUALIFICATION.md. Reproduction runner includes post-run dependency
reverification and exact security/fault subset classification, separately checked
against the successful run without repeating unchanged Core workflows. No production
implementation changed during this subphase. After verified push: SDK3 97%, overall
estimate 24.7%. Next SDK3.16 final audit/completion; do not begin SDK4.


## SDK3.16 audit in progress

SDK3.15 equality verified at 231c1ca before proceeding. Final combined regression
is running with the unchanged production implementation plus the two documented
non-production examples. Role-specific MercaWeave guidance covers every required
integrator type in docs/python/INTEGRATION_GUIDE.md, with Python README context.
Joint development compatibility review is SDK3_COMPATIBILITY_AUDIT.md; frozen SDK2
matrix remains unchanged. SDK3 public API inventory and maintained traceability cover
332 master letter requirements, 34 historical major mappings and 30 deferred records.
Only DEF-001–004 are qualified in their SDK3 scope; later independent/native/release
work remains deferred. Snapshot validator defaults to historical committed blobs,
so future legitimate implementation changes will not invalidate SDK3 evidence.
The manifest/completion report will be finalized after the mandatory combined run.
No SDK3.16 completion or SDK4 authorization is claimed in this in-progress entry.


## SDK3.16 final evidence / project-owner acceptance checkpoint

SDK3.15 synchronized at 231c1ca before final audit. All sixteen subphases reviewed
against the original master order, pinned source, historical baseline, public API,
financial boundaries, dependency/license records and security dispositions.
Maintained traceability covers 332 master letter requirements, 34 historical major
requirements and all 30 deferred records. SDK3-only scope complete; native, independent
wallet, exchange/merchant business logic, TypeScript/Go and release work remain deferred.
DEF-001–004 qualified in SDK3 scope; remaining deferred records retained. Core maturity
alignment remains a separate maintenance review requiring a joint audit if changed.
Mandatory all-role MercaWeave documentation is maintained and satisfied by the new
Python guide and README; future guides retain the same requirement.

Final combined gate PASS: 88 accumulated units and the same 88 installed-wheel units,
zero failures/skips; 4000 generated property cases; eight isolated integration/example
scripts including lost accepted-broadcast reply, encrypted full recovery, live fork,
abrupt process exit/replay and five signet scenarios; 21 metaschemas / 124 errors /
7 methods / 7 live RPC results / 40 event envelopes / 1 checkpoint. Full historical
rerun: 3840/0, all 16 suites. 110 historical hashes and pinned Core source/binaries
intact. Two non-production examples passed without changing Core state. Exact
32-file wheel, zero third-party Python runtime requirements, seven tool versions,
494 installed RECORD hashes and 21 license digests passed. Final line coverage:
2666/2783 hand-maintained production lines, 95.80%, with documented exclusions and
no branch-coverage claim. All temporary fixture nodes/datadirs cleaned.

New completion report, API/requirements inventories, joint development compatibility
audit, role-specific guide/examples, versioned implementation manifest and completion
validator establish the SDK3 development baseline. Validator defaults to immutable
historical Git blobs, not perpetual freezing of future mutable working files.
This execution checkpoint and the manifest itself are excluded from its digest scope.
A current workspace/live-integrity audit is explicit and used before final staging.

No unresolved critical/high/unknown finding; MEDIUM restricted-build disposition
retained with inventory controls. Construction duplicate-destination path remains
disabled and documented for SDK4; no merging or Core modification. POSIX durability,
cooperative deadlines, bounded event/history/tracked-wallet resources, unavailable
ZMQ and unqualified platform/release limits remain explicit. SDK3 is not a stable
or production-ready complete SDK release. No SDK4 work began.

The containing SDK3.16 commit must be pushed with git push origin main and exact
local/origin/authoritative equality plus clean working tree verified. On resumption,
verify that condition rather than repeating qualified work. Once verified, stop for
final project-owner acceptance at SDK3 100%, overall SDK planning 25%.

Final completion validator positive current-workspace/live-integrity audit passed:
139 implementation file digests, all 16 phases, exact 332 master requirements,
34/30 traceability dispositions, final qualification and 110 historical hashes.
A separate tampered temporary manifest was rejected; the repository manifest was
not altered. Final staged paths/whitespace were audited; only intended SDK3 artifacts
are included. Default historical-snapshot validation is repeated after the commit.
