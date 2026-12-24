# Installation

Start with [platform compatibility](compatibility.md). For a first read-only application on Linux, install the Python wheel or TypeScript package, or use the Go module. Mercatura Core 1.0.5 supplies the remote node interface. Wallet custody requires the applicable native runtime and a private storage directory.

## Install from local artifacts

Obtain the reviewed SDK artifacts from the project maintainer or [build from source](#build-from-source). Compare the SHA-256 of each artifact to the accompanying manifest. Use only an authenticated manifest for publisher verification. The local SDK 1.0.1 release candidate remains unsigned until the founder completes the release.

- [Python](python.md) installs `mercatura-sdk` from a wheel with `--no-index --no-deps`.
- [TypeScript](typescript.md) installs the local `@mercatura/sdk` tarball with `--offline --ignore-scripts --omit=dev`.
- [Go](go.md) uses the checked-out `sdk/go` module or a reviewed local module archive.
- [C](native.md) uses a separately installed header and versioned library. The Linux and Windows profiles expose different capabilities.

## Build from source

Use a clean checkout of the approved revision and the exact toolchain in the [compatibility guide](compatibility.md). Keep build outputs separate from source and keep wallet material out of the build environment.

**Python** requires the hash-pinned local wheelhouse for `packaging/python-build-requirements.txt`. In a fresh virtual environment, run from the SDK checkout:

```sh
export PIP_CONFIG_FILE=/dev/null
python -m pip install --no-index --no-deps --require-hashes --find-links "$MCA_WHEELHOUSE" -r packaging/python-build-requirements.txt
SDK_WHEEL_BUILD=$(mktemp -d)
python scripts/sdk_python_wheel_validate.py --stage "$SDK_WHEEL_BUILD/source"
python -m pip wheel --no-index --no-deps --no-build-isolation --wheel-dir "$SDK_WHEEL_BUILD/dist" "$SDK_WHEEL_BUILD/source"
python scripts/sdk_python_wheel_validate.py "$SDK_WHEEL_BUILD/dist/"*.whl
```

The restricted builder uses explicit packages and a reviewed file allowlist. Only the wheel format is qualified. [Python installation and API](python.md)

**Native Linux** uses GCC/G++ 11.4 and mapped source paths. Set `MCA_NATIVE_PREFIX` to a trusted private install directory before building:

```sh
CFLAGS="-ffile-prefix-map=$PWD=/usr/src/mercatura-sdk" \
CXXFLAGS="-ffile-prefix-map=$PWD=/usr/src/mercatura-sdk" \
CC=/usr/bin/gcc CXX=/usr/bin/g++ cmake -S native -B build/sdk-native -G Ninja \
  -DCMAKE_BUILD_TYPE=Release -DBUILD_TESTING=OFF -DMCA_WARNINGS_AS_ERRORS=ON \
  -DCMAKE_INSTALL_PREFIX="$MCA_NATIVE_PREFIX"
cmake --build build/sdk-native -j 2
cmake --install build/sdk-native
```

**TypeScript** uses the approved offline npm cache and Node headers for the pinned version. With `MCA_NATIVE_PREFIX` set to the verified native installation, run:

```sh
cd sdk/typescript
npm ci --offline --ignore-scripts --no-audit --no-fund
npm run build
MCA_ADDON_BUILD_RECORD="$PWD/build/adapter-provenance.json" npm run build:native
npm pack --ignore-scripts --offline
```

The addon build uses the approved headers adjacent to Node or an explicit `MCA_NODE_HEADERS` path. Keep the matching addon and library together. [Node installation and import examples](typescript.md)

**Go** needs the qualified Go 1.27.5 toolchain. Use `GOTOOLCHAIN=local` and `CGO_ENABLED=0` for RPC-only builds. Linux wallet and financial storage operations require the reviewed C and SQLite toolchain. [Go module setup](go.md)

[Developer index](README.md) · [First connection](first-connection.md) · [Troubleshooting](troubleshooting.md)
