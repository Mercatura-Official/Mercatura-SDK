// SPDX-License-Identifier: MIT
import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';
import test from 'node:test';
const modes=[['ESM',['--input-type=module','-e',`import{SDK_VERSION,PINNED_CORE_VERSION,PINNED_CORE_COMMIT}from'../dist/esm/index.js';if(SDK_VERSION!=='1.0.0-dev'||PINNED_CORE_VERSION!=='1.0.4'||PINNED_CORE_COMMIT.length!==40)throw Error('identity');`]],['CommonJS',['-e',`const s=require('./dist/cjs/index.js');if(s.SDK_VERSION!=='1.0.0-dev'||s.PINNED_CORE_VERSION!=='1.0.4')throw Error('identity');`]]];
for(const[name,args]of modes)test(`${name} imports without addons or Python and preserves identity`,()=>{
 const code=name==='ESM'?args[2].replace('../dist','./dist'):args[1];
 const command=name==='ESM'?['--no-addons','--input-type=module','-e',code]:['--no-addons','-e',code];
 const r=spawnSync(process.execPath,command,{cwd:new URL('..',import.meta.url),env:{PATH:'/nonexistent'},encoding:'utf8'});
 assert.equal(r.error,undefined);assert.equal(r.signal,null);assert.equal(r.status,0,r.stderr);
});
