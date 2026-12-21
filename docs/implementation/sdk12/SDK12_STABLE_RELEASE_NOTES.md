# Mercatura SDK 1.0.0 release notes

The initial Mercatura SDK stable release build supports pinned Mercatura Core
1.0.4. Start with the [developer index](../../developers/README.md) and the
[installation guide](../../developers/installation.md). The SDK supports
explicit network identity checks, exact monetary values, Standard PQ and
MercaWeave workflows, and merchant, exchange, event and webhook integration
within the qualified scope.

The release bundle contains a restricted Python wheel, a private Node
tarball, the nested Go source module, and separate Linux and Windows native
archives. The Python source distribution remains outside the qualified
scope. Each distribution includes the applicable license notices.

Linux x86-64 has the qualified language and native profiles. Windows x64
has genuine native runtime coverage for cgo-disabled Go RPC and the limited
standalone C library. Windows independent wallet cryptography, custody,
SQLite-backed financial operations, Go native bindings and Python and
TypeScript remain unsupported. Linux ARM64 and macOS x86-64 have Go
build-only coverage. macOS ARM64 remains excluded pending qualification
on an approved Apple Silicon environment.

The stable version is reflected in package imports and native version
reporting. The Node adapter retains compatible legacy capabilities when
explicitly loaded, and Go pins the stable native library by digest. Use the
[compatibility guide](../../developers/compatibility.md) for operation and
deployment constraints, including historical recovery limits and the
qualified restricted build procedures.

The [stable qualification record](SDK12_STABLE_QUALIFICATION.json) includes
the exact artifact inventory and manifest digest. The owner's detached
signature and all eight payload digests passed [independent OpenPGP
verification](SDK12_STABLE_SIGNING_VERIFICATION.json). The signed bundle
awaits the final owner acceptance and publication decision.
