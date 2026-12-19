# SDK8.8 approved webhook contract

Frozen SDK_MERCHANT_SPECIFICATION.md sections28–29 require the canonical authentication format and exact timestamp tolerance/retry schedule to be approved before implementation. Owner explicitly approved this contract with the conditions in SDK8_WEBHOOK_APPROVAL.json. Implementation and execution qualification remain open.

Version1. Event payload is the exact UTF-8 JSON byte sequence sent; use existing canonical event serialization (sorted keys, compact separators, no binary floating-point amounts). Preserve original event_id and body across delivery attempts. Fresh delivery timestamp is an unsigned64 UTC Unix second. Authentication bytes are exactly:

    ASCII("Mercatura/MerchantWebhook/v1") || 0x00 ||
    uint64_be(delivery_timestamp) || uint16_be(len(event_id_utf8)) ||
    event_id_utf8 || uint32_be(len(body)) || body

Use established HMAC-SHA3-384 with a dedicated32-byte minimum secret, transmitted as lowercase96hex characters in X-Mercatura-Signature. Additional headers X-Mercatura-Version:1, X-Mercatura-Event-Id and X-Mercatura-Timestamp reproduce those authenticated fields. No wallet/RPC credentials. Authenticate bytes before JSON interpretation; constant-time comparison. Identical event/body must remain idempotent across differently timestamped attempts. No distributed exactly-once claim.

Default receiver tolerance: absolute delivery timestamp skew <=300seconds. Receiver persists stable event identities and applies business idempotency independently of the tolerance window. Do not expire financial identity merely because delivery authentication ages.

Default retry delays after initial attempt:15,60,300,900,3600seconds, at most6total attempts. Persist attempts/outcomes; exhausted delivery is explicit failure/manual replay with the same event identity, never new financial authority. Integrator may explicitly choose tighter/different bounded configuration; it must be part of the durable trusted subscription policy and receiver contract.

Default request timeout10seconds, configurable up to30; maximum body256KiB, maximum response64KiB; no redirects. Administrator-configured HTTPS endpoint only with certificate validation and explicit DNS/IP destination policy preventing unauthorized internal access. No third-party probing; qualification uses owned isolated endpoints. Secrets remain out of logs/database exports and are supplied by the trusted integrator. These bounds do not establish throughput/capacity certification.

Approval covers wire format, default replay tolerance and retry schedule. It does not authorize spending, new dependencies, Core changes, public endpoints or commercial hosting.
