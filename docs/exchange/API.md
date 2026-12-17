# Exchange Python API and structured errors

Import supported interfaces from `mercatura.exchange`. The generated
[public API inventory](../implementation/sdk4/SDK4_PUBLIC_API.json) records current
exports, constructor/public-method signatures and source modules. It is current
implementation evidence, separate from frozen SDK2 specifications and the historical
SDK3 snapshot. The [working example](../../examples/python_exchange_workflow.py)
shows explicit call boundaries without adding a mandatory service framework.

| Area | Principal interfaces | Guide |
| --- | --- | --- |
| Foundation/storage | `Exchange`, `ExchangeIdentity`, `SQLiteExchangeStore`, `StoragePolicy` | [Storage](STORAGE.md) |
| Wallets | `WalletRegistry`, `UnlockPolicy`, `LocalBackupVerifier` | [Wallets](WALLETS.md) |
| Issuance | `AddressAllocator`, `AddressPolicy` | [Addresses](ADDRESSES.md) |
| Deposits | `DepositMonitor`, `SettlementEngine`, `ConfirmationPolicy`, `ConfirmationTier` | [Deposits](DEPOSITS.md), [settlement](SETTLEMENT.md) |
| Accounting | `AccountingService`, `ReconciliationReport`, `IdempotentLedgerConsumer` | [Accounting](ACCOUNTING.md) |
| Withdrawals/batches | `WithdrawalService`, `WithdrawalLimits`, `BatchWithdrawalService`, `BatchPolicy` | [Withdrawals](WITHDRAWALS.md), [batches](BATCHING.md) |
| Fees/grouping | `FeeManager`, `FeePolicy`, `MercaWeaveOptimizer` | [Fees](FEES.md), [MercaWeave](MERCAWEAVE.md) |
| Internal funds | `ConsolidationPlanner`, `ConsolidationService`, `TreasuryService`, `OfflineCoreSigner` | [Consolidation](CONSOLIDATION.md), [treasury](TREASURY.md) |
| Operations | `RecoveryService`, `OperationalMonitor`, `ExecutionControl` | [Recovery](RECOVERY.md), [security](SECURITY_OPERATIONS.md) |

Construction, funding, signing, verification and broadcasting are separate stages.
`authorize=True` is an explicit SDK guard, not user authentication or cryptographic
approval verification. Supply an external approval policy where required. Preserve
immutable operation details and one-time worker capabilities. Finalize Core PSBTs
before trusting extractable completion: `walletprocesspsbt(finalize=False)` may return
`complete=False` even with all authorization present.

## Error handling

Catch `MercaturaError` at the application boundary and use `to_dict()` for sanitized
structured metadata. Fields include `sdk_code`, stable `name`, `category`,
`execution_state`, `retryable` and `reconciliation_required`; Core RPC/HTTP codes may
also be present. The complete registry is in the generated API inventory. Do not add
RPC credentials, raw exception text, customer information or signed artifacts to logs.

| Execution evidence | Meaning |
| --- | --- |
| `NOT_SUBMITTED` | This operation's controlled call was not submitted under the reported path; does not establish absence of an earlier independent operation. |
| `REJECTED` | Reported rejection evidence; preserve original operation identity and financial context. |
| `COMPLETED` | The reported remote call completed; this does not create a distributed transaction with local/external storage. |
| `RPC_ERROR` | RPC error evidence; do not infer a safe financial retry or missing external effect. |
| `AMBIGUOUS` | Execution may have occurred; preserve original signed identity/journal and reconcile without recreation. |

An RPC timeout, decode failure, process exit or failed local completion write can
occur after remote execution. No generic retry loop belongs around financial methods.
Read-only transport retry metadata does not authorize financial mutation. Unknown
status and incomplete readiness fail closed. See [operator recovery](RECOVERY.md).

## MercaWeave for API consumers

MercaWeave APIs expose Core-backed eligibility and grouped-input economics rather
than independent cryptography. Compatible inputs can share PQ authorization and
reduce signatures, total bytes, fees and block-space/congestion pressure. Select
`AddressPolicy.MERCAWEAVE`, retain authenticated group metadata and use optimizer,
batching/consolidation interfaces with fresh readiness and exact fee limits.

No API assumes arbitrary v3 inputs share one group; a v3 destination alone does not
compress current input witnesses. Back up issued group state/ranges and verify native
restore/catch-up before address distribution or spending. Compare measured signed
transactions rather than fee estimates alone. Read [practical economics](MERCAWEAVE.md),
[backup procedures](BACKUP_RECOVERY.md) and the
[comprehensive specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
