# SDK3 completion report — development implementation baseline

SDK3.1–SDK3.16 implementation and qualification are complete, conditional on final
containing-commit push/equality verification. Final official project-owner acceptance
is pending. No SDK4 work, package publication or stable release tag is authorized by
this report. SDK3 weighted completion is **100%**; overall SDK planning completion is
**25%** (SDK1/SDK2 15% plus SDK3 10%). These are planning estimates, not production
readiness measurements.

## Completed subphases and commits

| Subphase | Implemented scope | Implementation commit |
|---|---|---|
| SDK3.1 | Python package foundation | `b15ede8a71e60e6640b5dff3fbaaa81b51c97295` |
| SDK3.2 | network and protocol constants | `edcf1b7a9900ac253e90577ccf0b69fff21fcf2c` |
| SDK3.3 | exact monetary arithmetic | `ce25f6eb0c505f74638b7a1e0a5368ed8d035c1a` |
| SDK3.4 | structured errors | `8fc0ed6e8477c182bcfdddc274aa38d1fdec7d60` |
| SDK3.5 | bounded JSON-RPC codec | `7722379c9a133ef567451fa1b911d4211111223f` |
| SDK3.6 | RPC authentication and endpoint configuration | `38b5c14a4c71fb95495ffba58626f1fc6aedd6f7` |
| SDK3.7 | bounded HTTP transport | `0ef75368c524037126b0a16f077008fd4b6ba6a5` |
| SDK3.8 | verified RPC client and execution safety | `ca9ca1ba63385fac2916de8406825bd5ddc1cf5b` |
| SDK3.9 | typed RPC metadata and response models | `bd4556b4ab3760685c1471820faa96a2cc46ccfc` |
| SDK3.10 | blockchain inspection and synchronization interfaces | `f32c1593b79280b4f1ac4282933c2b5aaa41db32` |
| SDK3.11 | native addresses and source-aware UTXO interfaces | `aa1196334a73ce4f38e2232396e21d0069d7b5c4` |
| SDK3.12 | controlled transaction lifecycle and durable submission evidence | `b301b79270d5300009bd5efb31ac11cfbf4901c4` |
| SDK3.13 | explicit Core wallet interfaces and durable recovery gates | `6eb7fb84e51243a4fb6e3d8c1a01b2a70385a550` |
| SDK3.14 | durable polling events and bounded reorganization reconciliation | `7561b4521f2dcd2f14585e17e6faa23f88f821ee` |
| SDK3.15 | integrated Python RPC foundation and financial fault recovery | `231c1ca5a69a2cd992d6388e50532ebc644e9ccf` |
| SDK3.16 | Final audit, traceability, guides/examples, versioned snapshot and final qualification | Containing SDK3.16 commit; resolve with the completion validator |

The report/manifest cannot embed their own containing commit hash. Run
`python scripts/sdk3_completion_validate.py` to resolve and validate the exact
historical SDK3.16 snapshot commit. The final owner-facing execution report records
that hash and verified remote equality. Snapshot semantics allow future legitimate
working-file changes; no mutable implementation file is frozen forever.

## Corrective commits and findings

- `ddfc1a5e02fd8e48111c8f257ecbec67f2ad931c` — SDK3-RPC-001 HIGH correction: prevent implicit HTTP reconnect bypass.
- `68621211a7fe4b58ad85ca766f5aac5b20aa0083` — Verified SDK3-RPC-001 resolution checkpoint.
- `f7dfd46e06f52c0b38191227519b9b1aead079e7` — SDK3-NET-002 HIGH correction: expected signet challenge on every connection.
- `75d2d1bdbaacca5e3fa6cd7ecfd07db46ae11ee6` — Verified SDK3-NET-002 resolution checkpoint.
- `c8859aa4cfde1a8b70dfc1e0324412e1447dbce1` — SDK3-GIT-AUTH-003 operational resolution and SDK3.12 acceptance restoration.

Both HIGH findings remain RESOLVED with regression coverage; no critical/high/unknown
finding is accepted or waived. MEDIUM SDK3-BUILD-001 retains restricted local-build
use, explicit package/data configuration and the exact 32-file wheel check. Existing
TLS/SQLite qualification and limitations are preserved. The authentication blocker is
resolved; no credential values were printed, committed or searched from unrelated files.

## Final qualification evidence

- Accumulated implementation units: **88 passed**, zero errors/failures/skips.
- Fresh wheel-only isolated venv: the **same 88 tests passed**, without build/test/runtime packages installed; no double-counting as unique tests.
- Generated properties: **4 properties × 1000 cases = 4000** deterministic cases, standard-library generation.
- Integration: **8 isolated scenario scripts**, covering eight typed observations, blockchain, 100/101 maturity/UTXOs, Standard PQ and MercaWeave raw/PSBT flows, encrypted wallet recovery, live forks/crash/replay, five signet identity cases and two working examples.
- Security/financial-safety/fault subset: **46 of the 88 units**, plus recorded live fault scenarios; included in the totals above.
- Schemas: **21 metaschemas, 124 error instances, 7 method contracts, 7 live RPC results, 40 event envelopes and 1 checkpoint**.
- Historical regression: **16 suites, 3840 passing checks, zero failures** in SDK3.14, SDK3.15 and final SDK3.16 runs.
- Historical integrity: **110 baseline hashes**, unchanged historical validators/inputs, pinned Core HEAD/clean tracked state and both daemon/CLI binary hashes pass.
- Hand-maintained Python line coverage: **2666/2783 lines (95.80%)** across unit/property/integration execution. Generated registries, child-process imports and Core/native internals excluded; no branch-coverage claim.
- Diagnostic instrumented property baseline: **5.37 seconds**, **167167 peak traced Python bytes** for 1000 combined iterations. No invented performance target or maximum-capacity claim.

Full machine evidence: [final SDK3.16 qualification](SDK3_16_QUALIFICATION.json),
[SDK3.15 qualification](SDK3_15_QUALIFICATION.json), and
[integrated qualification scope](SDK3_INTEGRATED_QUALIFICATION.md). All state-changing
Core tests used disposable loopback-only nodes/wallets/datadirs. Temporary resources
were cleaned; existing nodes, wallet files and blockchain data were not changed.

## Implementation, packaging and compatibility

The Python package provides explicit network/activation identity, exact amounts and
fees, structured/redacted errors, bounded JSON-RPC, authentication/verified HTTP/TLS,
one-shot mutation handling and read-only retries, typed RPC/domain models, blockchain,
addresses/UTXOs, staged transactions/PSBTs, minimal durable submission evidence,
Core-backed wallet lifecycle/recovery and durable polling/reorganization primitives.

The [public API inventory](SDK3_PUBLIC_API.json) records 11 exported
namespaces. All production sources, tests, qualification tools, packaging/attribution,
maintained docs and examples are enumerated in the versioned implementation manifest.
The manifest excludes itself and the mutable execution checkpoint, validates SHA-256
against its historical containing commit by default, and supports an explicit current
workspace audit. It does not impose perpetual immutability on later SDK development.

The exact wheel contains 32 allowed files, MIT/Core encoding notices and **zero
mandatory third-party Python runtime dependencies**. Build/schema dependencies retain
exact pins and artifact provenance. Seven installed versions, 494 RECORD file digests
and 21 qualified license hashes pass revalidation. No upgrade or public redistribution
of build tools occurred. System TLS/SQLite dependencies and licenses are recorded
separately; independent binary provenance, stable reproducibility and release SBOM/
signing remain deferred.

The [joint Core/SDK development compatibility audit](SDK3_COMPATIBILITY_AUDIT.md)
qualifies pinned Core 1.0.4 / RPC 10004 with SDK 1.0.0-dev (distribution 1.0.0.dev0)
on Linux WSL2 x86-64 / CPython 3.10.12. Default/explicit-MercaWeave regtest and
isolated default/custom signet scenarios pass. Public-network financial operations,
other Python versions, Windows/macOS execution, native ABI and cross-language release
compatibility are not claimed. The historical SDK2 matrix remains frozen; this audit
is its maintained SDK3 development supplement, not production release certification.

## Financial safety and remaining limits

Construction, funding, signing, PSBT processing/finalization, policy testing and
broadcast remain separate. Every mutation is explicitly authorized and one-shot.
Exact amounts/output identity and fee ceilings are enforced. Missing prevouts never
become zero. Signed bytes and identities are durable before submission. The live
lost-reply test demonstrates one accepted broadcast, durable AMBIGUOUS state, blocked
new mutation and reconciliation of the original transaction after restart. No blind
recreation, replacement or automatic financial retry is permitted.

- Repeated destination construction is disabled: pinned constructors reject it;
  `joinpsbts` shuffles order. Outputs are never silently merged. SDK4 must preserve
  individual withdrawal accounting and explicitly qualify any alternative. See
  [precise limitation and SDK4 implications](SDK3_TRANSACTION_LIMITATIONS.md).
- Consensus candidate coinbase eligibility is **100 confirmations**; normal wallet
  selection is **101**. A separate Core maintenance work order may investigate
  alignment; any change requires a joint Core/SDK compatibility audit and explicit
  baseline revision. No Core behavior or compatibility baseline changed in SDK3.
- Full-wallet restore requires issued-range reconciliation plus explicit unlock/full
  rescan under a durable journal gate. Seed possession/key accounting alone does not
  prove historical recovery. Independent storage and key export/derivation are later work.
- Journals require trusted private POSIX directories and local FULL-sync filesystems.
  Actual hardware power loss, hostile databases and non-POSIX ACL durability are not
  qualified. Applications must coordinate operation identities/journals across workers.
- Polling bounds remain explicit: 2048 ancestry, 4096 pending/tracked wallet IDs,
  100/1000 default/maximum batches, 256 KiB payloads. Deep/capacity-exceeding recovery
  fails closed; no unacknowledged expiry or exactly-once external-delivery claim.
- ZMQ runtime is UNAVAILABLE; only discovery/hint boundary exists. Resolver/header
  deadlines and cancellation are cooperative. Scheduled maximum-size block/resource
  capacity, full branch/sanitizer/security qualification and release platforms remain deferred.
- Unsigned-size fee guards can be conservative; no fee limit is raised automatically.
  Core conventional weight, decoder full-byte vsize and effective fee policy remain distinct.

## Traceability, documentation and deferred requirements

The maintained [traceability register](SDK3_REQUIREMENTS_TRACEABILITY.json) maps
**332 master letter requirements**, **34 historical major requirements** and all
**30 historical deferred records**, without altering the frozen SDK2 baseline.
SDK3 portions are qualified; later native/exchange/merchant/language/release portions
are not represented as complete. DEF-001–004 are qualified in their SDK3 scope;
DEF-005–030 remain deferred with their original responsible phases.

The maintained decisions additionally preserve the deferred Core maturity review,
repeated-destination limitation, and mandatory role-specific MercaWeave documentation
for all current/future integrator and language guides. The
[Python integration guide](../python/INTEGRATION_GUIDE.md) explains grouped authorization,
eligibility, economic/scaling/fee/block-space benefits, SDK use, group-aware batching,
backup/recovery, compatibility and safety for exchanges, merchants, processors,
wallets, custodians, mining pools, explorers, general applications and languages.
Both [read-only](../../examples/python_regtest_read.py) and
[event](../../examples/python_regtest_events.py) non-production examples pass against
an isolated node without changing its Core state.

## Repository checkpoint and SDK4 readiness

The authorized repository remains `https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK`,
branch `main`. Only ordinary `git push origin main` is used; no force push, history
rewrite, alternate remote or publication. SDK3.1–15 commits were verified synchronized
before the final phase. Final SDK3.16 completion is reported only after the containing
commit is pushed, authoritative/local/origin hashes match and the working tree is clean.

The Python RPC foundation is ready to support SDK4 after final project-owner acceptance
and its separate approved work order. SDK4 must account for repeated-destination limits,
external-ledger idempotency, bounded reconciliation, recovery and exact financial
allocation. SDK3 journals are not an exchange ledger. No SDK4 functionality has begun.
Stop here for final owner acceptance.
