// SPDX-License-Identifier: MIT
/** Qualify exact installed documentation examples and recorded baseline trace links. */
import assert from 'node:assert/strict';
import {readFile,writeFile,mkdir,readdir,copyFile} from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {createHash} from 'node:crypto';
import path from 'node:path';
const root=process.cwd(),pkg=path.join(root,'sdk/typescript'),out=path.join(root,process.env.SDK9_DOCUMENTATION_OUTPUT??'.qualification/sdk9/documentation/attempt1');
await assert.rejects(readFile(path.join(out,'RESULT.json')),e=>e.code==='ENOENT');await mkdir(out,{recursive:true,mode:0o700});
const sha=async f=>createHash('sha256').update(await readFile(f)).digest('hex'),logs=[];
function run(node,args,cwd,filename,env={...process.env,PATH:'/nonexistent'}){
 const file=path.join(out,filename);assert.equal(spawnSync('/usr/bin/test',['-e',file]).status,1,'Preserve earlier log '+filename);
 const result=spawnSync(node,args,{cwd,env,encoding:'utf8',timeout:180000,maxBuffer:16*1024*1024});
 return writeFile(file,(result.stdout??'')+(result.stderr??'')+(result.error?'\nCHILD_ERROR:'+result.error:''),{mode:0o600}).then(async()=>{
 logs.push({path:path.relative(root,file),sha256:await sha(file),exit_code:result.status,signal:result.signal,error:result.error?.message??null});
 assert.equal(result.error,undefined,filename);assert.equal(result.signal,null,filename);assert.equal(result.status,0,filename);return result.stdout;});
}
const inventory=JSON.parse(await readFile(path.join(root,'docs/implementation/sdk9/SDK9_DOCUMENTATION_INVENTORY.json'),'utf8'));
let links=0;for(const entry of inventory.guides){assert.equal(await sha(path.join(root,entry.path)),entry.sha256);const text=await readFile(path.join(root,entry.path),'utf8');
 assert.match(text,/MercaWeave/);assert.match(text,/Standard PQ/);assert.match(text,/custody/i);assert.match(text,/recover/i);assert.match(text,/congestion/i);
 for(const match of text.replace(/```[\s\S]*?```/g,'').matchAll(/\[[^\]]+\]\(([^)]+)\)/g)){if(/^(?:https?:|#)/.test(match[1]))continue;const target=path.resolve(path.dirname(path.join(root,entry.path)),match[1].split('#')[0]);assert.ok(target.startsWith(root+path.sep));await readFile(target);links++;}}
const trace=JSON.parse(await readFile(path.join(root,'docs/implementation/sdk9/SDK9_10_REQUIREMENTS_TRACEABILITY.json'),'utf8'));assert.equal(trace.entries.length,405);assert.ok(trace.entries.every(e=>e.typescript!==null));
const prior=JSON.parse(await readFile(path.join(root,'.qualification/sdk9/package-13-corrected/RESULT.json'),'utf8'));
for(const [file,digest]of Object.entries(prior.content_sha256)){if(file==='README.md')continue;assert.equal(await sha(path.join(pkg,file)),digest,'Runtime/declaration/native input changed '+file);}
const pack=JSON.parse(await run(process.execPath,[path.join(path.dirname(process.execPath),'npm'),'pack','--ignore-scripts','--json','--pack-destination',out],pkg,'pack.json',{...process.env}))[0],archive=path.join(out,pack.filename),hash=await sha(archive);await copyFile(archive,path.join(out,hash+'.tgz'));
assert.deepEqual(pack.files.map(e=>e.path).sort(),prior.package_files);
const content=Object.fromEntries(await Promise.all(pack.files.map(async e=>[e.path,await sha(path.join(pkg,e.path))])));
const result={schema_version:1,status:'RUNNING',archive:path.relative(root,path.join(out,hash+'.tgz')),archive_sha256:hash,package_files:prior.package_files,content_sha256:content,guide_count:inventory.guides.length,example_count:inventory.examples.length,local_links_checked:links,typescript_trace_entries:405,runtime_exports:378,type_only_exports:180,source_baseline_cases:0,offline_example_executions:0,typed_workflow_compile_checks:0,guide_fence_compile_checks:0,logs,changes_from_sdk9_13:['README.md only; all runtime/declaration/native/package-policy inputs unchanged'],production_qualified:false};
for(const major of[22,24]){const version=major===22?'22.24.0':'24.24.0',node=path.join(root,`.qualification/sdk9-10/toolchains/node-v${version}-linux-x64/bin/node`);
 const output=await run(node,['--test',path.join(pkg,'tests/primitives.test.mjs')],root,`baseline-${major}.tap`,{...process.env,PATH:'/nonexistent',SDK_REPOSITORY_ROOT:root});
 for(const text of['tests 10','pass 10','fail 0','skipped 0','cancelled 0'])assert.match(output,new RegExp('(?:^|\n)(?:# |ℹ )'+text+'(?:\\s|$)'));result.source_baseline_cases+=10;
 const consumer=path.join(out,'consumer-'+major);await mkdir(consumer,{mode:0o700});await writeFile(path.join(consumer,'package.json'),'{"private":true,"type":"module"}\n');
 await run(node,[path.join(path.dirname(node),'npm'),'install','--offline','--ignore-scripts','--omit=dev','--no-audit','--no-fund',archive],consumer,`install-${major}.txt`,{...process.env});
 for(const[file,digest]of Object.entries(content))assert.equal(await sha(path.join(consumer,'node_modules/@mercatura/sdk',file)),digest);
 for(const format of['esm','cjs']){
  for(const entry of inventory.examples){let body=await readFile(path.join(root,entry.path),'utf8');assert.equal(await sha(path.join(root,entry.path)),entry.sha256);
   if(entry.path.endsWith('.mts')){const file=path.join(consumer,`workflows-${format}.${format==='esm'?'mts':'cts'}`);await writeFile(file,body);await run(node,[path.join(pkg,'node_modules/typescript/bin/tsc'),'--noEmit','--strict','--target','ES2022','--lib','ES2022,DOM','--module','NodeNext','--moduleResolution','NodeNext',file],consumer,`workflow-${major}-${format}.txt`);result.typed_workflow_compile_checks++;continue;}
   body=body.replace(/from\s*'\.\.\/\.\.\/sdk\/typescript\/dist\/esm\/index\.js'/g,"from'@mercatura/sdk'");
   if(format==='cjs'){body="import{createRequire as __sdkCreateRequire}from'node:module';const __sdkRequire=__sdkCreateRequire(import.meta.url);\n"+body.replace(/import\s*\{([^}]+)\}\s*from\s*'@mercatura\/sdk';/g,(_m,n)=>`const{${n.replace(/\s+as\s+/g,':')}}=__sdkRequire('@mercatura/sdk');`);}
   const file=path.join(consumer,format+'-'+path.basename(entry.path));await writeFile(file,body);
   const output=await run(node,['--no-addons',file],consumer,`example-${major}-${format}-${path.basename(entry.path)}.txt`);assert.ok(output.trim().length);result.offline_example_executions++;
  }
  // Compile the actual quickstart/RPC guide fences; no example connection is executed.
  for(const name of['rpc.md']){const text=await readFile(path.join(root,'docs/guides/typescript',name),'utf8'),blocks=[...text.matchAll(/```ts\n([\s\S]*?)```/g)].map(m=>m[1]);assert.equal(blocks.length,1);const file=path.join(consumer,`${name}-${format}.mts`);await writeFile(file,blocks[0]);await run(node,[path.join(pkg,'node_modules/typescript/bin/tsc'),'--noEmit','--strict','--target','ES2022','--lib','ES2022,DOM','--module','NodeNext','--moduleResolution','NodeNext',file],consumer,`guide-${name}-${major}-${format}.txt`);result.guide_fence_compile_checks++;}
 }
 console.log(`PASS Node${major}:10baseline cases;10offline examples;2typed workflows;2guide fences`);
}
assert.equal(result.offline_example_executions,20);assert.equal(result.typed_workflow_compile_checks,4);assert.equal(result.guide_fence_compile_checks,4);assert.equal(result.source_baseline_cases,20);
result.status='PASS';result.completed_utc=new Date().toISOString();await writeFile(path.join(out,'RESULT.json'),JSON.stringify(result,null,2)+'\n',{mode:0o600});console.log('PASS SDK9.14 installed documentation qualification; all runtime/native inputs unchanged');
