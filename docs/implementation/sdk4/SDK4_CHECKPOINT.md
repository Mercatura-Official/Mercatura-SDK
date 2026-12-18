# SDK4 persistent execution checkpoint

Latest owner authorizes completion of SDK4.17 and SDK4.18, then STOP before SDK5,
P2Pool or unrelated work. Core1.0.4 stays pinned and unchanged. Explicit owner
resolution separates bounded SDK resources from internal Core RPC prefix/scan
costs. SDK4-HISTORY-001 is deferred until the entire SDK is complete; future Core
correction requires SDK adaptation and a joint compatibility audit. Financial
completeness/fail-closed gates are mandatory; no unrestricted production claim.

Last synchronized HEAD f466771c85c0d7cf7b19817bc8779bd43d5b56f4. Accepted SDK4.16
remains91%; original overall32.28%, provisional revised38.20%. SDK4.17 checklist
8/20 verified now (40% unweighted;17 acceptance0%). Completed SDK4.16 b83a197/6ac792d and bounded settlement
5e8df10 preserved. Earlier checkpoint narrative is retained in Git history.

## Current preserved work, not accepted yet

Schema17 normalized bounded native wallet transaction/output storage, durable
leased read-only history cursor, address matching, reorg threshold-window revisits,
indexed Core/source identity audit, cached exact expanded financial categories and
strict revision/tip report publication. Receipt changes now invalidate source
contributions. Bounded UTXO candidate API labels incomplete inventory/liquidity and
retains strict legacy wallet_unspent semantics. Documentation/API facts updated.
No Core change, dependency change, blind mutation retry or historical deletion.

SDK4_17_NORMALIZED_SOURCE_QUALIFICATION.json:270 source tests PASS156.340s;110 baseline
hashes,139 SDK3 snapshot files and pinned Core integrity PASS. Focused18 tests
PASS107.230s include atomic native/deposit recognition, immutable outputs, fencing,
restart/VACUUM, corruption, keyset audit, schema16 migration and actual process exit.
Small live prerequisite PASS8.758s; no funds transferred. Earlier live batch failed
confirmation-loss threshold revisit; corrected and now rerunning (not counted PASS).
Earlier broad source run crossed an in-progress edit; no result counted.

Complete wheel qualification PASS270 tests/52 exact files, measured unit-only line
coverage82.23%; SDK4_17_NORMALIZED_PACKAGE_QUALIFICATION.json and
SDK4_17_INSTALLED_COVERAGE.json. Active owned session97211 corrected shared isolated
live Core batch workflow;23/24/25 reorg and single withdrawals already PASS, batch
completion remains pending. New capacity script12-payment prerequisite PASS; full
100003-payment run not yet started. Logs /tmp/sdk417-final-wheel.log
and /tmp/sdk417-integrated-live-final.log; recover results before repeating.
Next:recover live final result, fix genuine failures with focused regressions,
run new-path100003-payment fixture once (script sdk4_normalized_history_qualify.py,
expected1–3min, not yet started), audit storage closure matrix, record coherent
qualified correction commit/push, then complete17 report/security/requirements and18
final audit. Historical3840/16 and generated5000 evidence unchanged and reusable.
Prior7,000,157-linked-record/1m-workflow foundation and1,000,003-event/~36MiB replay
evidence remain valid; do not recreate those databases. Storage parent stays OPEN.

## Latest qualification recovery

270 source +270 fresh installed tests PASS,52-file wheel,82.23% in-process unit
line coverage. Corrected complete liveCore fixture PASS355.161s:250-member repeated/
mixed batch, exact fee/output mapping, PQ/MercaWeave, ambiguous single/batch sends,
deposit/withdrawal reorgs and23/24/25 settlement. Owned resources cleaned.17 checklist
13/20=65% unweighted, acceptance still0. Capacity session currently active (new
normalized100003-payment path only), log /tmp/sdk417-normalized-capacity.log;
small12 prerequisite passed. Recover it before retrying. Parent storage OPEN.

## Final reorg SQL seek correction

28e444d is committed/pushed/equality verified. New100003-payment capacity PASS
166.248s,600018 linked rows,290586624 bytes,37452KiB RSS; precise JSON retained.
Two-block actual Core UTXO candidate/filter proof PASS3.990s. Final focused source
financial/history cases16PASS11.198s (including missing identities, stale report
publication and bounded affected-history VM work). Cursor regression initially
used an inconsistent synthetic(height,txid) pair; fixture corrected, no pass claimed
for the failed run.

Audit found SQL's separate constant ancestor predicate rescanned visited prefixes:
10000-row diagnostic early122 vs late85232 VM steps. New single composite lower
bound preserves result semantics and seeks directly. Same-height10000-row diagnostic
new early99/late133 steps; real-store2048-row regression enforces constant bounded
work. No large fixture regeneration needed: capacity fixture uses unaffected normal
keyset/address/identity paths. Final source273/wheel273+coverage runners started;
logs /tmp/sdk417-acceptance-source.log and /tmp/sdk417-acceptance-wheel.log. Recover
results before repeating. Runtime now frozen pending gates. Storage parent OPEN
until closure report, mandatory regressions and authoritative synchronization.

## SDK4.17 qualification complete, awaiting acceptance synchronization

Final273 source tests PASS226.468s (gate228.240s),273 fresh installed tests
PASS230.301s,52 exact wheel files,83.14% measured unit line coverage. All20
checklist gates verified. Core/source/baseline inputs unchanged except qualified
SQL seek correction now committed/pushed/equality atbd5c642. Main normalized
implementation28e444d also synchronized. StorageA-K all verified in
SDK4_STORAGE_CLOSURE.json, statusQUALIFIED_PENDING_ACCEPTANCE_SYNC, not yet
accepted/closed until reports are pushed. No active owned test/Core processes.

Next:commit/push SDK4.17 qualification documents and traceability; verify remote
equality; record ACCEPTED receipt and storage closure, push/equality, then proceed
SDK4.18 final audit only. Reuse final273 source/wheel and live/capacity evidence
when hashes remain unchanged. Mandatory full historical18 suite remains required.
Stop at full SDK4 completion for owner acceptance; no SDK5 or Core edits.
