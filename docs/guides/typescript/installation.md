# Installation and quickstart

The qualified development baselines are Linux x86-64, Node.js **22.24.0** or
**24.24.0**, and TypeScript **7.1.2** for building. The package is private and has
not been published to a public registry. Obtain the approved local package artifact
and its SHA-256 from the qualification inventory, verify its digest, then install
that file into an isolated application with scripts disabled:

```sh
npm install --ignore-scripts --omit=dev /trusted/path/mercatura-sdk-1.0.0-dev.tgz
```

There are **zero external npm runtime dependencies**. Qualified Node supplies
HTTP/TLS, HMAC-SHA3-384 and SQLite 3.54.1. Node22 marks its SQLite API experimental.
Building uses the exact lockfile entries for TypeScript, `@types/node` and its
transitive declaration dependency; these are build dependencies, not application
runtime dependencies. Preserve the package's MIT, Bech32 and Node-API notices.
The native library's retained provenance and licenses apply separately. See the
tracked toolchain/native/package records for exact source and artifact hashes.

Both module formats expose the same controlled root interface:

```js
import {Amount, Address, networkParameters, PaymentURI} from '@mercatura/sdk';
const network = networkParameters('regtest', {mercaweaveHeight: 0n});
const destination = new Address(network, 3, new Uint8Array(32).fill(17));
const request = new PaymentURI(destination, {amount: new Amount(123n)});
console.log(request.text); // synthetic destination; do not send funds
```

```js
const {Amount} = require('@mercatura/sdk');
console.log(new Amount(123n).units.toString()); // "123" base units
```

This example allocates no wallet address and establishes no ownership. The network
is explicitly synthetic regtest; do not copy its activation override to a public
network. `new Amount(123n)` is 1.23 MCA, not 123 MCA. Decimal amount parsing is exact;
ordinary floating-point arithmetic is inappropriate for financial accounting.

The repository examples in `examples/typescript/` include offline policy, exact
transaction, webhook authentication and dry-run RPC configurations. The RPC example
performs public reads only when invoked with its explicit execution argument.
The typed wallet workflow example exports functions; importing it neither creates
custody nor authorizes a payment. Qualification compiles these functions against
the actual package and runs the safe offline examples in both module formats.

RPC and public monitoring work without loading native cryptography. Importing the
package performs no RPC, database opening, wallet creation, signing or native loading.
Native operations require an explicit `NativeLibrary.load({addonPath, libraryPath})`
with trusted absolute paths; optional `addonSHA256` and `librarySHA256` verify bytes
before loading. Administrator-controlled directories are still required. There is
no automatic library search, download, compiler invocation or Python runtime.

To build the approved checkout, use the qualified Node runtime, the pinned lockfile
and `npm run build --prefix sdk/typescript`. ESM and CommonJS each ship complete
declarations. Reuse the qualified native adapter when unchanged. An adapter rebuild
uses `npm run build:native`, `CXX=/usr/bin/g++`, approved Node headers and
`MCA_NATIVE_PREFIX` pointing to the qualified libmercatura installation. Do not
rebuild or replace native algorithms merely to integrate a language binding.

MercaWeave uses the same native C ABI and can reduce transaction size, fees, storage
and congestion for eligible shared authorization. Those benefits depend on actual
inputs. Keep the established custody boundary and group distribution, retirement,
backup and recovery evidence; configure policies explicitly. Standard PQ provides
the separate-authorization alternative. No unrestricted production, cross-platform
or universal fee-savings claim follows from installation.
