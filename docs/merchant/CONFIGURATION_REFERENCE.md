# Configuration and API reference

Public imports are in mercatura.merchant. The machine-readable
[API inventory](API_INVENTORY.json) records actual signatures, parameter kinds,
annotations when declared, constructors, public methods, enums and source hashes.
Unannotated delegated parameters retain the underlying qualified controller's
contract rather than a fabricated portable type. Subphase API contracts in
../implementation/sdk8 provide reviewed financial semantics and required bounds.

| Setting | Qualified default or requirement |
| --- | --- |
| Network/provider | Explicit pinned Core1.0.4 network/genesis, activation and sync verification |
| Money | Exact Amount integer base units;100units/MCA; portable decimal strings |
| InvoicePolicy | lifetime_seconds1800, required_confirmations6; immutable per invoice |
| Exchange ConfirmationPolicy |24, preserved independently |
| InvoiceHandlingPolicy | late_payments REVIEW, excess_payments REVIEW; explicit ACCEPT permitted |
| MerchantStore | Existing SQLiteExchangeStore; immutable merchant/wallet/ownership identities |
| ProcessorPolicy | Explicit single, noncustodial, authorized custodial or watch mode; custody/spending refs required as applicable |
| Wallet roles | Subset of permanent monitor/issue/spend/offline_sign binding; no silent promotion |
| Application grants | Immutable actor/grant permissions; one-way revocation checked each call |
| Pagination/jobs | Explicit bounded limits; keyset continuation, no arbitrary lifetime history ceiling |
| Financial limits | Explicit FeeLimits, destinations, spending approval and original reservations/journal |
| Webhook authentication | Approved v1 length-framed HMAC-SHA3-384, dedicated32–4096byte secret,±300seconds |
| Webhook retry |6attempts total,15/60/300/900/3600second delays; fresh timestamp/MAC, original event/body |
| Retry configuration |1–6attempts; nondecreasing15–3600second delays,1–30second deadline |
| Webhook resources | Body<=262144bytes, total response<=65536bytes; pinned validated HTTPS endpoints |
| Notifications | Durable event, perconsumer and inbox/delivery state; never financial authorization |
| Persistent evidence | Project .qualification/, Gitignored; no sole important copy in /tmp |

InvoiceReader/InvoiceLifecycle/InvoiceService cover retrieval, keyset pages and
explicit lifecycle/issuance. PaymentReader/MerchantPaymentMonitor cover exact
history and observations. MerchantSettlementEngine covers policy eligibility,
reversal and reconciliation holds. MerchantEventStream and webhook types cover
notification delivery only. RefundService, MerchantPayouts, MerchantColdTreasury
and MerchantConsolidation reuse existing SDK4/6/7 financial machinery;
IndependentMerchantConsolidation is preview-only. MerchantClient facades narrow
these services to application capabilities. Configuration remains trusted explicit
administration. There is no public SDK HTTP server or new database/wallet backend.

For TypeScript/Go ports, preserve stable error identities and execution uncertainty,
original request identities, exact decimal-string money, optional unknown values,
network genesis, original transaction/output identity, bounded cursor semantics,
explicit grants/financial authorizations and webhook frame/reference vectors.
Python object repr or exception text is not a portable wire contract. Public
API method names and the existing typed models define semantics for later ports;
this phase does not implement either future SDK.

MercaWeave policy includes explicit receiving group, shared eligible authorization,
selection resource bounds, consolidation thresholds and authorized destination.
Keep serialized bytes, weight, fee-accounting size and verification cost separate.
Potential fee/storage savings and reduced network congestion depend on actual
inputs and structure. Preserve custody, group distribution, permanent retirement
history and independently current recovery evidence. Standard PQ remains an
alternative. Do not override financial or recovery checks for a configuration goal.
