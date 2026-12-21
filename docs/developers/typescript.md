# TypeScript SDK

Use Node.js 22.24.0 or 24.24.0 on [qualified Linux x86-64](compatibility.md). Install the reviewed tarball into an application directory:

```sh
npm install --offline --ignore-scripts --omit=dev "$MCA_NPM_TARBALL"
node --input-type=module -e 'import {Amount} from "@mercatura/sdk"; console.log(new Amount(123n).units.toString())'
node --input-type=commonjs -e 'const {Amount}=require("@mercatura/sdk"); console.log(new Amount(123n).units.toString())'
```

Copy the [read-only example](../../examples/typescript/rpc-readonly.mjs) into that application directory so Node can resolve its installed package. The example checks configuration by default. To connect to an owned regtest node configured with the example's MercaWeave height of zero, set `MCA_EXAMPLE_REGTEST_PORT` and `MCA_EXAMPLE_REGTEST_COOKIE` and run `node rpc-readonly.mjs --execute`.

Use `bigint` for amount units and the exact decimal parser at RPC boundaries. Await asynchronous calls, pass an `AbortSignal` where supported, and close the RPC client, database and native resources when they are done.

For independent wallets, explicitly load the verified Node-API addon and `libmercatura` using trusted absolute paths. Node supplies SQLite for qualified storage. RPC-only imports work without loading that addon. This package targets Node.js.

See the [reviewed API index](../guides/typescript/api.md), [native installation](native.md), [wallet and recovery guides](../guides/typescript/wallets.md), and [financial integration examples](../guides/typescript/exchange.md). The [merchant guide](../guides/typescript/merchant.md) and [webhook guide](../guides/typescript/webhooks.md) show the asynchronous boundaries.

[Developer index](README.md) · [Installation](installation.md) · [First transaction](first-transaction.md)
