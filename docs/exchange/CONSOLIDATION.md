# Deposit consolidation for exchange operators

SDK4.12 is in progress. `ConsolidationPlanner` produces read-only previews; it does
not reserve, fund, sign, broadcast or change customer deposit accounting. Execution,
durable scheduling and authorized automation are not yet implemented or qualified.
Automatic sweeping remains disabled. Do not treat a preview as spending authority.

Select a registered deposit source and registered hot-wallet destination explicitly.
The destination is the wallet's Core-verified Standard PQ ownership anchor, rather
than a customer address. Both wallets must pass their applicable identity, recovery
and backup checks. A wallet may hold both roles when explicitly registered that way.
Plans use the existing Core-qualified eligible UTXO inventory and exclude withdrawal
reservations, locked, unsafe and immature outputs. Input eligibility and reservations
must be revalidated before any future execution.

```python
from mercatura.amounts import Amount, FeeLimits, FeeRate
from mercatura.exchange import ConsolidationPlanner, ConsolidationPolicy

# registry must already be verified against an isolated development Core node.
planner = ConsolidationPlanner(
    registry, "deposits", "hot",
    policy=ConsolidationPolicy(minimum_inputs=8, maximum_inputs=64),
)
preview = planner.preview(
    rate=FeeRate(1, 1000),
    fee_limits=FeeLimits(Amount(100), FeeRate(1, 1000)),
)
# None means the current inventory cannot satisfy the planning policy.
# A returned preview is non-authorizing and creates no financial operation.
```

Defaults select between 2 and 100 inputs, require at least 1 base unit after the
estimated network fee, and independently bound serialized bytes at 400000, conventional
weight at 400000 and verification cost at 16000. The 86400-second interval is policy
data for the pending scheduling implementation; previews do not enforce a durable
schedule. Amount thresholds are configurable. Explicit rate/fee limits are required.
One MCA equals 100 base units. Network fees consume exchange assets and must never
reduce recorded customer deposit credits. Estimates reserve space for recipient and
change outputs and use full-byte fee size without a witness discount. Actual signed
transaction measurements and Core acceptance remain mandatory before submission.

## MercaWeave and deposit fragmentation

MercaWeave lets inputs in a Core-authenticated common authorization group share a
post-quantum signature and public key. Exchanges receiving many eligible grouped
deposits can consolidate more cheaply, reducing authorization overhead, transaction
bytes, block-space use and congestion pressure. This can also improve future
withdrawal batching economics. Standard PQ inputs remain supported, including mixed
plans. The planner favors eligible groups whose estimated witness size benefits from
grouping, then small UTXOs; it does not promise a globally optimal selection.

Do not group arbitrary MercaWeave inputs by address type. Core's authenticated group
metadata establishes eligibility. A single MercaWeave input has 33 more witness bytes
than a Standard PQ input; grouping is not automatically cheaper. Paying a MercaWeave
destination does not compress unrelated spending inputs. This preview uses the
registered Standard PQ destination anchor; its savings derive from spending eligible
grouped inputs. Report estimated signatures, groups, complete serialized size,
verification cost and fees separately from measured signed results.

Preserve native Core group state, issued ranges, wallet backups and permanent SDK
address ownership records. A seed or stale backup does not establish recovery
readiness. Never consolidate while authentication, catch-up, recovery, accounting or
submission reconciliation is unresolved, and never recreate a transfer after an
ambiguous send. Consolidation must leave customer deposit identities and external
credit history intact. Ordinary 24-confirmation settlement and the 100/101 coinbase
distinction continue to apply to their respective workflows.

See the [exchange MercaWeave guide](MERCAWEAVE.md), comprehensive
[MercaWeave specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md),
[wallet recovery specification](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md)
and [withdrawal safety guide](WITHDRAWALS.md).

## Current qualification restrictions

The preview has focused simulated-inventory qualification. It is not new live Core
consolidation execution evidence. The inherited strict inventory currently supports
at most 1000 candidate UTXOs per observation and fails closed on overflow. It never
presents sampled liquidity as a complete wallet balance. The coordinated storage
finding remains open, including bounded live history/accounting work. No unrestricted
production scalability, archival functionality or automated sweep readiness is claimed.
