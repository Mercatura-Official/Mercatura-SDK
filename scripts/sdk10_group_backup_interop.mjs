// SPDX-License-Identifier: MIT
// Maintainer-only accepted TypeScript verification; no Go runtime dependency.
import fs from'node:fs';import path from'node:path';import assert from'node:assert/strict';import{createHash}from'node:crypto';
import * as sdk from'../sdk/typescript/dist/esm/index.js';
const root=path.resolve(new URL('..',import.meta.url).pathname),directory=path.resolve(process.argv[2]),m=JSON.parse(fs.readFileSync(path.join(directory,'manifest.json'),'utf8')),password=Buffer.from(m.password),profile=sdk.networkParameters('regtest',{mercaweaveHeight:0n}),hex=v=>Buffer.from(v).toString('hex');let checks=0;
assert.equal(m.synthetic_owned_fixture_only,true);
const native=await sdk.NativeLibrary.load({addonPath:path.join(root,'sdk/typescript/dist/native/mercatura.node'),libraryPath:path.join(root,'build/sdk7-native-install/lib/libmercatura.so'),addonSHA256:'02ee6c94a15a111a50e1f5738d7b3ca6dd1029e67c8885dd9871e8195d8cb5e8',librarySHA256:'d1a9045178cb86fc408885e88a63addbbe0740e336d826f18cca7c5564f413e2'});
try{
assert.equal(createHash('sha256').update(fs.readFileSync(path.join(directory,'go-group.backup'))).digest('hex'),m.backup_sha256);checks++;
const restored=await sdk.restoreBackup(path.join(directory,'go-group.backup'),path.join(directory,'typescript-restored-'+(process.argv[3]??'2')),password,profile,{native,authorize:true});checks++;
const database=await sdk.WalletDatabase.open(path.join(restored,'wallet.sqlite'));let wallet;
try{
assert.equal(database.identity.encode(),m.identity);checks++;const rows=database.addressPage({limit:1024});assert.equal(rows.length,193);assert.equal(rows.length,m.addresses.length);checks++;
for(let i=0;i<rows.length;i++){const row=rows[i],v=m.addresses[i];assert.equal(row.sequence,BigInt(v.sequence));assert.equal(row.recordId,v.record_id);assert.equal(row.operationId,v.operation);assert.equal(row.keySequence,v.key_sequence?BigInt(v.key_sequence):null);assert.equal(row.address,v.address);assert.equal(hex(row.script),v.script);assert.equal(row.origin,v.origin);checks++;}
const store=new sdk.WalletStateStore(database),state=store.checkpoint('__sdk6_recovery').cursor;assert.equal(state.phase,'RECONCILIATION_REQUIRED');assert.equal(state.freshness,'UNKNOWN');assert.equal(state.issuance_evidence,null);assert.equal(state.financial_evidence,null);assert.equal(sdk.backupFreshness(database),'UNKNOWN');checks+=2;
wallet=await sdk.EncryptedWallet.open(database,native);await wallet.unlock(password);checks++;const groups=new sdk.GroupManager(database,{wallet}),page=groups.page({limit:128});assert.equal(page.length,3);checks++;
const formats=JSON.parse(fs.readFileSync(path.join(directory,'GO_ATTESTATION_FORMATS.json'),'utf8'));assert.equal(formats.source_manifest_sha256,createHash('sha256').update(fs.readFileSync(path.join(directory,'manifest.json'))).digest('hex'));assert.equal(formats.format_selection_required,true);checks++;
for(const want of m.groups){const group=page.find(g=>g.recordId===want.record_id);assert.ok(group);const selected=formats.groups.find(v=>v.record_id===want.record_id);assert.ok(selected);assert.equal(selected.python_v1,want.issuance_digest);assert.notEqual(selected.python_v1,selected.typescript_v1);assert.equal(sdk.groupIssuanceDigest(groups,group),selected.typescript_v1);checks++;}
const records=await groups.publicRecords({authorize:true});assert.equal(hex(records.encode()),hex(fs.readFileSync(path.join(directory,'go-group.records'))));checks++;
const certificate=sdk.MonitoringCertificate.parse(fs.readFileSync(path.join(directory,'go-group.certificate')));await certificate.verify(records,native,{trustedCommitment:Buffer.from(m.trusted_monitoring_commitment,'hex')});checks++;
const ticket=new sdk.PSBTApproval(m.psbt_operation,m.psbt_claim,m.unsigned_txid),controller=new sdk.GroupWalletPSBT(groups,BigInt(m.candidate_height)),result=await controller.result(ticket),limits=new sdk.FeeLimits(new sdk.Amount(30n),new sdk.FeeRate(1n,100n));assert.equal(hex(await result.finalize(native,profile,{limits,candidateHeight:BigInt(m.candidate_height)})),m.signed_raw);checks++;assert.equal(hex(store.signedEvidence(ticket.operation).raw),m.signed_raw);checks++;
await sdk.createBackup(wallet,path.join(directory,'typescript-group.backup'),password,{authorize:true});checks++;
}finally{if(wallet)wallet.close();database.close();}
const container=sdk.GroupPSBT.parse(fs.readFileSync(path.join(directory,'go-group-signed.psbt'))),limits=new sdk.FeeLimits(new sdk.Amount(30n),new sdk.FeeRate(1n,100n));assert.equal(hex(await container.finalize(native,profile,{limits,candidateHeight:BigInt(m.candidate_height)})),m.signed_raw);checks++;
console.log(JSON.stringify({status:'PASS',checks,source:'accepted unchanged TypeScript on qualified Node22',scope:'actual Go authenticated group archive,193 permanent identities,issuance/retirement digests,records MAC,pinned certificate,mixed PSBT/original bytes,recovery holds;reverse TypeScript authenticated archive produced',reverse_backup_sha256:createHash('sha256').update(fs.readFileSync(path.join(directory,'typescript-group.backup'))).digest('hex')}));
}finally{native.close();password.fill(0);}
