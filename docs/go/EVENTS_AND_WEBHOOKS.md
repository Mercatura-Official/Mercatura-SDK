# Go events and authenticated webhooks

Development version `1.0.0-dev`; qualified Go 1.27.5, Linux amd64. See the
[SDK README](../../sdk/go/README.md) and [merchant guide](MERCHANT.md).

`events.StreamIdentity` binds an RPC endpoint, source, stream, wallet and full
network identity. `events.LocalIdentity` binds a public local source.
`events.OpenStore` owns its SQLite connection and must be closed. A `Poller`
borrows its RPC client and `CheckpointStore`; close those owners separately.
SQLite is the bundled qualified provider. Custom `CheckpointStore` providers
require independent durability qualification. `NotificationTransport` is the
optional hint-provider protocol; no ZeroMQ implementation is bundled.
`ZMQCapability` reports capability; a hint never replaces RPC reconciliation.

Call `Poll(ctx)` or the blocking, context-aware `Run(ctx)` explicitly. Neither
constructor starts a worker. `Subscribe`, bounded `Read`, `Acknowledge`,
`DeliveryFailed`, `CloseSubscription` and `PruneAcknowledged` preserve consumer
isolation and permanent sequence identities. `Consume` acknowledges after a
successful callback. Callbacks are trusted application code and must return
promptly and honor cancellation through their captured context. A callback
failure does not prove its external effect was rolled back. Make effects
idempotent under the original event identity. Delivery is at least once.

`merchant.EventIdentity` and `NewEventStream` preserve the original inner
merchant body (`LOCAL_OPERATION`) through the shared stream. The accepted outer
SDK4 envelope retains `RPC_POLLING`. Publish and read bounded pages (maximum128)
without materializing complete history. Independent consumers retain independent
checkpoints. Reorganizations emit observations and may hold financial readiness.
Notifications never independently authorize spending, refunds or fulfillment.

## Authentication and receiver

The [approved wire format](../merchant/WEBHOOK_WIRE_FORMAT.md) is unchanged.
`NewWebhookSecret` copies 32–4096 dedicated notification-key bytes. Provision them
separately from wallet secrets and RPC credentials. The immutable Go key has no
native resource or Close requirement; Go-managed memory is not guaranteed erased.
Its diagnostic representations are redacted. Keep its lifetime and distribution
under application control.

`WebhookFrame` encodes ASCII `Mercatura/MerchantWebhook/v1` plus NUL, unsigned
64-bit big-endian timestamp, unsigned16-bit UTF-8 event-ID byte length, exact ID,
unsigned32-bit body length and exact body. `WebhookMAC` uses established
HMAC-SHA3-384. `WebhookHeaders` emits the four canonical version1 headers.
`VerifyWebhook` rejects duplicate authentication fields, noncanonical timestamps
and codes, wrong authentication and skew greater than300seconds; ±300 is accepted.
Primitive frames permit UTF-8 IDs; HTTP IDs use the existing ASCII SDK grammar.
Timestamps remain uint64, including values above signed64. Body maximum262144bytes.
Authenticate exact bytes before parsing; never reserialize a body for verification.

`NewNotificationSecrets` owns an immutable reference map (1–128 entries), not a
wallet or secret-provider callback. `NewWebhookInbox` borrows public merchant
storage and binds one merchant, original sender and dedicated secret reference.
Initial configuration requires explicit owner authorization. Reopening validates
that exact configuration. `Accept` authenticates before JSON interpretation,
checks source/merchant/network identity, and atomically records a permanent inbox
identity with exact body bytes. An identical retry returns its original sequence;
an authenticated conflicting body under that ID is rejected. `Pending` uses
bounded indexed pages. `Acknowledge` records application completion without
forgetting duplicate prevention. Cancellation racing a database commit does not
prove rollback. Retry the original ID and body to recover the durable result.

The [safe executable example](../../sdk/go/examples/notifications/main.go) verifies
local authentication. Its optional `storage OWNED_PARENT_DIRECTORY` mode creates
a new private synthetic inbox and demonstrates duplicate prevention before and
after acknowledgement. It sends no network request and performs no financial action.
Its published example key must never be used outside tests.

## HTTPS dispatch and retries

Create a `WebhookEndpoint` with an HTTPS URL and explicit1–4 IP pins for DNS hosts.
Private destinations require exact explicit allowlisting; metadata/link-local,
unspecified and multicast addresses remain prohibited. `NewPinnedWebhookHTTPS`
verifies the original hostname and certificate (system roots, or explicitly
provided CA PEM). It never resolves DNS, uses environment proxies, follows
redirects, disables TLS verification or retries an already-established socket.
Pin alternatives apply only to failed TCP establishment. TLS1.2/1.3 are supported.
Response headers and body share a maximum65536-byte budget; informational responses
are limited to16. One active request and at most16 admitted waiters bound resources.
One absolute deadline covers admission, connection, TLS and response reading.
`Close` cancels admitted operations and drains them; it is safe through aliases.

`RegisterWebhook` permanently binds subscription, endpoint, policy and secret
reference and requires explicit owner authorization for initial creation. Reopen
using `NewWebhookDispatcher`; call bounded `Step(ctx, maximumEvents)` (1–16)
explicitly. No background worker or hidden service is started. It borrows the
merchant/event stores and secret collection. A supplied transport is borrowed;
an internally created transport is closed by dispatcher Close. A supplied clock
is trusted application code and must honor context. Zero policy selects defaults.

Default policy permits six attempts: initial delivery, then delays15,60,300,900,
3600seconds. Every retry authenticates a fresh timestamp with the original stable
ID and exact body. Policies may reduce attempts/body/response limits and configure
bounded nondecreasing delays15–3600seconds and timeout1–30seconds (default10).
A durable SENDING claim precedes dispatch. Live leases defer competitors; expired
uncertain attempts consume an attempt and wait the proper retry delay. Tokens
fence stale completions. Success is committed before stream acknowledgement and
can be recovered after restart. Exhaustion blocks until explicit
`AcknowledgeFailure(ctx,true)`; it never relabels a failed notification successful.
An interrupted receiver may already have committed; sender cancellation and
socket failure do not establish non-delivery. Receiver deduplication is required.
Distributed exactly-once delivery is not promised.

Owner-level dispatchers are trusted administrative objects. Application-facing
`NewWebhookAPI` checks merchant scope and Notify grant at construction and every
Step/failure acknowledgement. Revocation takes effect at those boundaries.
Watch-only gateways retain public notification state, not private wallet handles.
Keep separate merchant identities and dedicated secrets. Rotation uses a new
explicit subscription/configuration; it does not silently mutate old evidence.

MercaWeave events share these exact notification rules. Eligible shared
authorization can reduce transaction size, fees and congestion for appropriate
structures, with shared custody, distribution, retirement and group recovery
responsibilities. Standard PQ remains the separate-authorization alternative.
No universal savings are promised; configurable merchant/exchange policies never
turn a notification, liquidity alert or scheduled step into spending authority.
