# Merchant and payment processing

Bind each merchant to an owned wallet and a permanent identity. Allocate a fresh owned invoice address and persist the invoice and order reference. Build the payment URI from the exact amount and address. The SDK supplies URI and QR payload data. The application provides its reviewed QR display or scanner.

Monitor receipts through authoritative chain observations. The default is **six confirmations**, with explicit per-deployment policy. Preserve receipt identity across duplicate observations, partial payments, overpayments, expiration and late arrival. Settlement can reverse during a reorganization. Use durable settlement evidence when fulfilling an order.

Use a watch-only gateway for invoice status and notifications where the deployment permits. Keep signing credentials with the separately authorized issuance or treasury roles. For refunds, verify the original receipt, amount, destination and operator approval before claiming the operation. Record evidence for reconciliation and retain the original transaction if submission is ambiguous.

[MercaWeave](mercaweave.md) can reduce authorization overhead when eligible inputs share a group. Consider it for suitable treasury consolidation. Keep group custody and recovery evidence, and use Standard PQ for separate authorization needs.

Run [the Python checkout example](../../examples/python_merchant_checkout.py) with the wheel installed. Its default invocation parses a synthetic payment URI and checks the configured policy offline. [Go merchant example](../../sdk/go/examples/merchant/main.go) · [TypeScript policy example](../../examples/typescript/merchant-policy.mjs)

[Invoice APIs](../merchant/INTEGRATION_APIS.md) · [Payment handling](../merchant/PAYMENT_HANDLING.md) · [Refunds](../merchant/REFUNDS.md) · [Watch-only recovery](../merchant/WATCH_ONLY_RECOVERY.md) · [Settlement](../merchant/SETTLEMENT.md)

[Developer index](README.md) · [Events and webhooks](events.md) · [Deployment security](security.md)
