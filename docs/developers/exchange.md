# Exchange integration

## Deposit and accounting workflow

1. Install an SDK, pin Core 1.0.4 and verify a private RPC endpoint. Separate hot, cold and monitoring roles. Initialize private SQLite state with the exchange's permanent identity and network. [Installation](installation.md) · [Core setup](../exchange/CORE_SETUP.md)
2. Allocate one permanent deposit address through the appropriate wallet and record the customer, wallet and operation ID. Preserve issuance and ownership evidence in authenticated backups. [Deposit addresses](../exchange/ADDRESSES.md)
3. Poll authoritative chain and wallet evidence in bounded steps. Track transaction outputs by transaction ID and output index. Keep deposits, internal treasury transfers and change distinct. Use the configurable exchange threshold of **24 confirmations** by default. [Deposits](../exchange/DEPOSITS.md) · [Settlement](../exchange/SETTLEMENT.md)
4. Apply durable credit or reversal requests to the exchange ledger using stable identifiers and exact integer units. A reorganization can reverse previously eligible credit or hold readiness when evidence is incomplete. Acknowledge an event after the external ledger effect is durable. [Accounting](../exchange/ACCOUNTING.md)

## Withdrawals and treasury

Record immutable destination, amount and fee limits, then explicitly authorize and claim the operation. Reserve eligible inputs before construction. Preserve output order for batches with repeated destinations and validate all outputs and exact fees against approval. Retain original signed bytes and the submission record. An ambiguous timeout requires reconciliation of that same identity and transaction.

Use hot liquidity for limits approved by the operator. Keep cold custody and signing separate, with a reviewed offline PSBT handoff for treasury transfers. Classify internal transfers explicitly. Review fees and eligibility before consolidation. [Withdrawals](../exchange/WITHDRAWALS.md) · [Batching](../exchange/BATCHING.md) · [Treasury and offline PSBT](../exchange/TREASURY.md) · [Reconciliation](../exchange/RECOVERY.md)

[MercaWeave](mercaweave.md) groups eligible inputs under shared PQ authorization. It can lower size and fees for suitable batches and consolidations. The address recipient type by itself does not establish grouping. Preserve group ownership, issuance, retirement and recovery records. Use Standard PQ where separate authorization is preferred.

## Deployment checklist

- Set role and fee limits, customer policy and reconciliation responsibilities before enabling signing.
- Test deposits, refunds or reversals, reorg holds, retries and original-transaction reconciliation on isolated regtest.
- Exercise authenticated backup restoration, historical completeness and readiness against independent evidence. Use private storage and a restricted signing environment. [Disaster recovery](../exchange/BACKUP_RECOVERY.md)
- Keep responsibility for the trading ledger, customer authorization, custody policy and operational response with the exchange operator.

Run [the Python exchange example](../../examples/python_exchange_workflow.py) with the wheel installed for a safe configuration check. It also exposes the staged integration functions for an injected qualified application. [Go exchange example](../../sdk/go/examples/exchange/main.go) · [TypeScript exchange policy example](../../examples/typescript/exchange-policy.mjs)

[Developer index](README.md) · [Wallet development](wallets.md) · [Deployment security](security.md)
