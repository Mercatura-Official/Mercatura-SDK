// SPDX-License-Identifier: MIT
// Maintainer-only accepted TypeScript verification of actual new Go signatures.
// Public synthetic byte119 seed only; no network or application runtime service.
import fs from'node:fs';import path from'node:path';import assert from'node:assert/strict';import{createHash}from'node:crypto';
import * as sdk from'../sdk/typescript/dist/esm/index.js';
const root=path.resolve(new URL('..',import.meta.url).pathname),directory=path.resolve(process.argv[2]),profile=sdk.networkParameters('regtest',{mercaweaveHeight:0n}),hex=value=>Buffer.from(value).toString('hex'),results=[];
const native=await sdk.NativeLibrary.load({addonPath:path.join(root,'sdk/typescript/dist/native/mercatura.node'),libraryPath:path.join(root,'build/sdk7-native-install/lib/libmercatura.so'),addonSHA256:'02ee6c94a15a111a50e1f5738d7b3ca6dd1029e67c8885dd9871e8195d8cb5e8',librarySHA256:'d1a9045178cb86fc408885e88a63addbbe0740e336d826f18cca7c5564f413e2'});
try{
for(const name of fs.readdirSync(directory).filter(n=>/^GO-.*-PUBLIC\.json$/.test(n)).sort()){
const data=JSON.parse(fs.readFileSync(path.join(directory,name),'utf8'));assert.equal(data.financial_authorization,false);assert.equal(data.synthetic_public_seed_fixture_byte,119);
const records=sdk.GroupRecords.parse(Buffer.from(data.group_records,'hex'),profile),certificate=sdk.MonitoringCertificate.parse(Buffer.from(data.monitoring_certificate,'hex'));
await certificate.verify(records,native,{trustedCommitment:Buffer.from(data.trusted_monitoring_commitment,'hex')});
const master=await native.importSeed(new Uint8Array(32).fill(119));try{await records.verifyPrivate(master);}finally{master.close();}
assert.equal(records.entries.length,128);const container=sdk.GroupPSBT.parse(data.signed_psbt),limits=new sdk.FeeLimits(new sdk.Amount(2000n),new sdk.FeeRate(1n,1n));
assert.equal(hex(await container.finalize(native,profile,{limits,candidateHeight:201n})),data.raw);assert.equal(container.unsigned.txid.value,data.txid);
const inspection=await container.inspect(native,profile,{candidateHeight:201n});assert.ok(inspection.complete.every(Boolean));assert.equal(inspection.prepared.groups.length,2);assert.equal(container.encode(),data.signed_psbt);
results.push({file:name,sha256:createHash('sha256').update(fs.readFileSync(path.join(directory,name))).digest('hex'),records:128,group_signatures:2,standard_signatures:1,monitoring_signature:true,exact_original_bytes:true,status:'PASS'});
}
assert.equal(results.length,4);assert.equal(native.info.resources,1);console.log(JSON.stringify({status:'PASS',source:'accepted unchanged TypeScript on qualified Node22',results}));
}finally{native.close();}
