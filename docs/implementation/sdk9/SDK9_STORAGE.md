# TypeScript durable financial storage

SDK9.8 reuses the accepted SDK6/SDK7 wallet schema16, SDK4–SDK8 exchange schema22,
submission journal schema3 and recorded dedicated event-store schema. The exported
catalogue contains483 deduplicated accepted SQL statements:123 wallet objects,
345 exchange objects,8 journal objects and13 event-store objects. Provenance
records exact accepted Python source hashes. The generator is maintainer tooling;
applications and migrations do not require Python.

`WalletDatabase` provides immutable public wallet identity, permanent key
coordinates, encrypted vault/import records, custody generation checks, address
ownership and indexed pages. `WalletIdentity` preserves the exact network,
activation heights and explicitly configured signet challenge. A public identity
is neither a key backup nor a synchronization or spending proof. A watch-only
identity has no private root commitment. Custody ciphertext is not exported as a
private native wallet handle. Full independent wallet sessions, signing, chain
reconciliation and recovery remain SDK9.9/SDK9.10 gates.

`SQLiteExchangeStore` provides immutable instance/node/wallet bindings, permanent
local operation identities, one-time claims, original operation history, capacity
counters, event integrity barriers and bounded keyset pages. Configuration and
observation claims execute no financial operation. Full deposit, settlement,
withdrawal, treasury, merchant and event-service facades remain SDK9.11–SDK9.13
gates. `ExchangeOperationClaim` is the concrete exchange claim; the separate
representation contract `OperationClaim` remains a type-only public export.

The provider is the SQLite3.54.1 bundled with pinned Node22.24.0/24.24.0. Node22
reports this API as experimental. There is no extra npm runtime database package
or alternate database backend. Databases open explicitly; imports perform no
financial, network, wallet, database-opening or native-library-loading operation.
Use trusted owned private local directories and regular private files. Symlinks,
hard links and incompatible schema identities fail closed. Wallet paths must be
absolute. Fresh wallet creation is exclusive; existing identity is not reassigned.
Keep language-specific live files separate. Offline historical-format qualification
does not approve concurrent live Python/TypeScript database interchange.

SQLite foreign keys, trusted_schema=OFF, disabled extension loading, DELETE
journaling and FULL synchronization preserve the accepted architecture. Bind exact
integers as `bigint`; individual amounts and historical decimal-string aggregates
remain distinct. One MCA equals100 base units. Resource and filesystem failures
never imply financial readiness or authorize replacement transactions. Existing
wallet records remain readable when the free-space policy blocks further writes.
Wallet validation/resource errors preserve4001/9008; uniqueness and generation
conflicts retain the established wallet error identities. Core wallet bindings use
the accepted portable `[A-Za-z0-9_-]{1,128}` identifier contract.

`StoragePolicy` and `WalletStoragePolicy` expose operational page, cache, batch,
free-space, database-size and migration budgets. There is no default lifetime
history or operation quota. Optional record quotas are operator capacity policy,
not financial authorization. Per-operation page limits never silently truncate a
legacy materializing query: overflow fails explicitly, and keyset pages provide
continuation. Returned row collections have a32MiB budget plus one current row;
large data queries must also enforce field bounds. The provider retains at most128
prepared query templates with LRU eviction, rather than refusing all future new
queries after reaching a template count. SQLite physical limits and filesystem
capacity remain applicable. A configured65,536-row materialization budget retains
one additional bounded overflow sentinel; the byte budget still applies. These limits do not claim a universal process-heap cap.

Legacy schema upgrades run only during the unopened constructor in an owned Node
process. The same provider executes the accepted DDL and data transitions in one
BEGIN IMMEDIATE transaction. Input is bounded to4MiB, stdout to4KiB and stderr to
8KiB. A configured deadline or cancellation terminates that owned process; SQLite
then provides transactional recovery on the next verified open. The application
does not materialize historical tables to rebuild them. Normal SDK queries remain
in the original SQLite provider and use indexed bounded work. A cancellation can
race COMMIT and is reported ambiguous; it is never proof of rollback. Durability
also depends on an operating system and local filesystem honoring synchronization.
No hard real-time or compromised-host guarantee is made.

Qualification covers every prior wallet version1–15 and exchange version1–21,
permanent addresses and high-water marks, exact wide integers, original signed
bytes and active reservations, pending claims, encrypted records and cursor
integrity. Actual process termination, a real migration SQL failure, lock
contention, deadline termination, cancellation and restart are independently
executed. Concurrent processes produce unique key coordinates and exactly one
local claim owner. Populated legacy consumer prefixes retain pending replay;
gaps reject the upgrade without erasing receipts. This does not establish
exactly-once distributed delivery or authorize financial execution.

The failed first qualification attempts remain preserved. Accepted Python confirms
that a version5 upgrade resets synchronization to UNSYNCED, increments its revision
and creates a bootstrap checkpoint while retaining original pending intent and
signed evidence. The storage test oracle now checks those expected transitions.
A process-interruption hook was corrected to match the actual combined SQL call;
the replacement test verifies actual SIGKILL and rollback. No fixture, Core or
accepted Python correction was assumed or made.

The inherited SDK3-BUILD-001 packaging restriction,100-confirmation candidate
versus101-confirmation normal wallet maturity distinction, repeated-destination
ordered construction and SDK4-HISTORY-001 Core internal history cost remain open
maintenance matters. Linux qualification does not establish another platform or
unrestricted production readiness. SDK9-NATIVE-003 retains the documented LOW
Node24 LeakSanitizer runtime restriction from SDK9.7.

MercaWeave records retain group identity, distribution, retirement and authenticated
provenance in the existing wallet schema. Later group APIs must preserve those
records and recovery holds. Grouped authorization is appropriate only for eligible
shared custody; never cross unauthorized wallet or merchant boundaries. Potential
transaction-size, fee, storage and congestion benefits depend on input eligibility
and structure. Preserve backup, issuance and retirement evidence, configure
policies explicitly, and retain Standard PQ as the separate-authorization option.
Storage success alone never grants signing authority or proves ownership.
