# SDK5 completion report

Technical qualification is complete; final authoritative synchronization and the
technical acceptance receipt are recorded in [SDK5_14_ACCEPTANCE.json](SDK5_14_ACCEPTANCE.json).
Owner acceptance remains pending. STOP before SDK6.

## Completed implementation scope

libmercatura provides the reviewed development C ABI1.0 over the pinned
mldsa-native v2.0.0/834a90d backend and reviewed Core-compatible primitives.
It includes opaque seed/key ownership, explicit export, cleansing and truthful
locking policy, OS randomness without fallback, ML-DSA-65, SHA256/SHA3-384,
double/taggedSHA256, HMAC/HKDF-SHA3-384, exact domains/network-bound derivation
and Standard PQ/MercaWeave commitments. No Core daemon is needed for native use.
Explicit optional ctypes bindings preserve RPC/exchange use without the library.
SDK version remains1.0.0-dev; no independent wallet or transaction authorization
workflow, new algorithm, consensus domain, Core modification or stable release.

## Subphase and corrective commits

| Subphase | Scope | Synchronized implementation commit |
| --- | --- | --- |
| SDK5.1 | Baseline audit and preparation | b969f6635cf77cc6076be42778efcd7428ea3440 |
| SDK5.2 | Dependency vendoring and provenance | 296eb1568b1c4db52238a7ec7716528a03ad638e |
| SDK5.3 | Native build system | 789634062ead5f629ab47027c7a8337c72d201ca |
| SDK5.4 | Versioned C ABI | b3fc6fe4d91cd05bc1a27073a5368b388360a75e |
| SDK5.5 | Secure memory and handles | 0212ebed8e2e5bf2a94dfc5def666a902c9568f5 |
| SDK5.6 | Secure randomness | 155aaf333b8bb4014f0b46221010a38aa6747382 |
| SDK5.7 | ML-DSA-65 | 9a385a65cb2ab199063b8699237ae96a610f4474 |
| SDK5.8 | Hashing and key derivation | 853f2ae7f85b0280c8e974de46a51fda9a77d8af |
| SDK5.9 | Domain separation and network context | 185e4cd2402cdbf4dce297cfbf15de4dbe5fc3c0 |
| SDK5.10 | Core cryptographic interoperability | 253b1a17d29697303ad9461acbce6786b5d17452 |
| SDK5.11 | Python native bindings | c43b302b8f80e7520839d7ec3deb521cf8bf66b4 |
| SDK5.12 | Security and robustness | cd9ff5c9830e48d5068149b58d2e77a25d24d7fe |
| SDK5.13 | Packaging and documentation | ceb8d81d6c6514bb1b92de7ca1e1ed0bfe438171 |
| SDK5.14 | Final consolidation | 9449db857aaf62ea12331d1d6d92a7deaf9f306c |

Independent corrections:4cc8d19 restores Release test assertions, with actual
Release oracles rerun; cdbf11c separates upstream dependency identity from SDK
vendoring acceptance. The early KAT context-length fixture typo was corrected
before SDK5.7 acceptance; deterministic final checks passed. No unresolved native
HIGH/CRITICAL security finding was identified.

## Qualification evidence

- Native GCC11.4 Debug14 and Release14 tests; Clang14 Release13 native tests.
  The additional GCC test is the unmodified pinned Core source oracle. Clang14
  cannot compile a Core consteval header; the native library and consumers passed.
- ASan/UBSan/LeakSanitizer11 native executable/symbol tests; ASan/UBSan two Python
  reference scripts plus12 binding tests. LeakSanitizer ran outside sandbox ptrace;
  Python required ASan/C++ startup preload and separate native leak checking.
- Approved upstream deterministic public/secret-key and signature known-answer
  digests; independent hash/HMAC/HKDF reference, historical HKDF/PQH384 vectors,
  context/CompactSize/max-HKDF boundaries and malformed inputs.256 corrupted
  signatures rejected;2000 handle cycles and8x16 concurrent sign/verify operations.
  Backend OOM/other failures remain distinct from invalid signatures; RNG partial
  failure, interruptions, locking and allocation failures are qualified privately.
- Fifteen actual cryptographic Core-source interoperability cases cover Standard
  PQ/MercaWeave branches/purposes/index boundaries, public-key/derivation parity,
  both signature-verification directions, all three protocol contexts, hashes,
  nonce/commitment and rejection parity. No Core daemon, wallet, mining or mainnet
  financial test was performed or needed for these primitive tests.
- Accumulated source285 tests passed in141.477s against unchanged47 Python module
  bytes. Later focused12 diagnostics tests and the new disposable example passed;
  all286 current tests passed in the final fresh installed wheel in168.452s, with
  zero failures/errors/skips. Valid evidence is reused; no million-record benchmark
  was regenerated. These counts are distinct from Core-source cases and CTest units.
- Complete historical3840 checks in16 suites; all110 frozen hashes;139-file SDK3
  and215-file SDK4 versioned snapshots; all46 SDK4 runtime files byte-identical.
  SDK4 owner acceptance was recorded at SDK5.1. Corev1.0.4/a2e485b tracked source
  and pinned binary hashes remain unchanged. Existing Core untracked user artifacts
  were left untouched; no claim that the entire Core working tree is clean.

[Final audit](SDK5_14_FINAL_AUDIT.json), [robustness](SDK5_12_ROBUSTNESS_QUALIFICATION.json),
[Core parity](SDK5_10_CORE_PARITY.json), [historical](SDK5_14_HISTORICAL_QUALIFICATION.json)
and [fresh wheel](SDK5_14_WHEEL_QUALIFICATION.json) preserve supporting evidence.

## ABI, dependencies and packaging

The public C/C++ header,34 exact shared exports and exception/ownership/error
contract passed consumers and compile-time signature checks. Production artifacts
exclude private RNG/failure-injection/test interfaces. Static backend internals
remain unsupported implementation symbols, not additional public ABI.

110 exact approved backend code/support files and15 reviewed Core copies retain
source/modified-source hashes and applicable MIT attribution. The SHA3 subset
removes unused variants; retained SHA3-384/Keccak code is unchanged. Seven existing
pinned build/test dependencies,494 installed RECORD digests and21 license digests
were verified. Mandatory third-party Python runtime dependencies remain zero.

The exact wheel has54 entries, source/content parity and unexpected/duplicate/
modified-entry rejection. Native local installation has8 entries: shared library
and links, static archive, public header and three licenses. [Artifact checksums](SDK5_13_ARTIFACTS.json)
and [source provenance](SDK5_DEPENDENCY_PROVENANCE.json) identify qualified local
artifacts. No public package/release/tag was published; sdist qualification remains
separate. [Compatibility matrix](SDK5_COMPATIBILITY_MATRIX.json) distinguishes
Linux/GCC/Clang/CPython3.10 testing from planned Windows/macOS/ARM64 portability.

## Traceability, documentation and restrictions

All14 [technical acceptance records](SDK5_ACCEPTANCE_RECORDS.json) and54 grouped requirements map to records in
[traceability](SDK5_TRACEABILITY.json); [implementation inventory](SDK5_IMPLEMENTATION_INVENTORY.json)
records410 reviewed files. [Evidence inventory](SDK5_EVIDENCE_INVENTORY.json)
records versioned qualification/provenance records. Seven maintained integration/
build guides passed45 local-link checks and role-specific MercaWeave review.
Installed-header C and source/installed Python examples passed without disclosing
key material or distributing addresses. Native group primitives do not claim
future SDK6/SDK7 wallet, manifest, sighash or recovery workflows.

[Security review](SDK5_SECURITY_REVIEW.json) retains SDK3-BUILD-001 MEDIUM under
restricted-build controls; no builder upgrade or unrestricted distribution approval.
The [maintenance register](SDK5_MAINTENANCE_REGISTER.json) retains Core maturity,
legacy repeated-destination RPC with qualified SDK4 alternative, Core wallet-history
scalability deferral and previous resolved SDK4 findings. Joint compatibility and
SDK qualification are mandatory after any future Core correction; Core work remains
deferred until the entire SDK is complete.

[Production disposition](SDK5_PRODUCTION_READINESS.md) carries forward SDK11/SDK12
independent security, deployment, recovery, platform, artifact signing/provenance
and distribution gates. Memory protection cannot cover every host compromise or
caller-managed copy. Local testing is not certification, formal verification or an
independent cryptographic audit. No unrestricted production scalability is claimed.

SDK5 technical weighted completion:100% after final synchronization.
Revised overall SDK weighted completion:50%. SDK6 foundation is available for
separately authorized future work; SDK6 implementation has not begun. STOP for
project-owner acceptance.
