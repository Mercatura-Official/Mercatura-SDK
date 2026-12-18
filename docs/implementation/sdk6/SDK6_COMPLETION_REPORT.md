# SDK6 implementation and qualification completion

SDK6.1–SDK6.18 are technically qualified within the approved independent Standard PQ wallet scope. Final technical acceptance requires the synchronized completion receipt in [SDK6_18_ACCEPTANCE.json](SDK6_18_ACCEPTANCE.json). Project-owner acceptance remains pending. Stop here; SDK7 has not begun.

After final synchronization: **SDK6 100%; revised overall SDK 62%** (`50 + 0.12 × 100`). This is implementation qualification, not an unrestricted production release or independent cryptographic certification. Development version remains `1.0.0-dev`; stable target `1.0.0` is not published.

## Subphases and commits

Every numbered subphase has qualification evidence, grouped requirements and an acceptance record. The authoritative machine-readable registers are [traceability](SDK6_TRACEABILITY.json) and [all eighteen acceptance records](SDK6_ACCEPTANCE_RECORDS.json). SDK6.6 was implemented before SDK6.4/5 to establish qualified encryption dependencies rather than persist unencrypted custody.

| Subphase | Completed scope | Acceptance commit |
|---|---|---|
| SDK6.1 | Baseline, SDK5 owner acceptance and architecture | `f92faf2f95b2a86f2de4624b029906f382b44ff2` |
| SDK6.2 | Private, watch-only, offline and Core-backed lifecycle | `a550e4fb18322fbf8f310b052fe820c847c8066a` |
| SDK6.3 | Secure seeds, Core-compatible derivation and identities | `31506f5a9cbb0da7f447b64626930275d261491b` |
| SDK6.4 | Independent addresses and permanent issuance | `9cba682632dfb803585d8fa0f906be8a09b2357b` |
| SDK6.5 | Versioned bounded SQLite wallet storage | `6f6a9b5da04a80801a64cb0ec02c1bafbecbdc35` |
| SDK6.6 | Qualified dependencies, encryption and locking | `6e501ce4b102d67650883a2e50791e84479654a6` |
| SDK6.7 | Replaceable public blockchain provider | `9cdbe30ce65e0fdad46f1583267edb505de801b2` |
| SDK6.8 | UTXOs, balances, maturity and resumable discovery | `cc9214e6d1c85f583956156f079131ce89cebdf6` |
| SDK6.9 | Coin selection and durable reservations | `c9bd34787c092b79ae9aecf34b6977c5e55648cf` |
| SDK6.10 | Ordered independent transaction construction | `1591c76e2e5ddb027e5f5646c81aa8c505808ea2` |
| SDK6.11 | Exact fees and durable change | `13c86a5d624b026820107c0948b4087457a5f92a` |
| SDK6.12 | Independent Standard PQ authorization and signing | `e1ba7bcf152b64d9a7a35c0de5fc57e629d0ed76` |
| SDK6.13 | PSBT, watch preparation and offline signing | `2d5eb750921e8d961e0a83360d255eaa1f7dc170` |
| SDK6.14 | Explicit submission and original-only recovery | `d716f270b411607f554ec5fa0fb67936614c15d5` |
| SDK6.15 | Authenticated backups, portable records and rescanning | `d646b61b08b3fdf2e8b92d8efa77c333911e3e52` |
| SDK6.16 | Typed API, guides and executable examples | `8a79db3066e744d459e9b2b1df5457bd0e58dc28` |
| SDK6.17 | Integrated wallet qualification | `2e32d0a0ce1640ed2d6be6a06872498927da6333` |
| SDK6.18 | Final audit, inventories and synchronized receipt | `55a787cf2ece081a54d5437ac43991318d49d071`; completion lookup in [receipt](SDK6_18_ACCEPTANCE.json) |

Additional coherent checkpoints include SDK6.12 digest/storage foundations `292aab8` / `401a6e0`, saved SDK6.13 continuation `5eb7119`, and qualified SDK6.15 native recovery foundation `834241b9f419c246b5f65d6723f01d11af0b6b96`. The final acceptance commits contain subsequent focused corrections and complete evidence; partial checkpoints alone are not acceptance.

## Qualification results

- **465 distinct accumulated source tests and 465 fresh isolated installed-wheel tests passed; zero skipped.** Includes preserved SDK3/SDK4 RPC and exchange behavior. The initial source run passed 464/465; its deliberately isolated import child could not see an uninstalled package in the global interpreter. That one environment-dependent contract was retested successfully with the identical qualified wheel available to the child and the parent explicitly importing source. No SDK/test code was weakened. The [original failed attempt](SDK6_17_SOURCE_INITIAL_ATTEMPT.json), [final source result](SDK6_17_SOURCE_QUALIFICATION.json) and [installed result](SDK6_17_WHEEL_QUALIFICATION.json) remain separately recorded.
- **1,000 distinct generated transaction property cases**, executed in source and wheel and counted once, cover ordered recipients, repeated outputs, inputs, change and locktime. Other malformed-input, monetary, fee, PSBT, storage and lifecycle boundary cases are part of the accumulated suite.
- **88.03% measured Python line coverage**, 10,298 of 11,698 executable lines. Standard-library in-process measurement excludes child/live/native internals; this is neither branch coverage nor proof of correctness. Installed coverage independently produced the same measurement.
- Native **Debug 17, Release 17, ASan/UBSan/LSan 13**, plus **6 Python sanitized recovery tests**, passed. Final audit verifies the exact unchanged native source and installed artifact hashes. Native leak checks ran outside the ptrace sandbox with leak detection enabled; Python host initialization used the documented ASan/libstdc++ preload and disabled CPython-host leak detection. These environment requirements and initial attempts are retained in [native qualification](SDK6_15_NATIVE_PARTIAL_QUALIFICATION.json).
- SDK6.18 reran **3,840 historical checks across 16 suites**, all passed. **All 110 frozen specification hashes**, accepted SDK3/4/5 snapshots of **139/215/410 files**, and pinned Core source/binaries remain verified and unchanged.
- The final [audit](SDK6_18_FINAL_AUDIT.json) verifies **61 grouped requirements**, all **18** acceptance records, all **19 SDK6.17 A–S** integration checks, **628 current implementation files**, and **88 durable evidence files**. Explicit lifecycle exclusions avoid self-referential hashes; they do not exclude runtime, native, vendor, tests or integrator documentation from the current implementation inventory. Preserved failed/partial attempts are evidence, not additional passes.

The source, tests, package configuration and native implementation are byte-identical to SDK6.17 qualification. SDK6.18 reuses those results after hash and inventory verification; it does not repeat unchanged mining, million-record capacity benchmarks, full Python suites or native sanitizer builds.

## Actual Core and recovery evidence

Tests used owned disposable loopback-only regtest nodes, synthetic funds and test keys. No production wallet or external node was used. Core v1.0.4 commit `a2e485bfa85c621a9dbace3e6a587544ac3fafdd` provided public chain data, transaction validation and broadcasting; independent private custody and signing remained in libmercatura/SDK wallet storage.

Actual evidence includes independent address/derivation parity; funding and maturity; exact paginated UTXOs and balances; independent native Standard PQ signatures; multiple separate repeated recipient outputs; fees/change; offline PSBT signing without a running node; SDK/Core PSBT and finalization interoperability; explicit broadcasts and confirmations; concurrent reservation exclusion; interrupted writes/migrations; and process-termination/restart recovery. Exact Core `.pqseed` **144-byte** and `.pqkey` **160-byte** encoding/decoding and per-byte rejection parity were checked against unmodified Core translation units.

The final integrated workflow used authenticated restored custody, one actual Standard PQ transaction submission, an injected response loss **after Core accepted that original**, durable ambiguity/reservation holds, original-only reconciliation and one new confirmation block. Invalidate/reconsider tests exercised confirmation loss and recovery without recreation or resend. A public watch-only wallet matched exact accounting; Core wallets created/private provider material supplied: **zero**. The shared fixture ended at height **104** and is stopped.

Full wallet restoration authenticated both SQLite custody and required submission journal evidence. Bounded rollback and historical replay covered the retained 103-block fixture, with **854 processing steps in 41.661 seconds**; no new chain was mined for recovery. Old cursors cannot establish completeness without replay. Offline custody readiness remains explicitly distinct from online recovery/spendability. Trusted external issuance highwaters and financial reconciliation evidence are required; a seed-only backup is not full metadata or imported-key recovery.

Mixed Standard PQ/MercaWeave **destinations** were qualified with a Standard PQ signed candidate. Default pinned regtest leaves MercaWeave inactive and correctly rejects it before broadcasting. The **same retained signed bytes** passed Core `testmempoolaccept` in a separate supported `mercaweave_height=0` regtest clone using the existing chain. That clone performed **zero signatures, broadcasts or mined blocks** and is stopped. This is policy validation, not an additional confirmed mixed transaction or independent MercaWeave spending. Frozen defaults and Core code/binaries were not changed.

The synthetic mixed candidate intentionally remains `SIGNED_NOT_SUBMITTED`, with permanent reservation and signed evidence. It must not be automatically submitted, recreated or re-signed. Original SDK6.12, SDK6.13 and final repeated-recipient payments are confirmed. See [live integration](SDK6_17_LIVE_QUALIFICATION.json), [activation-profile evidence](SDK6_17_MERCAWEAVE_DESTINATION.json), and [recovery replay](SDK6_15_LIVE_QUALIFICATION.json).

## Dependencies, native ABI and packaging

- Python requires **3.10+**; measured host CPython3.10. **Zero mandatory third-party Python runtime dependencies**. Core-backed RPC remains available when the native library is absent; no automatic replacement of Core wallet signing occurs.
- Qualified native platform: **Linux x86-64, GCC11.4, glibc2.35**. Windows, macOS and ARM64 remain unqualified. ABI **1.0 / 65536**, capability mask **511**, **47 reviewed C exports**, **11 exact installed native entries**. No production test-only exports, internal C++ ABI, unprefixed Argon2/sodium definitions or secret-bearing diagnostic interfaces were found in the accepted inventories.
- ML-DSA-65 retains mldsa-native v2.0.0 commit `834a90d5e846ffa1e1611bd24e160bb2e9b86d35`, parameter set65/core-only configuration and qualified Core-compatible primitives.
- Owner-approved libsodium1.0.22 commit `77e1ce5d6dee871c49ef211222ba18ef0c486bda` is used only for qualified XChaCha20-Poly1305/support; Argon2 reference20190702 commit `62358ba2123abd17fccf2a108a301d4b52c01a7c` supplies Argon2id1.3 with the full **32-byte salt**. Pins, provenance, upstream reference vectors, authentication failures, cleanup, advisories/licensing qualification and private namespaces are preserved. **105 exact wallet vendor files, zero source edits**. ISC/Apache-2.0 selections and Core/ML-DSA/SDK attribution are retained.
- Encryption profile remains Argon2id memory **65,536 KiB**, iterations **3**, lanes **4** with one worker thread; key32/nonce24/tag16, secure OS randomness and bounded untrusted parameters. No salt truncation, substitute mnemonic, insecure fallback or cryptographic algorithm was introduced.
- Fresh restricted wheel: **84 exact entries**, SHA-256 `5858427933955dabefc7a3f96fda36a75e0526676b5eabef4796523874a613c5`; modified, unexpected and duplicate contents rejected. Seven existing pinned build/development dependencies had **494 RECORD files and 21 license digests** checked. Native artifacts remain separately installed and explicitly loaded.
- Builder remains setuptools84.2.1 under SDK3-BUILD-001 restrictions: explicit packages, `include-package-data=false`, approved data only, exact inventories, hash-pinned isolated local build and provenance/content checks. The inherited builder-description text mentioning an older46-file inventory is historical; **84** is the actual reviewed current wheel inventory. No dependency upgrade, source-distribution qualification, public package publication or stable release is claimed.

See [native artifacts](SDK6_RECOVERY_NATIVE_ARTIFACTS.json), [ABI contract](SDK6_CURRENT_ABI.json), [dependency manifest](SDK6_WALLET_DEPENDENCY_MANIFEST.json), [current maintenance register](SDK6_MAINTENANCE_REGISTER.json) and [compatibility matrix](../../wallet/COMPATIBILITY.json).

## Safety findings and deferred maintenance

No unresolved SDK6 CRITICAL/HIGH finding remains. `SDK6-DEP-001` and `SDK6-DEP-002` were resolved by qualified approved dependencies and private namespaces. **SDK6-RECOVERY-001**, a HIGH development correctness defect in an unaccepted restore draft, was fixed before SDK6.15 acceptance: resetting address flags without rewinding an old chain cursor could overstate historical completeness. Qualified bounded rollback/replay, detached-chain uncertainty holds, full live replay, source/wheel regressions and explicit financial recovery evidence replaced that draft. Invalidated initial evidence is retained; no accepted implementation relied on it.

Four inherited maintenance matters remain tracked:

1. **SDK3-BUILD-001 — mitigated MEDIUM/open.** Reported setuptools Unicode-normalization matching issue; restricted local builds only. Permanent closure needs a verified upstream correction qualified for both `build_py.exclude_data_files` and `discovery._Filter`, plus separate source-distribution review.
2. **Coinbase maturity — deferred Core policy audit.** Candidate-block consensus eligibility100 confirmations; normal/default wallet selection101. A separately authorized future Core change requires a joint Core/SDK compatibility audit and explicit baseline revision.
3. **Repeated-destination Core RPC restriction.** The RPC `ParseOutputs` destination-uniqueness check remains; this is not a consensus rule. Qualified SDK4 ordered construction and independent SDK6 raw/PSBT construction preserve separate outputs. The SDK alternative is resolved; Core interface maintenance remains deferred.
4. **SDK4-HISTORY-001 — owner-approved deferred Core RPC limitation.** SDK processing is bounded and resumable, but cannot guarantee internal Core wallet-history allocations. Future Core changes require SDK integration, resource/reconciliation regression tests and joint compatibility qualification. Do not claim unrestricted production scalability.

SDK4-STORAGE-001 remains resolved under its accepted SDK4.17 evidence, not reopened by SDK6. The transaction-byte correction `44a2deb` and confirmed **101,012-byte** transaction evidence remain intact. Bytes, conventional weight, full-byte fee size, verification cost and database record counts remain separate measures. No old capacity benchmark was repeated.

## Documentation and production disposition

Nine wallet guides cover lifecycle/encryption/addresses, public providers/balances, exact payments, offline PSBT, submission recovery, backups/rescanning, security/errors and API reference. **86 typed API entries, 59 links and Python snippets** are validated. Three safe executable examples plus one real-native/modeled-provider payment helper contract passed against source and the fresh installed package; those examples are not mislabeled as live Core tests. Every relevant guide has tailored Standard PQ/MercaWeave grouping, size/fee/congestion, eligibility, custody/recovery and SDK7-boundary guidance with comprehensive links. No unfinished SDK7 interface is presented as implemented.

Production restrictions remain explicit: independently trusted/available Core data; fail-closed incomplete/pruned history and resource-budget exhaustion; one active financial restored copy; externally verified backup freshness/issuance and financial state; durable reservations/submission evidence; explicit authorization; no blind mutation retry, automatic recreation or distributed exactly-once claim. Monetary accounting uses integer base units, **1 MCA = 100 units**. SDK4's ordinary **24-confirmation** settlement default is preserved and is neither consensus maturity nor finality.

SQLite indexed keyset pages and per-operation budgets bound SDK work without arbitrary lifetime record ceilings. Full backups default to64KiB chunks,128-page copy steps,1GiB snapshot budget,120-second deadline and64MiB free-space reserve; operators can explicitly configure approved larger budgets. These limits are operation budgets, not lifetime database capacity. No archival subsystem, additional backend, independent consensus client or general unlimited scalability claim is provided. Host compromise, Python plaintext export lifetime, OS memory locking and physical storage failures retain the documented limits.

An independent cryptographic/security review, applicable production/release hardening from later SDK phases, deployment-specific capacity/recovery qualification and separate distribution approval remain necessary before unrestricted production use. No public network financial operation, release tag, GitHub push or Core modification occurred.

## Repository checkpoint and owner handoff

Authoritative repository: `https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK`, branch `main`. The final [receipt](SDK6_18_ACCEPTANCE.json) records the audit commit and synchronization procedure; the final response reports exact completion HEAD after verifying a clean tree and equality with both `origin/main` and authoritative remote `main`.

The [current checkpoint](SDK6_CHECKPOINT.md) and [resume state](SDK6_RESUME_STATE.json) end at **STOP_FOR_SDK6_OWNER_ACCEPTANCE**. All owned test nodes are stopped; no unfinished qualification job is counted. Retain synthetic fixtures and the known unsubmitted candidate as audit evidence. No additional SDK6 financial test is required absent a newly identified material defect.

SDK7 has a reusable native/provider/storage/transaction/PSBT/recovery foundation and documented extension boundaries. Complete independent MercaWeave derivation, group management, grouped input authorization, group-aware selection, grouped PSBT and group recovery are **not implemented**. Begin none of that work without the next owner-approved work order.
