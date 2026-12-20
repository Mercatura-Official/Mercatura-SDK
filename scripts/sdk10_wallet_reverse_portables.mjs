// SPDX-License-Identifier: MIT
// Maintainer-only actual TypeScript producer; explicitly public synthetic seeds.
import fs from 'node:fs';import path from 'node:path';import * as sdk from '../sdk/typescript/dist/esm/index.js';
const root=path.resolve(new URL('..',import.meta.url).pathname),directory=path.resolve(process.argv[2]),manifest=JSON.parse(fs.readFileSync(path.join(directory,'manifest.json'),'utf8')),profile=new sdk.NetworkParameters('regtest');
const native=await sdk.NativeLibrary.load({addonPath:path.join(root,'sdk/typescript/dist/native/mercatura.node'),libraryPath:path.join(root,'build/sdk7-native-install/lib/libmercatura.so.1.0.0'),addonSHA256:'02ee6c94a15a111a50e1f5738d7b3ca6dd1029e67c8885dd9871e8195d8cb5e8',librarySHA256:'d1a9045178cb86fc408885e88a63addbbe0740e336d826f18cca7c5564f413e2'}),publish=(name,value)=>fs.writeFileSync(path.join(directory,name),value,{flag:'wx',mode:0o600});
try{const master=await native.importSeed(Buffer.from(manifest.seed,'hex'));try{
publish('typescript.pqseed',await master.exportPortable(profile.genesisBytes,1,[0,3,1],{consent:true}));
const container=sdk.StandardPSBT.parse(fs.readFileSync(path.join(directory,'go-signed.psbt'))),pair=await master.deriveStandard(profile.genesisBytes,0,0,0);
try{const maps=[];for(let i=0;i<container.inputMaps.length;i++){const values=new Map(container.inputMaps[i].map(([k,v])=>[Buffer.from(k).toString('hex'),v]));values.set('fc094d657263617475726101',await pair.publicKey.export());values.set('fc094d657263617475726102',await pair.secretKey.sign(await sdk.standardAuthDigest(native,profile,container.unsigned,container.previousOutputs(),i),sdk.standardContext()));maps.push([...values].sort(([a],[b])=>a<b?-1:a>b?1:0).map(([k,v])=>[Buffer.from(k,'hex'),v]));}
const signed=new sdk.StandardPSBT(container.globalMap,maps,container.outputMaps),raw=await signed.finalize(native,profile,{limits:new sdk.FeeLimits(new sdk.Amount(100n),new sdk.FeeRate(1n,100n))});publish('typescript-signed.psbt',Buffer.from(signed.encode(),'base64'));publish('typescript-signed.raw',raw);
}finally{pair.secretKey.close();pair.publicKey.close();}}finally{master.close();}
const child=await native.importSeed(Buffer.alloc(32,0x42));try{publish('typescript.pqkey',await child.exportPortable(profile.genesisBytes,2,[],{consent:true}));}finally{child.close();}
console.log(JSON.stringify({status:'PASS',producer:'accepted unchanged TypeScript',artifacts:5}));}finally{native.close();}
