# Merchant receipt accounting

`MerchantPaymentMonitor(merchant_store, merchant_id, source)` attributes receipts to permanent invoice addresses. Use `NativeReceiptSource(WalletSynchronizer(database, provider))` for independent wallets, or `CoreReceiptSource(deposit_monitor, merchant_store, merchant_id)` for an existing SDK4 `DepositMonitor`. The Core adapter must share the same exchange store and instance. Both validate the immutable wallet/network/source binding. Custom notifications and webhook bodies are never receipt evidence.

Call `step(maximum_rows=128)` until its `complete` result is true. Each source advance and local page is bounded; one call is not a promise that historical replay has finished. Persist the existing merchant store and wallet/event/journal databases together with their ownership and configuration records. Do not reset cursors to manufacture readiness after restoration. An incomplete source or missing/conflicting source prefix requires reconciliation. The monitor never constructs, signs or submits a transaction.

```python
from mercatura.merchant import NativeReceiptSource, MerchantPaymentMonitor
from mercatura.wallet.sync import WalletSynchronizer

monitor = MerchantPaymentMonitor(
    merchant_store, "shop", NativeReceiptSource(WalletSynchronizer(wallet_database, provider))
)
progress = monitor.step(maximum_rows=128)
totals = monitor.totals("invoice-id")
if progress["complete"] and totals.source_current:
    confirmed_units = totals.current_confirmed  # Exact integer, not settlement.
```

This fragment assumes the qualified issuer has already recorded the merchant, binding, allocation and invoice. It does not grant issuance or spending authority. A genuine watch-only database can monitor preassigned public invoice metadata. A monitor-only binding cannot issue new addresses. A locked private wallet also supports monitoring, but locking is distinct from a watch-only database containing no custody vault. Public watch provisioning and role access are qualified separately in the integration API phase.

`PaymentReader` provides bounded `payments(invoice, after=0, limit=128)` pages and durable snapshot `totals(invoice)` without a live provider or keys. Only the monitor can assert `source_current` after validating the complete current source anchor. An offline reader always returns `current_confirmed=None`. Unknown or stale evidence is unavailable, never silently zero.

Amounts have different meanings:

| Field | Meaning |
| --- | --- |
| `requested` | Original immutable `Amount` obligation |
| `known_observed` | Sum of distinct authoritatively recognized positive outputs, retained after spending, conflicts or reorganization |
| `sdk_accounted` | Incoming value recorded once in the durable SDK receipt journal; independent external ledgers retain their own authority |
| `known_confirmed` | Processed known active-chain subtotal; unknown receipts are excluded, with no present freshness claim |
| `current_confirmed` | Current complete verified subtotal, or `None` |
| `settled` / `refunded` | Unavailable until the separately qualified settlement/refund controllers establish their projections |
| `unknown_receipts` | Recognized receipts whose current evidence needs reconciliation |

Protocol-facing amounts retain their monetary range. Historical aggregates are exact integers and JSON decimal strings, and can exceed a single transaction's maximum value. One MCA is 100 base units. Never convert financial values to floating point.

Identity is genesis hash plus transaction ID plus output index. Multiple sources, event replay and invoice-assignment replay cannot credit that identity twice. Conflicting immutable amount, script or coinbase observations hold processing without overwriting the original. Spending a receipt does not erase receipt accounting. A unique address can receive multiple payments. An output observed before invoice publication is recovered through per-invoice source replay. Indexed keyset cursors survive `VACUUM`; there is no default lifetime receipt ceiling.

The original record retains first merchant discovery time and provenance. Discovery after expiry is not proof of the transaction's broadcast time. Expiry does not erase address ownership or receipts, change the obligation, or authorize a refund. Confirmation, merchant settlement, consensus maturity and future instant finality remain separate. Zero-confirmation observations are provisional. Merchant policy defaults to six confirmations; exchange policy remains 24. Neither guarantees finality.

For MercaWeave, create and bind receiving groups through SDK7, preserve group recovery and permanent issuance evidence, and explicitly configure the activated network and authorized group. The same receipt adapter recognizes Standard PQ and MercaWeave destinations without private keys. Grouped-signature fee and storage savings and reduced congestion depend on eligible shared authorization and transaction structure when receipts are spent. Monitoring never authorizes grouping across merchants or custody domains. Standard PQ remains an alternative; group policy, custody and recovery responsibilities belong in the integrator's configuration.

Keep indispensable fixtures and evidence under protected persistent project storage such as `.qualification/`. Its private custody data and local build artifacts must stay outside Git. Source data, merchant projections and external accounting are separate recovery boundaries; restore and reconcile them before relying on current balances or financial readiness.
