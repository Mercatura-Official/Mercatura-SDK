// SPDX-License-Identifier: MIT
// Maintainer-only accepted TypeScript verification; no wallet or RPC use.
import fs from 'node:fs';
import assert from 'node:assert/strict';
import {NetworkParameters} from '../sdk/typescript/dist/esm/network.js';
import {Address} from '../sdk/typescript/dist/esm/addresses.js';
const vectors=JSON.parse(fs.readFileSync(new URL('../sdk/go/network/testdata/interop.json',import.meta.url),'utf8'));
let checks=0;
for(const v of vectors){const n=new NetworkParameters(v.network,v.challenge===null?{}:{signetChallenge:Buffer.from(v.challenge,'hex')});for(const [actual,expected]of[[n.genesisHash,v.genesis],[Buffer.from(n.genesisBytes).toString('hex'),v.genesis_bytes],[n.rpcChain,v.rpc_chain],[n.rpcPort,v.rpc_port],[n.p2pPort,v.p2p_port],[n.bech32Hrp,v.hrp],[Buffer.from(n.messageStart).toString('hex'),v.message_start],[Buffer.from(n.expectedSignetChallenge??[]).toString('hex'),v.expected_challenge]]){assert.equal(actual,expected);checks++;}for(const c of v.capacity){assert.equal(n.capacityBytes(BigInt(c.height)).toString(),c.capacity);checks++;for(const [key,on]of Object.entries(c.activation)){assert.equal(n.activation(key,BigInt(c.height)),on);checks++;}}for(const a of v.addresses){const address=new Address(n,a.version,Buffer.from(a.program,'hex'));assert.equal(address.text,a.text);assert.equal(Buffer.from(address.scriptPubKey).toString('hex'),a.script);assert.equal(Address.parse(a.text,n).text,a.text);checks+=3;}}
console.log(`PASS accepted TypeScript verification ${checks} assertions; ${vectors.length} network configurations; no financial actions`);
