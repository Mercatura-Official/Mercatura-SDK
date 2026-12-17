# Exchange withdrawal batching

Batching uses the [authorized withdrawal lifecycle](WITHDRAWALS.md) and
[ordered transaction primitive](ORDERED_TRANSACTIONS.md). It does not add another
broadcasting path. Configure `ExchangePolicy(enable_batching=True)` explicitly;
defaults remain disabled. Each member must already have its own immutable withdrawal
authorization. A batch also requires explicit authorization, fee limits and approval
evidence. Customer amounts and destinations never change to fit a batch.

Construct `BatchWithdrawalService` with the same registry, reconciled AccountingService,
WithdrawalLimits and approval provider as individual withdrawals. BatchPolicy binds
the maximum member count, interval and resource limits durably. Its defaults are
64 members, 60 seconds, a 400000-byte SDK budget, a 400000 conventional-weight
ceiling and 16000 verification-cost units. The byte budget is configurable separately
(up to the SDK transaction transport bound); Core's actual weight and standardness
checks remain mandatory. Native PQ witness-heavy transactions can exceed100000 bytes
while satisfying the weight limit. Fee and block-space accounting use full serialized
bytes without a witness discount; conventional weight is a separate policy metric.
These transaction guards are not block capacity limits. Maximum configurable member count is 500, additionally subject to bounded
metadata, financial and actual Core resource limits. No witness discount applies.

Call `enqueue(operation_id, urgent=..., authorize=True)` for authorized members.
`preview()` returns deterministic candidate chunks after the configured interval or
an urgent request. Ordering uses durable priority, recorded timestamp and identifier.
Wall-clock timestamps are not guaranteed to follow insertion order. An explicit
`maximum_size` can split candidates into smaller chunks without changing amounts.
Preview is read-only and does not reserve, sign or broadcast.

Existing stored byte budgets remain unchanged on upgrade. Reopen with the matching
policy, then use `reconfigure(new_policy, operation_id=..., authorize=True)` to revise
it explicitly. Revision is audited and rejected while any batch is active or uncertain.
Other workers must adopt the new policy; stale-policy spending is rejected. Queue capacity is 4096
active entries; entries leave the queue atomically when attached to a batch.

Pass the exact chosen ordered operation tuple to `authorize_batch`. Attachment is
one SQLite transaction: either the container and all members are attached, or none
are. Immutable original approval digests and full recipient details are checked.
Unique membership prevents independent member execution or another batch from using
the same withdrawal. Reusing a batch identifier with changed details fails.

Use the same explicit `claim`, `reserve`, `construct`, `fund`, `sign`, `validate`,
`broadcast` and `reconcile` stages. Construction preserves a separate output for
every member, including identical destination/amount pairs. Final mapping binds each
operation ID to its own vout, amount and script. Change is identified separately.
Core-backed balance, input, fee, authorization, backup and recovery checks remain.
The [isolated batch qualification](../../scripts/sdk4_batch_qualify.py) demonstrates
synthetic regtest flows; do not run qualification against existing user nodes/data.

## Financial and failure behavior

The default network fee payer is the exchange. Each recipient receives its full
approved amount. Actual network fees are attributed proportionally by exact integer
largest remainders: allocate floor shares first, then remaining base units by
descending fractional remainder and ascending operation ID. Allocated shares sum
exactly to the actual fee; each member's fee cap is checked before submission.
Network fee attribution is separate from a customer service charge and does not
authorize deducting it from the payout. See the qualified [fee policies](FEES.md) for equal allocation and explicit customer-paid charges.

The batch container records aggregate execution; individual withdrawal accounting
records carry their payout and allocated fee. Reconciliation counts those member
flows once, never adds the container amount again. Member lifecycle, signed identity
and output maps advance atomically after the shared submission. Durable signed bytes
and mappings precede any send. Lost replies retain the original batch and members;
there is no splitting, rebuilding, new batch or financial mutation retry after an
ambiguous submission.

Oversized or uneconomical plans can be rejected before submission. Configure smaller
deterministic preview chunks or explicitly cancel a batch whose controlled pre-send
state proves non-submission, then requeue still-authorized members. Cancellation
retains the old container's immutable approval/history. Never use a timeout, missing
completion or expired worker claim as proof that a batch was not executed. Submitted
and uncertain members remain excluded from other execution. Process recovery and
operator claim adoption are qualified in SDK4.14.

## MercaWeave for high-volume withdrawal schedulers

MercaWeave shares post-quantum authorization overhead among eligible inputs with an
authenticated common group. A short batch interval can gather enough eligible UTXOs
to reduce signature/public-key overhead, actual transaction fees, serialized block
space and congestion pressure. Urgent requests may reasonably trade some savings for
earlier processing. Group-aware consolidation can improve later input availability;
it remains a separate explicitly authorized operation, never automatic sweeping.

The batch input planner reads qualified Core group information and compares bounded
greedy/group candidates using pinned input/witness costs. It prefers economical
input overhead rather than MercaWeave unconditionally and does not claim a global
optimum. A large Standard PQ input can be cheaper than several grouped inputs.
Arbitrary MercaWeave inputs do not necessarily share a group. Paying a MercaWeave
recipient does not compress the current transaction's unrelated inputs.

Selection evidence labels estimates separately from measured final witness bytes,
serialized size, signature/group counts, verification cost and fee. Public witness
structure supports measurement; Core separately validates cryptographic authorization
and standardness. Estimated savings never waive actual fee or resource checks.
SDK4.11 supplies expanded workload comparisons and documented uneconomical cases.

Retain group state, issued ranges, allocation records and signed batch evidence in
backup/recovery procedures. Authentication, catch-up and complete accounting are
mandatory before spending. Never bypass recovery safeguards to obtain compression,
and never merge repeated outputs to manufacture a fee saving. Standard PQ remains
fully supported. See [MercaWeave](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[wallet recovery](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md) and
[accounting/reconciliation](ACCOUNTING.md) for comprehensive compatibility and safety.
