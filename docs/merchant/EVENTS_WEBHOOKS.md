# Merchant events and authenticated webhooks

Notifications never establish financial authorization. They do not authorize signing, refunds, payouts, consolidation or fulfillment. Reconcile financial observations through the qualified source/controller interfaces and apply independently established spending policy. Webhook secrets are dedicated notification secrets; never supply a wallet seed, custody key or RPC credential.

`MerchantEventStream` bridges permanent merchant outbox records into the existing SDK4 `SQLiteEventStore`. The event store supplies durable sequences, independent consumers, acknowledgements, backpressure and restart replay. The bridge commits its source cursor with the event batch and releases the source outbox in bounded pages. A missing/conflicting source boundary holds publication. It preserves the original merchant event ID and exact canonical JSON body when unwrapping SDK4's internal delivery envelope.

```python
from mercatura.events import SQLiteEventStore
from mercatura.merchant import MerchantEventStream

# Use protected persistent paths and retain both existing journals across restarts.
events = SQLiteEventStore(event_journal_path, MerchantEventStream.identity(merchant_store, merchant_id))
stream = MerchantEventStream(merchant_store, merchant_id, events)
stream.subscribe("application")
progress = stream.publish(maximum_rows=128)
for event in stream.read("application", limit=32):
    process_notification_idempotently(event.event_id, event.body)
    stream.acknowledge("application", event.sequence)
```

`dispatch_callbacks(consumer, callback, maximum_events=32)` acknowledges each event only after that callback succeeds. A failure remains replayable. A process can die after a callback's effect and before acknowledgement, so consumers must retain their own stable-ID idempotency. Neither callbacks nor webhooks provide distributed exactly-once delivery. Acknowledged event-store transport records may be pruned under its existing retention policy; the permanent merchant outbox remains the historical source for rebuilding an independent notification journal.

`MERCHANT_EVENT_TYPES` inventories invoice creation/cancellation/expiry, payment observation, partial payment, requested amount received, excess, late discovery, settlement, confirmation loss, refunds authorized/submitted/confirmed, and reconciliation required. Financial workflows produce their own events; publishing a notification does not simulate or approve those workflows. Refund production is separately qualified with the refund controller.

For webhooks, trusted administrators explicitly configure the HTTPS URL, IP pins, secret reference and bounded retry policy. Registration is immutable and idempotent. A changed endpoint/policy under an existing subscription identity fails; provision a distinct authorized subscription for a deliberate change. Secrets are supplied separately in a bounded in-memory `NotificationSecrets` collection, not persisted in the subscription or exported journals.

```python
from mercatura.merchant import (
    WebhookEndpoint, WebhookSecret, NotificationSecrets, WebhookDispatcher,
)

endpoint = WebhookEndpoint(configured_https_url, tuple(administrator_pinned_ips))
secrets = NotificationSecrets({"merchant-notifications": WebhookSecret(dedicated_secret_bytes)})
WebhookDispatcher.register(stream, "merchant-webhook", endpoint, "merchant-notifications", authorize=True)
dispatcher = WebhookDispatcher(stream, "merchant-webhook", secrets)
outcomes = dispatcher.step(maximum_events=1)
```

The qualified transport performs no runtime DNS lookup and uses no environment proxy. Administrators resolve/verify addresses before registration. A hostname requires one to four explicit IP pins; TLS still verifies the original hostname and trusted certificate chain. Public destinations are the default. Private destinations require an explicit exact `permitted_private_ips` entry. Link-local/metadata, unspecified and multicast destinations are rejected. Credentials in URLs, fragments, header overrides and redirects are rejected or never followed. Certificate/hostname verification and TLS1.2 or later remain mandatory on each delivery, including when a caller supplies a context. TLS key logging is outside the qualified profile.

Defaults are six total attempt reservations, delays of 15, 60, 300, 900 and 3,600 seconds after failed outcomes, a ten-second timeout, a 256KiB body limit and a 64KiB total plaintext HTTP response limit including headers. One absolute monotonic deadline covers TCP, TLS, sending and response reads. No response decompression or redirect request is performed. Configurable policies allow one through six attempts, a matching nondecreasing delay tuple from 15 through 3,600 seconds, timeout1–30 seconds and smaller positive payload/response limits. These are operation limits, not throughput or production-capacity certification.

The original event ID and body remain unchanged across retries. Every attempt uses a fresh UTC timestamp and authentication code. Delivery state and the attempt reservation commit before network I/O. A crashed `SENDING` reservation consumes its slot; after its bounded lease expires, the controller schedules the next permitted delay. Attempts never reset on restart. An exhausted delivery is explicit and remains retained. `acknowledge_failure(authorize=True)` records an administrative acknowledgement of failure and advances that consumer; it does not claim successful delivery or reset its attempt count. Poll `step` according to `next_at`; the SDK does not sleep through retry intervals.

An HTTP2xx response establishes a delivery acknowledgement only. The receiver may already have accepted a request when the sender sees a timeout or error. The sender records a durable local success before acknowledging its SDK4 consumer; restart reconciles that gap without another HTTP send. Other uncertain outcomes can produce duplicate delivery, which the receiver must handle idempotently.

`WebhookInbox` verifies the approved authentication format before parsing JSON, validates the configured sender, merchant, genesis and event ID, and stores the exact body as a pending notification. It never writes invoices, receipts, refunds or financial effects. `pending(after=0, limit=32)` uses an indexed keyset page. Apply the application's own idempotent effect before `acknowledge(sequence)`; do not treat `duplicate=True` with `acknowledged=False` as completed processing. A fresh authenticated retry of an acknowledged event is a durable duplicate. Changed body bytes under an existing event identity fail. Active pending capacity reuses `StoragePolicy.maximum_pending_events`; acknowledged history is permanent and does not consume that pending budget.

The SDK4 event-store limit applies to 1,000 active subscriptions. Closed subscription identities and checkpoints are retained without a lifetime ceiling; admission and reactivation are serialized. Application deployment quotas, storage/free-space policy and bounded polling remain integrator responsibilities. Backup both event/source journals and receiver/delivery state; never reset a cursor or attempt counter to manufacture a successful replay after restoration.

The exact wire format, verification rules and public synthetic TypeScript/Go reference vectors are in [WEBHOOK_WIRE_FORMAT.md](WEBHOOK_WIRE_FORMAT.md). Qualification covers owned Linux/IPv4 loopback TLS, synthetic regtest-derived events and deterministic retry-clock advancement. It is not unrestricted Internet, IPv6, platform, certificate-rotation, application-server or production-load qualification. Existing SDK build/platform/release restrictions remain.

MercaWeave payment and settlement events follow the same notification contract. Qualified eligible shared authorization can reduce spending fees, storage and network congestion, depending on actual inputs and structure. Notifications do not grant shared custody or group-signing authority. Configure merchant/group boundaries explicitly, preserve issuance and group recovery evidence, and keep spending custody separate from online monitoring and webhook secrets. Standard PQ remains an alternative; neither address type changes finality or webhook authorization semantics.
