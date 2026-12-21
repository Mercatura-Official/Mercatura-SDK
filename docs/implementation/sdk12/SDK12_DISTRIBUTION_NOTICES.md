# Mercatura SDK candidate distribution notices

Original Mercatura SDK material uses the MIT license. The source tree
contains the full terms in LICENSE and the historical THIRD_PARTY_NOTICES.md.
Use the notices included with each distribution when redistributing it.

| Archive | Included notices and components |
| --- | --- |
| Python wheel | Mercatura SDK MIT license under the wheel metadata. Python standard library and system SQLite and TLS libraries are supplied by the supported operating environment. |
| TypeScript tarball | Mercatura SDK MIT license, Bech32 attribution and Node-API notice. Node.js, its bundled SQLite and OpenSSL, and the separate libmercatura image come from the supported operating environment. |
| Go module source | Mercatura SDK MIT license and Bech32 attribution. Go supplies its standard library. The cgo profile depends on the separately installed libmercatura and SQLite. |
| Linux libmercatura | Mercatura SDK MIT license, Core portable-source notice, mldsa-native license, libsodium ISC notice, Argon2 Apache-2.0 notice and the wallet dependency manifest. Linux system runtime libraries are external. |
| Windows libmercatura | Mercatura SDK MIT license, Core portable-source notice and mldsa-native license. Windows system libraries and the reviewed MinGW runtime DLLs are external. The Windows archive omits the encrypted-custody extension. |

The restricted setuptools distribution and its bundled build components,
TypeScript and its npm development dependencies, and the compilers and build
utilities are build inputs. The candidate packages do not distribute those
tools. The SPDX inventory and the dependency provenance record identify the
versions, roles and applicable notice evidence. Carry these notices and the
original license terms forward for any repackaging.
