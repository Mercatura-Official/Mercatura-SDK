# Merchant confirmations and settlement

Use `MerchantSettlementEngine(payment_monitor)` to evaluate the immutable policy saved with each invoice. Call `step(maximum_rows=128)` until `complete` is true, then inspect `settlement(invoice_id)` or `totals(invoice_id)`. The engine reuses the receipt monitor, existing store and SDK4 `ConfirmationPolicy`. It acquires no native spending keys and never constructs a refund, payout, shipment or other financial authorization.

The merchant default is six confirmations. Set a different positive `required_confirmations` when creating an invoice; repeated creation must match the original policy. The exchange default remains 24. At a target spacing of 150 seconds, six confirmations correspond to roughly 15 minutes and 24 to roughly 60 minutes. These are estimates. Ordinary confirmations provide no guaranteed finality. Zero-confirmation observations remain provisional.

```python
from mercatura.merchant import MerchantSettlementEngine

settlement = MerchantSettlementEngine(payment_monitor)
progress = settlement.step(maximum_rows=128)
view = settlement.settlement("invoice-id")
if progress["complete"] and view.current:
    eligible_units = view.current_eligible_units
    # The application applies its separately authorized business/spending policy.
```

`known_eligible_units` is the last durable local projection. `current_eligible_units` is unavailable (`None`) until source history, receipt accounting, initial settlement replay, changed-receipt work, threshold work and the current anchor agree. An incomplete source preserves the known projection and places current results on hold. It does not invent a zero balance or an evidentiary reversal. Readiness is an observation at an anchor, not a promise that the chain cannot change immediately afterward.

The engine queues changed receipts, seeds older receipt projections in bounded pages, and indexes the height at which each receipt satisfies its policy. It reevaluates both threshold progression and height decreases. A receipt can lose settlement when later blocks are disconnected even if its own block remains active. Conflicts and confirmed receipt changes reuse authoritative source reconciliation. Pending work prevents a partially processed aggregate from being presented as current.

Eligibility changes create immutable `MERCHANT_SETTLEMENT_ELIGIBLE` or `MERCHANT_SETTLEMENT_REVERSED` effects with exact signed base-unit deltas, the original output identity, policy and verified tip. The corresponding settlement or confirmation-loss event, aggregate projection, invoice revision, work acknowledgement and checkpoint commit atomically. Repeated observations or concurrent controllers cannot duplicate the financial effect. A later verified restoration creates a new auditable eligibility effect; it does not erase the reversal.

Invoice `PAID` means its eligible received value satisfies the original obligation under the saved policy. It does not authorize fulfillment, spending or finality claims. An affected invoice may become `REORGANIZED`; expiry and cancellation remain separate lifecycle states, and ownership and all receipts remain permanent. Partial, excess and late disposition policies are separate merchant workflow gates. Refunds need their own destination, balance and explicit authorization.

Coinbase maturity is distinct from merchant settlement. Existing policy preserves 100 confirmations for candidate-block consensus eligibility and 101 for normal wallet selection, even if a merchant asks for fewer confirmations. An ordinary receipt does not become a mature coinbase merely by reaching the merchant threshold.

For MercaWeave, the same confirmation rules apply. Qualified shared group authorization can reduce spending fees, storage and network congestion when the actual input/transaction structure is eligible. It does not provide different finality or authorize cross-merchant grouping. Configure receiving/group and custody policies explicitly, retain group and wallet recovery evidence, and use Standard PQ when grouped authorization is unsuitable. Monitoring and settlement can run without private spending keys; offline/cold custody and backup responsibilities remain with the integrator.

Preserve the merchant store, source wallet/event journals, original signed submission evidence and configuration in protected persistent storage. After restoration, resume bounded reconciliation; do not reset cursors or claim current settlement from a historical snapshot. The owned qualification fixture and logs live under Git-ignored `.qualification/` and must remain private and persistent across host restarts.
