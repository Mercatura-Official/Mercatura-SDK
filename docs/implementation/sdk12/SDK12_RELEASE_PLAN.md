# SDK12 release plan

SDK12 starts from accepted SDK11 commit `eac0f15d8ed1335920a5459d06ed9dc27978a9a7`.
Core stays at 1.0.4, commit `a2e485bfa85c621a9dbace3e6a587544ac3fafdd`.
The [baseline record](SDK12_1_QUALIFICATION.json) inventories the applicable
frozen requirements and the verified source, runtime and artifact inputs.

| Gate | Weight | Evidence |
| --- | ---: | --- |
| SDK12.1 Baseline | 5% | Verified authoritative main, frozen inputs, exact DEF-024 through DEF-027 and artifact scope |
| SDK12.2 Developer entry point | 20% | Curated guides, root links, scope and working navigation |
| SDK12.3 API and examples | 15% | Reviewed public interfaces and executable installed-package examples |
| SDK12.4 Packaging | 15% | Offline isolated builds, artifact inventories, license and metadata checks, installation evidence |
| SDK12.5 Provenance and signing | 15% | SPDX JSON, toolchain and source provenance, manifests, authenticated signature verification |
| SDK12.6 Qualification workflows | 10% | Routine and release qualification, explicit external execution status and maintainer procedures |
| SDK12.7 Joint audit | 15% | Candidate artifact qualification against pinned Core and the supported-platform scope |
| SDK12.8 Final audit | 5% | Source and artifact integrity, signing disposition, clean authoritative synchronization and owner handoff |

The stable target is 1.0.0. Keep the development source version while preparing
the unsigned candidate and record the exact build version in all artifacts. The
stable version promotion requires the release gate and refreshed affected
qualification. The nested Go module would use `sdk/go/v1.0.0` as its stable tag
under the [Go module version rules](https://go.dev/ref/mod#mapping-versions-to-commits).
A root tag alone cannot identify the nested module version.

The initial artifact scope is a restricted Python wheel without an sdist,
a private npm tarball, Go module source, a mapped Linux x86-64 native build
and limited Windows x64 C artifacts. Preserve the
[SDK11 platform limits](../sdk11/SDK11_PLATFORM_MATRIX.md). Use isolated
installation and owned fixtures. Keep candidate files in ignored qualification
storage. Self-hosted main remains authoritative. Artifact signing and
verification are distinct from checksum generation. Stable tags, releases,
registry uploads and mirroring require the applicable owner approval.
