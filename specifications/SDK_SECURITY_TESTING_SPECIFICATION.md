# Mercatura SDK Security and Testing Architecture

Specification version: 1.0
Development phase: SDK2.16
Status: Approved architecture; implementation qualification pending.
Core reference: CORE_REFERENCE_COMMIT

## 1. Scope

Apply security requirements throughout SDK development.

This specification governs Python, TypeScript, Go,
native cryptography, wallet recovery, RPC integration,
exchange operations, merchant payments and events.

SDK11 provides comprehensive final qualification.

Earlier implementation phases must independently
satisfy their applicable security checkpoints.

## 2. Security by design

Security is a mandatory implementation requirement.

Do not defer known security defects until SDK11.

Security-sensitive behavior requires documented
invariants, explicit failure behavior and regression tests.

## 3. Inherited security

Maximize reuse of qualified Mercatura Core components.

Preserve applicable Bitcoin Core-derived security
mechanisms when compatible with Mercatura.

Do not assume inherited behavior is automatically
appropriate for Mercatura.

Avoid unnecessary cryptographic and consensus duplication.

## 4. Threat model

Account for:

- Private-key compromise.
- Unauthorized signing.
- Incorrect transaction authorization.
- Compromised RPC endpoints.
- Malformed external data.
- Duplicate financial operations.
- Blockchain reorganizations.
- Wallet recovery failures.
- Resource exhaustion.
- Dependency compromise.
- Native memory defects.
- Cross-language inconsistencies.
- Incorrect network selection.
- Incomplete or stale accounting.

Document relevant assumptions and residual risks.

## 5. Trust boundaries

Distinguish:

- Trusted application configuration.
- Local wallet storage.
- Native cryptographic libraries.
- Remote RPC servers.
- External payment notifications.
- Blockchain and mempool data.
- Package distribution infrastructure.

Authenticated RPC transport does not independently
establish blockchain correctness.

Do not treat external notification payloads as
authoritative financial settlement evidence.

## 6. Fail-closed behavior

Security-critical requirements must be explicitly satisfied.

Missing, unknown, incompatible or invalid requirements
must prevent the affected sensitive operation.

Read-only diagnostics should remain available
where doing so is safe.

Do not silently substitute weaker security mechanisms.

## 7. Least privilege

Provide only necessary permissions and secrets.

Separate monitoring, transaction construction,
spending authorization and administrative operations.

Monitoring applications must not require spending keys.

Use wallet separation, RPC permissions and
application-level authorization together.

## 8. Approved cryptography

Transaction authorization: ML-DSA-65.

PQ authorization hashing: SHA3-384.

Deterministic key derivation: HKDF-SHA3-384.

Public-key commitments: domain-separated SHA-256.

Independent wallet password derivation: Argon2id.

Independent wallet encryption: XChaCha20-Poly1305.

Webhook authentication: HMAC-SHA3-384.

Exact serialization and domain separation remain
governed by the relevant existing specifications.

Do not introduce unapproved cryptographic substitutes.

## 9. Secure randomness

Use qualified operating-system secure randomness.

Required randomness failures must prevent signing
and other affected cryptographic operations.

Deterministic test randomness must remain restricted
to reproducible testing.

Production interfaces must not silently fall back
to deterministic test signing.

## 10. Secret lifecycle

Minimize secret copies and lifetimes.

Prefer opaque native secret handles.

Use explicit destruction and best-effort cleansing.

Do not claim guaranteed managed-language memory erasure.

Do not include secrets in logs or exceptions.

## 11. Wallet encryption

Use authenticated encryption.

Require unique encryption nonces under each key.

Use securely generated salts.

Bound externally supplied password-derivation parameters.

Exact Argon2id parameters, encrypted storage envelopes
and associated-data encoding require implementation review.

Do not expose unauthenticated decrypted wallet contents.

## 12. Recovery security

Verify applicable:

- Network identity.
- Backup integrity.
- Ownership authentication.
- Issuance reconciliation.
- Grouped authorization records.
- Scan completeness.
- Accounting completeness.
- Signing availability.

Successful key import alone does not establish
financial readiness.

Preserve the existing recovery specification.

## 13. Transaction authorization

Separate construction, funding, signing, verification
and broadcasting.

Require explicit spending authorization.

Verify intended recipients, amounts, fees, network
and applicable authorization context.

Do not treat partial authorization as complete.

Do not broadcast a transaction merely because
its serialization succeeds.

## 14. RPC security

Reuse the approved RPC transport specification.

Require explicit network and wallet scope.

Use authenticated connections and protected
remote transport.

Preserve timeout, cancellation and retry semantics.

Never expose credentials in ordinary diagnostics.

## 15. Input validation

Treat externally supplied data as untrusted.

Validate applicable:

- Encodings and lengths.
- Numeric bounds.
- Monetary representations.
- Network identifiers.
- Transaction structures.
- Authorization structures.
- Schema constraints.
- Semantic requirements.

Structural validity does not establish ownership,
cryptographic validity or financial readiness.

## 16. Resource limits

Bound applicable request and response sizes,
parsing depth, queues, concurrency and allocations.

Reuse the limits defined in existing specifications.

Reject unsupported or excessive inputs before
unnecessary expensive processing.

Document method-specific resource requirements.

## 17. Financial operation safety

Use durable operation identities and journals.

Persist applicable operation state before submission.

Do not automatically recreate or resubmit financial
operations with ambiguous execution outcomes.

Require reconciliation before further dependent actions.

Preserve the existing exchange and merchant contracts.

## 18. Reorganization safety

Reuse the event and confirmation specification.

Confirmed transactions may become unconfirmed.

Settlement and credit eligibility must be reversible
when authoritative active-chain information changes.

Require reconciliation when relevant history
cannot be established.

## 19. Logging and diagnostics

Use structured and configurable diagnostics.

Ordinary logs must exclude:

- Private keys.
- Master seeds.
- Recovery secrets.
- Wallet passwords.
- RPC credentials.
- Authentication headers.
- Webhook secrets.
- Unredacted sensitive wallet records.
- Sensitive transaction and PSBT payloads.

Controlled diagnostics require explicit authorization
and appropriate data protection.

Authorization does not permit logging private keys
or other authentication secrets.

## 20. Layered testing

Maintain the following testing layers:

1. Permanent reference vectors.
2. Unit tests.
3. Security and failure-path tests.
4. Core integration tests.
5. Cross-language interoperability.
6. Platform and package qualification.
7. Release qualification.

Passing one layer does not establish completion
of subsequent layers.

## 21. Permanent reference vectors

Retain existing reference vectors.

Add permanent regression vectors for newly discovered
defects and applicable protocol behavior.

Do not silently rewrite established expected results
to accommodate incorrect implementations.

Corrections to erroneous vectors require documented
evidence and explicit review.

## 22. Unit testing

Test normal behavior, boundary conditions,
invalid inputs and expected failures.

Prefer deterministic and independently established
expected results.

Distinguish reference-model checks from execution
of actual production implementations.

## 23. Core integration testing

Use the pinned Mercatura Core reference as the
primary applicable RPC and blockchain behavioral oracle.

Record source and runtime provenance.

Do not infer runtime behavior solely from source markers.

Core parity does not independently establish that
either implementation is free from defects.

## 24. Isolated regtest testing

Use isolated regtest environments.

Verify network identity before integration operations.

Do not use production credentials or customer funds.

Use controlled fixtures for transaction processing,
wallet recovery, confirmations and reorganizations.

Do not modify existing production node data.

## 25. Public testnet qualification

Use public testnet for appropriate network integration.

Use dedicated test credentials and test funds.

Testnet supplements deterministic local testing.

Automated mainnet financial testing is not authorized.

## 26. Property-based testing

Test applicable invariants including:

- Conservation of transaction value.
- Exact monetary arithmetic.
- Serialization round trips.
- Monotonic issuance indexes.
- Deterministic key derivation.
- Consistent authorization verification.
- Idempotent accounting transitions.

Record reproducible failing cases.

## 27. Local fuzz testing

Use isolated local testing of SDK-owned components.

Prioritize parsers, serialization boundaries,
recovery formats and native buffer handling.

Apply bounded execution and resource limits.

Confirmed defects require permanent regression tests.

No third-party production systems are test targets.

## 28. Native sanitizer testing

Require applicable qualification with:

- AddressSanitizer.
- UndefinedBehaviorSanitizer.
- ThreadSanitizer.
- LeakSanitizer.

Use separate build configurations where necessary.

Unsupported combinations must be explicitly documented.

Do not count unsupported or skipped configurations
as successfully executed tests.

## 29. Concurrency testing

Verify concurrent independent operations.

Test applicable wallet issuance coordination,
financial reservations, event subscribers and
native resource lifetimes.

Test cancellation and shutdown.

Do not destroy resources while active operations
still require them.

## 30. Fault-injection testing

Use controlled local failure simulations.

Cover unavailable services, interrupted requests,
storage failures, randomness failures and
incomplete journal operations.

Verify that failure cannot silently become
successful financial execution.

## 31. Crash recovery testing

Use actual temporary database files for applicable
durability qualification.

Test controlled process interruption and restart.

Verify journal integrity, duplicate prevention,
operation reconciliation and recovery completeness.

In-memory simulations alone are insufficient
for production durability qualification.

## 32. Cross-language parity

Use shared reference vectors across Python,
TypeScript and Go.

Require deterministic protocol operations to
produce identical canonical results.

Randomized signatures need not be byte-identical,
but must verify interoperably.

## 33. Platform qualification

Primary platforms:

- Linux x86-64.
- Windows x86-64.
- macOS ARM64.

Compatibility platforms:

- Linux ARM64.
- macOS x86-64.

Future platform:

- Windows ARM64.

Do not claim platform support without applicable
qualification evidence.

## 34. Compiler qualification

Qualify GCC, Clang and MSVC where applicable.

Require deterministic protocol results across
supported compiler configurations.

Record compiler versions and relevant build options.

## 35. Package installation testing

Test clean installation, import, capability discovery,
native loading and package removal.

Verify RPC-only functionality without native
cryptographic dependencies.

Record exact package and runtime versions.

## 36. Performance testing

Establish reproducible performance baselines.

Measure applicable signing, verification, transaction
processing, event throughput, memory consumption
and concurrent RPC behavior.

Correctness and security take priority over speed.

Numerical performance targets require measured evidence.

## 37. Testing frameworks

Specification validation: Python standard library.

Python implementation: pytest.

TypeScript implementation: Node.js test runner.

Go implementation: standard testing package.

Native implementation: CTest and focused executables.

Integration: isolated Mercatura Core regtest.

Cross-language parity: shared JSON and binary vectors.

Native fuzzing: qualified local libFuzzer harnesses.

Exact dependency versions require dependency review.

## 38. Coverage requirements

Every documented security-critical invariant requires
applicable positive and negative tests.

Coverage reports identify untested behavior.

Aggregate line coverage alone does not establish security.

Do not introduce arbitrary coverage percentages
as substitutes for meaningful qualification.

## 39. Security severity classification

CRITICAL:
Potential fund loss, key compromise or unauthorized signing.

HIGH:
Significant security or financial integrity failure.

MEDIUM:
Limited security or operational risk.

LOW:
Minor security or hardening concern.

INFORMATIONAL:
Improvement or observation.

UNKNOWN:
Insufficient investigation to classify reliably.

Unknown severity must not be automatically downgraded.

## 40. Finding disposition

Unresolved critical and high findings block release.

Medium findings require explicit disposition.

Low and informational findings must be documented
and tracked as appropriate.

Unknown severity requires investigation before release.

A resolved finding requires applicable verification
and regression evidence.

Do not close findings merely because a proposed
fix has been written.

## 41. Regression and commit discipline

Use one coherent fix per isolated production
or security defect.

Run directly relevant regression tests and
adjacent validation before committing.

Keep unrelated changes separate.

Completed specification subphases may use
coordinated group-level commits.

## 42. Security audit checkpoints

Require applicable security review at the end
of every numbered implementation phase.

SDK11 provides comprehensive final qualification.

Review native cryptography, wallet storage,
financial operations, dependencies, packaging
and cross-language interoperability.

Independent external security review is recommended
before substantial production custody use.

## 43. Vulnerability disclosure

Establish a responsible private reporting process.

Restrict access to sensitive unresolved findings.

Coordinate investigation, remediation and
appropriate disclosure.

Reporting contacts and operational procedures
must be finalized before public release.

## 44. Release qualification gates

Require all applicable mandatory gates:

- Joint Core and SDK compatibility audit.
- Permanent reference vectors.
- Unit and integration testing.
- Cryptographic interoperability.
- Wallet recovery and financial safety.
- Applicable native sanitizer testing.
- Cross-language parity.
- Platform and package qualification.
- Dependency and license review.
- Security defect disposition.
- Release provenance and integrity verification.

A failed, unknown or unexecuted mandatory gate
must prevent the affected release qualification.

A gate may be not applicable only with documented
scope justification and explicit review.

## 45. Qualification evidence

Record applicable:

- SDK and Core versions.
- Source commits.
- Platform and architecture.
- Compiler and runtime versions.
- Test suite identity.
- Test execution results.
- Evidence references.
- Qualification restrictions.

Use explicit qualification states:

NOT_TESTED
IN_PROGRESS
QUALIFIED
QUALIFIED_WITH_RESTRICTIONS
INCOMPATIBLE

## 46. Test result accounting

Distinguish:

PASSED
FAILED
SKIPPED
NOT_RUN
NOT_APPLICABLE

Skipped and unexecuted tests must not be counted
as passed.

Not-applicable results require documented justification.

A restricted qualification cannot waive a mandatory
security requirement within its claimed scope.

## 47. Observed development environment

Linux x86-64.

Python 3.10.12.

GCC and G++ 11.4.0.

Clang and Clang++ 14.0.0.

CMake and CTest 3.31.10.

Ninja 1.10.1.

GNU Make 4.3.

gcov 11.4.0.

pytest, pytest-cov, Hypothesis, jsonschema,
coverage, Valgrind and llvm-cov were not installed.

Install additional tools during applicable
implementation phases.

## 48. Existing Core infrastructure

The SDK2.16 source inventory observed:

- 643 tracked files under src/test/.
- 462 tracked files under test/functional/.
- 151 tracked files under src/test/fuzz/.
- 38 tracked files under src/wallet/test/.
- 48 tracked files under ci/.

These are overlapping source file inventories,
not executed test counts.

Existing Core CMake sanitizer and fuzz support
shall be evaluated for transferable reuse.

## 49. Qualification boundaries

SDK2.16 establishes architecture and reference behavior.

It does not establish actual native memory safety,
cryptographic security, crash durability, fuzz coverage,
production platform support or independent audit completion.

No production security claim may rely solely on
specification validator results.

Apply the mandatory joint Core and SDK compatibility
audit before applicable releases.
