# SDK6 owner-approved master execution register

Authority: original SDK6 owner work order and subsequent conditional dependency approval;
resume authorization explicitly continues all18 phases. No further routine approval is
required. SDK5 accepted96671a0; Core pinnedv1.0.4/a2e485b, unchanged source/binaries,
consensus/network/wallet formats. SDK1.0.0-dev stable target1.0.0. SDK6 scope is independent
Standard PQ wallets/transactions; Core can supply chain data/broadcast but never private
custody/signing. Record exact qualification/sync before accepted weighted progress.
Overall=50+0.12*acceptedSDK6percent. Stop for SDK6 owner acceptance; no SDK7 implementation.

SDK6_TRACEABILITY.json records each numbered acceptance scope below. Algorithms/encoding,
crypto sizes/salt32, full-byte integer fees, durable identities/issuance/submission,
explicit authorization and fail-closed recovery remain mandatory. Supported roles PRIVATE,
WATCH_ONLY,OFFLINE_SIGNER,RPC_BACKED; no unintended watch-only authority. Storage uses SQLite,
versioned atomic migrations, indexed bounded/resumable operations and permanent ownership/
financial evidence; no arbitrary lifetime count cap or general archival/backend expansion.

## SDK6.1 — Architecture and baseline audit (weight 3%)

- Record SDK5 owner acceptance
- Verify authoritative main synchronization and pinned Core integrity
- Verify110 frozen hashes and preserve SDK3/4/5 snapshots
- Inventory reuse and define cryptography/orchestration/storage/provider boundaries
- Establish traceability acceptance criteria and durable checkpoints

## SDK6.2 — Wallet types and lifecycle (weight 4%)

- PRIVATE/WATCH_ONLY/OFFLINE_SIGNER/RPC_BACKED identities and network binding
- Create open close readiness/capabilities and native cleanup
- Prevent cross-wallet/network operations and watch-only signing

## SDK6.3 — Master seeds and key derivation (weight 5%)

- Native32byte secure master generation and exact Standard PQ derivation
- Receive/change/account/imported child seeds
- No overflow/reuse/rollback; Core recovery parity; SDK7 extension

## SDK6.4 — Standard PQ address management (weight 5%)

- Independent v2 Bech32m main/test/signet/regtest addresses
- Durable issuance and permanent ownership; watch-only records
- Core parity; recognize v3 destinations without independent issuance

## SDK6.5 — Persistent wallet storage (weight 8%)

- SQLite identity/encrypted material/addresses/derivation/UTXO/history/reservations/evidence/recovery
- Atomic state and versioned migrations; bounded indexed pages and processing
- Durable continuation/restart/concurrency and configurable budgets; no lifetime ceilings

## SDK6.6 — Wallet encryption and locking (weight 7%)

- Argon2id/XChaCha20-Poly1305; salt32/key32/nonce24/tag16
- Exact dependency provenance/license/security/configuration/vector/native/packaging qualification
- Lock/unlock/autolock/password changes/authentication failure/interruption/cleanup
- Bound untrusted parameters; authenticate canonical wallet/network/format/record identity

## SDK6.7 — Blockchain data interfaces (weight 5%)

- Replaceable Core-backed data provider, no private material
- Network/genesis/synchronization readiness; unavailable vs absent
- Bounded resumable sync; trust/privacy limits

## SDK6.8 — UTXO discovery and balances (weight 6%)

- Owned confirmed/unconfirmed/immature/reserved/spent/conflicting outputs
- Exact balances; bounded resumable discovery; reorg/history/checkpoints
- Fail closed incomplete scans; default wallet selection101 vs consensus100; Core history limits

## SDK6.9 — Coin selection and reservations (weight 6%)

- Deterministic/explicit/fee-aware selection and eligibility
- Durable concurrency-safe reservations, safe cancellation/restart/reconciliation
- Unresolved submission holds never expire to nonexecution; SDK7 group extension

## SDK6.10 — Independent transaction construction (weight 7%)

- Exact Core serialization and deterministic unsigned transactions
- Multiple/repeated destinations/order/change/scripts/types/amount totals and recipient mapping
- Separate bytes/weight/verification cost; reuse qualified ordered primitive

## SDK6.11 — Fee estimation and change (weight 5%)

- Exact full-byte/rational fees; absolute/rate bounds; Core estimates
- Signed v2 size/dust/change/issuance and actual fees
- Reject unauthorized fees; SDK7 estimation extension

## SDK6.12 — Standard PQ transaction signing (weight 8%)

- Exact PQ authorization digest/domain/genesis and trusted ordered prevouts
- Input ownership and immutable explicit signing approval
- SDK5 signer/local verification/witness; no private provider data
- Actual isolated Core spend acceptance

## SDK6.13 — PSBT and offline signing (weight 6%)

- Core PSBTv0/proprietary fields/prevouts/watch-only preparation
- Offline independent signing and supported partial signing
- Conflicts/malformed rejection; recipient/input/change/fee verification and finalization
- Core-to-SDK and SDK-to-Core parity; no running node offline

## SDK6.14 — Broadcasting and submission recovery (weight 5%)

- Separate explicit broadcast with durable signed evidence
- Journal/ambiguity/original reconciliation/confirmation/conflict/restart/duplicate prevention
- No automatic recreation or unsafe mutation retries

## SDK6.15 — Backup restoration and rescanning (weight 7%)

- Encrypted full wallet, master/imported/watch-only backup and authenticated formats
- Exact Core pqseed/pqkey interoperability and safe files/new destinations
- Restore issuance/derivation metadata; bounded resumable rescan/readiness
- Seed-only limitations; no complete recovery claims until discovery complete; SDK7 recovery boundary

## SDK6.16 — Developer documentation (weight 4%)

- Tested accessible Markdown quickstart/lifecycle/encryption/addresses/reception/balances/selection/construction/signing/broadcast
- Watch-only/offline PSBT/backup/provider/errors/security guides
- Machine-readable typed API/error inventory and version compatibility; required vs optional config
- Role-specific StandardPQ/MercaWeave grouping/size/fee/congestion/key/recovery/SDK7 limits

## SDK6.17 — Integrated wallet qualification (weight 7%)

- Integrated workflows A-S from owner work order in isolated regtest
- Property/boundary/native/fresh-installed tests; readiness fails closed
- Reorg/crash/reservations/migrations/portable record/provider-custody separation

## SDK6.18 — Final audit and acceptance (weight 2%)

- All18 acceptance records/traceability/API/dependency/license/security/packaging/docs/deferred audit
- Accumulated regression/3840historical/110hashes/SDK3-5 snapshots/Core integrity
- Final report/synchronized clean authoritative main; STOPowner beforeSDK7

SDK6.17 mandatory integrated scenarios A-S: independent creation, Core address parity,
funding/discovery, independent signing, broadcast/confirmation, multiple/repeated recipients,
exact fees/change, watch-only, offline signing, encryption, backup/restoration, reorg,
ambiguous submission, interrupted writes/restart, concurrent reservations, migrations,
Core portable records, native/fresh-installed Python, existing SDK3/4 RPC compatibility.
Use focused property/boundary tests and actual owned disposable regtest fixtures. No live
mainnet operations or destructive use of existing user datadirs. Wallet readiness uncertain
means financial operations closed. All incomplete/skipped/timed-out gates remain open.

Candidate approval is conditional: libsodium1.0.22/77e1ce5 for XChaCha20-Poly1305/support and
Argon2ref20190702/62358ba for full32-byte-salt Argon2id. Qualify provenance/licenses/advisories,
reference vectors, Native interfaces, failures/cleanup, symbol namespace and packaging before
vendoring. No automatic upgrade/replacement or crypto downgrade. Preserve native optionality
for RPC and zero unnecessary mandatory Python runtime dependencies.

Preserve SDK3-BUILD-001 restricted builds;100-consensus/101wallet coinbase distinction;
legacy repeated-destination RPC limitation with SDK4 ordered alternative; Core-internal wallet
history resource limitation. No Core maintenance. Preserve prior snapshots and110 historical
hashes; complete3840 historical checks plus relevant accumulated/native/wheel/regression,
financial/security/trace/docs/deferred/artifact audit before SDK6.18 completion. Push each
qualified coherent phase only to self-hosted main, verify synchronization, keep durable
checkpoints, preserve partial work. No public release/tag/mirror or SDK7/unrelated work.

SDK7 boundaries: extend scheme/group identity and selection/witness/PSBT/recovery dispatch
without claiming independent group issuance, mixed-input spending or group recovery in SDK6.
Each integrator guide must explain role-specific StandardPQ/MercaWeave groups, size/fee/
congestion benefits, grouping eligibility, key/backup/recovery safety and current limits.
SDK6.16 guides must include typed signatures, machine-readable API/errors, tested practical
examples, version/platform limits and required vs optional settings. No full website build.

Stop early only for material unresolved security, genuine compatibility/dependency gates,
owner decisions outside scope, Git synchronization failures or execution-resource exhaustion;
continue safe independent paths when a blocker is partial. Reuse unchanged evidence and
avoid repeated million-row benchmarks, package builds, broad scans or redundant live mining.
