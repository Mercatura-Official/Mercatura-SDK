// SPDX-License-Identifier: MIT
import {cp, mkdir, rm, writeFile} from 'node:fs/promises';
const target=new URL('../build/cjs-src/',import.meta.url);
await rm(target,{recursive:true,force:true});
await mkdir(target,{recursive:true});
await cp(new URL('../src/',import.meta.url),target,{recursive:true});
await writeFile(new URL('package.json',target),JSON.stringify({type:'commonjs'})+'\n');
