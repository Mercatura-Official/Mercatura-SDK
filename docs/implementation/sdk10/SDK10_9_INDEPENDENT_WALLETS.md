# SDK10.9 — Independent Go Standard PQ wallets

Go implements independent Standard PQ custody and transactions over the existing
qualified native engine and SQLite provider. Applications independently create,
lock/unlock, change passwords, import child keys, issue permanent addresses,
discover chain/mempool history, recover reorganizations, reconcile exact balances,
select/reserve inputs, authorize/sign, exchange offline PSBTs, submit and reconcile
original transactions, and authenticate/restore backups and portable records.
Private keys do not belong to Core. The version remains1.0.0-dev.

The [developer guide](../../go/INDEPENDENT_WALLETS.md) documents actual constructors,
zero values, ownership, cancellation, resource policies, contexts and readiness.
The [interface map](SDK10_9_INTERFACE_MAP.json) connects79 accepted declarations and
118 accepted methods to public Go interfaces or explicitly described compositions.
The [qualification record](SDK10_9_QUALIFICATION.json) contains exact case identifiers,
separate execution contexts, input/evidence hashes and limitations. Subphase
implementation commits and authoritative synchronization are recorded in
[the acceptance inventory](SDK10_ACCEPTANCE_RECORDS.json); acceptance advances only
after the corresponding commit is pushed and directly verified on authorized main.

## Custody and durable authority

`Encrypted` owns its database and opaque native custody; controllers borrow exact
owners. Creation/opening returns locked. Private sessions own adopted handles and
use explicit cleanup; there are no finalizer-based secret lifetimes or global
wallet state. Automatic lock defaults to300seconds and can be explicitly configured.
Local epoch revocation takes effect before later native dispatch. Durable
generation checks fence password changes and competing handles. Native C work
already dispatched is retained until completion; cancellation does not undo it.

Address operation IDs, coordinates, issuance and ownership remain permanent.
Derived and imported public records are copied; private seeds stay native except
explicitly consented portable export. Watch-only sessions and controllers reject
private owners. Offline custody cannot independently establish online chain
readiness. Native/SQLite libraries load only through explicit calls.

Every financial boundary rechecks immutable intent, one-time claim, current
ownership, custody generation/epoch, exact previous outputs, reservations,
recipient ordering and fee/resource limits. Each completed signature is retained
as partial PSBT evidence before another private input. Completed original raw
transactions survive later lock, cancellation, close and quarantine. Close drains
accepted work and bounded durable cleanup. Public submission retains no private
wallet/native owner and never automatically replays ambiguous execution.

## Discovery, resources and recovery

The explicit Core provider verifies network/version/pruning/tip evidence and
bounded responses. Default scans apply128 durable events per step with indexed
cursors, complete captured mempool processing, bounded dependency ordering and
reorganization phases. Unavailable possible spends cannot be treated as absence.
Newly mined captured transactions require positive active-chain evidence covered
by the completed local scan. Unknown/conflicted/orphaned evidence is retained.

Exact current-asset aggregates are separate from individually bounded amounts.
One MCA equals100 integer base units. Available funds stay unavailable until all
independent chain, history, recovery, cursor and financial gates pass. Candidate
selection defaults to4096 candidates/128 inputs with indexed pages, without
lifetime ownership/history ceilings. Normal coinbase selection remains101
confirmations. Serialized size, weight, verification cost and pinned Core's full
native fee-accounting size remain distinct. Repeated destinations remain distinct
ordered outputs; fees and unexpected remainders require explicit approved policy.

Backups use the existing SQLite engine's in-process backup API and established
MCA6BKP1 authenticated format. Native Argon2id/key wrapping/chunk authentication
remain unchanged. Default bounds are64KiB chunks,1GiB snapshot,128 copy pages,
120seconds and64MiB free reserve. Required submission journals cannot be omitted.
Restore authenticates every byte before SQLite parsing, validates custody,
identities, schemas and original financial evidence, then atomically publishes a
new owned private directory. It returns locked with unknown freshness and separate
issuance/financial holds. Historical recovery verifies independent attestations,
all relevant keys/addresses, full available history and the original journal.
An external assertion cannot erase known missing signed evidence. Recovery never
signs or broadcasts. Portable seed highwaters reject the exhausted2^32 sentinel
instead of truncating it. Plaintext exports explicitly consent to a managed record
buffer; Go cannot guarantee erasure.

## Qualification

Accumulated source qualification has910 unique current named leaf cases, including
104 wallet cases. The full909-case source and race runs are combined with one
appended execution-outcome regression; exact implementation hashes and unchanged
prior test bodies are verified. Three additional opt-in Go portable cases and
six owned live stage scenarios are recorded separately. Repeated source/race/
strict-cgo/sanitizer/consumer executions do not increase unique source coverage.
The record retains failed/incomplete harness and negative-test attempts.

Source, race, `go vet`, strict `cgocheck2`, AddressSanitizer,
UndefinedBehaviorSanitizer and LeakSanitizer gates pass, with leak detection enabled
and no suppressions. Actual native local revocation, concurrent lock/unlock,
automatic lock, completed signatures, generation changes, cancellation, close,
multi-owner partial signing and real SIGKILL after partial signing are qualified.
The process-kill parent requires cgo, matching its native-only child; the original
cgo-disabled harness failure is retained, with the affected package independently
rerun. Unchanged successful other-package evidence is reused by exact input hashes.
The killed child qualifies crash durability, not graceful-exit leak cleanup.
Race detection and C sanitizers establish distinct claims; existing shared native
and SQLite engines are not claimed rebuilt with the Go adapter instrumentation.

Structural fuzzing exercised1886 backup-header and158146 PSBT inputs. This is
format/parser qualification. Isolated copied-module application consumers pass
with cgo enabled and disabled, running with `PATH=/nonexistent`. The regtest-only
example compiles and executes creation/issuance/lock with no RPC/signing/spending.
No external Go module or Python/Node/JavaScript application runtime is introduced.
Native compiler/library and SQLite requirements remain explicit.

Actual public synthetic native authorization vectors cover eight network/input
contexts and16 digests/signatures. Go verifies Python and TypeScript signatures;
accepted Python and TypeScript each verify actual Go signatures in56 checks.
Each accepted reference also restores and verifies an actual Go encrypted wallet
archive in20 checks, including six permanent ownership records, opaque custody,
recovery holds, original signed evidence and repeated-output PSBT finalization.
Both produce reverse archives, portable seed/child records and new signatures
which Go independently restores/verifies. Randomized signatures need not be
byte-identical. These are portable authenticated artifacts, not simultaneous live
cross-language SQLite access. A TypeScript snapshot timeout under restricted child
execution is preserved; the unchanged accepted producer passes with its required
child-process allowance. Go performs its own SQLite snapshot in-process.

Owned live regtest reused nonce-verified merchant-main and a freshly verified
unspent mature coinbase13. Go ran with `PATH=/nonexistent`; Python only controlled
owned fixture lifecycle and two explicit synthetic blocks, height181→183. Pinned
Core accepted independent native Standard PQ signatures for an ordered online
payment with repeated recipients and an offline PSBT submitted by a watch-only
gateway. Each paid exactly6 units. Confirmed balances are19488 online and500
watch-only. Original signed bytes, PSBTs, claims, journals and authenticated backups
remain in persistent private qualification evidence. Restoration plus original
journal, independent attestations and full historical recovery reestablished the
same19488-unit balance and readiness. Both owned fixtures are stopped; all three
never-spend offline inputs retain their original values. No chain regeneration,
production access, mainnet use or financial replay occurred.

The confirmation harness first expected SUBMITTED instead of the actual positive
CONFIRMED result. That assertion was corrected and only the retained originals
rechecked. No transaction was signed or broadcast again. All six live scenarios
eventually passed; the failed attempt remains visible.

## Findings and retained restrictions

Three Go findings are corrected before acceptance: HIGH SDK10-DISCOVERY-001
unavailable mempool evidence reopening readiness; MEDIUM SDK10-READINESS-002
restored custody advertising derivation while issuance was held; and MEDIUM
SDK10-SIGNING-001 a later-input failure misclassifying already completed private
work as unsubmitted. Their negative cases and corrected independent qualification
are retained in the [finding register](SDK10_FINDINGS_REGISTER.json). No unresolved
SDK10 HIGH/CRITICAL finding remains. Accepted Python, TypeScript, native artifacts,
110 frozen hashes and pinned Core source/binaries remain unchanged.

All six inherited maintenance matters remain open: SDK3-BUILD-001 restricted
setuptools builds;100-confirmation candidate eligibility versus101 normal wallet
selection; Core repeated-destination construction restriction; SDK4-HISTORY-001
Core internal wallet-history costs; LOW SDK9-NATIVE-003 Node24 OpenSSL process-exit
allocation (Node22 evidence remains qualified); and MEDIUM SDK9-GROUP-001-PYTHON
concurrent portable group-export ordering. Python requires serialized group
completion and full authenticated backups preserve ownership. None authorizes
Core, consensus or wallet-policy maintenance here.

MercaWeave uses eligible shared authorization and appropriate groups may reduce
size, fees and congestion. Shared custody requires distribution, retirement and
group recovery evidence. Standard PQ remains the separate-authorization choice;
no universal benefit is promised. Go group/mixed/namespace/distribution/retirement
orchestration is SDK10.10; exchange, merchant and shared events retain their
SDK10.11–13 gates. This subphase does not grant their authority or acceptance.
Qualified scope is Linux amd64/Go1.27.5/cgo on the stated development platform,
not additional-platform, stable-release, anti-rollback, finality or certification.
