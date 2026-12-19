# Noncustodial monitoring, backup and restart

A watch gateway receives a real WATCH_ONLY independent wallet database with no
vault/private imports, the merchant journal and a verified provider. Its processor
profile is WATCH_ONLY_GATEWAY, its wallet role monitor, and its application grants
READ/MONITOR plus explicitly selected notification permissions. Private wallets
labelled as watch deployments are rejected. An explicitly noncustodial processor
has no financial roles; any permitted public issuance uses the existing qualified
public wallet mechanism and a separate ISSUE grant. No merchant service assumes
custody merely because it observes a payment.

For Standard PQ issuance, an owner worker composes its existing qualified issuer
with WatchOnlyMerchantIssuer and an AddressManager over the public database.
For MercaWeave, import existing SDK7 authenticated public records, pin the owner
monitoring commitment and supply independently current owner distribution,
issuance digests and namespace inventory. Complete GroupWalletRecovery with the
public provider. Match the owner/public group exactly. The owner coordinator
creates original invoices with watch-local proof; it must not be passed to the
public gateway. A mismatch retains original ownership and fails closed, never
substituting a new recipient. Recovery requires the private original issuance;
missing original evidence cannot cause replacement issuance.

Preserve consistent backups of MerchantStore's existing SQLite backend, its
merchant and financial tables, each wallet's qualified backup, the shared
SubmissionJournal, public group records and independent owner freshness ledger.
Use the existing qualified SQLite backup APIs instead of copying a live database
file while ignoring its WAL. Preserve separate durable event stores, consumer
checkpoints, webhook delivery/inbox state and explicitly provisioned notification
secrets; wallet keys are never webhook secrets. Keep secrets/private test artifacts
out of Git. Compact tracked manifests contain hashes and acceptance summaries.

All indispensable qualification logs, owned regtest nodes, original signed bytes,
backup artifacts and continuation records belong under persistent Git-ignored
.qualification/ in the project. Restrict private directories/files. A Windows/WSL
restart must preserve them. Never treat /tmp as the sole copy of important evidence.
Owned nodes are identified by ownership markers; do not kill arbitrary processes,
reuse production wallets, or erase uncertain resource state.

On restart, reopen original databases and journals, verify identities/network/tip,
and resume bounded checkpoints. Restore original pending issuance through the
qualified allocator's reconcile path. For an uncertain transaction, recover the
original operation/claim and exact signed bytes; query authoritative submission
and chain evidence. Do not make another transaction to hide uncertainty. A backup
snapshot is not proof of current issuance, financial history or spendability.
Maintain reconciliation holds until the existing independent freshness,
financial and public-history requirements pass. Event delivery can repeat; use
durable stable-ID deduplication and idempotent application effects.

MercaWeave provides potential signature fee/storage savings and reduced network
congestion only for eligible shared authorization. Preserve permanent group
ownership, retirement/restoration, nonce distribution and namespace highwater,
plus current independent recovery evidence. Never combine funds across merchant
or custody boundaries. Configure group/selection/consolidation policies and
recovery responsibilities explicitly. Standard PQ is an alternative when group
custody and recovery are unsuitable. An online watch balance and an owner's
wallet projection of the same coins are overlapping evidence, not two balances.
