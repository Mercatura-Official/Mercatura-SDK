# Configuration, concurrency and operations

The generated [API reference](api.md) preserves exact option interfaces and callable
signatures. Set application policies explicitly; defaults are not financial consent.

| Configuration | Default or qualified limit | Meaning |
| --- | --- | --- |
| `RPCClient.timeoutMs` | 60,000 ms | Absolute operation budget, including preparation/queue/retry |
| `RPCClient.maximumRetries` | 2, configurable 0–2 | Classified read-only retries; no automatic financial retry |
| RPC response budget | 64 MiB default | Larger explicitly configured responses remain bounded |
| RPC queue | 1 active, 256 waiting | Deadline/cancellation include queueing |
| Native work queue | 4 active; 256 outstanding in total | 16 MiB per input job; 32 MiB accepted copied-input budget |
| Native Argon2 work | 2 globally active | Existing profile: 64 MiB, 3 passes, 4 lanes; contention fails boundedly |
| SQLite statement cache | 128 templates | Evictable cache; not a lifetime record limit |
| SQLite returned data | 32 MiB | Bounded result materialization |
| Merchant confirmations | 6 | Configurable original invoice policy |
| Exchange confirmations | 24 | Separate configurable exchange policy |
| Webhook timestamp tolerance | 300 seconds | Inclusive; notifications only |
| Webhook attempts | At most 6 total | Includes initial attempt |
| Default retry delays | 15, 60, 300, 900, 3,600 seconds | Fresh timestamp/MAC; original event/body |
| Webhook work | At most 16 events per `step` | Transport 1 active/16 waiting |
| Webhook payload/response | 262,144 / 65,536 bytes maximum | Response budget includes raw headers and body |

Work-specific policies expose bounded pages, candidates, inputs, group trials,
history batches, resource limits and deadlines. Inspect actual policy constructors
before changing a setting. Optional operator disk/record quotas control capacity;
they do not establish financial authorization or erase existing ownership. Routine
history uses indexed keyset queries. No arbitrary lifetime record ceiling permits
discarding old financial identities. SDK-side bounds do not remove inherited
Core internal wallet-history RPC cost (`SDK4-HISTORY-001`).

## Resource ownership

Close each `RPCClient`, wallet view, `SQLiteExchangeStore`, `WalletDatabase`, event
store, submission journal, encrypted wallet and native handle when its owning
application task ends. Do not close shared parent resources while another task
still owns them. Constructors/imports perform no implicit financial action.
SQLite opening and native loading are explicit. Use dedicated private local
directories, owned mode700 directories/mode600 files, and trusted paths. Financial
databases reject unsafe symlinks, aliases and unsuitable file ownership.

Use one outer qualified transactional controller per mutation. Do not nest storage
transactions or perform RPC/native/HTTP work inside an open SQLite transaction.
Async native work retains inputs until completion; explicit close prevents new work.
Abort cancels queued native work and rejects the local caller, while already-running
native work drains safely. Go's later context semantics are a separate qualification.

Immutable operation IDs, permanent financial claims, SQLite compare-and-set state
and input reservations protect concurrency across handles/processes. A worker lease
for monitoring or notifications can expire; a financial claim does not become
spendable merely through elapsed time. Webhook attempt leases consume interrupted
attempt slots and preserve durable retry deadlines. Acknowledgements and consumer
state are independent per application consumer. Distributed exactly-once delivery
is not claimed.

## Errors and recovery

All124 established identifiers appear in `ErrorCode` and `REGISTRY`.
`MercaturaError` and category subclasses preserve stable code, execution outcome,
safe metadata and applicable original Core error information. Use code/category,
not text matching. `ExecutionState.NOT_SUBMITTED` differs from `AMBIGUOUS` and a
known submitted result. Resource exhaustion, compatibility failure, unavailable
history and financial holds remain distinct from a verified negative result.

Cancellation before submission can establish no execution; after possible submission
it cannot. Keep original signed bytes, transaction identity, claims and journals;
reconcile the original operation. Never infer safe replacement from a retryable
transport category alone. Credentials, private backup contents, notification keys,
private wallet handles and sensitive PSBT/private exports must not enter logs.
Operational telemetry reports bounded safe observations and cannot grant readiness.

MercaWeave selection/consolidation policies operate only on eligible shared
authorization within approved custody. Potential signature, size, fee, storage and
congestion benefits depend on actual inputs. Keep distribution, retirement,
namespace, backup and recovery evidence permanent; configure limits explicitly.
Standard PQ remains the separate-authorization alternative. A timer, callback,
preview, notification or successful cryptographic operation never authorizes spending.
