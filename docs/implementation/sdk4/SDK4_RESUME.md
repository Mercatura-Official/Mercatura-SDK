# Current SDK4 resume summary

Authoritative repo main: https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK.
Last verified synchronized component:23cd2286f3879d9c5d49fb5e4f2153cbb16cd50d.
SDK4.1–11 accepted; last numbered phase11, weighted65%, overall30.20%.
SDK4-STORAGE-001 remains OPEN; do not start SDK5 or claim SDK4 complete.

Qualified components:0e765ff storage foundation,389ec88 capacity evidence,b068dbf stable
event sequences/replay,b759f63 shared journal lifetime/index fixes,8b71a54 bounded hold
epochs,366b62d explicitly provisioned streaming backup budgets. Pinned Core unchanged.

Current component: schema12 SourceReconciliation accumulator, local-only/non-authorizing.
Source bootstrap and dirty contributions advance in separately bounded batches, with
durable cursors, cursor/totals digests, FIFO work, exact integer deltas, restart/rollback
and source revision tracking. No Core calls or external financial effects.7 focused
source tests passed (100 deterministic status updates);47-file restricted wheel34
FOCUSED installed tests passed. All module changes/current fixtures must be preserved.
Full171 source/wheel evidence is historical for b759f63, not a fresh schema12 full run.

Next main work: integrate local totals with a bounded Core-backed history index and
settlement work. Existing DepositMonitor._poll still maps all assigned scripts,
SettlementEngine.poll/suspend_settlements still enumerate history, AccountingService
reconcile still materializes histories, and SDK3 EventPoller has a4096 lifetime tx map.
Do not close parent finding based on local accumulation alone.

SDK3 listsinceblock can return an unbounded downtime backlog; Core listtransactions
count/skip builds count+skip internally (read pinned transactions.cpp468–525), so
offset paging is not a scalable lifetime-history solution. Candidate is bounded
block/tx cursors using qualified Core getblockhash/getblock/gettransaction. Drain SDK3
header events even during catch-up to avoid its pending4096 limit before READY.
Unknown transactions/pruned data/deep reorgs must hold accounting, never claim absence.
A fresh SDK-created wallet's qualified empty origin may bound its birth scan only
with durable Core identity/zero-history evidence and later complete-wallet txcount
audit; existing/imported wallets require conservative history. Do not invent birth proof.

UTXO strict1000 completeness overflow still needs a truthful bounded candidate path.
Core trusted balance does not subtract locked outputs; do not present it as exact
eligible liquidity. Selected inputs need existing Core freshness/maturity/fee proofs.

Reuse prepared owned synthetic DBs via SDK4_ACTIVE_QUALIFICATION_RESOURCES.json.
Foundation7m rows and event1m replay/VACUUM evidence already qualified; no reseeding.
Fixture now schema11 unless current schema12 component opens/migrates it; verify
actual version first. No active owned Core node/background benchmark currently.

Cadence: SDK4_QUALIFICATION_CADENCE.md owner supplement; focused modified/adjacent
checks, optional --tests-pattern wheel helper, no redundant full or million runs.
Mandatory numbered regression/integrity and14/17/18 historical/major gates remain.
Owner continuation clarification: independent SDK4.12–18 implementation may proceed
while storage work remains open. Do not accept dependent functionality or final
SDK4.17/18 gates until the mandatory correction/qualification is complete. Retain-all
archival and nonessential tuning may be deferred with explicit production restrictions.

Current catch-up correction:19 focused source tests (3 new/16 adjacent),3 final
installed tests plus16 unchanged adjacent installed tests;47-file exact wheel.
Drains before producing, processes unready checkpoints, requires actual current tip
before READY. See SDK4_STORAGE_001_CATCHUP_QUALIFICATION.json. Commit/push next,
then begin independent12 planning; storage acceptance stays OPEN. No running jobs.

Independent12 now IN_PROGRESS: consolidation.py read-only previews,6 new/2 adjacent
source and8 installed tests,48 exact wheel files. No financial execution/scheduling
implemented; see latest checkpoint and CONSOLIDATION guide. Next common execution
requires distinct internal source/target provenance (self-transfer costs fee only),
explicit auth and existing durable broadcast/ambiguity primitives. Do not count it
as a customer withdrawal or fabricate a customer deposit. Accepted65% unchanged.
