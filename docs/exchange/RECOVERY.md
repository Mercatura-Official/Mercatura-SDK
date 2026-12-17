# Exchange reorganizations and interrupted operations

SDK4 keeps recognition, settlement eligibility, external ledger acknowledgements and
transaction submission as separate durable facts. A process exit, RPC timeout or
expired worker claim never proves remote non-execution. Confirmations can be lost;
the ordinary24-confirmation policy is not absolute finality. Coinbase consensus
next-candidate100 and normal wallet101 maturity remain distinct.

## Restart and review

Reopen the same private exchange database, SDK submission journal and SDK3 event
store with the original instance, node, wallet and network identities. Preserve their
backups together. Do not replace them with empty files to clear an operational hold.
Core synchronization and wallet recovery/accounting checks must pass before financial
operations. Unknown, pruned or incomplete history requires investigation.

`RecoveryService(withdrawal_service).review(maximum_records=100)` returns a bounded
page of financial identities and suggested operator actions. Pass `next_after` back
as `after` to continue. The query uses the indexed wallet/operation key and point
joins; it never reads raw signed transactions or all historical records into memory.
Use an explicit processing budget per monitoring iteration. Preserve the continuation
in the operator's durable workflow, finish each pass and restart from the beginning
for subsequent passes so concurrent earlier-key insertions and old status changes
are revisited. Each individual reconciliation persists its own outcome transactionally.

A review page is an inventory observation, not complete Core reconciliation, proof
of non-submission or financial authorization. Both readiness claims on the review
object are permanently false. The coordinated storage finding still governs the
remaining bounded live-history/settlement/full-accounting qualification before17.

For an interrupted pre-submission operation, keep the original worker capability and
all reservations. Resume only the next applicable step with that same capability and
original immutable terms after checking its durable state and journal. If the worker
capability was lost or execution is uncertain, stop and preserve the operation for
manual investigation. This interface does not transfer an unsubmitted operation into
a new fund/sign/send lifecycle. Cancellation requires the existing service's positive
non-submission checks; a missing completion row or expired claim is insufficient.

For a retained signed submission, explicitly call `recover_submission(operation_id,
authorize=True)` to rotate ownership into reconciliation only. It checks the service's
wallet, network, node and purpose constraints. The old worker capability becomes
invalid. Pass the returned capability to `reconcile`, which examines the original
transaction and submission journal. It cannot broadcast, reconstruct, replace or
cancel that transaction. Treasury replenishment delegates to its dedicated original
submission recovery path. Keep the returned capability securely; never log it.

## Reorganizations and external accounting

SDK3 durable events detect disconnected blocks and confirmation losses. Exchange
deposit observations and policy evaluation revoke eligibility below their configured
threshold, with durable eligibility/reconciliation notifications. Consumer event IDs
and deposit identities remain unchanged across replay. External consumers must
deduplicate before effects and acknowledge only delivered events for their own
subscription. Delivery is at least once; distributed atomicity is not promised.

Previously credited customer funds may already have been traded or withdrawn. A
reversal notification requests external ledger reconciliation; the SDK does not
automatically recover funds, deduct balances or send compensating transactions.
Do not erase original credit or acknowledgement evidence to make a reversal appear
new. Independent consumers retain independent replay/acknowledgement state.

Reconcile retained withdrawal identities after confirmation losses. A reorganized
withdrawal enters a hold, including one previously marked confirmed. Reappearance
may restore its original submitted/confirmed state after Core proof. It never creates
another withdrawal. Keep affected operations suspended until discrepancies resolve.
Deep reorganizations beyond retained SDK3 chain history fail closed and retain the
old checkpoint for controlled historical reconciliation. Never reset that checkpoint
or silently skip history to return readiness to green.

## MercaWeave recovery for exchange operators

MercaWeave compresses eligible grouped post-quantum spending authorization. Grouped
deposit UTXOs can reduce signature overhead, transaction bytes, actual fees and
block-space/congestion pressure when later batched or consolidated. A reorganization
does not make unrelated inputs group-compatible or justify recreating a cheaper
replacement transaction. Recover the exact original signed artifact first.

During wallet recovery, preserve native group authentication/catch-up state, issued
address ranges, permanent customer-address mappings and verified backups. A restored
seed or a wallet connection alone is insufficient. Core may finish native group
catch-up asynchronously after `rescanblockchain`; the SDK performs a finite read-only
readiness wait without retrying the mutation. Timeout retains the recovery hold and
requires operator investigation. Never bypass this hold for faster compression.

After recovery readiness is established, use qualified Core group metadata for future
batch/consolidation planning. Compare measured authorization witnesses, total bytes,
verification cost and fees separately. Paying a MercaWeave destination does not
compress the current spending inputs. See the [exchange MercaWeave guide](MERCAWEAVE.md),
[comprehensive specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[wallet recovery specification](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md),
[treasury procedures](TREASURY.md) and [storage restrictions](STORAGE.md).
