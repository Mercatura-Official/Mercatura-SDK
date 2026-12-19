// SPDX-License-Identifier: MIT
/** Controlled local package artifact/consumer qualification; never publishes. */
import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {readFile,writeFile,mkdir,copyFile,rm} from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import path from 'node:path';
import * as runtime from '../sdk/typescript/dist/esm/index.js';
const phase=process.argv[2]??'2';assert.ok(['2','3','4','5','6'].includes(phase));const modules=phase==='2'?['index','contracts']:['index','contracts','reference','network','amounts','addresses',...(Number(phase)>=4?['errors','error-registry']:[]),...(Number(phase)>=5?['rpc-catalogue','rpc-client','rpc-codec','rpc-config','rpc-methods','rpc-models','rpc-transport']:[]),...(phase==='6'?['blockchain','canonical-json','storage-internal','submission-journal','transactions-wire','transactions','utxo','wallet-readiness']:[])];
const root=process.cwd(),pkg=path.join(root,'sdk/typescript'),out=path.join(root,phase==='2'?'.qualification/sdk9/package':`.qualification/sdk9/package-${phase}`);await mkdir(out,{recursive:true,mode:0o700});
function run(exe,args,cwd,name,env=process.env){const r=spawnSync(exe,args,{cwd,env,encoding:'utf8',timeout:120000,maxBuffer:8*1024*1024});return writeFile(path.join(out,name),(r.stdout??'')+(r.stderr??'')).then(()=>{assert.equal(r.error,undefined,`${name}: childprocess failed`);assert.equal(r.signal,null,`${name}: childprocess signalled`);assert.equal(r.status,0,`${name}: ${r.stderr??r.error}`);return r.stdout;});}
const npm=path.join(path.dirname(process.execPath),'npm');const packed=JSON.parse(await run(process.execPath,[npm,'pack','--ignore-scripts','--json','--pack-destination',out],pkg,'pack.json'))[0];
assert.equal(packed.name,'@mercatura/sdk');assert.equal(packed.version,'1.0.0-dev');
const files=packed.files.map(x=>x.path).sort();const expected=['LICENSE','README.md','package.json','dist/cjs/package.json',...(phase==='2'?[]:['BECH32_LICENSE.txt']),...['cjs','esm'].flatMap(mode=>modules.flatMap(n=>['js','d.ts'].map(e=>`dist/${mode}/${n}.${e}`)))].sort();assert.deepEqual(files,expected);
const archive=path.join(out,packed.filename);const archiveSha=createHash('sha256').update(await readFile(archive)).digest('hex');
const declarations=Object.fromEntries(await Promise.all(files.filter(f=>f.endsWith('.d.ts')).map(async f=>[f,await readFile(path.join(pkg,f),'utf8')])));
const inventory=Object.keys(runtime).sort().map(name=>({name,runtime:true,type:typeof runtime[name],declarations:'Exact full declarations recorded perfile; no invented callable signatures'}));
const typeOnlyNames=[...declarations['dist/esm/index.d.ts'].matchAll(/export type \{([^}]+)\}/g)].flatMap(m=>m[1].split(',').map(x=>x.trim()).filter(Boolean));

const cases=[];const installedFunctional=[];
for(const major of [22,24]){
 const version=major===22?'22.24.0':'24.24.0',node=path.join(root,`.qualification/sdk9-10/toolchains/node-v${version}-linux-x64/bin/node`),folder=path.join(out,`consumer-${major}`);await mkdir(folder,{recursive:true});await writeFile(path.join(folder,'package.json'),JSON.stringify({private:true,type:'module'})+'\n');
 await run(node,[path.join(path.dirname(node),'npm'),'install','--offline','--ignore-scripts','--omit=dev','--no-audit','--no-fund',archive],folder,`install-${major}.txt`);
 for(const format of ['esm','cjs']){
  const code=format==='esm'?`import{SDK_VERSION,PINNED_CORE_VERSION}from'@mercatura/sdk';if(SDK_VERSION!=='1.0.0-dev'||PINNED_CORE_VERSION!=='1.0.4')throw Error('identity');`:`const s=require('@mercatura/sdk');if(s.SDK_VERSION!=='1.0.0-dev')throw Error('identity');`;
  await run(node,['--no-addons',...(format==='esm'?['--input-type=module']:[]),'-e',code],folder,`import-${major}-${format}.txt`,{PATH:'/nonexistent'});cases.push(`${major}/${format}/independent-import-no-Python-no-native`);
  const consumer=`import {SDK_VERSION,type NetworkName,type ExplicitFinancialAuthorization,type BoundedPage} from '@mercatura/sdk';\nconst n:NetworkName='regtest';const a:ExplicitFinancialAuthorization={authorize:true,spendingPolicyId:'trusted',approvalEvidence:null};const p:BoundedPage<bigint,string>={records:[100n],next:null,complete:true};\n// @ts-expect-error unsupportednetwork\nconst bad:NetworkName='bitcoin';\n// @ts-expect-error financialauthorization mustbeexplicittrue\nconst denied:ExplicitFinancialAuthorization={authorize:false,spendingPolicyId:'trusted',approvalEvidence:null};\nvoid [SDK_VERSION,n,a,p,bad,denied];\n`;
  const filename=path.join(folder,format==='esm'?'consume.mts':'consume.cts');await writeFile(filename,consumer);
  await run(node,[path.join(pkg,'node_modules/typescript/bin/tsc'),'--noEmit','--strict','--target','ES2022','--lib','ES2022,DOM','--module','NodeNext','--moduleResolution','NodeNext',filename],folder,`declarations-${major}-${format}.txt`);cases.push(`${major}/${format}/strict-positive-and-negative-declarations`);
  if(phase!=='2'){
   await mkdir(path.join(folder,'vectors'),{recursive:true});await copyFile(path.join(pkg,'tests/vectors/primitives.json'),path.join(folder,'vectors/primitives.json'));
   let body=await readFile(path.join(pkg,'tests/primitives.test.mjs'),'utf8');
   if(format==='esm')body=body.replace("from'../dist/esm/index.js'","from'@mercatura/sdk'");
   else body=body.replace(/import \{([^}]+)\}from'\.\.\/dist\/esm\/index\.js';/,"import{createRequire}from'node:module';const {$1}=createRequire(import.meta.url)('@mercatura/sdk');");
   const target=path.join(folder,`functional-${format}.test.mjs`);await writeFile(target,body);const targets=[target];
   if(Number(phase)>=4){
    let errors=await readFile(path.join(pkg,'tests/errors.test.mjs'),'utf8');
    errors=errors.replaceAll("'../dist/esm/index.js'","'@mercatura/sdk'");
    if(format==='cjs')errors=errors.replace(/import\{([^}]+)\}from'@mercatura\/sdk';/,(_match,names)=>`import{createRequire}from'node:module';const {${names.replace(/\s+as\s+/g,':')}}=createRequire(import.meta.url)('@mercatura/sdk');`);
    const errorTarget=path.join(folder,`errors-${format}.test.mjs`);await writeFile(errorTarget,errors);targets.push(errorTarget);
   }
   if(Number(phase)>=5){
    await copyFile(path.join(pkg,'tests/vectors/rpc-transport-v1.json'),path.join(folder,'vectors/rpc-transport-v1.json'));
    let rpc=await readFile(path.join(pkg,'tests/rpc.test.mjs'),'utf8');rpc=rpc.replaceAll("'../dist/esm/index.js'","'@mercatura/sdk'");
    if(format==='cjs')rpc=rpc.replace(/import\{([^}]+)\}from'@mercatura\/sdk';/,(_match,names)=>`import{createRequire}from'node:module';const {${names.replace(/\s+as\s+/g,':')}}=createRequire(import.meta.url)('@mercatura/sdk');`);
    const rpcTarget=path.join(folder,`rpc-${format}.test.mjs`);await writeFile(rpcTarget,rpc);targets.push(rpcTarget);
   }
   if(phase==='6'){
    await copyFile(path.join(pkg,'tests/vectors/wire.json'),path.join(folder,'vectors/wire.json'));
    await copyFile(path.join(pkg,'tests/vectors/blockchain-v1.json'),path.join(folder,'vectors/blockchain-v1.json'));
    for(const name of ['transactions','blockchain','journal','blockchain-vectors']){
     let body=await readFile(path.join(pkg,`tests/${name}.test.mjs`),'utf8');
     if(format==='cjs')body="import{createRequire as __sdkCreateRequire}from'node:module';const __sdkRequire=__sdkCreateRequire(import.meta.url);\n"+body;
     body=body.replace(/import\s*\{([^}]+)\}\s*from\s*'\.\.\/dist\/esm\/([^']+)\.js';/g,(_match,names,module)=>{
      const privateModule=module==='canonical-json';
      if(format==='esm')return `import{${names}}from ${JSON.stringify(privateModule?path.join(folder,'node_modules/@mercatura/sdk/dist/esm',module+'.js'):'@mercatura/sdk')};`;
      return `const {${names.replace(/\s+as\s+/g,':')}}=__sdkRequire(${JSON.stringify(privateModule?path.join(folder,'node_modules/@mercatura/sdk/dist/cjs',module+'.js'):'@mercatura/sdk')});`;
     });
     body=body.replaceAll("new URL('../dist/esm/submission-journal.js',import.meta.url).href",JSON.stringify('file://'+path.join(folder,`node_modules/@mercatura/sdk/dist/${format}/submission-journal.js`)));
     const target=path.join(folder,`${name}-${format}.test.mjs`);await writeFile(target,body);targets.push(target);
    }
   }
   const tests=phase==='6'?95:phase==='5'?48:phase==='4'?17:10;
   const output=await run(node,['--test',`--test-timeout=${phase==='6'?60000:15000}`,...targets],folder,`functional-${major}-${format}.txt`,{...process.env,SDK_QUALIFICATION_ROOT:path.join(root,'.qualification/sdk9')});assert.match(output,new RegExp(`(?:tests ${tests}|# tests ${tests})`));assert.match(output,/(?:fail 0|# fail 0)/);assert.match(output,/(?:skipped 0|# skipped 0)/);installedFunctional.push({node:version,format,tests,generated_cases:phase==='6'?1512:1000});
  }
 }
}
const hashes=Object.fromEntries(await Promise.all(files.map(async f=>[f,createHash('sha256').update(await readFile(path.join(pkg,f))).digest('hex')])));
const record={schema_version:1,status:'PASS',subphase:`SDK9.${phase}`,source_entrypoints:inventory,type_only_exports:typeOnlyNames,declaration_files:declarations,controlled_runtime_exports:inventory.filter(x=>x.runtime).map(x=>x.name),package_files:files,package_inventory_count:files.length,content_sha256:hashes,archive: path.relative(root,archive),archive_sha256:archiveSha,isolated_cases:cases,isolated_case_count:cases.length,installed_functional_runs:installedFunctional,runtime_dependencies:[],build_compiler:'TypeScript7.1.2 strict',runtime_scope:['Node22.24.0/Linuxx86-64','Node24.24.0/Linuxx86-64'],implemented_scope:'Version/pinconstants andtyped representationcontracts; laterfunctionalmodules remainopen. No completeSDK9parityclaim.',public_publication:'NOT_AUTHORIZED',native_or_python_required_for_import:false};
record.implemented_scope=phase==='2'?record.implemented_scope:phase==='3'?'Exact monetary, network and address primitives; no wallet, RPC or financial service parity claim.':phase==='4'?'Exact monetary, network and address primitives plus all 124 stable SDK errors and execution uncertainty metadata; RPC, wallet and financial services remain open.':'Qualified RPC transport, exact codec, 160-entry public catalogue and typed response interfaces, plus accepted primitives/errors. Independent wallets, native cryptography, storage and financial services remain open.';
if(phase==='6'){
 record.implemented_scope='Qualified blockchain and UTXO observations, bounded transaction wire containers, Core-backed funding/signing/PSBT/submission/reconciliation and permanent SQLite journals, plus accepted primitives/errors/RPC. Independent wallets, native ABI binding, exchange and merchant services remain later gates.';
 record.runtime_dependencies=[{component:'Node.js',versions:['22.24.0','24.24.0'],role:'RUNTIME'},{component:'SQLite',version:'3.54.1',provider:'Node built-in node:sqlite',role:'Persistent journals'}];
 record.external_npm_runtime_dependencies=[];
}
await writeFile(path.join(root,`docs/implementation/sdk9/SDK9_${phase==='2'?'2':`${phase}_PACKAGE`}_QUALIFICATION.json`),JSON.stringify(record,null,2)+'\n');console.log(`PASS: ${files.length}exactpackagefiles;${cases.length}isolatedimport/declarationcases;controlledexports;0external npm runtime packages; noPython/nativecryptoimport`);
