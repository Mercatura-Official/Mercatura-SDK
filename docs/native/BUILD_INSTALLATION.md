# Build and install libmercatura

This is a local development build of SDK1.0.0-dev with reviewed ABI1.0, not a stable
public release. Native operations do not use Core RPC, a node, wallet or network.
Keep Core1.0.4 pinned if also using the independent RPC/exchange modules.

Use existing CMake >= 3.22, Ninja, a C99 compiler and a C++20 compiler. The full
native wallet profile is qualified on the recorded Linux x86-64 environment.
Windows x64 has a separate limited native C profile built with MinGW and
`MCA_WALLET_CRYPTO=OFF`. Applications must check the capability mask before
using optional functions. The Windows profile provides the tested primitive
operations and omits encrypted custody and backup chunks. See the
[platform qualification matrix](../implementation/sdk11/SDK11_PLATFORM_MATRIX.md).
The build uses local approved sources and dependencies.

From the SDK checkout:

```sh
CC=/usr/bin/gcc CXX=/usr/bin/g++ cmake -S native -B build/native-release -G Ninja -DCMAKE_BUILD_TYPE=Release -DMCA_WARNINGS_AS_ERRORS=ON -DCMAKE_INSTALL_PREFIX="$PWD/build/native-install"
cmake --build build/native-release -j 2
ctest --test-dir build/native-release --output-on-failure --no-tests=error
cmake --install build/native-release
```

Choose a new build directory when changing compilers or Debug/Release settings.
Explicit compiler variables avoid inheriting an unrelated ccache configuration.
`BUILD_TESTING=OFF` produces libraries without test programs. Shared and static
libraries, public header and SDK/Core/backend licenses are installed together.
Linux shared names are libmercatura.so.1.0.0, libmercatura.so.1 and libmercatura.so;
the static archive is libmercatura.a. The versioned filename does not grant stable
release approval. Keep the header and artifact from the same qualified build.

The backend is exactly mldsa-native v2.0.0 commit
834a90d5e846ffa1e1611bd24e160bb2e9b86d35 with
`MLD_CONFIG_PARAMETER_SET=65` and `MLD_CONFIG_CORE_API_ONLY`. Do not switch versions,
parameter sets, optimized backends or randomness providers without qualification.
Portable C backend and Core-compatible SHA256/SHA3-384/HMAC code are reused;
SHA256 hardware autodetection is disabled. C++ runtime/system libc remain platform
requirements; there is no external cryptographic runtime library dependency.

`MCA_SANITIZERS=ON` enables ASan/UBSan on GCC; tests retain assertions in Release.
LeakSanitizer needs an environment without ptrace. Python sanitizer hosts need the
matching ASan and C++ runtimes loaded at startup; leak checking is separately run
on native executables. Do not distribute sanitizer/test artifacts as production
libraries. `MCA_CORE_REFERENCE` optionally compiles an unmodified pinned Core source
oracle in the SDK build directory; it is never installed or required at runtime.
That oracle is qualified with GCC11; Clang14 rejects a pinned Core consteval header.

The Python wheel remains pure Python. Install the separately verified native
library locally and supply its absolute path explicitly to NativeLibrary. ABI checks
are compatibility checks, not authentication: verify checksums, source provenance,
permissions and the build environment before loading executable code. Build/test
and artifact hashes are in the [artifact record](../implementation/sdk5/SDK5_13_ARTIFACTS.json)
and [provenance record](../implementation/sdk5/SDK5_DEPENDENCY_PROVENANCE.json).
The Linux GCC profile reproduced the accepted installation, and two copied
source trees reproduced byte-identical artifacts with compiler source-path
mapping. See the [SDK11 native provenance results](../implementation/sdk11/SDK11_4_QUALIFICATION.json).

Setuptools84.2.1 remains pinned for restricted offline wheel builds. Explicit
packages, include-package-data=false, approved py.typed only, exact content checks,
duplicate/unexpected-entry rejection and pinned build artifacts remain mandatory.
Source distributions and unrestricted public distribution are not qualified. A
future builder fix must qualify both affected exclusion-matching paths.

## MercaWeave for build and deployment operators

Standard PQ and MercaWeave both use the approved ML-DSA-65 backend; do not add a
second cryptographic engine for grouping. MercaWeave shares authorization across
eligible spending inputs, reducing repeated signature overhead, transaction bytes,
block-space consumption and congestion pressure, with potential fee savings.
Deployments should keep the qualified Core-backed group-aware UTXO, batching and
consolidation workflows while native wallet workflows remain future work. Merely
installing this library or paying a v3 destination does not compress an unrelated
transaction. Preserve recovery backups, issuance metadata and matching native/Core
versions before exposing group-derived addresses. No build flag can authorize
skipping those checks. See [MercaWeave native scope and safety](MERCAWEAVE.md) and
the [comprehensive specification](../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
