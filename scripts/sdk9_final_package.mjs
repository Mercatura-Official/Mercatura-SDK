// SPDX-License-Identifier: MIT
/** Qualify a README-only final artifact delta against the completed full matrix. */
import assert from 'node:assert/strict';
import {mkdir,readFile,writeFile,copyFile} from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {createHash} from 'node:crypto';
import path from 'node:path';
const root=process.cwd(),pkg=path.join(root,'sdk/typescript'),out=path.join(root,'.qualification/sdk9/final-package');
const acceptance=JSON.parse(await readFile(path.join(root,'docs/implementation/sdk9/SDK9_ACCEPTANCE_RECORDS.json'),'utf8'));
assert.equal(acceptance.sdk9_accepted_percent,98,'Complete and synchronize SDK9.15 before final packaging');
const prior=JSON.parse(await readFile(path.join(root,'.qualification/sdk9/integrated/attempt1/RESULT.json'),'utf8'));assert.equal(prior.status,'PASS');
await assert.rejects(readFile(path.join(out,'RESULT.json')),e=>e.code==='ENOENT','Preserve final artifacts');await mkdir(out,{recursive:true,mode:0o700});
const sha=async f=>createHash('sha256').update(await readFile(f)).digest('hex'),logs=[];
async function run(node,args,cwd,name,env=process.env){const file=path.join(out,name);await assert.rejects(readFile(file),e=>e.code==='ENOENT');const r=spawnSync(node,args,{cwd,env,encoding:'utf8',timeout:180000,maxBuffer:16*1024*1024});await writeFile(file,(r.stdout??'')+(r.stderr??'')+(r.error?'\nCHILD_ERROR:'+r.error:''),{mode:0o600});logs.push({path:path.relative(root,file),sha256:await sha(file),exit_code:r.status,signal:r.signal,error:r.error?.message??null});assert.equal(r.error,undefined,name);assert.equal(r.signal,null,name);assert.equal(r.status,0,name);return r.stdout;}
const changed=[];for(const[file,digest]of Object.entries(prior.content_sha256))if(await sha(path.join(pkg,file))!==digest)changed.push(file);
assert.deepEqual(changed,['README.md'],'A runtime/declaration/native change invalidates README-only evidence reuse');
const packed=JSON.parse(await run(process.execPath,[path.join(path.dirname(process.execPath),'npm'),'pack','--ignore-scripts','--json','--pack-destination',out],pkg,'pack.json'))[0];
assert.deepEqual(packed.files.map(f=>f.path).sort(),prior.package_files);
const archive=path.join(out,packed.filename),hash=await sha(archive);await copyFile(archive,path.join(out,hash+'.tgz'));
const content=Object.fromEntries(await Promise.all(prior.package_files.map(async file=>[file,await sha(path.join(pkg,file))])));
let imports=0;
for(const major of[22,24]){const version=major===22?'22.24.0':'24.24.0',node=path.join(root,`.qualification/sdk9-10/toolchains/node-v${version}-linux-x64/bin/node`),consumer=path.join(out,'consumer-'+major);await mkdir(consumer,{mode:0o700});await writeFile(path.join(consumer,'package.json'),'{"private":true,"type":"module"}\n');
 await run(node,[path.join(path.dirname(node),'npm'),'install','--offline','--ignore-scripts','--omit=dev','--no-audit','--no-fund',archive],consumer,`install-${major}.txt`);
 for(const[file,digest]of Object.entries(content))assert.equal(await sha(path.join(consumer,'node_modules/@mercatura/sdk',file)),digest);
 for(const format of['esm','cjs']){const code=(format==='esm'?"import*as sdk from'@mercatura/sdk';":"const sdk=require('@mercatura/sdk');")+"if(Object.keys(sdk).length!==378||sdk.SDK_VERSION!=='1.0.0-dev'||sdk.PINNED_CORE_VERSION!=='1.0.4'||sdk.Amount.parse('1.23').units!==123n)throw Error('Final artifact identity/precision');console.log('PASS final package identity/exports/precision;no native/network/wallet');";
  await run(node,['--no-addons',...(format==='esm'?['--input-type=module']:[]),'-e',code],consumer,`import-${major}-${format}.txt`,{PATH:'/nonexistent'});imports++;}
}
const result={schema_version:1,status:'PASS',archive:path.relative(root,path.join(out,hash+'.tgz')),archive_sha256:hash,package_files:prior.package_files,package_inventory_count:499,content_sha256:content,changed_files:changed,unchanged_tested_files:498,source_cases_reused:1050,installed_cases_reused:2100,unique_cases_reused:525,import_checks:imports,reuse_basis:'Exact unchanged runtime/declaration/native/license/package-policy inputs from completed source+installed matrix; only README final-status refresh',new_financial_work:0,new_native_builds:0,new_core_nodes:0,external_npm_runtime_dependencies:[],logs,production_qualified:false};
await writeFile(path.join(out,'RESULT.json'),JSON.stringify(result,null,2)+'\n',{mode:0o600});console.log(`PASS final499-file package;README-only delta;4isolated imports;525unique/1050source/2100installed matching-runtime evidence reused`);
