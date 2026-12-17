# Exchange integration troubleshooting

Preserve the exact operation ID, durable stores and sanitized error code before
investigation. Never print credentials, private backups, customer identities,
worker tokens or signed artifacts as diagnostics. Read [structured errors](API.md)
and use [operational snapshots](SECURITY_OPERATIONS.md) for bounded observations.

| Symptom | Required response |
| --- | --- |
| RPC reachable but financially unready | Verify explicit network/genesis, wallet anchor, Core version, synchronization, native accounting/recovery and backup evidence. Connectivity is insufficient. |
| Reused operation rejected | Compare immutable approved amount/destination/network/fees. Do not replace its ID to bypass duplicate prevention. |
| Address allocation uncertain | Reconcile the original operation-specific Core label and backup evidence. Never distribute/reassign an uncertain address or generate another automatically. |
| Deposit detected but not eligible | Check24-confirmation default, active-chain membership, amount tiers/minimum and coinbase101 wallet eligibility. Detection is not credit permission. |
| Customer receipt exists after eligibility loss | Preserve it, deliver reconciliation notification and investigate the external ledger. Do not presume funds recoverable or issue compensating transactions. |
| Withdrawal send timed out | Keep original bytes, txid/wtxid, mappings and reservations. Reconcile the original submission; missing local completion is not proof of non-execution. |
| Worker capability lost | Submitted operations support explicit reconciliation-only recovery; pre-submission uncertainty requires manual investigation. No timeout-based ownership reuse. |
| Repeated destination rejected by legacy RPC | Use qualified ordered raw/Core PSBT construction; never merge outputs. See [ordered construction](ORDERED_TRANSACTIONS.md). |
| PSBT processing reports incomplete | Core processing with `finalize=False` may report false. Final extraction must be complete, then verify outputs/fees and Core acceptance. Never broadcast a partial result. |
| Wallet restore rescan ambiguous | Core may still be doing scheduled native group catch-up. The SDK's bounded read-only wait never repeats rescan. Timeout keeps holds; investigate original evidence. |
| History or UTXO resource guard reached | Distinguish operation budgets from retained storage capacity. Follow [storage finding status](STORAGE.md); never delete financial history to fit a bound or declare partial reconciliation complete. |
| Disk FULL, contention or I/O error | Treat the transaction as failed/uncertain according to its durable boundary. Restore capacity, retain holds and reconcile external execution before action. |
| Execution suspended | Inspect current durable control generation, reason and independent reconciliation holds. Resume explicitly with expected generation after investigation; an old resume cannot clear a newer suspension. |
| Network/challenge mismatch | Stop before financial execution and correct endpoint/profile identity. Never weaken signet or genesis verification. |

Pruned required history, deep forks beyond retained chain evidence, unknown
transaction status and inconsistent financial records remain held. A green metric
or empty pending-event page alone does not certify complete historical accounting.
Public distribution, production release and additional database backends are not
implicitly approved by successful local tests. See [listing limits](LISTING.md).

## MercaWeave for exchange incident responders

MercaWeave reduces compatible grouped-input PQ authorization overhead and can lower
fees, total bytes and congestion pressure during batching/consolidation. During an
incident, compression does not justify bypassing authentication, issued-range backup,
catch-up or submission holds. Restore original financial identity before optimizing
future transactions.

If grouping is unavailable or uneconomical, retain Standard PQ support. Do not group
arbitrary v3 addresses, infer eligibility from one wallet label or assume a payment
to v3 compresses the sender's existing inputs. Inspect Core-qualified group metadata
only after recovery readiness, retain group-aware UTXO accounting and compare final
measured costs. Preserve native group backups and permanent SDK ownership records.
See [MercaWeave economics](MERCAWEAVE.md), [recovery](BACKUP_RECOVERY.md) and the
[complete specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
