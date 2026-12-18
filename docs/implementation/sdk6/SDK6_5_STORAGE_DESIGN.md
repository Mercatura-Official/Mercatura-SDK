# SDK6.5 independent wallet storage acceptance scope

The single owned SQLite wallet file now retains identity, authenticated encrypted
master/imported keys, public keys and addresses, derivation counters, outputs,
transaction history, immutable operation intent, input reservations, signed-byte
evidence, synchronization state, recovery checkpoints and permanent audit records.
This is wallet infrastructure; it is not the exchange/customer/trading ledger.
Native custody remains distinct from public blockchain providers and storage.

Schema1/2/3/4 migrations to5 run in one SQLite transaction after exact old-schema
verification. Unknown schemas fail closed, never reinitialize. Old ownership,
coordinates, ciphertext and issuance UUIDs/sequences remain intact. Schema names
correctly handle UNIQUE indexes. Explicit AUTOINCREMENT primary keys retain issued
cursor identities across VACUUM; rows carrying ownership/financial/audit evidence
cannot be deleted. Migration termination rolls back partial DDL and permits recovery.

All state mutations use BEGIN IMMEDIATE/FULL synchronization with bounded busy
wait. Read transactions use BEGIN and remain available when capacity policy blocks
writes. One file belongs to one immutable wallet and full network configuration.
Use owned0700 directories,0600 files and a local filesystem honoring fsync. No
symlink/hardlink substitution or silent overwrite is accepted. Filesystem/SQLite
errors are controlled9008; integrity conflicts6011. Recovery may require freeing
space before reopening a hot journal; data is never deleted to fit a quota.

## Resource and retention policy

WalletStoragePolicy defaults:8192KiB cache,128-row page,4096 maximum page,
128-item mutation batch,400000 serialized transaction bytes per stored submission,
64MiB minimum free disk, no configured database-byte ceiling. Operators may set
capacity according to infrastructure; apply the same policy to all connections.
SQLite/filesystem limits still apply. A connection's page budget is not an external
filesystem quota. Page and mutation limits are independent per-operation budgets,
not lifetime row ceilings. Requests above configured budgets fail explicitly.

Signed evidence has an absolute bounded8MiB storage/transport envelope; the default
400000-byte application budget does not replace Core weight, fee size, standardness
or verification-cost checks. Reading retained evidence remains possible if a later
operator lowers construction limits. The synthetic101012-byte storage test is not
another live transaction confirmation: preserve SDK4's separate44a2deb confirmed
101012-byte transaction evidence unchanged.

Indexed cursor pages cover outputs, operations, history and audit; direct lookups
use unique outpoints, operation IDs and scripts. State/height indexes support later
bounded selection/reorganization processing. Binary copies and JSON payloads have
per-record bounds; JSON traversal and encoding budgets prevent oversized temporary
allocations. Checkpoints use compare/update revisions and bounded canonical JSON;
complete=True alone grants no synchronization, recovery or spendability authority.

Operation intent is immutable and fingerprinted against wallet/network/kind and
exact canonical integer-only data. A reused ID with different intent is rejected.
Claims are allocated once, without expiration/reacquisition; later writes are bound
to the claim. Active input uniqueness is enforced in SQLite across connections.
Reservation history persists after explicit cancellation of an unsigned operation.
Signed/external-signing/submitting/ambiguous operations are not cancelled through
that path. No timeout or missing completion record establishes nonexecution.

Signed bytes, identity and hash are persisted atomically before a controller can
submit them. This storage primitive does not certify that supplied bytes are a
valid signed transaction: SDK6.10/12/14 must verify them and enforce explicit financial
authorization. Those controller gates are still open. No API here signs or broadcasts.
Output updates invalidate READY state; incomplete accounting cannot release funds.
Candidate consensus maturity100 remains distinct from default wallet selection101.

## Evidence and remaining gates

Qualification uses small synthetic databases: migrations including actual process
termination, restart, VACUUM, indexed plans, checkpoint/version races, concurrent
claims/reservations, retained evidence, exact amounts, locking contention and actual
SQLITE_FULL rollback. This establishes storage invariants, not live chain correctness
or demonstrated million-record independent-wallet capacity. Existing unchanged SDK4
capacity evidence is retained, not relabeled as SDK6 wallet benchmarking.

No archival subsystem or additional backend is implemented. Permanently retained
records must remain available for ownership, duplicate prevention, reconciliation
and auditing. Operators must provision disk and maintain backups. Financial readiness
requires later provider/discovery/selection/signing/submission qualification. Full
backup/restoration/rescan is SDK6.15. No unrestricted production/public distribution
or independent security certification is granted. Inherited maintenance/build/Core
restrictions remain, with Core source/binaries unchanged.
