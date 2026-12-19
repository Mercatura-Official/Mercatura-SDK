// SPDX-License-Identifier: MIT
/** Add focused evidence without repeating unchanged SQLite capacity or prior suites. */
import assert from 'node:assert/strict';
import {readFile,writeFile,copyFile} from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {createHash} from 'node:crypto';
import path from 'node:path';
const root=process.cwd(),pkg=path.join(root,'sdk/typescript'),out=path.join(root,'.qualification/sdk9/package-6'),runs=[];
function run(node,args,cwd,filename){const result=spawnSync(node,['--no-addons','--test','--test-timeout=30000',...args],{cwd,env:{...process.env,SDK_QUALIFICATION_ROOT:path.join(root,'.qualification/sdk9')},encoding:'utf8',timeout:60000,maxBuffer:8*1024*1024});return writeFile(path.join(out,filename),(result.stdout??'')+(result.stderr??'')).then(()=>{assert.equal(result.error,undefined);assert.equal(result.signal,null);assert.equal(result.status,0,filename);const text=(result.stdout??'')+(result.stderr??'');const count=Number(/(?:# |ℹ )?pass\s+(\d+)/u.exec(text)?.[1]);assert.match(text,/fail 0/);return{pass:count,unselected_tests:Number(/(?:# |ℹ )?skipped\s+(\d+)/u.exec(text)?.[1]??0),log:path.relative(root,path.join(out,filename))};});}
for(const[major,version]of[[22,'22.24.0'],[24,'24.24.0']]){
 const node=path.join(root,`.qualification/sdk9-10/toolchains/node-v${version}-linux-x64/bin/node`);
 const sourceCore=await run(node,['--test-name-pattern=unfinalized Core PSBT',path.join(pkg,'tests/transactions.test.mjs')],root,`supplement-source-core-${major}.txt`);assert.equal(sourceCore.pass,1);
 const sourceVectors=await run(node,[path.join(pkg,'tests/blockchain-vectors.test.mjs')],root,`supplement-source-vectors-${major}.txt`);assert.equal(sourceVectors.pass,3);runs.push({scope:'source',node:version,core:sourceCore,vectors:sourceVectors});
 for(const format of['esm','cjs']){
  const folder=path.join(out,`consumer-${major}`);await copyFile(path.join(pkg,'tests/vectors/blockchain-v1.json'),path.join(folder,'vectors/blockchain-v1.json'));
  for(const name of['transactions','blockchain-vectors']){
   let body=await readFile(path.join(pkg,`tests/${name}.test.mjs`),'utf8');if(format==='cjs')body="import{createRequire as __sdkCreateRequire}from'node:module';const __sdkRequire=__sdkCreateRequire(import.meta.url);\n"+body;
   body=body.replace(/import\s*\{([^}]+)\}\s*from\s*'\.\.\/dist\/esm\/([^']+)\.js';/g,(_match,names)=>format==='esm'?`import{${names}}from'@mercatura/sdk';`:`const {${names.replace(/\s+as\s+/g,':')}}=__sdkRequire('@mercatura/sdk');`);
   await writeFile(path.join(folder,`${name}-supplement-${format}.test.mjs`),body);
  }
  const core=await run(node,['--test-name-pattern=unfinalized Core PSBT',path.join(folder,`transactions-supplement-${format}.test.mjs`)],folder,`supplement-core-${major}-${format}.txt`);assert.equal(core.pass,1);
  const vectors=await run(node,[path.join(folder,`blockchain-vectors-supplement-${format}.test.mjs`)],folder,`supplement-vectors-${major}-${format}.txt`);assert.equal(vectors.pass,3);runs.push({scope:'installed',node:version,format,core,vectors});
 }
}
const result={schema_version:1,status:'PASS',source_executions:8,installed_executions:16,new_framework_cases:4,shared_frozen_vector_cases:40,unselected_cases:'Other transaction tests intentionally not selected in this supplement; unchanged completed91-case installed evidence is retained, with no skipped mandatory gate',runs,input_sha256:Object.fromEntries(await Promise.all(['tests/transactions.test.mjs','tests/blockchain-vectors.test.mjs','tests/vectors/blockchain-v1.json'].map(async f=>[f,createHash('sha256').update(await readFile(path.join(pkg,f))).digest('hex')])))};
await writeFile(path.join(out,'SUPPLEMENT_RESULT.json'),JSON.stringify(result,null,2)+'\n');console.log('PASS:8focused source and16installed supplemental executions;40frozen vector cases; prior unchanged evidence reused');
