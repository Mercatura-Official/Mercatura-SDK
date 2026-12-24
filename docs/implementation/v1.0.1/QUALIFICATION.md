# SDK 1.0.1 local release qualification

**Verdict: CONDITIONAL GO for the documented Linux x86-64 and limited Windows C / Go RPC scope.** All mandatory checks in this local campaign passed after the classified fixes and reruns. Retain the exclusions below; broader platform or optional historical live-fixture claims require their own qualification. No push, tag, release creation, upload or signing was performed. The founder writes the release notes and controls publication.

## Exact inputs and local state

The original SDK repository was clean on `v1.0.1` at `da28ae01335917c8a424a90bbbc2791a8d8d09f7`, with `origin` pointing to `https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK`. It remains unchanged. Work used an independent local clone on `release-preparation/sdk-v1.0.1` inside the writable Core workspace.

The package source commit is **`20cd34db2cbb1b8f3b36f87cc6c3cd9064e065c4`**. The later handoff commit adds documentation and evidence summaries; it does not change packaged runtime implementation. Packages were built twice from that exact source commit and all five artifacts matched byte for byte.

The Core production reference is **v1.0.5, `d5fdf07a8d4e984533f267ae2212fe5a034e7919`**. The locally retained Core tag resolves to that commit. The later Core README commit is not used as production source. The final packaged Linux daemon, not the earlier remediation binary, was verified by SHA-256 before each owned regtest. See [CORE_REFERENCE.json](CORE_REFERENCE.json).

Frozen specifications, historical attribution records and persisted network / financial scopes retain the original Core 1.0.4 reference. They were checked without rewriting their historical identities. Core production source, release tags, existing worktrees, running infrastructure and the original SDK qualification artifacts were preserved.

## Completed work

- Retained and requalified the 1.0.1 maintenance changes: exact Core version admission, canonical Python MercaWeave exports, named retirement grammars, restricted wheel inputs and bounded private-broadcast models in Python, TypeScript and Go.
- Set native library reporting and versioned filenames to 1.0.1 with ABI 65536 unchanged. Updated Go's default qualified native-library digest and the release builder's versioned-library inventory.
- Corrected the TypeScript native adapter's version gate to accept 1.0.1 while retaining the reviewed legacy versions.
- Added consistent rejection of empty or oversized private continuation cursors and nonterminal pages without progress. Added regression tests in all three bindings.
- Added final-Core local integration and language probes. Installed example qualification accepts an explicit reviewed Core binary reference while retaining the historical default.
- Updated the README, changelog, compatibility / installation / first-connection guidance and current distribution inventory. No dependency upgrade or consensus modification was introduced.

## Qualification totals

| Lane | Final result |
| --- | --- |
| Python | **806 passed**, 116 discovered modules, including the 1,000-transition merchant accounting model. Three environment-dependent modules and two long modules were rerun; the final private/model/client checks also passed. |
| TypeScript, Node 22.24.0 | **530 distinct test descriptions passed** across the full run and affected-file / final RPC reruns. The initial failed storage module load was replaced by its 60 passing tests. |
| Node 24.24.0 | **55 passed**: native adapter, RPC/TLS and private-broadcast parsing. This is not a fresh full Node 24 financial-suite claim. |
| Go, Linux | **1,242 passing test/subtest/seed results**, **329 passing top-level tests**, **28 explicit top-level skips**, **0 unresolved failures**. Latest conclusive results are aggregated across the full suite and targeted reruns. |
| Go race detector | **4 passed**: competing exchange workers, refund ambiguity, authenticated webhook deduplication and event replay. |
| Native C/C++ | **18 passed**, including the final-production-Core source parity oracle. |
| ASan / UBSan / LSan | **14 passed** without disabling checks. Three Python ctypes drivers use the production library in the ordinary native suite, rather than loading an instrumented library into uninstrumented Python. |
| Native Windows x64 | **2 C consumers passed** with the candidate DLL, including ML-DSA-65 sign/verify. Final cgo-disabled Go RPC binary: **28 top-level passes, 1 owned-live-fixture skip**. |
| Schemas and vectors | **21 metaschemas**, **124 error instances**, **7 method instances**, **192 RPC vectors in 18 categories** passed. Generated protocol/error/RPC registries and **110 frozen reference digests** passed. |
| Final Core live integration | **11 named checks passed** on an isolated, network-disabled local regtest: method discovery, 99-to-100 maturity, repeated outputs, signed raw/PSBT workflows, history/accounting, all-language private pages and stale-cursor rejection. |
| Native SDK transaction | A key generated and held by the packaged SDK signed an independent ML-DSA-65 transaction. Final Core accepted it, rejected a corrupted signature and confirmed the original transaction; mempool / confirmation reconciliation passed. Core did not sign this spend. |
| Packaging and examples | **5 packages built twice identically**; **39 installed-consumer/example logs** passed across clean Python, Node, Go and native consumers, including an owned wallet-disabled final-Core node. |
| Dependencies / attribution | **7 Python build/test dependency versions**, **494 installed RECORD files**, **21 license digests**, **110 mldsa-native files**, **15 Core subset files**, **105 adopted wallet dependency files** verified. Exact wheel payload / metadata / licenses and native namespace checks passed. |

These are final resolved results, not an assertion that every first attempt passed. [FAILED_ATTEMPTS.json](FAILED_ATTEMPTS.json) classifies the product defect, missing or expired fixtures, sandbox restrictions, initial harness mistakes and timing failures. Raw logs, including failed attempts, remain under `/home/gwestcot/projects/mercatura/work/sdk-v1.0.1-evidence`. The per-test Go and Node ledgers are retained there. [QUALIFICATION.json](QUALIFICATION.json) lists every remaining Go skip.

The fixed-deadline exchange crash test passed both original stages in isolation; no assertion or deadline was weakened. The long Python merchant modules passed in 453.543 seconds after their initial 180-second budgets expired. TLS certificate expiry was corrected only in disposable test fixtures. LeakSanitizer's sandbox ptrace failure was resolved by giving the local test the required execution facilities.

## Boundaries and remaining limitations

1. Use **ordered construction → funding → PSBT conversion → processing** for repeated destinations. Generic SDK constructors retain their Core 1.0.4 compatibility guard and reject duplicate destinations. Payments remain separate positional outputs. Core 1.0.5 also supports repeated destinations in its own ordered raw, PSBT and wallet `send` RPCs. Positional fee-subtraction selectors remain necessary for ambiguous repeated destinations.
2. Core-backed coinbase selection follows observed eligibility: 100 confirmations in Core 1.0.5. Independent custody and exchange settlement keep the conservative **101-confirmation** guard.
3. Private inspection describes a node-local queue, not mempool acceptance, peer propagation or confirmation. Follow opaque cursors; restart on `-8` expiry. `-38` is an inspection budget / reservation error. `-37` is submission admission rejection, not authorization for automatic financial retry. The final live campaign exercised paging and expiry; it did not claim live queue-capacity saturation or real Tor/I2P propagation.
4. `listtransactions` response construction is page-bounded; deep offsets still scan preceding history and `listsinceblock` retains its existing traversal. There is no invented history-streaming RPC. Missing / pruned evidence, incomplete accounting and incomplete histories keep financial readiness closed.
5. The 28 Go skips are explicit optional external-fixture / reverse-interchange / historical group-archive / rich live-controller contexts and child-process entrypoints. They are not counted as passes. Several changed RPC and transaction requirements are instead exercised by the new final-Core harness; this campaign does not claim all older fixture-specific scenarios were rerun on Core 1.0.5. Historical vector bytes and their original native-library digest were preserved.
6. Python source distributions remain unqualified. Windows independent custody, SQLite financial workflows, Go native bindings and Python / TypeScript runtimes remain unsupported. Linux ARM64 / macOS have only their historical build evidence; macOS ARM64 native support remains excluded. Concurrent cross-language writers to a live SQLite database remain outside qualified scope.
7. Inherited external Node 24/OpenSSL process-exit allocation and SQLite WAL observations remain documented in the historical records. This release does not claim those upstream findings are repaired. Full Node 24 financial and additional platform qualification require separate runs.
8. The local candidate is **unsigned**. SHA-256 verifies bytes; publisher authentication and any signing belong to the founder's manual release process.

## Artifacts, instructions and evidence

The five payloads and their byte counts / SHA-256 hashes are in [ARTIFACTS.json](ARTIFACTS.json). The prepared local bundle is `/home/gwestcot/projects/mercatura/release-artifacts/sdk-v1.0.1-local`. It contains the packages, current notices, license, provenance, inventory and checksums. See [DISTRIBUTION-NOTICES.md](DISTRIBUTION-NOTICES.md) and [PUBLICATION-CHECKLIST.md](PUBLICATION-CHECKLIST.md).

Reproduce the Core integration with `scripts/sdk_v101_core_qualify.py --help`; it requires the final packaged Core binaries, a new private output directory and explicit Node / Go paths. Set `PYTHONPATH=sdk/python/src`, an offline writable Go cache and the qualified toolchains. Its mining is local only and must not run on hosted CI. The independent native-signature harness and exact invocations remain with the local evidence. All owned Core processes were stopped.
