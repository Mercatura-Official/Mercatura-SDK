// SPDX-License-Identifier: MIT
/** Full accumulated source and isolated installed TypeScript qualification. */
import assert from 'node:assert/strict';
import {readFile,writeFile,mkdir,readdir,copyFile,open} from 'node:fs/promises';
import {spawn} from 'node:child_process';
import {createHash} from 'node:crypto';
import {pathToFileURL} from 'node:url';
import path from 'node:path';
const root=process.cwd(),pkg=path.join(root,'sdk/typescript'),out=path.join(root,process.env.SDK9_INTEGRATED_OUTPUT??'.qualification/sdk9/integrated/attempt1');
await mkdir(out,{recursive:true,mode:0o700});
const sha=async file=>createHash('sha256').update(await readFile(file)).digest('hex');
const files=(await readdir(path.join(pkg,'tests'))).filter(n=>n.endsWith('.mjs')).sort(),tests=files.filter(n=>n.endsWith('.test.mjs'));
assert.equal(tests.length,64);
const record=process.env.SDK9_INTEGRATED_RESUME==='1'?JSON.parse(await readFile(path.join(out,'PROGRESS.json'),'utf8')):{schema_version:1,status:'RUNNING',subphase:'SDK9.15',test_files:tests,unique_cases:null,source_executions:0,installed_executions:0,contexts:[],logs:[],test_input_sha256:{},python_runtime_required_by_node:false,production_qualified:false};
if(process.env.SDK9_INTEGRATED_RESUME==='1'){assert.equal(record.status,'RUNNING');for(const[file,digest]of Object.entries(record.test_input_sha256))assert.equal(await sha(path.join(root,file)),digest,'Changed resumed test input '+file);}
for(const file of files)record.test_input_sha256['sdk/typescript/tests/'+file]=await sha(path.join(pkg,'tests',file));
for(const file of(await readdir(path.join(pkg,'tests/vectors'))).sort())record.test_input_sha256['sdk/typescript/tests/vectors/'+file]=await sha(path.join(pkg,'tests/vectors',file));
const checkpoint=async()=>await writeFile(path.join(out,'PROGRESS.json'),JSON.stringify(record,null,2)+'\n',{mode:0o600});
async function run(node,args,cwd,name,env=process.env){
 const file=path.join(out,name),log=await open(file,'wx',0o600);let child,error,monitorBusy=false;
 try{
  child=spawn(node,args,{cwd,env,stdio:['ignore',log.fd,log.fd]});
  record.active_job={pid:child.pid??null,started_utc:new Date().toISOString(),log:path.relative(root,file),node,args,cwd};await checkpoint();
  const timer=setTimeout(()=>{error=Error('Owned qualification deadline exceeded');child.kill('SIGKILL');},3600000);
  const monitor=setInterval(async()=>{if(monitorBusy)return;monitorBusy=true;try{if((await log.stat()).size>64*1024*1024){error=Error('Qualification log budget exceeded');child.kill('SIGKILL');}await log.sync();}catch(e){error=e;child.kill('SIGKILL');}finally{monitorBusy=false;}},5000);
  const result=await new Promise(resolve=>{child.once('error',e=>{error=e;});child.once('close',(status,signal)=>resolve({status,signal}));});
  clearTimeout(timer);clearInterval(monitor);while(monitorBusy)await new Promise(resolve=>setTimeout(resolve,10));await log.sync();
  record.logs.push({path:path.relative(root,file),sha256:await sha(file),exit_code:result.status,signal:result.signal,error:error?.message??null});delete record.active_job;await checkpoint();
  assert.equal(error,undefined,name);assert.equal(result.signal,null,name);assert.equal(result.status,0,name);return await readFile(file,'utf8');
 }finally{await log.close();}
}
function counts(output){const result={};for(const key of['tests','pass','fail','cancelled','skipped','todo']){const matches=[...output.matchAll(new RegExp('(?:^|\\n)(?:# |ℹ )'+key+' (\\d+)\\s*(?:\\n|$)','g'))];assert.ok(matches.length,'Missing actual TAP '+key);result[key]=Number(matches.at(-1)[1]);}assert.equal(result.tests,result.pass);for(const key of['fail','cancelled','skipped','todo'])assert.equal(result[key],0);assert.ok(result.tests>400);if(record.unique_cases===null)record.unique_cases=result.tests;else assert.equal(result.tests,record.unique_cases,'Accumulated contexts must execute identical case count');return result;}
const previous=JSON.parse(await readFile(path.join(root,'.qualification/sdk9/documentation/attempt3/RESULT.json'),'utf8'));assert.equal(previous.status,'PASS');for(const[file,digest]of Object.entries(previous.content_sha256))assert.equal(await sha(path.join(pkg,file)),digest,'Changed qualification input '+file);
record.archive=previous.archive;record.archive_sha256=previous.archive_sha256;record.package_files=previous.package_files;record.content_sha256=previous.content_sha256;assert.equal(await sha(path.join(root,record.archive)),record.archive_sha256);await checkpoint();
for(const major of[22,24]){
 const version=major===22?'22.24.0':'24.24.0',node=path.join(root,`.qualification/sdk9-10/toolchains/node-v${version}-linux-x64/bin/node`);
 const env={...process.env,PATH:'/nonexistent',SDK_REPOSITORY_ROOT:root,SDK_QUALIFICATION_ROOT:path.join(root,'.qualification/sdk9'),SDK9_NATIVE_FORMAT:'integrated-source-'+major,SDK9_STORAGE_FORMAT:'integrated-source-'+major};
 if(!record.contexts.some(c=>c.runtime===version&&c.kind==='SOURCE')){const output=await run(node,['--test','--test-concurrency=2','--test-timeout=300000',...tests.map(f=>path.join(pkg,'tests',f))],root,`source-${major}.tap`,env),c=counts(output);
 record.source_executions+=c.tests;record.contexts.push({runtime:version,kind:'SOURCE',format:'esm',counts:c});await checkpoint();console.log(`PASS Node${major} complete source:${c.tests} cases`);}else console.log(`REUSE PASS Node${major} complete source:exact unchanged inputs and recorded affected-gate correction`);
 if(record.contexts.filter(c=>c.runtime===version&&c.kind==='INSTALLED').length===2)continue;
 const consumer=path.join(out,'consumer-'+major);await mkdir(consumer,{recursive:true,mode:0o700});await writeFile(path.join(consumer,'package.json'),'{"private":true,"type":"module"}\n');
 await run(node,[path.join(path.dirname(node),'npm'),'install','--offline','--ignore-scripts','--omit=dev','--no-audit','--no-fund',path.join(root,record.archive)],consumer,`install-${major}.txt`);
 const installed=path.join(consumer,'node_modules/@mercatura/sdk');for(const[file,digest]of Object.entries(record.content_sha256))assert.equal(await sha(path.join(installed,file)),digest);
 for(const format of['esm','cjs']){
  if(record.contexts.some(c=>c.runtime===version&&c.kind==='INSTALLED'&&c.format===format))continue;
  const directory=path.join(consumer,format,'tests');await mkdir(directory,{recursive:true,mode:0o700});await mkdir(path.join(directory,'vectors'),{recursive:true,mode:0o700});
  for(const file of(await readdir(path.join(pkg,'tests/vectors'))))await copyFile(path.join(pkg,'tests/vectors',file),path.join(directory,'vectors',file));
  for(const file of files){let body=await readFile(path.join(pkg,'tests',file),'utf8');
   if(file==='package.test.mjs'){body=body.replace("cwd:new URL('..',import.meta.url)",'cwd:'+JSON.stringify(installed)).replace("'../dist/esm/index.js'","'./dist/esm/index.js'");await writeFile(path.join(directory,file),body,{mode:0o600});continue;}
   if(format==='cjs')body="import{createRequire as __sdkCreateRequire}from'node:module';const __sdkRequire=__sdkCreateRequire(import.meta.url);\n"+body;
   body=body.replace(/import\s*\{([^}]+)\}\s*from\s*'\.\.\/dist\/esm\/([^']+)\.js';/g,(_m,names,module)=>{const target=module==='index'?'@mercatura/sdk':path.join(installed,'dist',format,module+'.js');return format==='esm'?`import{${names}}from${JSON.stringify(target)};`:`const{${names.replace(/\s+as\s+/g,':')}}=__sdkRequire(${JSON.stringify(target)});`;});
   body=body.replace(/await import\('\.\.\/dist\/esm\/([^']+)\.js'\)/g,(_m,module)=>format==='esm'?`await import(${JSON.stringify(pathToFileURL(path.join(installed,'dist',format,module+'.js')).href)})`:`await Promise.resolve(__sdkRequire(${JSON.stringify(path.join(installed,'dist',format,module+'.js'))}))`);
   body=body.replace(/new URL\('\.\.\/dist\/esm\/([^']+)\.js',import\.meta\.url\)/g,(_m,module)=>`new URL(${JSON.stringify(pathToFileURL(path.join(installed,'dist',format,module+'.js')).href)})`);
   body=body.replace(/path\.join\(root,'sdk\/typescript\/dist\/native\/mercatura\.node'\)/g,JSON.stringify(path.join(installed,'dist/native/mercatura.node')));
   if(file==='package.test.mjs')body=body.replace("cwd:new URL('..',import.meta.url)",'cwd:'+JSON.stringify(installed));
   assert.ok(!body.includes('../dist/esm/'),'Unrewritten installed test import '+file);assert.ok(!body.includes("path.join(root,'sdk/typescript/dist/native/mercatura.node')"),'Source addon in installed test '+file);
   await writeFile(path.join(directory,file),body,{mode:0o600});
  }
  const entry=pathToFileURL(path.join(installed,'dist',format,'index.js')).href;
  const contextEnv={...env,SDK9_INSTALLED_PACKAGE_ROOT:installed,SDK9_INSTALLED_FORMAT:format,SDK9_ADDON:path.join(installed,'dist/native/mercatura.node'),SDK9_NATIVE_ENTRY:entry,SDK9_STORAGE_ENTRY:entry,SDK9_NATIVE_FORMAT:`integrated-${major}-${format}`,SDK9_STORAGE_FORMAT:`integrated-${major}-${format}`};
  const output=await run(node,['--test','--test-concurrency=2','--test-timeout=300000',...tests.map(f=>path.join(directory,f))],consumer,`installed-${major}-${format}.tap`,contextEnv),c=counts(output);
  record.installed_executions+=c.tests;record.contexts.push({runtime:version,kind:'INSTALLED',format,counts:c});await checkpoint();console.log(`PASS Node${major}/${format} complete installed:${c.tests} cases`);
 }
}
for(const[file,digest]of Object.entries(record.content_sha256))assert.equal(await sha(path.join(pkg,file)),digest);
for(const[file,digest]of Object.entries(record.test_input_sha256))assert.equal(await sha(path.join(root,file)),digest);
record.status='PASS';record.completed_utc=new Date().toISOString();await checkpoint();await writeFile(path.join(out,'RESULT.json'),JSON.stringify(record,null,2)+'\n',{mode:0o600});console.log(`PASS accumulated ${record.unique_cases} unique cases/${record.source_executions} source/${record.installed_executions} installed; exact package preserved.`);
