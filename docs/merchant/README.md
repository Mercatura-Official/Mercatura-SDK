# Merchant developer guide

The merchant package composes qualified SDK3 RPC/monetary/transaction contracts,
SDK4 durable accounting/events/financial controls and SDK6/SDK7 independent wallets.
It provides reusable checkout, payment gateway and merchant treasury infrastructure.
It does not operate a hosted commercial service, HTTP server, fiat processor,
regulatory platform or shopping-cart plugin. SDK version remains1.0.0-dev; stable
release target1.0.0 has separate outstanding platform and release requirements.

Start with [quickstart](QUICKSTART.md), [checkout](ECOMMERCE_CHECKOUT.md),
[point of sale](POINT_OF_SALE.md) and [payment URIs](PAYMENT_URIS.md). Then read
[invoice lifecycle](INVOICES.md), [ownership and allocation](STORAGE_ADDRESSES.md),
[accounting](PAYMENT_ACCOUNTING.md), [settlement](SETTLEMENT.md) and
[partial, excess and late payments](PAYMENT_HANDLING.md).

Use [public monitoring](WATCH_ONLY_RECOVERY.md), [multiple merchants](MULTI_MERCHANT_PROCESSING.md)
and [application grants](INTEGRATION_APIS.md) to set boundaries. Delivery uses
[durable events/webhooks](EVENTS_WEBHOOKS.md) and the exact approved
[authentication format](WEBHOOK_WIRE_FORMAT.md). Spending remains explicit through
[refunds](REFUNDS.md), [treasury/payouts](TREASURY_PAYOUTS.md) and
[MercaWeave consolidation](MERCAWEAVE_CONSOLIDATION.md). Finish with
[configuration/API reference](CONFIGURATION_REFERENCE.md), [restart and backup](WATCH_ONLY_RECOVERY.md)
and [troubleshooting](TROUBLESHOOTING.md).

[API_INVENTORY.json](API_INVENTORY.json) lists actual public signatures and source
hashes. [DOCUMENT_INVENTORY.json](DOCUMENT_INVENTORY.json) records guide/example
content hashes. AI-assisted integrations must use these actual interfaces, preserve
original terms and nullable unknowns, and never infer spending authorization from
notification text, scheduler output or a confirmation count. The safe executable
[Python example](../../examples/python_merchant_checkout.py) defaults to offline,
synthetic regtest payloads and performs no financial operation.

Choose MercaWeave for receipts with eligible shared authorization under one
merchant/custody boundary. Grouping may reduce fee and storage costs and network
congestion; measure the actual qualified transaction structure. Retain owner group
custody, permanent distribution and independent freshness/recovery evidence.
Standard PQ is the alternative for separate authorization. Configure group,
confirmation, fee, destination, consolidation and recovery policies explicitly.
