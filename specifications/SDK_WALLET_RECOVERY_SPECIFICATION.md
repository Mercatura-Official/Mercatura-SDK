# Mercatura SDK Wallet Storage, Backup and Recovery

Specification version: 1.0
Development phase: SDK2.12
Status: Approved architecture; implementation qualification pending.
Core reference: CORE_REFERENCE_COMMIT

## 1. Scope

Define independent SDK wallet storage, backup, restoration,
authentication, issuance persistence and recovery readiness.

Support Standard PQ and MercaWeave without modifying
Mercatura Core consensus or existing wallet formats.

## 2. Wallet architecture

Provide a shared wallet storage contract across Python,
TypeScript and Go.

Supported wallet modes:

- PRIVATE
- WATCH_ONLY
- OFFLINE_SIGNER
- RPC_BACKED

RPC-backed wallets delegate private storage to Core.
Independent wallets use the shared native cryptographic library.

Offline signing does not require blockchain connectivity.

## 3. Storage engine

SQLite is the default independent wallet storage engine.

The storage interface SHALL remain replaceable.

Require transactional updates, durable commits, explicit
schema versions and coordinated concurrent access.

Database configuration and filesystem durability SHALL
be qualified on supported operating systems.

Do not assume that SQLite alone guarantees durability
under every filesystem or hardware failure.

## 4. Wallet identity

Persist:

- Wallet identifier
- Canonical network genesis hash
- Storage schema version
- Wallet mode
- Supported authorization schemes
- Derivation versions
- Recovery and authentication state

Reject wrong-network access.

Never infer network identity from an address prefix alone.

## 5. Private material

The authoritative deterministic recovery secret is the
32-byte wallet master seed.

Preserve Core-compatible Standard PQ and MercaWeave
derivation domains and network binding.

Store separately imported private child seeds when needed.

Derive expanded ML-DSA secret keys on demand.

Do not persist unnecessary plaintext expanded secret keys.

Watch-only wallets SHALL NOT contain private signing material.

## 6. Independent wallet encryption

Use Argon2id for password-based key derivation.

Use XChaCha20-Poly1305 authenticated encryption.

Cryptographic dimensions:

- KDF salt: 32 bytes
- Encryption key: 32 bytes
- AEAD nonce: 24 bytes
- Authentication tag: 16 bytes

Use established cryptographic implementations.

Generate salts and encryption nonces using secure randomness.

Never intentionally reuse an encryption nonce with the same key.

Authenticate wallet identity, network, format version and
record identity through canonical associated data.

Reject unsupported encryption versions and invalid authentication.

Do not expose unauthenticated plaintext.

Exact associated-data serialization, encryption envelopes,
dependency versions and Argon2id resource parameters SHALL
be approved and qualified before production implementation.

Bound untrusted KDF parameters before expensive processing.

This encryption architecture does not replace or modify
Mercatura Core wallet encryption.

## 7. Wallet locking

Support explicit lock and unlock operations.

Support configurable automatic locking.

A locked wallet SHALL NOT perform private signing or
private derivation operations.

Release accessible plaintext signing material when locking.

Cleanse native secret buffers where practical.

Authenticated public monitoring may continue while locked.

Do not claim guaranteed erasure of managed-language copies.

## 8. Atomic wallet updates

Use durable database transactions for:

- Address issuance
- Key imports
- Ownership metadata
- Issuance checkpoints
- Transaction journal changes
- Recovery state transitions

Publish newly issued addresses only after durable persistence.

An interrupted operation SHALL NOT authorize index reuse.

Ambiguous persistence outcomes require reconciliation.

## 9. Standard PQ issuance

Persist account, branch, index, public-key commitment
and issuance state.

Accounts and derivation indexes use uint32 values.

Receive branch is 0.
Change branch is 1.

The next-index exhaustion sentinel is 4294967296.

The sentinel SHALL NOT be passed into key derivation.

Never wrap or silently reset an exhausted index.

## 10. MercaWeave issuance

Persist account, purpose, group, address index,
public key, nonce and authenticated ownership records.

Purpose values:

- 0: receive
- 1: change
- 2: mining

Preserve 64 deterministic address positions per wallet group.

Allocation follows:

    group = sequence // 64
    address_index = sequence % 64

Preserve the applicable Core-compatible record limits.

Wallet group size is distinct from consensus group size.

## 11. Backup categories

Support:

- FULL_ENCRYPTED_WALLET
- MASTER_SEED
- PRIVATE_CHILD_KEY
- MERCAWEAVE_RECORDS
- WATCH_ONLY

A backup SHALL explicitly identify its category.

Do not represent a partial backup as complete wallet recovery.

## 12. Full encrypted wallet backup

Use a transactionally consistent database snapshot.

Include private recovery material, imported keys, issuance
records, authentication metadata and necessary journal state.

Do not copy an active SQLite database without accounting
for its journal or write-ahead log.

Authenticate the backup before restoration.

The backup SHALL preserve encrypted private material.

Exact backup container serialization remains subject to
implementation-stage approval and interoperability testing.

## 13. Core portable seed format

Preserve the existing .pqseed format.

Magic: MCAPQSED
Total size: 144 bytes
Authenticated payload: 96 bytes
Authentication value: 48 bytes

Field offsets:

    magic:              0
    version:            8
    genesis:           12
    scheme:            44
    derivation:        48
    account:           52
    external range:    56
    internal range:    60
    master seed:       64
    authentication:    96

Preserve exact Core field semantics and serialization.

The format contains plaintext private recovery material.

## 14. Core portable private-key format

Preserve the existing .pqkey format.

Magic: MCAPQKEY
Total size: 160 bytes
Authenticated payload: 112 bytes
Authentication value: 48 bytes

Field offsets:

    magic:              0
    version:            8
    genesis:           12
    scheme:            44
    commitment:        48
    child seed:        80
    authentication:   112

The format contains plaintext private recovery material.

Verify the derived public-key commitment during import.

## 15. Portable private format authentication

Preserve Core HMAC-SHA3-384 authentication.

Domain identifiers:

    Mercatura/PQPortable/Seed/v1
    Mercatura/PQPortable/PrivateKey/v1

Reuse the pinned Core authentication implementation.

An authentication value derived from a secret embedded in
the same file establishes internal consistency, not
independent proof of origin.

Exact byte-level interoperability requires permanent
Core-compatible implementation vectors.

## 16. Core portable group records

Preserve the existing .pqgroup format.

Magic: MCAPQGRP

Reference limits:

- Minimum size: 2098 bytes
- Maximum size: 8179815 bytes
- Record size: 1997 bytes
- Record count: 1 through 4096

Preserve canonical CompactSize record-count encoding.

Decoding does not establish authenticated ownership.

Group records contain privacy-sensitive public metadata.

## 17. Secure file handling

Use exclusive file creation and atomic publication.

Never silently overwrite an existing backup.

Reject symbolic links, unsafe path traversal and
unsupported filesystem objects.

For POSIX private exports, preserve the protected
directory and file permission requirements.

Reference permissions:

- Directory: 0700
- File: 0600

Use platform-appropriate Windows ACL and reparse-point
protection.

Qualify macOS extended ACL handling.

Verify file ownership, link counts and safe path resolution.

Exact filesystem operations SHALL follow the audited Core
implementation where transferable.

## 18. Full wallet restoration

Restore into a new or explicitly designated destination.

Validate format, version, network, integrity and internal
consistency before publishing the restored wallet.

Never automatically overwrite an existing wallet.

An unsuccessful restore SHALL NOT publish a usable
partially restored wallet.

Restored accounting state must be revalidated.

## 19. Master seed recovery

Recover deterministic Standard PQ and MercaWeave keys
using their applicable derivation specifications.

Require correct network and derivation metadata.

Do not treat master seed recovery as complete issuance
or historical ownership recovery.

Imported keys require separate recovery information.

## 20. Imported private-key recovery

Validate format, network, authentication and derived
public-key commitment before import.

Identical imports may be treated idempotently.

Reject conflicting imports.

Never replace an existing private key silently.

Persist successful imports before reporting completion.

## 21. MercaWeave recovery

Verify structural record validity, deterministic derivation
and applicable authentication.

Reject conflicting records, invalid authentication,
wrong-network data and unsupported versions.

Preserve sequential allocation per account and purpose.

Do not accept a shorter record history as authoritative
replacement for a known longer history.

Reconcile issued addresses before allowing new issuance.

## 22. Monitoring authentication

Preserve the Core monitoring context:

    Mercatura/PQGroupMonitoring/v1

Verify monitoring certificates against independently
trusted native PQ signer commitments.

A signer supplied only by the certificate is insufficient.

Authentication does not prove record freshness,
complete history or current accounting.

## 23. Rollback protection

An older valid backup may contain authentic but incomplete
issuance and transaction records.

Maintain independent issuance checkpoints.

Require reconciliation when restored state is older than
known external checkpoints.

Do not claim that encryption, MACs or signatures alone
prevent rollback.

Without an independent freshness reference, rollback
detection may be impossible.

## 24. Blockchain rescan

Support explicit recovery scan starting points.

Provide progress, cancellation and resumable checkpoints.

Bind scan checkpoints to the network and block identity.

Handle reorganizations and invalidated scan checkpoints.

Unavailable historical blocks SHALL NOT be represented
as complete accounting.

Offline recovery can establish key ownership without
establishing current blockchain state.

## 25. Recovery states

Supported states:

- UNINITIALIZED
- VALIDATING_BACKUP
- RESTORING
- AUTHENTICATING
- SCANNING
- RECONCILIATION_REQUIRED
- COMPLETE
- FAILED
- CANCELLED

Recovery may return to scanning or reconciliation.

COMPLETE does not permanently establish financial readiness.

## 26. Financial readiness

Spending requires applicable:

- Network verification
- Ownership authentication
- Recovery completion
- Issuance reconciliation
- Accounting completeness
- Blockchain synchronization
- Private signing capability
- Explicit authorization

New address issuance requires applicable recovery,
authentication and issuance reconciliation.

Unknown readiness conditions fail closed.

Read-only diagnostics remain available.

## 27. Backup freshness

Track successful backup checkpoints and subsequent
wallet mutations.

Distinguish CURRENT, STALE and UNKNOWN backup status.

Do not automatically transmit private recovery material
to external services.

Backup freshness is independent of backup authentication.

## 28. Schema migration

Use versioned, transactional database migrations.

Require a recoverable backup before destructive migrations.

Reject unsupported future versions.

Do not silently downgrade wallet formats.

Failed migration SHALL preserve recoverable prior state.

## 29. Concurrency

Coordinate wallet access across threads and processes.

Use durable uniqueness constraints and transactional
allocation to prevent duplicate address issuance.

Do not rely solely on an in-process mutex.

Define explicit behavior for busy databases and
ambiguous transaction outcomes.

## 30. Crash recovery

Test interrupted writes, process termination, disk-full
conditions and database corruption.

Recover committed state and reconcile ambiguous operations.

Do not silently discard issuance or transaction journals.

Never automatically reuse uncertain address positions.

## 31. Secret handling

Never expose passwords, master seeds, private child seeds
or expanded secret keys in ordinary logs or telemetry.

Use explicit secret lifetimes and native secure randomness.

Avoid unnecessary plaintext copies.

Do not claim guaranteed memory erasure.

## 32. Shared metadata schemas

The SDK wallet-storage and wallet-recovery schemas
describe public metadata and operational state.

They are not private wallet serialization formats.

Schema validation does not establish cryptographic
authenticity, database integrity or financial readiness.

## 33. Permanent validation

Retain permanent tests for:

- Portable format sizes and offsets
- Canonical record-count boundaries
- Wrong-network rejection
- Invalid authentication
- Duplicate and conflicting imports
- Interrupted issuance
- Stale backup reconciliation
- Watch-only secret exclusion
- Recovery readiness
- Database transaction rollback
- Filesystem safety
- Encryption and password failures

Reference checks SHALL remain distinguishable from
production implementation tests.

## 34. Qualification boundaries

SDK2.12 establishes architecture and reference models.

Actual encryption, Argon2id parameter selection, database
durability, full schema validation, portable-format
interoperability and cross-platform filesystem security
require implementation-stage qualification.

Passing reference checks does not establish production
wallet security or complete recoverability.

## 35. Compatibility

Apply the mandatory joint Core and SDK release audit.

Preserve pinned Core portable formats.

Review changes to derivation, wallet storage, encryption,
backup formats and recovery behavior before release.

Do not automatically upgrade cryptographic dependencies.
