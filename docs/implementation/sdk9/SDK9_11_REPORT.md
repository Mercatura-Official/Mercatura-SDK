# SDK9.11 — Exchange integration

Status: qualified, pending commit and authoritative synchronization. Accepted
progress remains59%/79.54% until synchronization is independently verified.
SDK9.11 adds10 accepted percentage points:69% SDK9 and80.14% overall afterward.

The TypeScript exchange layer composes the existing Core RPC, wallet,
transaction, native measurement, SQLite22, permanent submission and bounded
storage components. It implements permanent receiving assignments with verified
backup, normalized deposit history, configurable24-confirmation settlement,
reorganization holds, exact accounting, independent durable consumers, permanent
credits, withdrawals and ordered batching. Consolidation preserves authenticated
group eligibility, independent target receipt proofs and distinct resource/fee
measures. Treasury workflows use public pinned offline manifests and original
Core-signed PSBT artifacts. Monitoring and execution controls remain independent
of financial authorization. See `docs/guides/typescript/exchange.md`.

The shared SQLite event schema has an auxiliary `(sequence,subscription)` index
for explicit bounded retention. Financial schema versions remain unchanged.
Routine history is normalized and indexed; inherited Core internal wallet-history
costs remain restricted. No runtime Python, npm runtime dependency, new database
backend, new cryptography or Core change is introduced. Connection-local storage
telemetry uses integer microseconds and is not durable financial evidence.

## Findings and qualification corrections

SDK9-EXCHANGE-001 — MEDIUM, corrected: after a submitted inbound replenishment,
a mismatched independent recipient receipt raised an error while leaving its
local state `SUBMITTED`. A regression reproduced the state discrepancy. The
branch now uses the same durable reconciliation hold as initial broadcast and
outbound treasury. The focused correction passed while preserving original raw
bytes, original submission identity and exactly one attempted send. Full package
and live gates remain independently required.

SDK9-EXCHANGE-002 — LOW, corrected: strict isolated package consumption without
`exactOptionalPropertyTypes` exposed four declaration errors in two structural
types combining optional fields with an exact JSON index signature. Equivalent
type intersections preserve accepted runtime behavior and emit declarations that
compile under both consumer settings. Runtime/package hashes independently prove
that the existing114-case Node22 source result remains applicable. The failed
strict-consumer attempt is retained; it is not reported as a successful package
qualification.

The established native LOW exit-allocation restriction and inherited Python
MEDIUM out-of-order portable group export restriction remain documented in
SDK9.7/9.10. Their accepted evidence is reused where the affected inputs remain
unchanged. No finding is silently closed by this subphase.

## Qualification evidence

The coherent114-case exchange/event matrix passed on both qualified runtimes:
228source executions, including114reused Node22 executions with exact unchanged
runtime/test hashes, and456isolated installed ESM/CommonJS executions. All eight
lazy-import and strict declaration checks passed. Package consumption disabled
Python access; import checks also disabled native addons. The exact package has
104modules and423files. Its SHA256 is
`662cc46ad7f0138deeacf65ea064980316a16ae8912ba7d36280bc42ae1e77b2`.
The API inventory records306runtime exports,159explicit type exports and208
compiler declaration files with exact callable signatures.

Another32Core-transaction/wallet cases and66storage cases passed. The Core cases
include new cancellation controls before journal preparation and after possible
submission. Generated financial interoperability passed256cases/768observations
per runtime in Node22ESM and Node24CommonJS against accepted Python behavior.
Each runtime's independent-process gate verified16permanent claim competitions
and one successful reservation from two workers attempting the same input,
followed by reopening and verifying original evidence.

All preserved unit attempts contain979physical occurrences:944PASS and35FAIL,
with zero skipped or cancelled. The35development/reproduction failures are
retained, investigated and superseded by passing affected gates. These physical
occurrences include repeated cases and do not represent979unique requirements.
Ten failed strict-build attempts and the four-diagnostic installed declaration
failure are separately retained in the machine-readable qualification record.

The actual owned live gate ran18successful application stages and one preserved
failed bootstrap attempt. The first attempt hit the established repeated-output
construction restriction5009/NOT_SUBMITTED before funding/signing/submission;
the harness used the qualified ordered path and retained the original receiving
addresses and cold backup. No Core or SDK guard was weakened.

Recorded live behavior includes Standard PQ and MercaWeave receipt recognition,
six distinct original funding outputs, duplicate-safe permanent credits,
independent consumer replay across processes, default24-confirmation settlement,
and loss to23confirmations while the receipt block remained active. Actual
external credit evidence and its explicit reversal were retained. A deliberately
withheld successful Core response produced an ambiguous withdrawal; recovery
reconciled the original bytes with exactly one send. Ordered repeated-destination
batching, grouped/mixed consolidation and independent target receipts passed.

Hot-to-cold treasury and original offline-signed replenishment passed with cold
network activity disabled and zero connections. A separate read-only check reused
the original restored cold copy and verified its funded1494-unit balance, owned
Standard PQ/MercaWeave addresses and original backup identity. It performed zero
new backups, restores, signatures, submissions or mining. Final exact balances
were989units in deposits,26382in hot custody and1494in cold custody. The1100units
sent to the external synthetic recipient plus35units of operation fees conserve
the original30000-unit exchange funding. The bootstrap faucet fee is separate.

Both existing owned chains finished at height164and stopped. The29new blocks
established necessary confirmation and financial gates; the mature chain was
reused. The reorganization invalidated/reconsidered one subsequent block and
never regenerated maturity. All three prior offline-signing inputs remain
unspent and reserved for their original qualification evidence.

Current integrity verifies110frozen hashes, unchanged historical validators and
inputs, pinned Core source/binaries and resolved blocking findings. The3840
historical checks and accepted792unique Python source/wheel checks are reused
from matching accepted inputs. Native11-artifact/48-export and sanitizer evidence
remain applicable to the unchanged addon/backend; no native build was repeated.
The76exchange declarations and102established store protocol method names have
actual TypeScript mappings; behavior evidence is separate from name inventory.
Compact tracked records retain evidence digests, exact attempt counts, package
inventory, traceability and source snapshot. Sensitive raw fixtures, backup files,
claims, logs and private owner records remain Git-ignored under`.qualification/`.

Production, additional platforms, direct live database interchange, public
publication and stable release remain outside this qualification. Coinbase
100/101 behavior, repeated-destination ordered construction, SDK3-BUILD-001 and
SDK4-HISTORY-001 remain maintained. SDK10 and SDK11 have not begun.
