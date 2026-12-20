# SDK11 platform compatibility

The qualification scope covers development version `1.0.0-dev` and pinned Core
`1.0.4`. Use the exact runtime and provider conditions in the
[machine-readable record](SDK11_10_QUALIFICATION.json).

| Platform | Qualification status | Verified capabilities and limits |
| --- | --- | --- |
| Linux x86-64 | Native runtime qualified on Ubuntu 22.04 under WSL2 | Python 3.10.12, Node.js 22.24.0 and 24.24.0, and Go 1.27.5 with and without cgo. The full native wallet profile uses the qualified Linux ABI and storage providers. The recorded Node24 sanitizer limitation and Python portable group export restriction apply. Bare-metal performance remains unevaluated. |
| Windows x64 | Limited functionality qualified on native Windows | Go 1.27.5 RPC, exact amounts, network identity and addresses with cgo disabled. A separate MinGW-built native C DLL passed applicable tests with the wallet extension disabled. The two profiles are independent. |
| Linux ARM64 | Build-only qualified | Go 1.27.5 with cgo disabled cross-builds the module and an RPC test executable. A runtime, package consumers, and native custody were unavailable for qualification. |
| macOS x86-64 | Build-only qualified | Go 1.27.5 with cgo disabled cross-builds the module and an RPC test executable. A runtime, package consumers, and native custody were unavailable for qualification. |
| macOS ARM64 | Not available for qualification | The owner excluded this primary target from SDK11 and initial release scope. Runtime availability and implementation compatibility require separate verification on an approved Apple Silicon host. |
| Windows ARM64 | Not available for qualification | The frozen specifications classify this as a future platform. |

## Windows x64 deployment limits

Use static or application-supplied credentials for Go RPC. The POSIX cookie
provider rejects Windows access before dispatch. Go native wallet calls and
SQLite-backed wallet, exchange, merchant, and durable notification operations
are unsupported. The Go providers fail closed. The separately installed Windows
C DLL exposes ABI 65536 with capability mask 703. Its encrypted wallet and
backup-chunk capabilities are absent. The Windows DLL qualification covers the
tested C/C++ consumer, native API and primitive operations in the record. Windows
Python and TypeScript bindings, independent wallet cryptography and custody, and
SQLite-backed financial operations remain unsupported. The limited build retains
the applicable MinGW runtime DLLs as qualification inputs.

## Future Apple Silicon qualification

1. Use an approved Apple Silicon host or CI runner. Record hardware, macOS build,
   architecture, compiler/linker, and exact Python, Node.js, and Go toolchains.
   Confirm the actual Mach-O architecture and distinguish Rosetta execution.
2. Restore the SDK and pinned Core revisions, frozen vector inventory, verified
   dependency inputs, and the Linux qualification ledger. Build with isolated
   directories and local dependency sources. Preserve full logs, exact hashes,
   dependency and license inventories, and supported ABI capability flags.
3. Run the applicable RPC-only and public-format checks in isolated installed
   consumers. Verify certificate validation, endpoint identity, deadlines,
   permanent amount precision, and evidence-based financial readiness with
   synthetic fixtures. Use owned regtest for Core-dependent execution.
4. Treat the current non-Linux wallet build guard and Linux-only Go providers as
   implementation prerequisites for full custody. Qualify approved platform
   implementations of native loading, OS randomness, secret lifetime, private
   paths and ACLs, exclusive creation, SQLite locking and durability, and
   interruption recovery before enabling custody or financial workflows.
5. Run native known-answer and failure checks, current sanitizer results where
   supported, source and package tests, and bidirectional recovery, signing, and
   notification interoperability. Verify SDK requirements before claiming any
   additional capability. Retain original failure evidence and record any
   platform-specific restriction explicitly.
