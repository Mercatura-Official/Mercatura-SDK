# SDK9.13 events and authenticated webhooks

The TypeScript event and webhook services implement the owner-approved SDK8
notification contract over the existing SQLite/event architecture. No new
database, native cryptography engine, runtime dependency, public server or
financial authorization path is introduced. Native wallet custody remains
separate from dedicated notification secrets.

Exact interfaces are recorded in `SDK9_API_INVENTORY.json`. Qualification,
package content and source/evidence digests are in `SDK9_13_QUALIFICATION.json`,
`SDK9_13_PACKAGE_QUALIFICATION.json` and `SDK9_13_IMPLEMENTATION_SNAPSHOT.json`.
The [webhook guide](../../guides/typescript/webhooks.md) documents exact framing,
TLS/address policy, retry scheduling, durable recovery, secret/resource ownership
and maintained limitations. The
[synthetic authentication example](../../../examples/typescript/webhook-auth.mjs)
starts no network, wallet or financial operation.

Qualification passed34 unique cases across two source and four independently
installed runtime/module contexts:68 source executions,136 installed executions
and8 import/declaration checks. Eighteen adjacent existing event/merchant-scope
cases also passed. The123-module package contains499 exact inventoried files,
378 runtime exports,180 explicit type exports and246 declaration files.

All four approved cross-language reference vectors match exact frame and MAC
bytes, including UTF-8/binary payloads and unsigned64 timestamps beyond signed64
and JavaScript safe-number ranges. HMAC-SHA3-384 uses the established Node provider;
well-formed codes use the constant-time comparison API. Timestamp tolerance is
exactly300seconds, inclusive. Invalid encodings, duplicates, altered exact bytes
and excessive resources fail validation.

Real owned loopback TLS tests verified original-hostname/certificate validation,
explicit administrator IP pins, no runtime DNS, no redirect following, raw
header/body response bounds, absolute deadlines, cancellation and no second-pin
POST after uncertainty. The persistent SDK8 synthetic certificate/key were reused;
no native backend or mature chain was rebuilt.

Durable tests verified six total attempts with15/60/300/900/3,600-second delays,
fresh timestamp/MAC and unchanged event/body on retry, independent consumer replay,
concurrent delivery leases, immutable subscription configuration, restart
deduplication, bounded indexed pending queries and permanent acknowledged identities.
Actual child-process exit after attempt reservation consumed that original slot.
Resume waited for both lease expiry and the durable retry deadline. Success
committed before acknowledgement recovered without another HTTP request.

Installed Node22 ESM and Node24 CommonJS applications each delivered58 preserved
SDK9.12 financial events through59 actual HTTPS requests, including one deliberately
failed response and an authenticated fresh retry of the original event. The
receiver permanently deduplicated that retry. Twelve actual event categories
included receipts, partial/excess/late accounting, settlement/confirmation loss,
refund authorization/submission/confirmation and reconciliation. These are
notification observations; the receiver created zero invoice, payment, refund or
financial-effect records.

Both applications ran with native addons disabled and Python absent from PATH.
They used copied stopped financial stores, verified unchanged financial records
and left the original SDK9.12 database byte-identical. No Core node, new block,
wallet, financial signature or submission was started. Completed Node22 delivery
was reused after a CommonJS harness helper-binding error; the untouched Node24
copy was resumed without recreating it or repeating Node22 delivery.

Two implementation findings were corrected: Node inspection hooks leaked a
build-only type import into installed declarations, and oversized frame identifier
text was encoded before applying its bound. Inspection hooks are now private
runtime details; an early text bound precedes UTF-8 allocation. Original diagnostics,
a bounded reproduction and corrected complete qualification are retained.

The evidence preserves291 physical unit occurrences,289 passes and two corrected
failures, with no skips or cancellations. One failure was a harness reuse of a
protected backup filename; the other reproduced the pre-allocation resource check.
The initial installed declaration attempt retains its two diagnostics, and the
first CommonJS carrier attempt retains its helper-rewrite error. These attempts
are not additional unique coverage.

MercaWeave and Standard PQ events use the same exact-byte authentication and replay
contract. Eligible shared authorization can reduce transaction size, fees, storage
and congestion when actual input structure permits it; notification receipt proves
neither eligibility nor spending approval. Preserve group distribution, retirement,
backups, issuance freshness and recovery evidence, configure policies explicitly
and retain Standard PQ for separate authorization. No universal savings or
distributed exactly-once delivery is claimed.

Pinned Core, native artifacts/exports, frozen inputs and accepted Python remain
unchanged. Historical evidence is reused on matching inputs, including110 frozen
hashes and3,840 checks. Keep SDK3-BUILD-001, coinbase100/101, ordered repeated
destinations, SDK4-HISTORY-001 and existing platform/production/security restrictions.
SDK9.14–16 and all SDK10 remain open; no SDK11 or public publication is included.
Accepted weight changes only after commit, push and direct authoritative verification.
