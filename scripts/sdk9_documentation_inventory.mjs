// SPDX-License-Identifier: MIT
/** Exact public compiler signatures, documentation inventory and baseline trace links. */
import assert from 'node:assert/strict';
import {readFile, writeFile, readdir} from 'node:fs/promises';
import {createHash} from 'node:crypto';
import path from 'node:path';
const root = process.cwd(), pkg = path.join(root, 'sdk/typescript');
const doc = path.join(root, 'docs/implementation/sdk9');
const sha = async f => createHash('sha256').update(await readFile(f)).digest('hex');
const runtime = await import(path.join(pkg, 'dist/esm/index.js'));
const index = await readFile(path.join(pkg,'src/index.ts'),'utf8');
const signatures=[];
function exactDeclaration(text,name){
  const pattern=new RegExp('export (?:declare )?(?:abstract )?(?:class|interface|type|enum|function|const) '+name+'(?=[^A-Za-z0-9_]|$)','g');
  const match=pattern.exec(text)??new RegExp('export (?:declare )?const [^;\\n]*\\b'+name+'\\b').exec(text);assert.ok(match,'Missing emitted declaration '+name);
  const begin=match.index,structured=/^export (?:declare )?(?:abstract )?(?:class|interface|enum) /.test(match[0]);
  let depth=0,quoted=null,escape=false;
  for(let i=begin;i<text.length;i++){const c=text[i];if(quoted){if(escape){escape=false;continue;}if(c==='\\'){escape=true;continue;}if(c===quoted)quoted=null;continue;}if(c==='"'||c==="'"||c==='`'){quoted=c;continue;}if(c==='{')depth++;if(c==='}'){depth--;if(structured&&depth===0)return text.slice(begin,i+1);}if(c===';'&&depth===0&&!structured)return text.slice(begin,i+1);}
  throw Error('Incomplete emitted declaration '+name);
}
for(const match of index.matchAll(/export\s*(type\s*)?\{([^}]+)\}\s*from\s*['"]\.\/([^'"]+)\.js['"]/g)){
  const module=match[3],text=await readFile(path.join(pkg,'dist/esm',module+'.d.ts'),'utf8');
  assert.equal(text,await readFile(path.join(pkg,'dist/cjs',module+'.d.ts'),'utf8'),'Format declarations differ '+module);
  for(const part of match[2].split(',').map(v=>v.trim()).filter(Boolean)){
    const [local,alias]=part.split(/\s+as\s+/),name=alias??local;
    signatures.push({name,original_name:local,runtime:Object.hasOwn(runtime,name),source:'sdk/typescript/src/'+module+'.ts',
      source_sha256:await sha(path.join(pkg,'src',module+'.ts')),declaration_file:'dist/esm/'+module+'.d.ts',
      declaration:exactDeclaration(local==='ErrorCode'?await readFile(path.join(pkg,'dist/esm/error-registry.d.ts'),'utf8'):text,local)});
  }
}
// Literal version constants are defined directly in the controlled root.
for(const name of ['SDK_VERSION','PINNED_CORE_VERSION','PINNED_CORE_COMMIT'])signatures.push({name,original_name:name,runtime:true,
  source:'sdk/typescript/src/index.ts',source_sha256:await sha(path.join(pkg,'src/index.ts')),
  declaration_file:'dist/esm/index.d.ts',declaration:exactDeclaration(await readFile(path.join(pkg,'dist/esm/index.d.ts'),'utf8'),name)});
signatures.sort((a,b)=>a.name.localeCompare(b.name));
assert.equal(new Set(signatures.map(e=>e.name)).size,signatures.length);
assert.equal(signatures.filter(s=>s.runtime).length,378);
assert.equal(signatures.filter(s=>!s.runtime).length,180);
assert.deepEqual(signatures.filter(e=>e.runtime).map(e=>e.name).sort(),Object.keys(runtime).sort());
const inventory = {schema_version:1,status:'SDK9_14_DOCUMENTATION_QUALIFICATION_OPEN',
  generation:'Exact emitted compiler declaration blocks for controlled root exports; aliases retain their original declaration names; private/protected markings retain compiler access restrictions',
  compiler_version:JSON.parse(await readFile(path.join(pkg,'node_modules/typescript/package.json'),'utf8')).version,
  exports:signatures,runtime_exports:378,type_only_exports:180,
  restrictions:['No financial or custody authority follows from a signature','Go SDK10 remains unimplemented','Qualification/production/platform restrictions remain separate']};
await writeFile(path.join(doc,'SDK9_PUBLIC_SIGNATURES.json'),JSON.stringify(inventory,null,2)+'\n');
let markdown='# TypeScript public API reference\n\nGenerated from exact compiler declarations and actual controlled package root. Names\nare case-sensitive. ESM and CommonJS declarations are checked equal. Use `bigint`\nfor exact financial integers. See [configuration](operations.md), [wallets](wallets.md),\n[exchange](exchange.md), [merchant](merchant.md) and [webhooks](webhooks.md) for\nrequired ownership, readiness and explicit authorization. Private/protected members\nretain their compiler access restrictions; aliases show the original declaration.\n\nMercaWeave requires eligible shared authorization within approved custody. Actual\ninput structure determines size, fee, storage and congestion benefits; savings are\nnot universal. Configure policies and preserve group distribution, retirement,\nbackup and recovery evidence. Standard PQ remains the separate-authorization\nalternative. No guaranteed finality or unrestricted production claim is made.\n\n`SDK9_PUBLIC_SIGNATURES.json` records558 actual root exports:378 runtime values\nand180 type-only exports. `SDK9_API_INVENTORY.json` retains all emitted supporting\nmodule declarations. Package exports permit the root only; internal helpers are\nnot supported entry points. The exact blocks below retain referenced local module\ntype names; follow the shipped declaration files for their imports and definitions.\n\n';
for(const entry of signatures)markdown+=`## ${entry.name}\n\n${entry.runtime?'Runtime export':'Type-only export'}; source: \`${path.basename(entry.source)}\`${entry.name!==entry.original_name?'; root alias of `'+entry.original_name+'`':''}.\n\n\`\`\`ts\n${entry.declaration}\n\`\`\`\n\n`;
await writeFile(path.join(root,'docs/guides/typescript/api.md'),markdown.trimEnd()+'\n');
const tracePath=path.join(doc,'SDK9_10_REQUIREMENTS_TRACEABILITY.json'),trace=JSON.parse(await readFile(tracePath,'utf8'));
const names={recognize:'recognizeAddress',rpc_units:'rpcUnits',authorization_witness_size:'authorizationWitnessSize',authorization_cost:'authorizationCost',checked_total:'checkedTotal',transaction_balance:'transactionBalance',historical_total:'historicalTotal',Network:'NetworkName',network_parameters:'networkParameters'};
let linked=0;
for(const entry of trace.entries){if(entry.typescript!==null)continue;const symbol=entry.python.split('.').at(-1),name=names[symbol]??symbol;
  const exported=signatures.find(e=>e.name===name);assert.ok(exported,'Unimplemented Python declaration '+entry.python);
  entry.typescript='@mercatura/sdk.'+name;entry.typescript_source_sha256=exported.source_sha256;
  entry.typescript_behavior_evidence=['SDK9_14_QUALIFICATION.json',...(name==='ExchangeStore'?['SDK9_8_QUALIFICATION.json','SDK9_11_QUALIFICATION.json']:name.startsWith('Address')?['SDK9_6_QUALIFICATION.json','SDK9_11_QUALIFICATION.json']:['SDK9_3_QUALIFICATION.json','SDK9_4_QUALIFICATION.json'])];
  entry.qualification='SDK9.14 trace closure for already implemented qualified primitives/store contract; SDK9.15 accumulated gate remains open; Go NOT_IMPLEMENTED';
  entry.restriction=name==='ExchangeStore'?'Type-only qualified SQLite provider contract; alternate backends and live inter-language database interchange unqualified':name==='NetworkName'||name==='AddressKind'?'Idiomatic TypeScript literal union, type-only; runtime values are exact approved strings':'Exact financial and network semantics; recorded platform/production restrictions retained';linked++;
}
assert.ok(linked===23||linked===0,'Only the23 previously implemented baseline declarations may require initial trace closure');assert.equal(trace.entries.length,405);assert.equal(trace.entries.filter(e=>e.typescript===null).length,0);await writeFile(tracePath,JSON.stringify(trace,null,2)+'\n');
const guides=(await readdir(path.join(root,'docs/guides/typescript'))).filter(n=>n.endsWith('.md')).sort(),examples=(await readdir(path.join(root,'examples/typescript'))).filter(n=>/\.(mjs|mts)$/.test(n)).sort();
await writeFile(path.join(doc,'SDK9_DOCUMENTATION_INVENTORY.json'),JSON.stringify({schema_version:1,status:'QUALIFICATION_OPEN',guides:await Promise.all(guides.map(async n=>({path:'docs/guides/typescript/'+n,sha256:await sha(path.join(root,'docs/guides/typescript',n))}))),examples:await Promise.all(examples.map(async n=>({path:'examples/typescript/'+n,sha256:await sha(path.join(root,'examples/typescript',n)),mode:n==='wallet-workflows.mts'?'Compiled functions, no work on import':n==='rpc-readonly.mjs'?'Dry run; --execute permits only owned regtest reads':'Safe offline execution'}))),public_api:'SDK9_PUBLIC_SIGNATURES.json',emitted_declarations:'SDK9_API_INVENTORY.json',python_declarations_mapped:405,go_status:'NOT_IMPLEMENTED'},null,2)+'\n');
console.log(`PASS exact public inventory:378runtime/180types; ${guides.length}guides/${examples.length}examples;23existing primitive/store trace links closed,405/405TypeScript mapped`);
