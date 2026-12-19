# SDK7 approved execution register

Owner authorization: complete SDK7.1–18 continuously; SDK6 formally accepted. This maintained register transcribes the approved scope; frozen specifications and the owner work order remain authoritative. No SDK8, Core modifications, new unapproved dependencies, public release or unauthorized remote.

Version1.0.0-dev; initial SDK6 completion8edb2c1/final audit55a787c; Core1.0.4/a2e485bfa85c621a9dbace3e6a587544ac3fafdd. Authoritative origin https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK; main.

Accepted progress counts only qualified, committed and synchronized weights; overall=62+(0.10×accepted SDK7%). Qualification checklists are separate.

## SDK7.1 — Baseline and architecture (3%)

- Record SDK6 owner acceptance and verify clean authoritative synchronization.
- Read approved specifications and inspect pinned Core MercaWeave sources and reusable SDK components.
- Verify frozen110/prior SDK3-6 implementation snapshots and qualification evidence.
- Define extension boundaries, dependency scope, acceptance gates and persistent checkpoints.

## SDK7.2 — Native MercaWeave cryptographic parity (6%)

- Reuse qualified opaque derivation/key/sign/hash functions; implement only missing native operations.
- Qualify exact group keys, identities, nonces, commitments and address derivation against pinned Core.
- Qualify authorization, verification, network/context binding, malformed inputs, secure cleanup and ABI compatibility.

## SDK7.3 — Group creation and lifecycle (5%)

- Create import restore inspect enumerate and label immutable groups.
- Support private watch-only offline and applicable Core-backed roles without granting unintended authority.
- Retire groups from new issuance while permanently preserving custody and recovery identities.

## SDK7.4 — Independent address generation (5%)

- Explicit group selection and exact Core-compatible v3 Bech32m address parity.
- Durable custody and sequential permanent issuance before address distribution.
- Concurrent issuance, interruption, exhaustion, network separation and recovery holds.

## SDK7.5 — Wallet storage and group persistence (5%)

- Extend existing SQLite with encrypted custody, group identities, membership and issuance metadata.
- Preserve UTXOs reservations authorizations and recovery evidence; no plaintext private keys.
- Atomic versioned migrations, indexed keyset access, restart/VACUUM and bounded operations without arbitrary lifetime ceilings.

## SDK7.6 — Group discovery and balances (6%)

- Extend existing providers and discovery for group/address ownership and exact aggregate balances.
- Confirmed unconfirmed reserved immature and spendable states; preserve100/101 maturity distinction.
- Bounded resumable replay, reorganization and incomplete-history/recovery holds.

## SDK7.7 — Group-aware coin selection (6%)

- Typed automatic/prefer eligible MW/lowest fee/Standard-only/explicit groups/manual/consolidation policies.
- Respect explicit caller instructions, actual group eligibility and spending authority.
- Preserve confirmations maturity reservations resources costs and change safeguards.

## SDK7.8 — Independent transaction construction (6%)

- Core-compatible ordered inputs/outputs, separate repeated destinations and exact recipient/change accounting.
- Eligible grouped inputs and supported multiple groups using existing models.
- Validate activation serialization amounts authorization bytes weight verification cost and policy budgets.

## SDK7.9 — Fee and transaction-size optimization (7%)

- Precise Standard PQ and eligible grouped strategy comparisons.
- Expose distinct bytes/full-byte fee size/weight/verification cost/group overhead/fee and exact savings.
- Qualify estimates against actual final transactions/Core; never claim universal historic savings.

## SDK7.10 — Grouped transaction signing (7%)

- Independent native grouped authorization with exact signature and reference encoding.
- Bind explicit authorization and opaque custody to exact transaction and trusted previous outputs.
- Verify locally and reject unsupported/ineligible combinations.
- Actual independent MercaWeave spends accepted and confirmed by isolated pinned Core.

## SDK7.11 — Mixed Standard PQ/MercaWeave transactions (7%)

- Supported Standard and MercaWeave destinations, grouped inputs and multiple groups.
- Qualify mixed input signing/verification without weakening existing Standard PQ.
- Document unsupported combinations; do not invent protocol behavior.

## SDK7.12 — PSBT and offline signing (7%)

- Extend existing PSBT preparation and exact group metadata.
- Offline signing and watch-only file handoff with custody kept offline.
- Verification/finalization/Core interoperability and durable reservations.
- No physical-airgap certification claim from functional handoff.

## SDK7.13 — Submission and reconciliation (6%)

- Reuse shared journal and one-time explicit submission claims.
- Ambiguous response, confirmation loss, conflict and restart recovery for original transaction.
- Preserve evidence/authorization/reservations; no automatic recreation/re-sign/blind retries.

## SDK7.14 — Group consolidation and management (5%)

- Reuse qualified consolidation with group-aware previews eligibility fees and exact accounting.
- Explicitly authorized group-management transfers for applicable wallet roles.
- Preserve exchange customer identities/internal transfers; no duplicate or automatic unsafe infrastructure.

## SDK7.15 — Backup restoration and recovery (6%)

- Extend authenticated full backups for groups custody membership issuance imported material reservations/evidence.
- Qualify exact Core portable group formats with deliberate secret-export controls.
- Offline/watch restoration and bounded historical/interrupted recovery.
- Require external issuance freshness and financial completeness; never infer recovery from authentication/cursor alone.

## SDK7.16 — Developer documentation and examples (4%)

- Quickstart/groups/addresses/selection/payments/fees/mixed/offline/backup/config/errors/API.
- Role-specific exchange/processor/merchant/pool/institutional-custody MercaWeave guides.
- Each applicable guide explains Standard vs MW eligibility/size/fees/congestion/custody compromise/recovery/policies.
- Safe executable examples, typed APIs and machine-readable contracts accurately match implementation.

## SDK7.17 — Integrated qualification (7%)

- Core/native parity, group creation issuance ownership/balances and exact selection/fees.
- Actual single/multiple-group and supported mixed spends; offline PSBT/Core handoff.
- Confirmation/reorg/ambiguity/concurrency/migration/interruption/restart qualification.
- Authenticated full restore and bounded historical replay.
- Source/fresh wheel/full accumulated regression/generated property cases/changed native sanitizers.
- Dependency/native ABI/package inventories, historical and unchanged Core integrity.

## SDK7.18 — Final audit and acceptance (2%)

- All18 acceptance records/traceability/deferred/current inventory/dependency/ABI/package/doc/historical audit.
- No unresolved SDK7 HIGH/CRITICAL; record all deployment and inherited maintenance restrictions.
- Final coherent commit/push/clean authoritative sync/report/receipt; STOP owner before SDK8.

## Cross-cutting acceptance

- Reuse SDK5/6 native cryptography, encrypted SQLite wallet, providers, financial lifecycle, PSBT and recovery; no replacement wallet engine or separate database.
- Follow SDK7_ARCHITECTURE.md and exact frozen Core-compatible protocols. Escalate material authoritative conflicts; do not invent behavior.
- Exact integer amounts, explicit authorization, immutable recipients/identities, permanent reservations/evidence, fail-closed incomplete recovery, no blind retry/recreation/re-signing.
- SDK3-BUILD-001 restricted pinned builder and exact package inventories,100/101 maturity, ordered repeated-destination alternative and deferred Core RPC history limits remain tracked. Exchange settlement default24 remains separate from consensus.
- Bounded indexed resumable SDK operations without arbitrary lifetime ceilings; truthful Core-internal and production/platform limitations.
- Disposable owned loopback regtest, synthetic keys/funds only; no unrelated wallets/datadirs/processes/credentials. Preserve Core/frozen/prior snapshots.
- Reuse unchanged evidence by provenance/input hashes; focused tests per change; full source/fresh wheel/property/live/changed-native sanitizer qualification at7.17, historical/Core final integrity at7.17/18. No repeated large capacity/mining absent material need.
- Honest failed attempts, durable jobs/results/checkpoints, no unfinished/skipped mandatory test counted as passed.
- Commit coherent qualified subphases and substantial corrections separately, push only authoritative origin without force/history rewrite and verify sync. Failed sync blocks acceptance.
- Stop only for authorized owner instructions/material uncorrectable safety/spec/dependency/sync/resource blockers or SDK7.18 completion. Preserve exact resume state. No promise of work continuing beyond execution capacity.
- Every relevant guide must teach practical role-specific MercaWeave eligibility, economic/size/congestion benefits, custody compromise and recovery responsibilities with typed policies and safe actual examples.
- Final consolidated report lists18 commits/results/findings/inventories/limits/clean authoritative sync/Core unchanged and SDK8 not begun.100% SDK7/72% overall only after all mandatory gates. Stop for owner acceptance.
