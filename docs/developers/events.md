# Events and webhooks

Create a durable cursor for each consumer. Process bounded pages, persist the event ID and acknowledge only after the effect is durable. The event stream can replay across reconnect and restart. Use stable IDs and chain evidence during reconciliation, particularly after a reorganization.

## Webhook contract

The approved version 1 format authenticates the length-framed timestamp, stable event ID and exact original body bytes using HMAC-SHA3-384. Validate the version, required headers, signature and timestamp within the inclusive 300-second tolerance. Keep merchant secrets isolated. Preserve the body and event ID before parsing or transforming it.

Delivery uses validated HTTPS and approved destination pins. Retries use fresh authentication over the same event ID and body. The schedule permits six total attempts with retry delays of 15, 60, 300, 900 and 3,600 seconds. Store receiver deduplication durably and keep notification authority separate from spending. Delivery can occur more than once across distributed systems. A notification grants no financial authority.

[Wire format and headers](../merchant/WEBHOOK_WIRE_FORMAT.md) · [Python delivery and receiver guides](../merchant/EVENTS_WEBHOOKS.md) · [Go event and webhook APIs](../go/EVENTS_AND_WEBHOOKS.md)

The [TypeScript webhook example](../../examples/typescript/webhook-auth.mjs) and [Go notification example](../../sdk/go/examples/notifications/main.go) authenticate local synthetic content. [Python checkout example](../../examples/python_merchant_checkout.py)

[Developer index](README.md) · [Merchant integration](merchant.md) · [Deployment security](security.md)
