// SPDX-License-Identifier: MIT
/** Bounded, lossless JSON. Integer tokens never pass through binary floating point. */
import {randomUUID} from 'node:crypto';
import {Amount,SignedAmount,ExactDecimal} from './amounts.js';
import {ProtocolError,ResourceError,CoreRPCError,ExecutionState} from './errors.js';
export type JSONValue=null|boolean|string|bigint|ExactDecimal|readonly JSONValue[]|{readonly[key:string]:JSONValue};
export type RPCInput=null|boolean|string|bigint|number|ExactDecimal|Amount|SignedAmount|readonly RPCInput[]|{readonly[key:string]:RPCInput};
export type RPCParameters=readonly RPCInput[]|{readonly[key:string]:RPCInput};
const rejected={executionState:ExecutionState.NOT_SUBMITTED};
const invalid=()=>new ProtocolError(3001);
export function jsonObject(value:unknown):value is Record<string,JSONValue>{return value!==null&&typeof value==='object'&&!Array.isArray(value)&&(Object.getPrototypeOf(value)===null||Object.getPrototypeOf(value)===Object.prototype);}
function plain(value:unknown):value is Record<string,RPCInput>{return value!==null&&typeof value==='object'&&(Object.getPrototypeOf(value)===Object.prototype||Object.getPrototypeOf(value)===null);}
function unicode(value:string):void{for(let i=0;i<value.length;i++){const c=value.charCodeAt(i);if(c>=0xd800&&c<=0xdbff){const next=value.charCodeAt(++i);if(!(next>=0xdc00&&next<=0xdfff))throw invalid();}else if(c>=0xdc00&&c<=0xdfff)throw invalid();}}
export class RPCRequest{
 readonly method:string;readonly params:RPCParameters;readonly requestId:string;
 constructor(method:string,params:RPCParameters=[],requestId:string=randomUUID().replaceAll('-','')){
  if(typeof method!=='string'||!/^[A-Za-z][A-Za-z0-9_]{0,127}$/.test(method)||(!Array.isArray(params)&&!plain(params))||typeof requestId!=='string'||requestId.length<1||requestId.length>256)throw new ProtocolError(3012,undefined,rejected);
  this.method=method;this.params=params;this.requestId=requestId;Object.freeze(this);
 }
 asObject():RPCInput{return{jsonrpc:'2.0',id:this.requestId,method:this.method,params:this.params};}
}
export interface RPCResponse{readonly requestId:string;readonly result:JSONValue|undefined;readonly error:CoreRPCError|null;readonly additionalFields:Readonly<Record<string,JSONValue>>;readonly errorDataPresent:boolean;readonly errorData:'[REDACTED]'|null;readonly successful:boolean;}
export interface CodecOptions{readonly requestLimit?:number;readonly responseLimit?:number;readonly depthLimit?:number;readonly numericLimit?:number;readonly batchLimit?:number;readonly allowLargeResponse?:boolean;}
export class JSONRPCCodec{
 readonly requestLimit:number;readonly responseLimit:number;readonly depthLimit:number;readonly numericLimit:number;readonly batchLimit:number;
 constructor(options:CodecOptions={}){
  if(options.allowLargeResponse!==undefined&&typeof options.allowLargeResponse!=='boolean')throw new TypeError('Explicit large response policy required');
  this.requestLimit=options.requestLimit??16777216;this.responseLimit=options.responseLimit??67108864;this.depthLimit=options.depthLimit??64;this.numericLimit=options.numericLimit??256;this.batchLimit=options.batchLimit??100;
  for(const[value,max]of[[this.requestLimit,16777216],[this.responseLimit,options.allowLargeResponse?1073741824:67108864],[this.depthLimit,64],[this.numericLimit,256],[this.batchLimit,100]])if(!Number.isSafeInteger(value)||value!<1||value!>max!)throw new RangeError('Invalid bounded codec policy');Object.freeze(this);
 }
 loads(payload:Uint8Array):JSONValue{
  if(!(payload instanceof Uint8Array))throw invalid();if(payload.length>this.responseLimit)throw new ResourceError(9002);
  let text:string;try{text=new TextDecoder('utf-8',{fatal:true,ignoreBOM:true}).decode(payload);}catch{throw invalid();}
  let p=0;const ws=()=>{while(p<text.length&&/[\x20\t\r\n]/.test(text[p]!))p++;};
  const string=():string=>{const start=p++;while(p<text.length){const c=text[p++]!;if(c==='"'){let value:unknown;try{value=JSON.parse(text.slice(start,p));}catch{throw invalid();}if(typeof value!=='string')throw invalid();unicode(value);return value;}if(c==='\\')p++;}throw invalid();};
  const read=(depth:number):JSONValue=>{
   ws();const ch=text[p];if(ch==='"')return string();
   if(ch==='['||ch==='{'){
    if(depth>=this.depthLimit)throw new ResourceError(9003);p++;ws();
    if(ch==='['){const list:JSONValue[]=[];if(text[p]===']'){p++;return Object.freeze(list);}while(true){list.push(read(depth+1));ws();if(text[p]===']'){p++;return Object.freeze(list);}if(text[p++]!==',')throw invalid();}}
    const obj:Record<string,JSONValue>=Object.create(null) as Record<string,JSONValue>;if(text[p]==='}'){p++;return Object.freeze(obj);}while(true){ws();if(text[p]!=='"')throw invalid();const key=string();if(Object.hasOwn(obj,key))throw new ProtocolError(3005);ws();if(text[p++]!==':')throw invalid();obj[key]=read(depth+1);ws();if(text[p]==='}'){p++;return Object.freeze(obj);}if(text[p++]!==',')throw invalid();}
   }
   for(const[token,value]of[['true',true],['false',false],['null',null]]as const)if(text.startsWith(token,p)){p+=token.length;return value;}
   const start=p;while(p<text.length&&/[0-9eE.+-]/.test(text[p]!)){if(p-start>=this.numericLimit)throw new ResourceError(9004);p++;}const token=text.slice(start,p);
   if(!/^-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?$/.test(token))throw invalid();
   try{return /[.eE]/.test(token)?new ExactDecimal(token):BigInt(token);}catch{throw invalid();}
  };
  const value=read(0);ws();if(p!==text.length)throw invalid();return value;
 }
 dumps(value:RPCInput):Uint8Array{
  const pieces:string[]=[];let used=0;const emit=(s:string)=>{used+=Buffer.byteLength(s,'utf8');if(used>this.requestLimit)throw new ResourceError(9001,undefined,rejected);pieces.push(s);};
  const write=(item:RPCInput,depth:number):void=>{
   if(item===null){emit('null');return;}if(typeof item==='boolean'){emit(item?'true':'false');return;}
   if(typeof item==='string'){unicode(item);if(item.length>this.requestLimit)throw new ResourceError(9001,undefined,rejected);emit(JSON.stringify(item));return;}
   if(item instanceof Amount||item instanceof SignedAmount){emit(item.toString());return;}
   if(item instanceof ExactDecimal){if(item.token.length>this.numericLimit)throw new ResourceError(9004,undefined,rejected);emit(item.token);return;}
   if(typeof item==='bigint'||typeof item==='number'){
    if(typeof item==='number'&&!Number.isSafeInteger(item))throw new ProtocolError(3012,undefined,rejected);if(typeof item==='bigint'&&(item>=(1n<<BigInt(this.numericLimit*4))||item<=-(1n<<BigInt(this.numericLimit*4))))throw new ResourceError(9004,undefined,rejected);const s=String(item);if(s.length>this.numericLimit)throw new ResourceError(9004,undefined,rejected);emit(s);return;
   }
   if(depth>=this.depthLimit)throw new ResourceError(9003,undefined,rejected);
   if(Array.isArray(item)){emit('[');for(let i=0;i<item.length;i++){if(i)emit(',');write(item[i]!,depth+1);}emit(']');return;}
   if(plain(item)){emit('{');let count=0;for(const key of Object.keys(item)){if(count++)emit(',');write(key,depth+1);emit(':');const descriptor=Object.getOwnPropertyDescriptor(item,key);if(!descriptor||!Object.hasOwn(descriptor,'value'))throw new ProtocolError(3012,undefined,rejected);write(descriptor.value as RPCInput,depth+1);}emit('}');return;}
   throw new ProtocolError(3012,undefined,rejected);
  };write(value,0);return Buffer.from(pieces.join(''),'utf8');
 }
 encode(request:RPCRequest):Uint8Array{if(!(request instanceof RPCRequest))throw new ProtocolError(3012,undefined,rejected);return this.dumps(request.asObject());}
 encodeBatch(requests:readonly RPCRequest[]):Uint8Array{if(!Array.isArray(requests)||requests.length<1||requests.length>this.batchLimit)throw new ResourceError(9005,undefined,rejected);if(requests.some(x=>!(x instanceof RPCRequest)))throw new ProtocolError(3012,undefined,rejected);if(new Set(requests.map(x=>x.requestId)).size!==requests.length)throw new ProtocolError(3008,undefined,rejected);return this.dumps(requests.map(x=>x.asObject()));}
 #response(value:JSONValue,expected:string):RPCResponse{
  if(!jsonObject(value))throw new ProtocolError(3003);if(value['jsonrpc']!=='2.0')throw new ProtocolError(3002);if(typeof value['id']!=='string'||value['id']!==expected)throw new ProtocolError(3004);
  if(Object.hasOwn(value,'result')===Object.hasOwn(value,'error'))throw new ProtocolError(3003);const extra:Record<string,JSONValue>=Object.create(null) as Record<string,JSONValue>;for(const[k,v]of Object.entries(value))if(!['jsonrpc','id','result','error'].includes(k))extra[k]=v;
  let error:CoreRPCError|null=null,present=false;if(Object.hasOwn(value,'error')){const e=value['error'];if(!jsonObject(e)||typeof e['code']!=='bigint'||e['code'] < -2147483648n||e['code']>2147483647n||typeof e['message']!=='string')throw new ProtocolError(3006);error=new CoreRPCError(Number(e['code']));present=Object.hasOwn(e,'data');}
  return Object.freeze({requestId:expected,result:value['result'],error,additionalFields:Object.freeze(extra),errorDataPresent:present,errorData:present?'[REDACTED]':null,successful:error===null});
 }
 decode(payload:Uint8Array,expectedId:string):RPCResponse{return this.#response(this.loads(payload),expectedId);}
 decodeBatch(payload:Uint8Array,expectedIds:readonly string[]):readonly RPCResponse[]{
  if(!Array.isArray(expectedIds)||expectedIds.length<1||expectedIds.length>this.batchLimit||expectedIds.some(x=>typeof x!=='string'))throw new ProtocolError(3011);if(new Set(expectedIds).size!==expectedIds.length)throw new ProtocolError(3008);const values=this.loads(payload);if(!Array.isArray(values)||values.length<1||values.length>this.batchLimit)throw new ProtocolError(3011);
  const indexed=new Map<string,RPCResponse>();for(const v of values){if(!jsonObject(v)||typeof v['id']!=='string')throw new ProtocolError(3003);const id=v['id'];if(indexed.has(id))throw new ProtocolError(3008);if(!expectedIds.includes(id))throw new ProtocolError(3009);indexed.set(id,this.#response(v,id));}if(indexed.size!==expectedIds.length)throw new ProtocolError(3007);return Object.freeze(expectedIds.map(id=>indexed.get(id)!));
 }
}
