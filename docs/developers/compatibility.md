# Compatibility and supported platforms

The qualified Core reference is Mercatura Core **1.0.4**, commit `a2e485bfa85c621a9dbace3e6a587544ac3fafdd`. Validate chain identity, Core version and any signet challenge or activation override when connecting. An upgrade needs the joint Core and SDK compatibility audit.

| Target | Qualification |
| --- | --- |
| Linux x86-64 | Qualified SDK 1.0.0 profiles on Ubuntu 22.04 under WSL2. CPython 3.10.12, Node.js 22.24.0 or 24.24.0, Go 1.27.5, and GCC/G++ 11.4.0 for the native build. |
| Windows x64 | Native-runtime qualification for Go RPC and tested public primitives with cgo disabled, plus the separate limited MinGW C library. Go cookie credentials, Go native binding, independent custody and SQLite-backed financial workflows are unsupported. Python and TypeScript SDKs on Windows are unsupported. |
| Linux ARM64 and macOS x86-64 | Go cgo-disabled build-only evidence. |
| macOS ARM64 | Excluded from the initial scope. A native Apple Silicon qualification is required before support. |
| Windows ARM64 | Future platform. |

The native ABI is 65536. The qualified Linux and Windows profiles report capability masks 1023 and 703 respectively. Python and Go cgo use the reviewed Ubuntu SQLite 3.37.2 distribution package. The pinned Linux Node runtimes supply SQLite 3.54.1. Test the exact deployed libraries and container or host filesystem.

## Known limits

- The Python wheel requires a restricted, hash-pinned offline builder. The source distribution remains outside the qualified scope.
- Qualify 100-confirmation candidate-block eligibility separately from the 101-confirmation Core wallet selection policy. Ordered repeated destinations have a qualified construction path.
- The SDK bounds its own history processing. Core can still scan historical prefixes internally. Missing or pruned evidence can hold readiness closed.
- Serialize group completion before Python portable MercaWeave export. Keep authenticated full backups. Preserve the distinct Python integer and TypeScript boolean retirement-attestation grammars.
- Node 24 retains an upstream OpenSSL process-exit allocation observation. Node 22 provides the qualified adapter sanitizer context.
- Treat simultaneous cross-language writes to a live SQLite database as outside the qualified scope. The portability contracts are the reviewed records, transactions, PSBTs and backups.

[Stable candidate qualification](../implementation/sdk12/SDK12_STABLE_QUALIFICATION.json) · [Development candidate Core/SDK compatibility audit](../implementation/sdk12/SDK12_COMPATIBILITY.md) · [Detailed platform evidence and future Apple Silicon procedure](../implementation/sdk11/SDK11_PLATFORM_MATRIX.md) · [Developer index](README.md) · [Troubleshooting](troubleshooting.md)
