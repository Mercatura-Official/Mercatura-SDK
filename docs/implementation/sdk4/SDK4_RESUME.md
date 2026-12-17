# Current SDK4 resume summary

Authoritative main: https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK.
SDK4.12 implementationd273f4796e8668963dc1eda2241c1735e3b0be1f pushed; equality verified.
SDK4.1–12 accepted. SDK4 weighted70%; overall30.60%. SDK4.13 audit in progress. No SDK5, releases or mirrors.

SDK4.12: source/target internal accounting, distinct transfer/receipt identities,
permanent internal anchors, schema13 explicit migration, fixed authorized inputs,
common durable funding/signing/validation/submission, actual signed resource limits,
claim-bound Core target proof, one-time schedules and explicit automation opt-ins.
Submitted-claim recovery grants reconciliation only. Post-submission errors remain
AMBIGUOUS/reconciliation-required, including local hold-write failure. Unverified
source receipts and unresolved handoff records independently block new spending.

Evidence: SDK4_12_QUALIFICATION.json; four actual Core cases PASS (PQ/MercaWeave,
cross/self), fees17/6 base units.213 accumulated source tests before narrow fixes;
current216-test inventory covered by reused unchanged evidence and focused reruns.
63 unique focused installed checks across recorded reports, exact48-file wheel.
No new complete installed suite claim.110 historical hashes/pinned Core/139-file
SDK3 snapshot pass. Full3840 semantic checks reused unchanged from8, next mandatory14.
No million-row reseed/replay/VACUUM repetition. Large synthetic fixtures retained via
SDK4_ACTIVE_QUALIFICATION_RESOURCES.json; still11 unless explicitly opened later.

Last live supervisor57693 completed PASS; all owned Core/datadirs cleaned. Prior
failed attempts preserved in SDK4_12_DEVELOPMENT_FINDINGS.json and private logs.
No active Core fixture/benchmark. SDK3-BUILD-001 remains MEDIUM/restricted-build.

SDK4-STORAGE-001 remains OPEN. Mandatory remaining: normalized bounded live Core
history/deposit monitoring; bounded settlement and Core-backed accounting integration;
complete durable historical audit; truthful bounded UTXO candidate/readiness path.
Current finite guards fail closed; do not claim unrestricted production capacity.
Local SourceReconciliation(schema12+) is not independently financial authorization.
Retain-all archival disposition; no archive backend, other database or speculative
infrastructure. Finish correction by SDK4.17 and preserve final acceptance gates.

Next: SDK4.13 hot/cold management (actual offline Core-backed PSBT and public monitoring
capabilities, explicit allowances/limits, no private material online). Continue14–18
with mandatory historical semantic suites at14/17/18 and complete source/wheel17/18.
Owner permits independent implementation alongside storage work; dependent gates
stay open. Do not stop at intermediate phases. Recover completed jobs before reruns.

SDK4.13 active work: treasury.py/public manifests/offline Core signer/online treasury
service; schema14 public custody profiles/address ownership and treasury accounting.
Uncommitted, not accepted. Latest checkpoint inventories it; collect current focused
unit results before live qualification. No treasury Core fixture started yet.


## Latest: SDK4.13 qualification completed; final commit/sync pending

SDK4-RESCAN-001 independently qualified19 source/19 isolated-wheel tests,
48-file staged snapshot, actual native Core restore; pushed9267ddf. No mutation
retries; finite read-only wait for scheduled catch-up, all readiness guards intact.
SDK4.13 live3 treasury flows PASS111.486s: PQ replenishment520/fee17, hot-to-cold
200/fee6, MercaWeave replenishment520/fee6; final hot834; no customer credits.
Separate online/offline workers; actual native backup/restore; no cold credentials
online. Functional same-host isolation is not physical airgap certification.
Source233 PASS124.792s + final13 focused PASS (current235 unique inventory).
110 baseline hashes, pinned Core, historical139-file SDK3 snapshot PASS.
Fresh installed-wheel final31 focused tests PASS; exact49-file inventory.
Schema14 preserves custody address ownership and financial evidence. Separate
claim-bound receipts, immutable treasury terms and exact cold-input reservations.
Read SDK4_13_QUALIFICATION.json; finish diff/commit/push then mark13 accepted75%,
overall31.00%. Current accepted12=70%,30.60% until mandatory sync.
No owned live Core fixture active. Storage001 stays OPEN; bounded monitoring,
settlement and live accounting mandatory by17, independent14 implementation next.
No old capacity benchmarks repeated; no Core/dependency changes or SDK5.


## SDK4.13 accepted and synchronized

Implementation7924baa6779533701ed2b35f549d49fee7731c32 pushed; HEAD/origin main
equality verified.13 ACCEPTED75%, overall31.00%. Source233 accumulated +13final
focused; fresh installed31; exact49 wheel files;3 live Core treasury workflows PASS.
STORAGE001 remains OPEN, required by17; BUILD001 restricted-build MEDIUM retained.
Immediately beginning14: audit existing reorg/cursor/hold primitives, add explicit
operator recovery orchestration and process-interruption qualification at required
boundaries. Mandatory complete3840-check historical suite due14. No active owned
Core/tests, no unrelated resources touched, no SDK5.
