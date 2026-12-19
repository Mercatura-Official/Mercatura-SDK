# SDK8.5 receipt accounting implementation notes — gate open

SDK8.1–4 are accepted at44a4f4f,25%/73%. This document specifies the next implementation; it is not qualification evidence.

## Reuse and source boundaries

Use WalletSynchronizer, WalletStateStore.audit_page/output, existing provider identity/headers and public wallet data for native Standard/MercaWeave monitoring; no private signing handles. Use DepositMonitor/WalletHistoryPager and the existing independent accounting-event consumer/ack machinery for RPC-backed monitoring. Validate merchant+wallet+genesis/source bindings before attribution. Trusted source adapters may consume observations, never webhook payloads as financial proof. Custom blockchain providers retain the qualified SDK6 trust contract.

Only ingest financially relevant source records when applicable ownership/history/recovery readiness is established. A source that is catching up remains held; expose known durable information as incomplete, without presenting missing observations as zero or final. Provider/ledger anchor and revision must remain coherent before and after each bounded batch. Source status/readiness never constitutes spending approval.

Native wallet outputs remain permanent after spending; SPENT does not erase incoming receipt identity or its creation block. Native audit pages are permanent, indexed and resumable. Persist cursor and a fingerprint of the last consumed native audit record; a restored/forked source with a missing or conflicting prefix must hold rather than silently reset. Core adapters reuse existing event replay/ack. Acknowledgement follows or joins the merchant SQL commit; interruption must replay idempotently. No cross-system exactly-once claim.

## Permanent attribution and new assignments

Receipt key is genesis+txid+vout, deduplicated across sources. Check immutable amount/script/coinbase and the permanent invoice/merchant/wallet assignment. Conflicting immutable observations persist a reconciliation hold, with no overwrite or duplicate credit. Amounts use exact integer units; protocol-facing values use Amount. Zero-value outputs remain in the underlying wallet history and cannot satisfy a positive invoice.

A native prepared address can receive funds before merchant assignment, or an observation can race the association transaction. Never consume and permanently forget an unmapped output. Replay the qualified source's indexed outputs for every newly published invoice assignment; use the stable INVOICE_CREATED outbox sequence and a durable one-at-a-time replay cursor. New address association, source-event consumption and existing-receipt revalidation are separate bounded work channels. Core normalized-history address matching is also reusable. No rowid/VACUUM-dependent cursor, unbounded SUM or full-history allocation.

## Exact totals and meanings

Maintain incremental per-invoice projections in the existing SQLite store, added through a qualified versioned migration. Per-receipt projections make replays and status reversals idempotent. Historical aggregates use Python integers and canonical decimal strings, including sums above individual protocol MAX_MONEY. Do not feed historical totals into Amount without range validation.

- Requested: immutable invoice obligation.
- Known observed: sum of distinct, authoritatively recognized incoming outputs ever recorded; retain evidence after conflict/reorganization/spending.
- SDK accounted: amount durably recorded once in the SDK receipt journal. This can equal known observed after an atomic commit. External merchant ledgers retain their own authority and acknowledgements.
- Confirmed: currently active-chain receipt subtotal at a verified complete source anchor; unknown/incomplete evidence is exposed separately, not converted into guaranteed zero.
- Settled: merchant-policy eligibility/effects implemented and separately qualified in SDK8.6; keep unavailable until that gate is established.
- Refunded: explicit original-linked refund evidence implemented in SDK8.9; do not infer it from arbitrary outgoing transactions.

Changes in confirmation/active-chain status update projections by exact deltas. No duplicate financial effect from repeated observations, replay or provider changes. Persist source completeness, revisions and cursors with the local mutations. Reads without a live source are snapshots with their recorded anchor; they do not assert current settlement. Record first merchant-observation UTC seconds and discovery provenance. Late discovery is not proof of original broadcast time; preserve uncertainty and leave explicit late disposition to SDK8.7.

## Following gates

SDK8.6 reuses ConfirmationPolicy with merchant6, preserves exchange24 and maturity100/101. Reevaluate threshold crossings on changed tips, including receipt blocks that remain active while later blocks are disconnected. Add indexed required-height/eligibility tracking or reuse the qualified work-queue approach; do not scan/materialize lifetime history in one call. Keep receipt confirmation, settlement, fulfillment and refunds independent.

SDK8.8's approved webhook contract applies only to notification delivery. SDK8.9–11 reuse existing approval/reservation/signing/PSBT/submission/treasury/consolidation engines; uncertain originals are never reconstructed. Full actual Core merchant financial flows, watch-only/restart/backup, full source/wheel, generated properties and integrity gates remain mandatory at8.15. No Core change, new cryptography/dependency/backend or SDK9.
