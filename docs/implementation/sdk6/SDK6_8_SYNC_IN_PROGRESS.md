# SDK6.8 implementation continuation (not acceptance)

Accepted predecessor: SDK6.7 at9cdbe30ce65e0fdad46f1583267edb505de801b2.
Accepted SDK6=37%, overall54.44%. This is staged work, not a new approved design phase.

The first implementation extracts transaction-local output/history update helpers
from the qualified storage primitive, retaining its public transactions and guards.
They allow atomic bounded chain-event/checkpoint batches with revision compare/update.
Run targeted storage tests before using them; no controller or financial readiness
is accepted yet. Do not count implementation notes as qualification.

Remaining mandatory work:

- Bounded per-input/output processing; one block/transaction cache; durable continuation.
- Persistent active/historical block anchors for bounded reorganization recovery.
- Dirty address discovery horizons: existing/imported/watch-only addresses conservatively
  start at0. Fresh SDK-issued derivations may use a verified lower-bound chain anchor;
  invalidated anchors reset the horizon earlier. New addresses invalidate completeness.
  Do not silently omit old funds or rescan all history for every ordinary new address.
- Explicit queue/checkpoint state for a bounded captured mempool snapshot, preserving
  ancestor-before-child order, restart progress and current-versus-historical evidence.
  Pinned getrawmempool verbose exposes depends; sequence is available nonverbose.
  Do not infer disappearance from unavailable data or materialize lifetime history.
- Unknown/conflicted/unconfirmed states and affected submission holds; no implicit
  reservation release or transaction recreation. Reorganizations hold readiness.
- Exact confirmed/unconfirmed/immature/reserved/available balances, bounded pagination
  and durable accumulation; incomplete scans expose availability as unknown.
- Normal coinbase selection101 confirmations; consensus candidate maturity100 preserved.
- Native-free watch monitoring, isolated Core funding/discovery/maturity/reorg tests,
  source/fresh wheel, migration/restart/concurrency and applicable safety checks.

Use existing provider7, custody6, address4 and storage5. Core remains unchanged.
Global financial execution is still closed. Keep schema migrations atomic and
historical financial/ownership evidence permanent. Temporary scan-work cleanup must
never delete financial records or make duplicate execution possible. No independent
MercaWeave wallet work or new dependencies are authorized.
