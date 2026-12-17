# Exchange deposit monitoring

Allocate permanent customer addresses using the [allocation guide](ADDRESSES.md).
Create a private `SQLiteEventStore` with
`DepositMonitor.event_identity(registry, deposit_alias)`, then construct
`DepositMonitor(registry, deposit_alias, events)`. Call `poll()` or await
`poll_async()` on a bounded application schedule. Each call returns durable monitor
status. Continue bounded catch-up while RECONCILING; investigate
RECONCILIATION_REQUIRED. The caller owns and closes the event store and RPC client.

The required foundation is Core RPC polling through SDK3's durable event stream.
No hosted indexer or ZMQ service is required. Optional notification hints never
replace RPC reconciliation. The stream is bound to instance, node endpoint, wallet,
network genesis and pinned activation/compatibility identity. Share these exact
private databases between cooperating workers; do not mix independent streams.

The monitor decodes Core wallet transaction bytes, correlates their transaction
hashes and recognizes every output matching any retained customer allocation.
Its durable identity is `(genesis, txid, vout)`. Two outputs in one transaction are
two deposits; another payment to the same permanent address is another deposit.
Customer rotation never removes historical monitoring. Assigned pool addresses
trigger a bounded historical revisit so payments preceding assignment are recognized.

Recognition and its notification are one SQLite transaction. `deposit_events`
returns durable event IDs and exact integer amounts; repeated recognition does not
create another detection event. Delivery is at least once. A recipient must retain
event IDs and apply its own idempotent ledger contract. The accounting layer provides
explicit delivery
acknowledgements and accounting reconciliation; this monitor does not credit an
external ledger or claim distributed atomicity.

CONFIRMED records require positive Core confirmations plus active-chain header and
height checks. Confirmation loss, conflicts and available replacement identifiers
are retained. UNKNOWN is a lack of sufficient status evidence, never confirmed
absence. Unknown transaction status holds monitoring for reconciliation. Every
poll checks chain and wallet synchronization, accounting and recovery flags, restore
journal gates and tip consistency. No spending capability or ownership is inferred
from connectivity. An unresolved mutation holds readiness; detection never authorizes
a financial mutation. Core wallet/accounting evidence must independently be complete.

Historical recovery starts at height zero because allocation birth-height evidence
has not been qualified. Nonzero starts and pruned required history fail closed.
SDK3 advances at most 1000 retained chain heights per poll, retains up to 2048 recent
headers and tracks at most 4096 wallet transactions. The exchange processes at most
128 stream events and 128 historical revisit transactions per call (configurable
downward). Deep reorganizations, exceeded bounds and incomplete history require
operator reconciliation, not silent cursor advancement. Transaction decoding is
bounded to 10000 outputs here. There is no default lifetime deposit-record ceiling.
Configurable storage budgets
and pending notifications (default 4096) apply; backpressure rolls recognition back
atomically. The remaining live 4096-history restriction is tracked by
[SDK4-STORAGE-001](STORAGE.md) and must be resolved before final SDK4 qualification.
Provision independent wallet/store instances for explicitly separate operational domains.

Ordinary deposit settlement policy is 24 confirmations, about 60 minutes at the
150-second target interval assuming prompt inclusion. Detection and confirmation
are not external crediting or irreversible finality. SDK4.5 qualifies eligibility,
amount-dependent thresholds and minimum amounts. Coinbase deposits additionally
require the pinned distinction between 100-confirmation next-candidate consensus
eligibility and 101-confirmation normal wallet selection. SDK4 changes neither rule.

## MercaWeave for exchange deposit processors

MercaWeave groups eligible post-quantum input authorizations, allowing many inputs
to share expensive signature/public-key overhead. A busy exchange can accumulate
many small deposits; retaining their authenticated group association supports later
group-aware UTXO selection, consolidation and withdrawal batching. Eligible grouping
can reduce fees, serialized block space and congestion pressure. Paying a MercaWeave
address does not compress the sender's unrelated authorization inputs.

Use the explicit MercaWeave allocation policy for suitable high-volume accounts and
keep the allocation's Core-qualified group metadata with the deposit's allocation
identifier. The monitor recognizes Standard PQ and MercaWeave scripts equally and
never assumes that every MercaWeave input shares a group. It does not perform an
independent cryptographic ownership check or choose spending inputs. Core remains
the authority. Use the qualified [optimizer and measured comparisons](MERCAWEAVE.md),
[batching](BATCHING.md) and [consolidation](CONSOLIDATION.md) interfaces.

Preserve issued ranges, group state, allocation records and durable event cursors
in recovery procedures. Restore wallets with an explicit rescan and reconcile all
issued ranges before trusting complete accounting. A seed or old wallet backup can
omit issued group state; do not skip recovery checks to resume deposit crediting.
See the comprehensive [MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md)
and [wallet recovery specification](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md).
