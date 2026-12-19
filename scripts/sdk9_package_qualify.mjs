// SPDX-License-Identifier: MIT
/** Controlled local package artifact/consumer qualification; never publishes. */
import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {readFile,writeFile,mkdir,copyFile,rm} from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import path from 'node:path';
import * as runtime from '../sdk/typescript/dist/esm/index.js';
const root=process.cwd(),pkg=path.join(root,'sdk/typescript'),out=path.join(root,'.qualification/sdk9/package');await mkdir(out,{recursive:true,mode:0o700});
function run(exe,args,cwd,name,env=process.env){const r=spawnSync(exe,args,{cwd,env,encoding:'utf8',timeout:120000,maxBuffer:8*1024*1024});return writeFile(path.join(out,name),(r.stdout??'')+(r.stderr??'')).then(()=>{assert.equal(r.error,undefined,`${name}: childprocess failed`);assert.equal(r.signal,null,`${name}: childprocess signalled`);assert.equal(r.status,0,`${name}: ${r.stderr??r.error}`);return r.stdout;});}
const npm=path.join(path.dirname(process.execPath),'npm');const packed=JSON.parse(await run(process.execPath,[npm,'pack','--ignore-scripts','--json','--pack-destination',out],pkg,'pack.json'))[0];
assert.equal(packed.name,'@mercatura/sdk');assert.equal(packed.version,'1.0.0-dev');
const files=packed.files.map(x=>x.path).sort();const expected=['LICENSE','README.md','package.json','dist/cjs/package.json',...['cjs','esm'].flatMap(mode=>['index','contracts'].flatMap(n=>['js','d.ts'].map(e=>`dist/${mode}/${n}.${e}`)))].sort();assert.deepEqual(files,expected);
const archive=path.join(out,packed.filename);const archiveSha=createHash('sha256').update(await readFile(archive)).digest('hex');
const declarations=Object.fromEntries(await Promise.all(files.filter(f=>f.endsWith('.d.ts')).map(async f=>[f,await readFile(path.join(pkg,f),'utf8')])));
const inventory=Object.keys(runtime).sort().map(name=>({name,runtime:true,type:typeof runtime[name],declarations:'Exact full declarations recorded perfile; no invented callable signatures'}));
const typeOnlyNames=[...declarations['dist/esm/index.d.ts'].matchAll(/export type \{([^}]+)\}/g)].flatMap(m=>m[1].split(',').map(x=>x.trim()).filter(Boolean));

const cases=[];
for(const major of [22,24]){
 const version=major===22?'22.24.0':'24.24.0',node=path.join(root,`.qualification/sdk9-10/toolchains/node-v${version}-linux-x64/bin/node`),folder=path.join(out,`consumer-${major}`);await mkdir(folder,{recursive:true});await writeFile(path.join(folder,'package.json'),JSON.stringify({private:true,type:'module'})+'\n');
 await run(node,[path.join(path.dirname(node),'npm'),'install','--offline','--ignore-scripts','--omit=dev','--no-audit','--no-fund',archive],folder,`install-${major}.txt`);
 for(const format of ['esm','cjs']){
  const code=format==='esm'?`import{SDK_VERSION,PINNED_CORE_VERSION}from'@mercatura/sdk';if(SDK_VERSION!=='1.0.0-dev'||PINNED_CORE_VERSION!=='1.0.4')throw Error('identity');`:`const s=require('@mercatura/sdk');if(s.SDK_VERSION!=='1.0.0-dev')throw Error('identity');`;
  await run(node,['--no-addons',...(format==='esm'?['--input-type=module']:[]),'-e',code],folder,`import-${major}-${format}.txt`,{PATH:'/nonexistent'});cases.push(`${major}/${format}/independent-import-no-Python-no-native`);
  const consumer=`import {SDK_VERSION,type NetworkName,type ExplicitFinancialAuthorization,type BoundedPage} from '@mercatura/sdk';\nconst n:NetworkName='regtest';const a:ExplicitFinancialAuthorization={authorize:true,spendingPolicyId:'trusted',approvalEvidence:null};const p:BoundedPage<bigint,string>={records:[100n],next:null,complete:true};\n// @ts-expect-error unsupportednetwork\nconst bad:NetworkName='bitcoin';\n// @ts-expect-error financialauthorization mustbeexplicittrue\nconst denied:ExplicitFinancialAuthorization={authorize:false,spendingPolicyId:'trusted',approvalEvidence:null};\nvoid [SDK_VERSION,n,a,p,bad,denied];\n`;
  const filename=path.join(folder,format==='esm'?'consume.mts':'consume.cts');await writeFile(filename,consumer);
  await run(node,[path.join(pkg,'node_modules/typescript/bin/tsc'),'--noEmit','--strict','--target','ES2022','--lib','ES2022,DOM','--module','NodeNext','--moduleResolution','NodeNext',filename],folder,`declarations-${major}-${format}.txt`);cases.push(`${major}/${format}/strict-positive-and-negative-declarations`);
 }
}
const hashes=Object.fromEntries(await Promise.all(files.map(async f=>[f,createHash('sha256').update(await readFile(path.join(pkg,f))).digest('hex')])));
const record={schema_version:1,status:'PASS',subphase:'SDK9.2',source_entrypoints:inventory,type_only_exports:typeOnlyNames,declaration_files:declarations,controlled_runtime_exports:inventory.filter(x=>x.runtime).map(x=>x.name),package_files:files,package_inventory_count:files.length,content_sha256:hashes,archive: path.relative(root,archive),archive_sha256:archiveSha,isolated_cases:cases,isolated_case_count:cases.length,runtime_dependencies:[],build_compiler:'TypeScript7.1.2 strict',runtime_scope:['Node22.24.0/Linuxx86-64','Node24.24.0/Linuxx86-64'],implemented_scope:'Version/pinconstants andtyped representationcontracts; laterfunctionalmodules remainopen. No completeSDK9parityclaim.',public_publication:'NOT_AUTHORIZED',native_or_python_required_for_import:false};
await writeFile(path.join(root,'docs/implementation/sdk9/SDK9_2_QUALIFICATION.json'),JSON.stringify(record,null,2)+'\n');console.log(`PASS: ${files.length}exactpackagefiles;${cases.length}isolatedimport/declarationcases;controlledexports;0runtime dependencies; noPython/nativeimport`);
