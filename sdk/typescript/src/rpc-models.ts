// SPDX-License-Identifier: MIT
/** Validated models retain immutable unknown fields without granting them authority. */
import {Amount,SignedAmount,ExactDecimal} from './amounts.js';
import {jsonObject,type JSONValue} from './rpc-codec.js';
import {ValidationError} from './errors.js';
export const MISSING=Symbol('Mercatura.MISSING');
export function hashIdentifier(value:unknown):string{if(typeof value!=='string'||!/^[0-9a-fA-F]{64}$/.test(value))throw new ValidationError(4013);return value.toLowerCase();}
export function hexBytes(value:unknown,maximumBytes=16777216):Uint8Array{if(!Number.isInteger(maximumBytes)||maximumBytes<0||maximumBytes>1073741824)throw new RangeError('Invalid binary limit');if(typeof value!=='string'||value.length>maximumBytes*2||value.length%2||!/^[0-9a-fA-F]*$/.test(value))throw new ValidationError(4018);return Uint8Array.from(Buffer.from(value,'hex'));}
function object(value:unknown):Record<string,JSONValue>{if(!jsonObject(value))throw new ValidationError(4005);return value;}
export function fieldValue(value:unknown,name:string,type:'string'|'integer'|'boolean'|'object',options:{required?:boolean;nullable?:boolean}={}):JSONValue|typeof MISSING{const obj=object(value);if(!Object.hasOwn(obj,name)){if(options.required===false)return MISSING;throw new ValidationError(4006);}const x=obj[name]!;if(x===null&&options.nullable)return null;if((type==='integer'&&typeof x==='bigint')||(type==='object'&&jsonObject(x))||(type==='string'&&typeof x==='string')||(type==='boolean'&&typeof x==='boolean'))return x;throw new ValidationError(4005);}
function s(v:unknown,k:string):string{return fieldValue(v,k,'string') as string;}
function i(v:unknown,k:string):bigint{return fieldValue(v,k,'integer') as bigint;}
function b(v:unknown,k:string):boolean{return fieldValue(v,k,'boolean') as boolean;}
export function freezeJSON(value:JSONValue):JSONValue{if(value instanceof ExactDecimal)return value;if(Array.isArray(value))return Object.freeze(value.map(v=>freezeJSON(v)));if(jsonObject(value)){const o:Record<string,JSONValue>=Object.create(null) as Record<string,JSONValue>;for(const[k,v]of Object.entries(value))o[k]=freezeJSON(v);return Object.freeze(o);}return value;}
function additional(value:unknown,known:readonly string[]):Readonly<Record<string,JSONValue>>{const out:Record<string,JSONValue>=Object.create(null) as Record<string,JSONValue>;for(const[k,v]of Object.entries(object(value)))if(!known.includes(k))out[k]=freezeJSON(v);return Object.freeze(out);}
function monetary(value:unknown,key:string,signed:false):Amount;
function monetary(value:unknown,key:string,signed:true):SignedAmount;
function monetary(value:unknown,key:string,signed:boolean):Amount|SignedAmount{const obj=object(value);if(!Object.hasOwn(obj,key))throw new ValidationError(4006);const v=obj[key];if(typeof v!=='string'&&typeof v!=='bigint'&&!(v instanceof ExactDecimal))throw new ValidationError(4005);try{return signed?SignedAmount.fromRpc(v):Amount.fromRpc(v);}catch{throw new ValidationError(4005);}}
export class ChainInfo{
 private constructor(readonly chain:string,readonly blocks:bigint,readonly headers:bigint,readonly bestBlockHash:string,readonly initialBlockDownload:boolean,readonly pruned:boolean,readonly additionalFields:Readonly<Record<string,JSONValue>>){Object.freeze(this);}
 static fromRpc(v:unknown):ChainInfo{const chain=s(v,'chain'),blocks=i(v,'blocks'),headers=i(v,'headers');if(!['main','test','signet','regtest'].includes(chain)||blocks<0n||headers<0n)throw new ValidationError(4005);return new ChainInfo(chain,blocks,headers,hashIdentifier(s(v,'bestblockhash')),b(v,'initialblockdownload'),b(v,'pruned'),additional(v,['chain','blocks','headers','bestblockhash','initialblockdownload','pruned']));}
}
export class NetworkInfo{
 private constructor(readonly version:bigint,readonly subversion:string,readonly protocolVersion:bigint,readonly networkActive:boolean,readonly connections:bigint,readonly additionalFields:Readonly<Record<string,JSONValue>>){Object.freeze(this);}
 static fromRpc(v:unknown):NetworkInfo{const version=i(v,'version'),protocol=i(v,'protocolversion'),connections=i(v,'connections');if(version<0n||protocol<0n||connections<0n)throw new ValidationError(4005);return new NetworkInfo(version,s(v,'subversion'),protocol,b(v,'networkactive'),connections,additional(v,['version','subversion','protocolversion','networkactive','connections']));}
}
export class BlockHeader{
 private constructor(readonly blockHash:string,readonly confirmations:bigint,readonly height:bigint,readonly previousBlockHash:string|null,readonly nextBlockHash:string|null,readonly additionalFields:Readonly<Record<string,JSONValue>>){Object.freeze(this);}
 static fromRpc(v:unknown):BlockHeader{const confirmations=i(v,'confirmations'),height=i(v,'height');if(confirmations < -1n||height<0n)throw new ValidationError(4005);const previous=fieldValue(v,'previousblockhash','string',{required:false}),next=fieldValue(v,'nextblockhash','string',{required:false});return new BlockHeader(hashIdentifier(s(v,'hash')),confirmations,height,previous===MISSING?null:hashIdentifier(previous),next===MISSING?null:hashIdentifier(next),additional(v,['hash','confirmations','height','previousblockhash','nextblockhash']));}
}
export class UTXOInfo{
 private constructor(readonly bestBlock:string,readonly confirmations:bigint,readonly amount:Amount,readonly coinbase:boolean,readonly scriptPubKey:Readonly<Record<string,JSONValue>>,readonly additionalFields:Readonly<Record<string,JSONValue>>){Object.freeze(this);}
 static fromRpc(v:unknown):UTXOInfo|null{if(v===null)return null;const confirmations=i(v,'confirmations');if(confirmations<0n)throw new ValidationError(4005);const script=fieldValue(v,'scriptPubKey','object') as Record<string,JSONValue>;hexBytes(s(script,'hex'));return new UTXOInfo(hashIdentifier(s(v,'bestblock')),confirmations,monetary(v,'value',false),b(v,'coinbase'),freezeJSON(script) as Readonly<Record<string,JSONValue>>,additional(v,['bestblock','confirmations','value','coinbase','scriptPubKey']));}
}
export class WalletInfo{
 private constructor(readonly walletName:string,readonly walletVersion:bigint,readonly scanning:JSONValue|typeof MISSING,readonly additionalFields:Readonly<Record<string,JSONValue>>){Object.freeze(this);}
 static fromRpc(v:unknown):WalletInfo{const obj=object(v),scan=Object.hasOwn(obj,'scanning')?obj['scanning']!:MISSING;if(scan!==MISSING&&scan!==false){i(scan,'duration');const progress=object(scan)['progress'];if(typeof progress!=='bigint'&&!(progress instanceof ExactDecimal))throw new ValidationError(4005);}return new WalletInfo(s(v,'walletname'),i(v,'walletversion'),scan===MISSING?MISSING:freezeJSON(scan),additional(v,['walletname','walletversion','scanning']));}
}
export class WalletTransaction{
 private constructor(readonly txid:string,readonly amount:SignedAmount,readonly fee:SignedAmount|null,readonly confirmations:bigint,readonly additionalFields:Readonly<Record<string,JSONValue>>){Object.freeze(this);}
 static fromRpc(v:unknown):WalletTransaction{return new WalletTransaction(hashIdentifier(s(v,'txid')),monetary(v,'amount',true),Object.hasOwn(object(v),'fee')?monetary(v,'fee',true):null,i(v,'confirmations'),additional(v,['txid','amount','fee','confirmations']));}
}

export class PrivateBroadcastEntry {
 private constructor(
  readonly txid: string, readonly wtxid: string, readonly rawHex: string,
  readonly peers: readonly JSONValue[], readonly timeAdded: bigint | null,
  readonly status: string | null, readonly attemptsRemaining: bigint | null,
 ) { Object.freeze(this); }

 static fromRpc(value: unknown): PrivateBroadcastEntry {
  const rawHex = s(value, 'hex');
  hexBytes(rawHex);
  const peers = object(value)['peers'];
  if (!Array.isArray(peers)) throw new ValidationError(4005);
  for (const peer of peers) {
   s(peer, 'address');
   i(peer, 'sent');
   fieldValue(peer, 'received', 'integer', {required: false});
  }
  const time = fieldValue(value, 'time_added', 'integer', {required: false});
  const status = fieldValue(value, 'status', 'string', {required: false});
  const remaining = fieldValue(value, 'attempts_remaining', 'integer', {required: false});
  if (typeof remaining === 'bigint' && remaining < 0n) throw new ValidationError(4005);
  return new PrivateBroadcastEntry(hashIdentifier(s(value, 'txid')), hashIdentifier(s(value, 'wtxid')),
   rawHex, Object.freeze(peers.map(peer => freezeJSON(peer))), time === MISSING ? null : time as bigint,
   status === MISSING ? null : status as string, remaining === MISSING ? null : remaining as bigint);
 }
}

export class PrivateBroadcastPage {
 private constructor(readonly transactions: readonly PrivateBroadcastEntry[], readonly nextCursor: string | null) {
  Object.freeze(this);
 }

 static fromRpc(value: unknown): PrivateBroadcastPage {
  const transactions = object(value)['transactions'];
  if (!Array.isArray(transactions)) throw new ValidationError(4005);
  const cursor = fieldValue(value, 'next_cursor', 'string', {required: false});
  if (cursor !== MISSING && ((cursor as string).length < 1 || (cursor as string).length > 85 || transactions.length === 0)) throw new ValidationError(4005);
  return new PrivateBroadcastPage(Object.freeze(transactions.map(PrivateBroadcastEntry.fromRpc)),
   cursor === MISSING ? null : cursor as string);
 }
}
