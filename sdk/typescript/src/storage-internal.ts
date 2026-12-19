// SPDX-License-Identifier: MIT
/** Package-internal SQLite provider. No database or native module opens at import. */
import type {DatabaseSync,StatementSync} from 'node:sqlite';
import {openSync,closeSync,fsyncSync,lstatSync,fstatSync,statfsSync,realpathSync,constants} from 'node:fs';
import path from 'node:path';
import {MercaturaError,ResourceError,ValidationError} from './errors.js';
export type SQLValue=null|string|bigint|Uint8Array;
export type SQLRow=Readonly<Record<string,SQLValue>>;
export interface DatabasePolicy{readonly minimumFreeBytes:bigint;readonly maximumDatabaseBytes:bigint|null;readonly busyTimeoutMs:number;readonly cacheKiB:number;}
function resource():ResourceError{return new ResourceError(9011);}
function integer(value:unknown):bigint{if(typeof value==='bigint')return value;if(typeof value==='number'&&Number.isSafeInteger(value))return BigInt(value);throw resource();}
function privateFile(filename:string):void{const info=lstatSync(filename);if(!info.isFile()||info.isSymbolicLink()||info.uid!==process.getuid?.()||(info.mode&0o077)!==0||info.nlink!==1)throw resource();}
export class PrivateDatabase{
 #db:DatabaseSync;#closed=false;#statements=new Map<string,StatementSync>();readonly filename:string;readonly policy:DatabasePolicy;
 private constructor(filename:string,db:DatabaseSync,policy:DatabasePolicy){this.filename=filename;this.policy=policy;this.#db=db;Object.freeze(this);}
 static async open(filename:string,policy:DatabasePolicy):Promise<PrivateDatabase>{
  if(typeof filename!=='string'||filename.length<1||filename.length>4096||filename.includes('\0')||filename.startsWith('file:')||process.platform!=='linux'||typeof process.getuid!=='function')throw resource();filename=path.resolve(filename);const parent=path.dirname(filename);let db:DatabaseSync|undefined;
  try{const metadata=lstatSync(parent);if(!metadata.isDirectory()||metadata.isSymbolicLink()||metadata.uid!==process.getuid()||(metadata.mode&0o077)!==0||realpathSync(parent)!==parent)throw resource();let fd:number|undefined;
   try{fd=openSync(filename,constants.O_CREAT|constants.O_EXCL|constants.O_WRONLY|constants.O_NOFOLLOW,0o600);fsyncSync(fd);}catch(error){if((error as NodeJS.ErrnoException).code!=='EEXIST')throw error;}finally{if(fd!==undefined)closeSync(fd);}privateFile(filename);const descriptor=openSync(parent,constants.O_RDONLY|constants.O_DIRECTORY);try{fsyncSync(descriptor);}finally{closeSync(descriptor);}
   const free=statfsSync(parent,{bigint:true});if(free.bavail*free.bsize<policy.minimumFreeBytes)throw resource();
   const sqlite=await import('node:sqlite');db=new sqlite.DatabaseSync(filename,{allowExtension:false,enableForeignKeyConstraints:true,enableDoubleQuotedStringLiterals:false,timeout:policy.busyTimeoutMs,readBigInts:true});privateFile(filename);
   db.exec('PRAGMA trusted_schema=OFF; PRAGMA foreign_keys=ON; PRAGMA journal_mode=DELETE; PRAGMA synchronous=FULL; PRAGMA temp_store=MEMORY; PRAGMA cache_size=-'+policy.cacheKiB);
   const result=new PrivateDatabase(filename,db,policy),size=result.one('PRAGMA page_size')!['page_size'] as bigint,pages=result.one('PRAGMA page_count')!['page_count'] as bigint,max=policy.maximumDatabaseBytes===null?4294967294n:(policy.maximumDatabaseBytes/size<4294967294n?policy.maximumDatabaseBytes/size:4294967294n);if(pages>max)throw resource();db.exec('PRAGMA max_page_count='+max.toString());return result;
  }catch{try{db?.close();}catch{}throw resource();}
 }
 #check():void{if(this.#closed)throw resource();}
 #statement(sql:string):StatementSync{this.#check();if(typeof sql!=='string'||sql.length>65536)throw resource();let statement=this.#statements.get(sql);if(!statement){if(this.#statements.size>=128)throw resource();statement=this.#db.prepare(sql);statement.setReadBigInts(true);statement.setAllowBareNamedParameters(false);statement.setAllowUnknownNamedParameters(false);this.#statements.set(sql,statement);}return statement;}
 #values(values:readonly SQLValue[]):(null|string|bigint|Uint8Array)[]{if(!Array.isArray(values)||values.length>1000||values.some(v=>v!==null&&typeof v!=='string'&&typeof v!=='bigint'&&!(v instanceof Uint8Array)))throw new ValidationError(4005);return values.map(v=>v instanceof Uint8Array?Uint8Array.from(v):v);}
 #row(value:Record<string,unknown>):SQLRow{const row:Record<string,SQLValue>=Object.create(null) as Record<string,SQLValue>;for(const[k,v]of Object.entries(value)){if(typeof v==='number')throw resource();if(v!==null&&typeof v!=='string'&&typeof v!=='bigint'&&!(v instanceof Uint8Array))throw resource();row[k]=v instanceof Uint8Array?Uint8Array.from(v):v;}return Object.freeze(row);}
 exec(sql:string):void{this.#check();try{if(typeof sql!=='string'||sql.length>1048576)throw resource();this.#db.exec(sql);}catch(error){if(error instanceof MercaturaError)throw error;throw resource();}}
 run(sql:string,values:readonly SQLValue[]=[]):{readonly changes:bigint;readonly lastInsertRowid:bigint}{try{const result=this.#statement(sql).run(...this.#values(values));return Object.freeze({changes:integer(result.changes),lastInsertRowid:integer(result.lastInsertRowid)});}catch(error){if(error instanceof MercaturaError)throw error;throw resource();}}
 one(sql:string,values:readonly SQLValue[]=[]):SQLRow|undefined{try{const row=this.#statement(sql).get(...this.#values(values));return row===undefined?undefined:this.#row(row);}catch(error){if(error instanceof MercaturaError)throw error;throw resource();}}
 rows(sql:string,values:readonly SQLValue[],maximumRows:number):readonly SQLRow[]{if(!Number.isInteger(maximumRows)||maximumRows<1||maximumRows>10000)throw resource();try{const rows:SQLRow[]=[];const iterator=this.#statement(sql).iterate(...this.#values(values));try{for(const row of iterator){if(rows.length>=maximumRows)throw new ResourceError(9008);rows.push(this.#row(row));}}finally{iterator.return?.();}return Object.freeze(rows);}catch(error){if(error instanceof MercaturaError)throw error;throw resource();}}
 transaction<T>(body:()=>T):T{this.#check();this.exec('BEGIN IMMEDIATE');try{const value=body();if(value&&typeof(value as {then?:unknown}).then==='function')throw resource();this.exec('COMMIT');return value;}catch(error){try{this.exec('ROLLBACK');}catch{}throw error;}}
 checkSpace():void{this.#check();try{const fs=statfsSync(path.dirname(this.filename),{bigint:true});if(fs.bavail*fs.bsize<this.policy.minimumFreeBytes)throw resource();privateFile(this.filename);}catch{throw resource();}}
 space():{readonly free:bigint;readonly total:bigint}{this.#check();const s=statfsSync(path.dirname(this.filename),{bigint:true});return Object.freeze({free:s.bavail*s.bsize,total:s.blocks*s.bsize});}
 close():void{if(this.#closed)return;try{this.#db.close();}catch{throw resource();}finally{this.#closed=true;this.#statements.clear();}}
}
