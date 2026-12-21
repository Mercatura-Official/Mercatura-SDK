# @mercatura/sdk

Maintenance candidate version 1.0.1. The TypeScript implementation covers accepted Python
SDK3–SDK8 functionality against pinned Mercatura Core1.0.4. Qualification, acceptance
and maintained restrictions are recorded in the repository SDK9 completion report. This package currently exports exact monetary/fee primitives, explicit network
profiles and activation/identity rules, Standard PQ/MercaWeave address and script
encoding, all 124 stable error identifiers, safe error categories and execution
outcome metadata, version/pin constants and typed representation contracts. The
RPC layer includes explicit endpoints and credentials, lossless JSON, HTTP/TLS,
per-connection identity verification, deadlines/cancellation, bounded queues,
wallet routing, the 160-entry public catalogue and typed response interfaces.
Blockchain and UTXO clients preserve checked chain context and source uncertainty.
Core-backed transaction interfaces provide exact ordered construction, funding,
signing, PSBT handoffs, fee checks and durable submission/reconciliation. SQLite
submission journals retain permanent original evidence through interruption.
Independent Standard PQ controllers now cover encrypted custody, permanent receiving
and change addresses, bounded discovery, exact selection and fees, explicit signing,
retained-byte submission, offline PSBT, authenticated backups and attested recovery.
Standard PQ and MercaWeave wallet qualification retain their accepted SDK9.9/9.10 evidence.
Exchange services and shared durable events have separate SDK9.11 qualification.
Merchant and authenticated webhook controllers retain their qualified SDK9.12/9.13 contracts. Availability
is defined by actual public exports and recorded acceptance evidence.

Qualified build/runtime baselines are Node22.24.0 and24.24.0 on Linuxx86-64,
TypeScript7.1.2 and pinned build-only Node declarations. Run the controlled local
build with the qualified Node runtime and `npm run build`. ESM and CommonJS are
consumed independently through the package exports. Declaration information is
shipped with each format. No third-party runtime package is required at this
development stage. Native cryptography is loaded only through an explicit trusted-path call to
`NativeLibrary.load`; SQLite journals open explicitly. Storage or cryptographic foundations alone do not establish financial readiness;
use the qualified controllers and preserve their durable evidence.

Imports perform no network, financial, wallet or native loading operation.
Public representation types are not financial authorization, custody evidence or
readiness proof. Do not publish this private development package. Production and additional-platform qualification remain open. Financial readiness still requires each established ownership, accounting, authorization and recovery gate. Production release and final comprehensive security qualification remain future milestones.

MercaWeave use is eligible shared authorization under approved custody;
transaction-size, fee, storage and congestion benefits depend on actual inputs.
Preserve group distribution, retirement, backup and recovery evidence, configure
policies explicitly, and retain Standard PQ as the separate-authorization
alternative. An invoice, preview or notification never authorizes spending.

Use `bigint` for exact RPC integers and `ExactDecimal` for decimal JSON tokens.
`Amount` and `SignedAmount` serialize as exact MCA numbers through `JSONRPCCodec`;
ordinary JSON stringification has a separate base-unit representation. A raw
RPC request cannot authorize financial operations. Journal-backed transaction
interfaces require explicit authorization, fresh readiness and exact fee limits.
Explicit administrative mutation and
read-only batches pass the same transport and identity checks. Cancellation
after possible submission preserves an ambiguous outcome. Close clients to
release sockets; closing a wallet view leaves its parent client available.

Open a `SubmissionJournal` explicitly in a dedicated private local directory and
close it after associated financial operations finish. The provider uses the
SQLite3.54.1 bundled with qualified Node22.24.0/24.24.0; Node22 reports the SQLite
API as experimental. Queries bind integer values as `bigint`; no npm database
package is required. Database opening is explicit and does not occur on import.
Existing untrusted databases and direct live database interchange are outside
this qualification. Preserve signed bytes and unresolved claims; an unavailable
balance or absent mempool transaction never authorizes a replacement payment.

Native operations use the existing libmercatura ABI65536 through a Node-API8
addon. Build only the adapter with `npm run build:native`, an explicit GCC/C++20
compiler executable, approved Node headers and `MCA_NATIVE_PREFIX` pointing to
the qualified libmercatura installation. Set `CXX=/usr/bin/g++` on the qualified
Linux baseline. There is no runtime compiler, Python dependency or automatic
native-library search/download. The package contains the qualified Linux adapter;
applications explicitly provide its absolute path and the trusted library path.
See `docs/implementation/sdk9/SDK9_NATIVE_INTEGRATION.md` in the repository for
provenance, optional digest checks, resource ownership and qualified limits.

Call `.close()` on every native seed, key, wallet key and library. Cryptographic
work is asynchronous; close prevents new operations while accepted work retains
its native inputs until completion. Abort rejects the local operation and cancels
queued work; an already-running native operation drains safely. No notification
or cryptographic result alone authorizes a transaction. Plaintext secret or
portable-recovery export requires explicit consent; callers must protect and
clear exported managed buffers. Wallet encryption keys have no byte-export API.

Typed `WalletDatabase` and `SQLiteExchangeStore` provide the accepted wallet16
and exchange22 SQLite schemas, immutable identities, permanent allocation and
local claims, encrypted-custody records and bounded keyset pages. These storage
foundations do not establish independent signing, financial readiness or complete
exchange/merchant service parity. Use dedicated private local directories;
explicitly close every store. Record quotas are optional operator capacity policy,
separate from financial authorization. Existing wallet records remain readable
when new writes cannot meet the free-space policy.

Legacy migrations run in an owned Node process with bounded input/output and a
configured deadline. An interruption preserves SQLite recovery evidence; resume
by reopening and validating the same file. Cancellation may race a commit and
therefore does not prove rollback. No Python runtime or new database provider is
required. Historical offline fixture migration does not qualify concurrent live
Python/TypeScript database interchange. See SDK9 storage qualification records.

Independent wallets open locked through `EncryptedWallet.create` or `EncryptedWallet.open`.
Unlocking establishes custody access; `WalletSynchronizer` must independently finish
public-chain and mempool discovery before spending readiness. Selection, signing and
submission each require the established explicit financial controls. `WalletPSBT`
supports watch-only handoff and separately authorized offline signing. A portable
private export is sensitive custody material and requires explicit authorization.

`createBackup` writes the authenticated MCA6BKP1 container without overwriting an
existing destination. SQLite snapshots use a bounded owned Node child; encrypted
chunks use the existing native wallet key. `restoreBackup` publishes a new locked
private directory only after authentication and integrity checks. `WalletRecovery`
requires independently trusted complete issuance and financial evidence, then bounded
public replay. A valid password never proves backup freshness. Supported offline
format interoperability does not establish direct concurrent/live database interchange.
Keep original signed bytes, reservations, submission journals and recovery checkpoints
in durable private project storage; an uncertain operation is never recreated automatically.

MercaWeave wallet controllers reuse the same encrypted custody, SQLite ledger,
immutable approval, reservation, signing-evidence and submission paths.
`GroupManager` prepares permanent groups; `GroupAddressManager` distributes
idempotent receiving identities. `GroupMonitor` reports group-scoped amounts in
bounded resumable steps, with `available: null` while accounting is held.
`GroupWalletSigner` handles grouped and mixed Standard PQ transactions, and
`GroupWalletPSBT` supports separately authorized offline handoffs. Consolidation
previews grant no spending authority. Default selection is a bounded heuristic;
it does not claim a global fee optimum or savings for every input layout.

`GroupWalletRecovery` requires independently current namespace inventories and
issuance digests. Restore exact original distribution and retirement operations
before attestation. Portable group records do not carry SDK order/customer
mappings or retirement history. Monitoring certificates require an independently
pinned Standard PQ signer commitment. Monitoring APIs never return a private
wallet handle. Group retirement blocks new distribution while preserving all
owned addresses and original idempotent issuance evidence.

Portable group export orders its bounded record sample by permanent group
reservation and member position, including when separate handles complete groups
out of order. The accepted Python export retains an inherited concurrent export
restriction for this edge; serialize group creation/completion when exporting
through that implementation. Its full authenticated backups retain ownership.

Core-backed exchange controllers reuse permanent SQLite identities, reservations,
submission evidence and qualified wallet operations. `AddressAllocator` verifies
backup before releasing an assignment. `DepositMonitor`, `SettlementEngine` and
`AccountingService` maintain bounded normalized history, exact source totals,
Core identity audits, duplicate-safe credits and reorganization holds. Exchange
settlement defaults to24 confirmations; merchant policy remains6. Both are
configurable and neither guarantees finality.

`WithdrawalService` and `BatchWithdrawalService` require explicit immutable
approvals and retain original ordered recipients, signed bytes and claims.
`ConsolidationService` checks eligible groups and independent target receipts.
`TreasuryService` accepts public offline custody manifests and original signed
PSBT envelopes without owning a cold private-wallet handle. Liquidity and
scheduling never authorize spending. `RecoveryService`, `ExecutionControl` and
`OperationalMonitor` preserve holds and provide bounded secret-safe observations.
See the repository guide `docs/guides/typescript/exchange.md` for lifecycle,
MercaWeave, custody, backup, recovery and maintained restrictions.

Merchant controllers reuse the existing wallet, exchange, SQLite and durable event
infrastructure. Payment URIs preserve exact amounts, Standard PQ and MercaWeave
addresses. Invoice identities, original policies and receiving ownership remain
permanent after expiry or retirement. Settlement defaults to6 configurable
confirmations; observation, accounting, settlement and finality remain distinct.
Refunds, payouts, cold handoffs and consolidation require explicit established
destinations, readiness, policy and spending authorization. Application grants are
revocable per-call capabilities, not credentials. Watch-only and noncustodial
facades reject private financial services even for read-only requests.
See `docs/guides/typescript/merchant.md` for qualified interfaces and restrictions.

`WebhookDispatcher` and `WebhookInbox` reuse permanent event/consumer/delivery
state. Dedicated notification secrets authenticate the approved length-framed
HMAC-SHA3-384 envelope with300-second tolerance. Six total default attempts use
15/60/300/900/3600-second retry delays, fresh timestamps/MACs and unchanged event
identity/body. Pinned HTTPS uses explicit administrator destinations, verified
hostnames, bounded resources and no runtime DNS, redirects or financial authority.
See `docs/guides/typescript/webhooks.md` for exact formats, ownership and recovery.

The repository [TypeScript developer guide](../../docs/guides/typescript/README.md)
contains installation, quickstart, RPC/blockchain, wallet/transaction, offline custody,
backup/recovery, exchange, merchant/processor, webhook, operations and compatibility
guides. Its generated API reference and machine-readable inventory preserve exact
controlled exports and compiler declarations. Safe executable examples are under
`examples/typescript`; the RPC example is a dry run unless explicitly executed.
SDK9 integrated and final results are recorded in
`docs/implementation/sdk9/SDK9_COMPLETION_REPORT.md` and its acceptance receipt.
The owner requires a stop after SDK9; SDK10 remains unstarted.
