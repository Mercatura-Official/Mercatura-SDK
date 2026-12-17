# Exchange fee management and customer charges

Use FeeManager over the same verified Core node as the transaction client. Quotes
are advisory; funding, signing, validation and immediate pre-broadcast verification
retain exact FeeLimits and Core policy checks. No fee estimate authorizes execution.
All amounts are integer MCA base units; one MCA is100 base units. Fee rates are exact
rational values. SDK quotes round up rather than using floating-point arithmetic;
Core's final funded/accepted transaction fee remains authoritative.

`quote(serialized_bytes, verification_cost, limits=...)` reads Core's estimator,
relay minimum and mempool minimum. An unavailable estimate stays unavailable: no
automatic fallback rate is chosen. An explicitly supplied rate must satisfy current
relay policy and approved amount/rate caps. Estimated size assumes the pinned default
bytes-per-sigop policy20; final Core acceptance supplies its actual fee size. A chain
change during quotation fails rather than publishing a mixed-context quote.

There is no fee witness discount. Fee sizing uses the full serialized transaction
and applicable verification cost. Conventional transaction weight is a separate
standardness metric; it must not be substituted for billable full-byte size. The
batch byte budget is configurable separately from Core's actual weight ceiling.

## Authorized payout and charge semantics

FeePolicy defaults to `payer='exchange'`, `allocation='proportional'`, and zero fixed
service charge. Pass it explicitly to withdrawal authorization for customer-paid
network fees, equal allocation or a fixed withdrawal charge. Approval includes the
policy and maximum customer debit. The recipient always receives the approved payout.
Customer-paid network fees are an additional explicitly authorized external-ledger
charge, not a deduction from that payout. This interface exposes no implicit payout
deduction mode and never executes a customer-ledger debit itself.

For example, a100-base-unit payout,10-base-unit network-fee cap and2-base-unit fixed
charge authorize at most112 customer base units when the customer pays network fees.
If the allocated final network fee is6, the charge instruction is108 while the
recipient still receives100. With exchange-paid fees the corresponding customer
instruction is102; the exchange separately accounts for the6 network units.

The application must reserve/authorize the appropriate customer funds in its own
ledger and use the durable operation identifier for idempotence. SDK records are
integration evidence, not a complete customer trading ledger. No distributed atomicity
or exactly-once external effect is claimed. Never create another withdrawal or
repeat a ledger effect under a new identifier after an uncertain reply.

`AccountingService.fees(operation_id)` separates funded estimated fees, known
submission fee shares, fixed service charges and maximum/total customer debit
instructions. Before submission evidence establishes execution, actual fee/debit
fields remain unknown. A reconciliation hold suppresses a new debit instruction;
it does not assume that a previously charged customer can be refunded or debited
again. External ledger execution is never inferred from a local fee record.

## Allocation within a batch

All members approve the same allocation method. Payers and fixed service charges
may differ per member and remain immutable. Equal allocation uses equal weights;
proportional allocation uses approved payout amounts. Both use exact largest
remainders: allocate floor shares, then remaining base units by descending fractional
remainder and ascending operation-identifier tie-break. Every allocated total equals
the actual network fee. Each member's approved fee cap and the batch cap are checked.
No remainder is lost, silently donated or deducted from recipients.

Original SDK4.9 approvals retain exchange/proportional semantics and their original
immutable identity. Changing an existing fee policy requires a new explicitly
authorized operation under the controlled lifecycle, with proof that the original
was not submitted; an ambiguous operation cannot be replaced this way.

## MercaWeave for exchange fee and accounting operators

MercaWeave groups eligible post-quantum authorizations, reducing repeated signature
and public-key overhead. Standard PQ uses5268 witness bytes per spending input;
one eligible MercaWeave group uses5301 plus39 per additional input. These figures
exclude other transaction bytes. Group-aware UTXO management, consolidation and
withdrawal batching can reduce actual fees, block-space consumption and congestion
pressure. A single grouped input can be larger than a Standard PQ input; rounding,
input values, change and current relay policy can make grouping uneconomical.

Use qualified Core group information; arbitrary MercaWeave inputs do not necessarily
share a group. Paying a MercaWeave destination does not compress unrelated input
authorization. Compare complete transactions, not just witness percentages, and
distinguish authorization bytes, total serialized bytes, signature count, verification
cost and actual fee. Never present an estimate as guaranteed savings.

`measure_signed` checks an existing fully signed candidate through Core and returns
its measured fee, full size and public authorization structure. It does not broadcast
or prove that the fee has been paid. `compare_fee_outcomes` labels estimated versus
measured comparisons and retains negative or zero savings honestly. The isolated
[fee qualification](../../scripts/sdk4_fee_qualify.py) compares matched synthetic
Standard PQ and MercaWeave workloads, then confirms both transactions.

Preserve group state, issued ranges and wallet recovery evidence before spending.
Do not bypass authentication, catch-up, backups or exact financial limits to obtain
compression. Core remains the cryptographic authority; structural measurement is
not independent signature validation. See [MercaWeave](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[wallet recovery](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md),
[batching](BATCHING.md) and [accounting](ACCOUNTING.md) for comprehensive limits.
