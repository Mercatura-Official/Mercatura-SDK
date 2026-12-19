# Merchant refunds

`mercatura.merchant.RefundService` adds invoice-linked budgets to the existing
SDK4 `WithdrawalService`. Configure an explicitly authorized merchant finance
wallet and its qualified `AccountingService`; pass the invoice source's
`MerchantSettlementEngine`. The same existing SQLite store, instance and network
are required. A monitoring binding cannot acquire spending rights through this
interface. A separate, explicitly bound merchant liquidity wallet is supported;
the original receiving address and payment attribution remain permanent.

Use `preview(invoice, destination=..., amount=Amount(...), fee_limits=...,
rate=...)` for an estimate. Supply a typed destination established by a trusted
refund policy or an authenticated customer workflow. Never derive a destination
from transaction input addresses. Amount constructors use integer base units:
100 units equal one MCA. Fees are paid from merchant liquidity separately from
the refunded principal. A preview neither reserves inputs nor authorizes spending.

Call `authorize(refund_id, invoice_id, ..., authorize=True)` with exact immutable
terms. The refundable principal is the verified merchant-eligible received amount
less every retained refund reservation, including pending and uncertain operations.
This includes received excess; it never increases the original invoice obligation.
Multiple partial refunds share one transactional budget. A conflicting reuse of an
identity fails; a matching reuse recovers its original operation. A rejected or
interrupted engine authorization retains its reservation until its original intent
is reconciled. Do not choose another ID to bypass a hold.

Each controller admits one active authorization call and rejects a concurrent call
with resource error 9011 before invoking its accounting monitor. Separate workers
still share the transactional invoice budget. Keep financial workers bounded and
retry only the original idempotency identity after resolving readiness or contention.

After authorization, advance the invoice source settlement engine in bounded
steps until complete. `claim`, `reserve`, `construct`, `fund`, `sign`, `validate`
and `broadcast` delegate to the existing SDK4 controller. Funding, signing and
broadcast each require their explicit authorization. Fee limits and actual
recipients are checked again on the funded and signed transaction. Receipt
reconciliation and financial readiness must remain current before further spending.
Refund authorization is recorded only after the existing approval policy succeeds.
Persist claim tokens privately for the owning worker, never in application logs.

`cancel` requires an owned claim and explicit authorization, and only succeeds
when the existing engine proves the transaction has not been submitted. Uncertain
submission retains the exact signed bytes, original identity, input reservations
and principal budget. After a restart, explicitly `recover_submission` and then
`reconcile` the original. Recovery grants reconciliation alone: it cannot rebuild,
resign, cancel or resubmit an uncertain transaction. A lost response is not proof
that no transaction exists.

An accounting hold can also affect a previously submitted or confirmed original.
Fresh `reconcile` verification refreshes its accounting epoch even when its
transaction state stays the same. Other discrepancies and unknown transactions
retain their holds; reconciliation does not itself authorize new spending.

`get_refund`, bounded `refunds(invoice, after=..., limit=...)`, and `balance`
provide durable state. `totals().refunded` is the principal ever authoritatively
observed submitted by this controller, including subsequently held transactions;
it is not guaranteed finality. `REFUND_SUBMITTED` and `REFUND_CONFIRMED` events are
durable local evidence. The existing withdrawal engine calls a refund confirmed
after at least one active-chain confirmation; this is separate from the invoice's
default six-confirmation settlement policy. Confirmation loss produces a
reconciliation hold and does not release the refund budget. Ordinary confirmations
do not guarantee finality. Webhook delivery never authorizes any refund.

For MercaWeave, an original invoice or explicitly established refund destination
may use the existing grouped address format. Eligible inputs sharing qualified
authorization can reduce signature bytes, fees, storage and network congestion;
savings depend on the selected inputs and actual transaction structure. The
existing controller verifies actual Core-authorized transactions. Merchant custody,
group membership, backup and recovery responsibilities remain explicit; funds from
different merchants or unauthorized custody must not be grouped. Standard PQ
addresses remain an alternative. Receiving and input selection policies are
configurable through the existing wallet interfaces; no new merchant wallet engine
or signing algorithm is introduced. Independent/offline wallet signing uses the
SDK6/SDK7 infrastructure and separately qualified treasury handoffs, not this
Core-backed refund facade's online signer.

This is SDK infrastructure qualified with synthetic isolated pinned Core regtest
funds. Production policies, customer authentication, platform deployment and final
release qualification remain integrator responsibilities.
