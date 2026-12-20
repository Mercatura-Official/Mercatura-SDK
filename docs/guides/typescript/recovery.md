# Watch-only, offline custody, backup and recovery

A watch-only application owns public identity and address evidence without private
custody. Create a `WalletIdentity` using `WalletKind.WATCH_ONLY`, open its
`WalletDatabase` and explicitly register trusted addresses with
`AddressManager.watch(..., {authorize: true})`. Monitoring uses the existing public
provider and `WalletSynchronizer`. Do not attach an `EncryptedWallet` or import
private seeds merely to monitor funds. Availability remains closed until complete
authoritative discovery finishes.

Merchant and processor grants separate reads, address issuance, financial mutation
and signing. SDK8-ACCESS-001 remains enforced: watch-only/noncustodial read paths
reject attached private financial services and never return a private wallet
handle. A watch-only label on an object is insufficient; the actual native database
must have no private vault, or the Core wallet must have private keys disabled.
See [merchant integration](merchant.md) for scoped capabilities and role checks.

## Offline transaction handoffs

`preparePSBT` needs the exact unsigned transaction and complete original previous
transactions. `WalletPSBT.approve` binds ordered recipients, owned change indexes
and exact fee limits to a permanent claim. `export` records the handoff before an
offline signer can act. A separately configured private wallet explicitly signs;
`accept` merges the original evidence and verifies supplied native signatures.
`StandardPSBT` rejects duplicate/conflicting fields and retains supported unknown
fields. PSBT handling itself is not broadcast authority or current spendability.

`prepareGroupPSBT`/`GroupPSBT` preserve Core's qualified MercaWeave proprietary
fields, public membership evidence and mixed Standard PQ public keys.
`GroupWalletPSBT` additionally fixes candidate height. Exported, started or signed
requests retain their reservations; only unsigned, unexported requests have the
explicit cancellation path. Keep the exact original PSBT, claim and eventual
signed bytes across every handoff. Scheduling a cold-wallet replenishment does not
authorize its signing. `OfflineCoreSigner` requires independently established
offline conditions; the SDK does not prove physical isolation from a declaration.

## Backups and restoration

`createBackup(walletOrDatabase, destination, password, options)` writes the qualified
authenticated MCA6BKP1 container without overwrite. Supply the permanent
`SubmissionJournal` whenever indispensable submission evidence exists. The owned
SQLite snapshot process is bounded by `BackupPolicy`; authenticated chunks use
the existing native wallet key. A published valid backup remains intact even if
writing its later receipt fails. Store sensitive backups privately and retain their
receipts and digests in durable project storage.

`restoreBackup` verifies authentication, file hashes, identity, original private root
and imported children before publishing a new private directory. It opens locked
and recovery-held. `backupFreshness` returns `UNKNOWN`, `CURRENT` or `STALE`.
Successful password authentication proves neither latest issuance nor completeness
of financial history. Never replace an existing wallet directory with a stale snapshot.

Native `exportSeedRecord`/`exportPrivateRecord` and `restorePortable` support their
qualified portable formats under explicit export/restore consent. Those records are
sensitive private material. Supported portable interoperability does not imply
direct concurrent/live database interchange or completeness of application order
and customer mappings. Imported portable custody establishes a recovery hold.

## Readiness after restart

Reopen the same databases and original operations after interruption. Preserve
signed bytes, claims, reservations, submission journal, issuance mappings, consumer
checkpoints and reversal evidence. `WalletRecovery.attestIssuance` requires an
independently trusted complete inventory of account/branch highwaters.
`attestFinancialReconciliation` requires independently trusted complete financial
evidence and the explicit no-missing-operation assertion. An arbitrary digest or
an absent mempool record is not proof of completeness.

Continue bounded `WalletRecovery.step` calls through reconstruction, historical
replay and reconciliation. Missing evidence keeps spending closed. Offline custody
readiness is separately authorized and does not claim chain completeness. Store
indispensable fixtures, logs and continuation checkpoints under a persistent private
project directory; never keep their sole copy in a disposable system temporary folder.

MercaWeave recovery also requires independently current group namespace inventories
and digests, exact distribution identities and monotonic retirement evidence.
`GroupWalletRecovery` restores those before shared issuance/financial/public-chain
gates. A digest freshly exported from a restored stale snapshot is not independent
freshness evidence. Preserve original ownership after retirement and restoration.
Watch-only group records require an independently pinned Standard PQ monitoring
signer commitment. The accepted Python concurrent portable-export restriction remains:
serialize group creation/completion for that implementation's portable export;
full authenticated backups preserve owned records.

MercaWeave's eligible shared authorization may reduce transaction size, fees, storage
and congestion when actual structure permits. Configure policies within approved
custody boundaries, retain group and recovery responsibilities, and use Standard PQ
where separate authorization is required. Neither valid signatures nor ordinary
confirmations guarantee finality or replace explicit financial approval.
