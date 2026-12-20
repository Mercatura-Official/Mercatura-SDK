// SPDX-License-Identifier: MIT
// Maintainer-only accepted TypeScript verification; never a Go runtime dependency.
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {fileURLToPath} from 'node:url';
import path from 'node:path';
import * as sdk from '../sdk/typescript/dist/esm/index.js';
import {canonicalExchange,networkScope} from '../sdk/typescript/dist/esm/exchange-models.js';
const root=path.dirname(path.dirname(fileURLToPath(import.meta.url)));
let checks=0;
for(const file of process.argv.slice(2)){
 const data=JSON.parse(readFileSync(file,'utf8'));
 for(const v of data.identities){assert.equal(sdk.WalletIdentity.decode(v.encoded).encode(),v.encoded);checks++;}
 for(const v of data.scopes){const profile=new sdk.NetworkParameters(v.network,{...(v.challenge?{signetChallenge:Uint8Array.from(Buffer.from(v.challenge,'hex'))}:{})});assert.equal(canonicalExchange(networkScope(profile)),v.encoded);checks++;}
 for(const v of data.canonical){const value=new sdk.JSONRPCCodec().loads(Buffer.from(v.input));assert.equal(canonicalExchange(value),v.expected);checks++;}
}
assert.equal(checks,32);
console.log('PASS accepted TypeScript verifies actual Go public storage exports:',checks,'checks; no native secrets, database mutation or financial activity');
