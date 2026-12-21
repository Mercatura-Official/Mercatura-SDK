# Independent wallet backup and recovery

Development SDK1.0.0-dev, native ABI1.0, pinned Core1.0.4; qualified Linux x86-64. Independent keys and backup authentication do not require Core custody or signing. Online accounting recovery uses a verified public blockchain provider. A valid backup authenticates contents; it does not establish freshness, complete ownership history or current spendability.

## Encrypted full and watch-only snapshots

`create_backup(source: EncryptedWallet | WalletDatabase, destination: str | Path, password: bytes | bytearray, *, native: NativeLibrary | None = None, journal: SubmissionJournal | None = None, authorize: bool = False, policy: BackupPolicy | None = None) -> BackupReceipt`

Private/offline wallets must be explicitly unlocked. A watch-only database uses an explicitly supplied native library to authenticate its backup and never receives signing authority. Stop financial workers before taking an application-wide checkpoint. SQLite's backup API captures a consistent database; the separate submission journal is a distinct durability boundary, with no distributed atomicity claim. In-flight/unknown operations remain held on restoration. Supply the actual shared submission journal whenever the wallet has submission intents. Matching operation, scope and raw hashes are checked; a different journal cannot stand in for required evidence. A legitimately interrupted intent before journal preparation retains its missing-record state and reconciliation hold.

Full snapshots retain encrypted master/imported material, derivation counters, public addresses, UTXOs, history, operation IDs, input reservations, signing claims, exact signed bytes, submission intents, recovery state and the supplied journal. A seed record alone does not contain this information. Watch-only snapshots contain public state and financial evidence, with no private vault.

The MCA6BKP1 container authenticates a canonical bounded header, wallet/network/snapshot identity, file sizes/hashes and ordered chunks. Existing Argon2id1.3 profile1 uses salt32, memory65536KiB, passes3 and lanes4(one worker); XChaCha20-Poly1305 uses key32, nonce24 and tag16. Native chunks use fresh OS nonces and authenticate before returning plaintext. Temporary snapshots already contain encrypted private material. There is no password/encryption downgrade or dependency download.

Defaults are64KiB chunks,128 SQLite pages per copy step,1GiB total snapshot budget,120-second deadline and64MiB minimum free storage. Operators may configure these per-operation budgets using `BackupPolicy`; they are not lifetime record ceilings. Chunk size is bounded at1MiB, and historical tables are not loaded into memory. Larger databases require adequate explicit byte/time/disk provisioning; unlimited capacity is not claimed. No archival backend is implemented.

`restore_backup(source: str | Path, destination_directory: str | Path, password: bytes | bytearray, network: NetworkParameters, *, native: NativeLibrary, authorize: bool = False, policy: BackupPolicy | None = None) -> Path`

Restoration authenticates the entire container before parsing SQLite, verifies identity/schema and imported-key ciphertext/commitments, and rewraps the private vault under the backup password. The restored wallet opens locked. Both wallet.sqlite and any journal.sqlite publish together in a new directory after validation. Existing destinations are never overwritten. Files/directories require owner-only0600/0700 permissions, safe link handling and a reliable local filesystem. Failed authentication, disk errors and interrupted operations leave no usable partial destination. A backup that published successfully before its local receipt failed remains valid and retained; do not overwrite it.

A safe isolated example, requiring an explicitly verified native library path:

```python
import os
from pathlib import Path
from tempfile import TemporaryDirectory
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.backup import create_backup, restore_backup

native = NativeLibrary(os.environ["SDK6_NATIVE_LIBRARY"])
network = network_parameters("regtest")
with TemporaryDirectory() as temporary:
    root = Path(temporary)
    with EncryptedWallet.create(root / "wallet.sqlite", network,
                                b"disposable-example-password", native=native) as wallet:
        wallet.unlock(b"disposable-example-password")
        create_backup(wallet, root / "backup.mcab", b"disposable-backup-password",
                      authorize=True)
    restore_backup(root / "backup.mcab", root / "restored",
                   b"disposable-backup-password", network, native=native, authorize=True)
    # Restoration deliberately remains reconciliation-held.
```

Use production secret handling rather than example passwords. A password change cannot revoke older retained backups. `backup_freshness(database: WalletDatabase) -> str` reports CURRENT for matching local issuance/audit/sync/vault evidence, STALE for changed evidence, and UNKNOWN for absent receipts or unresolved recovery/financial work. CURRENT is not a global freshness certificate.

## Exact Core portable records

`export_seed_record(wallet: EncryptedWallet, destination: str | Path, *, account: int = 0, authorize: bool = False) -> Path` writes the exact Core144-byte .pqseed record, including account and receiving/change highwaters. `export_private_record(wallet: EncryptedWallet, key: PublicKeyRecord, destination: str | Path, *, authorize: bool = False) -> Path` writes the exact160-byte .pqkey for an authenticated imported child key. Derived families use their seed record; expanded private keys are not exported. Both require deliberate authorization and safe private filesystem locations.

These Core formats contain **plaintext private recovery seeds**, authenticated with Core's exact HMAC-SHA3-384 domains and byte layout. They are not password-encrypted files. Do not log, paste or distribute them as ordinary public records. The native layer validates version, network, authentication and the private-key commitment before returning a handle. Its intermediate secret buffers are cleaned. Deliberate file export briefly creates sensitive Python bytes; Python/host memory and independent host compromise are not comprehensively protected.

`restore_portable(source: str | Path, destination_directory: str | Path, password: bytes | bytearray, network: NetworkParameters, *, native: NativeLibrary, format: int, kind: WalletKind = WalletKind.PRIVATE, authorize: bool = False) -> Path` uses format1 for .pqseed or2 for .pqkey. It restores into new encrypted custody. Seed recovery restores the stated account/ranges and deterministic keys, not imported keys or the complete original wallet's operation/history metadata. Private-child recovery restores that one imported key in a new wallet, with a separate administrative master seed. Do not describe that new seed alone as a backup of the imported key.

The Core portable highwater is uint32 and cannot encode exhaustion sentinel2^32. Export fails rather than truncates; use the full encrypted backup in that case. No incompatible mnemonic or independent cryptographic algorithm is introduced.

## Freshness, bounded rescan and readiness

`WalletRecovery(database: WalletDatabase, provider: BlockchainProvider | None = None, *, wallet: EncryptedWallet | None = None, journal: SubmissionJournal | None = None, sync_policy: SyncPolicy | None = None)` separates authentication, custody and public accounting recovery. A provider is required for online completion; only offline-signer/watch roles can omit it. A private wallet is needed for deterministic key replay. Keep the source copy offline: concurrent operation of restored copies with the same identity is unsupported.

Restoration starts RECONCILIATION_REQUIRED. Independently verify the latest issuance checkpoints and external financial ledger before supplying:

- `attest_issuance(ranges: tuple[tuple[int, int, int], ...], *, evidence_sha256: str, authorize: bool = False)`: account, next receiving and next change indexes, in bounded pages. Lower highwaters are rejected. Source authentication alone does not prove that an old range is current.
- `attest_financial_reconciliation(*, evidence_sha256: str, no_missing_operation_evidence: bool = False, authorize: bool = False)`: explicit independently verified financial evidence. Passing an arbitrary hash is not verification. Unknown later operations, missing imported-key recovery or an incomplete external audit must remain held.
- `step() -> RecoveryProgress`: bounded deterministic key/address replay, indexed continuation, qualified rollback/replay of retained historical observations, positive original-transaction checks and public synchronization. Restart resumes durable checkpoints. Reservations and transaction evidence remain permanent.

Supply the restored shared journal when intents exist. Uncertain transactions reconcile the original signed bytes; there is no automatic recreation, replacement, compensating payment or expiry-based fund release. Missing Core data, pruning, unknown detached outputs, inconsistent storage and unresolved operations keep balances unavailable. A completed cursor does not excuse omitted historical processing. `sync_policy` controls public polling/mempool/reorganization budgets separately from database mutation batches.

`authorize_offline_custody(*, evidence_sha256: str, authorize: bool = False)` is restricted to offline-signer/watch roles after independently trusted issuance and financial reconciliation and bounded local record preparation. It enables local custody/issuance and offline PSBT use without a node; phase OFFLINE_CUSTODY_READY explicitly has `complete=False`. It does not establish chain accounting, spendability or financial submission readiness. Online completion still requires public recovery. See [offline PSBT signing](OFFLINE_PSBT.md) and [submission recovery](SUBMISSION_RECOVERY.md).

Errors are structured and sanitized:4001 invalid parameters,6007 readiness/reconciliation hold,6008 invalid/inconsistent backup or cursor,6009 authentication failure,6010 wrong network,6011 duplicate/conflicting state or destination,6014 unavailable private authority,8007 missing authorization,9008 storage/resource budget and9011 journal storage. Do not log secrets or clear holds merely because a process timed out.

## MercaWeave for wallet-recovery integrators

Standard PQ authorizes each spending input individually. MercaWeave groups eligible related inputs under qualified authorization-group rules, reducing signature overhead, potential transaction bytes/fees, block-space use and congestion pressure in suitable group-aware payment, consolidation and batching workloads. Group eligibility must be established; arbitrary post-quantum keys cannot be assumed to combine, and paying a MercaWeave address does not compress current Standard PQ input authorization.

For recovery operators, preserving group identities, issued-address history, nonce/derivation metadata and required authenticated recovery records is as important as preserving the master seed. A seed-only record must never be presented as full MercaWeave recovery. Use the group extension described below for group-containing independent wallets; the Standard-only recovery class deliberately refuses to certify them. Retain existing Core-backed MercaWeave recovery material separately and do not bypass recovery-readiness controls to obtain fee savings. See [comprehensive MercaWeave guidance](../native/MERCAWEAVE.md), the [MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md) and [recovery specification](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md).

## Independent group recovery

`GroupWalletRecovery(groups: GroupManager, provider=None, *, journal=None, sync_policy=None, policy: GroupRecoveryPolicy | None = None)` extends the same bounded recovery engine, database and authenticated snapshots. `GroupRecoveryPolicy(groups_per_step=1)` bounds cryptographic group verification; storage batches bound namespace and historical enumeration. There is no lifetime group ceiling. Groups have at most64 deterministic positions, independently of consensus transaction grouping limits. Snapshot authentication retains custody, group proofs, membership, issuance operation identities, reservations and original signed evidence; it does not prove that a backup is the latest copy.

Quiesce the old custody instance before restoring. Never run both copies of the same wallet identity as active financial wallets. Obtain a current, independently verified issuance and namespace ledger and financial audit. `group_issuance_digest(groups, group, *, format="python-v1") -> str` exports a bounded source digest. The trusted-current-ledger contract includes every group namespace and distribution operation, retired status and all issued positions. Retain that ledger separately and securely.

Before normal recovery, explicitly authorize the following evidence:

- `attest_group(group: WalletGroup, *, expected_digest: str, evidence_sha256: str, authorize=False, format="python-v1") -> None` checks an independently current membership and distribution digest. Specify `typescript-v1` for the original TypeScript boolean retirement grammar. Retain the original declared grammar, digest, and evidence together.
- `attest_namespaces(records: tuple[tuple[int,int,int], ...], *, expected_namespace_count: int, evidence_sha256: str, authorize=False) -> None`: bounded pages of the complete account/purpose/next-group inventory. Missing groups, missing namespaces and rollback cannot be silently accepted. Restore required portable records first.
- The inherited `attest_issuance` and `attest_financial_reconciliation` for Standard addresses, imported material and complete financial evidence remain mandatory.

`step() -> RecoveryProgress` verifies private group derivation/nonces/commitments through opaque native handles, or authenticated watch-only monitoring proofs with an independently trusted signer. Protected durable cursors then verify complete namespace coverage, perform existing historical replay and reconcile original transactions. Restart resumes the last committed group; a process termination does not release holds. New records during pinned verification require reconciliation. Retirement and new issuance remain held during incomplete recovery; labels do not alter custody identity.

Offline/watch roles can use `authorize_offline_custody` only after these checks and the inherited local financial gates. `OFFLINE_CUSTODY_READY` has `complete=False` and does not authorize online submission or claim current balances. Online completion requires complete public accounting and positive original-operation reconciliation. No unknown operation may be recreated, automatically re-signed or released by timeout.

For Core-compatible portable recovery, deliberately export `.pqseed` through the existing explicit plaintext-export control and retain `GroupManager.public_records(authorize=True).encode()` as the exact versioned `.pqgroup` public records. Public records are authenticated metadata, not secret group keys, and have the Core format's4096-record export limit. Restore the seed into a new encrypted destination, then `restore_groups(operation, records, authorize=True)`. A seed-only restoration does not restore imported child keys, group issuance identities or financial evidence. Full encrypted snapshots support complete SDK records beyond a portable file's scope.

Core portable files omit SDK distribution operation/customer associations. If independently known, restore their exact original identities using `restore_distribution(records: tuple[tuple[WalletGroup,str,int], ...], *, evidence_sha256: str, authorize=False)` **before** group attestation. Never invent replacement associations or describe an incomplete history as complete. If the original ledger or required financial evidence is unavailable, keep recovery held. Watch-only restoration additionally requires a pinned monitoring signer; the certificate cannot establish trust in itself. Keep offline custody separate from public monitoring metadata. Compromised shared group authorization material can affect all associated funds, so recovery convenience must not override custody separation.

If the independently current ledger shows retirement after the backup, use `restore_retirement(operation: str, group: WalletGroup, *, evidence_sha256: str, authorize=False) -> None` with the original known retirement operation before attestation. It only moves toward retired status, retains custody and historical addresses, and does not release recovery or issuance holds. An exact existing operation is idempotent; conflicting reuse and new retirement changes after attestation are rejected. Ordinary retirement remains held during incomplete recovery. Do not invent an operation to make a stale digest pass.

Restricted builds and the inherited Core100/101 maturity, repeated-destination RPC and internal history scalability limitations remain in force. Qualification is not an independent cryptographic audit or unrestricted production release approval.
