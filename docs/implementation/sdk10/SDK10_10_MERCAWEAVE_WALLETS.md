# SDK10.10 — independent Go MercaWeave wallets and transactions

The Go SDK implements permanent MercaWeave groups,64-member deterministic
ownership, purpose/account namespaces, idempotent distribution, retirement,
authenticated record import, independent recovery attestations, grouped/mixed
construction, exact selection/fees, native signing, offline/separate-owner PSBT,
public durable submission, bounded monitoring and consolidation. The shared
Standard PQ lifecycle remains qualified. SDK10.11–16 acceptance is separate.

`SDK10_10_QUALIFICATION.json` records final qualification and exact input/evidence
hashes; `SDK10_10_INTERFACE_MAP.json` maps47accepted declarations and52reviewed
methods onto actual idiomatic Go interfaces/compositions. Counts describe an
inventory, not proof of behavioral coverage. The SDK stays `1.0.0-dev`.

## Architecture and safety

`mercaweave` contains immutable public member/group/manifest/records/certificate
formats and Native-backed commitment construction. `crypto.GroupedDigests` uses
the unchanged native PQH384domains17–24 and established authorization framing;
`crypto.VerifyGrouped` verifies every group and every Standard PQ input.
`psbt.Container` implements the strict MercaWeave namespace, full previous-output
validation, canonical earlier anchors, bounded map fields, unknown-field
preservation, partial evidence inspection, merge and verified finalization.
No second cryptographic engine, algorithm, database schema or provider is added.

`GroupManager`/`GroupAddressManager` compose the frozen wallet16SQLite schema and
native opaque custody. Keys, nonces, scripts, vault/generation and identities are
checked before authority is used. Core-managed receiving uses the existing typed
Core wallet, permanent endpoint/scheme/wallet binding and journaled one-time
operations. Public binding exposes copied noncredential metadata only.

`GroupCoinSelector` implements all seven accepted bounded strategies. Exact
marginal fractions pool economical members without floating-point accounting.
Manual ordering is preserved; candidates, strategy trials and chosen inputs are
bounded. `FundGrouped` shares the exact Standard PQ change/dust/remainder helper.
Repeated destinations retain independently mapped positions. Serialized size,
weight, verification cost and fee-accounting bytes remain distinct.

`GroupSigner` and `GroupPSBTController` compose the existing durable intent,
one-time claims, reservations and original-evidence lifecycle. Completed group or
Standard PQ signatures are persisted before subsequent private dispatch.
Cancellation/lock/close/generation changes retain completed authority and report
completed execution. Watch-only controllers retain no private wallet. Public
`Submitter` uses original bytes and permanent journal evidence; ambiguous execution
is never automatically replayed. Actual SIGKILL retains the original partial,
permanent claim and65active input reservations across reopening.

`GroupMonitor` retains storage/provider only. Group/address/all-MercaWeave reports
use indexed bounded work and durable exact aggregate checkpoints; stale reports
require restart and corruption persists a hold. `GroupConsolidationPlanner`
creates a preview only. Explicit approval/signing/submission still use the shared
controllers. Measurements distinguish estimate, counterfactual and container
evidence; exact rational percentages never expose mutable internal numeric state.

## Canonical export and recovery

The qualified TypeScript bounded export correction is preserved: sample at most
4097members in permanent address order, reject overflow, then sort only that
bounded sample by original reservation/member order. Competing native wallet
handles finishing groups out of order retain complete canonical ownership.
The4096-record/8179815-byte portable limit does not limit lifetime ownership;
65permanent groups/4160addresses remain intact after export rejection. Full
authenticated backups retain larger complete state. Accepted Python remains
unchanged and requires serialized group completion for portable export.

Imports retain original authenticated proof bytes and resume after actual SQLite
statement failure. Independent monitoring pins authenticate watch imports; a
certificate cannot establish its own trust. Private imports independently verify
native MAC/derivation. `GroupRecovery` verifies original distribution/retirement,
per-group snapshots, complete namespace highwaters, opaque custody, Standard PQ
highwaters and shared full-history/financial/journal gates. Authentication and
matching balances alone never establish readiness.

`SDK10-GROUP-INTEROP-001` documents an accepted-reference local recovery digest
difference: Python encodes retirement as integer0/1, TypeScript as a boolean.
Default Go preserves Python. Explicit typed format generation/attestation verifies
the same current complete snapshot, retains original source format/digest/evidence
atomically and preserves canonical internal checks. Unknown formats and implicit
grammar guessing fail closed. TypeScript validated the explicit Go TypeScript
digests; Python validated the Go defaults. Core commitments, record MACs,
certificates and signatures are unaffected. Reference sources remain unchanged.

## Qualification

Accumulated source and race contexts contain950unique passing named leaf cases
each, plus the separately appended Core delegation case and watch-only group backup:952current cases and
1904source/race executions. The wallet package has135current passing leaf cases.
CGO-disabled copied-module results retain707unchanged passing cases from16packages
and44passing affected wallet cases after synchronizing two stale test callers.
Failed attempts and exact input differences remain preserved.

Strict cgo pointer and ASan/UBSan/leak contexts qualify the grouped paths;
focused final capability/comparison/Core cases qualify their final changes.
Go race qualification is distinct from C memory-safety instrumentation. The
unchanged qualified shared native engine and SQLite are not claimed rebuilt.
Native process-kill durability is not a graceful teardown/leak claim.

Structural fuzzing executed9007grouped-PSBT cases and5650portable-record cases.
Maximum public format/manifest bounds, exact4096-member export/sentinel behavior,
actual interruption/resume, competing handles, generation revocation, explicit
watch/offline/separate-owner authority and permanent submission are covered.

Go verifies all four accepted Python/TypeScript portable group vectors and emits
new randomized group/Standard PQ/monitoring signatures which both references
verify. Go authenticated group archives preserve193permanent ownership records,
original distribution/retirement digests, monitoring proof, mixed signed PSBT and
original bytes: Python210checks and TypeScript211checks pass. Go verifies both
reverse authenticated archives with recovery holds retained. Portable archive,
record and transaction interchange is qualified; simultaneous live cross-language
SQLite access is not.

The actual Go/native/SQLite executable ran with `PATH=/nonexistent` on the owned
nonce-verified regtest. A freshly verified mature coinbase14funded independent
addresses; no reserved input was spent. The retained chain moved183→185 without
regeneration. Pinned Core accepted and confirmed:

- Mixed grouped/Standard PQ ordered repeated-output transaction
  `d3e5b6d5b6e7ff404b20bb2a82ba33f26d43b13d840c820983d0ec6cb37ff2fa`, fee17base units.
- Offline/watch-only pure-group PSBT transaction
  `da51bfd6f78a2ca699b5a01bb5480822b6ca4783fa5975776432126524359acc`, fee6base units.

Final online/watch balances are11483/3494base units. Authenticated restoration
independently reconciles all group/Standard PQ issuance, full history and original
submission journal to the exact11483balance. Original bytes and journals persist;
no automatic resubmission occurred. Both owned Core fixtures are stopped and all
three never-spend inputs retain their original values.

The measured mixed container is16214bytes,303stripped bytes,17123weight,
15verification cost and16214fee-accounting bytes. The same-container Standard PQ
counterfactual is21377bytes:5163bytes and five quoted fee units saved. Separate
single-anchor tests demonstrate33extra witness bytes. No universal savings claim
is made.

The isolated copied-module consumer signs/verifies grouped offline repeated
outputs, retains originals, validates records and restores held authenticated
custody with application `PATH=/nonexistent`. Its CGO-disabled build uses public
formats and fails closed for unavailable native custody. The regtest-only
MercaWeave example compiles/runs without signing, spending or RPC. See the
[Go guide](../../go/MERCAWEAVE.md) for actual interfaces, constructors, zero values,
resource ownership, cancellation and deployment limits.

## Dependencies and inherited restrictions

No external Go module, runtime subprocess, new native engine, additional database
or platform is adopted. The existing Go1.27.5/Linuxamd64/GCC11.4/SQLite3.37.2
development baseline and qualified native ABI65536/capabilities1023/48exports/
11artifacts remain explicit. Source/provenance/licenses/security review records
remain in the module/dependency inventory. Frozen110specifications, pinned Core,
accepted Python/TypeScript and historical/native artifacts remain unchanged.

All six inherited matters remain open/restricted: SDK3-BUILD-001;100candidate
versus101normal-wallet coinbase eligibility; repeated-destination Core construction;
SDK4-HISTORY-001 internal Core history costs; SDK9-NATIVE-003 Node24exit allocation;
and SDK9-GROUP-001-PYTHON concurrent export. Go adds the explicitly mitigated local
attestation grammar restriction above without closing or concealing these matters.
Only the stated development platform is qualified; final security/additional
platform/stable release authorization remains future SDK11–12 work.
