# Troubleshooting and operational limits

An invoice conflict (existing operation identity, changed terms) requires
recovering the original invoice or explicitly creating a distinct authorized
business obligation. Do not modify its amount, recipient, expiry or policy.
A pending issuance after interruption requires original-only reconciliation;
missing original ownership evidence remains a hold. Expiry does not free an address.

For incomplete history, unsynchronized providers, unknown ownership or stale
checkpoints, present current amounts as unknown and preserve known historical
receipt evidence. Resume bounded reconciliation from its durable cursor. Do not
coerce unknown to zero or use a partial page as a complete balance. Confirmation
loss can reverse settlement even when the receipt's own block survives. Repeated
observations cannot duplicate financial effects. Confirmations are not finality.

Financial readiness failures may reflect wallet scanning, missing backup,
reservations, submission uncertainty or accounting reconciliation. Inspect the
existing typed readiness/error state. Reconcile original signed transactions and
current authoritative chain observations. Do not clear a hold, recreate an intent,
replace a transaction or release reservations simply to make a preview succeed.
Separate wallet liquidity from invoice settlement and merchant obligations.
Refund budgets retain uncertain original principal. Refund destinations must be
explicitly established; input addresses are not a safe inferred destination.

Webhook failures consume a bounded durable delivery attempt. Retry with the
original event ID/body and fresh timestamp/MAC, within the qualified policy.
Validate trusted administrator endpoints and dedicated secrets, preserve receiver
inbox state, and acknowledge idempotent application effects durably. Exhaustion
is recorded failure, not success or permission to repeat a financial action.
Do not log secrets, private custody or unbounded remote response bodies.

MercaWeave mismatches require checking exact group ownership, public authentication,
namespace/distribution freshness and recovery state. Eligible shared authorization
may save transaction fees/storage and network congestion, but unrelated merchant
funds must never be grouped. Preserve permanent ownership and authorized custody,
configure group/selection/consolidation policies, and use Standard PQ when separate
authorization or recovery requirements fit better. Reimported public data alone
does not prove freshness or spending authority.

Qualification is synthetic isolated pinned Core regtest and the recorded Linux
platform. It is not unrestricted production, other-platform or public-release
approval. Maintain SDK3-BUILD-001 restricted setuptools84.2.1 offline pinned builds,
explicit packages and exact artifact checks. Preserve100confirmation candidate
coinbase eligibility versus101normal wallet selection. Repeated destinations use
qualified ordered SDK construction; Core RPC restrictions remain and outputs are
never silently merged. SDK4-HISTORY-001 retains bounded SDK processing while Core
internal wallet-history RPC costs remain deferred. No Core modifications,
unapproved dependencies, public publication or SDK9 are authorized by these guides.
