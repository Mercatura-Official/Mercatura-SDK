# TypeScript independent MercaWeave wallets

SDK9.10 implementation and qualification record. Acceptance remains open until
source, installed-package, interoperability and isolated pinned Core live gates
are recorded and the acceptance commit is synchronized.

Use `GroupManager(database, {wallet})` with an explicitly unlocked
`EncryptedWallet`. Creation requires `authorize: true`, reserves a permanent
namespace position and prepares 64 owned addresses. A repeated identical
operation recovers the original group. Addresses and distribution operations
remain permanent after retirement, expiry in a later application layer, locking
or restart. Configure account, purpose and group policies explicitly.

```ts
const groups = new GroupManager(wallet.database, {wallet});
const receiving = await groups.create('receiving-group', {authorize: true});
const receivingAddresses = new GroupAddressManager(groups);
const address = await receivingAddresses.allocate('order-identity', receiving,
  {authorize: true});
const changeGroup = await groups.create('change-group', {purpose: 1,
  authorize: true});
const change = await new GroupFeePlanner(groups).issueChange('change-identity',
  changeGroup, {authorize: true});
```

The objects above establish ownership and issuance; they do not attest current
funds or authorize spending. Use `WalletSynchronizer` or `GroupMonitor.step()`
with a network-verified public `CoreBlockchainProvider`. Continue bounded steps
until current authoritative accounting completes. Group balance reports have
separate bounded progress and durable ledger revisions; explicitly restart a
report with `{restart: true}` when it returns `STALE_RESTART_REQUIRED`.
An unavailable balance is `null`, distinct from a verified zero balance.

`GroupCoinSelector` supports automatic, prefer-mercaweave, lowest-estimated-fee,
standard-only, selected-groups, manual and consolidation policies. Candidate,
input, page and strategy-trial budgets are configurable within validated limits.
No lifetime record ceiling is introduced. Manual input order is retained or
rejected. Resource limits distinguish serialized bytes, conventional weight,
verification cost and fee-accounting size. Selection and fee comparison are
public previews, not financial authorization.

Build a `GroupFeePlanner.preview` with the exact selected previous outputs,
ordered `TransactionOutput` recipients, issued change identity and explicit
`FeeLimits`. `GroupWalletSigner.approve` independently rebuilds that preview,
verifies ownership and revalidates current public output evidence. `sign`
requires the permanent approval claim and explicit authorization. Grouped and
mixed Standard PQ inputs use the existing native ABI and protocol contexts.
Use the existing `WalletSubmitter` for separately authorized submission.

Each signing attempt has a permanent one-time claim. An interrupted attempt
retains its reservations and recovery hold. Completed signed bytes remain
recorded under a reconciliation hold if custody or chain state changes. Never
retry by creating a replacement transaction merely because the result is
uncertain. Preserve the submission journal and original signed bytes.

`GroupPSBT` extends the existing strict PSBTv0 parser and Core's MercaWeave
proprietary fields. `prepareGroupPSBT` needs complete original parent
transactions and explicit public membership metadata; Standard PQ inputs also
need their public keys. `GroupWalletPSBT(groups, candidateHeight)` binds
candidate height, exact recipients, change indexes and fee limits into durable
approval. Export, offline signing and acceptance have separate explicit
permissions. Exported or started operations cannot be cancelled or signed again
locally. Unknown supported fields survive merge; conflicting identities fail.
An offline signature does not establish current spendability or authorize
broadcast.

A watch-only `GroupManager(database, {native})` requires an independently pinned
monitoring signer commitment before authenticated public group import. It has
no private wallet or key capability. A watch-only `GroupWalletPSBT` can export an
approved handoff and accept independently authorized signatures, preserving its
own permanent reservation and original evidence. It cannot sign. Import creates
recovery holds even when the monitoring signature is valid.

`GroupConsolidationPlanner.preview` quotes a single exact output and compares
its actual eligible shared authorization with the same-container Standard PQ
counterfactual. By default its destination must be owned and, for MercaWeave,
issued. External destinations require explicit configured policy. A preview
creates no reservation and grants no spending or broadcast authorization. Use
the same group signer approval path after an independent financial decision.

MercaWeave can reduce transaction size, storage and congestion when inputs share
eligible authorization. Fee savings depend on input eligibility, grouping,
transaction structure, exact fee policy and resource budgets. They are not
universal. Do not combine unauthorized custody domains; independent Standard PQ
keys remain the alternative for separate authorization. Preserve group custody,
namespace highwaters, distribution identities and retirement history as part of
backup and recovery responsibilities.

`createBackup` and `restoreBackup` retain the existing authenticated format and
full group storage. A valid authenticated snapshot does not prove freshness.
`GroupWalletRecovery` first requires independently current group digests and a
complete account/purpose namespace inventory. Where an older backup omitted
known activity, restore the exact original distribution identities and monotonic
retirement operations before attestation. A digest exported from the restored
snapshot is not independent evidence. Then complete the shared issuance,
financial reconciliation and public-chain replay gates. Native group custody
verification and namespace/completeness checks resume in bounded steps across
process interruption. Offline recovery returns `OFFLINE_CUSTODY_READY` with
`complete: false`; current chain readiness remains a separate gate.

Core-managed wallets use `WalletClient` with a permanent `SubmissionJournal`.
They retain existing Core custody and wallet policy. RPC-backed group receiving
pins the exact network, host, port, scheme and wallet scope. Restore requires an
explicit independent issued-range reconciliation assertion and leaves a durable
hold until a full verified rescan completes. Passphrases are excluded from
journal evidence. Configure cancellation, endpoint deadlines and private backup
paths explicitly.

Qualification is restricted to the recorded Linux x86_64 toolchains and pinned
Core1.0.4. No unrestricted production, cross-platform or concurrent live database
interchange claim is made. SDK3-BUILD-001, coinbase candidate100/normal101,
ordered repeated-destination construction, SDK4-HISTORY-001 and the recorded
Node24 OpenSSL exit-allocation sanitizer restriction remain in force. Core,
consensus, native algorithms and frozen specifications remain unchanged.

The TypeScript portable exporter normalizes the existing bounded sample in
permanent group-reservation/member order. It retains the indexed4097-row sentinel
and sorts at most4096 rows in managed memory; it introduces no database historical
sort. This supports out-of-order completion across separate wallet handles. The
accepted Python exporter retains an inherited restriction in that edge: serialize
group creation/completion before its portable export. Full authenticated backup
preserves the original owned records. The new language correction does not alter
the approved file format, original addresses or frozen Python implementation.
