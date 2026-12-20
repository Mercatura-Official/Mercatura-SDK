# SDK9 TypeScript completion report

Status: SDK9 fully qualified; all sixteen acceptance implementation commits are synchronized.
Accepted SDK9 progress:100%; overall82%.
Completion implementation commit:`5fd581b3792ad23cf880f3871d65eb3e679d71cf`. The final receipt records its verified authoritative synchronization.
SDK10 is NOT_STARTED and paused by the owner amendment. SDK11 has not begun.

Package:`@mercatura/sdk`, development version`1.0.0-dev`. Pinned Core:`1.0.4`,
commit`a2e485bfa85c621a9dbace3e6a587544ac3fafdd`. Qualification targets recorded
Linux x86-64 Node22.24.0/24.24.0 and TypeScript7.1.2. Production release and final
comprehensive security qualification remain future milestones.

## Acceptance and synchronization

All sixteen subphases have independent qualification records and implementation
commits. Accepted weight counts only qualified, committed and authoritatively
synchronized work. The completion receipt and acceptance records establish the
final synchronized state; pre-commit qualification records retain their historical
pending status rather than rewriting original execution evidence.

| Subphase | Scope | Weight | Acceptance implementation commit |
| --- | --- | --- | --- |
| SDK9.1 | Baseline and architecture | 3% | `7623ead00910fdac50e9c972b7a269b8d249ac7b` |
| SDK9.2 | Package and public interfaces | 3% | `1fe501d492db542a6d27cee6b45293f15dc23616` |
| SDK9.3 | Network and monetary primitives | 4% | `5d8265f99635e65caa64f2bab649c6a0dd7a5b0b` |
| SDK9.4 | Unified error architecture | 3% | `824d4d99b5a72cd589110cb345a125f6c09332f0` |
| SDK9.5 | RPC transport and compatibility | 7% | `bb2780f64c4220cded9128f22d00e9da2af8f283` |
| SDK9.6 | Blockchain and transaction interfaces | 6% | `3e7af66713c73b4334bccf93d929a518ea6eef97` |
| SDK9.7 | Native Node-API binding | 8% | `649350bdd505d9999ebfbfc5fd5c6b280a8453c1` |
| SDK9.8 | Storage and durable state | 7% | `abc8387a0176ae42a16392e12bee8f8843396b3d` |
| SDK9.9 | Independent Standard PQ wallets | 9% | `83c1286b019269ad1ecea8b5a6cbed237ab36713` |
| SDK9.10 | MercaWeave wallets and transactions | 9% | `7e052a91d1c016d2bcf916b2e69e5c7554941f49` |
| SDK9.11 | Exchange integration | 10% | `2e5ab8b97165b1ab74aa0414685f1a9daa0485f1` |
| SDK9.12 | Merchant integration | 9% | `82359cb74cfed279694c9ba32b7c9f5b9f8ffcf1` |
| SDK9.13 | Events and webhooks | 5% | `e4ae64ed8083af8abb6e6197e5a7db0bd7d34934` |
| SDK9.14 | Documentation and examples | 4% | `77f83822cdb7e72c0250a9d8f0b6b985ded7ab7d` |
| SDK9.15 | Integrated qualification | 11% | `7b73c4ca82e7cfc427baf01e9c83bd49da06c515` |
| SDK9.16 | Final audit | 2% | `5fd581b3792ad23cf880f3871d65eb3e679d71cf` |

The owner amended the original automatic SDK10 progression: complete SDK9,
preserve evidence and the private decision log, prepare its persistent SDK10
continuation checkpoint, and stop. See`SDK9_STOP_AMENDMENT.json`. No Go module,
implementation, dependency or toolchain was introduced;`sdk/go/.gitkeep` is unchanged.

## Implemented functionality

The independent TypeScript implementation covers accepted SDK3–SDK8 behavior:
exact amounts, network profiles, all124 error identifiers,160 RPC catalogue
entries, HTTP/TLS and per-connection identity, deadlines/cancellation, blockchain,
headers, transactions, outpoints, UTXOs, mempool and mining-related interfaces.
Ordered transactions, distinct repeated destinations, exact fees, PSBT and durable
submission retain original execution evidence and ambiguous outcomes.

The Node-API8 binding uses the existing48-export libmercatura C ABI, including
ML-DSA-65, OS randomness, hashing/derivation, Standard PQ, MercaWeave, opaque secret
handles, wallet encryption, XChaCha20-Poly1305, Argon2id, authentication and portable
recovery formats. It implements bounded asynchronous work, cancellation, explicit
cleanup and safe Worker termination, with at most256 outstanding jobs total and
at most four active. No cryptographic engine or algorithm was
reimplemented. RPC and public monitoring do not require Python or native loading.

The established SQLite wallet16/exchange22 architecture supports permanent
identities/ownership, encrypted custody, migrations, reservations, one-time claims,
original signed/submission records, durable event sequences/checkpoints, bounded
indexed history, reconciliation and recovery holds. There is no new database
backend or arbitrary lifetime financial-record ceiling.

Independent Standard PQ and MercaWeave wallets support creation/import, locked
custody, password changes, watch-only roles, permanent address/group issuance,
selection/fees, signing, mixed transactions, offline PSBT, submission, authenticated
backup/restoration, issuance/group/retirement recovery and historical reconciliation.
Unlocking, valid signatures or authenticated backups alone never establish readiness.

Exchange services cover permanent deposits, configurable24-confirmation settlement,
reorganizations, duplicate-safe credit/reversal evidence, withdrawals/batching,
ordered recipient mapping, MercaWeave consolidation, hot/cold treasury, offline
handoffs, liquidity policy, financial reconciliation, exports, events and restart.
Merchant services cover URI/QR adapters, identities and permanent assignments,
idempotent invoices, exact partial/excess/expired/late receipts, configurable
6-confirmation settlement, reorganizations, authorized full/partial refunds,
treasury/payouts/consolidation, processor roles, merchant isolation and access controls.
SDK8-ACCESS-001 prevents private-wallet access through watch-only/read-only facades.

One MCA equals100 base units; financial accounting uses checked exact integers.
Merchant6 and exchange24 defaults remain separate and configurable. At150-second
target spacing these are approximately15/60minutes, without timing or finality
guarantees. Observation, confirmations, settlement, consensus maturity and future
instant finality remain separate. Notifications, previews and schedules never
constitute spending authorization.

## Accumulated execution and interoperability

| Gate | Qualified result |
| --- | --- |
| Unique accumulated framework cases | 525 |
| Source executions, Node22/24 | 1,050 |
| Isolated installed executions, Node22/24 ESM/CommonJS | 2,100 |
| Preserved physical integrated attempts | 3,152:3,150 passes/two corrected harness failures |
| Current skipped/cancelled/TODO cases | 0 |
| Fresh independently cross-verified Node signatures | 18 across six contexts |
| Existing indispensable evidence digests verified | 139 |
| Preserved live integration result records | 8 |
| Frozen specification hashes | 110 |
| Historical checks reused on unchanged inputs | 3,840 |
| Accepted Python unique source/wheel cases reused | 792 per mode |
| Native provenance reused | 11 artifacts/48 exports |

Both strict compiler configurations pass. The two corrected integrated harness
failures were a missing certificate lookup caused by a relocated harness root and
an embedded ESM child program incorrectly rewritten by the CommonJS test adapter.
Each complete attempt passed524 of525 cases. Its single affected case passed after
the harness correction;524 unchanged passes in each context were reused. Other
complete contexts pass525 in their original successful runs. Original failures,
corrected logs, exact inputs and duplicate-occurrence accounting remain preserved.

Shared cases include1,000 primitive vectors,512 wire cases,256 Standard PQ cases
with490 authorization digests, separately retained256 group cases with476 digests,
and financial/merchant/URI property evidence. Addresses, monetary representations,
transaction IDs/serialization, commitments, derivation, signatures, PSBT, portable
recovery and approved webhook framing have applicable Python/TypeScript/Core
interoperability evidence. Randomized signatures need not have identical bytes.
Go implementation/interoperability is not claimed. Direct concurrent/live database
interchange is not qualified.

## Recorded live financial integration

All financial integration uses owned isolated pinned-Core regtest nodes and synthetic
keys/funds. Independent wallet, mixed group transaction, PSBT/offline signing,
journal-backed submission recovery and backup/restoration execution is retained.
Exchange integration retains duplicate-safe deposits/settlement, confirmation loss
while the receipt block remains active, one-send uncertain withdrawals, repeated
ordered destinations, treasury/cold handoffs, restored funded custody and consolidation.

Merchant integration records31 successful modes in34 preserved attempts. Eleven
permanent receiving assignments retain725/77/200 base units across the three
qualified merchant scopes, including genuine watch-only Standard PQ/MercaWeave
receipts. The final scoped funding identity is exact:

`15002 = 13209 hot + 394 cold + 1002 retained receipts + 350 external refunds/payouts + 47 transaction fees`.

The difference is zero. Original and restored cold wallets independently retain394
units. Nine financial operation rows represent seven signed financial transactions;
batch members are not counted as separate transactions. Partial refunds40+60 and
full refund125, ordered50+75 same-destination payout outputs, mixed consolidation,
offline treasury and replenishment are qualified. The uncertain refund makes exactly
one actual send; reconciliation reuses original bytes with no replacement.

Actual consolidation used one Standard PQ and two eligible MercaWeave inputs:
11 fee units versus the17-unit same-count Standard PQ counterfactual, with5,196-byte
estimated size saving. This is a fixture-specific result, not universal savings.
Merchant and processor scope separation, unavailable-source holds and watch-only
isolation remain independently tested.

The approved versioned length-framed HMAC-SHA3-384 webhook contract matches all four
reference vectors, uses a300-second inclusive tolerance, constant-time comparison,
at most six attempts and15/60/300/900/3,600-second retries. Retries preserve exact
body/event identity with fresh timestamps/MACs. Dedicated notification secrets,
validated pinned HTTPS, bounded resources, durable leases/deduplication and independent
consumer state preserve the financial authorization boundary. Two installed carriers
each deliver58 preserved financial events through59 actual TLS requests, permanently
deduplicating the deliberate retry; receiver financial records remain zero.

No new live Core start, mining, financial signature or submission was required for
SDK9.15/16. Mature chains, unchanged native dependencies, old million-record cases and
unchanged Python suites were not repeated. Both owned nodes remain stopped at178;
three retained offline inputs and the sealed original merchant database are preserved.

## Inventories and evidence

The final artifact contains499 exact inventoried files; its only delta from the
integrated-test package is the final README. All498 other runtime/declaration/native,
license and package-policy files match. Four fresh isolated import/identity checks
pass with addons disabled and Python absent from PATH. Complete accumulated execution
is reused on those exact unchanged runtime bytes, rather than rerun for a text change.

Final package SHA-256:`15db413dafe749149792702f4f4f914c8bbe386695a5748c956b2c46d0955aac`.

Requirements inventories map405 original Python declarations to371 controlled root
exports and34 explicitly identified internal/composed equivalents, with current
source hashes verified. The separate method audit reviews902 public declarations
across179 corresponding classes, including102 SQLite provider operations.
Public inventories contain378 runtime exports,180 type-only exports and246 complete
declaration files. Eleven guides and six examples cover installation, RPC, wallets,
offline custody, recovery, exchange, merchant/processor, events/webhooks, configuration,
concurrency, errors, compatibility and troubleshooting. Twenty safe offline example
executions, four typed wallet-workflow compilations and four RPC guide-fence
compilations retain actual qualified-interface evidence.

Use`SDK9_15_QUALIFICATION.json`,`SDK9_16_QUALIFICATION.json`,
`SDK9_REQUIREMENT_GATES.json`,`SDK9_10_REQUIREMENTS_TRACEABILITY.json`,
`SDK9_PUBLIC_SIGNATURES.json`,`SDK9_METHOD_COMPATIBILITY.json`,
`SDK9_DOCUMENTATION_INVENTORY.json`,`SDK9_FINAL_PACKAGE_INVENTORY.json`,
`SDK9_FINAL_IMPLEMENTATION_SNAPSHOT.json`and`SDK9_FINDINGS_REGISTER.json`.
Indispensable logs, fixtures, originals, package artifacts and checkpoints remain
under persistent Git-ignored`.qualification/`; credentials/private custody and
private autonomous decision history are excluded from Git.

The qualified installed build dependencies are pinned TypeScript7.1.2, its matching
Linux compiler artifact,`@types/node`22.20.8 and`undici-types`6.21.0 with retained
license/integrity records. External npm runtime dependencies are zero. Native wallet
operations still require the explicitly loaded qualified libmercatura and Node-API
adapter. SQLite3.54.1 is bundled with the qualified Node runtimes; Node22's API is
experimental. The development version and private-package status remain unchanged.

## Findings and remaining restrictions

The reviewed register contains17 findings, with no unresolved SDK9 HIGH or CRITICAL.
Corrected binding/storage/wallet/group/exchange/merchant/webhook findings retain their
original failed attempts and successful qualification. Two inherited restrictions
remain:LOW SDK9-NATIVE-003, Node24's24-byte OpenSSL process-exit allocation also seen
without the SDK; and MEDIUM SDK9-GROUP-001-PYTHON, the accepted Python portable-group
export edge requiring serialized group creation/completion. Full authenticated
backups preserve ownership. The unchanged C++ adapter/backend's clean Node22
ASan/UBSan/LSan evidence is reused; Node24 zero-leak qualification is not claimed.

Preserve four maintenance matters:SDK3-BUILD-001 restricted Python builds;
100-confirmation candidate eligibility versus101-confirmation normal Core wallet
selection; Core repeated-destination restriction with the qualified ordered SDK
alternative; and SDK4-HISTORY-001 Core internal wallet-history RPC costs.

Qualification is limited to the recorded pinned Linux toolchains. Production release,
final comprehensive security, additional platforms and direct live database
interchange remain open. Distributed exactly-once delivery, guaranteed ordinary
confirmation finality and universal MercaWeave fee savings are not claimed. No public
publication, release tag, Core source/binary/consensus/wallet-policy change or SDK11
work occurred.

MercaWeave supports eligible shared authorization within approved custody boundaries.
Potential size, fee, storage and congestion benefits depend on actual input structure.
Configure policies explicitly, preserve group distribution, retirement, backup and
recovery evidence, and retain Standard PQ when separate authorization is required.

The amended execution stops after SDK9's verified completion and synchronization.
SDK10 remains NOT_STARTED with a complete persistent local continuation checkpoint.
