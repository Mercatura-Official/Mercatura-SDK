# Independent wallet API reference

SDK1.0.0-dev / Core1.0.4 / native ABI1.0. [API_INVENTORY.json](API_INVENTORY.json) records exact callable signatures, explicit parameter types, required/optional/default fields, return types and source hashes. It is validated against the implemented SDK. [ERROR_REFERENCE.json](ERROR_REFERENCE.json) preserves structured project error categories and source provenance. These maintained files are intended for human and AI clients and future unified documentation ingestion.

| Module | Public integration surface |
|---|---|
|wallet.independent / independent_store|WalletIdentity, WalletKind, WalletSession, WalletDatabase; identity-bound lifecycle and durable state.|
|wallet.encryption / addresses|EncryptedWallet and AddressManager; explicit custody, permanent receiving/change/imported/watch records.|
|wallet.provider / sync|BlockchainProvider protocol, CoreBlockchainProvider, ProviderPolicy, WalletSynchronizer, SyncPolicy and BalanceSnapshot.|
|wallet.selection / fees|SelectionPolicy, WalletCoinSelector, InputReservation, WalletFeePlanner and FundingPreview.|
|transactions.independent / wire / authorization|construct_standard, TransactionResources, strict serialization/decoding and native-backed authorization digest.|
|wallet.signing|StandardWalletSigner.approve/sign/evidence; immutable request and one-time durable signature ownership.|
|transactions.psbt / wallet.psbt|StandardPSBT, prepare_psbt, WalletPSBT, PSBTApproval; bounded public preparation/offline signing/finalization.|
|wallet.submission|WalletSubmitter and SubmissionStatus; explicit original-only broadcast/reconciliation.|
|wallet.backup / recovery|BackupPolicy, BackupReceipt, create_backup/restore_backup, portable exports/restoration, WalletRecovery and RecoveryProgress.|
|crypto.native|Explicit NativeLibrary and opaque handles; optional ABI/capability discovery and context-manager cleanup.|

Core-backed WalletClient and TransactionClient remain separate accepted SDK3 interfaces. Runtime storage primitives are not signing/broadcast authority and must not be used to bypass controllers. Financial approval, construction, signing and submission have distinct authorization boundaries. Controller methods return sanitized structured errors rather than permission to retry a mutation.

Value types include Amount(integer base units), FeeRate(exact numerator/denominator), FeeLimits, Address(bound NetworkParameters), OutPoint(txid/index), TransactionInput, TransactionOutput and typed progress/results. Balance fields are integer base units; unavailable available funds are None. Durable operation/claim identifiers must be preserved exactly. Do not serialize opaque private handles or include them in ordinary diagnostics.

[Payments](PAYMENTS.md), [offline PSBT](OFFLINE_PSBT.md), [submission recovery](SUBMISSION_RECOVERY.md) and [backup/recovery](BACKUP_RECOVERY.md) explain the state and trust contracts. Native C signatures, buffer ownership, cleanup, optional capabilities and47-function inventory are in the [reviewed ABI](../implementation/sdk6/SDK6_CURRENT_ABI.json), [public native guide](../native/C_API.md) and [recovery extension review](../implementation/sdk6/SDK6_15_RECOVERY_DESIGN.md). Native ABI checks do not establish provenance of an arbitrary loaded library.

## MercaWeave for API and tooling developers

MercaWeave groups eligible post-quantum input authorization, reducing large signature overhead and potentially transaction bytes, fees, verification work, block-space use and congestion. API tooling should represent group identity/eligibility and group-aware UTXO/batch/recovery evidence explicitly; an address type alone is not a grouping proof or current-transaction compression estimate.

The existing inventory documents preserved Standard PQ APIs. The [SDK7 typed inventory](../mercaweave/API_INVENTORY.json) adds actual grouped lifecycle, selection/signing, PSBT, consolidation and recovery callables. Preserve explicit input eligibility and current recovery evidence, and keep configuration defaults separate from consensus rules. Shared group compromise can affect associated funds; a seed alone does not restore permanent issuance or financial history. See [comprehensive MercaWeave documentation](../native/MERCAWEAVE.md), [group APIs](../mercaweave/API_REFERENCE.md) and the [specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
