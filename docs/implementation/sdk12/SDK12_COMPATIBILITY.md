# Core and SDK candidate compatibility

| Core | SDK build | Joint qualification | Publication |
| --- | --- | --- | --- |
| 1.0.4 at `a2e485bfa85c621a9dbace3e6a587544ac3fafdd` | 1.0.0-dev at artifact source `ae590b091a223e33d01205206a95c495fed1d609` | QUALIFIED_WITH_RESTRICTIONS | Unsigned local candidate |
| 1.0.4 at the pinned commit | Stable SDK 1.0.0 | IN_PROGRESS | Pending stable artifact qualification, verified signature and owner authorization |

The [joint qualification record](SDK12_7_QUALIFICATION.json) maps the affected
areas to actual builds, installed examples, current tests and verified SDK11
evidence. The pinned Core daemon reproduced the full 159-method regtest help
catalogue with no wallets loaded and zero blocks mined. Linux installed Python,
TypeScript and Go consumers each verified an owned regtest read.

| Platform | Candidate scope |
| --- | --- |
| Linux x86-64 | Qualified Python 3.10.12, Node 22.24.0 and 24.24.0, Go 1.27.5, and ABI 65536 capability mask 1023 on the documented Ubuntu 22.04 WSL2 environment. |
| Windows x64 | Genuine native Windows runtime evidence for Go RPC and tested public formats with cgo disabled, and the separate C library ABI 65536 capability mask 703. Windows Go cookie credentials and Go native bindings, independent wallet cryptography, custody, SQLite-backed financial operations, Python and TypeScript remain unsupported. |
| Linux ARM64, macOS x86-64 | Go cgo-disabled cross-build evidence. Runtime qualification remains unavailable. |
| macOS ARM64 | Owner-excluded from the initial release scope. Runtime qualification requires an approved Apple Silicon environment. The unavailable environment does not establish implementation incompatibility. |
| Windows ARM64 | Future qualification scope. |

Consult the [platform evidence](../sdk11/SDK11_PLATFORM_MATRIX.md),
[developer compatibility guide](../../developers/compatibility.md) and
[maintainer procedures](SDK12_MAINTENANCE.md) for the applicable restrictions.
