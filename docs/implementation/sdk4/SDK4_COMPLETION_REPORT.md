# SDK4 completion and owner acceptance report

All eighteen SDK4 technical acceptance gates are complete. Final audit commit
6106623076d89cd21aae39f24dbbe5ffc4e5d3a5 was pushed and verified against the
authoritative repository with a clean tree. SDK4_18_ACCEPTANCE.json records the
completion receipt; final project-owner acceptance remains pending.
No unrestricted production release or SDK5 work is authorized.

## Numbered implementation and corrective commits

| Subphase | Completed scope | Implementation commit |
| --- | --- | --- |
| SDK4.1 | Exchange architecture and foundation | 0178b76851657ea5985ef9cce20b76f8fdbc930f |
| SDK4.2 | Exchange wallet management | 0ba3a86a4921c4fa2947bc7d12108d6cf9d1db42 |
| SDK4.3 | Deposit address allocation | 9f7442c56a270af0b1a35b7fd265dfa4e80a2b9f |
| SDK4.4 | Deposit detection and monitoring | d4cf8d38ee3a0497e439ddf2606e1cfdf9f968a3 |
| SDK4.5 | Confirmation and settlement policy | 0321ef60721b3bf466c88455c1129a13d21fd540 |
| SDK4.6 | Exchange accounting and reconciliation | 6e3bc0a21f3b418a1768238adead1405e3e56394 |
| SDK4.7 | Withdrawal authorization and lifecycle | 7302bca5daa719f8db46136a9a519572394fb186 |
| SDK4.8 | Ordered transaction construction | 295a748841d0bf0669f519bb457678788c0ca52f |
| SDK4.9 | Batched withdrawals | 7fb8b401f0892b094625bd5a1c122cc6aa2b766b |
| SDK4.10 | Fee management and allocation | 1f9461fbf672540df672a61205ce3c3db9a2b7f4 |
| SDK4.11 | MercaWeave optimization | 4fec2cff5d181c322c5179b0018afdc5fd092263 |
| SDK4.12 | Deposit consolidation and sweeping | d273f4796e8668963dc1eda2241c1735e3b0be1f |
| SDK4.13 | Hot and cold wallet management | 7924baa6779533701ed2b35f549d49fee7731c32 |
| SDK4.14 | Reorganizations and failure recovery | 9e9d97daa476b1ade22cd72fa35640589b5c8654 |
| SDK4.15 | Operational monitoring and security | 64df3ce47604fb187b7527ace86fe86cef25641c |
| SDK4.16 | Exchange integration documentation | b83a197c781a4e625d10429f49a7d51612ea4e34 |
| SDK4.17 | Integrated exchange qualification | 28e444db84ee3d9642d846a65d9a0d38c1a74709 |
| SDK4.18 | Final audit and completion | 6106623076d89cd21aae39f24dbbe5ffc4e5d3a5 |

SDK4.17 acceptance:9f690538b232e64e5f88bdca2d2c6e26fb80b336; qualification
afd9c494de426bb8eccad9acc449b3b268cd4e91; normalized history/accounting28e444d;
independent indexed-reorg correctionbd5c642. Earlier independent corrections
include byte-budget44a2deb, storage foundation0e765ff, stable event sequencing/replay
b068dbf, journalb759f63, financial holds8b71a54, backup budget366b62d, source
continuation23cd228, catch-upfcbbd04, submission handoff4223840 and Core rescan
readiness9267ddf. Full reachable history is in SDK4_COMMIT_LEDGER.json; final18
implementation/acceptance hashes are in the final execution response and Git
history for SDK4_18_QUALIFICATION.json and SDK4_18_ACCEPTANCE.json.

## Final qualification

- 273 accumulated source tests and273 fresh isolated-wheel tests passed with zero
 skipped cases. Final source gate228.240s, installed run230.301s. After a README/
 METADATA-only rebuild,5 focused installed example tests passed; all46 SDK file
 bytes match the fully qualified runtime. Exact52-file inventory, source parity,
 unexpected/duplicate/modified-entry rejection and both license contents verified.
 Final wheelSHA256:77b314f70b7c8adb64ec18893bc5181ed5434ba8fa6b656c539f57e7e3ad9594
- 5000 generated properties:4000 monetary/fee/address/codec and1000 exact allocation
 cases. Unchanged deterministic evidence reused, not counted as live tests.
- Measured Python unit line coverage83.14%; no branch/native/Core or child-process
 coverage claim. Coverage supports testing and does not prove correctness.
- All 3840 historical checks/16 suites passed at mandatory18;110 frozen baseline
 hashes and139-file accepted SDK3 snapshot verified. Pinned Corev1.0.4 branch
 v1.0.4 commit a2e485bfa85c621a9dbace3e6a587544ac3fafdd and binaries unchanged.
 Existing untracked Core user artifacts were observed and left untouched.

## Live Core and financial lifecycle evidence

Fresh isolated synthetic-Core shared workflow passed355.161s: Standard PQ and
MercaWeave multi-output deposits, repeated address payments, duplicate suppression,
downtime/restart recovery, unknown-status suspension, actual23/24/25 confirmations,
settlement-boundary reorganization, immutable approved withdrawals, exact reservations,
signed evidence/output mappings, pre-send cancellation, one ambiguous single send
and one ambiguous batch send reconciled through the original signed identities.
A250-member repeated/mixed destination batch confirmed with250 distinct output
indexes,5500 total payout base units and exact fee allocations. An eligible two-
input MercaWeave batch used one authorization group/signature. No recreation,
duplicate execution or uncertain-member rebatching was permitted.

Core2-block candidate/address-filter qualification passed3.990s, proving partial
candidate labels, strict legacy overflow rejection and Standard PQ/MercaWeave
filter parity. Boundary-specific retained actual-Core evidence includes the
SDK4.14 worker exit73 after one successful broadcast/journal completion but before
local advancement, original-transaction recovery and reorg; SDK4.13 three hot/cold/
offline PSBT flows; SDK4.12 four cross/self consolidation cases at17 versus6 fee
base units; and dedicated repeated-output raw/Core PSBT qualification fromSDK4.8.
Those unchanged boundaries were not unnecessarily remined. Current273 source/wheel
tests additionally include real process/SQLite interruption and explicitly simulated
RPC/ledger cases; simulated cases are not labeled live Core or exactly-once delivery.

The repeated-destination restriction is Core RPC ParseOutputs, not a destination-
uniqueness consensus rule. Qualified ordered native construction, Core funding,
raw signing or Core PSBT conversion/processing/finalization preserves each original
output and change mapping. Legacy RPC constructors remain restrictive; no silent
merge, joinpsbts ordering shortcut, standalone utility or Core modification was used.

## MercaWeave scaling

Retained actual confirmed fragmented-input workloads fromSDK4.11:

| Inputs | Standard/MercaWeave bytes | Standard/MercaWeave signatures | Standard/MercaWeave fees(base units) |
| --- | --- | --- | --- |
|1|5407 /5440|1 /1|8 /8|
|2|10716 /5563|2 /1|16 /6|
|8|42613 /6043|8 /1|43 /7|
|64|339917 /10523|64 /1|340 /11|

The retained19-input comparison is101012 versus6923 bytes and102 versus7 fee
base units; the101012-byte confirmed case preserves44a2deb's correction. Serialized
bytes, conventional Core weight, full-byte fee size, verification cost, signatures
and database rows remain distinct. One-input grouping is not automatically cheaper.
Only qualified eligible groups may share authorization; receiving at a v3 address
does not compress unrelated sender inputs. Core remains cryptographic authority.

## Coordinated storage resolution

SDK4-STORAGE-001 is RESOLVED_ACCEPTED_SDK4.17 under the owner-approved separation
of bounded SDK resources and Core internal RPC costs. SDK4_STORAGE_CLOSURE.json
maps all11 supplemental requirements. Mandatory lifetime caps100000 operations/
allocations/deposits/financial/journal records,200000 requests and the default1GiB
backend ceiling were replaced with optional operator quotas/byte caps. The generic
SDK3 wallet map remains bounded4096; exchange monitoring uses normalized paginated
history, not that map as lifetime accounting.

Defaults:256-row pages,4096 maximum page/materialization and active outbox/batch
budgets,8MiB connection cache,5s busy timeout,64MiB free-space reserve,80/95%
warning/critical thresholds, no default lifetime financial row/byte quota. Indexed
point/keyset queries, FIFO dirty queues and durable bootstrap/reorg/address/source/
Core audit cursors bound SDK processing. Explicit schema17 migrations preserve
financial identities and rebuild extended exact categories through continuation.
Stable explicit event sequences and independent durable consumer cursors survive
VACUUM/restart/replay; delivery remains at-least-once with idempotent consumers.
Only applied transient work is removed; permanent identities/evidence are retained.

Retained capacity points100000/250000/1000000 workflows per affected table reached
7,000,157 linked records and2,605,363,200 bytes, with public boundary insertions,
ownership/duplicates, concurrent claims/read-write, FULL rollback and migration
recovery. Event replay reached1,000,003 deliveries and3,392,622,592 database bytes
with stable VACUUM/cursor behavior at about36MiB RSS. These historical fixtures
were reused, not rerun or projected as current production throughput.

New normalized history/source/Core identity audit qualification:100003 payments,
600018 linked records,290586624 bytes,37452KiB peak process RSS. Bulk insertion
62.696s(~1595 payments/s), complete exact reconciliation102.636s/102 bounded calls,
median combined batch0.997s/max2.368s with1000 rows/category. Exact incoming700021
base units, indexed plans, paginated identities and restart passed. A2048-row real-
store VM test qualifies late reorg cursor seeks without rescanning old prefixes;
no million-record regeneration was necessary. Local SQLite capacity is not live
Core transaction throughput or a production SLA.

## Security, packaging and remaining restrictions

Original HIGH SDK3-RPC-001 and SDK3-NET-002 remain resolved and regression-tested.
Preacceptance confirmation-loss revisit HIGH, receipt invalidation MEDIUM and
reorg SQL-prefix MEDIUM findings were corrected and qualified before acceptance.
No known blocking HIGH/CRITICAL/UNKNOWN finding remains. This is implementation/
regression review, not independent security certification.

SDK3-BUILD-001 remains MEDIUM mitigated under restricted local builds with pinned
setuptools84.2.1, explicit packages/data, exact artifact/byte/provenance checks and
no public/sdist approval. Upstream candidates
[5375](https://github.com/pypa/setuptools/pull/5375) and
[5398](https://github.com/pypa/setuptools/pull/5398) remain unqualified for this SDK;
both matching paths and separate source distributions require qualification.
Seven existing development pins,494 RECORD files and21 license digests verified;
zero mandatory third-party Python runtime dependencies. No dependency upgraded.

Core wallet maturity remains100 consensus-next-candidate versus101 normal wallet
selection, deferred for later Core maintenance. SDK4-HISTORY-001 is MEDIUM deferred
by owner until the entire SDK is complete: listtransactions internally builds a
count+skip prefix, listsinceblock scans wallet state and getchaintips scans the
block index. SDK bounds/completeness/fail-closed guarantees remain; unrestricted
Core/production scalability is not claimed. Future bounded native identity/snapshot/
change/resume interfaces require SDK integration and joint Core/SDK qualification.

RETAIN_ALL remains required; no archival/eviction or extra backend is implemented.
Private local POSIX SQLite is the qualified environment; hardware power-loss,
other deployment platforms/versions, actual cold-host isolation and exchange-specific
capacity/external-ledger/security remain deployment gates. Financial defaults
require maximum_page_size>=128; bounded candidates/inputs/active locks and legacy
materialization limits remain operational constraints. No fresh million-record
schema17 migration downtime or capacity beyond measured components is claimed.

## Traceability, documentation and production disposition

268 lettered requirements/18 phases,23 global financial invariants and11 storage
requirements are explicitly mapped. The215-file versioned implementation inventory
covers runtime/tests/build tools/examples/integration guides, with lifecycle/evidence
records tracked separately. The updated compatibility matrix preserves pinned
Core/Python and network scope, supported PQ/MercaWeave features and explicit limits.

22 exchange guides, one maintained all-role Python guide, updated packaged README,
185 local guide links, three signature-bound snippets/14 actual SDK calls,64 public
exports, four pinned network identities and three Python examples are audited.
Each applicable guide has distinct role-specific MercaWeave guidance, eligibility,
economics, group-aware UTXOs/batching, recovery/operational limits and comprehensive
links. Listing facts preserve name/ticker/precision/genesis/address formats, PQ
ownership,150s timing,24-confirmation ordinary policy,100/101 maturity and optional
explorer status. Frozen historical SDK2/root README content remains unchanged.

SDK4_PRODUCTION_READINESS.md identifies exchange-specific SDK11 independent
security/recovery/platform/capacity qualification and SDK12 artifact/dependency/
signing/provenance/sdist/documentation/joint-audit work required before a production
exchange release. SDK4 implementation completion grants no unrestricted production
or stable/public release approval. SDK5 readiness is limited to separately
authorized future work; SDK5, P2Pool and Core changes are not started.

SDK4 weighted completion:100%; original overall:33%;
provisional revised overall40%. Final authoritative HEAD/equality/clean-tree evidence
is recorded by SDK4_18_ACCEPTANCE.json and the final execution response. STOP for
project-owner acceptance.
