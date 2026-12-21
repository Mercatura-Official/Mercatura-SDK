# Compatibility and supported platforms

The qualified Core reference is Mercatura Core **1.0.4**, commit `a2e485bfa85c621a9dbace3e6a587544ac3fafdd`. SDK 1.0.0 requires that exact Core version. The SDK 1.0.1 maintenance candidate accepts the exact numeric versions for Core 1.0.4 and the Core 1.0.5 maintenance candidate. It still validates chain identity and any signet challenge or activation override. Persisted network and financial scopes continue to identify the 1.0.4 protocol reference.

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
- Core 1.0.4 normally selects coinbases from 101 confirmations. The Core 1.0.5 maintenance candidate selects from 100, matching eligibility for the next candidate block. Core-backed SDK wallets derive eligibility from the connected node. The independent custody and exchange settlement policies retain their 101-confirmation guard.
- The SDK's ordered construction path supports repeated destinations on Core 1.0.4. The Core 1.0.5 candidate also supports repeated destinations in ordered arrays for raw transaction and PSBT creation and wallet `send`. Use positional fee-subtraction selectors when a destination appears more than once.
- The SDK bounds its own history processing. The Core 1.0.5 candidate bounds `listtransactions` response construction by the requested page; offset requests can still scan historical prefixes, and `listsinceblock` keeps its existing traversal. Missing or pruned evidence can hold readiness closed.
- SDK 1.0.1 puts completed Python group exports in canonical order. Keep authenticated full backups and preserve each retirement attestation's original digest and named grammar.
- Node 24 retains an upstream OpenSSL process-exit allocation observation. Node 22 provides the qualified adapter sanitizer context.
- Treat simultaneous cross-language writes to a live SQLite database as outside the qualified scope. The portability contracts are the reviewed records, transactions, PSBTs and backups.

[Stable candidate qualification](../implementation/sdk12/SDK12_STABLE_QUALIFICATION.json) · [Development candidate Core/SDK compatibility audit](../implementation/sdk12/SDK12_COMPATIBILITY.md) · [Detailed platform evidence and future Apple Silicon procedure](../implementation/sdk11/SDK11_PLATFORM_MATRIX.md) · [Developer index](README.md) · [Troubleshooting](troubleshooting.md)
