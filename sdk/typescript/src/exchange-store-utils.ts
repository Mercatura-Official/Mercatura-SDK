// SPDX-License-Identifier: MIT
/** Private shared persistence validators over the qualified SQLite schema. */
import{JSONRPCCodec,type JSONValue,type RPCInput,jsonObject}from'./rpc-codec.js';import{canonicalExchange,identifier}from'./exchange-models.js';import{freezeJSON}from'./rpc-models.js';import{FinancialSafetyError,ResourceError,ValidationError}from'./errors.js';import type{PrivateDatabase}from'./storage-internal.js';import type{SQLiteExchangeStore}from'./exchange-store.js';
const codec=new JSONRPCCodec();
export function exchangeJSON(value:string):JSONValue{if(typeof value!=='string'||value.length>262144)throw new ValidationError(4005);const result=codec.loads(Buffer.from(value,'ascii'));if(canonicalExchange(result)!==value)throw new ValidationError(4005);return freezeJSON(result);}
export function exchangeObject(value:JSONValue):Readonly<Record<string,JSONValue>>{if(!jsonObject(value))throw new ValidationError(4005);return value;}
export function exchangeCapacity(store:SQLiteExchangeStore,db:PrivateDatabase,table:string):void{const maximum=store.policy.recordQuotas[table];if(maximum===undefined)return;const count=db.one('SELECT records FROM ex_storage_counts WHERE name=?',[table])?.['records'];if(typeof count!=='bigint'||count<0n||count>=maximum)throw new ResourceError(9011);}
export function exchangeIds(...values:readonly string[]):void{values.forEach(identifier);}
export function exchangeEqual(a:RPCInput,b:RPCInput):boolean{return canonicalExchange(a)===canonicalExchange(b);}
export function requireExchangeChanged(changes:bigint):void{if(changes!==1n)throw new FinancialSafetyError(8008);}
