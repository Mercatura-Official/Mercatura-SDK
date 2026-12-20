# SDK10.11 — Go exchange integration

Go implements the accepted SDK4 exchange capability set with scoped controllers,
the accepted exchange22 SQLite schema, the existing engine and explicit Core
wallet roles. Independent Go Standard PQ and MercaWeave custody remain qualified
by SDK10.9–10. This phase adds no external Go module, crypto engine, database
backend, hidden service or application Python/Node dependency. Version remains
`1.0.0-dev`.

The [interface matrix](SDK10_11_INTERFACE_MAP.json) projects76 accepted reference
declarations and319 reviewed class methods, including the102 unique provider
operations. Go composes history paging and source reconciliation through public
monitor/storage controllers. Bound confirmation-policy work replaces the low-level
arbitrary eligibility callback; ownership checks execute atomically inside every
financial transition. Inventory counts alone establish no behavioral coverage.

The [qualification record](SDK10_11_QUALIFICATION.json) identifies actual input
hashes, contexts, failures, native restrictions and acceptance gates. The separate
[acceptance records](SDK10_ACCEPTANCE_RECORDS.json) receive the exact implementation
commit after direct authoritative synchronization. This content-addressed commit
cannot contain its own hash; synchronization evidence is retained separately.

## Implemented behavior

Registration binds the exchange instance, complete network/challenge/activation
identity, endpoint, wallet role, ownership anchor and custody mode. Permanent
allocation records precede issuance. Original-label reconciliation resolves
uncertain issuance without generating another address. Customer release requires
verified backup evidence. A successful copy with no verifier remains
`COPY_REPORTED`, which does not establish withdrawal readiness.

The deposit monitor composes durable chain observations with complete normalized
wallet history. Indexed resumable paging, Core transaction-count fences,
read-only worker leases, revision checks, address backfill, unknown evidence and
reorganization queues preserve completeness. Historical sums use exact bounded
128-digit aggregates. Core's inherited internal history RPC cost remains
unbounded by the SDK's processing limits.

Default settlement is24 confirmations, with accepted configurable amount tiers.
At a150-second target interval that estimates about60 minutes, without a finality
or wall-clock guarantee. Candidate coinbase consensus eligibility remains100;
normal Core wallet selection remains101. Credit identities permanently bind
genesis/transaction/output. The SDK records external ledger instructions and
receipts; it never executes an application ledger effect.

Financial readiness requires independent ownership, complete history, Core/source
identity audit, settlement, journal/submission and exact accounting evidence.
A matching balance cannot bypass those gates. Already-executed receipts survive
cancellation under holds. Additional explicit `ReconcileCreditReceipts` reviews
bounded unchanged original receipts against complete current revision-fenced
evidence. It creates no credit, reversal, transaction or external ledger call.

Withdrawal stages preserve explicit immutable authorization, copied approval
evidence, one-time ownership, nonoverlapping reservations, fixed input/output
sets, exact fees and original signed/submission artifacts. One approval callback
runs with at most256 waiting calls. Contexts cancel queued work; completed
financial stages retain their original journal results. Claim rotation allows
only reconciliation of original submission evidence. Unknown execution never
authorizes automatic replay, reconstruction, resignation or input release.

Batch approvals fix member fingerprints and ordered recipient obligations.
Repeated destinations retain separate outputs. Exact largest-remainder shares
conserve actual fees; service charges, recipient amounts and network charges stay
distinct. Members cannot escape an active batch; policy changes are fenced.
The existing Core repeated-destination construction restriction remains; the
qualified ordered construction path does not merge destinations.

MercaWeave selection checks authenticated Core ownership metadata and compares
bounded qualified input structures. Plans and liquidity observations authorize
nothing. Consolidation fixes exact approved inputs, destination and resource/fee
limits. Scheduling additionally requires exchange/source opt-in, an explicit due
time and a permanent claim. Original customer obligations survive internal
transfers; protected internal destinations cannot become customer deposits.

Treasury separates an online service with immutable public custody pins from an
explicit offline Core signer. The online service retains no cold RPC/private-key
handle. Backup/restore and operator isolation assertions remain distinct. The
offline signer rechecks disabled P2P, zero peers and independent Core readiness.
Public requests and original signed PSBTs cross the boundary. Online import
verifies original request/manifest digests, fresh previous outputs, exact mapping,
fees/resources and Core acceptance. Missing positive recipient evidence retains
original publication under a reconciliation hold.

Independent accounting consumers persist event identities, ordering, replay and
acknowledgement. Operational metrics expose only selected numeric/boolean values
and fixed alerts. Collection rejects overlap; Close drains accepted work. Durable
execution suspension uses generation fencing. Resume does not override separate
readiness gates. No schedule, callback, event or webhook authorizes signing.

## Independent qualification

The accumulated source/race projection contains999 current named leaf cases,
including47 added source cases. Current exchange/event/transaction source tests,
affected Core scope tests, strict cgo, separate Go race, native-boundary
ASan/UBSan/LSan, property/fuzz checks and isolated consumers are recorded with
their actual contexts. Repeated executions do not add unique cases. Current
normal tests and separate actual SIGKILL cases preserve committed signing,
claims, reservations and submission-prepared identity after reopen.

Owned mature chains were reused; fresh maturity-verified coinbases15/16/17 funded
only synthetic qualification. All three reserved never-spend inputs remained
unchanged. Applications ran with `PATH=/nonexistent`; only maintainer lifecycle
tools used Python to own Core start/stop, explicit mining and public block import.

| Owned workflow | Qualified result |
| --- | --- |
| Exchange |10,000-unit Standard/MW deposits, default24 settlement, permanent credit aliases/receipts, grouped batch with three same-destination outputs, original reorganization/restart recovery, Standard withdrawal; final4,988 units and12 withdrawal fee units |
| Offline treasury | Actual cold native backup/restore/full scan, Standard/MW ownership, original grouped PSBT signing/import/publication,4,500 inbound and200 outbound; final hot9,282 units,12 treasury fee units |
| Distinct-role consolidation | Two MercaWeave inputs/one authorization,6-unit fee, source9,376/target1,900; original customer obligations preserved and internal receipt excluded from customer deposits |

Python and TypeScript each verified25 public-format assertions across exact fee
allocation, settlement boundaries, manifest digest, original signed transaction,
portable PSBT, canonical treasury envelope and exact Unicode/integer event body.
Go verifies both reverse reference results. This format qualification is separate
from actual signature acceptance by pinned Core; it is not a claim that a parser
establishes cryptographic validity. Direct live SQLite interchange is unqualified.

All original failed attempts remain. These include mock parameter/name mistakes,
fee preflights that dispatched nothing, correct Core catch-up holds, a test writer
limit after completed signing, and a copy-only backup gate. The completed native
signature was recovered from its exact original journal and published once;
no resigning or ambiguous replay occurred. No test or requirement was disabled.

`SDK10-SCOPE-001` is a corrected MEDIUM Go metadata defect: trusted generated
activation heights were redacted by a general observation copier. Exact numeric
scope now survives canonical copying. Only the exact former group-binding
projection at the same endpoint/wallet and independently matching complete
network can upgrade; the original is retained atomically. Other mismatches fail.
Accepted Python/TypeScript, Core,110 frozen hashes and native11/48 inventories
remain unchanged.

## Restrictions retained

All six inherited matters remain: SDK3-BUILD-001 restricted setuptools builds;
100/101 maturity distinction; repeated-destination Core construction restriction;
SDK4-HISTORY-001 internal Core history costs; LOW SDK9-NATIVE-003 Node24 exit
allocation with qualified Node22 evidence; MEDIUM SDK9-GROUP-001-PYTHON serialized
group completion for portable export. Go retains its qualified canonical bounded
group export. The explicit Python-v1/TypeScript-v1 group recovery attestation
grammar restriction also remains documented.

Qualification covers the pinned Linux amd64/Go1.27.5 development baseline. Go race
detection does not establish C memory safety; native sanitizers do not establish
Go concurrency correctness. Unchanged shared engines were not rebuilt merely for
this phase. There is no physical-isolation proof, complete trading-ledger claim,
universal size/fee benefit, guaranteed settlement/finality, distributed exactly-once
claim, additional-platform release qualification or stable publication. SDK10.12–16
and later owner release milestones remain separate.

See the [developer guide](../../go/EXCHANGE.md) and executable
[safe planning example](../../../sdk/go/examples/exchange/main.go).
