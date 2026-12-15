# Mercatura SDK Merchant Integration

Specification version: 1.0
Development phase: SDK2.13
Status: Approved architecture; implementation qualification pending.
Core reference: CORE_REFERENCE_COMMIT

## 1. Scope

Provide reusable merchant payment infrastructure for
online commerce, physical merchants, payment processors
and independent applications.

Support Python, TypeScript and Go through shared
wallet, transaction, monetary and event interfaces.

## 2. Noncustodial architecture

Payments SHALL be directed to merchant-controlled wallets.

No mandatory intermediary, centralized payment service,
developer fee or SDK transaction surcharge.

The SDK does not take custody of merchant funds.

## 3. Integration models

Supported models:

- RPC_BACKED
- INDEPENDENT_WALLET
- WATCH_ONLY
- PAYMENT_PROCESSOR
- OFFLINE_SIGNER

RPC-backed merchant integration is implemented first.

Independent wallet support follows native wallet
implementation and qualification.

## 4. Shared infrastructure

Reuse the existing SDK interfaces for:

- Monetary accounting
- Wallet management
- Blockchain queries
- Transaction construction
- Transaction authorization
- Recovery and readiness
- Durable accounting journals
- Events and notifications

Do not duplicate exchange infrastructure unnecessarily.

## 5. Payment address schemes

Standard PQ is the default receiving scheme.

MercaWeave is explicitly selectable when supported,
activated and recovery-ready.

Recognition of an address does not establish ownership,
spendability or financial readiness.

## 6. Merchant isolation

Maintain explicit merchant and wallet identities.

Isolate invoice records, payment accounting, refund
operations and authorization boundaries between merchants.

Support separate receiving, operational and treasury wallets.

Receiving and monitoring services should not require
treasury private keys.

## 7. Merchant readiness

Invoice issuance requires applicable:

- Network verification
- Wallet identity verification
- Ownership authentication
- Recovery readiness
- Issuance reconciliation
- Durable storage availability

Settlement additionally requires synchronized blockchain
state and complete applicable accounting.

Refunds additionally require signing capability,
financial readiness and explicit authorization.

Unknown required readiness conditions fail closed.

## 8. Invoice identity

Each invoice SHALL have an immutable merchant-scoped
identifier and immutable payment request.

Persist:

- Invoice identifier
- Merchant identifier
- External order reference
- Wallet identifier
- Network genesis hash
- Receiving address and authorization scheme
- Requested amount in integer base units
- Creation and expiration timestamps
- Required confirmations

Mutable lifecycle state is maintained separately from
immutable invoice terms.

An identical repeated creation request may return the
existing invoice.

A conflicting request using the same identifier is rejected.

## 9. Address allocation

Allocate a dedicated receiving address per invoice by default.

Persist issuance and the invoice association before
publishing the payment request.

When Core address allocation and the merchant journal
cannot share one database transaction, use a durable
operation record and explicit reconciliation.

Never claim cross-system atomicity.

Never reassign an expired or cancelled invoice address.

An uncertain allocation outcome SHALL NOT authorize
address reuse.

## 10. Monetary precision

One MCA equals 100 base units.

Minimum positive representable invoice amount:
one base unit, equivalent to 0.01 MCA.

Maximum individual amount follows the shared monetary
specification.

All payment accounting uses integer base units.

Reject floating-point amounts and silent rounding.

Dust, relay and merchant minimum-payment requirements
remain separate from monetary representation.

## 11. Fiat-denominated invoices

Support optional externally supplied exchange-rate quotes.

Record:

- Original fiat amount and currency
- Exact rational exchange rate
- Rate direction and units
- Rate source
- Quotation timestamp
- Explicit rounding policy
- Resulting integer MCA amount

Reject missing, invalid or expired quotations according
to the merchant's configured quotation policy.

The MCA amount becomes immutable upon invoice issuance.

Do not require a particular price provider.

The SDK does not guarantee the economic accuracy
of an externally supplied quotation.

## 12. Invoice expiration

Default invoice lifetime: 1800 seconds.

The merchant may configure another positive lifetime.

Use UTC timestamps with an explicitly defined unit.

At or after the expiration timestamp, the invoice is expired
unless its applicable lifecycle policy records completion.

Expiration does not invalidate blockchain payments.

Continue monitoring expired and cancelled destinations.

## 13. Core payment URI compatibility

The pinned Core implementation is located in:

    src/qt/guiutil.cpp
    src/qt/guiutil.h
    src/qt/paymentserver.cpp
    src/qt/test/uritests.cpp

Core retains internal function names parseBitcoinURI
and formatBitcoinURI.

The public URI scheme is mercatura:.

Do not generate mercatura:// URIs.

Recognized query parameters:

- amount
- label
- message

Unknown required parameters prefixed req- are rejected.

Unknown optional parameters may be ignored.

Recognized required parameters SHALL follow applicable
Core-compatible semantics.

The SDK SHALL generate unambiguous payment requests.

Reject duplicate recognized parameters, including
duplicates introduced through req- aliases.

This is an intentional stricter SDK input policy.

## 14. URI monetary formatting

Use exact decimal MCA amounts with at most two
fractional digits.

Generate canonical invoice amounts with two digits
after the decimal point.

Do not generate exponent notation, thousands separators,
negative amounts or floating-point approximations.

Encode labels and messages using UTF-8 percent encoding.

Treat decoded text as untrusted application data.

Validate the destination independently against the
explicit network and supported authorization schemes.

URI parsing alone does not establish address validity.

## 15. QR-code generation

Reuse the existing Mercatura payment URI format.

The pinned Qt QR implementation uses:

- MAX_URI_LENGTH = 255
- UTF-8 byte encoding
- QR_ECLEVEL_L
- QR_MODE_8

The Qt limit is a GUI compatibility limit, not a
consensus or general URI protocol limit.

For the initial interoperable SDK QR profile, restrict
generated payment URI payloads to 255 UTF-8 bytes.

This is a conservative SDK profile.

Never truncate a payment URI to fit a QR code.

QR rendering dependencies and cross-platform scanning
compatibility require implementation qualification.

## 16. Invoice lifecycle

Supported primary states:

- CREATED
- AWAITING_PAYMENT
- PAYMENT_DETECTED
- PARTIALLY_PAID
- CONFIRMING
- PAID
- COMPLETED
- EXPIRED
- CANCELLED
- REORGANIZED
- RECONCILIATION_REQUIRED

Track payment conditions independently:

- Late payment
- Excess payment
- Conflict
- Accounting uncertainty

Do not treat the lifecycle as irreversible.

Merchant fulfillment and blockchain settlement are
distinct operational facts.

## 17. Payment identity

Identify each received output using:

    network genesis + txid + output index

Deduplicate repeated observations.

The immutable output amount and destination SHALL
remain consistent across repeated observations.

Conflicting immutable observations require reconciliation.

Do not count a transaction twice merely because it
was rediscovered through another event source.

## 18. Partial payments

Support multiple received outputs per invoice.

Maintain separate observed and settlement-eligible totals.

Do not include conflicted or inactive-chain outputs
in confirmed settlement accounting.

Use exact integer arithmetic.

An invoice is financially paid only when its eligible
total reaches its required amount and readiness holds.

## 19. Excess payments

Record the exact excess above the invoice amount.

Do not automatically refund excess payments.

Do not silently apply excess payments to another invoice.

Preserve the complete received-output accounting history.

## 20. Late payments

Record payments observed at or after expiration
according to the merchant's documented observation policy.

Observation time is not proof of original broadcast time.

Preserve uncertainty when a payment is first discovered
during a later rescan.

Late payments require explicit merchant disposition.

Cancellation does not prevent receipt of funds.

## 21. Confirmation policy

Default required confirmations: 6.

Zero-confirmation settlement is disabled by default.

Support configurable positive confirmation thresholds
and amount-dependent risk policies.

Coinbase maturity follows Core consensus:
100 blocks under the pinned reference.

Confirmation thresholds are risk controls, not
guarantees of irreversible settlement.

Automatic fulfillment before settlement is disabled.

## 22. Settlement eligibility

An output is settlement-eligible only when:

- Its network and destination are verified.
- Its immutable identity is consistent.
- It is in the applicable active chain.
- Its required confirmations are satisfied.
- Applicable maturity requirements are satisfied.
- It is not conflicted.
- Required accounting and synchronization checks pass.

Do not substitute mempool presence for confirmed settlement.

Previously observed payments may become ineligible.

## 23. Reorganizations

Recalculate confirmation counts and settlement totals
when active-chain membership changes.

A previously paid invoice may become underpaid,
unconfirmed or subject to reconciliation.

Notify the merchant.

Do not erase prior fulfillment records.

Already delivered goods and services require separate
business reconciliation.

## 24. Refund authorization

Support full and partial refunds.

Require:

- Unique merchant-scoped operation identifier
- Associated invoice or accounting reference
- Verified refund destination
- Exact positive refund amount
- Explicit fee policy
- Explicit merchant authorization
- Applicable financial readiness

Do not automatically infer the refund destination
from transaction input addresses.

## 25. Refund accounting

Persist refund requests before execution.

Prevent duplicate operation execution.

Reject conflicting reuse of an operation identifier.

Track cumulative refunds and reserved refund amounts.

Do not authorize a refund exceeding the merchant's
explicit refundable balance.

Keep refund principal and network fees distinct.

Ambiguous submission outcomes require reconciliation.

Do not automatically retry a potentially executed refund.

## 26. Transaction batching

Reuse the existing multi-output transaction model.

Support batched refunds, operational payouts and
treasury transfers.

Preserve exact operation-to-output associations.

Do not silently merge unrelated refund obligations.

Apply the shared transaction fee and authorization rules.

## 27. Notifications

Provide notifications for:

- Payment detection
- Partial payment
- Confirmation progress
- Invoice settlement
- Invoice expiration
- Late payment
- Excess payment
- Reorganization
- Refund status changes

Reuse the SDK2.14 event architecture.

Event notifications are not independent proof of
financial settlement.

## 28. Webhooks

Support optional authenticated HTTPS delivery.

Use HMAC-SHA3-384 with a dedicated webhook secret.

Authenticate the exact event payload and applicable
event identity, timestamp and protocol version.

Use a versioned, unambiguous canonical authentication
format to be finalized before implementation.

Do not reuse wallet seeds or RPC credentials as
webhook authentication secrets.

Require bounded payloads and delivery attempts.

Do not follow redirects automatically.

Validate TLS certificates and destination policy.

Protect webhook configuration and delivery against
unauthorized access to internal network resources.

## 29. Webhook replay and delivery

Use unique event identifiers and authenticated timestamps.

Require receiver-side replay protection.

Persist delivery attempts and outcomes.

Retries SHALL preserve the underlying event identity.

Use bounded retry policies and explicit failure handling.

Do not claim exactly-once delivery.

Receiver processing must be idempotent.

Exact timestamp tolerance, retry schedule and
authentication envelope require implementation approval.

## 30. Durable merchant accounting

Maintain durable records of:

- Invoices
- Address associations
- Received outputs
- Settlement observations
- Refund operations
- Network fees
- Fulfillment references
- Reconciliation state

Use transactional uniqueness constraints.

Maintain an auditable history of financial state changes.

External accounting systems retain authority over
their own ledgers.

## 31. Merchant security

Never expose private keys, wallet master seeds,
recovery secrets or RPC credentials in merchant-facing
payment requests or ordinary diagnostic output.

Require explicit authorization for financial mutations.

Keep receiving and monitoring independent of
private signing wherever possible.

Bound untrusted metadata and reject invalid identifiers.

## 32. Integration scope

Initial SDK scope:

- Python merchant interface
- TypeScript merchant interface
- Go merchant interface
- Invoice generation
- Payment monitoring
- Refund management
- Payment URI and QR generation
- Webhook infrastructure

Deferred applications:

- WooCommerce plugin
- Shopify integration
- Standalone payment gateway
- Dedicated point-of-sale application

## 33. Shared schemas

Merchant invoice and payment schemas define shared
metadata contracts.

They do not independently establish ownership,
cryptographic authenticity, accounting completeness
or transaction validity.

Semantic validation remains mandatory.

## 34. Permanent validation

Retain tests covering:

- Exact monetary conversion
- URI compatibility and ambiguity rejection
- Invoice expiration
- Payment deduplication
- Partial and excess payments
- Confirmation and maturity requirements
- Reorganizations
- Late payments
- Refund authorization
- Merchant isolation
- Durable operation records
- Webhook authentication and replay protection

Reference models SHALL remain distinguishable from
production integration tests.

## 35. Qualification boundaries

SDK2.13 establishes merchant architecture and
reference behavior.

Production payment processing, actual wallet issuance,
QR scanning, webhook delivery, database durability
and external commerce integrations remain unqualified.

Apply the mandatory joint Core and SDK compatibility
audit before release.
