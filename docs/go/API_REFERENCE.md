# Go public API reference

Development version `1.0.0-dev`. Exact exported signatures are generated from the
current Go syntax inventory; behavioral acceptance is recorded separately. Use
[installation](GETTING_STARTED.md), [ownership and zero values](LIFECYCLE_AND_RECOVERY.md),
and the linked capability guides before composing financial controllers.

No constructor starts an uncontrolled worker or authorizes a payment by itself.
Zero option/policy defaults are specific to their contracts. Validated identities
and resource controllers require successful construction; monetary zero is valid.
Records/enums may represent absent evidence. Caller callbacks are trusted, context-aware
application boundaries. Constructor signatures below show every required input.

| Package | Public declarations | Constructors |
| --- | ---: | ---: |
| [mercatura](api/mercatura.md) | 28 | 0 |
| [addresses](api/addresses.md) | 26 | 3 |
| [amounts](api/amounts.md) | 71 | 7 |
| [blockchain](api/blockchain.md) | 65 | 2 |
| [crypto](api/crypto.md) | 32 | 2 |
| [errors](api/errors.md) | 164 | 2 |
| [events](api/events.md) | 48 | 2 |
| [exchange](api/exchange.md) | 523 | 31 |
| [identifiers](api/identifiers.md) | 36 | 1 |
| [mercaweave](api/mercaweave.md) | 61 | 5 |
| [merchant](api/merchant.md) | 584 | 40 |
| [mining](api/mining.md) | 5 | 1 |
| [native](api/native.md) | 108 | 1 |
| [network](api/network.md) | 29 | 1 |
| [psbt](api/psbt.md) | 48 | 1 |
| [rpc](api/rpc.md) | 137 | 6 |
| [transactions](api/transactions.md) | 153 | 10 |
| [transactions/wire](api/transactions-wire.md) | 85 | 6 |
| [wallet](api/wallet.md) | 430 | 35 |

MercaWeave uses eligible shared authorization. Suitable groups can reduce bytes,
fees and congestion; benefits depend on structure and configurable policy. Shared
custody requires distribution, retirement, permanent issuance and recovery. Standard
PQ remains the separate-authorization alternative. See [MercaWeave](MERCAWEAVE.md).
