# SDK10.8 — Go durable storage

Go now provides concrete wallet and exchange storage over the existing approved
SQLite engine. Applications use `wallet.CreateDatabase`, `wallet.OpenDatabase`
and `exchange.OpenStore` with explicit contexts, owned private local files and
explicit `Close`. Imports open no database, native cryptographic library, network
connection or application service. The module remains `1.0.0-dev`.

## Engine, schema and migration

The provider uses cgo and the existing Ubuntu SQLite 3.37.2-2ubuntu0.10 engine,
with GCC 11.4.0 and qualified Go 1.27.5 on Linux amd64. No external Go module,
second database backend, Python runtime, Node runtime or application subprocess
is introduced. The exact 483 accepted SQL statements are embedded from the
SDK9 catalogue, whose accepted Python provenance hashes are independently
checked. Wallet schema16 has123 objects; exchange schema22 has345. The existing
Go submission journal remains schema4 with its preserved historical objects and
immutable completed-result extension. Dedicated shared-event orchestration is a
later SDK10.13 gate; the accepted event SQL is retained in the catalogue.

Historical migrations validate the actual version, application identifier and
exact old objects before mutating anything. Changes execute atomically under
BEGIN IMMEDIATE. Wallet address migration preserves sequence identities and
AUTOINCREMENT high-water marks. Legacy synchronization reset/bootstrap and
cursor-integrity transitions match accepted behavior. Exchange migrations retain
claims, financial rows, encrypted/authorization evidence, table counters,
consumer offsets and pending replay. Legacy totals and consumer conversions use
indexed128-row keyset pages. SQL copying/counting stays in the engine under the
native progress-handler deadline; Go does not materialize whole histories.

Current schemas require exact objects and complete nonnegative counter identities.
Missing indexes, triggers or tables are rejected. Current-version opens do not
run historical repair or rewrite version headers. Unknown future versions and
foreign application identities fail closed. Foreign keys, trusted_schema=OFF,
disabled extension loading, defensive mode, DELETE journaling and FULL
synchronization preserve the existing architecture.

## Wallet and exchange interfaces

`wallet.Identity` preserves explicit network/activation configuration and the
configured signet challenge in canonical public JSON. It is immutable and is not
a private-key backup, possession proof, synchronization proof or readiness proof.
Wallet creation is exclusive; opening an existing file never reassigns identity.
Public key coordinates, issuance operation IDs and receiving-address ownership
are permanent. Keyset pages return copied records with checked integer values.
The encrypted vault/import interfaces retain original ciphertext and enforce
durable custody generations, including stale password-change/import rejection
between competing handles. They expose no native private handle.

`exchange.Store` binds immutable instance, network, node and wallet roles. Its
configuration/observation operation API is explicitly local: it cannot execute
arbitrary financial RPC. One-time claims, owner fencing, permanent histories,
reconciliation suspension, capacity counters and bounded indexed views survive
reopen. An event integrity failure blocks work and persists a hold during an
attempted mutation. Recording backup evidence alone cannot enable spending.

The interface map distinguishes qualified foundation methods from later wallet,
exchange and merchant controllers. Full native wallet sessions/signing, fresh
financial UTXO/reservation orchestration, grouped authorization, customer credits,
withdrawals, merchant payments and shared event delivery remain their mandatory
SDK10.9–10.13 gates. A schema or interface declaration is not counted as their
implementation. Existing signed bytes and financial state are independently
checked for preservation during all historical upgrades.

MercaWeave group, distribution, retirement and permanent ownership objects remain
in the accepted wallet schema. Eligible shared authorization can reduce size,
fees and congestion for qualified transaction structures. Shared custody requires
group recovery, distribution and retirement evidence and appropriate configurable
policies. Standard PQ remains the separate-authorization alternative. Storage
success grants neither group authority nor financial readiness, and no universal
savings claim is made. The inherited Python concurrent export restriction remains;
Go group-controller canonical export is a separate SDK10.10 gate.

## Resource ownership and failures

Policies bound pages, materialization, mutation batches, cache, queueing, SQL
values, returned bytes, expensive operations and deadlines. Default financial
history/operation retention has no lifetime row ceiling. Optional record quotas
are operator capacity policy. Routine pages use indexed cursors rather than
OFFSET or complete-history collection. Overflow uses an explicit bounded sentinel
and fails rather than silently truncating a materializing API. The32MiB returned
row budget is not a universal process-heap guarantee.

Only owned private directories and regular0600 single-link files are accepted;
file identity is checked after native open. Exclusive/existing modes prevent
accidental creation or replacement. Explicit zero free-space/busy policies remain
distinguishable from defaults. Existing valid evidence remains readable under
write-space pressure; mutations fail with the appropriate wallet/exchange resource
identifier. SQLite FULL/IOERR can still occur after a successful advisory check.

Copies share Close ownership; Close drains accepted operations and revokes later
use. Native cancellation callbacks retain their C request and connection until
callback completion. C retains no Go-managed pointer. Structured SDK errors retain
numeric identity, cancellation and execution outcome while excluding SQL, bound
values and private contents from diagnostics.

Cancellation is not proof of rollback. `sqlite.TransactionResult` records positive
commit or explicit rollback evidence; both false means that return value does not
prove either. SQLite can [automatically roll back an interrupted write](https://www.sqlite.org/c3ref/interrupt.html)
before an explicit rollback is attempted. The native interruption test observes
SQLITE_INTERRUPT during a5001-address copy, then independently verifies original
schema, version and every retained row before a successful restart. A near-complete
operation may finish before interruption; completed state must be reconciled.
No financial operation is automatically recreated or replayed.

## Qualification and restrictions

Independent Go qualification covers all36 populated prior wallet/exchange
versions, exact original fields and signed evidence, reservations, claims,
high-water marks, restart, populated event prefixes and deliberate gaps. Real
SIGKILL after wallet/exchange DDL recovers original schemas and resumes. Actual
SQLite statement failures roll back. Native lock deadlines, in-flight copying,
concurrent initialization, competing coordinate/claim owners, stale-worker
rejection, resource pressure and durable holds have separate cases.

Go source, race, strict cgo pointer checks, vet, structural parser fuzzing and
Address/UndefinedBehavior/LeakSanitizer contexts are recorded separately. Leak
detection remains enabled. These instrument the new Go/cgo paths; the unchanged
SQLite shared engine is not claimed to have been rebuilt with instrumentation.
Deliberately killed child processes qualify crash recovery, not graceful teardown.

Python supplies17 public identity, five network-scope and10 canonical JSON
vectors. Go independently constructs exact bytes, and accepted Python and
TypeScript each verify the32 actual Go exports. Isolated copied-module consumers
compile without external Go dependencies and run with `PATH=/nonexistent`.
CGO-disabled builds retain public formats and return structured dependency errors
for unavailable storage; ordinary RPC remains independently usable.

Failed compile/harness and negative-test attempts remain preserved. Two MEDIUM
findings are corrected before acceptance: SDK10-STORAGE-001 single-link file
identity enforcement, and SDK10-STORAGE-002 rejection of missing current objects.
No unresolved HIGH/CRITICAL finding is accepted. All six inherited maintenance
matters remain in `SDK10_FINDINGS_REGISTER.json`.

No accepted Python/TypeScript, Core source/binary, native artifact, historical
snapshot or frozen specification is changed. No production wallet, mainnet funds,
retained offline input or live financial fixture is used. Mature regtest fixtures
remain stopped. Offline migration/portable-format checks do not establish direct
simultaneous live database interchange between languages. Additional platforms,
stable release and final security milestones remain outside this qualification.
