# Maintaining SDK qualification

Use the [joint release policy](../../../specifications/CORE_SDK_RELEASE_POLICY.md)
for every Core or SDK release. Start with the SDK11 [accepted platform
matrix](../sdk11/SDK11_PLATFORM_MATRIX.md) and the SDK12
[release plan](SDK12_RELEASE_PLAN.md).

## Routine and release qualification

Use a disposable dedicated runner with the approved toolchain and no wallet
files or production credentials. Set `MCA_PYTHON` to the restricted virtual
environment launcher, `MCA_NODE` to Node 22.24.0, `MCA_GO` to Go 1.27.5
and `MCA_NPM_CACHE` to the verified offline npm cache. Set
`MCA_QUALIFICATION_OUTPUT` to a fresh absolute evidence directory. Run
`bash scripts/sdk_qualification.sh routine` from the repository root
for generated contract checks, documentation links, frozen references and
fast Python, TypeScript and Go checks. The frozen historical README and
version contents are verified at their accepted commit. The working-tree
README and version belong to the current release.

For the release tier, add `MCA_CMAKE` and `MCA_CORE` for the pinned CMake
and Core executable. Run `bash scripts/sdk_qualification.sh release`.
The runner exercises isolated repeated builds, installed language
consumers, an owned wallet-disabled Core regtest, Go race checks, native
sanitizers and a financial replay guard. Supplement this tier with the joint
audit's interoperability vectors, current Windows native runs, records of
license and dependency verification and affected live financial fixtures.
Only controlled local infrastructure may run mining-dependent jobs.
Retain raw logs and failed attempts with the exact input revisions.

The Forgejo and GitHub definitions use manual dispatch from the reviewed
default branch, read-only repository permission and a dedicated
`mercatura-approved` runner. For dispatch, configure `MCA_EVIDENCE_ROOT`
as persistent runner storage outside the checkout. Check availability and
review runner isolation and pinned checkout code before registration.
These workflow definitions have no signing, artifact upload or publication
step. The hosted workflow definitions have not run. They do not provision
runners or automatically consume hosted capacity.

## Qualifying a Core update

1. Record both source commits, build inputs and binary hashes. Compare RPC
   names and field shapes, networks and activation, monetary and transaction
   rules, authorization, wallet and recovery formats, native dependencies,
   workflows and platforms. Reopen affected traceability rows.
2. Run the routine checks, isolated products and two-way interoperability
   vectors. Use a pinned disposable regtest for tests that need a node.
   Include supported Windows tests where Windows behavior is affected.
3. Reuse evidence only when the implementation, tests, dependencies,
   toolchain, fixture and assumptions are unchanged. Preserve the previous
   evidence and record the new Core and SDK matrix entry with its limitations.
4. Generate the exact release provenance, notices and SBOM. Handle signing
   and any publication under the separate [signing handoff](SDK12_SIGNING_HANDOFF.md).

## Future platform qualification

After approval of an SDK GitHub mirror and an approved Apple Silicon runner,
the manual macOS ARM64 workflow can establish native Go RPC test evidence.
Record native architecture, OS and toolchain identity. Full support requires
the separate reviewed procedure for native C installation and dependencies,
ABI and integration, Python and Node package consumers, custody and filesystem
boundaries, SQLite durability and pinned Core interoperability. Use the
[SDK11 platform procedure](../sdk11/SDK11_PLATFORM_MATRIX.md). An unavailable
Apple Silicon runner leaves runtime support unqualified.

Windows custody remains a separate implementation and qualification task.
It requires a reviewed Windows native wallet cryptography and Go binding
profile, an approved SQLite provider and deployment inputs, filesystem
isolation and interruption qualification, and installed consumers. Verify
ownership, authenticated recovery, restart and financial readiness on native
Windows before claiming that scope. Preserve fail-closed behavior on the
existing limited Windows C and Go RPC builds.
