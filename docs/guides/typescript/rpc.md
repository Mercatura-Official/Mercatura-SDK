# RPC and blockchain access

Construct `NetworkParameters`, an `Endpoint`, a credential provider and `RPCClient`
explicitly. Recognized network names are `mainnet`, `testnet`, `signet` and `regtest`.
Public-network parameters cannot be silently overridden. A custom signet challenge
must be explicitly configured; the node must supply matching challenge evidence.
Regtest activation settings must match the owned node's actual configuration.

```ts
import {networkParameters, Endpoint, CookieCredentials, RPCClient,
  CoreBlockchainProvider} from '@mercatura/sdk';
const network = networkParameters('regtest', {mercaweaveHeight: 0n});
const rpc = new RPCClient(new Endpoint(network, {host: '127.0.0.1', port: 58875}),
  new CookieCredentials('/private/owned-regtest/.cookie'),
  {timeoutMs: 10000, maximumRetries: 2});
try {
  const provider = new CoreBlockchainProvider(rpc, network);
  const status = await provider.status({signal: AbortSignal.timeout(10000)});
  console.log(status.height.toString());
} finally { rpc.close(); }
```

The path and port above are illustrative owned-test configuration. The cookie must
be an owned private regular file on the qualified Linux baseline. Never log
`basicHeader()`, credentials or cookie contents. Alternative providers are
`StaticCredentials`, `EnvironmentCredentials` and `ApplicationCredentials`; protect
their source and copied application values. HTTPS validates trusted certificates;
`EndpointOptions.caFile` permits an explicit trusted CA file. Remote plain HTTP
requires an explicitly declared private tunnel. Do not treat that declaration as
proof that a tunnel exists. URLs cannot embed credentials or arbitrary paths.

Every new actual transport connection verifies chain identity, genesis, applicable
signet challenge and Core version 10004 before application requests. Socket loss or
implicit reconnect cannot reuse an old connection's identity proof. A connected or
synchronized client deliberately reports `financiallyReady: false`: financial
services require their own ownership, accounting, backup, policy and recovery gates.

Use `rpc.forWallet(name)` for wallet-specific routing; the SDK safely encodes the
wallet path. Closing that view does not close its parent client. `TypedRPC` supplies
typed observations, `METHODS` lists the qualified 160-entry catalogue and
`TypedRPC.capability` preserves available/unavailable/unsupported/unknown outcomes.
Some catalogue entries require dedicated authorization controllers. The raw client
rejects financial methods that would bypass those controllers. Administrative
mutation requires `authorizeMutation: true`; it does not authorize spending.

Read-only batches retain request identity and exact response mapping. Default
transport limits include 64 MiB responses, bounded queuing and absolute deadlines.
Set `CallOptions.signal` and `timeoutMs` per operation. Read-only retry classification
permits at most two configured retries within the original deadline. Financial
execution is never retried automatically. A cancellation or timeout after possible
submission preserves an ambiguous outcome and original financial evidence.

`JSONRPCCodec` preserves JSON integers as `bigint` and decimal tokens as
`ExactDecimal`, rejecting duplicate fields and malformed or excessive responses.
Do not pass financial values through `Number` or an ordinary JSON parse/stringify
round trip. A missing field, explicit null and an unavailable observation have
different contracts. Use the typed observation's completeness/state fields.

`BlockchainClient`, `UTXOClient` and `CoreBlockchainProvider` provide blocks, headers,
outpoints, exact outputs, mempool state and historical availability. `TypedRPC` and
the catalogue include mining-related public methods; mutation still requires its
applicable explicit authorization. Provider pages are bounded and anchored to
verified chain context. Pruned or incomplete history cannot prove wallet balances.
An absent transaction is not evidence authorizing replacement of an uncertain spend.

MercaWeave and Standard PQ use the same verified network/provider layer. Eligible
shared authorization may reduce signature, transaction-size, fee, storage and
congestion costs, depending on actual input structure. Explicit policies, custody
boundaries and permanent group distribution, retirement, backup and recovery evidence
remain necessary. Standard PQ supports separate input authorization. RPC observation
does not prove eligibility, ownership, spending authority or guaranteed finality.
