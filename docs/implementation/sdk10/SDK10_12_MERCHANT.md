# SDK10.12 — merchant integration

Status is governed by [qualification](SDK10_12_QUALIFICATION.json), the
[interface map](SDK10_12_INTERFACE_MAP.json), and synchronized acceptance records.
Code presence alone is not acceptance. The subphase targets SDK10=78% and
overall=86.68% only after its separate accepted commit and authoritative push.

The Go merchant package implements the accepted SDK8 observable scope through
55 reference declarations and165 reviewed class methods. Immutable invoice and
payment values, sealed source/issuer adapters and typed original-operation
pipelines replace superficial class duplication. Merchant state borrows the
existing exchange22 SQLite owner; no database engine, migration catalogue,
cryptographic engine, external Go module or application service was added.
See the [developer guide](../../go/MERCHANT.md) and
[executable regtest metadata example](../../../sdk/go/examples/merchant/main.go).

## Implemented scope

Permanent Standard PQ/MercaWeave receiving ownership, idempotent invoices and
original issuance recovery retain immutable obligations, policies and ownership
evidence. URI parsing preserves exact hundredth-MCA amounts and literal plus.
The QR integration passes exact bounded UTF8 bytes to a trusted L/byte-mode
renderer; image backends and scanner qualification remain integrator-specific.

Native public synchronizers and full Core deposit monitors supply bounded
receipt, chain/mempool, history, acknowledgement and reorganization evidence.
Exact aggregates may exceed signed64. Unknown current values remain unavailable.
Partial/excess/late/expired/cancelled accounting, configurable six-confirmation
settlement, permanent discovery identities and original review policies are
independently qualified. Approximate15-minute settlement at150-second target
spacing is an estimate, never guaranteed time or finality.

Four deployment modes, immutable processor configuration and durable application
grants enforce merchant/wallet/approval scope at execution boundaries. Public
readers and deployed watch-only monitoring retain no private owner. The public
independent consolidation facade reconstructs its whole planner graph. Explicit
owner-side watch mirroring remains distinct from a watch-only deployed service.

Refunds require explicit destinations and original invoice-linked budget claims.
Submitted amounts remain part of permanent reserved budget; confirmation never
reopens that amount for another refund. Typed payouts preserve immutable ordered
batches, repeated-destination associations, exact allocated fees and minimum
liquidity. Consolidation retains the actual specialized engine, fixed grouped
inputs, native signing and independent internal-target receipt. Public cold
manifests, actual backup/restore, deterministic merchant custody namespaces and
signed PSBT handoff qualify cold-to-hot and hot-to-cold operations. No financial
action follows from a discrepancy, preview, schedule, balance or notification.

Original merchant notification bodies and stable identities survive durable
outbox-to-event-stream commit, release failure, independent replay and restart.
Full body grammar and scope are checked before delivery. The outer established
SDK4 event profile remains unchanged. Authentication and actual webhook delivery
remain the separate SDK10.13 acceptance gate.

## Independent qualification

The current accumulated source suite has1071 deduplicated passing leaf cases.
Its race evidence is the exact1071-case union of unchanged accepted SDK10.11
cases and current affected/new Go cases. There are72 new cases, including70
merchant leaves, one exchange lifecycle regression and one public wallet planner
regression. Physical additional contexts are recorded separately, including
strict cgo, ASan/UBSan/LSan, two actual SIGKILL stages,15129 URI fuzz executions,
isolated module consumers and public-format verification. Race detection does
not establish native C memory safety; sanitizer checks do not establish Go
concurrency correctness. Unchanged native-engine sanitizer evidence is reused
only for matching engine inputs; this phase instruments the Go/cgo adapter.

Owned Go application binaries ran with `PATH=/nonexistent`. The main chain
advanced216→234; the separate cold fixture imported original public blocks to234
with P2P disabled. Source coinbase18 and original faucet change funded the test
once under distinct durable intents. The first unclassified synthetic finance
wallet remains excluded from financial execution; a clean permanent-allocation
wallet supplied independently reconciled treasury history. All three reserved
offline inputs remain unspent. Both owned nodes are stopped.

| Original merchant operation | Value in base units | Fee | Qualified behavior |
| --- | ---: | ---: | --- |
| Partial refund |60|6| Explicit destination; original claim/bytes and confirmation retained. |
| Remaining full refund |440|6| Original500-unit invoice remains;500 reserved/submitted, zero available. |
| Repeated-destination payout batch |100+100|6| Two distinct ordered recipient associations; exact conserved fee allocation. |
| Group consolidation |1900 to target|6| Two1000-unit MercaWeave inputs, one authorization group, independently verified internal receipt. |
| Offline cold replenishment |200|6| Actual separately signed PSBT, original-only import/submission and confirmation. |
| Hot-to-cold transfer |200|6| Namespaced public custody pin and explicit original financial pipeline. |

The actual original funding block was invalidated, reducing the main chain to216.
Current invoice settlement fell to zero, further refunds were held and all six
signed original financial transactions survived. Reconsidering that exact block
restored the same234-height tip, current eligibility and permanent refund budget
without signing or publication replay. The source monitor preserved500 observed
and500 SDK-accounted units for the original invoice throughout.

Python and TypeScript each pass53 checks against Go's exact URI/QR profile,
wallet binding/source identity, invoice/handling/deployment policies, receipt and
snapshot records, large accounting aggregates, settlement/disposition records,
original notification body, six actual signed transactions, custody manifest and
signed PSBT envelope. Go verifies both reference languages' reverse records.
This establishes the tested public formats; no shared live-database claim is made.

## Findings and retained restrictions

`SDK10-MERCHANT-001` (MEDIUM, resolved before acceptance) records a code-inspection
finding in the unaccepted sealed bridge: a nested store lifecycle read could
deadlock behind a pending Close writer. The bridge now uses its already-held
atomic lifetime lease. Explicit pending-Close regressions pass. Merchant receiving
scripts and internal/cold targets are mutually exclusive in either assignment
order. The new event bridge validates complete original body grammar.

Failed and incomplete attempts remain preserved. These include fixture compile
mistakes, a duplicate synthetic customer identity, root versus wallet-scoped
creation evidence, an intentionally stale independent consumer, a refund claim
before its authorization event was consumed, the immutable SQL trigger correctly
rejecting a malformed-body test update, and bounded test writer/path corrections.
One reorganization controller receipt writer failed after a passing Go assertion;
the already-invalidated state was rechecked read-only before original recovery.
No failed financial operation was automatically recreated or replayed.

All six inherited matters remain open: SDK3-BUILD-001 restricted Python build
controls;100/101 coinbase policy distinction; repeated-destination Core RPC
construction restriction; SDK4-HISTORY-001 internal Core history cost; LOW
SDK9-NATIVE-003 Node24 OpenSSL24-byte exit allocation with Node22 clean evidence;
and MEDIUM SDK9-GROUP-001-PYTHON serialized Python group completion for portable
exports. Go keeps canonical bounded group export. The explicit Python-v1 versus
TypeScript-v1 group attestation grammar restriction also remains.

No Core, consensus, wallet policy, frozen specification, accepted Python,
accepted TypeScript, native artifact or historical qualification input was
changed. Linux amd64 development qualification, caller-owned QR renderers,
at-least-once notifications and inherited Core limitations remain explicit.
SDK10.13–16 are mandatory before SDK10 completion. SDK11/12 have not begun.
