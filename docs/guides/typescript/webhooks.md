# TypeScript events and authenticated webhooks

The merchant event stream and webhook controllers reuse the accepted durable
SQLite consumer/checkpoint architecture. Applications explicitly open their
stores, configure trusted subscriptions and start bounded delivery work. Library
import starts no server, network request, database or native operation. No Python
runtime, HTTP framework, new native build or npm runtime dependency is required.

Notifications are observations. They never authorize invoice mutation, refund
destinations, payment recipients, signing, settlement disbursement or spending.
Authenticated delivery also does not establish transaction finality. Keep merchant
settlement at its configured policy, default6 confirmations, and exchange
settlement at its separate default24. Both remain configurable; neither guarantees
finality.

## Authentication and exact bytes

Create a `WebhookSecret` from a separately provisioned32–4096-byte notification
key and place it in `NotificationSecrets` under a trusted reference. Never use a
wallet seed, custody key, signing key or RPC password. These secret objects do not
serialize their keys. The constructor copies the supplied bytes; the application
must protect and clear its own copies and call `secret.close()` when finished.
Closing rejects future authentication and clears the wrapper's managed buffer;
this is not a claim of native wallet custody isolation for arbitrary application
memory.

`webhookFrame`, `webhookMAC`, `webhookHeaders` and `verifyWebhook` implement the
owner-approved v1 contract. The frame is:

```text
ASCII("Mercatura/MerchantWebhook/v1") || 0x00 ||
uint64_big_endian(timestamp) ||
uint16_big_endian(UTF8_event_ID_byte_length) || UTF8_event_ID ||
uint32_big_endian(body_byte_length) || exact_body_bytes
```

HMAC-SHA3-384 produces48bytes encoded as96 lowercase hex characters. The four
headers are `X-Mercatura-Version: 1`, `X-Mercatura-Timestamp`,
`X-Mercatura-Event-Id` and `X-Mercatura-Signature`. Header names are case insensitive;
duplicate authenticated headers, malformed canonical timestamps and codes, invalid
UTF-8 identifiers, unsupported versions and oversized bodies fail validation.
Timestamp arithmetic uses `bigint`, including reference values above signed64 and
JavaScript's safe-number range. Verification compares well-formed fixed-length
codes using Node's constant-time primitive and requires at most300seconds of
absolute skew, inclusive. A301-second skew fails.

Authenticate the exact received byte array before parsing JSON. Never decode and
reserialize a body first. `WebhookHeaderCollection` accepts bounded plain header
records, maps or explicit header pairs; use pairs when preserving raw HTTP
duplicates. The framing primitive supports arbitrary valid UTF-8 IDs up to65,535
bytes and binary bodies up to256KiB. The qualified HTTP profile uses the existing
1–128-character ASCII SDK identifier grammar. A valid primitive vector need not be
a valid HTTP notification.

The [approved reference vectors](../../implementation/sdk8/SDK8_WEBHOOK_REFERENCE_VECTORS.json)
specify full frame and MAC bytes for four public synthetic examples. They include
empty/binary bodies, multibyte IDs, a long key and unsigned64 timestamps. These
keys are public test data and must never be deployed. TypeScript executes those
same vectors; future Go integration must preserve the same byte lengths and
unsigned timestamp representation.

## Explicit destinations and bounded HTTPS

Construct `WebhookEndpoint(url, {pinnedIPs, permittedPrivateIPs})` from trusted
administrator configuration. A hostname requires explicit IP pins; a literal
address can pin itself. There is no runtime DNS, proxy use or redirect following.
An explicitly allowed private destination requires exact private-IP permission.
Unspecified, multicast and link-local/metadata destinations remain rejected,
including effective IPv4-mapped address classes. IPv6 pins are normalized. The
original request path and query are retained without URL dot-segment rewriting.

`PinnedWebhookHTTPS` verifies the original hostname and certificate with TLS1.2 or
newer. A custom test/private CA can be supplied through copied `trustedCA` bytes;
verification-disable options are rejected. TLS key-logging options are rejected.
One absolute deadline covers connection, TLS and response processing. Response
headers and body share the configured raw-byte budget; bodies are discarded rather
than returned or logged. At most one request is active per transport, with16
bounded waiters. Explicit cancellation and `close()` release owned resources.

Another configured pin may be tried only after a TCP failure before TLS uncertainty.
Once TLS work begins, a failure cannot silently cause another POST in the same
attempt. Later notification retry is handled by the durable dispatcher. This
notification retry rule grants no financial retry permission.

## Durable delivery

Open `MerchantEventStream`, then explicitly call `WebhookDispatcher.register`
with a subscription ID, validated endpoint, secret reference, retry policy and
`authorize:true`. Configuration is immutable under that identity. Reopen the same
subscription to resume; do not invent a new ID to bypass a delivery hold.

Construct `WebhookDispatcher(stream, subscription, secrets, {transport, clock})`.
The optional transport must be the qualified pinned HTTPS class for exactly the
registered endpoint. An injected clock returns UTC seconds as `bigint`; normal
applications use the default clock. Secret rotation replaces the separately
provisioned secret collection under its established reference, without putting
secret bytes in SQLite or notification bodies.

Call `step({maximumEvents:1})` from an application-controlled scheduler. The
qualified maximum is16 events per call. A default attempt has a10-second deadline;
qualified policy can lower limits or configure timeouts up to30seconds, body limits
up to256KiB and raw responses up to64KiB. A call's optional `timeoutMs` bounds the
whole step; per-request work is additionally bounded by policy. Cancelled attempts
retain their durable outcome before cancellation is returned where an attempt was
already reserved.

The default is six total attempts, including the initial attempt. Subsequent
delays are15,60,300,900 and3,600seconds. Custom policy must use1–6 attempts, exactly
one fewer delays, nondecreasing delays between15 and3,600seconds, and the qualified
resource limits. Every retry preserves the original event ID and body while
generating a fresh timestamp and MAC.

SQLite records `SENDING`, `RETRY_WAIT`, `ACKED`, `EXHAUSTED` and `FAILURE_ACKED`.
An attempt is durably reserved before I/O. A notification-only lease prevents
concurrent delivery from reserving another attempt. After process interruption,
that slot stays consumed; expiry establishes a new retry deadline rather than
immediately resending. A successful durable result interrupted before consumer
acknowledgement resumes acknowledgement without a new HTTP request. Exhaustion
requires explicit `acknowledgeFailure({authorize:true})` before advancing that
subscription.

The authoritative HTTP-attempt count is in merchant delivery state. Consumer poll
and replay counters count reads, including deferred reads, and are separate from
HTTP attempts. Independent consumers retain their own acknowledgement positions.
Distributed exactly-once delivery is not claimed.

## Authenticated inbox and application effects

Create `WebhookInbox(merchants, merchant, sender, secretRef, secrets,
{authorize:true})` with an explicitly configured sender and merchant scope.
`accept(headers, exactBody, {now})` authenticates before JSON interpretation and
checks sender, merchant, genesis, stable event ID and payload scope. It creates
only a notification record. A changed body under an existing event identity fails.

Use bounded `pending({after, limit})` pages, apply an independently idempotent
notification effect, then call `acknowledge(sequence)`. Pending work has an explicit
operational capacity budget; acknowledged identities remain permanently deduplicated
without a lifetime record ceiling. Fresh authenticated retries recover the original
pending or acknowledged record across restarts. Notification acknowledgement never
performs or approves a financial operation.

Keep stores, delivery state, original event bytes, consumer checkpoints and essential
qualification evidence in persistent private storage. Close the dispatcher, any
externally owned transport, stores and dedicated secrets explicitly. A dispatcher
owns only a transport it constructs; an externally supplied transport remains the
caller's resource. Back up public notification history separately from custody
material under the existing recovery policies.

## MercaWeave and maintained restrictions

Standard PQ and MercaWeave events use the same authentication and replay rules.
Eligible shared authorization can reduce transaction size, fees, stored witness
data and network congestion when the actual input structure permits it. A webhook
does not establish group eligibility or authorize grouped spending. Preserve group
distribution, retirement, issuance freshness, authenticated backups and recovery
evidence; configure policies explicitly and retain Standard PQ for separate
authorization. Never group funds across unauthorized merchants or custodians, and
do not promise universal savings.

Recorded qualification covers the pinned Linux Node baselines and existing native
provenance. It is not an unrestricted production, cross-platform or stable-release
claim. Preserve SDK3-BUILD-001, the coinbase100/101 distinction, ordered repeated
destinations, SDK4-HISTORY-001, the documented Node24 exit-allocation finding and
Python concurrent portable-group-export restriction. Core source, binaries and
consensus are unchanged.
