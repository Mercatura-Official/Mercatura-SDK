# SDK7 final qualification report

All 18 subphases and 62 grouped requirements are qualified. Final acceptance is conditional on clean authoritative synchronization of the containing final commit. The persistent `.qualification/FINAL_SYNC_RECEIPT.json` records the actual final commit and remote verification; after that receipt SDK7 is **100%**, overall SDK **72%**. Project-owner acceptance remains pending. Stop here; SDK8 has not begun.

## Scope and implementation order

The approved SDK7_MASTER_WORK_ORDER.md, frozen specifications and SDK7_ARCHITECTURE.md remain authoritative. Storage 7.5 preceded dependent lifecycle work; recovery 7.15 preceded final 7.12 acceptance as approved. Existing opaque native custody, encrypted SQLite, providers, financial authorization/reservation/evidence, PSBT, recovery and submission journal were extended. No replacement wallet engine, mandatory Python runtime dependency, Core change or public release was introduced.

| Phase | Acceptance commit | Result |
|---|---|---|
| SDK7.1 — Baseline and architecture | a892430a2d9a | Qualified |
| SDK7.2 — Native MercaWeave cryptographic parity | 271e05e9c923 | Qualified |
| SDK7.3 — Group creation and lifecycle | f0e59cd622e7 | Qualified |
| SDK7.4 — Independent address generation | 40afb7c033f1 | Qualified |
| SDK7.5 — Wallet storage and group persistence | 89d38230e222 | Qualified |
| SDK7.6 — Group discovery and balances | 7e702dc0145d | Qualified |
| SDK7.7 — Group-aware coin selection | b7967dd4da98 | Qualified |
| SDK7.8 — Independent transaction construction | 400f3bf07d70 | Qualified |
| SDK7.9 — Fee and transaction-size optimization | 77d32675a1da | Qualified |
| SDK7.10 — Grouped transaction signing | c04ac9cbbdce | Qualified |
| SDK7.11 — Mixed Standard PQ/MercaWeave transactions | 3129a22b0f29 | Qualified |
| SDK7.12 — PSBT and offline signing | 540a8e076742 | Qualified |
| SDK7.13 — Submission and reconciliation | d077f575eeae | Qualified |
| SDK7.14 — Group consolidation and management | 8387fe2bd059 | Qualified |
| SDK7.15 — Backup restoration and recovery | 8520357e4471 | Qualified |
| SDK7.16 — Developer documentation and examples | faebb6044672 | Qualified |
| SDK7.17 — Integrated qualification | e52ddfb644d0 | Qualified |
| SDK7.18 — Final audit and acceptance | Containing final commit | Qualified |

SDK7.15 additionally requires the separately synchronized correction **3f3e8f614994467a26cc5a414a9d2f1644302788**. SDK7.17 preparation was f125de11b9e038b6a36a7130cd9163ec906a64f3. The machine acceptance records and traceability identify every requirement and its evidence; the final phase commit is the commit containing this report, with its exact hash recorded by the synchronization receipt.

## Qualification results

- **596 distinct current source and 596 fresh installed-wheel cases**, zero skips, by an explicitly documented composite: each complete 595-case run had 594 passes and one migration-fixture error; 12 affected cases were replaced by 13 qualified current key/migration/resource cases, retaining 583 unchanged cases. The original full reports remain FAIL and are not described as standalone passing runs. All 92 runtime module hashes match both full runs, the fresh supplement and current source.
- **2,000 distinct generated cases**: 1,000 inherited ordered-wire and 1,000 new group/container/resource/fee cases. Repeated source, wheel and sanitizer executions are counted once. Invalid unsigned generated containers are not claimed as authorized financial spends.
- Supporting measured Python line coverage: **89.45%**, from the complete run with one fixture error and unchanged runtime; no branch, child-process, native or correctness certification claim.
- **3,840 historical checks in 16 suites**, frozen **110** hashes, prior snapshots **139/215/410/628**, and pinned Core source/binary integrity pass. Unchanged historical evidence is reused after input verification.
- **Seven actual Core-confirmed spends**, including single group, multiple groups, Standard/group mixed, Standard-only compatibility, Core PSBT interoperability, original-only ambiguous submission/reorganization and consolidation. Synthetic initial 2,000 units less 63 actual fees leaves **1,937 units**.
- Journal-backed authenticated live restoration previously replayed **112 blocks**, preserving **129 addresses, seven signed originals and two submission intents**, exact 1,937-unit balance, and original-only reconciliation. These Git-preserved completed reports are reused; no new live restoration, mining, transaction recreation or broadcast occurred during restart recovery.
- **11 exact native artifacts, 48 versioned exports**, ABI 65536 and capabilities 1023 verified. Unchanged production native evidence: Debug18/Release18/sanitizers14/Python sanitized4. Changed optional Core test-oracle evidence: sanitized smoke1 plus16 cases passed. No sanitizer was disabled to obtain acceptance.
- Wheel **99 exact entries**, content/identity/license checks and rejection of modified/unexpected/duplicate entries. Zero mandatory Python runtime dependencies. **105** unchanged vendored wallet dependency files, **seven** pinned development packages, **494 RECORD files and 21 license files** verified. Approved Core/ML-DSA inputs unchanged.
- **102 SDK7 API entries, 14 role-specific guides, 75 links**, plus maintained **86 legacy APIs, 11 wallet guides, 83 links**, and source/installed executable offline examples. Exact callable/source inventory checks pass.

## Retirement correction and migration investigation

SDK7-RECOVERY-001 provides explicit monotonic restoration of the original known retirement operation before metadata attestation. It is idempotent for the exact original operation, rejects conflicting/pinned mutations, preserves custody and recovery holds, and issues no new address. The focused regression and full source/wheel coverage qualified it separately; SDK7.15 acceptance is restored only with that corrective commit and affected passing gates.

The migration error was investigated rather than presumed: the pre-correction test patched the trusted final SCHEMA constant with INVALID SQL. The versioned migration uses SCHEMA_V14 and migrate_addresses, so the invalid constant reaches canonical schema-name parsing and produces IndexError instead of executing SQL. Restart investigation reproduced this exact failure. The corrected test injects marker DDL followed by invalid SQL within the actual migration transaction, checks original user_version1 and marker rollback, then successfully reopens. Production migration/default budgets were unchanged.

Restart requalification passed seven source recovery cases, SQL rollback, explicit controlled startup contention, and the unchanged eight-worker reservation test; seven fresh installed-wheel recovery cases passed. The reservation case initially exhausted its default budget during overlapping qualification and passed alone on the host in1.879s with no worker reduction/timeout increase. Initial missing SDK7_NATIVE_LIBRARY setup errors and audit-harness key error are retained as failed attempts, not passing evidence.

## Restart evidence and persistent storage

The local checkpoint was newer than the owner's last reported state. Corrective commit3f3e8f6 was already present at the authoritative remote. All preserved uncommitted changes were recovered and reviewed. Fetch access needed no new token; push authentication required restoration of the expired pre-restart credential cache.

The old `/tmp` raw logs, disposable activated regtest wallet/journal/chain and optional oracle binaries did **not** survive, and there is no known backup. They have not been recovered. Completed structured reports survive in Git; their runtime, native, test and protocol inputs remain independently hash-verifiable, including the separately committed test adjustment. The owner explicitly authorized this evidence reuse. Missing raw-log hashes alone are not treated as verification of missing files. Accepted live outcomes are attributed to preserved reports, not to a fresh inspection of the deleted wallet. No old transaction/identity was reconstructed from report metadata.

All new important logs, disposable fixtures and continuation checkpoints use persistent Git-ignored project `.qualification/`; retain that directory across restarts. SDK7_RESTART_QUALIFICATION.json inventories the new evidence and discloses the original loss. The current inventories contain **698 implementation files and 83 evidence files**. Exact implementation/evidence inventories exclude only explicitly listed mutable lifecycle records to avoid recursive hashes. No owned node or qualification job remains running at completion; no unrelated resources were removed.

## Findings and deployment limits

No unresolved SDK7 HIGH or CRITICAL finding. SDK7-RECOVERY-001 is resolved. Four inherited maintenance matters remain explicit:

1. SDK3-BUILD-001: pinned builder mitigations and exact inventories; restricted builds only, no unrestricted/public/source-distribution approval.
2. Repeated destinations: independent ordered raw/PSBT alternative is qualified; the legacy Core RPC constructor restriction remains.
3. Core maturity: default wallet selection101 confirmations versus consensus candidate100; separate later Core/SDK compatibility review required.
4. SDK4-HISTORY-001: bounded SDK traversal does not bound Core-internal RPC allocation/work; deferred Core maintenance remains outside SDK7.

Qualification covers controlled Linux x86-64/GCC11.4/glibc2.35 development workflows. It does not establish unrestricted production capacity, other platforms, independent cryptographic audit, physical airgap certification, public stable release or source-distribution approval. Core portable group format is bounded to4,096 records; full encrypted backups retain complete SDK history. SQLite startup/concurrent operations can exhaust explicit resource budgets and fail closed; no unrestricted concurrency SLA is claimed. Independent primitives do not constitute a complete independently custodied exchange/processor/pool/indexing service. See SDK7_COMPATIBILITY_MATRIX.json and SDK7_MAINTENANCE_REGISTER.json.

## Final verification

Run ` .venv/bin/python scripts/sdk7_completion_validate.py ` to verify baseline, all62 traceability entries, exact runtime/package/native/dependency/doc and evidence inventories. Final synchronization must confirm clean main, identical HEAD/origin/main and direct self-hosted refs/heads/main, with no force push. The final receipt is persistent and contains actual verification, not a self-referential placeholder commit hash. Owner acceptance follows synchronization; SDK8 remains unstarted.
