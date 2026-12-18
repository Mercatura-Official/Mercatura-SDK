# Python RPC integration guide — SDK3 development baseline

Use Python 3.10+ with the `mercatura-sdk` distribution and `mercatura` import name.
The qualified execution environment is Linux WSL2 x86-64, CPython 3.10.12, pinned
Core 1.0.4. Installation is RPC-only with zero third-party Python runtime dependencies.
No native SDK library, independent signing, exchange ledger or merchant settlement
engine is implemented here. This development baseline requires final owner acceptance
and is not a stable or production-qualified release.

Select a network explicitly, supply a credential provider and use context managers:

```python
from mercatura.network import network_parameters
from mercatura.rpc import Endpoint, CookieCredentials, RPCClient, TypedRPC

endpoint = Endpoint(network_parameters("regtest"), port=29776)
with RPCClient(endpoint, CookieCredentials("/explicit/regtest/.cookie")) as rpc:
    chain = TypedRPC(rpc).chain_info()
    print(chain.blocks)
```

Cookie files and durable journals require qualified private POSIX permissions.
Use verified HTTPS with a configured CA for remote RPC, or an explicitly configured
private tunnel. The SDK verifies genesis, network, pinned Core version and applicable
signet challenge on each connection. It never learns expected identity from the node.
Imports and constructors do not create wallets, unlock keys or connect to Core.

## MercaWeave for every integrator

MercaWeave is native witness-v3 grouped authorization alongside Standard PQ witness-v2.
Inputs eligible under the same authenticated group key can share one ML-DSA anchor
authorization, with members referencing it. This reduces repeated public-key/signature
overhead, transaction fees and block-space consumption, improving scaling and reducing
congestion pressure. Savings depend on actual eligible inputs and Core's effective
fee size; grouping is not automatically available across unrelated keys or wallets.

| Integrator role | Practical Python use and role-specific MercaWeave implications |
|---|---|
| Exchanges | Use exact amounts, explicit transaction stages, durable signed-byte evidence and group-aware UTXO selection when planning withdrawals. Eligible same-key batches reduce authorization bytes and fees. Preserve withdrawal/output identity; repeated destinations are explicitly unsupported by the SDK3 constructor. Exchange accounting/batching policy remains SDK4. Never merge withdrawals or recreate an ambiguous payment. |
| Merchants | Core-backed v3 receiving and change addresses can accumulate eligible inputs for later economical spending. Receipts and refunds still require authoritative accounting, activation and reversible confirmation checks; buyer inputs are not grouped simply because they pay one merchant. Merchant invoices, refunds and settlement business logic remain later work. |
| Payment processors | Keep each customer's wallet, operation journal and event source isolated. Group-aware selection can lower authorization overhead and congestion for eligible processor-owned inputs; grouping across independently keyed customers is not implied. Preserve exact recipient values and fee limits without cross-customer accounting assumptions. |
| Wallet developers | Explicitly opt into `WalletClient.receive(mercaweave=True, ...)` only with ready Core evidence. Retain authenticated group/UTXO context for efficient spending and PSBTs. Core allocation rotates group keys after 64 issued addresses, distinct from consensus grouping limits. Independent derivation/signing belongs to later native work. |
| Custodians | Eligible same-key consolidation/batches can save fees and block space, but full wallet backups and issued-range records are essential. Back up after grouped issuance and before sharing addresses. Seed possession does not prove historical accounting recovery. After restore, unlock explicitly and complete a full rescan under the durable journal gate. |
| Mining pools | On an activated network, use explicit mining-purpose v3 issuance and group-aware UTXO/payout planning to reduce repeated authorizations in eligible pool-owned batches. Maturity is separate: consensus candidate eligibility is 100 confirmations; normal pinned wallet selection is 101. Payout business logic and any Core alignment change are outside SDK3. |
| Explorers | Decode group anchors/members and display transaction IDs, witness IDs, conventional weight and Core full-byte/effective fee sizes distinctly. Grouping reduces authorization bytes, not the number of paid outputs. Script/witness recognition is not ownership or cryptographic validity. Reconcile forks and avoid claims of irreversible finality. |
| General applications | Use typed RPC, exact `Amount` values and Core-backed policy validation. Grouped eligible input spending can lower fees and resource use; no savings justify bypassing authorization, recovery or fee gates. Events are observations and never automatically authorize financial effects. |
| Language integrators | Python exposes the qualified RPC-backed workflow. All future TypeScript/Go and native integration guides must explain the same grouping economics, eligibility, UTXO management, backups and compatibility for their role. They must not advertise unimplemented APIs or reuse JavaScript floating point for amounts. |

Comprehensive references: [MercaWeave](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[backup/recovery](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md),
[monetary/fee accounting](../../specifications/SDK_MONETARY_SPECIFICATION.md) and
[construction limitations](../implementation/SDK3_TRANSACTION_LIMITATIONS.md).
This guide implements the maintained [all-role documentation acceptance requirement](../implementation/SDK3_MAINTAINED_REQUIREMENTS.md).

## Controlled transactions and wallets

Use a dedicated owner-only journal directory and share the same `SubmissionJournal`
across wallet recovery and transaction operations. Operation IDs must remain unique
and durable across application workers and restarts. Construction takes tuples of
`TransactionInput`/`TransactionOutput`; monetary inputs are integer base-unit `Amount`
objects (100 base units per MCA), never floats. Supply explicit change addresses,
rational fee rates and `FeeLimits`. Funding, signing and broadcasting are separate
calls requiring `authorize=True`; no convenience API silently performs later stages.

Core performs signing and validation. Standard PQ and grouped MercaWeave raw/PSBT
workflows are qualified on isolated regtest. PSBT processing retains partial state;
only finalization establishes extractable completion. Native PQ signing uses Core's
DEFAULT signing mode. Policy acceptance is not broadcast acceptance or confirmation.
Missing prevouts fail closed. Unsigned-size fee checks can conservatively reject a
rate that would fit the final signed size; the SDK never raises a limit automatically.

Signed bytes, txid/wtxid, outputs, scope and operation state are durably retained before
broadcast. A lost reply leaves an ambiguous operation and blocks new mutation claims.
Reconcile the original identity; UNKNOWN absence does not permit payment recreation.
Creating another journal is not recovery. Application idempotency and external account
ledgers remain the integrator's responsibility. Funding/signing ambiguities require
operator investigation. Filesystem durability depends on working fsync/SQLite FULL;
actual hardware power-loss and untrusted database recovery are not qualified.

Wallet lifecycle operations require explicit scope and authorization. Distinguish
confirmed, trusted, untrusted-pending, immature and unavailable balances. Core trusted
balance can include unconfirmed change; unavailable is not zero. Full backup/restore
is the qualified recovery interface. Paths refer to the Core host. Do not export
secrets in diagnostics; Python cannot guarantee managed passphrase-copy erasure.

## Events and operational limits

Use a network/source-bound `SQLiteEventStore`, subscribe, poll, process and acknowledge
each event in order. IDs and sequences survive replay. Consumers must be idempotent;
external side effects cannot share the local SQLite transaction. A checkpoint's
reconciliation readiness is separate from financial readiness. Supply the shared
wallet journal for conservative wallet accounting evidence; always recheck live Core
and wallet readiness before financial decisions.

Default retained ancestry is 2048 blocks, pending backlog 4096, retrieval 100 (maximum
1000), payload 256 KiB and polling interval five seconds. Tracked wallet IDs are bounded
at 4096 in the generic SDK3 poller. The [SDK4 exchange monitor](../exchange/DEPOSITS.md)
uses normalized, paginated wallet history rather than that lifetime wallet-ID map;
[Core RPC cost and deployment restrictions](../exchange/STORAGE.md) remain.
Deep forks, unavailable history and capacity limits require explicit recovery;
no records are silently dropped. Block disconnections descend, connections ascend,
and threshold eligibility can be lost. The generic SDK3 event threshold is six,
separate from maturity. The approved SDK4 exchange policy supersedes the old exchange
default with **24 confirmations** (about 60 minutes at target timing after prompt
inclusion), with zero-confirmation settlement disabled. Exchange integrations must
use that explicit policy, not inherit generic event defaults. Higher-value thresholds
are configurable and nondecreasing. See the [current policy supersession](../implementation/sdk4/SDK4_CURRENT_EXCHANGE_REQUIREMENTS.md).
Explicit acknowledged-only pruning retains at least 30 days.
Actual ZMQ transport is unavailable/unimplemented; polling is mandatory and qualified.

Transport cancellation/deadlines are cooperative, with bounded inactivity and operation
budgets; hard resolver/header wall-clock interruption is not promised. Other Python
versions, macOS/Windows execution, scheduled maximum block sizes and release provenance
remain unqualified. Non-POSIX cookie/journal permissions fail closed pending ACL work.

## Working non-production examples

[Read-only regtest inspection](../../examples/python_regtest_read.py) and
[single-batch durable regtest events](../../examples/python_regtest_events.py) accept
explicit `--rpc-port` and `--cookie` paths. The event example additionally requires
`--journal` in an existing owner-only local directory. Both examples are qualified
against disposable regtest; neither changes Core state. The complete controlled
transaction/wallet workflows are executable in the dedicated isolated qualification
scripts linked from the [qualification report](../implementation/SDK3_INTEGRATED_QUALIFICATION.md).
