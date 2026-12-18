# Exchange accounting and reconciliation

Use `AccountingService(settlement_engine)` after the [settlement guide](SETTLEMENT.md).
SDK records are integration evidence, not a customer trading ledger. Amounts use
integer MCA base units (100 per MCA), with separate network fees and customer charges.
Core, SQLite and the exchange ledger commit independently; no distributed atomicity
or exactly-once external effect is promised.

`reconcile()` refreshes monitoring and settlement, compares recognized incoming and
recorded outgoing/fee flows with Core's wallet balances and history, and returns an
exportable `ReconciliationReport`. `to_json()` contains monetary totals, transaction
identifiers and reasons, without customer identity fields or credentials. Protect
reports as operational data. Large transaction lists are limited to 128 entries with
explicit total counts; the durable polling history retains the underlying evidence.

The wallet total is trusted plus untrusted-pending plus immature amounts; the
confirmed category overlaps trusted funds and is reported separately. Locked coins
remain wallet assets and are not subtracted from this total. Spending availability
and reservations are separate qualified wallet/withdrawal concerns. Historical flow
totals use bounded exact integer aggregation rather than imposing a transaction's
maximum-money bound on lifetime turnover.

This accounting baseline has zero unexplained opening funds. Pre-existing balances,
unallocated owned-address payments, missing transactions, conflicts, unknown status,
incomplete accounting and unexplained balance differences require reconciliation.
The SDK never guesses a missing amount, treats unknown as confirmed absence, or
adjusts balances to make a report match. Existing-wallet onboarding must establish
explicit transaction provenance through the qualified operator/treasury workflows;
editing an opening balance to conceal a discrepancy is unsafe.

## External customer-ledger contract

Call `request_credit(txid, vout, operation_id=..., authorize=True)` only under your
approved deposit-credit policy. It performs fresh reconciliation and eligibility
checks, then atomically records one durable credit request and CREDIT_REQUESTED
notification. A new operation for the same deposit resolves to the existing request;
operation reuse for different immutable details fails. Concurrent workers cannot
create duplicate requests. A PENDING request is permission for your explicitly
idempotent consumer contract, not proof that an external credit occurred.

Register each consumer with `subscribe(consumer_id)`, read bounded `events`, and
acknowledge each event only after its handling succeeds. A lost acknowledgement
redelivers the same durable event ID with `replay=True`. Consumers have independent
acknowledgements. A newly registered consumer can replay retained historical events;
backpressure remains until all registered consumers acknowledge. The SDK never
expires unacknowledged delivery or silently discards an event.

A `WALLET_SETTLEMENT_SUSPENDED` event applies to every deposit in its named wallet;
its anchor is routing information only. Keep external credits and receipts intact,
suspend affected credit decisions and reconcile the wallet. It never authorizes an
automatic reversal or compensating payment. The pending-notice record survives
outbox backpressure independently of the already committed financial hold.

An implementation of `IdempotentLedgerConsumer.accept(event)` must durably recognize
the event ID and original operation ID before applying a customer-ledger effect.
The SDK does not invoke it automatically. An explicit redelivery must retain those
same IDs and amounts, including after an uncertain external reply. Generic financial
mutation retries and a new credit operation as a substitute for reconciliation are
unsafe. Consult the external ledger's own transaction/idempotency guarantees.

After the exchange ledger reports an actual effect, explicitly record its reference
with `record_credit_receipt(..., receipt_id=..., amount=Amount(...), authorize=True)`.
This is owner-attested evidence, not SDK cryptographic verification of the external
ledger. The amount must exactly match. Repeated identical receipts are idempotent;
changed receipts fail. An already-executed receipt is retained even when Core
reconciliation is held, with RECONCILIATION_REQUIRED status. Never discard a real
external effect merely because current chain evidence is unavailable.

Confirmation loss after crediting holds the affected operation and notifies the
consumer through durable eligibility events. Funds are not presumed recoverable.
No compensating transaction or ledger reversal is automatically issued. If an
independently authorized external reversal actually occurs, record its receipt
through `record_credit_reversal_receipt`; it preserves the original receipt and
records REVERSED. It does not perform the reversal. A later matching Core balance
does not automatically clear an operation's reconciliation hold.

`register_withdrawal` durably records immutable destination/network/amount/maximum
network fee and a separate customer charge, under explicit authorization. This API
records intent only: it neither reserves nor spends funds. SDK4.7 supplies
the qualified authorization, reservation and execution lifecycle. Do not execute a
pending accounting record through an alternative raw RPC path.

## MercaWeave for exchange accounting teams

MercaWeave lets eligible post-quantum inputs share grouped authorization overhead.
Exchange UTXO consolidation and withdrawal batches can reduce signature/public-key
overhead, actual network fees, block-space consumption and congestion pressure.
Accountants must distinguish those measured network savings from customer service
charges and preserve each recipient's approved payout. Grouping does not justify
rounding amounts, merging repeated recipients, concealing a fee difference or issuing
a second financial operation after uncertainty.

Retain each deposit's allocation and Core-qualified group information for later
group-aware UTXO management and economical batching. Arbitrary MercaWeave inputs are
not interchangeable group members, and paying a grouped destination does not compress
the sender's unrelated inputs. Standard PQ uses the same exact accounting and ledger
contract. Actual optimization and fee allocation are qualified in SDK4.10–SDK4.11.

Wallet backup, issued ranges, group state, SDK records and external ledger receipts
must be reconciled together after recovery. Never trust a seed, stale wallet copy or
missing local completion as proof of complete accounting or remote non-execution.
See [MercaWeave](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[wallet recovery](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md) and
[deposit operations](DEPOSITS.md). Core remains the cryptographic authority.

## Bounded complete reconciliation

`reconcile(maximum_rows=128)` advances durable settlement, source contributions and
Core transaction-identity work in bounded batches. A `RECONCILING` report means work
remains; call again in the operator's bounded monitoring schedule. It never grants
financial readiness. `RECONCILIATION_REQUIRED` preserves actual discrepancies and
operation holds. A report becomes READY only after complete native identity coverage,
indexed source/Core identity comparison, exact native balance comparison, drained
settlement work and revision/tip checks. Concurrent updates invalidate completion.

Diagnostic transaction samples are limited to128 IDs and include exact discrepancy
counts; complete retained records remain available through keyset pages. Lifetime
aggregate totals use exact decimal strings if they exceed signed64 range. These are
base units, not floating-point coin amounts. No unexplained opening balance or
compensating financial operation is invented. Core's internal history-prefix cost
remains a documented [compatibility restriction](STORAGE.md).
