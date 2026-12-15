# Mercatura SDK Licensing and Dependency Architecture

Specification version: 1.0
Development phase: SDK2.17
Status: Approved architecture; production qualification pending.

## 1. Scope

This specification governs original SDK licensing,
inherited material, third-party dependencies,
development tooling and release distribution.

## 2. Original SDK license

Use the MIT license for original Mercatura SDK code.

Copyright (c) 2026 The Mercatura Core developers.

Apply the same licensing policy across Python,
TypeScript, Go, original native code, examples,
documentation and reference validators.

## 3. Commercial integration

Permit commercial and noncommercial integration
under the applicable license terms.

Do not impose mandatory SDK licensing fees,
transaction royalties, commercial registration
or developer fees.

Do not require independently developed proprietary
integrations to disclose their source code merely
because they use the MIT-licensed SDK.

Ordinary blockchain transaction fees are independent.

## 4. Inherited source

Maximize appropriate reuse of Mercatura Core code.

Preserve applicable original copyright notices,
license texts and attribution requirements.

Do not remove inherited Bitcoin Core attribution.

Record source paths, reference commits and local
modifications for transferred components.

## 5. Third-party licensing

Third-party components retain their applicable licenses.

The SDK's MIT license does not relicense all
third-party material under MIT.

Review individual files when licensing differs
within a component.

## 6. Preferred licenses

Prefer MIT, BSD-2-Clause, BSD-3-Clause and ISC.

Apache-2.0 and Zlib are permitted after applicable
obligations have been reviewed.

CC0 requires provenance review.

## 7. Individually reviewed licenses

MPL-2.0 and LGPL require individual review.

GPL, AGPL and proprietary dependencies require
explicit approval before adoption.

Unknown or missing licensing blocks adoption.

Evaluate actual linking, modification, distribution
and integration arrangements.

A license classification is not a legal opinion
or automatic proof of compatibility.

## 8. Minimum dependency principle

Use standard-library functionality where practical.

Adopt external dependencies only for meaningful
security, correctness, portability or maintenance
benefits.

Do not implement established cryptographic primitives
solely to avoid external dependencies.

## 9. Dependency classification

Classify dependencies by applicable roles:

RUNTIME
NATIVE
BUILD
DEVELOPMENT
TESTING
DOCUMENTATION
OPTIONAL
VENDORED

A component may have multiple roles.

Development and testing dependencies must not
unnecessarily become runtime dependencies.

## 10. RPC-only independence

RPC-only functionality must remain usable without
the shared native cryptographic library.

Native functionality is enabled through explicit
capability discovery and qualified native loading.

Do not require independent wallet encryption
dependencies for ordinary RPC-only use.

## 11. Python dependency policy

Target zero mandatory external runtime packages
for initial RPC-only functionality.

Prefer standard-library HTTP, JSON, exact monetary
arithmetic, SQLite and ctypes facilities.

Use pytest for implementation testing.

Evaluate pytest-cov, Hypothesis and jsonschema
for applicable qualification requirements.

Pin selected development and release-build versions.

## 12. TypeScript dependency policy

Prefer Node.js built-in functionality.

Use bigint for exact monetary arithmetic.

Use the Node.js test runner.

Treat the TypeScript compiler as development tooling.

Use Node-API for native integration.

Review additional addon build dependencies
before adoption.

Preserve the approved Node.js runtime baseline.

## 13. Go dependency policy

Target zero mandatory external Go modules for
initial RPC-only functionality.

Prefer standard-library HTTP, JSON, testing
and concurrency facilities.

Use cgo for native integration.

Preserve RPC-only operation without cgo.

A qualified external storage dependency may be
necessary for SQLite-backed functionality.

## 14. Shared native library

Use libmercatura for shared native cryptography.

Do not duplicate consensus-sensitive cryptographic
implementations across language bindings.

Preserve the approved C ABI and capability model.

## 15. ML-DSA baseline

Use mldsa-native version 2.0.0.

Pinned upstream commit:

834a90d5e846ffa1e1611bd24e160bb2e9b86d35

Use the approved ML-DSA-65 core-only integration.

Vendor the approved source during SDK5.

Do not introduce the mldsa-native randombytes API.

The locally inspected library license permits
Apache-2.0 OR ISC OR MIT for applicable files.

Select MIT where permitted.

Verify file-level terms, source identity,
provenance and required notices before import.

## 16. Core cryptographic reuse

Prioritize qualified Core implementations for:

- SHA3-384 and SHA-256.
- HMAC and HKDF.
- Standard PQ derivation and authorization.
- MercaWeave authorization.
- Applicable serialization and encoding.
- Secure memory cleansing.

Preserve source provenance and attribution.

## 17. Wallet encryption dependencies

Retain Argon2id and XChaCha20-Poly1305.

Evaluate libsodium as the preferred candidate.

The installed development version is 1.0.18.

This is an observation, not a production version pin.

Require license, provenance, maintenance,
platform and API suitability review.

Do not adopt libsodium until explicitly approved.

## 18. Operating-system randomness

Use approved operating-system secure randomness.

Linux: getrandom.
Windows: BCryptGenRandom.
macOS: SecRandomCopyBytes.

Do not add a general-purpose randomness dependency
solely to replace these interfaces.

## 19. Native build architecture

Retain CMake and C++20.

Qualify GCC, Clang and MSVC where applicable.

Avoid unnecessary general-purpose native frameworks.

## 20. Exact source pinning

Pin imported source to an exact upstream commit
or a verified release artifact.

Record applicable component version, source,
commit, artifact checksum and licensing.

Moving branch names are not production source pins.

A version label alone does not establish source
identity or artifact integrity.

## 21. Dependency records

Maintain component-level records covering:

- Name and version.
- Source location.
- Exact source identity.
- Applicable license expression.
- Dependency roles.
- Integration purpose.
- Local modifications.
- Supported platforms.
- Qualification status.
- Evidence references.

Unselected candidates may lack exact version pins.

Production dependencies must not.

## 22. Dependency locking

Use ecosystem-appropriate release-build locking.

Python: pinned build and development requirements.

TypeScript: package-lock.json.

Go: go.mod and go.sum where applicable.

Native: exact source manifest and checksums.

Build environments: recorded toolchain versions.

Published compatibility ranges do not replace
the exact dependency set used for qualification.

## 23. Provenance

Prefer official upstream sources.

Verify source and artifact identity before adoption.

Record applicable authenticated release evidence.

A locally recorded commit is not independent
verification of upstream authenticity.

## 24. Vendoring

Keep imported upstream code distinguishable
from Mercatura-specific adaptations.

Record local patches independently.

Preserve upstream notices and license files.

Do not silently modify cryptographic implementations.

## 25. Dependency updates

Review dependency changes for licensing, security,
compatibility and regression impact.

Do not automatically adopt new production versions.

Requalify affected components and packages.

## 26. Vulnerability review

Review known dependency security issues during
implementation checkpoints and release qualification.

Apply SDK2.16 severity and disposition rules.

Unresolved critical, high and unknown-severity
security findings block the affected release.

## 27. Offline builds

Target offline-capable native builds after approved
sources and toolchains have been obtained.

Do not download cryptographic source during
ordinary compilation.

Runtime functionality must not depend on
package registries being available.

## 28. Reproducible builds

Target reproducible release artifacts where supported.

Record source commits, dependency identities,
build flags and compiler versions.

Do not claim byte-for-byte reproducibility until
independently demonstrated.

## 29. Software bill of materials

Generate an SPDX JSON SBOM for production releases.

Include applicable direct, transitive, bundled,
native and vendored dependencies.

Record the selected SPDX format version during
release tooling implementation.

## 30. Third-party notices

Maintain THIRD_PARTY_NOTICES.md.

Include applicable license texts and notices in
distributed source and binary packages.

Review package contents rather than assuming
repository-level attribution is sufficient.

## 31. Release integrity

Publish SHA-256 checksums for release artifacts.

Establish authenticated release signing and
provenance verification before production release.

Exact signing infrastructure is deferred to SDK12.

Checksums alone do not authenticate publishers.

## 32. Distribution independence

The self-hosted Git server is authoritative.

Package registries are distribution channels.

Do not create a GitHub mirror without approval.

Do not automatically publish production packages.

## 33. Dependency approval

Document purpose, alternatives, maintenance,
licensing, security and integration costs.

Require explicit approval for significant new
production dependencies.

Approval and implementation qualification
are separate decisions.

## 34. Dependency lifecycle

Use the following states:

PROPOSED
UNDER_REVIEW
APPROVED
QUALIFIED
RESTRICTED
REJECTED
RETIRED

RESTRICTED requires documented permitted scope.

REJECTED and RETIRED are not eligible for
new production adoption.

## 35. Dependency removal

Remove obsolete or unnecessary dependencies.

Review remaining transitive dependencies
and distributed package contents.

Preserve historical attribution where required.

## 36. Joint Core and SDK audit

Preserve the mandatory joint compatibility audit.

Review shared cryptography, serialization,
consensus-sensitive behavior and RPC changes.

Record compatible Core and SDK versions.

Change SDK versions only when necessary.

## 37. Production dependency eligibility

Require all applicable conditions:

- Explicit adoption approval.
- Known and reviewed licensing.
- Exact source identity.
- Verified provenance.
- Complete required attribution.
- Acceptable security disposition.
- Applicable implementation qualification.
- Qualified platform and distribution scope.

Missing, unknown or invalid requirements block
the affected production release.

## 38. Restricted qualification

A restricted dependency may be used only within
its documented and approved scope.

Restrictions cannot waive mandatory security,
licensing or provenance requirements.

## 39. Permanent regression coverage

Maintain reference checks for:

- License policy classification.
- Dependency registry consistency.
- Exact source pinning.
- Lifecycle states.
- Attribution completeness.
- Production release eligibility.
- Restricted qualification.

Automated reference checks do not establish
actual legal compliance or dependency security.

## 40. Observed development environment

Python: 3.10.12.
pip: 22.0.2.
Node.js: 20.20.1.
npm: 10.8.2.
CMake: 3.31.10.
pkg-config: 0.29.2.
libsodium development package: 1.0.18.

Go was not installed.

Preserve the previously approved implementation
runtime requirements.

Do not treat installed tool versions as
automatically qualified release baselines.

## 41. Observed source inventory

Core tracked licensing files: 11.

Core tracked ML-DSA-related files: 118.

SDK native third-party tracked files: one placeholder.

No native third-party implementation had been
imported at the discovery checkpoint.

## 42. Qualification boundaries

SDK2.17 establishes policy and reference behavior.

Actual dependency adoption, source verification,
file-level licensing review, SBOM generation,
reproducibility and package qualification remain
implementation and release requirements.

No dependency is production-qualified solely
because its policy record passes a validator.
