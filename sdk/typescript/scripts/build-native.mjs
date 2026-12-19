// SPDX-License-Identifier: MIT
/** Build Node-API glue against explicit approved headers; never builds cryptography. */
import {spawnSync}from'node:child_process';import{mkdir,realpath,readFile,writeFile}from'node:fs/promises';import{createHash}from'node:crypto';import path from'node:path';import{fileURLToPath}from'node:url';
const pkg=path.resolve(fileURLToPath(new URL('..',import.meta.url))),root=path.resolve(pkg,'../..');
const headers=process.env.MCA_NODE_HEADERS??path.resolve(path.dirname(process.execPath),'../include/node');
const prefix=path.resolve(process.env.MCA_NATIVE_PREFIX??path.join(root,'build/sdk7-native-install'));
const out=path.resolve(process.env.MCA_ADDON_OUTPUT??path.join(pkg,'dist/native/mercatura.node'));await mkdir(path.dirname(out),{recursive:true});
const sanitize=process.env.MCA_SANITIZE==='1';const args=['-std=c++20','-fPIC','-shared','-fvisibility=hidden','-Wall','-Wextra','-Werror','-pthread',...(sanitize?['-O1','-g','-fsanitize=address,undefined','-fno-omit-frame-pointer']:['-O2']),'-I'+headers,'-I'+path.join(prefix,'include'),path.join(pkg,'native/addon.cc'),'-ldl','-o',out];
const r=spawnSync(process.env.CXX??'g++',args,{encoding:'utf8'});process.stdout.write(r.stdout??'');process.stderr.write(r.stderr??'');if(r.error||r.signal||r.status!==0)throw Error('Native glue build failed: '+String(r.error??r.signal??r.status));
const hash=async f=>createHash('sha256').update(await readFile(f)).digest('hex');const library=await realpath(path.join(prefix,'lib/libmercatura.so'));
const record={schema_version:1,node:process.version,napi:8,compiler:process.env.CXX??'g++',arguments:args,addon:out,addon_sha256:await hash(out),source_sha256:await hash(path.join(pkg,'native/addon.cc')),header_sha256:await hash(path.join(prefix,'include/mercatura/mercatura.h')),library_sha256:await hash(library),cryptographic_library_rebuilt:false,sanitizers:sanitize};
const provenance=process.env.MCA_ADDON_BUILD_RECORD??path.join(root,'.qualification/sdk9/native/build-'+(sanitize?'sanitized':'release')+'.json');await mkdir(path.dirname(provenance),{recursive:true,mode:0o700});await writeFile(provenance,JSON.stringify(record,null,2)+'\n');console.log('Built Node-API glue; cryptographic library unchanged');
