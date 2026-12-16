# Maintained SDK3 decisions and documentation acceptance

This register supplements the frozen SDK2 baseline. The original SDK3 work order
was recovered verbatim from the project owner's local prompt history on resumption.
Later owner instructions supersede its routine historical rerun frequency:
verify all historical hashes at every numbered boundary, reuse evidence only while
inputs and environment remain unchanged, and rerun all validators at SDK3.14–16
and whenever relevant inputs change. All remaining subphases are pre-approved.

## CORE-WALLET-MATURITY-REVIEW — deferred beyond SDK3

Pinned Core 1.0.4 permits consensus spending at 100 confirmations for the next
candidate block. Normal Core wallet selection permits the coin at 101 confirmations.
SDK3.11 qualified both boundaries. The owner intends a separate Core maintenance
work order to investigate alignment. SDK3 must preserve both observations and
must not override Core selection or change the pinned baseline. Any Core policy
change requires a joint Core and SDK compatibility audit, maturity regression tests
and an explicit compatibility baseline revision before SDK support is claimed.

## DOC-MERCAWEAVE-ALL-ROLES — mandatory documentation acceptance

Every integration guide must explain MercaWeave for its intended role. This applies
to exchanges, merchants, payment processors, wallet developers, custodians, mining
pools, explorers, general application developers and every supported programming
language. A generic link alone does not satisfy this requirement.

Each guide must cover, where applicable: native grouped authorization; scaling and
economic benefits; reduced authorization overhead, fees, block-space consumption
and congestion pressure; practical qualified SDK usage; grouping eligibility;
group-aware UTXO management and batching; backup, issued-range recovery and
operational safety; limitations and compatibility. It must link comprehensive
[MercaWeave requirements](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md)
and [recovery requirements](../../specifications/SDK_WALLET_RECOVERY_SPECIFICATION.md).

Role-specific acceptance examples: exchanges and processors explain withdrawal
batching and group-aware selection; merchants explain receipts, change and refunds;
wallets and custodians explain issuance, group rotation, backup and recovery;
mining pools explain mining-purpose addresses, payout batches and maturity;
explorers explain anchors, members, effective fee size and the limits of recognition;
application and language guides show explicit Core-backed operations and exact
accounting. Future role guides remain required in their approved phases; this
requirement does not authorize SDK4 or later implementation.
