# Webhook authentication version1

Owner approval is recorded in [SDK8_WEBHOOK_APPROVAL.json](../implementation/sdk8/SDK8_WEBHOOK_APPROVAL.json). This format applies exclusively to notifications. A verified notification never constitutes financial authorization.

Use a dedicated secret of at least32 bytes. The SDK accepts32–4096 bytes through `WebhookSecret` and does not serialize that value. Use established secret provisioning; the publicly shown test secrets in reference vectors below must never be deployed or used for custody.

The authenticated frame is the following concatenation, without separators other than the explicit NUL and length fields:

```text
ASCII("Mercatura/MerchantWebhook/v1") || 0x00 ||
uint64_big_endian(delivery_timestamp) ||
uint16_big_endian(length(event_id_utf8_bytes)) || event_id_utf8_bytes ||
uint32_big_endian(length(exact_body_bytes)) || exact_body_bytes
```

The timestamp is an unsigned UTC Unix second. Lengths count bytes, not Unicode characters. Preserve event ID bytes without normalization and authenticate the exact transmitted body, including its whitespace or escapes. Do not parse or reserialize a received body before verification. The framing primitive accepts1–65535 UTF8 ID bytes and up to256KiB body bytes. The qualified HTTP event profile uses the established1–128-character ASCII SDK identifier grammar `[A-Za-z0-9._:-]+`; generated merchant event IDs are stable hexadecimal strings. Sender merchant bodies use the existing canonical JSON serializer with exact monetary decimal strings and no financial floats.

Compute HMAC-SHA3-384 using the established library implementation. Send its48-byte result as96 lowercase hexadecimal characters in `X-Mercatura-Signature`, with these other authenticated fields:

| Header | Canonical value |
| --- | --- |
| `X-Mercatura-Version` | `1` |
| `X-Mercatura-Timestamp` | Unsigned decimal timestamp, no leading zero except `0` |
| `X-Mercatura-Event-Id` | Original stable event ID |
| `X-Mercatura-Signature` | Lowercase96-hex HMAC-SHA3-384 code |

Header names are case-insensitive. Duplicate authenticated headers, unsupported versions, malformed identifiers/timestamps/codes, oversized bodies and invalid types are rejected. For a well-formed fixed-length code, verification uses constant-time comparison. Require absolute timestamp skew of at most300 seconds, inclusive. A301-second past or future skew fails. An authenticated timestamp is a delivery timestamp, not a transaction timestamp, financial finality indication or record-retention deadline.

For each retry, keep the original event ID and exact body and generate a fresh current timestamp and MAC. Default total attempts including the initial one:6. The five subsequent delays are15,60,300,900,3600 seconds. Persist delivery attempts and stable-ID receiver deduplication across restarts. Verification tolerance alone is not durable deduplication, and a new authentication code does not make a new event.

[SDK8_WEBHOOK_REFERENCE_VECTORS.json](../implementation/sdk8/SDK8_WEBHOOK_REFERENCE_VECTORS.json) contains four complete public synthetic vectors with secret hex, timestamp decimal string, UTF8 event ID and hex, exact body hex, full frame hex and expected MAC hex. The framing/HMAC results are cross-checked against local OpenSSL. Vectors include an empty body, literal UTF8 data, a multibyte event ID, binary body bytes, a long key, and a timestamp above both JavaScript's exact `Number` range and signed64 range. The broad framing vectors exercise the primitive; they are not all valid JSON/HTTP notification messages.

For future TypeScript integration, parse the vector timestamp with `BigInt`, decode hex into byte arrays, encode the ID with UTF8, and write the timestamp with unsigned64 big-endian serialization. Use the byte-array length for the unsigned16 ID length and unsigned32 body length. Never route timestamp arithmetic through `Number`. Feed the resulting exact concatenated bytes to the qualified HMAC-SHA3-384 library and compare the lowercase digest with the vector.

For future Go integration, parse the decimal timestamp as `uint64`, convert the event ID with `[]byte(eventID)`, and use `binary.BigEndian.PutUint64`, `PutUint16` and `PutUint32`. Use `len` of the byte arrays. Feed the same frame to the approved standard HMAC/SHA3-384 implementation and verify all vector fields. These reference instructions and vectors do not introduce a new language SDK or dependency.

Receiver application effects need their own durable idempotency and authorization. The inbox preserves `PENDING` versus `ACKED`; repeated pending notifications can be replayed after interruption. Authenticate and persist first, apply an idempotent notification effect, then acknowledge it. Never derive a refund destination, payment recipient, signing decision or spending approval from an authenticated webhook event.

MercaWeave notification recipients follow the same frame and exact-byte checks as
Standard PQ recipients. Eligible shared authorization may reduce transaction fees,
storage and network congestion, but a notification authorizes no grouped spend.
Keep custody keys separate from notification secrets, retain group issuance and
recovery evidence, and configure confirmation, group and consolidation policies
in the owner financial workflow. Standard PQ remains an alternative when shared
authorization or group recovery is unsuitable.
