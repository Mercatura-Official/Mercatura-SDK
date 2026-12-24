// SPDX-License-Identifier: MIT
// Read-only consumer of the local final-release regtest harness.
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {RPCClient, Endpoint, CookieCredentials, networkParameters, TypedRPC, Capability} from '../sdk/typescript/dist/esm/index.js';
const cfg=JSON.parse(await readFile(process.argv[2], 'utf8'));
const client=new RPCClient(new Endpoint(networkParameters('regtest',{mercaweaveHeight:0n}),{port:cfg.port}),new CookieCredentials(cfg.cookie),{maximumRetries:0});
try {
 const typed=new TypedRPC(client);
 assert.equal((await typed.networkInfo()).version,10005n);
 assert.equal(await client.call('getblockcount'),BigInt(cfg.height));
 assert.equal(await typed.capability('getprivatebroadcastinfo'),Capability.AVAILABLE);
 const decoded=await client.call('decoderawtransaction',[cfg.raw]);
 assert.equal(decoded.vout[0].value.toString(),'1.00');
 assert.equal(decoded.vout[0].scriptPubKey.hex,decoded.vout[1].scriptPubKey.hex);
 const wallet=client.forWallet(cfg.wallet);
 try {
  assert.equal((await wallet.call('getwalletinfo')).accounting_complete,true);
  assert.equal((await wallet.call('listtransactions',['*',3n,0n])).length,3);
 } finally {wallet.close();}
 const page=await typed.privateBroadcastInfo({limit:1n});
 if(cfg.private){
  assert.equal(page.transactions.length,1);
  assert.ok(page.nextCursor);
  const second=await typed.privateBroadcastInfo({limit:1n,cursor:page.nextCursor});
  assert.equal(second.transactions.length,1);
  assert.equal(second.nextCursor,null);
  assert.notEqual(page.transactions[0].txid,second.transactions[0].txid);
 } else assert.equal(page.transactions.length,0);
 console.log('PASS final Core RPC discovery, exact amounts, repeated outputs, wallet history, private pages');
} finally {client.close();}
