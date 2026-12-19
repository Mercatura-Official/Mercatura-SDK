// SPDX-License-Identifier: MIT
import {Amount,ExactDecimal} from './amounts.js';
import {TypedRPC,BlockHashRequest,BlockHeaderRequest} from './rpc-methods.js';
import {type RPCInterface,type CallOptions} from './rpc-client.js';
import {fieldValue,freezeJSON,hashIdentifier,hexBytes,ChainInfo,NetworkInfo,BlockHeader} from './rpc-models.js';
import {jsonObject,type JSONValue} from './rpc-codec.js';
import {ValidationError,FinancialSafetyError,TransportError,ExecutionState} from './errors.js';
export function blockHeight(value:bigint):bigint{if(typeof value!=='bigint'||value<0n||value>2147483647n)throw new ValidationError(4016);return value;}
function int(v:unknown,k:string):bigint{return fieldValue(v,k,'integer') as bigint;}
function str(v:unknown,k:string):string{return fieldValue(v,k,'string') as string;}
function obj(v:unknown):Record<string,JSONValue>{if(!jsonObject(v))throw new ValidationError(4005);return v;}
function extra(v:unknown,known:readonly string[]):Readonly<Record<string,JSONValue>>{return freezeJSON(Object.fromEntries(Object.entries(obj(v)).filter(([k])=>!known.includes(k)))) as Readonly<Record<string,JSONValue>>;}
function decimal(value:unknown,unitInterval=false):ExactDecimal{if(typeof value!=='bigint'&&!(value instanceof ExactDecimal))throw new ValidationError(4005);const d=new ExactDecimal(value.toString()),m=/^(-?)([0-9]+)(?:\.([0-9]+))?(?:[eE]([+-]?[0-9]+))?$/.exec(d.token)!;const exponent=BigInt(m[4]??'0')-BigInt((m[3]??'').length);if(exponent < -512n||exponent>512n)throw new ValidationError(4005);const coefficient=BigInt(m[2]!+(m[3]??''))*(m[1]? -1n:1n);const numerator=coefficient*(exponent>=0n?10n**exponent:1n),denominator=exponent<0n?10n**(-exponent):1n;if(numerator<0n||(unitInterval&&numerator>denominator))throw new ValidationError(4005);return d;}
export enum HistoricalAvailability{PRUNED='PRUNED',NOT_DOWNLOADED='NOT_DOWNLOADED',UNKNOWN='UNKNOWN',BODY_EXPECTED='BODY_EXPECTED'}
Object.freeze(HistoricalAvailability);
export class ChainObservation{
 constructor(readonly bestBlockHash:string,readonly height:bigint,readonly headers:bigint,readonly initialBlockDownload:boolean,readonly verificationProgress:ExactDecimal,readonly chainwork:bigint,readonly difficulty:ExactDecimal,readonly pruned:boolean,readonly pruneHeight:bigint|null){Object.freeze(this);}
 get synchronized():boolean{return!this.initialBlockDownload&&this.height===this.headers;}
}
export class ConfirmationObservation{
 readonly source='core_rpc_multi_call_checked';readonly atomic=false;
 constructor(readonly blockHash:string,readonly blockHeight:bigint,readonly tipHash:string,readonly tipHeight:bigint,readonly active:boolean,readonly confirmations:bigint){Object.freeze(this);}
}
export class DecodedBlock{
 private constructor(readonly blockHash:string,readonly height:bigint,readonly confirmations:bigint,readonly transactions:readonly JSONValue[],readonly additionalFields:Readonly<Record<string,JSONValue>>){Object.freeze(this);}
 static fromRpc(value:unknown):DecodedBlock{const v=obj(value),transactions=v['tx'];if(!Array.isArray(transactions))throw new ValidationError(4005);for(const tx of transactions)hashIdentifier(typeof tx==='string'?tx:str(tx,'txid'));return new DecodedBlock(hashIdentifier(str(v,'hash')),blockHeight(int(v,'height')),int(v,'confirmations'),freezeJSON(transactions) as readonly JSONValue[],extra(v,['hash','height','confirmations','tx']));}
}
export class EmissionInfo{
 private constructor(readonly height:bigint,readonly bestBlockHash:string,readonly phase:string,readonly currentSubsidy:Amount|null,readonly nextHeight:bigint,readonly nextSubsidy:Amount,readonly additionalFields:Readonly<Record<string,JSONValue>>){Object.freeze(this);}
 static fromRpc(value:unknown):EmissionInfo{const v=obj(value),current=obj(v['current']),next=obj(v['next']),height=blockHeight(int(v,'height')),phase=str(v,'phase'),nextHeight=blockHeight(int(next,'height'));if(!['genesis','bootstrap','adaptive'].includes(phase)||nextHeight!==height+1n)throw new ValidationError(4005);return new EmissionInfo(height,hashIdentifier(str(v,'bestblockhash')),phase,Object.hasOwn(current,'subsidy')?new Amount(int(current,'subsidy')):null,nextHeight,new Amount(int(next,'subsidy')),freezeJSON(v) as Readonly<Record<string,JSONValue>>);}
}
export class BlockchainClient{
 #rpc:RPCInterface;#typed:TypedRPC;
 constructor(rpc:RPCInterface){if(!rpc||rpc.endpoint.wallet!==undefined)throw new TypeError('Root RPC required');this.#rpc=rpc;this.#typed=new TypedRPC(rpc);Object.freeze(this);}
 async info():Promise<ChainInfo>{return await this.#typed.chainInfo();}
 async height():Promise<bigint>{return blockHeight(await this.#rpc.call('getblockcount') as bigint);}
 async bestBlockHash():Promise<string>{return hashIdentifier(await this.#rpc.call('getbestblockhash'));}
 async blockHash(height:bigint):Promise<string>{return await this.#typed.blockHash(new BlockHashRequest(height));}
 async header(blockHash:string):Promise<BlockHeader>{return await this.#typed.blockHeader(new BlockHeaderRequest(blockHash));}
 async networkInfo():Promise<NetworkInfo>{return await this.#typed.networkInfo();}
 async observation():Promise<ChainObservation>{const info=await this.info(),v=info.additionalFields,progress=decimal(v['verificationprogress'],true),difficulty=decimal(v['difficulty']),work=BigInt('0x'+hashIdentifier(v['chainwork'])),prune=v['pruneheight']??null;if(prune!==null){if(!info.pruned)throw new ValidationError(4005);blockHeight(prune as bigint);}return new ChainObservation(info.bestBlockHash,info.blocks,info.headers,info.initialBlockDownload,progress,work,difficulty,info.pruned,prune as bigint|null);}
 async historicalAvailability(height:bigint):Promise<readonly[HistoricalAvailability,ChainObservation]>{blockHeight(height);const o=await this.observation(),state=height>o.height?HistoricalAvailability.NOT_DOWNLOADED:o.pruned&&o.pruneHeight===null?HistoricalAvailability.UNKNOWN:o.pruned&&o.pruneHeight!==null&&height<o.pruneHeight?HistoricalAvailability.PRUNED:HistoricalAvailability.BODY_EXPECTED;return Object.freeze([state,o]);}
 async block(blockHash:string,options:{readonly verbosity:0}):Promise<Uint8Array>;
 async block(blockHash:string,options:{readonly verbosity:1|2|3}):Promise<DecodedBlock>;
 async block(blockHash:string,options:{readonly verbosity:0|1|2|3}):Promise<Uint8Array|DecodedBlock>{blockHash=hashIdentifier(blockHash);if(![0,1,2,3].includes(options.verbosity))throw new ValidationError(4001);const value=await this.#rpc.call('getblock',[blockHash,options.verbosity]);if(options.verbosity===0)return hexBytes(value,Number(this.#rpc.endpoint.network.capacityBytes((await this.header(blockHash)).height)));const block=DecodedBlock.fromRpc(value);if(block.blockHash!==blockHash)throw new ValidationError(4005);return block;}
 async blockStatistics(blockHash:string,fields:readonly string[]=[]):Promise<Readonly<Record<string,JSONValue>>>{blockHash=hashIdentifier(blockHash);if(!Array.isArray(fields)||fields.length>100||fields.some(x=>typeof x!=='string'||x.length<1||x.length>64))throw new ValidationError(4001);const v=obj(await this.#rpc.call('getblockstats',[blockHash,fields]));if(Object.hasOwn(v,'subsidy'))new Amount(int(v,'subsidy'));for(const name of['totalfee','total_out'])if(Object.hasOwn(v,name)&&int(v,name)<0n)throw new ValidationError(4005);return freezeJSON(v) as Readonly<Record<string,JSONValue>>;}
 async confirmations(blockHash:string):Promise<ConfirmationObservation>{blockHash=hashIdentifier(blockHash);const before=await this.bestBlockHash(),tip=await this.header(before),block=await this.header(blockHash),active=block.height<=tip.height?(await this.blockHash(block.height))===blockHash:false,after=await this.bestBlockHash();if(after!==before)throw new FinancialSafetyError(8016);return new ConfirmationObservation(blockHash,block.height,before,tip.height,active,active?tip.height-block.height+1n:0n);}
 async isActive(blockHash:string):Promise<boolean>{return(await this.confirmations(blockHash)).active;}
 async difficulty():Promise<ExactDecimal>{return(await this.observation()).difficulty;}
 async chainwork():Promise<bigint>{return(await this.observation()).chainwork;}
 async #object(method:string):Promise<Readonly<Record<string,JSONValue>>>{return freezeJSON(obj(await this.#rpc.call(method))) as Readonly<Record<string,JSONValue>>;}
 async peers():Promise<readonly Readonly<Record<string,JSONValue>>[]>{const value=await this.#rpc.call('getpeerinfo');if(!Array.isArray(value)||value.some(x=>!jsonObject(x)))throw new ValidationError(4005);return freezeJSON(value) as readonly Readonly<Record<string,JSONValue>>[];}
 async mempool():Promise<Readonly<Record<string,JSONValue>>>{return await this.#object('getmempoolinfo');}
 async mining():Promise<Readonly<Record<string,JSONValue>>>{return await this.#object('getmininginfo');}
 async activations():Promise<Readonly<Record<string,JSONValue>>>{return await this.#object('getdeploymentinfo');}
 async emission():Promise<EmissionInfo>{return EmissionInfo.fromRpc(await this.#rpc.call('getemissioninfo'));}
 capacity(height:bigint):bigint{return this.#rpc.endpoint.network.capacityBytes(blockHeight(height));}
 nativeActivations(height:bigint):Readonly<Record<string,JSONValue>>{blockHeight(height);const n=this.#rpc.endpoint.network;return Object.freeze({height,source:'configured_network_profile',mercahash_v2:n.activation('mercahash_v2',height),mercaweave:n.activation('mercaweave',height),witness_resource:n.activation('witness_resource',height)});}
 async *iterBlockHashes(start:bigint,stop:bigint,options:{readonly maximumBlocks?:number;readonly signal?:AbortSignal}={}):AsyncGenerator<readonly[bigint,string]>{blockHeight(start);blockHeight(stop);const max=options.maximumBlocks??100;if(!Number.isInteger(max)||max<1||max>1000||stop<start||stop-start>BigInt(max))throw new ValidationError(4001);if(start===stop)return;const tip=await this.bestBlockHash();for(let h=start;h<stop;h++){if(options.signal?.aborted)throw new TransportError(1007,undefined,{executionState:ExecutionState.NOT_SUBMITTED});const value=hashIdentifier(await this.#rpc.call('getblockhash',[h],{...(options.signal?{signal:options.signal}:{})}));if(await this.bestBlockHash()!==tip)throw new FinancialSafetyError(8016);yield Object.freeze([h,value]);}}
}
