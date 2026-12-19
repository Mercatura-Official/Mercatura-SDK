# E-commerce checkout

Persist your order reference and merchant scope before requesting an invoice.
Use a stable invoice ID, the same external order reference and exact positive
Amount. Identical requests recover the original invoice; a changed amount,
recipient, wallet, confirmation policy or order identity must fail safely. Fetch
an existing invoice instead of silently issuing a new one when a customer reloads
checkout. The original amount and receiving address remain permanent.

Display invoice.payment_request(label=..., message=...).text and use a qualified
QR renderer if needed. Labels/messages are presentation, not payment accounting.
Expiration is a customer-interface deadline, not permission to forget an address.
Keep observing late receipts and preserve underpaid/excess amounts. Default REVIEW
policies require integrator disposition; ACCEPT policies remain explicit original
invoice terms. No policy silently refunds or changes a requested obligation.

Your bounded monitoring worker observes exact transaction/output identities from
the existing public provider and commits durable checkpoints. Use current
payment totals and settlement evidence; an unknown current amount is not zero.
Mempool observations can be displayed as provisional. Payment detected does not
mean settled. Configure confirmation counts deliberately; six is the merchant
default and24 remains the exchange default. Fulfillment decisions belong to your
application and cannot claim guaranteed finality from ordinary confirmations.
Use an idempotent order-state transition keyed to stable event and invoice IDs.
Webhook authentication only establishes notification authenticity and integrity.

Keep order, merchant, wallet, invoice and notification identities separate in
multi-merchant deployments. Browser users must not choose financial controllers,
trusted webhook endpoints, actor grants, refund destinations or payout recipients.
Full/partial refunds require a separately established destination, exact remaining
refundable principal, explicit approval and the original submission journal.

MercaWeave receiving groups suit high-volume orders sharing eligible owner
authorization. Potential fee/storage reductions and lower network congestion
depend on actual selected inputs and signature grouping, not invoice count.
Keep merchants/custody separated, retain group issuance and recovery metadata,
and configure group/confirmation/consolidation policies. Standard PQ is the
alternative for independent authorization or different recovery arrangements.
