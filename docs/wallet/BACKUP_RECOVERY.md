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

For recovery operators, preserving group identities, issued-address history, nonce/derivation metadata and required authenticated recovery records is as important as preserving the master seed. A seed-only record must never be presented as full MercaWeave recovery. This SDK6 framework restores Standard PQ custody and recognizes supported MercaWeave payment destinations; independent grouped spending, group-aware UTXO management, grouped PSBTs and group backup/restoration are SDK7 work. Retain existing Core-backed MercaWeave recovery material separately and do not bypass its recovery-readiness controls to obtain fee savings. See [comprehensive MercaWeave guidance](../native/MERCAWEAVE.md), the [MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md) and [recovery specification](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md).

Restricted builds and the inherited Core100/101 maturity, repeated-destination RPC and internal history scalability limitations remain in force. Qualification is not an independent cryptographic audit or unrestricted production release approval.
