# Mercatura SDK 1.0.0 final qualification

SDK12 development and qualification are complete for the approved initial
scope. The signed release bundle is held for final owner acceptance and
publication authorization.

The stable artifacts came from SDK source
`886e247b438a650e50d9bf189a04725da40d4baa` against pinned Mercatura Core
1.0.4 at `a2e485bfa85c621a9dbace3e6a587544ac3fafdd`. Two isolated builds
produced identical distributions. The [stable packaging record](SDK12_STABLE_PACKAGING.json)
lists the five approved artifacts and their exact SHA-256 digests. The
[stable qualification record](SDK12_STABLE_QUALIFICATION.json) contains
package, interoperability, platform and Core evidence.

The approved OpenPGP primary and actual signing fingerprint is
`98817427305D6753C53D0C1A6F906F46E40B2E37`. The detached signature
authenticated the exact `SHA256SUMS` with SHA-256
`e74f086bc0b2ee9a44bbb994b3ffe352624777b163f0da03626e14180a4b1f26`.
All five distributions and the three provenance, SPDX and notice files
passed independent verification. [Signing evidence](SDK12_STABLE_SIGNING_VERIFICATION.json)

| Requirement | Disposition |
| --- | --- |
| DEF-024 | Closed through independently verified OpenPGP detached signing |
| DEF-025 | Closed through authenticated SPDX and distribution notices |
| DEF-026 | Closed through verified build provenance and repeat builds |
| DEF-027 | Closed for pinned Core 1.0.4 and the restricted stable SDK 1.0.0 scope |

Linux x86-64 has the full qualified profile under the documented environment.
Windows x64 scope is cgo-disabled Go RPC and the separate limited native C library.
Linux ARM64 and macOS x86-64 have Go build-only evidence. Apple Silicon remains
outside the initial scope. The [developer compatibility guide](../../developers/compatibility.md)
lists the restrictions, and the [SDK11 finding register](../sdk11/SDK11_FINDINGS_REGISTER.json)
retains the eight maintenance matters and two SDK11 corrections.

The final acceptance record verifies frozen references, qualification
traceability, pinned Core identity, developer navigation, custody of local
evidence and closure of all twelve development phases.
[Final acceptance record](SDK12_FINAL_ACCEPTANCE.json) · [Release notes](SDK12_STABLE_RELEASE_NOTES.md)

The qualified scope is ready for final owner acceptance. Release tags,
registry uploads, artifact publication and a GitHub mirror remain separate
owner-controlled release actions.
