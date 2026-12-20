# SDK11 qualification completion

SDK11 is qualified under the owner-approved scope. After authoritative synchronization,
SDK11 accounts for 100% of its phase and brings overall accepted development progress
to 96%. The [completion receipt](SDK11_COMPLETION_RECEIPT.json) identifies the
verified qualification commits. The SDK remains `1.0.0-dev` and Core remains pinned to `1.0.4` at
`a2e485bfa85c621a9dbace3e6a587544ac3fafdd`.

The Python RPC transport enforces the total deadline on established sockets
while retaining the TLS wrapper and the original execution classification. The
isolated wheel, synthetic transport fixtures and the pinned Core regtest check
verified the correction. The owner retains the operating system resolver and
application-provided credentials as deployment considerations.
[RPC qualification](SDK11_7_QUALIFICATION.json) · [Final TLS regression](SDK11_7_TLS_REQUALIFICATION.json)

## Qualification results

- Go executed 1,122 unique source cases, 1,122 race cases and 819 cases in a copied cgo-disabled module. Isolated external consumers passed with and without cgo.
- Python ran 800 source and 800 isolated-wheel executions covering 794 distinct cases. The final TLS refinement passed 22 focused checks in each mode.
- TypeScript qualification retained 525 distinct cases across 1,050 source and 2,100 installed ESM/CJS executions after input and log verification. Current checks ran on both pinned Node versions and passed four isolated package consumers.
- Native Linux qualification covered all 11 installed entries and 48 dynamic exports. The accepted installation reproduced exactly with its original source prefix. Two independently rebuilt installations also matched with a fixed source prefix. Release, sanitizer and installed C consumer results are recorded separately.
- The integrity check ran all 3,840 historical validator checks and verified the 110 frozen hashes. It retained 617 SDK10 evidence files and excluded the three disclosed derived summaries with mismatching digests.

[Consolidated qualification](SDK11_11_QUALIFICATION.json) · [Native provenance](SDK11_4_QUALIFICATION.json) · [Dependency inventory](SDK11_DEPENDENCY_INVENTORY.json)

## Supported scope and remaining restrictions

Ubuntu 22.04 on x86-64 under WSL2 qualified the full Linux development profiles.
The native Windows x64 evidence supports the tested Go RPC capabilities and the
separate limited C library. Windows independent wallet cryptography, custody,
SQLite-backed financial workflows and other unqualified capabilities remain
unsupported. Go has build-only evidence for Linux ARM64 and macOS x86-64.
The owner excluded macOS ARM64 from the initial scope. Future official support
requires qualification on an approved Apple Silicon host.

The eight inherited matters remain visible in the finding register. They include
the restricted Python builder and serialized Python portable group export, the
Node24 process-exit allocation, and the Core wallet selection and history
boundaries. SDK11 provides internal qualification for the recorded conditions.
Release signing and the joint Core and SDK release audit remain SDK12 obligations.

[Platform compatibility and Apple Silicon procedure](SDK11_PLATFORM_MATRIX.md) · [Finding register](SDK11_FINDINGS_REGISTER.json) · [Requirements traceability](SDK11_REQUIREMENTS_TRACEABILITY.json)

The local continuation and private owner report are preserved for project-owner
acceptance. SDK12 is prepared for later continuation.
