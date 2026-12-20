# TypeScript developer guide

Use `@mercatura/sdk` development version `1.0.0-dev` with pinned Mercatura
Core **1.0.4**. This is SDK infrastructure for independent applications. Production
release, broader platform support and final comprehensive security qualification
remain future gates. The recorded acceptance status is authoritative; the presence
of an interface alone does not establish qualification.

| Task | Guide |
| --- | --- |
| Install, verify dependencies, make a first exact request | [Installation and quickstart](installation.md) |
| Configure RPC, verify network identity, read blockchain data | [RPC and blockchain](rpc.md) |
| Create a wallet, monitor funds, prepare and authorize transactions | [Wallets and transactions](wallets.md) |
| Separate watching, offline signing, backups and restoration | [Custody and recovery](recovery.md) |
| Receive deposits, settle, withdraw, batch and manage treasury | [Exchange integration](exchange.md) |
| Checkout, POS, invoices, processors, refunds and payouts | [Merchant integration](merchant.md) |
| Durable polling, callbacks, authenticated webhook delivery | [Events and webhooks](webhooks.md) |
| Configure limits, concurrency, errors and operation ownership | [Configuration and operations](operations.md) |
| Check protocol, platform, dependency and production restrictions | [Compatibility and troubleshooting](compatibility.md) |
| Find exact exported types and callable signatures | [Generated API reference](api.md) |

Machine-readable inventories are under `docs/implementation/sdk9/`: the public API
inventory preserves exact compiler declarations; the documentation inventory lists
guides and executable examples; requirements traceability links the accepted Python
interfaces, frozen requirements, TypeScript equivalents and execution evidence.
Go equivalence is a separate SDK10 gate. Supported offline formats do not imply
direct live database interchange.

One MCA equals **100 base units**. Use `bigint` and checked `Amount` values; use
`JSONRPCCodec` for exact RPC JSON. Merchant settlement defaults to **6 confirmations**,
exchange settlement to **24**, both configurable. At the 150-second target block
spacing these are approximately 15 and 60 minutes, respectively, with no timing or
finality guarantee. Mempool observation, confirmations, merchant settlement,
consensus maturity and possible future instant finality are separate concepts.

MercaWeave is appropriate for eligible shared authorization within approved custody
boundaries. Actual input structure determines potential signature, size, fee, storage
and congestion benefits; savings are not universal. Configure group, address,
selection and consolidation policies explicitly. Preserve custody, group namespace,
distribution, retirement, backup and recovery evidence. Standard PQ remains the
alternative for independently authorized inputs. Notifications, previews and schedules
never authorize signing or spending.
