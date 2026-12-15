# Mercatura SDK Native Cryptography Specification

Specification version: 1.0
Schema version: 1
SDK release target: 1.0.0
Core reference version: 1.0.4
Core reference commit: a2e485bfa85c621a9dbace3e6a587544ac3fafdd

Status: Approved architecture; implementation qualification pending.

## 1. Purpose

Provide one authoritative native cryptographic implementation
for independent Mercatura applications and SDK language bindings.

Native cryptographic operations shall not require a running
Mercatura Core node.

## 2. Authoritative references

- SDK_ARCHITECTURE.md
- SDK_REPOSITORY_ARCHITECTURE.md
- SDK_PROTOCOL_SPECIFICATION.md
- SDK_MONETARY_SPECIFICATION.md
- SDK_RPC_SCHEMA_SPECIFICATION.md
- SDK_BLOCKCHAIN_SPECIFICATION.md
- SDK_ERROR_CODES.json
- PROTOCOL_CONSTANTS.json
- CORE_COMPATIBILITY_BASELINE.json
- CORE_SDK_RELEASE_POLICY.md

Mercatura Core remains authoritative for consensus behavior.

## 3. Native architecture

The native library shall be named libmercatura.

Use C++20 internally and expose a portable C-compatible ABI.

The public header shall be:

mercatura/mercatura.h

Public C functions shall use the mca_ prefix.

Internal C++ implementation shall use the namespace:

mercatura::sdk

## 4. Independence from Core

The native library shall not require:

- A running Mercatura Core daemon.
- A Core wallet database.
- Blockchain storage.
- Peer-to-peer networking.
- Mining infrastructure.
- Qt.
- RPC connectivity.

RPC-only SDK installations shall not require the native library.

## 5. Core implementation reuse

Maximize reuse of suitable audited Core cryptographic components.

Reuse shall preserve protocol behavior and applicable licensing.

Prefer transferable production implementations over independent
rewrites of established cryptographic algorithms.

The standalone Core MercaWeave build shall be examined as an
architectural reference.

## 6. ML-DSA-65 dependency

Use the pinned mldsa-native implementation identified in SDK1.

Version: v2.0.0
Reference commit: 834a90d5e846ffa1e1611bd24e160bb2e9b86d35

Use parameter set 65 and the core-only API configuration.

Preserve explicit caller-supplied signing randomness internally.

Do not introduce the mldsa-native randombytes dependency.

## 7. ML-DSA-65 dimensions

Key generation seed: 32 bytes.
Public key: 1952 bytes.
Expanded secret key: 4032 bytes.
Signature: 3309 bytes.
Signing randomness: 32 bytes.
Maximum context length: 255 bytes.

All fixed-length cryptographic inputs shall be validated before
passing them to the underlying implementation.

## 8. Cryptographic primitives

The initial native library shall support:

- ML-DSA-65.
- SHA3-384.
- SHA-256.
- HMAC-SHA3-384.
- HKDF-SHA3-384.
- Double SHA-256.
- Tagged SHA-256.

Do not introduce unnecessary alternative signature algorithms.

Existing Mercatura protocol constructions shall remain unchanged.

## 9. Secure randomness

Production cryptographic randomness shall originate from the
operating system cryptographically secure random generator.

Linux backend: getrandom.
Windows backend: BCryptGenRandom.
macOS backend: SecRandomCopyBytes.

Handle incomplete reads and interruptions according to the
applicable operating system API contract.

Randomness failure shall propagate explicitly.

No insecure fallback is permitted.

## 10. Randomness failure

If required secure randomness cannot be obtained:

- Key generation shall fail.
- Production signing shall fail.
- No incomplete result shall be reported as successful.
- Sensitive temporary buffers shall be cleansed.

A caller shall not be permitted to bypass production randomness
requirements through an ordinary signing option.

## 11. Independent key generation

Support secure random key generation and deterministic key
generation from an exact 32-byte seed.

Deterministic key generation shall preserve byte-level parity
with the pinned Core implementation.

Master seeds, child seeds, expanded secret keys, and public
keys shall be represented as distinct semantic types.

## 12. Standard PQ derivation

Preserve the existing private-only Standard PQ derivation.

Use HKDF-SHA3-384 and the established network-bound derivation
domains, account, branch, and index encoding.

Do not substitute BIP32 or classical elliptic-curve derivation.

The complete Standard PQ contract shall be specified in SDK2.10.

## 13. MercaWeave derivation

Preserve the existing MercaWeave master derivation, group-key
derivation, and address-nonce derivation.

Network genesis identity and applicable account, purpose, group,
and address indexes shall remain explicit.

The complete MercaWeave contract shall be specified in SDK2.11.

## 14. Production signing

Normal production signing shall use 32 bytes of fresh secure
randomness per signature.

Preserve the exact message and ML-DSA context required by the
applicable Mercatura authorization protocol.

Do not silently replace randomized signing with deterministic
signing after a randomness failure.

## 15. Deterministic test signing

Deterministic zero-randomness signing is permitted for permanent
test vectors and reproducible cryptographic qualification.

Test-only signing entry points shall not be exported through
the ordinary production ABI.

Test configuration shall be explicitly distinguishable from
production configuration.

## 16. Signature verification

Distinguish the following verification outcomes:

- VALID.
- INVALID_SIGNATURE.
- INVALID_INPUT.
- INTERNAL_FAILURE.

A cryptographically invalid signature is distinct from an
internal inability to perform verification.

No invalid or incomplete verification result shall be treated
as successful.

## 17. Verification boundaries

Successful signature verification establishes only the applicable
cryptographic verification result.

It does not establish:

- Transaction consensus validity.
- Input availability.
- Wallet ownership.
- Transaction policy acceptance.
- Confirmation.
- Spendability.

Higher-level transaction validation shall require its own
authoritative inputs and protocol checks.

## 18. Domain separation

Preserve the following existing Mercatura domains:

Mercatura/PQWalletMaster/v1
Mercatura/MLDSA65Key/v1
Mercatura/PQKeyCommitment/v1
Mercatura/PQAuth/v1
Mercatura/PQGroupWalletMaster/v1
Mercatura/PQGroupMLDSA65Key/v1
Mercatura/PQGroupAddrNonce/v1
Mercatura/PQGroupKey/v1
Mercatura/PQGroupAuth/v1
Mercatura/PQGroupMonitoring/v1

Preserve exact component subdomains and their byte encodings.

A domain registry does not imply that all listed domains use
the same cryptographic construction.

## 19. Network binding

Supply network genesis identity explicitly where required.

Preserve canonical raw genesis serialization.

Do not substitute displayed hexadecimal byte order for
canonical serialized bytes.

No mutable global network selection shall control cryptographic
operations.

## 20. Secret-memory management

Minimize sensitive buffer lifetimes and unnecessary copies.

Cleanse native buffers containing:

- Master seeds.
- Child seeds.
- Expanded secret keys.
- Signing randomness.
- Sensitive derivation intermediates.

Cleansing shall use a mechanism that cannot be removed by
ordinary compiler dead-store elimination.

## 21. Protected memory

Use operating system memory-locking facilities where practical.

Memory locking is best-effort by default.

If a caller explicitly requires locked memory and locking
cannot be established, the affected operation shall fail.

Do not claim that memory locking prevents all forms of secret
exposure.

## 22. Managed-language limitations

Prefer native handles over repeated private-key byte transfers.

Python, JavaScript, and Go runtime behavior may create copies
outside direct native-library control.

Do not claim guaranteed erasure of managed-language secrets.

Explicit secret export shall be distinguishable from ordinary
key operations.

## 23. Native handles

Proposed opaque handle types:

mca_secret_key_t
mca_public_key_t
mca_master_seed_t

Handle internals shall not form part of the public ABI.

Handles shall have documented creation, ownership, lifetime,
thread-safety, and destruction requirements.

## 24. Stable C ABI

Use a versioned C ABI with explicit buffer lengths and
fixed-width integer types where applicable.

Use size_t for platform-native buffer sizes where appropriate.

Do not expose C++ classes, exceptions, standard-library
containers, or compiler-dependent object layouts.

No C++ exception shall cross the C ABI boundary.

## 25. Proposed public functions

Initial proposed interface names:

mca_get_abi_version
mca_get_library_version
mca_get_capabilities
mca_random_bytes
mca_mldsa65_keypair_generate
mca_mldsa65_keypair_from_seed
mca_mldsa65_sign
mca_mldsa65_verify
mca_secret_key_destroy
mca_public_key_destroy
mca_master_seed_destroy

These names do not establish final function signatures.

Exact signatures shall be reviewed before SDK5 implementation.

## 26. Buffer validation

Every ABI function shall document applicable:

- Required input lengths.
- Output buffer capacities.
- Null pointer rules.
- Buffer overlap restrictions.
- Ownership.
- Failure behavior.

Insufficient output capacity shall not result in a partial
successful cryptographic result.

## 27. Memory ownership

Caller-provided input and output buffers remain caller-owned.

Library-created objects shall be released through the
corresponding library functions.

Do not require a caller to release library allocations through
an unrelated runtime allocator.

Secret-handle destruction shall cleanse owned sensitive memory.

## 28. Thread safety

Support concurrent independent cryptographic operations.

Avoid mutable global wallet or network state.

Document synchronization requirements for shared handles.

Handle destruction shall not race with operations using the
same handle.

The initial ABI shall not promise safe use of destroyed handles.

## 29. Error handling

Preserve the shared SDK error registry.

Native failures shall map to stable SDK error identifiers.

Error reporting shall distinguish invalid input, invalid
signatures, randomness failure, and internal failure.

Error messages shall not contain sensitive cryptographic
material.

## 30. Build architecture

Use CMake.

Support shared and static native library targets.

Shared library names:

Linux: libmercatura.so
Windows: mercatura.dll
macOS: libmercatura.dylib

Use portable compiler settings as the baseline.

## 31. Architecture-specific optimization

Optional optimized implementations may be used only when they
preserve exact protocol behavior.

Do not make machine-specific instruction sets mandatory for
ordinary portable release builds.

Optimized and portable implementations shall undergo parity
testing.

## 32. Platform qualification

Primary development and release targets:

- Linux x86-64.
- Windows x86-64.
- macOS ARM64.

Additional compatibility targets:

- macOS x86-64.
- Linux ARM64.

Windows ARM64 remains a future qualification target.

No platform shall be described as qualified without applicable
build and test evidence.

## 33. Python integration

Use ctypes initially for Python native-library integration.

The binding shall verify native ABI compatibility before
performing cryptographic operations.

Secret handles shall remain opaque.

RPC-only Python functionality shall remain independently usable.

## 34. TypeScript integration

Use a Node-API native addon for the initial TypeScript and
Node.js native binding.

The addon shall preserve the shared native implementation
and ABI contracts.

Browser WebAssembly is a future optional target.

## 35. Go integration

Use cgo for the initial Go native binding.

Respect cgo pointer and memory-lifetime restrictions.

RPC-only Go functionality shall remain usable without requiring
native cryptographic operations.

## 36. Dependency provenance

Vendor the approved mldsa-native source during SDK5.

Record upstream version, commit, source origin, applicable
licenses, source hashes, and any local modifications.

Verify the vendored source against the pinned upstream source.

Do not silently upgrade cryptographic dependencies.

No runtime dependency downloading is permitted.

## 37. Cryptographic parity

Require byte-level Core parity for deterministic operations.

Randomized signatures need not be byte-identical.

They shall verify correctly using the applicable independent
and Core verification implementations.

Reference tests shall distinguish architecture contracts from
executed native cryptographic qualification.

## 38. Permanent cryptographic tests

Native implementation qualification shall include:

- ML-DSA-65 deterministic key generation.
- Deterministic signature vectors.
- Randomized signature verification.
- SHA-256 and SHA3-384 known-answer tests.
- HMAC and HKDF known-answer tests.
- Standard PQ and MercaWeave derivation.
- Address commitments.
- Authorization digests.
- Network and domain binding.
- Invalid lengths and malformed inputs.
- Corrupted signatures.

## 39. Security qualification

Require applicable GCC, Clang, and MSVC builds.

Perform sanitizer testing where supported, fuzzing, malformed
input testing, concurrency testing, and dependency review.

Preserve upstream constant-time protections.

Investigate secret-dependent behavior introduced by wrappers.

Passing known-answer tests does not establish complete
cryptographic security.

## 40. Release compatibility

Apply the mandatory joint Core and SDK compatibility audit.

Cryptographic dependency changes, derivation changes,
authorization changes, and network parameter changes shall
trigger explicit compatibility impact assessment.

Native ABI compatibility shall be independently versioned
from the SDK release version.

## 41. Acceptance criteria

SDK2.9 requires:

- Formal native cryptography specification.
- Machine-readable cryptographic constants.
- Native ABI contract.
- Dependency baseline.
- Permanent architecture reference vectors.
- Executable reference validator.
- Applicable pinned Core source checks.
- Existing regression checks.
- Unchanged Core reference.
- Clean staging audit.
- Commit and push to the self-hosted repository.

This specification does not establish production readiness.

Actual native implementation and cryptographic qualification
remain scheduled for SDK5.
