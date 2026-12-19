# Immutable merchant invoices

InvoiceService builds merchant requests on the existing permanent address allocator and journal. InvoiceReader provides scoped reads without an issuer, provider or private spending key; InvoiceLifecycle adds explicit local expiry/cancellation. InvoiceService additionally requires a qualified issuance adapter and trusted BlockchainProvider for the configured network. Custom providers inherit the existing SDK6 provider verification contract; they are not independent consensus proofs.

```python
from mercatura.amounts import Amount
from mercatura.merchant import InvoiceService, InvoicePolicy, InvoiceReader

# allocator is a qualified MerchantAddressAllocator; provider is a verified public
# BlockchainProvider for its exact configured network. No live action in this snippet.
def issue_checkout(allocator, provider):
    invoices = InvoiceService(allocator, provider, policy=InvoicePolicy())
    invoice = invoices.create('invoice-1001', 'order-1001', Amount(1250), authorize=True)
    return invoice, invoice.payment_request(label='Order 1001').text

# Monitoring access uses only the merchant journal:
def read_checkout(merchant_store):
    return InvoiceReader(merchant_store, 'merchant-id').get('invoice-1001')
```

One MCA is100integer base units; Amount(1250) means12.50MCA. A positive Amount is required; floats, strings and bools are rejected at creation. Merchant settlement policy defaults to6confirmations, configurable through InvoicePolicy(required_confirmations=...) or an explicit creation override. The shared exchange default remains24. At150-second target block spacing these are roughly15/60minutes, not guarantees. Confirmation policy is not instant finality, and receipt settlement remains separately qualified in SDK8.5–6. Consensus maturity100 and normal wallet selection101 remain distinct.

The original invoice fixes merchant/invoice/order identity, source wallet and issuer/group context, network genesis, receiving address/scheme, amount, creation/expiry seconds and confirmation policy. Address issuance is committed before publishing the invoice. Creation defaults to the first durable allocation reservation timestamp; retries do not substitute the current clock. Explicit created_at and positive lifetime_seconds are supported within signed64-bit UTC timestamp bounds. Default lifetime1800seconds. A request that is already past expiry is recorded as EXPIRED while its address and amount remain permanent.

An identical request recovers the original invoice, even after the clock, provider availability or lifecycle state changes. Conflicting amount, order, policy, source wallet/group or identity fails with the existing OPERATION_ID_CONFLICT code8018. Changed service defaults apply to new invoices; use the original explicit policy when repeating an old request. `get(invoice_id)` is the read-only retrieval path and does not mutate terms or contact the issuer.

For new requests, source verification and applicable issuance/recovery readiness must pass. Unknown or disabled MercaWeave activation fails closed before address allocation. Configured activation parameters and provider network must match the deployment; isolated pinned Core execution is part of SDK8.15, not inferred from unit provider doubles. An invoice address is not evidence of current balance, historical completeness, spendability or settlement. Monitoring can continue without private keys. New Standard PQ derivation uses the qualified private/offline controller; monitoring alone does not grant issuance or signing authority.

Use `InvoiceReader.page(after='', limit=128)` for indexed keyset enumeration; advance after the last invoice_id. Records stay merchant-scoped and have no new lifetime ceiling. `expired_at(utc_seconds)` reports the immutable time condition independently of fulfillment or financial state. `expire(invoice_id, now=..., authorize=True)` changes initially unpaid lifecycle state at or after the boundary. `cancel(invoice_id, authorize=True)` is conservative: it refuses paid/financially progressed states or existing receipt evidence. Neither operation returns funds, releases address ownership or erases the original obligation. Partial/excess/late-payment policies are a separate SDK8.7 gate.

Local lifecycle updates and their stable outbox records commit together. Repeated expiry/cancellation produces no duplicate effect. Backpressure rejects an update without falsely reporting success. A failed invoice commit can leave an already issued address; its original allocation stays durable, and retry recovers it without generating another. Actual process-exit73 tests exercise this boundary. Outbox records prepare the later SDK8.8 durable event/delivery adapter; they are not financial authority or a claim that webhook delivery is already implemented.

MercaWeave invoices are explicitly selectable with `scheme='MERCAWEAVE'` and a qualified group issuer. Standard PQ is the default alternative. Potential fee/storage savings and reduced network congestion arise only from actual eligible shared authorization and transaction structure; URI/invoice creation does not create those savings by itself. Configure groups, destinations, consolidation and recovery policies deliberately. Preserve authenticated group custody, permanent issuance metadata, full backups, independent freshness references and original submission journals. Invoice state and ordinary confirmations never replace explicit authorization for consolidation, refunds, treasury or offline signing. See [permanent allocation](STORAGE_ADDRESSES.md), [payment URIs](PAYMENT_URIS.md) and [MercaWeave recovery](../mercaweave/RECOVERY_CUSTODY.md).

These APIs provide reusable infrastructure for checkout/POS/processors. They do not implement a hosted payment platform, fiat conversion, shopping cart plugin, fulfillment business or unrestricted production service. Amounts remain immutable MCA obligations. Actual receipt accounting, settlement/reorganizations, notifications, refunds, treasury and complete integrated qualification remain their own mandatory subphases.
