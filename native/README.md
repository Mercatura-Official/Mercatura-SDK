# libmercatura native foundation

SDK version1.0.0-dev, ABI target1.0. Linux x86-64 is the initial qualification
platform. Windows/macOS/ARM64 portability is planned, not certified. There is no
Core daemon, wallet, blockchain, RPC, mining or Qt requirement for native operations.
The reviewed development ABI and cryptographic primitives have local SDK5 qualification.
This is not independent audit or unrestricted production certification. The maintained
[SDK5 checkpoint](../docs/implementation/sdk5/SDK5_CHECKPOINT.md) records accepted scope.

Start with [build/installation](../docs/native/BUILD_INSTALLATION.md),
[C API and ownership](../docs/native/C_API.md),
[Python integration](../docs/native/PYTHON_INTEGRATION.md),
[key management](../docs/native/KEY_MANAGEMENT.md) and
[native MercaWeave boundaries](../docs/native/MERCAWEAVE.md).

## Local build

Use existing CMake>=3.22, a C99 compiler and a C++20 compiler. On the qualifiedLinux
host select compilers explicitly to avoid an inherited ccache launcher/temp path:

```sh
CC=/usr/bin/gcc CXX=/usr/bin/g++ cmake -S native -B build/native-debug -G Ninja -DCMAKE_BUILD_TYPE=Debug -DMCA_WARNINGS_AS_ERRORS=ON
cmake --build build/native-debug -j 2
ctest --test-dir build/native-debug --output-on-failure --no-tests=error
```

Use a separate build directory and CMAKE_BUILD_TYPE=Release for the portable
release configuration; no machine-specific ISA is mandatory. Shared libmercatura
and static libmercatura.a build together. Install with an explicit local prefix
and `cmake --install`; headers and SDK/Core/ML-DSA licenses are included.
`MCA_SANITIZERS=ON` instruments address/undefined behavior with the qualified GCC
configuration. Clang Release is separately qualified; Clang sanitizer builds are
not claimed. Compiler warnings are enabled, with optional errors; Core's intentionally unused disabled-SHA256-autodetection argument has a
reviewed per-file warning exception. Copied cryptographic source stays unchanged
except the documented SHA3-384 subset. No build/runtime dependency is downloaded.

## MercaWeave guidance for native integrators

Standard PQ and MercaWeave share the pinned ML-DSA-65 cryptographic foundation.
MercaWeave allows eligible spending inputs to share post-quantum authorization,
reducing repeated signature overhead, transaction size, verification work and
potential network fees while reducing block-space consumption and congestion.
Group eligibility depends on qualified keys and the exact Core authorization
construction; unrelated v3 inputs are not one group. Paying a v3 destination does
not compress unrelated sender signatures. Native primitive support is separate
from complete independent wallets/transaction authorization, deferred to SDK6/7.

Native developers must preserve exact genesis byte order, domain separation and
Core interoperability. Use approved opaque key/seed ownership and explicit lifetimes;
never expose secrets in diagnostics or bypass randomness/recovery safeguards for
compression. Group-aware UTXO management and batching should use the qualified
Core-backed exchange interfaces until independent wallet workflows are qualified.
Seed/key backup, issued address ranges and recovery accounting remain essential;
cryptographic verification does not prove ownership, chain acceptance or spendability.
See [comprehensive MercaWeave specification](../specifications/SDK_MERCAWEAVE_SPECIFICATION.md)
and [exchange economic/operational guidance](../docs/exchange/MERCAWEAVE.md).
