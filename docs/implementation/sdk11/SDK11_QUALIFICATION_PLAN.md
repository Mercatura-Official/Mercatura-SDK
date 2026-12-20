# SDK11 qualification plan

The owner accepted SDK10 at `61b72aedec16386d680207325967587403a147b8` and authorized SDK11.1 through SDK11.12. The SDK11 baseline retains SDK `1.0.0-dev` and Mercatura Core `1.0.4` at `a2e485bfa85c621a9dbace3e6a587544ac3fafdd`.

[Baseline verification](SDK11_1_QUALIFICATION.json) records the direct origin check, verified inputs and baseline environment. The [frozen deferred register](../../../specifications/SDK_DEFERRED_REQUIREMENTS.json) assigns platform and language qualification, independent native binary provenance, and security qualification to SDK11 under DEF-021 through DEF-023. DEF-024 through DEF-027 remain SDK12 release obligations. DEF-028 through DEF-030 remain separately scoped future work.

## Qualification matrix

| Subphase | Weight | Cumulative | Qualification evidence required |
| --- | ---: | ---: | --- |
| SDK11.1 | 5% | 5% | Local, fetched and directly queried Git heads, accepted input hashes, evidence integrity and environment |
| SDK11.2 | 7% | 12% | Frozen requirements and deferred dispositions mapped to binding evidence and remaining gates |
| SDK11.3 | 9% | 21% | Dependency roles, exact installed and shipped inputs, provenance, license review and authoritative advisory dispositions |
| SDK11.4 | 12% | 33% | Isolated production builds, artifact inventory and comparison, exposed ABI, runtime dependencies and hardening |
| SDK11.5 | 10% | 43% | Defensive implementation review, known answers, authorization failure, key handling, resource lifetimes and applicable sanitizer evidence |
| SDK11.6 | 12% | 55% | Custody, watch-only, approved signing, recovery, database and filesystem behavior through interruption |
| SDK11.7 | 8% | 63% | Verified RPC connection identity, parsing and resource limits, chain evidence, and ambiguous dispatch against owned fixtures |
| SDK11.8 | 12% | 75% | Exact exchange and merchant accounting, durable claims and reconciliation, reorgs, and notification authentication |
| SDK11.9 | 8% | 83% | Observable cross-language behavior, bidirectional formats and independent package consumers |
| SDK11.10 | 10% | 93% | Runtime and build evidence by platform, toolchain and capability |
| SDK11.11 | 5% | 98% | Consolidated source and installed executions with current frozen inputs, regression evidence and findings closure |
| SDK11.12 | 2% | 100% | Final integrity and clean-tree checks, process cleanup, direct origin synchronization and persistent continuation |

Linux x86-64, Windows x86-64 and macOS ARM64 are primary targets. Linux ARM64 and macOS x86-64 are compatibility targets. Each result requires applicable runtime evidence for the claimed capability. Record WSL, cross-compilation, emulation and native runtime executions separately. Retain open primary-platform gates when the required scope is unavailable.

## Evidence reuse

For each reused result verify the original evidence, source and test inputs, library and ABI, relevant dependency and compiler/runtime identities, expected result and configuration. Include the pinned Core binary and owned fixture identity where applicable. A hash match authenticates the recorded bytes relative to the accepted commit. Gate disposition also requires reviewing the recorded execution and its scope.

Rerun affected tests when inputs or assumptions differ. Retain failed and interrupted attempts. Count distinct case identities separately from executions. Keep private records in the existing ignored qualification tree and preserve accepted historical records in place.

## Findings

The [finding register](SDK11_FINDINGS_REGISTER.json) carries forward the eight inherited matters. Treat mitigation as pending SDK11 review until its evidence is verified. Record new findings with impact, severity, conditions, mitigation or correction, verification and release disposition. Isolate corrective changes, rerun affected gates and update traceability. Unresolved high and critical findings block the affected release scope. Medium findings require a verified mitigation and an explicit release restriction or owner disposition.
