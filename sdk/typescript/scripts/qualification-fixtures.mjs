// SPDX-License-Identifier: MIT
/** Maintainer-only synthetic TLS fixtures, stored persistently and never packaged. */
import assert from 'node:assert/strict';
import {X509Certificate,createHash} from 'node:crypto';
import {mkdir,readFile,lstat,chmod,rename,writeFile} from 'node:fs/promises';
import {spawnSync} from 'node:child_process';
import {fileURLToPath} from 'node:url';
import path from 'node:path';
const project=fileURLToPath(new URL('../../../',import.meta.url)),root=path.join(project,'.qualification/sdk9/tls');
const ignored=spawnSync('git',['check-ignore','.qualification/sdk9/tls/fixture.marker'],{cwd:project,encoding:'utf8'});assert.equal(ignored.error,undefined);assert.equal(ignored.signal,null);assert.equal(ignored.status,0,'Qualification storage must be Git-ignored');
await mkdir(root,{recursive:true,mode:0o700});const stat=await lstat(root);assert.ok(stat.isDirectory()&&!stat.isSymbolicLink());assert.equal(stat.uid,process.getuid());assert.equal(stat.mode&0o077,0);
const inventory=[];
for(const[name,san]of[['localhost','DNS:localhost,IP:127.0.0.1'],['wrong','DNS:wrong.invalid']]){
 const cert=path.join(root,`${name}.crt`),key=path.join(root,`${name}.key`);let valid=false;
 try{for(const p of[cert,key]){const s=await lstat(p);assert.ok(s.isFile()&&!s.isSymbolicLink());assert.equal(s.uid,process.getuid());}const c=new X509Certificate(await readFile(cert));valid=Date.parse(c.validTo)>Date.now()+3600000&&!!c.checkHost(name==='localhost'?'localhost':'wrong.invalid');}catch(error){if(error.code!=='ENOENT')throw error;}
 if(!valid){const archive=path.join(root,'archive',Date.now().toString());await mkdir(archive,{recursive:true,mode:0o700});for(const p of[cert,key])try{await rename(p,path.join(archive,path.basename(p)));}catch(error){if(error.code!=='ENOENT')throw error;}
  const r=spawnSync('openssl',['req','-x509','-newkey','rsa:2048','-nodes','-keyout',key,'-out',cert,'-days','3','-subj',`/CN=${name==='localhost'?'localhost':'wrong.invalid'}`,'-addext',`subjectAltName=${san}`],{encoding:'utf8',timeout:30000});await writeFile(path.join(root,`${name}-generation.txt`),(r.stdout??'')+(r.stderr??''),{mode:0o600});assert.equal(r.error,undefined);assert.equal(r.signal,null);assert.equal(r.status,0,'Synthetic TLS fixture generation failed');
 }
 for(const p of[cert,key])await chmod(p,0o600);inventory.push({name,certificate_sha256:createHash('sha256').update(await readFile(cert)).digest('hex'),synthetic:true});
}
await writeFile(path.join(root,'FIXTURE_INVENTORY.json'),JSON.stringify({schema_version:1,scope:'Owned synthetic TLS tests only; private keys excluded from Git',certificates:inventory},null,2)+'\n',{mode:0o600});
console.log('PASS: reusable private synthetic TLS fixtures ready; existing valid certificates reused');
