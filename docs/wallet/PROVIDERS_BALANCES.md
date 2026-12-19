# Public providers, receipt monitoring and balances

SDK1.0.0-dev / pinned Core1.0.4. CoreBlockchainProvider is the first qualified replaceable BlockchainProvider implementation. It accepts a network-bound root RPCClient, verifies network/genesis/signet challenge where applicable, exact Core version and synchronization/pruning state, and exposes public data only. A wallet-scoped RPC endpoint cannot substitute for the root data provider. Seeds, private keys and native handles never go to the provider.

Default regtest has MercaWeave activation unset/disabled. Core therefore rejects MercaWeave outputs with `mercaweave-inactive` on that profile. Qualification separately used the existing supported `-mercaweaveheight=0` option in an owned cloned regtest node and `dataclasses.replace(network_parameters("regtest"), mercaweave_height=0)` for its explicit endpoint profile. This is isolated test configuration, not a Core source/production consensus change. Choose the matching approved wallet/provider profile before creation; never mutate an existing wallet identity or silently activate a feature. A recognized destination format does not override node activation/policy.

For safe local development, use a dedicated temporary regtest datadir, unique loopback RPC port, cookie credentials, public networking disabled and synthetic funds. The qualified fixture uses `-regtest -server -listen=0 -connect=0 -dnsseed=0 -rpcbind=127.0.0.1 -rpcallowip=127.0.0.1 -txindex=1`. Do not point destructive tests at an existing node/datadir. See [Core setup](../exchange/CORE_SETUP.md) for the separately qualified Core installation/configuration and operational requirements. Regtest inclusion/mining is explicit test work; these wallet APIs do not automatically mine.

```python
from mercatura.rpc import RPCClient, Endpoint, CookieCredentials
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.wallet.sync import WalletSynchronizer

# cookie_path and rpc_port belong to your explicitly isolated regtest node.
with RPCClient(Endpoint(network, port=rpc_port), CookieCredentials(cookie_path),
               maximum_retries=0) as rpc:
    provider = CoreBlockchainProvider(rpc, network)
    monitor = WalletSynchronizer(database, provider)
    progress = monitor.step()  # bounded work, not a full-history allocation
    snapshot = monitor.balances()
```

The application repeatedly schedules bounded `step()` calls and persists the same database across restarts. SyncPolicy defaults to128 events per step, bounded10000-transaction mempool capture and enabled mempool processing. Complete captured work is not a guarantee that future blocks or mempool changes cannot occur. For asynchronous applications, schedule synchronous steps in a bounded worker/executor and stop cleanly; no mandatory external server or service is required.

WalletSynchronizer discovers local owned scripts across full available blocks, keeps checkpointed public history, receives repeated payments/multiple outputs, records spends/conflicts and processes reorganizations. Current receiving/change indexes have durable discovery horizons; historical/imported/watch recovery requires complete applicable history. Pruned/unavailable blocks, incomplete synchronization and unknown transaction status remain explicit holds. A null Core lookup does not establish confirmed non-execution. Core data is trusted configured input, not independent consensus verification; queried transactions/outpoints can reveal wallet relationships to the provider operator.

`balances() -> BalanceSnapshot` exposes exact integer base-unit confirmed, unconfirmed, immature, unknown, conflicted, reserved and available values, plus height/hash and complete_at_anchor. One MCA equals100 base units. Unavailable spendability is None, not zero or assumed funds. Confirmed and reserved categories overlap by design; do not add them together as independent assets. Financial readiness also requires custody/operation/recovery checks.

Pinned coinbase behavior is preserved: consensus permits a100-confirmation candidate spend for the next block; ordinary wallet selection requires101 confirmations. Ordinary wallet confirmation policy and the exchange24-confirmation settlement recommendation are separate application concepts. They do not establish absolute finality or replace coinbase maturity. Core wallet-policy alignment remains deferred and requires a future joint compatibility audit.

Recovery can roll back observations in bounded stages, retain evidence/reservations and replay history. Unknown detached non-coinbase outputs remain unavailable pending evidence. Stop affected financial operations during unresolved reconciliation. Use [submission recovery](SUBMISSION_RECOVERY.md) and [full/seed recovery](BACKUP_RECOVERY.md), never generic mutation retries or compensating transfers.

## MercaWeave for provider and monitoring integrators

Grouped MercaWeave authorization can reduce signatures, total bytes, potential fees, block-space use and congestion for eligible related inputs. A public data provider must preserve complete transaction/group evidence without asserting that an address is privately owned or that arbitrary inputs belong to one group. Monitoring a MercaWeave recipient does not itself perform grouping or compress current Standard PQ inputs.

SDK7 GroupMonitor extends the same public provider and bounded synchronizer for independently owned Standard/v3 outputs. Group/address reports use durable bounded keyset processing; a changed ledger revision requires explicit report restart. Available funds remain unknown until complete public accounting and recovery. Group-aware selection must verify eligibility rather than trust address type. Protect current group/issuance evidence and separate monitoring from custody: group compromise can affect associated funds. See [monitoring and selection](../mercaweave/PAYMENTS_FEES.md), [MercaWeave details](../native/MERCAWEAVE.md) and [group recovery](BACKUP_RECOVERY.md). No guaranteed bound on Core internal history processing is claimed.
