# Wallets and transactions

Independent wallets hold their own encrypted custody and use Core as a checked
public-chain provider. They do not delegate private signing to Core or require
Python. Core-managed `WalletClient` is a separate qualified integration and retains
Core's custody and wallet policy. Choose that role deliberately.

`EncryptedWallet.create(filename, network, password, {native})` creates a locked
wallet in a private persistent directory. `EncryptedWallet.open(database, native)`
also opens locked. Passwords are `Uint8Array` values: clear application-owned copies
when no longer needed. `unlock` enables scoped custody access; it does not prove
current funds or authorize signing. `lock` revokes new local authority immediately.
Native work already dispatched drains with retained inputs; financial controllers
still recheck custody before accepting its result. Close wallets and native handles
explicitly. Automatic-lock policy is configurable.

Use `AddressManager(database, {wallet})` to allocate idempotent receiving identities.
`allocate(operation, {account, branch: 0})` reserves the coordinate permanently
before native work. Branch1 is change. Repeated identical operation identities
recover the original address; conflict or uncertainty cannot justify recycling.
Imported children remain encrypted and bound to original public ownership evidence.
Back up newly issued ownership before exposing it according to the application policy.

Construct `CoreBlockchainProvider` over a verified public RPC client, then
`WalletSynchronizer`. Repeated bounded `step` calls persist their cursor across
restart. `balances` separates confirmed, unconfirmed, immature, unknown, conflicted
and reserved amounts. `available: null` means authoritative completeness is missing;
it is not zero. Reorganizations and mempool changes can reopen holds. Pruned history
or an unlock cannot establish readiness. Normal wallet coinbase selection requires
101 confirmations, separate from 100-confirmation candidate-block eligibility.

## Standard PQ payment responsibilities

1. Establish the exact recipient, `Amount`, `FeeRate`, `FeeLimits` and permanent
   operation identity through an independent financial policy.
2. Use `WalletFeePlanner.issueChange` with explicit authorization. Complete the
   resulting bounded discovery before planning a spend.
3. Use `WalletCoinSelector.plan` and `WalletFeePlanner.preview` to obtain an exact
   ordered transaction proposal. A preview does not reserve or authorize funds.
4. Explicitly approve through `StandardWalletSigner.approve`, retaining its claim,
   immutable proposal and input reservations. `sign` requires that original claim
   and separate explicit authorization; it revalidates previous-output, custody,
   chain, reservation and fee evidence.
5. `WalletSubmitter.broadcast` requires explicit authorization and the original
   claim. Preserve signed bytes, transaction identity, submission journal and intent
   before network execution. `reconcile` observes the original result.

Never automatically recreate an uncertain transaction. A timeout, process exit,
absent mempool entry or insufficient current evidence leaves the original operation
held for reconciliation. Claims and reservations do not expire merely because a
worker disappeared. Preserve repeated destinations as separate ordered outputs.
Serialized bytes, conventional weight, verification cost and fee-accounting size
are distinct; a fee estimate cannot silently change the recipient's amount.

The repository's `wallet-workflows.mts` exports typed creation, bounded observation,
group issuance and backup functions against actual interfaces. It performs no work
on import and deliberately includes no automatic payment execution. See the exact
[API reference](api.md), the detailed
[Standard PQ record](../../implementation/sdk9/SDK9_STANDARD_PQ_WALLETS.md) and
[MercaWeave record](../../implementation/sdk9/SDK9_MERCAWEAVE_WALLETS.md).

## MercaWeave and mixed transactions

`GroupManager(database, {wallet})` creates permanently reserved groups with up to
64 owned addresses; `GroupAddressManager` distributes receiving identities through
permanent operation IDs. Purpose0 is receiving, purpose1 change and purpose2 mining.
Use `GroupPolicy` and the selection/resource policies explicitly. Retiring a group
blocks new distribution while preserving original addresses and idempotent recovery.

`GroupCoinSelector`, `GroupFeePlanner`, `GroupWalletSigner` and `GroupWalletPSBT`
reuse the same ledger, custody, immutable approval, reservation and submission paths.
They support eligible grouped inputs and mixed Standard PQ/MercaWeave transactions.
`GroupMonitor` provides bounded group accounting, retaining `available: null` while
held. Restart a stale report explicitly when it requests `STALE_RESTART_REQUIRED`.
The selection strategy is a bounded heuristic, not a global optimization proof.

Use MercaWeave when inputs share eligible authorization inside an approved custody
boundary. Actual input layout determines potential size, fee, storage and congestion
benefits; do not promise universal savings. `GroupConsolidationPlanner.preview`
compares the actual eligible structure with a same-container Standard PQ
counterfactual. A consolidation preview neither reserves nor authorizes a spend.
Do not group funds across unauthorized merchants or custody domains. Keep namespace,
distribution, retirement, backups and recovery evidence permanently. Standard PQ
remains the alternative for independent authorization.

For offline/watch-only signing, portable records and backup freshness, follow
[custody and recovery](recovery.md). Exchange and merchant controllers impose their
own additional financial policies. Ordinary confirmations do not guarantee finality;
neither a notification, schedule nor cryptographic success grants spending authority.
