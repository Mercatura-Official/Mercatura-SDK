# SDK5 production-readiness disposition

SDK5 completes the approved native primitive and initial Python integration scope
on Linux x86-64. It does not grant unrestricted production, stable SDK, package
publication, source-distribution approval, independent security audit or certification.
SDK6 and complete independent wallet/transaction authorization workflows are absent.

Before a production native custody/integration release:

- Obtain the independent security review and deployment-specific controls required
  by SDK11/release policy. Qualify host access, locked-memory policy, process dumps,
  caller-managed secret copies, backup media, recovery and operational permissions.
- Complete SDK12/intended-release artifact signing, authenticated provenance,
  reproducibility scope, dependency/license review, source distributions and approved
  platform/Python/system-runtime matrix. Local checksums alone are not authenticated
  public release provenance. Windows/macOS/ARM64 and other Python versions were not
  qualified here; Clang14 Core-source oracle remains GCC-only.
- Preserve SDK3-BUILD-001 restricted offline build controls. Setuptools84.2.1 remains
  pinned. No verified released replacement is qualified; permanent closure must
  cover both build_py.exclude_data_files and discovery._Filter, plus separate sdist
  acceptance. Exact current Python wheel inventory is54 files, not the historical32
  or52. Native local installation contains8 entries and34 shared C API exports.
- Preserve all SDK4 exchange deployment restrictions, durable financial authorization,
  at-least-once ledger contracts, no automatic financial retries and unresolved-operation
  holds. Native primitives are never automatically substituted for Core wallet signing.
- Retain Core1.0.4 maturity100 consensus/101 wallet-selection distinction, legacy
  repeated-destination RPC restriction with the qualified SDK4 ordered alternative,
  and deferred internal wallet-history RPC resource limitation. Owner defers Core
  modifications until the entire SDK is complete. Any later correction requires
  joint Core/SDK integration, compatibility, security and regression qualification.
  SDK-side bounds do not claim bounded Core internals or unrestricted scalability.

## MercaWeave release review for native custody operators

Eligible grouped post-quantum inputs can reduce signature overhead, transaction
size, fees, block-space use and congestion pressure. Native derivation/nonce and
commitment support is not a complete group wallet or proof of grouping eligibility.
Keep current UTXO selection, batching and consolidation on qualified Core-backed
workflows, with explicit authorization and measured economics. Preserve seed,
network, group/issuance metadata and recovery readiness before distribution;
compression never overrides custody safeguards. See the
[native custody guide](../../native/KEY_MANAGEMENT.md),
[comprehensive MercaWeave specification](../../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md)
and [SDK4 production disposition](../sdk4/SDK4_PRODUCTION_READINESS.md).
