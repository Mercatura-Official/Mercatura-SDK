# Mercatura SDK 1.0.1 distribution notices

Original SDK material is MIT licensed; preserve LICENSE. This is the current distribution inventory. The root THIRD_PARTY_NOTICES.md and frozen SDK2 specifications remain historical discovery records; their proposed/pending statuses do not describe the completed SDK5/6 adoption.

| Distribution | Included notices and dependencies |
| --- | --- |
| Python wheel | SDK MIT license and Bech32 attribution (Pieter Wuille and Bitcoin Core), with the full Core MIT terms, under dist-info/licenses. No third-party Python runtime packages. Python, SQLite and TLS libraries are supplied by the deployment environment. |
| TypeScript tarball | SDK MIT license, Bech32 attribution and Node-API notice. Includes the Linux Node-API adapter, not libmercatura. Node.js and its SQLite/OpenSSL components are external. The package remains private for local-tarball distribution. |
| Go source module | SDK MIT license and Bech32 attribution. Go standard library is external. Linux cgo wallet/financial profiles require external SQLite and the separate qualified native library. RPC supports cgo-disabled builds. |
| Linux native archive | SDK MIT license; Core/Bitcoin portable-source COPYING; mldsa-native license (MIT selected where permitted); libsodium ISC license; Argon2 Apache-2.0 license; adopted wallet dependency manifest. Linux system runtime libraries remain external. |
| Windows native archive | SDK MIT license; Core/Bitcoin portable-source COPYING; mldsa-native license. Encrypted custody extension omitted. Windows system libraries and MinGW runtime DLLs remain external. |

Vendored mldsa-native v2.0.0 is pinned to `834a90d5e846ffa1e1611bd24e160bb2e9b86d35`; the selected portable ML-DSA-65 core implementation retains file-level notices. Upstream documentation under separate terms is not imported. The Core source subset remains pinned to `a2e485bfa85c621a9dbace3e6a587544ac3fafdd` under its original MIT notices. Its reviewed SHA3 interface reduction is retained; Core v1.0.5 is the daemon interoperability target, not a claim that the vendored subset was upgraded.

The Linux custody extension uses the adopted libsodium subset at `77e1ce5d6dee871c49ef211222ba18ef0c486bda` (ISC) and Argon2 at `62358ba2123abd17fccf2a108a301d4b52c01a7c` (Apache-2.0). Preserve their original license files and the installed dependency manifest. No dependency upgrade or new crypto primitive is introduced by 1.0.1.

The Windows runtime test supplied external `libgcc_s_seh-1.dll`, `libstdc++-6.dll` and `libwinpthread-1.dll`; their exact hashes are in the qualification record. They are not bundled in the native archive. Use the matching reviewed MinGW runtime distribution and preserve its redistribution terms if repackaging it.

Build inputs include hash-pinned setuptools 84.2.1, TypeScript 7.1.2, @types/node 22.20.8 and its locked dependencies, GCC/G++ 11.4, MinGW, CMake/Ninja, Node 22.24.0 and Go 1.27.5. Node 24.24.0 has the separately recorded native/RPC checks. Build tools and schema validators are not bundled runtime dependencies. The restricted builder uses no runtime downloads. Checksums establish byte identity, not publisher authentication; this candidate is unsigned.
