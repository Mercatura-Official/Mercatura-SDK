# Mercatura SDK Third-Party Notices

## 1. Original SDK material

Original Mercatura SDK code and documentation are
distributed under the MIT license in LICENSE.

Copyright (c) 2026 The Mercatura Core developers.

Third-party material retains its applicable original
copyright and licensing terms.

## 2. Mercatura Core and Bitcoin Core

The SDK is designed for compatibility with Mercatura Core.

The SDK repository contains source audit records and
reference material derived from Mercatura Core.

Mercatura Core's primary COPYING file identifies:

Copyright (c) 2009-2026 The Bitcoin Core developers
Copyright (c) 2009-2026 Bitcoin Developers

Individual source files may contain additional notices.

The applicable original notices and license texts must
be preserved when source material is transferred.

The MIT permission and warranty terms applicable to
the identified Core material are reproduced below.

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.

## 3. mldsa-native

Planned native cryptographic dependency.

Version: 2.0.0

Pinned upstream commit:
834a90d5e846ffa1e1611bd24e160bb2e9b86d35

The existing Mercatura Core copy is located under:

src/crypto/mldsa_native/

The locally inspected upstream license identifies
applicable library files as:

Apache-2.0 OR ISC OR MIT

Files outside the library may carry different terms.

Select MIT where the applicable file-level licensing
permits that selection.

Preserve all required copyright and license notices.

The complete upstream license and applicable source
notices must accompany the imported component.

Status: approved baseline; SDK import and qualification
pending SDK5.

This notice does not assert that upstream provenance
or every individual file has been independently verified.

## 4. libsodium

Evaluation candidate for independent wallet encryption.

Potential functionality:

- Argon2id password-based key derivation.
- XChaCha20-Poly1305 authenticated encryption.

The development environment reports version 1.0.18.

The installed version is not an approved production pin.

Status: PROPOSED.

No SDK source import or production dependency adoption
is authorized by this notice.

License, provenance, maintenance, API suitability and
platform compatibility require review before adoption.

## 5. Development and testing tools

The SDK architecture identifies applicable compilers,
language runtimes, package managers and testing tools.

Their presence in the development environment does not
mean they are bundled SDK runtime dependencies.

Review actual package contents and redistribution
obligations before distribution.

## 6. Inventory status

This is the initial SDK2.17 attribution inventory.

At the SDK2.17 discovery checkpoint, native/third_party/
contained only its tracked placeholder.

No native third-party implementation had been imported.

This inventory is not a completed production SBOM
or a final file-level licensing audit.

## 7. Distribution requirements

Update this inventory whenever applicable material
is imported, modified, replaced or removed.

Include all required license texts and notices in
distributed packages.

Preserve historical attribution where required.

A central notice file does not replace applicable
source-level notices or other license obligations.
