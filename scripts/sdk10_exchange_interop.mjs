// SPDX-License-Identifier: MIT
// Accepted TypeScript public-format verifier; maintainer-only, no Go dependency.
import fs from'node:fs';import path from'node:path';import assert from'node:assert/strict';
import * as sdk from'../sdk/typescript/dist/esm/index.js';
import{allocateNetworkFee}from'../sdk/typescript/dist/esm/exchange-fee-policy.js';
import{canonicalJSON}from'../sdk/typescript/dist/esm/canonical-json.js';
import{eventJSON}from'../sdk/typescript/dist/esm/event-store.js';
const root=path.resolve(process.argv[2]),codec=new sdk.JSONRPCCodec({responseLimit:33554432,depthLimit:32}),read=name=>codec.loads(fs.readFileSync(path.join(root,name))),go=read('GO_PUBLIC.json'),profile=sdk.networkParameters('regtest',{mercaweaveHeight:0n});let checks=0;
const equal=(a,b)=>assert.equal(canonicalJSON(a),canonicalJSON(b));
const policy=new sdk.ConfirmationPolicy();equal(policy.toRecord(),go.policy);checks++;
for(const v of go.fee_vectors){const result=allocateNetworkFee(new sdk.Amount(v.fee),v.members.map(m=>({operationId:m.operation_id,units:m.units})),v.method);equal(Object.fromEntries([...result].map(([id,units])=>[id,units.units])),v.shares);checks++;}
for(const v of go.evaluations){const result=policy.evaluate(new sdk.Amount(1000n),v.observation,{coinbase:v.coinbase,accountingReady:true});for(const[key,value]of Object.entries(result))equal(value,v.evaluation[key]);checks++;}
const m=read('manifest.json'),manifest=new sdk.OfflineCustodyManifest(m.custody_id,sdk.Address.parse(m.owner_anchor,profile),m.addresses.map(a=>sdk.Address.parse(a,profile)),m.backup_sha256,m.recovery_test_id,m.snapshot_tip,m.snapshot_height);assert.equal(manifest.digest,go.manifest_digest);checks++;
const original=read('imported-original.json'),tx=sdk.decodeTransaction(Buffer.from(original.raw,'hex'));assert.equal(tx.txid.value,go.original_txid);assert.equal(tx.wtxid.value,go.original_wtxid);checks++;assert.equal(tx.metrics.serialized,go.original_serialized_bytes);assert.equal(tx.metrics.weight,go.original_weight);checks++;
const signed=read('signed-psbt.json'),psbt=sdk.StandardPSBT.parse(signed.psbt);assert.equal(psbt.encode(),signed.psbt);assert.equal(psbt.unsigned.txid.value,go.unsigned_psbt_txid);checks++;
const envelope=sdk.TreasuryEnvelope.fromJSON(go.treasury_envelope_canonical);equal(envelope.toRecord(),signed);assert.equal(envelope.toJSONString(),go.treasury_envelope_canonical);checks++;
const event=codec.loads(Buffer.from(go.event_body,'ascii'));assert.equal(eventJSON(event),go.event_body);assert.equal(event.payload.exact_units,9007199254740993n);checks++;
const members=[{operation_id:'reverse-a',units:471n},{operation_id:'reverse-b',units:829n},{operation_id:'reverse-c',units:1n}],shares=allocateNetworkFee(new sdk.Amount(37n),members.map(m=>({operationId:m.operation_id,units:m.units})),'proportional'),reverse=new sdk.TreasuryEnvelope({exact_units:9007199254740993n,note:'MercaWeave café 🌐 <>&\n',financial_authorization:false}).toJSONString();
const result={status:'PASS',producer:'TypeScript',checks,fee_vectors:go.fee_vectors.length,settlement_vectors:go.evaluations.length,policy:policy.toRecord(),manifest_digest:manifest.digest,original_txid:tx.txid.value,reverse_fee:{fee:37n,members,shares:Object.fromEntries([...shares].map(([id,units])=>[id,units.units]))},reverse_envelope:reverse,event_body:eventJSON(event),scope:'Public protocol/accounting/portable PSBT parsing and original byte identity; actual signatures independently accepted by owned pinned Core'};
fs.writeFileSync(path.join(root,'TYPESCRIPT_PUBLIC.json'),canonicalJSON(result,33554432)+'\n',{mode:0o600});process.stdout.write('PASS TypeScript '+checks+'checks; public formats only\n');
