# Mercatura SDK Architecture

Specification version: 1.0
Status: Approved
SDK development version: 0.1.0-dev

## 1. Purpose

The Mercatura SDK provides a unified developer ecosystem
for integrating Mercatura into external applications,
exchanges, wallets, merchant systems and infrastructure.

Mercatura Core remains the authoritative implementation
of the Mercatura protocol.

## 2. Repository architecture

The SDK uses a single monorepo containing:

- Shared protocol specifications.
- Shared data schemas.
- Native cryptographic library.
- Language-specific SDK packages.
- Exchange integration components.
- Wallet integration components.
- Merchant integration components.
- Examples and documentation.
- Permanent compatibility test vectors.
- Automated regression tests.

## 3. Language support

Initial implementation order:

1. Python.
2. TypeScript.
3. Go.

The architecture must permit future bindings for Rust,
C#, Java, Kotlin, Swift and other suitable languages
without redesigning the native cryptographic foundation.

## 4. Architectural layers

### 4.1 Shared protocol specification layer

Defines:

- Network identity.
- Monetary units.
- Address formats.
- Transaction formats.
- Authorization formats.
- Fee calculation.
- Wallet derivation.
- Recovery formats.
- RPC interfaces.
- Compatibility requirements.

### 4.2 RPC layer

Provides communication with Mercatura Core.

Responsibilities include:

- JSON-RPC transport.
- Authentication.
- Node information.
- Blockchain queries.
- Wallet operations.
- Transaction operations.
- Mining interfaces.
- Structured error handling.
- Batch requests.
- Network identity verification.

The RPC layer must operate independently of the native
cryptographic library.

### 4.3 Native library layer

A shared C/C++ implementation provides:

- ML-DSA-65 cryptography.
- SHA3 hashing.
- Mercatura-specific key derivation.
- Address encoding and decoding.
- Transaction serialization.
- Standard PQ authorization.
- MercaWeave grouped authorization.
- Native PSBT functionality.
- Portable recovery format interoperability.

Production Core components should be reused where
practical, subject to dependency and licensing review.

The native library must not require a running Core node
for supported offline operations.

### 4.4 Native interface layer

The native library exposes a versioned C ABI.

The ABI must define:

- Explicit input and output lengths.
- Stable error codes.
- Memory ownership.
- Resource lifetime.
- Secret handling.
- Thread-safety guarantees.
- ABI compatibility rules.

C++ exceptions must not cross the C ABI boundary.

### 4.5 Language SDK layer

Each supported language provides idiomatic interfaces
over the RPC and native library layers.

Language packages must not independently redefine
consensus-critical cryptographic behavior.

### 4.6 Integration layer

High-level integration modules provide reusable
functionality for:

- Exchanges.
- Wallets.
- Merchants.
- Payment processors.
- Blockchain infrastructure.
- Mining infrastructure.

Integration components must remain modular.

## 5. Monetary arithmetic

Mercatura uses two decimal places.

One MCA equals 100 integer base units.

Financial calculations must use integer base units
or exact decimal arithmetic.

Binary floating-point arithmetic must not be used
for monetary accounting.

## 6. Network identity

Network selection must be explicit.

Genesis identity must be verified before performing
network-sensitive or financial operations.

Address prefixes and RPC ports alone are insufficient
to establish network identity.

## 7. Cryptographic architecture

Standard PQ and MercaWeave are first-class SDK features.

Consensus-critical cryptographic operations must
follow the pinned Mercatura Core implementation
and permanent compatibility vectors.

The SDK must not silently substitute classical
cryptography for native PQ authorization.

## 8. Security principles

- Fail closed on invalid or ambiguous inputs.
- Use cryptographically secure randomness.
- Protect private keys and seed material.
- Prevent accidental secret logging.
- Minimize secret lifetime and unnecessary copies.
- Require explicit network selection.
- Validate transaction amounts and serialization.
- Reject unsupported authorization formats.
- Do not automatically retry ambiguous financial
  mutations without reconciliation.
- Separate signing from transaction broadcasting.
- Separate financial accounting from node connectivity.

Security-sensitive behavior requires targeted testing
and review before production qualification.

## 9. Offline operation

Supported offline functionality will include:

- Key generation.
- Key derivation.
- Address generation.
- Transaction construction.
- Transaction authorization.
- Signature verification.
- Supported backup format processing.

Offline authorization verification does not establish
current UTXO availability, confirmation status,
mempool acceptance or transaction finality.

## 10. Dependency principles

The initial Python RPC package should use the Python
standard library without mandatory third-party
runtime dependencies.

Native cryptographic dependencies must be pinned,
audited and documented.

Optional features must not impose unnecessary
dependencies on RPC-only users.

## 11. Compatibility management

Core and SDK maintain independent version numbers.

Every applicable Core and SDK release requires
the mandatory joint compatibility audit defined in:

CORE_SDK_RELEASE_POLICY.md

Qualified version combinations must be recorded in:

COMPATIBILITY_MATRIX.md

## 12. Testing principles

Testing must include:

- Unit tests.
- Known-answer tests.
- Permanent consensus vectors.
- Negative and malformed-input tests.
- Cross-language compatibility tests.
- Local Core interoperability tests.
- Local regtest integration tests.
- Financial accounting regression tests.
- Recovery and backup interoperability tests.

Mining and proof-of-work-related testing must
remain on controlled local infrastructure.

## 13. Licensing

The primary Mercatura SDK license is MIT.

Reused source code and third-party dependencies retain
their applicable copyright notices and license terms.

File-level licensing and dependency obligations must
be verified before distribution.

## 14. Initial implementation priority

The Python RPC and blockchain interfaces are
implemented first.

Exchange integration follows without requiring
completion of the native cryptographic library.

Native cryptography, independent wallet functionality,
MercaWeave, merchant integration and additional
language bindings follow the approved SDK roadmap.

## 15. Scope

The SDK is not a replacement for Mercatura Core.

The SDK does not independently establish blockchain
consensus, validate the entire blockchain or replace
the security guarantees of a fully validating node.

Each SDK component must document its trust assumptions
and supported functionality.

## 16. Specification status

The architectural direction is approved.

Detailed interfaces, ABI definitions, schemas,
dependency boundaries and implementation requirements
are established in subsequent SDK2 specifications.

Architecture approval does not constitute production
security or release compatibility qualification.
