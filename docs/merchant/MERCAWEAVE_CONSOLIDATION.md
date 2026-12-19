# Merchant receipt consolidation

Use `MerchantConsolidation` with the existing SDK4 `ConsolidationService`, or
`IndependentMerchantConsolidation` with SDK7's `GroupConsolidationPlanner`.
These adapters preserve the existing selection, fee, signing, reservation,
submission and recovery infrastructure. They introduce no wallet engine,
cryptographic algorithm or storage backend.

The Core-backed controller verifies the merchant's explicitly bound spending
wallet and its deposit role. The target must be an established hot-wallet anchor
bound to the same merchant, with qualified monitoring and backup evidence.
Source and target may be the same wallet: the existing accounting controller
records only the network fee as an outgoing amount. Separate target wallets use
the existing independently verified internal receipt path. Neither option permits
cross-merchant input grouping or assumes control of an unbound destination.

Configure the existing `ConsolidationPolicy` for minimum/maximum inputs, eligible
balance and output thresholds, byte/weight/verification limits and scheduling
policy. A new named merchant configuration requires explicit authorization;
reusing its identity recovers identical terms. `preview(rate=..., fee_limits=...)`
returns a bounded, read-only `MerchantConsolidationPreview`, or no qualifying plan.
It grants no spending authority and reserves no inputs. Unknown or incomplete
qualified inventory fails closed; no sampled wallet inventory is labelled complete.
The existing default qualified Core observation is bounded to 1,000 candidate
UTXOs. This is a per-operation observation bound, not a lifetime record ceiling.

The preview retains the existing plan, eligible inputs, explicit target and
exact integer estimates. Its comparison distinguishes serialized bytes, weight,
fee-accounting size and verification cost. The Standard PQ baseline is a
hypothetical same-input-count comparison; it does not convert live funds or
promise globally optimal savings. One MCA equals 100 base units. Use integer
`Amount`, exact `FeeRate` and explicit `FeeLimits` throughout.

For example, the owned regtest gate consolidated two original 5,000-unit
MercaWeave receipts sharing authorization. The signed transaction measured 5,520
serialized bytes, weight 6,054 and verification cost 6; its full-byte fee-accounting
size was 5,520. At the qualified rate, its fee was six units. The hypothetical
two-input Standard PQ estimate was 10,716 bytes and eleven fee units. Those
specific savings depend on that actual eligible group and transaction structure.

`authorize(local_id, preview=..., fee_limits=..., authorize=True)` records the
original input selection, destination, tip, fee ceiling and approval identity
before delegating financial authorization. The existing SDK4 consolidation
contract allocates **input total minus the authorized maximum fee** to the
recipient, returning unused fee budget as source change. With 10,000 inputs and
a 100-unit ceiling, the authorized recipient receives 9,900; a six-unit actual
fee leaves 94 units of source change. A preview's estimated net receive is not an
additional exact-output obligation. In the qualified same-wallet flow, recipient
and source change remain in the same merchant wallet and total 9,994. Original
invoice amounts, customer receipts and refund destinations are never rewritten.

Drive the original `get`, `claim`, `reserve`, `construct`, `fund`, `sign`,
`validate`, `broadcast` and `reconcile` lifecycle. Funding, signing and submission
retain explicit financial authorization and fresh existing-engine checks. Store
claim tokens, original bytes, configuration and checkpoints privately and durably.
After uncertain submission, explicitly recover the original reconciliation-only
claim; do not rebuild, release reservations or blindly resubmit. Use `cancel` only
when the existing engine proves the owned operation remains unsubmitted.
Scheduling or thresholds alone never authorize a spend.

For independent Standard PQ/MercaWeave custody, supply an existing qualified SDK7
planner and explicitly configured destination tuple to
`IndependentMerchantConsolidation`. Its `preview(destination, rate=..., limits=...)`
preserves SDK7's policies, eligible shared authorization, exact fee comparison and
manual input order. It has no signing or submission method and does not promote a
merchant monitoring capability. An independently authorized SDK6/SDK7 wallet
signing/submission workflow may consume the original funding preview under its
established spending policy. The live native quote covered 33,500 owned units,
creating zero financial operations, reservations, signatures or submissions.

Do not use an invoice receiving address as an internal consolidation destination:
both adapters reject permanently assigned invoice scripts so an internal transfer
cannot be attributed as a fresh customer payment. Invoice gross receipt evidence
and refunded principal remain separate from wallet liquidity and consolidation.

MercaWeave is appropriate when actual eligible inputs share authorization and the
merchant accepts the corresponding group custody and recovery responsibilities.
It can reduce signature bytes, fees, storage and network congestion. Distinct
authorization groups, small input sets or other transaction structure can reduce
or eliminate savings. Standard PQ remains an alternative. Configure receiving
group and selection policies deliberately; retain permanent address ownership,
native backups, original group records and restart evidence. Never combine funds
across unauthorized custody or merchant boundaries.

Merchant settlement defaults to six confirmations and remains configurable;
exchange settlement defaults to 24. These policies, consensus maturity, wallet
selection and ordinary transaction confirmation are separate. Notifications are
never financial authorization and ordinary confirmations never guarantee finality.
Pinned isolated regtest qualification does not establish unrestricted production,
platform or release qualification. Existing maintenance restrictions remain.
