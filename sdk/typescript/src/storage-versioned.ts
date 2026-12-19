// SPDX-License-Identifier: MIT
/** Package-internal financial schema lifecycle. Only migrations use a Node child. */
import{spawn}from'node:child_process';import{STORAGE_SCHEMAS}from'./storage-schemas.js';import{migrationProgram}from'./storage-migration.js';import type{MigrationInput}from'./storage-migration.js';import{PrivateDatabase}from'./storage-internal.js';import{MercaturaError,CompatibilityError,ResourceError,ExecutionState}from'./errors.js';import type{StoragePolicy,WalletStoragePolicy,StorageStatus}from'./storage-policy.js';
export type FinancialPolicy=StoragePolicy|WalletStoragePolicy;
export async function migrate(input:MigrationInput,timeoutSeconds:number,signal:AbortSignal|undefined):Promise<void>{
 if(signal?.aborted)throw new MercaturaError(1007,undefined,{executionState:ExecutionState.NOT_SUBMITTED});const data=JSON.stringify(input);if(Buffer.byteLength(data)>4*1024*1024)throw new ResourceError(9008);
 await new Promise<void>((resolve,reject)=>{let aborted=false,timedOut=false,finished=false,output='',stderrBytes=0;
  const child=spawn(process.execPath,['--eval','('+migrationProgram.toString()+')()'],{stdio:['pipe','pipe','pipe'],env:{PATH:'/nonexistent',NODE_NO_WARNINGS:'1'},windowsHide:true});const timer=setTimeout(()=>{timedOut=true;child.kill('SIGKILL');},timeoutSeconds*1000);const abort=()=>{aborted=true;child.kill('SIGKILL');};signal?.addEventListener('abort',abort,{once:true});if(signal?.aborted)abort();
  const done=(error?:MercaturaError)=>{if(finished)return;finished=true;clearTimeout(timer);signal?.removeEventListener('abort',abort);if(error)reject(error);else resolve();};
  child.stdout.on('data',(b:Buffer)=>{if(output.length+b.length>4096){timedOut=true;child.kill('SIGKILL');}else output+=b.toString('utf8');});child.stderr.on('data',(b:Buffer)=>{stderrBytes+=b.length;if(stderrBytes>8192){timedOut=true;child.kill('SIGKILL');}});child.stdin.on('error',()=>{});child.on('error',()=>done(new ResourceError(9011)));
  child.on('close',(code,killed)=>{if(aborted){done(new MercaturaError(1007,undefined,{executionState:ExecutionState.AMBIGUOUS}));return;}if(timedOut){done(new ResourceError(9008));return;}if(killed){done(new ResourceError(9011));return;}try{const result=JSON.parse(output) as {ok?:boolean;code?:number};if(code===0&&result.ok===true)done();else{const sdkCode=result.code;if(sdkCode===5009)done(new CompatibilityError(5009));else done(new MercaturaError(typeof sdkCode==='number'?sdkCode:9011));}}catch{done(new ResourceError(9011));}});
  child.stdin.end(data);
 });
}
export async function openFinancialDatabase(kind:'wallet'|'exchange',filename:string,policy:FinancialPolicy,identity:string|null=null,signal?:AbortSignal):Promise<PrivateDatabase>{
 if(signal!==undefined&&!(signal instanceof AbortSignal))throw new MercaturaError(4005);if(signal?.aborted)throw new MercaturaError(1007,undefined,{executionState:ExecutionState.NOT_SUBMITTED});
 let db=await PrivateDatabase.open(filename,policy,kind==='wallet'?(identity===null?'existing':'exclusive'):'createOrOpen');const spec=STORAGE_SCHEMAS.stores[kind];try{
  const version=db.one('PRAGMA user_version')?.['user_version'];const application=db.one('PRAGMA application_id')?.['application_id'];
  if(version!==BigInt(spec.version)){db.checkSpace();db.close();await migrate({filename:db.filename,kind,schema:spec,statements:STORAGE_SCHEMAS.statements,identity,policy:{busyTimeoutMs:policy.busyTimeoutMs,cacheKiB:policy.cacheKiB,maximumDatabaseBytes:policy.maximumDatabaseBytes?.toString()??null}},policy.migrationTimeoutSeconds,signal);db=await PrivateDatabase.open(filename,policy,'existing');}
  else if(application!==BigInt(spec.application))throw new CompatibilityError(5009);
  const actual=db.rows("SELECT type,name,sql FROM sqlite_master WHERE sql IS NOT NULL AND name NOT LIKE 'sqlite_%' ORDER BY type,name",[],1024);if(actual.length!==spec.objects.length||actual.some((row,i)=>row['type']!==spec.objects[i]!.type||row['name']!==spec.objects[i]!.name||row['sql']!==STORAGE_SCHEMAS.statements[spec.objects[i]!.sql]))throw new CompatibilityError(5009);
  if(db.one('PRAGMA user_version')?.['user_version']!==BigInt(spec.version)||db.one('PRAGMA application_id')?.['application_id']!==BigInt(spec.application))throw new CompatibilityError(5009);return db;
 }catch(error){db.close();throw error;}
}
export function storageStatus(db:PrivateDatabase,policy:FinancialPolicy,schemaVersion:number,filesystemPressure=true):StorageStatus{
 const page=db.one('PRAGMA page_size')?.['page_size'],pages=db.one('PRAGMA page_count')?.['page_count'];if(typeof page!=='bigint'||typeof pages!=='bigint')throw new ResourceError(9011);const bytes=page*pages,disk=db.space(),used=policy.maximumDatabaseBytes===null?(filesystemPressure?100n*(disk.total-disk.free)/disk.total:0n):100n*bytes/policy.maximumDatabaseBytes;return Object.freeze({schema_version:BigInt(schemaVersion),status:disk.free<policy.minimumFreeBytes||used>=BigInt(policy.criticalUsedPercent)?'CRITICAL':used>=BigInt(policy.warningUsedPercent)?'WARNING':'OK',used_percent:used,database_bytes:bytes,maximum_database_bytes:policy.maximumDatabaseBytes,filesystem_free_bytes:disk.free,retention:'Permanent ownership, authorization and submission evidence; no automatic eviction'});
}
