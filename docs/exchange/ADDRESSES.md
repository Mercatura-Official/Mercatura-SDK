# Exchange deposit address allocation

Use `AddressAllocator(WalletRegistry(exchange, journal))` after explicitly creating,
selecting and registering a deposit-role wallet as described in [wallet operations](WALLETS.md).
Pass an opaque customer identifier, explicit `AddressPolicy.STANDARD_PQ` or
`AddressPolicy.MERCAWEAVE`, a durable operation identifier, a new absolute local
backup path and `authorize=True` to `allocate`. Keep customer names and account
credentials outside SDK records. The Core label contains a digest of the operation
namespace, never a customer identifier. Protect both databases and backup directories.

The SDK persists the intended customer association before issuing an address, then
persists Core's owned script and qualified group information, performs a new Core
wallet backup and verifies that private local file before returning the address.
This release path qualifies a shared local filesystem with Core; remote backup
attestation is unavailable here and must fail closed. A file hash verifies artifact
identity, not restoration. Rehearse isolated restoration and reconcile issued ranges
under the wallet recovery procedure before production use.

Reusing an operation with different immutable allocation details fails. Another
operation for the same customer returns the permanent address, unless `rotate=True`
was explicitly selected. Rotation retains all old associations; keep monitoring old
addresses indefinitely. An uncertain allocation blocks new allocations for that
customer. No address is reassigned to a different customer.

After a timeout, lost reply or local persistence failure, call `reconcile` explicitly
with the original operation and backup path. It checks the unique operation-specific
Core label and wallet ownership, durably records the address, then completes recovery
evidence. It never generates another address. A missing label returns `None`, meaning
UNKNOWN; it does not release the reservation or authorize recreation. Multiple label
matches, ambiguous backup execution, mismatched identity and incomplete recovery hold
the allocation for operator investigation. Preserve the database, journal and Core
wallet together; database restoration alone cannot establish remote non-execution.

`preallocate` permits a bounded, explicitly authorized pool of up to 100 addresses per
request, with a separate backup per issuance. It returns allocation identifiers,
not distributable addresses. `allocate(..., use_preallocated=True)` atomically assigns
one eligible pool address once to a customer. An exhausted pool fails rather than
silently generating addresses. Retrying a completed preallocation reuses its receipts;
an interrupted child requires explicit reconciliation. Coordinate ownership across
processes using the same durable store. Independent databases are independent safety
domains and must never distribute addresses from the same wallet without coordination.

## MercaWeave for exchange address issuers

MercaWeave groups eligible post-quantum spending authorizations so many inputs can
share authorization overhead. Exchanges receiving many deposits can reduce signature
overhead, transaction fees and block-space consumption when later consolidating or
batching eligible inputs, reducing congestion pressure. Merely distributing a
MercaWeave destination does not compress the funding transaction's existing inputs.
Choose `AddressPolicy.MERCAWEAVE` for suitable high-volume workflows and retain the
Core-qualified account, purpose, group index and address index returned in `group_info`.
Arbitrary MercaWeave addresses do not necessarily share an authorization group.

Allocation verifies Core's active, authenticated group state and exact public
metadata before distribution. Backups must preserve generated group state and issued
address ranges; never bypass this gate to improve compression or issuance throughput.
Keep public grouping metadata private where possible because it can reveal operational
relationships. Group-aware UTXO selection, [economic comparisons](MERCAWEAVE.md),
[consolidation](CONSOLIDATION.md) and [withdrawal batching](BATCHING.md) have separate
qualified interfaces; allocation alone does not execute them.
Standard PQ remains supported when grouping is unavailable or uneconomical.
See the comprehensive [MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md) and
[SDK3 operational guide](../python/INTEGRATION_GUIDE.md) for compatibility and recovery.

Address allocation does not detect payments, settle deposits or credit an external
ledger. Ordinary exchange settlement uses 24 confirmations under SDK4 policy, with
separate coinbase maturity requirements and no guarantee of irreversible finality.
