// SPDX-License-Identifier: MIT
/** Dry run by default. --execute permits bounded public reads on an owned regtest. */
import {networkParameters, Endpoint, CookieCredentials, RPCClient,
  CoreBlockchainProvider} from '@mercatura/sdk';
const network = networkParameters('regtest', {mercaweaveHeight: 0n});
const endpoint = new Endpoint(network, {host: '127.0.0.1',
  port: Number(process.env.MCA_EXAMPLE_REGTEST_PORT ?? '58875')});
if (process.argv.includes('--execute')) {
  const cookie = process.env.MCA_EXAMPLE_REGTEST_COOKIE;
  if (!cookie) throw new Error('Explicit owned regtest cookie path required');
  const rpc = new RPCClient(endpoint, new CookieCredentials(cookie), {timeoutMs: 10000});
  try {
    const provider = new CoreBlockchainProvider(rpc, network);
    const status = await provider.status({signal: AbortSignal.timeout(10000)});
    console.log(JSON.stringify({height: status.height.toString(),
      synchronized: status.synchronized, financiallyReady: status.financiallyReady}));
  } finally { rpc.close(); }
} else console.log('PASS: owned regtest configuration only; no connection or credential read.');
// MercaWeave may reduce size/fees/storage/congestion for eligible shared
// authorization. Actual inputs determine savings. Configure policies, respect
// custody boundaries, preserve group distribution/retirement/backup/recovery
// evidence, and retain Standard PQ for separate authorization. Reads never spend.
