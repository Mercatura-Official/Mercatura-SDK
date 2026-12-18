# Blockchain providers without private custody

CoreBlockchainProvider uses the qualified SDK3 RPC client with an explicit full
NetworkParameters profile. It retrieves public chain data; it has no seed, secret-key,
signing, wallet-unlocking or broadcast interface. RPC-only operation needs no native
library. Core1.0.4 is the qualified baseline. This is a trusted-node integration,
not an independent consensus/SPV implementation or a new hosted indexing service.

```python
from mercatura.wallet.provider import CoreBlockchainProvider, BlockCursor
from mercatura.wallet.storage import WalletStateStore

# rpc is a verified root RPCClient; database has an immutable wallet/network identity.
provider = CoreBlockchainProvider(rpc, database.identity.network)
status = provider.status()
state = WalletStateStore(database)
saved = state.checkpoint('header-poll')
cursor = None if saved is None else BlockCursor(
    database.identity.network, saved['cursor']['height'], saved['cursor']['block_hash'])
page = provider.header_page(cursor, limit=16)
state.save_checkpoint('header-poll',
    {'height': page.cursor.height, 'block_hash': page.cursor.block_hash},
    expected_revision=None if saved is None else saved['revision'],
    complete=page.complete_at_observed_tip)
```

This example checkpoints headers only. It does not discover wallet outputs, prove
complete accounting, restore a wallet, settle funds or establish spendability.
`status.financially_ready` always returnsFalse. Snapshot completion refers to the
observed tip; a new block or reorganization requires further verification. A cursor
from another network or an inactive branch is rejected instead of silently advanced.
Full wallet discovery/recovery is governed by its separate controller acceptance.

The default header page is16/max128, configurable within the explicit policy.
RPC responses default to a64MiB byte budget; operator-authorized larger budgets
must remain coherent with RPCClient configuration and available infrastructure.
Each BlockData retains one bounded Core block response and decodes individual
transactions lazily. Do not retain an entire historical sequence of blocks in memory.
Header metadata is bounded separately. Core's redundant `coinbase_tx` block field is
not header data; the complete coinbase remains available as transaction0.

`provider.transaction(txid, block_hash=...)` checks the returned transaction's wire
container and identity. It does not independently verify consensus, signatures or
active-chain inclusion. `previous_output(OutPoint(...))` exposes historical amount
and script evidence. It is not proof of current unspent status. A nonexistent index
within a known verified transaction is ABSENT; a transaction unavailable because of
indexing/pruning/not-found RPC results is UNKNOWN. `unspent(outpoint)` preserves
UNKNOWN for a null gettxout result; it never labels that alone as proven spending.

The provider verifies genesis/network, configured signet challenge and Core version;
its status also checks the observed height/hash anchor. Pruning limits are explicit.
`can_scan_from(height)` requires synchronization and available history. Missing or
pruned data must suspend affected accounting rather than become a zero balance or
complete scan. Headers alone cannot replace transaction history. Genesis coinbase
handling is distinct from ordinary output discovery.

Use your own authenticated node where practical. A remote provider sees requested
transaction IDs/outpoints and query timing and can mislead or omit information.
RPC identity checks do not certify host honesty or eliminate privacy/trust assumptions.
No private material should ever be supplied as a query argument or diagnostic. Core
wallet-history RPC scalability remains a deferred Core/SDK compatibility finding:
bounded SDK calls/response memory do not bound every internal Core operation or
establish unrestricted production scalability. No Core modifications are made.

## MercaWeave information for data-provider integrators

The provider supplies public transactions for both Standard PQ and MercaWeave
networks; private custody remains elsewhere. MercaWeave groups eligible post-quantum
spending authorization, allowing shared signature overhead and potentially smaller
transactions, lower fees, less block-space use and reduced congestion. Data clients
must preserve each output and witness/transaction identity while reporting these
benefits; paying a MercaWeave destination alone does not imply authorization savings.

Group-aware UTXO selection, batching and consolidation require qualified membership
and recovery metadata. A public explorer/provider view is not a substitute for a
custodian's backed-up group records. Do not invent membership, economic predictions,
ownership or signing readiness from an address version. SDK6 can recognize supported
MercaWeave destinations and observe public data; independent group wallet issuance,
spending and restoration belong to SDK7. Keep exact output accounting, original
submission evidence and reorganization checkpoints even when transactions are
compressed. See the [MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md)
and [recovery requirements](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md).

Keep inherited restricted-build, maturity100/101, ordered-output and release/security
restrictions. No mandatory Mercatura service, public release or independent security
certification is introduced by this provider milestone.
