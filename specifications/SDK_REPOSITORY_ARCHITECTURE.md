# Mercatura SDK Repository Architecture

Specification version: 1.0
Status: Approved

## 1. Repository

The SDK uses a single monorepo.

Repository name: Mercatura-SDK
Primary development branch: main
Primary license: MIT
Repository hosting: self-hosted Forgejo

## 2. Package identifiers

Python distribution: mercatura-sdk
Python import: mercatura
TypeScript package: @mercatura/sdk
Go module:
git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go

Native library: libmercatura
Native public header: mercatura/mercatura.h
Native C API prefix: mca_
C++ namespace: mercatura::sdk

External package registry identifiers remain subject
to availability and ownership verification.

## 3. Top-level directories

specifications/
    Protocol and architectural specifications.

schemas/
    Shared machine-readable interface definitions.

native/
    Shared native cryptographic implementation.

sdk/python/
    Python SDK package.

sdk/typescript/
    TypeScript SDK package.

sdk/go/
    Go SDK module.

integrations/exchanges/
    Exchange integration examples and reference workflows.

integrations/wallets/
    Wallet integration examples and reference workflows.

integrations/merchants/
    Merchant integration examples and reference workflows.

examples/
    General developer examples.

tests/
    Cross-component and Core interoperability tests.

test-vectors/
    Permanent protocol and cryptographic test vectors.

scripts/
    Development, audit and maintenance automation.

docs/
    Developer-facing documentation.

packaging/
    Build distribution and release infrastructure.

## 4. Native library organization

native/include/mercatura/
    Public versioned C ABI headers.

native/src/abi/
    Public ABI implementation.

native/src/crypto/
    Cryptographic primitives and key derivation.

native/src/encoding/
    Address and binary encoding.

native/src/network/
    Network identity and protocol parameters.

native/src/transaction/
    Transaction serialization and construction.

native/src/standard_pq/
    Witness V2 Standard PQ authorization.

native/src/mercaweave/
    Witness V3 grouped authorization.

native/src/psbt/
    Native PSBT functionality.

native/src/recovery/
    Portable recovery format interoperability.

native/src/support/
    Internal support functionality.

native/third_party/
    Approved pinned third-party dependencies.

native/tests/
    Native library regression tests.

native/cmake/
    Native build configuration support.

## 5. Python package organization

The Python package uses the src layout.

sdk/python/src/mercatura/

Public functionality is organized into:

- rpc
- blockchain
- network
- amounts
- addresses
- transactions
- crypto
- wallet
- mercaweave
- psbt
- recovery
- exchange
- merchant
- events
- mining
- errors

The _native package is internal and implements the
Python binding to the native C ABI.

Python tests reside in sdk/python/tests/.

## 6. TypeScript and Go organization

TypeScript and Go expose equivalent protocol
functionality using idiomatic language interfaces.

Exact package layouts will be established during
their respective implementation specifications.

## 7. Dependency boundaries

RPC-only functionality must not require the native
cryptographic library.

Native offline functionality must not require a
running Mercatura Core node.

Language bindings must use the public native ABI
rather than depending on internal C++ interfaces.

The native library must not depend on language SDKs,
integration applications, Qt or Core RPC transport.

Integration modules depend on public SDK interfaces.

Core source reuse must use pinned, documented
dependencies with verified license obligations.

## 8. Public and internal interfaces

Public interfaces are explicitly documented and
covered by compatibility tests.

Internal implementation details are not public APIs.

Language-specific wrappers must preserve protocol
semantics, monetary precision and error information.

## 9. Integration organization

Reusable exchange, wallet and merchant functionality
belongs in the corresponding language SDK packages.

Top-level integration directories contain reference
applications, examples and integration workflows.

Avoid duplicating protocol logic across integrations.

## 10. Testing organization

Component-specific tests reside alongside their
respective implementation packages.

Top-level tests cover cross-component interoperability,
Core compatibility and integration workflows.

Permanent test vectors are shared across languages.

## 11. Packaging principles

RPC-only users must not require native compilation.

Native binaries must be qualified for supported
operating systems and processor architectures.

Native loading failures must be explicit when
native functionality is requested.

Package metadata must identify compatible versions.

The SDK must support independent release versioning.

## 12. Implementation status

This specification defines repository organization
and package boundaries.

Directory creation does not imply implementation,
security qualification or production readiness.

Detailed ABI definitions and language packaging
requirements remain subject to later specifications.
