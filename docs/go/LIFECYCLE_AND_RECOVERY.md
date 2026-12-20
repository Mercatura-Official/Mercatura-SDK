# Go resource ownership, cancellation and recovery

Use explicit contexts and Close boundaries. Constructors start no financial
worker; imports do not connect, load native libraries, open wallets or select a
network. Long-running polling/delivery requires an explicit caller-driven Run or
Step. The caller owns its goroutines, queue policy and shutdown order.

## Construction and zero values

The [API reference](API_REFERENCE.md) documents every exported signature and
constructor. Immutable validated identities/addresses/endpoints/transactions and
resource controllers require successful construction. Monetary zero amounts are
valid. Zero policies/options select defaults only where their guide/type contract
states it; a zero bool is never general financial authorization. Zero native,
wallet, storage and integration controllers are invalid or closed. Value records
and enum sentinels may represent missing/unknown evidence, not readiness. Distinguish
an absent `rpc.Field` from an explicitly present zero. Native handles are opaque;
ordinary managed secret representations do not promise erasure.

| Owner or facade | Ownership and shutdown |
| --- | --- |
| `rpc.New` | Owns physical connections; root Close cancels wallet scopes. Child Close affects that child. |
| `native.Open` | Owns verified native adapter/handles; close wallets/secret handles before library. Dispatched native work drains before resource release. |
| `wallet.OpenDatabase` | Owns SQLite database. `OpenEncrypted`/creation transfers the documented database ownership on success; borrowed aliases must not be independently reused after Close. |
| `wallet.Encrypted`, `Session`, derivation managers | Custody owns its native authority; controllers borrow stated owners. Lock revokes subsequent authority; completed signing evidence remains durable. |
| `exchange.OpenStore`, `events.OpenStore`, `transactions.NewJournal` | Own storage connections. Close drains admitted operations; aliases share closure. |
| `exchange.NewExchange` | Borrows RPC and Store. `OpenExchange` owns its newly opened Store. Registry/accounting/financial controllers borrow explicit dependencies. |
| `merchant.NewStore` and merchant APIs | Borrow the exchange Store/public source. Read-only/watch gateways retain public graphs; owner-only mirroring is separate. |
| `events.NewPoller` | Borrows RPC and CheckpointStore. Close cancels polling; trusted application callbacks must return. |
| `merchant.NewWebhookDispatcher` | Borrows stores/secrets and a supplied transport; owns a transport it creates. Close cancels/drains admitted delivery. |

Create private owned directories0700 and regular0600 custody/database/backup files
with no symlinks or extra hard links. Keep original evidence and backups on durable
storage; temporary directories are suitable only for disposable examples/tests.
Do not concurrently share one live SQLite database between languages. The approved
interoperability surfaces are exact transaction/PSBT and portable authenticated
backup/recovery records. Custom provider implementations need independent qualification.

## Context and concurrency outcomes

Use a parent application context and per-operation deadlines. Cancellation before
dispatch can establish no dispatch; cancellation after possible execution cannot
prove signing, a committed database transaction or remote submission did not
happen. Inspect execution outcome, compatibility and recovery fields through
`errors.As` to `*errors.Error`; use `errors.Is` for stable SDK code identities.
Error wrapping preserves machine-readable state while diagnostics redact sensitive
contents. Keep numeric Core codes separate from SDK codes. Unknown execution is
not proof of failure. Never automatically recreate an uncertain financial operation.

Native operations are bounded and explicit. Once dispatched, cancellation may
return only after safe completion/cleanup; it does not mean expensive work was
never performed. Close, wallet Lock and authority epochs prevent future private
operations while preserving completed original signatures, reservations, signed
bytes and reconciliation holds. Go race detection and native sanitizer evidence
have different scopes; neither proves the other's memory/concurrency properties.

Use immutable requests and permanent idempotency IDs. Do not mutate caller-owned
parameter maps, slices or callback state during an operation. Constructors that
copy records return immutable values; accessors return copies where documented.
Financial claims, worker tokens, immutable batch membership and execution-boundary
grants prevent duplicate concurrent authority. Stale workers cannot replace the
original operation. Bounded pages, queues and pending-work limits are resource
controls; there is no arbitrary lifetime ceiling on permanent ownership/history.
SDK-side history paging does not bound inherited Core internal history RPC costs.

## Offline signing, backups and readiness

Independent online wallets use public Core chain data, their own encrypted custody
and approved native signing. Watch-only monitors retain no private wallet handle.
Offline signing exports the original PSBT and explicit recipient/previous-output
obligations, obtains separately authorized signatures in isolated custody, then
imports and validates the same original operation. Preserve unknown portable fields
and exact output order. MercaWeave/mixed signatures must satisfy their actual
eligible shared group structure; random signature bytes need not match between
languages if the compatible algorithms/formats verify correctly.

Keep original signed bytes and journals permanently. A network error after submit
requires read-only reconciliation of that exact transaction, never automatic
replacement. A concurrent lock or cancellation cannot discard completed evidence.
Exchange and merchant budgets include existing signed/submitted obligations until
a qualified reconciliation establishes disposition. Matching balances alone do
not establish ownership, complete history, accounting or withdrawal readiness.

Authenticated backup restoration starts held/locked as documented. Verify complete
ownership, original issuance, custody epoch, chain/mempool/history, accounting and
submission evidence independently before financial readiness. Historical discovery
must retain orphaned/removed transaction evidence. Full authenticated backups and
portable recovery records have different scopes; neither automatically proves
current synchronization. Perform recovery tests with owned synthetic data.

MercaWeave groups require the original permanent reservation/member ordering,
complete distribution ledger and retirement/recovery attestations. Go uses bounded
canonical export even when handles complete out of order. Python currently requires
serialized completion for portable group export; full authenticated backups retain
ownership. Python-v1 and TypeScript-v1 local group-attestation digests use different
retirement grammars: choose the explicit named format and preserve the original
attestation; automatic format guessing is not qualified. Core commitments and
transaction formats remain compatible. Appropriate shared groups can save bytes,
fees and congestion, but do not promise universal savings. Standard PQ provides
separate authorization. Shared custody, distribution, retirement and recovery
responsibilities remain explicit under configurable integration policies.

## Deployment limits and maintained restrictions

SDK10 qualifies development on the stated Linux baseline. Final security,
additional platforms and stable-release authorization remain SDK11–12 work.
No mainnet financial activity or production wallet is used for qualification.
Application deployments must independently provision native libraries, private
storage, trusted callbacks, credentials, notification secrets and safe operator
procedures; no hosted processor or hidden server is bundled.

All six inherited maintenance matters remain in the
[finding register](../implementation/sdk10/SDK10_FINDINGS_REGISTER.json): restricted
Python setuptools builds;100/101coinbase policy; repeated-destination Core RPC
construction (not consensus); inherited Core history costs; Node24's independent
24-byte OpenSSL exit allocation (Node22 sanitizer evidence remains qualified); and
Python concurrent portable group export. SDK10 does not modify Core or the accepted
Python/TypeScript implementations to close these matters.
