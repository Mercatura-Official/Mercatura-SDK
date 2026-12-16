# MERCATURA SDK — MASTER IMPLEMENTATION WORK ORDER SDK3

## 1. Authorization and objective

The project owner has approved the entire SDK3 implementation design, including SDK3.1 through SDK3.16.

Implement the complete Python RPC and blockchain foundation of the Mercatura SDK.

Proceed autonomously through all sixteen numbered subphases, sequentially, subject to the mandatory acceptance gates and stopping conditions in this work order.

Do not request routine approvals between successfully completed subphases.

The objective is a functional, tested, maintainable Python SDK providing the reusable infrastructure required for subsequent exchange, merchant, independent wallet, native cryptography, TypeScript and Go development.

SDK3 is implementation work, not an architecture redesign exercise.

## 2. Authoritative project baseline

SDK repository:

`~/projects/Mercatura-SDK`

SDK branch:

`main`

Starting SDK commit:

`a774a53`

Authorized SDK remote:

`origin`

Remote repository:

`https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK`

Mercatura Core repository:

`~/projects/mercatura`

Core version:

`1.0.4`

Core branch:

`v1.0.4`

Pinned Core commit:

`a2e485bfa85c621a9dbace3e6a587544ac3fafdd`

Core binaries:

`~/projects/mercatura/build-v1.0.4-release/bin`

SDK repository version:

`1.0.0-dev`

Python distribution version:

`1.0.0.dev0`

Target stable SDK release:

`1.0.0`

Development environment:

- Ubuntu 22.04 WSL2.
- Python 3.10 or newer.
- Existing SDK virtual environment `.venv`.
- Existing isolated SDK regtest environment `.regtest`.

SDK1 and SDK2 are complete.

Approved SDK2 baseline:

- 18 completed specification subphases.
- 16 reference validation suites.
- 3,840 passing reference checks.
- Zero reference failures.
- 110 SHA-256 baseline artifact checksums.
- 21 JSON schemas.
- 15 permanent reference vector files.
- 34 major mapped requirements.
- 30 registered deferred requirements.

Verify the actual repository state before beginning. If resuming interrupted SDK3 work, identify the last completed checkpoint and continue from there rather than restarting.

Do not reset, overwrite or discard existing work.

## 3. Authoritative specifications

Use the existing SDK2 specifications as the authoritative implementation requirements.

Begin with:

- `specifications/SDK_SPECIFICATION_INDEX.json`
- `specifications/SDK2_COMPLETION_REPORT.md`
- `specifications/SDK_IMPLEMENTATION_ROADMAP.md`
- `specifications/SDK_REQUIREMENTS_TRACEABILITY.json`
- `specifications/SDK_DEFERRED_REQUIREMENTS.json`
- `specifications/SDK_SPECIFICATION_BASELINE.sha256`
- `specifications/CORE_REFERENCE_COMMIT`

Consult the applicable specification, constants, schemas, vectors and validators for each numbered subphase.

Use the index to locate exact filenames rather than guessing.

Consult the pinned Core source and existing Core RPC audit evidence when implementation behavior requires verification.

Authority hierarchy:

1. Explicitly approved project decisions.
2. Pinned Mercatura Core consensus and compatibility behavior.
3. Approved formal SDK specifications.
4. Approved machine-readable constants and policies.
5. Schemas and permanent reference vectors.
6. Implementation code and examples.

Investigate contradictions rather than silently choosing an interpretation.

Do not modify Core to make SDK tests pass.

Do not modify approved vectors to accommodate incorrect implementation behavior.

## 4. Token and execution efficiency

This is a mandatory execution policy.

- Read the specification index once.
- Inspect only files relevant to the current implementation task.
- Use targeted searches and bounded source excerpts.
- Do not repeatedly reread the entire specification corpus.
- Do not repeatedly scan the entire Core repository.
- Do not reproduce specifications in new documents.
- Reuse existing code, fixtures, constants and test infrastructure.
- Prefer small, coherent implementations over speculative abstractions.
- Do not implement unused frameworks or future-phase functionality.
- Batch independent file creation and implementation operations.
- Avoid stopping after each successfully created file.
- Run targeted tests during implementation.
- Run comprehensive regression gates at numbered subphase boundaries.
- Capture verbose build and test output in temporary logs.
- Display only concise summaries and relevant failure excerpts.
- Never dump complete cryptographic vectors, signatures, private keys or large JSON artifacts.
- Limit routine failure excerpts to approximately 20 relevant lines.
- Avoid repeated progress narration.
- Maintain a concise persistent SDK3 implementation checkpoint so interrupted sessions can resume without reconstructing the entire history.

Do not create multiple alternative implementations when one correct implementation is sufficient.

Optimize for correctness, maintainability, completion and efficient use of the available Codex allowance.

## 5. Scope restrictions

Authorized scope:

- Python SDK package foundation.
- Shared protocol constants.
- Exact monetary arithmetic.
- Structured errors.
- JSON-RPC encoding and validation.
- RPC authentication and HTTP transport.
- RPC client and typed interfaces.
- Blockchain, address, UTXO and transaction interfaces.
- Core-backed wallet interfaces.
- Polling-based events and reorganization primitives.
- Supporting tests, documentation and qualification evidence.

Unauthorized scope:

- Mercatura Core source modifications.
- Mainchain consensus changes.
- Independent ML-DSA implementation.
- Native `libmercatura` implementation.
- Independent wallet cryptography.
- Independent wallet database implementation.
- Exchange business logic.
- Merchant business logic.
- TypeScript or Go implementation.
- Public package publication.
- Mainnet or public-testnet financial operations.
- GitHub repository creation or pushes.
- Unrelated repository refactoring.

Do not implement SDK4 or later phases.

Do not introduce mandatory third-party Python runtime dependencies.

## 6. Dependency policy

Use the Python standard library wherever practical.

Permitted dependency candidates for build and development qualification include:

- Setuptools.
- Wheel.
- Pytest.
- Pytest-cov.
- Hypothesis.
- Jsonschema.
- Necessary minimal transitive build or testing dependencies.

These candidates are not automatically qualified merely because they appear here.

Audit installed versions, license compatibility, provenance, dependency requirements and applicable security information.

Prefer existing qualified versions.

Use exact pins and verified artifact hashes where applicable.

Record dependency qualification evidence.

Do not perform unrestricted dependency upgrades.

Do not install unrelated packages.

Do not silently substitute unapproved dependencies.

Use offline builds and installation wherever practical after qualified artifacts are available.

If a dependency cannot be qualified, report the blocker rather than bypassing the policy.

## 7. Core and regtest isolation

Preserve the pinned Core repository and existing Core binaries.

Verify the existing binary provenance records and hashes where applicable.

The existing SDK regtest environment is:

`~/projects/Mercatura-SDK/.regtest`

Existing RPC configuration:

- Network: regtest.
- RPC host: `127.0.0.1`.
- RPC port: `29776`.
- P2P port: `29777`.
- No external peer connections.
- Transaction index enabled.

Use the existing environment for appropriate read-only smoke tests.

For destructive integration tests, mining, wallet creation, reorganization tests and process interruption tests, prefer dedicated temporary isolated regtest datadirs and nonconflicting ports.

Never use mainnet funds, production wallet files or production credentials.

Never delete the existing SDK regtest datadir.

Clean up only temporary resources created by the current work order.

Ensure temporary daemons are stopped after testing.

Do not leave unnecessary background processes.

## 8. Mandatory implementation principles

Apply throughout SDK3:

- Python 3.10 compatibility.
- Explicit network identity.
- No implicit mainnet fallback.
- Exact integer monetary arithmetic.
- No floating-point financial calculations.
- Fail-closed financial safety.
- Explicit spending authorization.
- No automatic financial mutation retries.
- No silent transaction recreation or replacement.
- Durable reconciliation of ambiguous financial operations.
- Bounded external inputs and resource consumption.
- Secure credential handling.
- No secret material in logs, exceptions or diagnostics.
- No automatic wallet creation, loading or unlocking.
- No network connections or native library loading during imports.
- No unsupported capability advertised as operational.
- Core remains authoritative for consensus, wallet cryptography and transaction validation.
- Connectivity, synchronization, compatibility and financial readiness are separate states.
- Preserve existing transaction batching and PSBT workflows.
- Support Standard PQ and MercaWeave through authoritative Core interfaces.
- Maintain portable production code for Linux, Windows and macOS.

Implement only the functionality required by the approved specifications and SDK3 acceptance gates.

# 9. SDK3.1 — Python package foundation

Implement an installable and importable Python package.

Requirements:

A. Distribution name `mercatura-sdk`; import name `mercatura`.

B. Preserve the existing `sdk/python/src/mercatura` source layout.

C. Use `pyproject.toml`, Setuptools and standard wheel packaging.

D. Zero mandatory third-party runtime dependencies.

E. Preserve root VERSION as authoritative. Normalize `1.0.0-dev` to Python version `1.0.0.dev0`.

F. Export only implemented functionality.

G. Importing the package must not require Core binaries or native cryptography.

H. Imports must not connect to nodes, access credentials, create databases, start background threads or download resources.

I. Use Python 3.10-compatible type annotations and PEP 561 typing support.

J. Establish standard-library unit tests and qualified development test dependencies.

K. Verify editable installation and isolated wheel installation from outside the source tree.

L. Preserve all SDK2 reference checks and baseline integrity.

M. Maintain portable platform behavior.

N. Do not implement financial or cryptographic functionality in this subphase.

O. Create appropriate package metadata, README, version module, package initializer, `py.typed`, dependency records and foundation tests.

P. Produce concise implementation evidence.

Audit existing files before creating replacements.

Do not create empty abstractions merely to populate future module directories.

Acceptance gate:

- Correct package metadata and version.
- Successful editable installation.
- Successful wheel construction.
- Successful isolated wheel installation.
- Import works outside repository.
- Zero mandatory runtime dependencies.
- No import-time external resource side effects.
- Existing baseline preserved.

# 10. SDK3.2 — Network identity and protocol constants

Implement immutable typed network and protocol parameter models.

Requirements:

A. Mainnet, testnet, signet and regtest identifiers.

B. Explicit network selection.

C. Exact Core network and RPC identifiers.

D. Immutable network parameter objects.

E. Exact genesis hashes and canonical byte serialization.

F. Exact Bech32m HRPs and applicable address prefixes.

G. Network-specific RPC and P2P ports.

H. Protocol and supported transaction versions.

I. Block timing, coinbase maturity and difficulty parameters.

J. Block capacity and transaction policy constants.

K. Standard PQ and MercaWeave activation parameters.

L. Distinguish consensus, policy and configurable parameters.

M. Support explicitly configured signet and regtest identities, including approved custom configurations.

N. Reject unknown and inconsistent identities.

O. Verify deterministic parity with approved protocol constants.

P. Test activation boundaries and network identity behavior.

Important:

Do not infer network identity from address HRP alone. Testnet and signet may share address formats.

Do not implement an independent consensus engine or difficulty controller.

Expose authoritative constants and approved deterministic calculations only.

Acceptance gate:

Exact parity with approved network and protocol vectors, including negative network identity tests.

# 11. SDK3.3 — Monetary arithmetic and fees

Implement the reusable exact monetary foundation.

Requirements:

A. Immutable `Amount` and `SignedAmount` types.

B. Integer base-unit arithmetic.

C. Exactly 100 base units per MCA.

D. Approved monetary bounds.

E. Checked addition, subtraction and multiplication.

F. Strict canonical decimal parsing.

G. Exact Core RPC monetary parsing.

H. Reject floating-point monetary inputs.

I. Reject boolean values as monetary integers.

J. Canonical two-decimal formatting.

K. Rational `FeeRate` representation.

L. Deterministic upward fee rounding.

M. Serialized, virtual and effective fee-size calculations.

N. Preserve approved no-witness-discount fee policy.

O. Fee quote and balance models.

P. Checked transaction input/output accounting.

Q. Separate arbitrary-precision historical aggregates from bounded transaction amounts.

R. Configurable absolute fee and fee-rate safety limits.

S. Canonical monetary serialization suitable for future language bindings.

T. Complete monetary reference-vector and boundary testing.

Use the approved monetary constants and fee specification.

Do not invent alternative rounding rules.

Use exact integer arithmetic or exact decimal parsing as appropriate.

Preserve method-specific RPC fee units and distinguish them from internal fee-rate representations.

Acceptance gate:

All applicable permanent monetary vectors pass, including overflow, malformed input, rounding, duplicate-input and accounting boundary tests.

# 12. SDK3.4 — Structured errors

Implement the approved exception hierarchy and error registry.

Requirements:

A. `MercaturaError` base exception.

B. Transport errors.

C. HTTP and authentication errors.

D. JSON-RPC protocol errors.

E. Core RPC errors.

F. Validation errors.

G. Compatibility errors.

H. Wallet and recovery errors.

I. Cryptographic error types without cryptographic implementation.

J. Financial safety errors.

K. Resource and internal errors.

L. Preserve approved numeric SDK error codes.

M. Keep Core RPC codes distinct.

N. Structured execution-state metadata.

O. Retryability and reconciliation-required indicators.

P. Secret-safe exception messages and representations.

Q. Stable machine-readable error serialization.

R. Registry and behavior parity tests.

Preserve approved execution states:

- NOT_SUBMITTED.
- REJECTED.
- COMPLETED.
- RPC_ERROR.
- AMBIGUOUS.

A Core RPC error is not automatically proof that no side effects occurred.

Do not classify arbitrary transport failures as definitive rejection.

Acceptance gate:

Exact approved registry parity and tested exception behavior, including sanitized serialization.

# 13. SDK3.5 — JSON-RPC serialization and validation

Implement a standalone bounded JSON-RPC 2.0 codec.

Requirements:

A. JSON-RPC request objects.

B. Positional parameters.

C. Named parameters.

D. Unique string request identifiers.

E. Exact monetary JSON serialization.

F. Precision-preserving numeric decoding.

G. Duplicate-key rejection.

H. Reject NaN, Infinity and nonstandard JSON values.

I. Strict UTF-8 handling.

J. Exact response identifier correlation.

K. Result/error exclusivity.

L. Distinguish valid null results from missing results.

M. Validate structured Core RPC errors.

N. Batch request encoding.

O. Batch response correlation independent of ordering.

P. Reject duplicate, missing and unexpected response identifiers.

Q. Enforce approved payload, nesting and numeric-token limits.

R. Preserve permitted forward-compatible fields.

S. Positive, negative and malformed-input tests.

Enforce resource limits early enough to prevent uncontrolled parser allocation or recursion.

Do not convert monetary JSON values through binary floating point.

Do not use unsafe evaluation or dynamic execution.

Acceptance gate:

A deterministic standalone codec passing approved protocol vectors and bounded malformed-input tests.

# 14. SDK3.6 — RPC authentication and endpoint configuration

Implement secure explicit connection configuration.

Requirements:

A. Immutable endpoint configuration.

B. Explicit network identity.

C. Approved loopback and network-specific port defaults.

D. Explicit username/password credential providers.

E. Local cookie authentication.

F. Environment-based credential providers.

G. Application-provided credential providers.

H. Prohibit credentials in endpoint URLs.

I. Validate applicable cookie-file type, accessibility and permissions.

J. Controlled credential rotation.

K. HTTP Basic authentication header generation.

L. Root-node RPC endpoint selection.

M. Explicit wallet-scoped endpoints.

N. Correct wallet-name percent encoding.

O. No silent wallet fallback.

P. TLS certificate and hostname verification.

Q. Explicit private CA trust configuration.

R. Approved remote plaintext restrictions.

S. No automatic redirects or credential forwarding.

T. Credential redaction and endpoint validation tests.

Use the approved transport and authentication specification.

Do not weaken TLS verification to accommodate test fixtures.

Do not log credentials, authentication headers or cookie contents.

Do not discover or read unrelated credential files.

Use synthetic credentials in local tests.

Acceptance gate:

Correct endpoint and authentication behavior with tested secret redaction and no implicit network connections.

# 15. SDK3.7 — HTTP transport

Implement an injectable standard-library HTTP/HTTPS transport.

Requirements:

A. Transport interface suitable for controlled test fixtures.

B. Standard-library HTTP implementation.

C. Verified HTTPS.

D. Persistent connection reuse.

E. Bounded connection pooling.

F. Bounded concurrent request handling.

G. Connection timeouts.

H. Response inactivity timeouts.

I. Overall request deadlines.

J. Pool acquisition deadlines.

K. Idle connection expiration.

L. Request and response size limits.

M. Separate HTTP and JSON-RPC error handling.

N. Detect incomplete or malformed responses.

O. Preserve execution uncertainty after transmission failures.

P. Explicit cleanup.

Q. Context-manager support.

R. Safe concurrent lifecycle management.

S. No implicit mutation retries.

T. Controlled local transport fixtures.

U. Connection reuse, timeout, cancellation and resource-limit tests.

Use approved transport defaults, including bounded connections, request queues and payload sizes.

Ensure response-size enforcement also applies when no Content-Length is supplied.

Do not claim a hard deadline guarantee where the underlying platform cannot provide it. Document and qualify actual behavior.

Do not create a custom HTTP protocol implementation unnecessarily.

Acceptance gate:

Reliable bounded transport with verified lifecycle behavior and conservative execution-state classification.

# 16. SDK3.8 — RPC client and execution safety

Combine network configuration, authentication, codec and transport.

Requirements:

A. Public RPC client.

B. Approved connection-state model.

C. Explicit network identity verification.

D. Core version and compatibility verification.

E. Separate connectivity from synchronization.

F. Separate synchronization from financial readiness.

G. Individual RPC calls.

H. Bounded read-only batching.

I. Wallet-scoped clients sharing transport resources.

J. Approved read-only retry policy.

K. Bounded backoff and jitter.

L. Method-specific timeout overrides.

M. Definitive authentication-rejection handling.

N. No automatic financial mutation retries.

O. Ambiguous execution classification.

P. Reconciliation requirements after ambiguous financial execution.

Q. No automatic mutation batching.

R. Explicit cancellation semantics.

S. Identity reverification following applicable reconnections.

T. Multiple independent node connections.

U. Sanitized diagnostic logging.

V. Lifecycle and isolated regtest interoperability tests.

Use the approved connection states and retry limits.

Only explicitly classified read-only methods may receive automatic read-only retry behavior.

Unknown methods must not be presumed read-only.

Cancellation must not imply that a transmitted Core operation was reversed.

Prevent wallet-scoped clients from silently falling back to another wallet or the root endpoint.

Implement the minimal internal method-classification registry required here; expand typed method metadata in SDK3.9.

Acceptance gate:

A functional RPC client with verified network identity, bounded retries and conservative execution semantics.

# 17. SDK3.9 — Typed RPC methods and response models

Establish typed developer interfaces backed by the pinned Core RPC catalogue.

Requirements:

A. RPC method registry based on approved Core evidence.

B. Node, wallet, mining and administrative classification.

C. Read-only, mutating and financially sensitive classification.

D. Typed request models.

E. Typed response models.

F. Required response-field validation.

G. Permitted forward-compatible additional fields.

H. Field-specific exact monetary validation.

I. Identifier, hash and binary representation validation.

J. Distinguish missing, null and unknown values.

K. Method-specific error mapping.

L. Runtime capability detection.

M. Distinguish unsupported methods from unavailable runtime capabilities.

N. Controlled low-level RPC interface.

O. Low-level interface must not bypass execution safety.

P. Applicable JSON Schema metaschema and instance qualification.

Q. Reuse or generate metadata where safe and useful.

R. Concise method documentation.

S. Typed model tests against pinned Core responses.

Do not manually create unnecessary high-level wrappers for every inherited Core RPC method.

Provide typed coverage for all methods required by SDK3 and the approved future integration boundaries.

Unknown or unqualified methods must receive conservative execution handling.

Do not expose hidden, unsafe or unsupported RPC methods as ordinary qualified public APIs.

Acceptance gate:

Sufficient typed RPC coverage for SDK3, validated against pinned Core and approved schemas.

# 18. SDK3.10 — Blockchain interfaces

Implement the developer-facing blockchain and synchronization API.

Requirements:

A. Blockchain client interface.

B. Typed blockchain information.

C. Chain height and best-block queries.

D. Block hash retrieval by height.

E. Block header retrieval.

F. Raw and decoded block retrieval.

G. Block statistics.

H. Difficulty and chainwork queries.

I. Active-chain membership checks.

J. Confirmation calculations.

K. Synchronization-state models.

L. Pruning and historical-data availability.

M. Network and peer information.

N. Mempool information.

O. Applicable mining information.

P. Block capacity and activation information.

Q. Authoritative emission and subsidy information where Core exposes it.

R. Bounded block-range iteration.

S. Detect or explicitly represent chain changes during multi-call queries.

T. Isolated regtest integration tests.

Do not implement an independent emission controller.

Do not invent RPC methods or infer unavailable data as confirmed facts.

Do not claim atomic snapshots across multiple independent RPC calls.

Distinguish unavailable historical data from nonexistent blocks or transactions.

Acceptance gate:

Reliable blockchain inspection, synchronization and confirmation interfaces.

# 19. SDK3.11 — Addresses and UTXOs

Implement network-aware address and unspent-output primitives.

Requirements:

A. Typed address representations.

B. Network-aware address validation.

C. Bech32m encoding and decoding where applicable.

D. Recognize Standard PQ witness-v2 addresses.

E. Recognize MercaWeave witness-v3 addresses.

F. Separate recognition, validity, ownership and spendability.

G. Reject malformed and wrong-network addresses.

H. ScriptPubKey representations.

I. Typed transaction outpoints.

J. Typed UTXO models.

K. Core-backed UTXO retrieval.

L. Wallet-scoped unspent-output retrieval.

M. Coinbase maturity calculations.

N. Confirmation and eligibility filtering.

O. Distinguish unavailable UTXOs from proven spent outputs.

P. Exact monetary aggregation.

Q. Bounded UTXO iteration and filtering.

R. Core parity and negative-input tests.

Reuse approved encoding algorithms and vectors.

Do not introduce independent private-key ownership or cryptographic authorization.

Do not infer testnet versus signet identity solely from shared address formats.

Do not treat a null `gettxout` response as conclusive proof of spending.

Acceptance gate:

Reliable address and UTXO primitives with exact network and monetary behavior.

# 20. SDK3.12 — Transaction lifecycle

Implement the complete controlled RPC-backed transaction workflow.

Requirements:

A. Typed transaction IDs and witness transaction IDs.

B. Transaction, input and output models.

C. Spent-output and transaction metrics models.

D. Raw transaction retrieval and decoding.

E. Wallet transaction retrieval.

F. Transaction status and confirmation models.

G. Explicit transaction construction.

H. Multiple outputs and batching.

I. Preserve individual output identity and ordering.

J. Destination network and exact amount validation.

K. Locktime and sequence configuration.

L. Duplicate-input rejection.

M. RPC-backed transaction funding.

N. Explicit change-output handling.

O. Fee estimation and safety validation.

P. RPC-backed PSBT creation and inspection.

Q. Applicable PSBT processing and finalization.

R. Explicitly authorized Core-backed signing.

S. Distinguish partial signing from complete authorization.

T. Pre-broadcast transaction validation.

U. Mempool acceptance testing.

V. Explicitly authorized broadcasting.

W. Signed transaction identity and applicable durable submission evidence.

X. Ambiguous broadcast reconciliation primitives.

Y. No automatic transaction recreation or replacement.

Z. Standard PQ and MercaWeave RPC-backed workflow tests where supported.

Preserve separate construction, funding, signing, verification and broadcasting operations.

Use Core for cryptographic operations.

Implement the minimal durable transaction submission journal or required durable journal interface necessary to enforce the approved financial safety requirements. Do not expand into exchange accounting.

Persist the required signed transaction identity, submission evidence and applicable operation state before broadcasting.

Do not treat mempool acceptance testing as a guarantee of eventual confirmation.

Do not bypass financial safety through convenience functions.

Preserve repeated destination outputs as distinct outputs when the authoritative Core interface supports them.

If the pinned Core interface cannot satisfy an approved requirement, document the exact limitation and stop the affected implementation path rather than silently changing semantics.

Acceptance gate:

Controlled regtest transaction workflows with exact accounting, explicit authorization, durable submission evidence and ambiguous execution handling.

# 21. SDK3.13 — RPC-backed wallet interfaces

Implement the wallet API required by future exchange and merchant integrations.

Requirements:

A. Explicit wallet-scoped clients.

B. Wallet inventory queries.

C. Explicit wallet creation.

D. Explicit wallet loading and unloading.

E. Wallet information models.

F. Wallet capability detection.

G. Exact balance retrieval.

H. Confirmed, unconfirmed, immature and unavailable balance distinctions.

I. Standard PQ receiving-address issuance.

J. MercaWeave address issuance only when explicitly enabled and recovery-ready.

K. Wallet address information.

L. Wallet transaction history.

M. Wallet synchronization-state checks.

N. PQ recovery-state interpretation.

O. MercaWeave recovery and accounting-state interpretation.

P. Wallet readiness evaluation.

Q. Explicit locking and unlocking.

R. Applicable Core-backed backup and recovery interfaces.

S. Explicit rescan initiation and progress queries.

T. No implicit wallet creation, loading or unlocking.

U. No secret material in logs or exceptions.

V. Wallet lifecycle and financial-readiness tests.

Use authoritative Core wallet capabilities and recovery indicators.

Missing readiness evidence must not be interpreted as successful readiness.

Preserve the distinction between key recovery and complete accounting recovery.

Do not implement independent wallet storage, encryption or private-key derivation.

Backup and recovery operations must remain explicitly requested and constrained to approved local test resources during qualification.

Do not export real wallet secrets during testing.

Acceptance gate:

A functional Core-backed wallet API with conservative readiness and recovery interpretation.

# 22. SDK3.14 — Events and reorganizations

Implement polling-based event and reconciliation infrastructure.

Requirements:

A. Normalized event envelopes.

B. Explicit event source and network identity.

C. Durable event identifiers and sequence representation.

D. Blockchain polling.

E. Wallet transaction polling.

F. Configurable polling intervals and bounded backoff.

G. Event checkpoint models.

H. Replaceable checkpoint storage interface.

I. SQLite checkpoint persistence.

J. Confirmation threshold events.

K. Confirmation-loss events.

L. Common-ancestor discovery.

M. Ordered block-disconnection and connection events.

N. Bounded historical reconciliation.

O. Deep-reorganization recovery states.

P. Duplicate-event handling.

Q. Bounded event queues and delivery batches.

R. Durable acknowledgement and replay primitives.

S. Explicit subscription lifecycle.

T. At-least-once delivery semantics.

U. Synchronous and applicable asynchronous consumption interfaces.

V. ZMQ capability detection and optional transport extension boundary.

W. No automatic financial mutations from event handlers.

X. Live isolated regtest reorganization and restart tests.

Use the approved event defaults and checkpoint schema.

Preserve durable event sequence identity across restarts.

Do not claim exactly-once external delivery.

Reorganizations must support reversible confirmation states.

A deep or incomplete reconciliation must fail closed.

Implement only the event types whose required source functionality exists during SDK3. Do not fabricate exchange or merchant events before those integrations exist.

Polling is mandatory.

Actual ZMQ transport implementation and qualification are conditional on approved dependencies and runtime support. Do not block the polling foundation solely because optional ZMQ support is unavailable.

Do not implement merchant webhooks or exchange settlement logic.

Acceptance gate:

Durable polling-based event delivery with tested replay, restart, reorganization and bounded reconciliation behavior.

# 23. SDK3.15 — Integrated qualification

Qualify the completed SDK3 implementation as one integrated system.

Requirements:

A. Reproducible isolated integration-test environment.

B. Verify pinned Core binary and source references.

C. Run all sixteen historical specification validators.

D. Run all Python implementation unit tests.

E. Applicable property-based tests.

F. Applicable JSON Schema metaschema and instance validation.

G. Package installation and import-safety tests.

H. Authentication and credential-redaction tests.

I. Network mismatch and compatibility tests.

J. Malformed-response and resource-limit tests.

K. Concurrency and connection lifecycle tests.

L. Monetary and fee-accounting parity.

M. Blockchain and synchronization integration tests.

N. Standard PQ address and wallet integration tests.

O. Applicable MercaWeave wallet integration tests.

P. Transaction construction, funding, signing and broadcast tests.

Q. Transaction batching tests.

R. Ambiguous financial execution and reconciliation tests.

S. Live chain-reorganization tests.

T. Checkpoint persistence and interrupted-process recovery tests.

U. Applicable controlled local fault-injection tests.

V. Implementation coverage measurement.

W. Initial performance and resource-use baselines.

X. Dependency qualification evidence.

Y. Security finding records and regression fixes.

Z. Integrated qualification report.

Perform security testing only against authorized local fixtures and isolated regtest resources.

Do not use external production systems for fault injection or security testing.

Do not invent performance targets or claim unsupported platform qualification.

Record test counts separately for:

- Historical specification checks.
- Production implementation unit tests.
- Integration tests.
- Property-based tests.
- Schema qualification.
- Security and fault-injection tests.

Record actual evidence and limitations.

A skipped or unavailable test is not a passing test.

Unresolved critical or high-severity findings block completion.

Medium-severity findings require explicit disposition.

Unknown-severity findings require investigation.

Acceptance gate:

All mandatory SDK3 tests pass, financial safety invariants hold, and no unresolved blocking findings remain.

# 24. SDK3.16 — Final review and completion

Establish the final SDK3 implementation baseline.

Requirements:

A. Complete implementation inventory.

B. Verify all sixteen numbered subphases.

C. Verify pinned Core reference.

D. Verify historical SDK2 specification integrity.

E. Review implementation conformity with approved specifications.

F. Update requirements traceability through auditable SDK3 records.

G. Record completed and outstanding deferred requirements.

H. Perform joint Core and SDK compatibility audit.

I. Record Python and platform qualification results.

J. Review runtime and development dependencies.

K. Review licensing and attribution.

L. Review public Python interfaces.

M. Review financial safety boundaries.

N. Review security findings and dispositions.

O. Consolidate implementation regression evidence.

P. Produce developer-facing Python RPC documentation.

Q. Produce working non-production examples.

R. Produce SDK3 completion report.

S. Produce SDK3 implementation integrity manifest.

T. Produce SDK3 completion validator.

U. Perform final combined regression run.

V. Perform final staging and repository audit.

W. Present final completion evidence for owner review.

X. Commit and push authorized SDK3 implementation artifacts.

Y. Establish SDK4 readiness without beginning SDK4.

Preserve the approved SDK2 baseline as historical evidence.

Do not silently regenerate the historical SDK2 manifest to conceal changes.

Where a mutable document legitimately requires updates, preserve the historical version through its pinned commit and establish separate SDK3 evidence or an explicitly authorized revision.

The SDK3 completion manifest must have clearly defined scope and version semantics.

Do not create a validator that requires future legitimate development to preserve mutable implementation files forever.

SDK3.16 completion is not a stable SDK release.

Do not publish packages or create a v1.0.0 release tag.

The owner has pre-approved implementation and routine commits. Final official SDK3 acceptance remains an owner review checkpoint.

# 25. Testing and regression discipline

During implementation:

- Run directly relevant tests after coherent changes.
- Run adjacent tests when shared behavior changes.
- Fix one coherent defect at a time.
- Add regression coverage for discovered defects.
- Avoid mixing unrelated fixes.

At every numbered subphase boundary:

1. Run the complete currently implemented Python test suite.
2. Run all sixteen historical reference validators.
3. Verify historical SDK2 baseline integrity.
4. Verify the pinned Core reference.
5. Verify no Core tracked modifications.
6. Run `git diff --check`.
7. Inspect the actual staged diff.
8. Verify only intended files are staged.
9. Record concise implementation evidence.

Historical reference validation baseline:

- Protocol: 219.
- Monetary: 183.
- RPC transport: 150.
- RPC schema: 192.
- Blockchain: 145.
- Exchange: 197.
- Native cryptography: 171.
- Standard PQ: 157.
- MercaWeave: 95.
- Wallet recovery: 105.
- Merchant: 138.
- Events: 205.
- Language binding: 214.
- Security: 307.
- Licensing: 286.
- Specification consolidation: 1,076.

Total: 3,840 passing checks.

Expected historical failures: zero.

Use the approved SDK2 commit as the immutable historical reference.

If necessary, run historical validators against a clean temporary checkout of that exact baseline, while separately testing current implementation conformity.

Do not count historical validator success as proof that production implementation is correct.

# 26. Git discipline

The owner authorizes coherent numbered SDK3 subphase commits and pushes to the existing self-hosted SDK repository.

Use only:

`git push origin main`

Verify that origin resolves to the authorized self-hosted repository before pushing.

Do not push to GitHub or another remote.

Do not force-push.

Do not rewrite history.

Do not change branches unnecessarily.

Do not create unrelated commits.

Use commit messages such as:

- `SDK3.1: Implement Python package foundation`
- `SDK3.2: Implement network and protocol constants`
- `SDK3.3: Implement exact monetary arithmetic`
- Continue the same numbered convention through SDK3.16.

One numbered subphase should normally produce one coherent implementation commit.

Isolated production or security defects may require separate auditable fix commits.

Before committing:

- Inspect the actual diff.
- Verify relevant tests.
- Verify complete historical regression baseline.
- Verify intended staged files.
- Verify whitespace checks.
- Exclude generated caches, credentials, databases, temporary artifacts and test secrets.

After pushing:

- Verify local and remote commit equality.
- Verify clean SDK working tree.
- Verify Core remains unchanged.
- Record the completed subphase checkpoint.

Do not begin the next subphase until the current mandatory gate passes.

# 27. Progress tracking

Use the following internal SDK3 planning weights:

| Subphase | Weight |
|---|---:|
| SDK3.1 | 3% |
| SDK3.2 | 4% |
| SDK3.3 | 5% |
| SDK3.4 | 4% |
| SDK3.5 | 6% |
| SDK3.6 | 5% |
| SDK3.7 | 8% |
| SDK3.8 | 9% |
| SDK3.9 | 8% |
| SDK3.10 | 6% |
| SDK3.11 | 5% |
| SDK3.12 | 10% |
| SDK3.13 | 8% |
| SDK3.14 | 9% |
| SDK3.15 | 7% |
| SDK3.16 | 3% |

Total SDK3 weight: 100%.

SDK3 represents 10% of the overall SDK development roadmap.

Starting overall completion: 15%.

Projected overall completion after SDK3: 25%.

Count a numbered subphase as completed only after its mandatory acceptance gate and repository checkpoint pass.

These weights are planning estimates, not measured engineering effort.

# 28. Stopping conditions

Continue autonomously unless one of the following occurs:

- An approved specification contradiction.
- A pinned Core compatibility defect.
- A required Core interface is unavailable.
- A necessary unapproved dependency.
- A financial safety requirement cannot be satisfied.
- A critical or high-severity security finding.
- A mandatory test cannot be performed or passed.
- A required scope expansion.
- An unexpected repository modification.
- A Git synchronization conflict.
- Insufficient execution resources or remaining context to continue safely.

For a blocker:

1. Identify the exact numbered subphase and requirement.
2. State the relevant evidence.
3. Explain the impact.
4. State what remains unmodified or incomplete.
5. Propose the smallest safe resolution.
6. Preserve completed work and checkpoint state.

Do not silently waive acceptance requirements.

Do not repeatedly attempt speculative fixes without narrowing the diagnosed problem.

Do not ask the owner to decide routine implementation details already governed by the approved specifications.

# 29. Required concise reporting

After each completed numbered subphase, report only:

- Subphase and status.
- Principal implemented components.
- Files added or modified.
- New implementation test results.
- Historical reference checks passed/failed.
- Baseline integrity result.
- Core integrity result.
- Commit hash.
- Push and synchronization status.
- Remaining limitations or blockers.
- Cumulative SDK3 progress.

Do not reproduce complete source files in routine reports.

At final completion, provide one consolidated SDK3 report containing:

- Completed subphases.
- Implementation inventory.
- Public Python API inventory.
- Test counts by category.
- Historical regression results.
- Schema qualification results.
- Core compatibility evidence.
- Dependency and licensing evidence.
- Platform qualification status.
- Security finding dispositions.
- Remaining deferred requirements.
- Final commit and remote synchronization status.
- SDK4 readiness.
- Any deviations from approved requirements.
- Any functionality not qualified or not implemented.

Clearly distinguish verified facts from estimates and unsupported platform claims.

# 30. Final acceptance criteria

SDK3 may be presented for official completion approval only when:

- All sixteen numbered subphases are implemented within approved scope.
- The Python package is installable and importable.
- Zero mandatory third-party runtime dependencies exist.
- Network identity is explicitly verified.
- Monetary arithmetic is exact.
- RPC transport and execution safety are tested.
- Required typed blockchain, address, transaction and wallet interfaces work.
- Required Standard PQ and MercaWeave Core-backed workflows are qualified.
- Durable polling and reorganization primitives are operational.
- Mandatory financial safety invariants are satisfied.
- All mandatory implementation tests pass.
- All 3,840 historical reference checks pass.
- Historical SDK2 integrity is preserved.
- No unresolved blocking security findings remain.
- Core source and pinned reference remain unchanged.
- All authorized commits are pushed to the self-hosted repository.
- SDK working tree is clean.
- Completion evidence is accurate and auditable.

Do not declare the complete Mercatura SDK production-ready.

SDK3 completion establishes the Python RPC foundation for subsequent SDK development.

# 31. Begin execution

Begin immediately with SDK3.1.

Perform the initial read-only repository, environment, dependency and specification audit.

Then implement, test, commit and push SDK3.1.

Continue sequentially through SDK3.2, SDK3.3 and all remaining numbered SDK3 subphases without requesting routine approval.

Use the approved specifications to resolve ordinary implementation details.

Maintain efficient token usage and concise output.

Preserve checkpoint state if interrupted.

Stop after SDK3.16 and present the final consolidated completion evidence.

Do not begin SDK4.