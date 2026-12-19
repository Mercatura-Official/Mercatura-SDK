# Physical point of sale and QR

A POS integration uses the same original invoice and payment URI as online
checkout. Create one exact obligation under the merchant's authorized issuance
worker. Present its mercatura: URI as text or pass QRPayload to a qualified
QRRenderer adapter. The SDK introduces no image-processing dependency or complete
POS application. Verify the displayed receiving network, amount and original
invoice identity. Never silently replace an address to make a QR image smaller.

Core GUI QR display limits are presentation constraints; they are not universal
protocol or URI size limits. Apply the qualified SDK URI validation and the
renderer-specific capacity check separately. Percent encoding, supported required
parameters and duplicate/ambiguous input rejection are specified in
[payment URIs](PAYMENT_URIS.md). Do not normalize a request into a changed payment.

Keep zero-confirmation display clearly provisional. Six default merchant
confirmations estimate15minutes at150second target blocks, not a checkout-time
promise or guaranteed finality. Configure a merchant's original confirmation
policy explicitly. A cashier's acknowledgement, network callback or authenticated
webhook is not signing authority. Expiry still preserves ownership and late
payments. Receipt printing should distinguish requested, observed, confirmed,
settled and refunded amounts, and display current unknown states accurately.

MercaWeave destinations can receive POS receipts under eligible shared owner
authorization. Later grouping may save signature fees/storage and reduce network
congestion; a QR itself provides no fee guarantee. Preserve group custody,
distribution and recovery evidence even if a POS terminal is retired. Keep private
keys in the approved owner environment, configure group/consolidation policies,
and offer Standard PQ for separate authorization or simpler recovery integration.
