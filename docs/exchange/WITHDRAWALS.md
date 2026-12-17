# Exchange withdrawal authorization and lifecycle

Use `WithdrawalService(registry, accounting=AccountingService(engine), ...)` over
the [reconciled wallet accounting](ACCOUNTING.md) and qualified hot-wallet role.
The current complete example is the owned, temporary regtest fixture
[sdk4_withdrawal_qualify.py](../../scripts/sdk4_withdrawal_qualify.py). It uses synthetic
funds, disables public networking and cleans only resources it creates. Do not adapt
it to mainnet financial operations during development qualification.

The current qualified pattern explicitly combines deposit and hot roles so every
incoming funding transaction has recognized accounting provenance. Dedicated hot
funding uses the separately qualified [consolidation](CONSOLIDATION.md) and
[treasury](TREASURY.md) provenance workflows. An existing
unexplained balance never substitutes for complete reconciliation. Each service is
bound to the same registry/wallet as its AccountingService. Every spending step
refreshes Core-backed reconciliation, identity, synchronization, backup, recovery and
signer readiness. An unresolved financial operation holds further wallet execution.

`authorize` requires an immutable destination, explicit network, exact positive
Amount, FeeLimits and `authorize=True`. It checks the registered hot wallet, owned
Standard PQ change anchor and Core destination validity. Network fees and optional
customer charges remain separate; approved recipient amounts are preserved. No
wallet is automatically unlocked. The default ExplicitApprovalPolicy represents
the caller's explicit owner authorization; it does not authenticate an HTTP user.
The exchange must authenticate and authorize its own request boundary.

For external or multi-person approval, configure ExternalApprovalPolicy with a
stable policy ID and minimum approver count. Its `approvers(immutable_details,
evidence)` must verify your authenticated approval system and return distinct opaque
approver references. SDK checks the count and uniqueness; it does not invent identity
or signature verification. Request details and evidence are passed immutably. Only a
bounded evidence digest and approver references are stored, not approval credentials.
Do not put customer names, secrets or private approval tokens in references.

Instance-wide WithdrawalLimits and approval settings are durably bound and must
match across workers/restarts. The per-transaction limit applies to payout; the
aggregate limit bounds active reserved payout plus maximum fee exposure across the
instance. Per-request fee amount/rate limits also remain immutable. Changed operation
details, policy, approval evidence or fee limits are rejected on identifier reuse.

## Explicit stages

1. `authorize(...)` records approved details without executing a payment.
2. `claim(operation_id)` obtains one durable owner token. No expiry or timeout
   transfers ownership. Keep the token private; never log it or put it in CLI arguments.
3. `reserve(claim)` atomically reserves confirmed, eligible Core-owned inputs and
   exact fund exposure. Inputs cannot be reserved by another operation. Immature,
   locked, unsafe, unconfirmed and already reserved inputs are excluded.
4. `construct(claim)` creates an unsigned transaction with the exact recipient.
5. `fund(claim, rate=..., authorize=True)` uses those explicit inputs without Core
   adding other inputs, verifies fees and identifies change. Core locks are not used
   as a substitute for durable SDK reservations.
6. `sign(claim, authorize=True)` uses Core and verifies exact inputs/outputs, final
   amount/rate limits and signed transaction identity. Signed bytes stay in private
   durable storage; they are not printed or returned in ordinary observations.
7. `validate(claim)` checks current Core acceptance, resources and fees. Validation
   promises neither future acceptance nor confirmation.
8. `broadcast(claim, authorize=True)` rechecks approved outputs and fees, persists
   signed bytes, transaction/witness IDs, output mapping and SUBMISSION_PREPARED,
   then invokes the journal-backed SDK3 send path once.
9. `reconcile(claim)` observes the existing transaction. It verifies exact signed
   identity and active-chain evidence, records submission/confirmation or holds the
   operation. It never sends or creates a replacement.

All monetary values are integer base units. Selection is deterministic and bounded
to 1000 wallet outputs. Current selection prefers larger eligible inputs to reduce
input count; group-aware economic selection is qualified in SDK4.11. Fund reservation
covers the maximum approved fee, not an optimistic estimate. A large maximum fee can
therefore prevent a withdrawal even if the estimated fee is small. Choose deliberate
limits rather than disabling financial guards. Change uses the registered owned
public Standard PQ anchor, avoiding unbacked new group issuance during funding;
address reuse has privacy costs and is recorded in approval details.

Before any send attempt, the claim owner can explicitly cancel an operation whose
pre-submission state and journal establish non-submission. Reservations are released
only at that boundary. Never independently export/broadcast signed transaction bytes
outside this controlled workflow; that invalidates its non-submission evidence.
After SUBMISSION_PREPARED, a timeout, missing reply, expired worker or missing local
completion is insufficient proof to cancel. Claims, inputs, signed bytes and output
mapping remain held for reconciliation. Never fund, sign, recreate, split or retry a
financial mutation through a generic retry helper.

Input reservations are retained after submission and confirmation to preserve the
original operation's input ownership if a reorganization makes an old input appear
available again. Confirmed operations release only aggregate pending fund exposure.
Confirmation loss holds the affected operation and blocks new wallet execution;
there is no automatic recreation or compensating payment. Lost process ownership
requires the controlled recovery procedure qualified in SDK4.14, not a guessed lease
expiry. SDK4.7 alone is not unrestricted production deployment qualification.

Single Standard PQ and MercaWeave destinations are supported here. SDK4.8 supplies
qualified [ordered raw/PSBT construction](ORDERED_TRANSACTIONS.md) for separate repeated
outputs; SDK4.9 integrates batching. Legacy RPC constructors retain their restriction.
Never merge recipients or use joinpsbts as an ordering mechanism.

## MercaWeave for exchange withdrawal operators

MercaWeave lets eligible post-quantum spending inputs share a group authorization,
reducing repeated signature/public-key overhead. For exchanges with many small
deposit UTXOs, economical group-aware selection, consolidation and batching can
lower actual fees, reduce serialized block space and ease congestion pressure.
Standard PQ remains supported when grouping is unavailable or uneconomical.

Core signs and validates both input schemes; the SDK implements no native ownership
cryptography. A MercaWeave recipient does not compress the current transaction's
unrelated spending inputs. Retain Core-qualified group membership with UTXOs rather
than assuming every MercaWeave input belongs to one group. Current staged withdrawals
preserve exact amounts and policy limits across both recipient schemes; later SDK4
subphases qualify economic group selection, batches and measured comparisons.

Backup group state and issued ranges before distributing addresses. Never bypass
authentication, catch-up, accounting or recovery readiness to obtain compression.
Group-aware change must also preserve recovery state; the current anchor change
policy deliberately does not issue new MercaWeave groups during funding. Distinguish
authorization-witness savings from whole-transaction size, verification cost and
actual network fee savings. See [MercaWeave](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[wallet recovery](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md) and
[wallet operations](WALLETS.md) for the comprehensive compatibility and safety rules.
