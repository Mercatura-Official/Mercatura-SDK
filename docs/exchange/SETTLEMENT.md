# Exchange confirmation and settlement eligibility

Create `SettlementEngine(deposit_monitor)` over the [durable deposit monitor](DEPOSITS.md).
Its `poll()` refreshes Core-backed monitoring, then records eligibility and unique
notifications in SQLite. It never credits a customer ledger. External crediting
requires an idempotent ledger interface and fresh eligibility checks under SDK4.6.
Detection, eligibility and customer crediting are distinct boundaries. A previous
eligible observation does not guarantee future eligibility or irreversible finality.

Ordinary deposits require **24 confirmations by default**, explicitly superseding
the historical six-confirmation exchange recommendation. At a 150-second target
block interval this is approximately 60 minutes assuming prompt inclusion. Actual
inclusion and block times vary. Zero-confirmation settlement is disabled; zero
thresholds are rejected. At 23 confirmations a deposit is pending; at 24 and 25 it
is eligible only while active-chain and accounting evidence remain reliable.

Pass an explicit `ConfirmationPolicy` for a different approved exchange configuration.
For example, `ConfirmationPolicy(tiers=(ConfirmationTier(Amount(100000),48),))`
requires 48 confirmations from 100000 base units upward. One MCA is 100 base units.
Amounts and thresholds are exact integers. Tier amount boundaries must strictly
increase and confirmation requirements must never decrease from the ordinary
threshold. Policy is durably bound per monitored wallet; reopening with changed
policy fails rather than silently reinterpreting settled deposits. Select configuration
before binding. In-place policy replacement is not exposed by this interface.

`minimum_deposit=Amount(...)` excludes smaller individual deposits from eligibility
while preserving their full amounts and output identities. It does not discard,
round, silently combine payments or adjust balances. BELOW_MINIMUM records remain
available for exact accounting and an explicitly designed application policy.

Coinbase evaluation retains two facts: at 100 confirmations the pinned Core permits
spending in the next candidate block by consensus; normal wallet selection becomes
eligible at 101 confirmations. The exchange conservatively requires at least 101
confirmations for coinbase settlement, plus any higher amount-tier threshold. The
ordinary threshold never substitutes for maturity. Core wallet-policy alignment is
a separate deferred maintenance review; a later change requires a joint Core/SDK
compatibility audit. SDK4 changes neither existing Core behavior nor its baseline.

Confirmation loss below policy revokes eligibility and writes a durable
DEPOSIT_ELIGIBILITY_REVOKED notification. Unknown status, incomplete accounting,
pruning, pending recovery, journal ambiguity or a changing tip suspends settlement.
Effective queries fail closed when the monitor gate is held, including outbox
backpressure. Historical eligibility events remain historical evidence; consumers
must check current state before credit requests. Previously credited funds cannot
be assumed recoverable. Notify the external ledger and operator; never automatically
issue a compensating financial transaction.

## Bounded settlement work (SDK4.17 correction in qualification)

`advance(maximum_rows=128)` processes a bounded durable batch without materializing
all historical deposits or settlement rows. Schema16 stores a verified bootstrap
cursor and a FIFO dirty-output queue. Updates behind the cursor remain queued;
repeated updates preserve queue priority. Each batch atomically writes eligibility,
notifications, pending counts and continuation. A corrupt cursor/count, changed tip
or failed batch holds eligibility and never reports incomplete work as complete.

`complete` describes settlement work for currently recognized source records, not
complete Core history or financial authorization. The coordinated storage finding
remains OPEN: scalable live history and full Core-backed accounting still require
qualification. Legacy `poll()` returns a materialized convenience result subject to
`StoragePolicy.maximum_materialized`; use `advance()` and indexed point/page queries
for larger histories. Legacy bulk writes use the configured maximum page budget.

Suspension commits a wallet-wide gate without rewriting historical rows. All effective
eligibility queries and new credit requests honor this gate and incomplete settlement
work. A durable `WALLET_SETTLEMENT_SUSPENDED` notification has scope
`ALL_WALLET_DEPOSITS`; its deposit anchor is routing metadata, not a claim that only
one customer is affected. Consumers must reconcile all affected wallet deposits and
must not automatically recover customer funds. If outbox backpressure prevents the
notice, the hold and pending-notice flag remain durable; a later non-financial flush
publishes it once. Per-deposit eligibility changes retain their normal durable IDs.

## MercaWeave for exchange settlement operators

MercaWeave shares eligible post-quantum input authorization overhead across a group,
reducing repeated signatures/public keys. High-volume exchanges can benefit from
group-aware deposit UTXO management and later batch withdrawals or consolidation:
smaller authorizations can lower actual fees, consume less block space and reduce
congestion pressure. Obtain group membership from qualified Core information;
arbitrary MercaWeave deposits do not necessarily belong to the same group.

Standard PQ and MercaWeave deposits use the same confirmation, amount, active-chain
and accounting rules. A grouped address does not make settlement more final, justify
zero-confirmation credit or compress the sender's unrelated spending inputs. Use the
allocation policy and retained group metadata to prepare eligible later spending,
then compare actual fees and resources before choosing a grouped batch. Settlement
does not select UTXOs or sweep deposits.

Back up group state and issued ranges before distributing addresses. Restore complete
wallet accounting and reconcile issued ranges before settlement resumes. Never bypass
authentication, catch-up, backup or recovery gates for fee savings. See
[MercaWeave](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[wallet recovery](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md) and
[wallet operations](WALLETS.md) for comprehensive compatibility and safety.
