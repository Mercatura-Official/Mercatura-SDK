# Wallet persistence and recovery operations

Use one WalletDatabase per independent wallet identity. The database retains
public ownership/issuance and encrypted private custody alongside financial state.
Create/open wallets as described in [encrypted custody](ENCRYPTED_CUSTODY.md).
A watch-only wallet needs no native library and never gains private authority from
having a database. The current deployment profile is Linux x86-64/Python3.10+ on a
private local filesystem with reliable SQLite FULL synchronization.

```python
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.storage_policy import WalletStoragePolicy
from mercatura.wallet.storage import WalletStateStore

policy = WalletStoragePolicy(page_size=128, mutation_batch=128,
                             minimum_free_bytes=64 * 1024 * 1024)
with WalletDatabase(absolute_wallet_path, storage_policy=policy) as database:
    status = database.storage_status()
    state = WalletStateStore(database)
    cursor = state.checkpoint('application-recovery')
    page = state.output_page(after=0)  # bounded public observations, not spendability
```

The default database-byte ceiling is None. Provision disk for retained history;
there is no lifetime record-count cap. Per-call pages default128/max4096 and mutation
batches default128. Cache, page, batch, free-space and optional byte-capacity budgets
are configurable. Use the same policy across connections. Monitor database/free
bytes and WARNING/CRITICAL status; the default construction/submission byte budget
of400000 is distinct from database capacity and Core resource limits.

Use keyset continuation (`after=page[-1].sequence`) instead of loading history into
memory. A current page is not a complete reconciliation report. Checkpoints have
explicit revision compare/update; a completed checkpoint flag does not establish
chain synchronization. WalletStateStore is storage infrastructure, not financial
approval or signature verification. Controller-only transitions are private methods
and must not be used as an alternative signing/broadcasting path.

Schema migration is explicit and transactional. Existing keys, addresses, operation
IDs, reservations, ciphertext and signed evidence remain owned by their original
wallet. Failed/interrupted changes retain recoverable evidence. A storage error must
not trigger deleting/recreating the wallet, changing amounts, releasing uncertain
reservations or retrying a financial mutation. Reads remain available when policy
blocks new writes; free space safely and reconcile before resuming. Never infer
remote nonexecution from an expired worker claim or missing local completion record.

Historical archival is not implemented. Retain ownership, duplicate-prevention,
submission and audit records; full recovery requires the later qualified backup and
rescan workflows. A seed alone cannot recover imports or all issuance metadata.
No synthetic database test is a live Core throughput or unlimited-capacity claim.
See the [storage design and evidence scope](../implementation/sdk6/SDK6_5_STORAGE_DESIGN.md).

## MercaWeave records for wallet storage integrators

Standard PQ stores independently authorized witness-v2 keys and outputs in SDK6.
MercaWeave's eligible grouped post-quantum authorization can share signature overhead
across inputs. Group-aware UTXO management, batching and consolidation can therefore
reduce serialized size, fees and block-space consumption, easing congestion for
wallets receiving many payments. Actual savings depend on eligible input groups;
a witness-v3 recipient alone does not compress the current spending authorization.

For a storage integrator, permanent ownership and recoverability are the key
constraints. Future MercaWeave support must preserve group identity, membership and
required recovery records together with normal issuance and financial evidence.
Do not manufacture membership from address type, discard group recovery material
for storage savings, or mix unsupported group inputs into Standard PQ signing.
SDK6 recognizes/pays supported destinations but independent MercaWeave issuance,
grouped spending and restoration remain SDK7. This schema is not a completed group
wallet implementation. Read the [MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md)
and [wallet recovery specification](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md).
Keep restricted builds and all documented production/security restrictions.
