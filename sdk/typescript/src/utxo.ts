// SPDX-License-Identifier: MIT
import {Amount,checkedTotal,ExactDecimal} from './amounts.js';
import {Address,ScriptPubKey} from './addresses.js';
import {PROTOCOL} from './network.js';
import {TypedRPC,TxOutRequest} from './rpc-methods.js';
import {rpcBinding,type RPCInterface,type CallOptions,ConnectionState} from './rpc-client.js';
import {fieldValue,hashIdentifier,hexBytes,freezeJSON,UTXOInfo} from './rpc-models.js';
import {jsonObject,type JSONValue,type RPCParameters} from './rpc-codec.js';
import {blockHeight} from './blockchain.js';
import {ValidationError,WalletError,ResourceError,FinancialSafetyError,TransportError,ExecutionState} from './errors.js';
export class OutPoint{
 readonly txid:string;readonly index:bigint;
 constructor(txid:string,index:bigint){this.txid=hashIdentifier(txid);if(typeof index!=='bigint'||index<0n||index>4294967295n)throw new ValidationError(4019);this.index=index;Object.freeze(this);}
 toString():string{return this.txid+':'+this.index.toString();}
 equals(other:unknown):boolean{return other instanceof OutPoint&&other.txid===this.txid&&other.index===this.index;}
}
export enum UTXOState{UNSPENT='UNSPENT',SPENT='SPENT',UNKNOWN='UNKNOWN',INCONSISTENT='INCONSISTENT'}Object.freeze(UTXOState);
export function observationState(found:boolean|null,options:{readonly spentEvidence?:boolean}={}):UTXOState{const spent=options.spentEvidence??false;if((found!==null&&typeof found!=='boolean')||typeof spent!=='boolean')throw new ValidationError(4004);return found===true?(spent?UTXOState.INCONSISTENT:UTXOState.UNSPENT):(spent?UTXOState.SPENT:UTXOState.UNKNOWN);}
export function coinbaseMature(createdHeight:bigint,candidateSpendHeight:bigint):boolean{return blockHeight(candidateSpendHeight)-blockHeight(createdHeight)>=BigInt(PROTOCOL.consensus.coinbase_maturity);}
export class UTXOObservation{
 readonly source='core_gettxout';
 constructor(readonly outpoint:OutPoint,readonly state:UTXOState,readonly bestBlockHash:string,readonly amount:Amount|null,readonly confirmations:bigint|null,readonly coinbase:boolean|null,readonly scriptPubKey:ScriptPubKey|null){Object.freeze(this);}
 get mature():boolean|null{if(this.state!==UTXOState.UNSPENT)return null;if(this.coinbase===false)return true;return this.coinbase===true&&this.confirmations!==null?this.confirmations>=BigInt(PROTOCOL.consensus.coinbase_maturity):null;}
}
export class WalletUTXO{
 constructor(readonly outpoint:OutPoint,readonly amount:Amount,readonly confirmations:bigint,readonly scriptPubKey:ScriptPubKey,readonly spendable:boolean,readonly solvable:boolean,readonly safe:boolean,readonly observation:UTXOObservation,readonly locked:boolean,readonly walletEligible:boolean,readonly additionalFields:Readonly<Record<string,JSONValue>>){Object.freeze(this);}
 get eligible():boolean{return this.walletEligible&&!this.locked&&this.spendable&&this.solvable&&this.safe&&this.observation.state===UTXOState.UNSPENT&&this.observation.mature===true;}
}
export class WalletUTXOCandidates{constructor(readonly outputs:readonly WalletUTXO[],readonly complete:boolean,readonly maximumOutputs:number){Object.freeze(this.outputs);Object.freeze(this);}}
export interface UTXOFilters{readonly minimumConfirmations?:bigint;readonly maximumConfirmations?:bigint;readonly maximumOutputs?:number;readonly includeImmature?:boolean;readonly addresses?:readonly Address[];readonly eligibleOnly?:boolean;readonly signal?:AbortSignal;}
function int(v:unknown,k:string):bigint{return fieldValue(v,k,'integer') as bigint;}
function str(v:unknown,k:string):string{return fieldValue(v,k,'string') as string;}
function bool(v:unknown,k:string):boolean{return fieldValue(v,k,'boolean') as boolean;}
function list(v:unknown):readonly JSONValue[]{if(!Array.isArray(v))throw new ValidationError(4005);return v as readonly JSONValue[];}
function amount(v:unknown):Amount{if(typeof v!=='string'&&typeof v!=='bigint'&&!(v instanceof ExactDecimal))throw new ValidationError(4005);return Amount.fromRpc(v);}
export class UTXOClient{
 #rpc:RPCInterface;#node:RPCInterface;
 constructor(rpc:RPCInterface,node?:RPCInterface){this.#rpc=rpc;this.#node=node??(rpc.endpoint.wallet===undefined?rpc:rpcBinding(rpc).root);if(this.#node.endpoint.wallet!==undefined||!this.#node.endpoint.network.equals(rpc.endpoint.network)||this.#node.endpoint.host!==rpc.endpoint.host||this.#node.endpoint.port!==rpc.endpoint.port||this.#node.endpoint.scheme!==rpc.endpoint.scheme)throw new ValidationError(4020);Object.freeze(this);}
 #check():void{if(this.#rpc.state===ConnectionState.CLOSED)throw new TransportError(1006,undefined,{executionState:ExecutionState.NOT_SUBMITTED});}
 async #nodeCall(method:string,params:RPCParameters=[],options:CallOptions={}):Promise<JSONValue>{this.#check();return await this.#node.call(method,params,options);}
 async lookup(outpoint:OutPoint,options:{readonly includeMempool?:boolean;readonly signal?:AbortSignal}={}):Promise<UTXOObservation>{this.#check();if(!(outpoint instanceof OutPoint))throw new ValidationError(4019);const request=new TxOutRequest(outpoint.txid,outpoint.index,options.includeMempool??true);const value=await this.#nodeCall(request.toRpc().method,request.toRpc().params,{...(options.signal?{signal:options.signal}:{})});
  if(value===null)return new UTXOObservation(outpoint,UTXOState.UNKNOWN,hashIdentifier(await this.#nodeCall('getbestblockhash')),null,null,null,null);
  const info=UTXOInfo.fromRpc(value);if(info===null)throw new ValidationError(4005);return new UTXOObservation(outpoint,UTXOState.UNSPENT,info.bestBlock,info.amount,info.confirmations,info.coinbase,new ScriptPubKey(hexBytes(info.scriptPubKey['hex'])));
 }
 async #walletPage(filters:UTXOFilters,requireComplete:boolean):Promise<WalletUTXOCandidates>{
  this.#check();if(this.#rpc.endpoint.wallet===undefined)throw new WalletError(6001);const min=filters.minimumConfirmations??1n,max=filters.maximumConfirmations??9999999n,maximum=filters.maximumOutputs??100,immature=filters.includeImmature??false,addresses=filters.addresses??[],eligibleOnly=filters.eligibleOnly??false;blockHeight(min);blockHeight(max);
  if(max<min||!Number.isInteger(maximum)||maximum<1||maximum>1000||typeof immature!=='boolean'||typeof eligibleOnly!=='boolean'||!Array.isArray(addresses)||addresses.length>1000)throw new ValidationError(4001);if(addresses.some(a=>!(a instanceof Address)||!a.network.equals(this.#rpc.endpoint.network)))throw new ValidationError(4012);if(new Set(addresses.map(a=>a.text)).size!==addresses.length)throw new ValidationError(4001);
  const opts=filters.signal?{signal:filters.signal}:{},before=hashIdentifier(await this.#nodeCall('getbestblockhash',[],opts)),locked=new Set((await this.walletLocks()).map(p=>p.toString()));
  const get=async(include:boolean)=>{const values=list(await this.#rpc.call('listunspent',[min,max,addresses.map(a=>a.text),true,{maximumCount:maximum+1,include_immature_coinbase:include}],opts));if(values.length>maximum+1)throw new ResourceError(9008);return values;};
  const values=await get(immature),selection=immature?await get(false):values,more=values.length>maximum||selection.length>maximum;if(more&&requireComplete)throw new ResourceError(9008);const selected=new Set(selection.slice(0,maximum).map(v=>new OutPoint(str(v,'txid'),int(v,'vout')).toString()));
  const result:WalletUTXO[]=[],seen=new Set<string>();for(const v of values.slice(0,maximum)){const point=new OutPoint(str(v,'txid'),int(v,'vout'));if(seen.has(point.toString()))throw new ValidationError(4005);seen.add(point.toString());const observation=await this.lookup(point,{...(filters.signal?{signal:filters.signal}:{})}),units=amount(jsonObject(v)?v['amount']:undefined),confirmations=int(v,'confirmations'),script=new ScriptPubKey(hexBytes(str(v,'scriptPubKey')));if(confirmations<min||confirmations>max)throw new ValidationError(4005);
   if(observation.state===UTXOState.UNSPENT&&(!observation.amount?.equals(units)||!Buffer.from(observation.scriptPubKey!.raw).equals(script.raw)||observation.confirmations!==confirmations))throw new ValidationError(4005);
   const fields=freezeJSON(Object.fromEntries(Object.entries(v as Record<string,JSONValue>).filter(([k])=>!['txid','vout','amount','confirmations','scriptPubKey','spendable','solvable','safe'].includes(k)))) as Readonly<Record<string,JSONValue>>;const item=new WalletUTXO(point,units,confirmations,script,bool(v,'spendable'),bool(v,'solvable'),bool(v,'safe'),observation,locked.has(point.toString()),selected.has(point.toString()),fields);if(!eligibleOnly||item.eligible)result.push(item);
  }
  if(await this.#nodeCall('getbestblockhash',[],opts)!==before||result.some(u=>u.observation.bestBlockHash!==before))throw new FinancialSafetyError(8016);return new WalletUTXOCandidates(Object.freeze(result),!more,maximum);
 }
 async walletUnspent(filters:UTXOFilters={}):Promise<readonly WalletUTXO[]>{return(await this.#walletPage(filters,true)).outputs;}
 async walletCandidates(filters:UTXOFilters={}):Promise<WalletUTXOCandidates>{return await this.#walletPage(filters,false);}
 async walletLocks():Promise<readonly OutPoint[]>{this.#check();if(this.#rpc.endpoint.wallet===undefined)throw new WalletError(6001);const values=list(await this.#rpc.call('listlockunspent'));if(values.length>1000)throw new ResourceError(9008);const result=values.map(v=>new OutPoint(str(v,'txid'),int(v,'vout')));if(new Set(result.map(p=>p.toString())).size!==result.length)throw new ValidationError(4005);return Object.freeze(result);}
 async utxoSetInfo():Promise<Readonly<Record<string,JSONValue>>>{const value=await this.#nodeCall('gettxoutsetinfo');if(int(value,'height')<0n||int(value,'txouts')<0n)throw new ValidationError(4005);hashIdentifier(str(value,'bestblock'));return freezeJSON(value) as Readonly<Record<string,JSONValue>>;}
 async scanAddresses(addresses:readonly Address[],options:{readonly authorizeScan?:true;readonly maximumOutputs?:number;readonly timeoutMs?:number;readonly signal?:AbortSignal}={}):Promise<Readonly<Record<string,JSONValue>>>{
  if(options.authorizeScan!==true)throw new ValidationError(4001);const max=options.maximumOutputs??1000;if(!Array.isArray(addresses)||addresses.length<1||addresses.length>1000||addresses.some(a=>!(a instanceof Address)||!a.network.equals(this.#rpc.endpoint.network)))throw new ValidationError(4012);if(!Number.isInteger(max)||max<1||max>1000)throw new ValidationError(4001);
  const value=await this.#nodeCall('scantxoutset',['start',addresses.map(a=>({desc:'addr('+a.text+')'}))],{authorizeMutation:true,timeoutMs:options.timeoutMs??600000,...(options.signal?{signal:options.signal}:{})});if(!jsonObject(value)||value['success']!==true)throw new ResourceError(9008);if(int(value,'height')<0n)throw new ValidationError(4005);hashIdentifier(str(value,'bestblock'));const unspent=list(value['unspents']);if(unspent.length>max)throw new ResourceError(9008);for(const item of unspent){new OutPoint(str(item,'txid'),int(item,'vout'));amount(jsonObject(item)?item['amount']:undefined);}return freezeJSON(value) as Readonly<Record<string,JSONValue>>;
 }
 async scanStatus():Promise<Readonly<Record<string,JSONValue>>|null>{const value=await this.#nodeCall('scantxoutset',['status'],{authorizeMutation:true});if(value===null)return null;const progress=int(value,'progress');if(progress<0n||progress>100n)throw new ValidationError(4005);return freezeJSON(value) as Readonly<Record<string,JSONValue>>;}
 async abortScan(options:{readonly authorizeAbort?:true}={}):Promise<boolean>{if(options.authorizeAbort!==true)throw new ValidationError(4001);const value=await this.#nodeCall('scantxoutset',['abort'],{authorizeMutation:true});if(typeof value!=='boolean')throw new ValidationError(4005);return value;}
 async *iterWalletUnspent(filters:UTXOFilters={}):AsyncGenerator<WalletUTXO>{yield*await this.walletUnspent(filters);}
 static total(values:readonly WalletUTXO[]):Amount{if(!Array.isArray(values)||values.length>1000||values.some(v=>!(v instanceof WalletUTXO)))throw new ValidationError(4004);if(values.some(v=>v.observation.state!==UTXOState.UNSPENT))throw new FinancialSafetyError(8004);return checkedTotal(values.map(v=>v.amount));}
}
