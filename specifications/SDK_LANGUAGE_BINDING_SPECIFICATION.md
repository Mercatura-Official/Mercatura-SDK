# Mercatura SDK Language Binding Architecture

Specification version: 1.0
Development phase: SDK2.15
Status: Approved architecture; implementation qualification pending.
Core reference: CORE_REFERENCE_COMMIT

## 1. Scope

Provide first-class Python, TypeScript and Go interfaces
for Mercatura applications.

Maintain equivalent protocol behavior, financial safety,
cryptographic interoperability and error semantics.

Python is the first implementation target.

## 2. Shared architecture

Reuse the common SDK specifications, protocol constants,
schemas, error registry and permanent reference vectors.

Use libmercatura for transferable native cryptographic
and consensus-sensitive operations.

Do not maintain three independent implementations of
Mercatura cryptography.

Do not duplicate Core consensus rules unnecessarily.

## 3. RPC-only operation

RPC-only functionality must remain usable without
the native cryptographic library.

Do not load native libraries merely because an
application imports the ordinary RPC package.

Native-dependent operations require explicit capability
verification before execution.

Missing native functionality must produce a structured
unsupported-capability error.

Never substitute an incompatible cryptographic scheme.

## 4. Native binding technologies

Python: ctypes.

TypeScript and Node.js: Node-API.

Go: cgo.

All three bindings use the common Mercatura C ABI.

Do not expose internal C++ implementation types.

Alternative binding technologies require demonstrated
technical need and separate architectural review.

## 5. Shared specifications

The existing specifications are authoritative for:

- Network identity and protocol constants.
- Monetary arithmetic and fee calculations.
- RPC transport and authentication.
- Error identities and execution uncertainty.
- Blockchain and transaction interfaces.
- Exchange and merchant accounting.
- Standard PQ and MercaWeave authorization.
- Wallet storage and recovery.
- Event delivery and reconciliation.

Language-specific convenience interfaces must preserve
the same underlying semantics.

## 6. Python architecture

Initial minimum language version: Python 3.10.

Use type annotations and typed data models.

Provide synchronous RPC interfaces.

Provide asynchronous event consumption and applicable
concurrent operation interfaces.

Use structured exceptions and context managers.

Native operations use ctypes with explicitly declared
argument and return types.

Do not depend on implicit ctypes pointer conversions.

## 7. TypeScript architecture

Initial minimum runtime: Node.js 22.

Use strict TypeScript compilation.

Provide typed interfaces, promises, asynchronous
iterators and structured errors.

Support ESM and CommonJS where packaging qualification
demonstrates compatible behavior.

Native functionality uses Node-API.

Do not block the JavaScript event loop indefinitely
with expensive native operations.

Browser-native cryptographic support is deferred.

## 8. Go architecture

Initial minimum language version: Go 1.25.

Use typed structures, explicit errors and context.Context.

Use bounded goroutine concurrency.

Native functionality uses cgo.

RPC-only functionality must build with CGO_ENABLED=0.

Native-dependent APIs must report unavailable
capabilities explicitly in RPC-only builds.

Respect all applicable cgo pointer and lifetime rules.

## 9. Package identities

Python distribution: mercatura-sdk

Python import: mercatura

TypeScript package: @mercatura/sdk

Go module:
git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go

Native library: libmercatura

C ABI prefix: mca_

Native C++ namespace: mercatura::sdk

The self-hosted Git repository remains authoritative.

## 10. Logical module organization

Expose equivalent logical modules for:

- rpc
- blockchain
- network
- amounts
- addresses
- transactions
- crypto
- wallet
- standard_pq
- mercaweave
- psbt
- recovery
- exchange
- merchant
- events
- mining
- errors
- compatibility

Logical equivalence does not require identical
physical directory layouts.

Language-specific private modules are permitted.

## 11. Public API stability

Distinguish stable public APIs, experimental APIs
and private implementation details.

Stable public API compatibility begins with v1.0.0.

Development releases remain subject to approved changes.

Document public API changes and migration requirements.

Do not silently change financial or cryptographic
semantics within a compatible release.

## 12. Monetary representation

Use integer base-unit arithmetic.

One MCA equals 100 base units.

Python uses checked int values.

TypeScript uses bigint.

Go and native interfaces use checked int64 values.

Apply the existing monetary specification bounds.

Shared JSON uses canonical decimal strings for
monetary quantities as specified by the relevant schema.

Do not use floating-point monetary arithmetic.

Do not silently round excess fractional precision.

## 13. Wide integer representation

Use canonical decimal strings for shared uint64
sequence values and other applicable wide integers.

Do not convert wide integers through JavaScript Number.

Validate signedness, range and canonical representation
before conversion to native types.

Historical aggregate values may require arbitrary
precision as defined by the monetary specification.

## 14. Binary representation

Python uses bytes and controlled mutable buffers.

TypeScript uses Uint8Array or Buffer.

Go uses byte slices.

The C ABI uses byte pointers and explicit lengths.

Do not assume binary data is NUL terminated.

Validate lengths before reading or writing buffers.

Use hexadecimal encoding at documented interchange
boundaries rather than as the default internal storage.

## 15. Identifier types

Provide explicit logical types for:

- Transaction identifiers.
- Witness transaction identifiers.
- Block hashes.
- Genesis hashes.
- Addresses.
- Outpoints.

Prevent accidental interchange where the language
type system permits.

Validate network identity independently of address
encoding and identifier syntax.

Preserve documented hash byte order.

## 16. JSON interoperability

Reuse shared JSON schemas and semantic validation.

Preserve exact monetary values and wide integers.

Reject invalid or ambiguous representations.

Do not silently convert missing values into zero,
false or financially ready states.

Preserve applicable unknown fields according to the
existing RPC and schema specifications.

## 17. Error mapping

Use the shared SDK error registry.

Python exposes typed exceptions.

TypeScript exposes typed error classes.

Go exposes typed errors with wrapping support.

Native interfaces return explicit status codes.

Preserve error identity, category, execution state,
retryability and reconciliation requirements.

Do not expose secrets in errors or diagnostics.

## 18. Capability discovery

Expose explicit capability information for:

- RPC transport.
- Native library availability.
- Standard PQ operations.
- MercaWeave operations.
- Wallet recovery.
- PSBT operations.
- Optional event sources.
- Compatibility qualification.

Distinguish available, unavailable and unknown states.

Capability availability is not equivalent to
financial readiness or production qualification.

## 19. Stable C ABI

Use fixed-width integer types.

Use explicit buffer lengths and opaque handles.

Document ownership, alignment and lifetime requirements.

Do not expose C++ classes or STL containers.

No C++ exception may cross the C ABI boundary.

Use explicit status codes for failure reporting.

Exact function signatures are finalized during
native implementation and ABI review.

## 20. ABI compatibility

The initial ABI target is version 1.0.

Verify ABI compatibility before native operations.

Require the expected major version.

Require sufficient minor-version functionality
and all necessary capabilities.

Do not assume a higher minor version alone proves
compatibility or production qualification.

Incompatible native libraries fail closed.

RPC-only functionality remains independently available.

## 21. Memory ownership

Every allocation has an explicitly documented owner.

Use the matching release mechanism.

Do not free memory across incompatible allocators.

Prefer caller-provided output buffers where practical.

Validate output capacity before writing.

Document whether failed operations modify outputs.

Do not retain borrowed pointers beyond their
documented lifetime.

## 22. Secret handling

Prefer opaque native handles for private keys
and wallet master seeds.

Minimize secret copies across language boundaries.

Use explicit destruction and best-effort cleansing.

Do not promise reliable erasure of immutable
managed-language objects.

Do not log secrets or include them in exceptions.

Recovery exports require explicit authorized operations.

## 23. Resource lifecycle

Python uses explicit close and context managers.

TypeScript uses explicit disposal.

Go uses explicit Close and defer.

Native handles use dedicated destruction functions.

Finalizers provide best-effort cleanup only.

Binding wrappers should prevent repeated native
destruction and reject operations after closure.

Do not promise safe direct use of destroyed C handles.

## 24. Thread safety

Support concurrent independent native operations.

Document handle-specific sharing restrictions.

Require exclusive access where mutable state
cannot safely be shared.

Prevent destruction while an operation is using
the corresponding native resource.

Do not introduce mutable global wallet or network state.

## 25. Native library loading

Use deterministic and documented library discovery.

Prefer qualified packaged libraries or explicitly
configured trusted paths.

Do not automatically download executable libraries.

Do not search arbitrary writable directories.

Validate the expected ABI and required capabilities.

A matching ABI is not proof of library authenticity.

Apply release provenance and integrity verification.

## 26. Platform priorities

Primary platforms:

- Linux x86-64.
- Windows x86-64.
- macOS ARM64.

Compatibility platforms:

- Linux ARM64.
- macOS x86-64.

Future platform:

- Windows ARM64.

Platform support requires successful qualification.

Do not infer support solely from compilation success.

## 27. Python packaging

Use pyproject.toml packaging.

Provide an RPC-only installation path.

Provide qualified platform-specific native distributions.

Preserve the mercatura import namespace.

Do not require Mercatura Core compilation.

Exact package dependencies and build backend selection
are finalized during implementation and dependency review.

## 28. TypeScript packaging

Provide compiled JavaScript and declaration files.

Keep ordinary RPC imports independent of native loading.

Provide qualified platform-specific Node-API components.

Do not claim browser compatibility for Node-specific
native functionality.

Qualify ESM and CommonJS exports independently.

## 29. Go packaging

Use standard Go module conventions.

Isolate native functionality using appropriate
build constraints and explicit configuration.

RPC-only builds must not require a C++ compiler.

Native builds require qualified C ABI integration.

Do not automatically install or download native
executables during application initialization.

## 30. Release coordination

Apply the mandatory joint Core and SDK compatibility
audit before every applicable release.

Record compatible Core, SDK, ABI and package versions.

Maintain platform and runtime qualification evidence.

Keep source releases on the approved self-hosted
repository infrastructure.

Public package registry publication requires
separate release authorization.

## 31. Cancellation and timeouts

Python uses cancellation tokens and async cancellation.

TypeScript uses AbortSignal.

Go uses context.Context.

Reuse the approved RPC timeout and retry policies.

Cancellation of a local wait does not establish
cancellation of an already submitted Core operation.

Preserve ambiguous execution and reconciliation states.

Never automatically replay uncertain financial mutations.

## 32. Event interfaces

Reuse the approved durable event architecture.

Expose callbacks, asynchronous iteration or channels
as appropriate to the language.

Preserve event identity and local sequence values.

Preserve acknowledgement and replay semantics.

Bound queues and concurrent subscriber processing.

Do not promise exactly-once external delivery.

## 33. Configuration

Use explicit configuration objects for:

- Network identity.
- RPC connection and authentication.
- Wallet scope.
- Timeouts.
- Resource limits.
- Native capabilities.
- Event subscriptions.

Do not introduce hidden global network selection.

Do not automatically fall back to mainnet.

Do not expose authentication credentials through
ordinary configuration serialization or logging.

## 34. Cross-language interoperability

Require interoperable:

- Transaction serialization.
- PSBT serialization.
- Standard PQ authorization.
- MercaWeave authorization.
- Monetary calculations.
- Fee estimates.
- Portable recovery formats.
- Event envelopes and checkpoint exports.
- Error identities.
- Financial readiness decisions.

Do not guarantee interchangeable live wallet database
files without separate storage qualification.

## 35. Cryptographic parity

Deterministic operations must produce identical
results for identical canonical inputs.

Randomized production signatures need not be
byte-identical but must verify correctly.

Use the shared permanent cryptographic vectors.

Do not expose deterministic test signing as an
ordinary production signing interface.

## 36. Permanent validation

Require common reference vectors across languages.

Test exact monetary and wide integer boundaries.

Test binary data and identifier interoperability.

Test error mapping and capability discovery.

Test native ABI version and capability checks.

Test resource ownership and explicit destruction.

Test concurrency and cancellation.

Test platform-specific package installation.

Test RPC-only operation without native dependencies.

## 37. Implementation sequence

SDK3: Python RPC and blockchain implementation.

SDK4: Exchange integration.

SDK5: Shared native cryptographic library.

SDK6: Independent wallet and transaction support.

SDK7: MercaWeave integration.

SDK8: Merchant integration.

SDK9: TypeScript implementation.

SDK10: Go implementation.

SDK11: Security and qualification.

SDK12: Documentation and release.

## 38. Toolchain audit baseline

The SDK2.15 development host is Linux x86-64.

Observed Python version: 3.10.12.

Observed Node.js version: 20.20.1.

Observed npm version: 10.8.2.

TypeScript and Go toolchains are not installed.

Observed GCC and G++ version: 11.4.0.

Observed Clang version: 14.0.0.

Observed CMake version: 3.31.10.

These observations are development evidence,
not production compatibility claims.

Node.js requires an upgrade before SDK9 qualification.

Install TypeScript and Go when their implementation
phases require them.

## 39. Qualification boundaries

SDK2.15 establishes the binding architecture.

Production bindings and package manifests are not
created during this specification subphase.

Exact ABI signatures, package dependencies,
runtime support lifecycles and platform compatibility
require later qualification.

Reference validation does not establish actual
cross-language execution or native interoperability.

Apply the mandatory joint Core and SDK compatibility
audit before release.
