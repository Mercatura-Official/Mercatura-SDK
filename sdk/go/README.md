# Mercatura Go SDK (development)

Module: `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go`.
Version: `1.0.0-dev`. Development compiler: Go 1.27.5 on Linux amd64.
The module language minimum is 1.25; older compiler qualification is not claimed.

Start with [installation and the developer guide](../../docs/go/GETTING_STARTED.md),
[resource ownership and recovery](../../docs/go/LIFECYCLE_AND_RECOVERY.md), and
the [complete public API reference](../../docs/go/API_REFERENCE.md).
The current public surface is inventoried
in `docs/implementation/sdk10/SDK10_API_INVENTORY.json` in the repository.
Package presence and interface declarations do not establish wallet functionality,
financial readiness, cross-language parity or production qualification.

Imports perform no financial or network action. Context cancellation only cancels
a local operation or wait; it cannot establish remote execution was reversed.
Resource limits apply to bounded work, not lifetime ownership or history.

RPC-only builds use standard-library functionality and support `CGO_ENABLED=0`.
Native wallet functionality requires cgo and the qualified libmercatura C ABI.
SQLite storage uses the explicitly qualified existing SQLite engine/provider.
Independent Standard PQ wallet, PSBT, backup and recovery interfaces are described
in [the wallet guide](../../docs/go/INDEPENDENT_WALLETS.md). Independent group,
mixed transaction, offline PSBT, distribution, monitoring and recovery interfaces
are described in [the MercaWeave guide](../../docs/go/MERCAWEAVE.md). Scoped exchange
allocation, settlement, withdrawals, grouped batches, consolidation, offline
treasury and reconciliation are described in [the exchange guide](../../docs/go/EXCHANGE.md).
Permanent invoices, payment monitoring, explicit refunds, payouts, grouped
consolidation, merchant scopes, watch-only gateways and offline custody are
described in [the merchant guide](../../docs/go/MERCHANT.md). Durable replay and
authenticated notifications are described in [the event/webhook guide](../../docs/go/EVENTS_AND_WEBHOOKS.md). Qualification and
acceptance remain recorded separately in the SDK10 implementation reports.
Use explicit `Close`/`defer` for resources, and never infer spending permission
from a capability or matching balance.

MercaWeave uses eligible shared authorization. Appropriate groups may save size,
fees and congestion, depending on actual transaction structure. Shared custody
requires distribution, retirement and recovery evidence. Standard PQ remains the
alternative for separate authorization. Configurable policies require explicit
financial approval; no notification or schedule independently authorizes spending.

This development module is not a stable release or a package-publication action.
