# Mercatura SDK

[![Release](https://img.shields.io/badge/Release-v1.0.1-DAA520)](https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/releases/tag/v1.0.1)
[![Core Compatibility](https://img.shields.io/badge/Core-v1.0.5-blue)](https://git.mercaturacore.com/Mercatura-Core/Mercatura-Core/releases/tag/v1.0.5)

**[Download SDK v1.0.1](https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/releases/tag/v1.0.1) | [Documentation](docs/developers/installation.md) | [Mercatura Website](https://mercaturacore.com/)**

Build applications that connect to Mercatura Core, manage Standard PQ and MercaWeave wallets, or integrate exchange and merchant payments. The SDK provides Python, TypeScript and Go interfaces and a shared native C library.

SDK **1.0.1** targets Mercatura Core **v1.0.5**, production commit
`d5fdf07a8d4e984533f267ae2212fe5a034e7919`. See the
[local release preparation record](docs/implementation/v1.0.1/QUALIFICATION.md)
for qualification scope and limitations.

## Official release

**Current stable release: [Mercatura SDK v1.0.1](https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/releases/tag/v1.0.1)**

The release provides five verified distribution packages:

- Python SDK wheel.
- TypeScript / JavaScript SDK package.
- Go SDK source package.
- Linux x86-64 native C library.
- Windows x64 native C library.

The release was qualified primarily on Linux x86-64, with limited Windows native C and Go RPC coverage. Other platforms and workflows have additional qualification restrictions; consult the [compatibility documentation](docs/developers/compatibility.md) and [release notes](https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/releases/tag/v1.0.1).

Download `SHA256SUMS` alongside the packages to verify file integrity. Release artifacts are currently unsigned.

## Getting started

- [Installation](docs/developers/installation.md)
- [First connection](docs/developers/first-connection.md)
- [First transaction](docs/developers/first-transaction.md)
- [Supported platforms](docs/developers/compatibility.md)

## Choose your language

- [Python SDK](docs/developers/python.md)
- [TypeScript SDK](docs/developers/typescript.md)
- [Go SDK](docs/developers/go.md)
- [Native C API](docs/developers/native.md)

## Integration guides

- [Exchange integration](docs/developers/exchange.md)
- [Merchant and payment processing](docs/developers/merchant.md)
- [Wallet development](docs/developers/wallets.md)
- [MercaWeave integration](docs/developers/mercaweave.md)
- [Events and webhooks](docs/developers/events.md)

## Security and compatibility

- [Custody and recovery](docs/developers/wallets.md#backup-and-recovery)
- [Deployment requirements](docs/developers/security.md)
- [Compatibility and known limitations](docs/developers/compatibility.md)
- [Troubleshooting](docs/developers/troubleshooting.md)

## Project information

- [Qualified build instructions](docs/developers/installation.md#build-from-source)
- [License](LICENSE) and [current distribution notices](docs/implementation/v1.0.1/DISTRIBUTION-NOTICES.md)
- [Security reporting](SECURITY.md)
- [Maintainer and auditor documentation](docs/developers/maintainers.md)
- [Mercatura Core repository](https://git.mercaturacore.com/Mercatura-Core/Mercatura-Core)
- [Project website](https://mercaturacore.com/)
