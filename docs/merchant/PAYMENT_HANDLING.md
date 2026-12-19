# Partial, excess, expired and late payments

Use `InvoicePaymentHandling(settlement_engine)` for an exact current funding view. Its bounded `step(maximum_rows=128)` first reconciles receipts and settlement, then resumes any historical activity backfill. `snapshot(invoice_id)` reports the original request, historical observations, current active payments, remaining obligation, excess, timing, settlement and review reasons. Incomplete data produces `funding="UNKNOWN"` and nullable current amounts. It never turns missing evidence into an unpaid invoice.

Historical receipt accounting and active payments differ. A conflicted receipt remains in `ever_observed_units` and the permanent receipt journal, but cannot satisfy the current obligation. Spending an active confirmed receipt does not erase the incoming payment. Multiple partial receipts accumulate exactly, including provisional mempool receipts; repeated observations cannot add the same output twice. `current_settled_units` remains separate from `current_active_units`.

```python
from mercatura.merchant import InvoicePaymentHandling

handling = InvoicePaymentHandling(settlement_engine)
progress = handling.step(maximum_rows=128)
view = handling.snapshot("invoice-id")
if progress["complete"] and view.source_current:
    remaining_units = view.remaining_requested_units
    excess_units = view.excess_units
    review_reasons = view.review_reasons
```

Underpayment never discounts the obligation. Excess never changes the original invoice amount, disappears from accounting, or triggers an automatic refund. Exact active funding may include zero-confirmation receipts and is therefore not proof of settlement, finality or fulfillment authorization. Applications must inspect currentness and the separately qualified confirmation policy.

Expiry remains distinct from ownership and receipt accounting. An expired unpaid invoice keeps its address permanently. Late payments, including payments after merchant retirement or invoice cancellation, remain attributed to that owner. The first merchant-discovery timestamp and `broadcast_time_known=False` preserve an important uncertainty: discovering a payment after expiry does not prove when it was broadcast. `LATE_DISCOVERY` therefore describes discovery, not an invented protocol timestamp.

The default handling policy is immutable version1 with late and excess payments marked `REVIEW`. To choose the qualified alternative explicitly when creating an invoice:

```python
from mercatura.merchant import InvoiceHandlingPolicy
from mercatura.amounts import Amount

invoice = invoice_service.create(
    "invoice-id", "external-order-id", Amount(10000),
    handling_policy=InvoiceHandlingPolicy(late_payments="ACCEPT", excess_payments="REVIEW"),
    authorize=True,
)
```

`ACCEPT` records the integrator's handling choice and removes that corresponding review reason. It grants no refund, spending or fulfillment authority, and does not alter the request, recipients, confirmation policy, or all-funds accounting. Repeated creation must match an explicitly supplied original policy. Changing it under the same invoice/order identity fails. Policies for newly created invoices are stored atomically with the invoice. Legacy invoices retain the fixed default version1; the bounded upgrade builds activity projections without rewriting their original request.

Review reasons also cover incomplete reconciliation, reorganized receipt history, expired partial payments and funds arriving at a cancelled invoice. The SDK does not decide a merchant's customer dispute or refund destination. Refunds require an explicitly established destination, balance checks and separate authorization. Events such as partial payment, requested amount received, excess and late discovery are notifications only.

`Invoice.state` is a lifecycle/policy projection. Use the current funding and settlement views for financial observations; historical receipt totals alone cannot establish a current payment. One MCA is 100 base units. All monetary fields are integers or JSON decimal strings; no floating-point accounting or unbounded SQL aggregate is used.

MercaWeave receipts use the same exact accounting and timing rules. Configure shared receiving groups only where authorization and merchant/custody boundaries permit them. Qualified eligible grouping can reduce spending fees and storage and reduce network congestion, depending on actual inputs and transaction structure. It does not change invoice obligations, confirmation requirements or finality. Preserve group ownership, issuance and recovery evidence; keep private custody offline where appropriate. Standard PQ is an alternative, and group/handling policies remain explicit integrator choices.

Persist the merchant/source journals, continuation checkpoints and indispensable qualification evidence in protected durable storage. After a restart or restoration, resume bounded reconciliation and backfill before claiming current amounts. Preserve failed attempts and original signed submissions. The SDK8 synthetic fixture is retained under `.qualification/` for reuse; its private custody data, backups and local artifacts stay outside Git.
