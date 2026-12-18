# Independent Standard PQ discovery and balances (SDK6)

Use the qualified Core1.0.4 provider for public data; private custody stays in the
independent encrypted wallet. The configured node is trusted for chain/UTXO data.
This is not a consensus client or a proof of server honesty. Preserve the complete
network profile, genesis and wallet identity when opening storage and providers.

```python
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer, SyncPolicy

# wallet: opened EncryptedWallet; rpc: explicitly configured root RPCClient.
provider = CoreBlockchainProvider(rpc, wallet.identity.network)
monitor = WalletSynchronizer(wallet.database, provider,
                             policy=SyncPolicy(events_per_step=128))
progress = monitor.step()  # bounded work; schedule subsequent calls explicitly
balance = monitor.balances()
if balance.complete_at_anchor:
    available_base_units = balance.available
```

Amounts are integers: one MCA is100 base units. Confirmed, unconfirmed, immature,
unknown, conflicted and reserved are separate observations. Reserved overlaps other
categories; do not sum all fields as a wallet total. Available excludes reserved
confirmed funds and remains `None` during incomplete processing, unresolved financial
operations or changed chain anchors. A snapshot is evidence at its captured chain
and mempool observation, not a promise that another holder cannot spend an input.
Coin selection/signing must revalidate intended inputs and authorization separately.
Balance completion grants no signing or broadcast authorization.

Default coinbase selection requires101 confirmations. Pinned Core consensus permits
candidate-block spending at100 confirmations. Ordinary exchange settlement24 is a
separate policy and must not replace coinbase maturity. Neither threshold guarantees
irreversible finality. The deferred Core wallet-policy review remains unchanged.

Each `step()` commits chain-event and recovery cursors atomically with their output
observations. Defaults:128 input/output/work events per step; maximum16384; active
mempool snapshot10000 transactions configurable up to100000, separately bounded
by RPC response bytes. These are operation budgets, never lifetime record ceilings.
The provider orders parents before children; changed snapshots are recaptured.
Only obsolete completed public scan-work rows are pruned. Ownership, outputs,
financial operations, signed evidence and audit records remain retained.

On restart, reopen the same database and reconstruct the monitor. Cursor checksums
bind wallet identity, name, revision and exact encoded bytes to detect accidental
corruption. They are not authentication against a host capable of rewriting the
database. Corruption, pruning, unknown UTXOs or inconsistent evidence holds readiness;
never edit checkpoints or infer remote non-execution from missing local completion.
Offline signers do not need a provider; do not describe their offline state as live
chain synchronization.

Reorganizations find a retained ancestor, roll back affected observations, preserve
reservations, reclassify maturity and replay the active branch in bounded batches.
Detached coinbase outputs retain conflict evidence. Other detached or vanished
unconfirmed outputs remain unknown until supported evidence resolves them. Relevant
signed operations enter reconciliation; recovery never recreates a payment. Null
`gettxout` is unknown, not proof that an output was spent. Address issuance during
processing captures another bounded historical cycle, preventing skipped addresses.
Fresh, newly derived addresses use a retained active-chain creation horizon.
Pre-existing, imported or watch-only records conservatively rescan from height1.
A reorganization resets affected dirty horizons; issuance during processing cannot
skip the next captured address set. Full historical discovery therefore requires
available historical blocks; pruned history fails closed. This is a finite
local qualification, not unrestricted production throughput certification.

Database versions5–8 migrate transactionally and retain financial identities. Older
output totals and address scan records are backfilled with durable bounded cursors.
No general archival service exists: retain and back up the database, monitor disk
capacity, and preserve recovery material. A disk-full or contention failure does not
authorize retries of financial mutations or releasing unresolved reservations.

## MercaWeave for independent wallet monitoring

Standard PQ uses individual post-quantum ownership authorizations. MercaWeave groups
eligible authorizations, potentially reducing signatures, serialized transaction
bytes, fees and block-space congestion. Monitoring a payment to a MercaWeave address
does not compress the spending inputs of that payment. Group eligibility, input
management, batching and backup evidence determine actual benefits; arbitrary keys
cannot be grouped. SDK6 can recognize MercaWeave destinations and construct supported
payments to them, but independent MercaWeave issuance, ownership discovery and grouped
spending are SDK7 work. This monitor discovers independent Standard PQ witness-v2
ownership only; retain Core-backed SDK3/4 MercaWeave workflows for that custody model.
Do not distribute group addresses without required recovery evidence. See the
[comprehensive MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md)
and [encrypted custody guide](ENCRYPTED_CUSTODY.md) for key and recovery boundaries.
