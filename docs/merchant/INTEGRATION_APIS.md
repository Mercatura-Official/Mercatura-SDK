# Merchant integration APIs and application access

Import public types from `mercatura.merchant`. `MerchantProcessor` fixes a deployment
mode and each merchant's maximum policy. `MerchantAccessAdmin` is a trusted,
explicit administration interface. It persists immutable grants in the existing
SQLite store; `revoke` is permanent for that grant identity. A replacement needs
a new grant ID and explicit administrator authorization. Grants have no arbitrary
lifetime record ceiling. Point queries and bounded keyset pages preserve history.

Your application authenticates users before selecting an actor and grant ID.
Those identifiers are public references, not passwords or bearer credentials.
Do not let untrusted request bodies select an actor, construct an admin object,
choose merchant scope, or provide a financial controller. Python objects in one
process are not a hostile-code isolation boundary. Keep privileged administrators,
owner issuers and signing controllers in their intended process and custody role.
No HTTP server, identity provider, token generation or dependency is introduced.

`MerchantClient(scope, actor, grant)` checks its persisted grant on every operation.
A previously bound invoice, event, monitor or financial facade stops operating
when revoked. READ retrieves invoice pages and exact payment totals without an
issuer or spending keys. ISSUE and MUTATE_INVOICE are both needed to create an
invoice, and the existing issuance role and explicit `authorize=True` still apply.
MONITOR advances existing bounded payment and settlement processing. EVENTS reads
and acknowledges a consumer whose internal identity includes deployment, actor
and grant. NOTIFY publishes the existing durable notification bridge. Neither
permission grants any financial authority. Consumer cleanup remains possible after
revocation and does not grant new reads.

Financial permissions are separate: AUTHORIZE_REFUND, AUTHORIZE_TREASURY,
AUTHORIZE_CONSOLIDATION, PREPARE, FUND, SIGN, SUBMIT and RECONCILE. A signer cannot
submit solely because it can sign. Financial methods retain the qualified
controller's destination, fee, amount, reservation, claim, accounting readiness,
spending policy and explicit authorization checks. The configured spending-policy
identity must match the financial engine. Revocation is checked before a call;
it cannot retract a transaction already authorized or submitted. Preserve original
signed bytes and reconcile uncertain operations under an explicitly retained or
new reconciliation grant. Retirement prevents new spending; authorized recovery of
original operations remains available. Access denial before execution uses the
existing FinancialSafetyError with NOT_SUBMITTED; subsequent engine uncertainty
is preserved without rewriting its execution state.

Use `client.issuer(InvoiceService(...))`, `client.monitor(source)`,
`client.events(event_store)` and `client.finance(existing_controller)`. The latter
accepts qualified RefundService, MerchantPayouts, MerchantColdTreasury,
MerchantConsolidation or the read-only IndependentMerchantConsolidation preview.
Configuration stays with trusted explicit existing constructors and
MerchantProcessor rather than an application-facing mutable policy endpoint.
Direct underlying controllers remain available to trusted integrations; passing
one around bypasses application grants by design, so expose the facade instead.

For a public gateway, use an actual WATCH_ONLY wallet database with no vault or
private imports, an existing provider, a watch deployment and READ/MONITOR grants.
Private databases labelled as watch deployments are rejected. Gateway grants cannot
issue or mutate invoices, sign, authorize refunds or submit transactions. An owner
worker can use `WatchOnlyMerchantIssuer(owner_issuer, public_manager)` to create
Standard PQ invoices and mirror their public ownership records. For MercaWeave,
use qualified authenticated SDK7 public group records, pinned monitoring signer,
independently current owner distribution and namespace evidence, completed bounded
recovery, and matching owner/public group managers. The owner worker verifies both
wallet bindings belong to the same merchant. Invoice proof uses the watch ledger's
own sequence and record identity; it never forges a private wallet identity. A
missing private original during recovery cannot become replacement issuance.
Keep this owner coordinator out of gateway and noncustodial monitoring processes.

MercaWeave is appropriate when receipts share eligible authorization within the
same merchant and custody boundary. Group signatures can reduce transaction fees,
storage and network congestion; actual savings depend on inputs and structure.
A public watch process may distribute preauthenticated public group addresses
under an explicitly allowed issuance policy, while the owner retains spending
keys and recovery responsibilities. Preserve current group distribution,
retirement, namespace, submission and backup evidence; a copied snapshot alone
cannot establish freshness. Standard PQ remains an alternative when shared
authorization is unsuitable. Configure confirmation, group, selection,
consolidation, destination and application permission policies explicitly.

Amounts are exact base-unit integers in Python, decimal strings in portable
records; 100 base units equal one MCA. Preserve nullable unknown/current amounts
and original request terms. Settlement eligibility at default six confirmations
is separate from exchange default24, consensus maturity and future instant
finality. Estimated block times are not guarantees. See each subphase's API
contract and the generated public API inventory for portable signatures and enums.
