# Independent transaction submission and recovery

SDK1.0.0-dev / Core1.0.4. This public-only channel works with a locked independent wallet and does not load native keys, unlock Core wallets or sign a transaction. Keep the private wallet database and submission journal in dedicated0700 local directories, with0600 files and reliable SQLite FULL/fsync semantics. Do not delete either evidence store after failures.

```python
from mercatura.transactions.journal import SubmissionJournal
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.submission import WalletSubmitter

# rpc: explicitly network-bound root RPCClient; database: existing WalletDatabase.
provider = CoreBlockchainProvider(rpc, database.identity.network)
with SubmissionJournal(private_directory / "submission.sqlite") as journal:
    submitter = WalletSubmitter(database, provider, journal)
    result = submitter.broadcast(operation, claim=original_claim, authorize=True)
    observed = submitter.reconcile(operation, claim=original_claim)
```

`broadcast(operation: str, *, claim: str, authorize: bool = False) -> SubmissionStatus` accepts only the original SIGNED operation. It reloads immutable signed bytes and original construction/PSBT, validates the original fee limits, current network/genesis/Core compatibility, complete wallet synchronization, fresh unspent inputs and101-confirmation coinbase selection policy. Qualified Core policy validation checks current authorization and exact final fees. Repeated destinations and original output order are preserved. Confirmation is never implied by a successful submission response.

Before any send, schema13 atomically inserts an immutable one-time submission intent and moves the operation to SUBMITTING. The shared SubmissionJournal then retains the exact raw transaction and txid/wtxid under a wallet/network-bound identity. Core receives one controlled `sendrawtransaction` call. SDK storage, journal and Core are separate transactions. Any interruption or invalid/unknown response preserves signed evidence and holds the operation; no timeout, new worker or missing local completion can authorize another attempt. Ordinary duplicate invocation is rejected, including after restart.

`reconcile(operation: str, *, claim: str) -> SubmissionStatus` inspects only that original transaction. It first persists a reconciliation hold. Positive evidence requires exact signed bytes, transaction IDs, current active-chain membership or bounded qualified mempool presence and stable observed tip. Conflicting spenders must match a recorded input and have current Core chain/mempool presence. Unavailable/pruned history, missing transaction information and an empty mempool remain UNKNOWN. UNKNOWN or CONFLICTED suspends financial execution; it is not proof of safe cancellation. A confirmed transaction that loses confirmation is tracked without recreating it. Consumers should rerun bounded wallet synchronization and reconcile outstanding operations after chain changes and service restart.

Reservations and submission evidence remain permanent, including after confirmation. Spent outputs cease contributing to available balance through normal synchronization; reservations are not expired or recycled. Explicit operator investigation is required for unresolved discrepancies. Never automatically replace, split, compensate or recreate a withdrawal. There is no external exactly-once or distributed-atomicity claim.

Structured errors retain sanitized IDs:8007 missing authorization,6011 wrong operation/claim/state or duplicate attempt,6007 wallet/provider readiness,6008 inconsistent evidence,8008 ambiguous submission/reconciliation,8013 failed Core acceptance,9011 journal storage/space/locking failure. A journal-storage error can precede the actual send or follow it: inspect original evidence rather than inferring execution from the exception. Keep secret material out of diagnostic logs.

Reconciliation uses bounded per-operation input lookups and the existing bounded Core mempool provider. Its default10000-transaction snapshot is an explicit processing budget; exhaustion leaves a financial hold. SQLite imposes no arbitrary lifetime transaction count. This does not remove pinned Core's internal history/mempool materialization limits or qualify unrestricted production scale. The inherited restricted Setuptools build,100/101 maturity distinction, Core repeated-destination RPC restriction with SDK ordered alternative, and Core history scalability finding remain tracked.

## MercaWeave for submission operators

Standard PQ inputs carry individual ML-DSA authorizations. Eligible MercaWeave authorization groups can reduce signature overhead, total bytes, verification work, fees and block-space/congestion pressure, particularly in group-aware batching and consolidation. The same WalletSubmitter supports retained group, mixed-input and group-PSBT transactions after native signing and verification. Public structural validation uses the immutable previous-output request and the proper Standard or MercaWeave PSBT parser. Fresh Core acceptance remains mandatory before first submission. Broadcasting and reconciliation do not load the native library, unlock custody or re-sign a transaction. Paying a grouped destination does not compress current Standard PQ inputs.

The submission operator must preserve exact already-approved signed bytes and recovery evidence, rather than attempting an optimization or regrouping after an uncertain response. Shared group material can authorize associated funds, so protect group custody and recovery records independently of the online submission service. Use [group recovery](BACKUP_RECOVERY.md) for an independently current issuance/financial audit, and include the actual shared journal when restoring wallets with submission intents. An old backup or authenticated monitoring certificate is not proof that no later operation occurred. Group-aware wallets must establish eligibility and retain required backups before distribution. See [MercaWeave details](../native/MERCAWEAVE.md), [offline PSBT safety](OFFLINE_PSBT.md) and the [authoritative specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
