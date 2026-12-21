# Mercatura SDK candidate release notes

The local candidate uses SDK development version 1.0.0-dev and pinned Core 1.0.4.
The stable target is 1.0.0. The candidate includes Python, TypeScript, Go and
native C profiles for owned Core RPC, exact transactions, Standard PQ and
MercaWeave wallets, exchange and merchant integration, and events and webhooks
within the documented platform limits.

Start with the [developer index](../../developers/README.md),
[installation guide](../../developers/installation.md), or the
[first owned node connection](../../developers/first-connection.md).
Distributions consist of the restricted Python wheel, private TypeScript
tarball, nested Go module source archive and separate Linux and Windows native
archives. The Python source distribution remains unqualified.

The initial runtime scope is Linux x86-64 on the verified profile. Windows x64
qualification covers Go RPC with cgo disabled and the separate limited C
library. Linux ARM64 and macOS x86-64 have Go build-only evidence. macOS ARM64
remains outside the initial scope. The [candidate matrix](SDK12_COMPATIBILITY.md)
identifies unsupported Windows features and future platform work.

Deployments need exact monetary handling, private filesystem and RPC credentials,
verified native artifacts, explicit authority for each financial action and
tested recovery. Consult [known limitations](../../developers/compatibility.md#known-limits)
and [deployment security](../../developers/security.md) before planning integration.

The candidate is unsigned and held locally. An approved detached signature and
independent verification of the final release manifest, stable promotion and
owner publication authorization remain pending.
