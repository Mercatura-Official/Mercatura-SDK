# Candidate integrity and signing handoff

The SDK distribution manifest is a sorted SHA-256 list of the five qualified
candidate packages, the SPDX SBOM, the provenance file and distribution
notices. Keep those eight files and the manifest together. Check the manifest
with `sha256sum --strict --check SHA256SUMS` in that directory.

The pinned Core release process separates owner-controlled signing from local
candidate preparation. The official Mercatura Core v1.0.4 release lists on
[Forgejo](https://git.mercaturacore.com/Mercatura-Core/Mercatura-Core/releases/tag/v1.0.4)
and [GitHub](https://github.com/Mercatura-Official/Mercatura-Core/releases/tag/v1.0.4)
list a plain SHA-256 manifest. The public records inspected do not establish a
release-manifest signing mechanism or a public verification fingerprint for
SDK signing. Operating-system code signing and upstream Bitcoin Core signing
procedures do not supply that identity.

For DEF-024, first approve an authenticated verification identity and signing
mechanism. The owner signs the exact manifest bytes as a detached signature.
Use the approved public verifier in a separate environment to verify the
signature and approved identity and then check all eight payload digests.
Record the manifest hash, signer fingerprint, verification method and result.
Any artifact or metadata change requires a new manifest and signature.
The current candidate uses development version 1.0.0-dev. Stable promotion
changes the release inputs and requires renewed package qualification and
a manifest for the stable build. Keep DEF-024 pending through independent
signature verification. Release publication requires its separate approval.
