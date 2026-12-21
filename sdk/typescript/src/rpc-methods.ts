// SPDX-License-Identifier: MIT
import {RPC_CATALOGUE_DATA} from './rpc-catalogue.js';
import {RPCRequest,type JSONValue} from './rpc-codec.js';
import type {RPCInterface} from './rpc-client.js';
import {ChainInfo,NetworkInfo,BlockHeader,UTXOInfo,WalletInfo,WalletTransaction,PrivateBroadcastPage,hashIdentifier} from './rpc-models.js';
import {CoreRPCError,CompatibilityError,WalletError,ValidationError,ExecutionState} from './errors.js';
export enum ExecutionClass{READ_ONLY='read_only',MUTATION='mutation',FINANCIAL='financial',BROADCAST='broadcast',UNKNOWN='unknown'}
export enum Capability{AVAILABLE='AVAILABLE',UNAVAILABLE='UNAVAILABLE',UNSUPPORTED='UNSUPPORTED',UNKNOWN='UNKNOWN'}
export enum RPCDomain{NODE='node',WALLET='wallet',MINING='mining',ADMINISTRATIVE='administrative'}
for(const value of[ExecutionClass,Capability,RPCDomain])Object.freeze(value);
export interface RPCMethod{readonly name:string;readonly category:string;readonly walletScope:'node'|'wallet_required';readonly executionClass:ExecutionClass;readonly source:string;readonly sourceLine:number;readonly typedResult:boolean;readonly domain:RPCDomain;readonly operational:boolean;}
for(const value of Object.values(RPC_CATALOGUE_DATA))Object.freeze(value);
export const METHODS:Readonly<Record<string,RPCMethod>>=Object.freeze(RPC_CATALOGUE_DATA) as unknown as Readonly<Record<string,RPCMethod>>;
export class BlockHashRequest{
 constructor(readonly height:bigint){if(typeof height!=='bigint'||height<0n||height>2147483647n)throw new ValidationError(4016,undefined,{executionState:ExecutionState.NOT_SUBMITTED});Object.freeze(this);}
 toRpc():RPCRequest{return new RPCRequest('getblockhash',{height:this.height});}
}
export class BlockHeaderRequest{
 readonly blockHash:string;constructor(blockHash:string){this.blockHash=hashIdentifier(blockHash);Object.freeze(this);}
 toRpc():RPCRequest{return new RPCRequest('getblockheader',{blockhash:this.blockHash,verbose:true});}
}
export class TxOutRequest{
 readonly txid:string;constructor(txid:string,readonly vout:bigint,readonly includeMempool=true){this.txid=hashIdentifier(txid);if(typeof vout!=='bigint'||vout<0n||vout>4294967295n||typeof includeMempool!=='boolean')throw new ValidationError(4019,undefined,{executionState:ExecutionState.NOT_SUBMITTED});Object.freeze(this);}
 toRpc():RPCRequest{return new RPCRequest('gettxout',{txid:this.txid,n:this.vout,include_mempool:this.includeMempool});}
}
export class TypedCall<T>{
 constructor(readonly request:RPCRequest,readonly decode:(value:JSONValue)=>T){if(!(request instanceof RPCRequest)||!Object.hasOwn(METHODS,request.method)||typeof decode!=='function')throw new CompatibilityError(5009,undefined,{executionState:ExecutionState.NOT_SUBMITTED});Object.freeze(this);}
}
export class TypedRPC{
 constructor(readonly client:RPCInterface){if(!client||typeof client.call!=='function')throw new TypeError('RPC client required');}
 async execute<T>(call:TypedCall<T>):Promise<T>{if(!(call instanceof TypedCall))throw new ValidationError(4004);try{return call.decode(await this.client.call(call.request.method,call.request.params));}catch(error){
  if(error instanceof CoreRPCError){if(error.coreRpcCode===-32601)throw new CompatibilityError(5005,undefined,{coreRpcCode:error.coreRpcCode,executionState:ExecutionState.RPC_ERROR});if(error.coreRpcCode===-18||error.coreRpcCode===-19)throw new WalletError(error.coreRpcCode===-18?6002:6001,undefined,{coreRpcCode:error.coreRpcCode,executionState:ExecutionState.RPC_ERROR});}
  if(error instanceof TypeError||error instanceof RangeError)throw new ValidationError(4005);throw error;
 }}
 async chainInfo():Promise<ChainInfo>{return await this.execute(new TypedCall(new RPCRequest('getblockchaininfo'),ChainInfo.fromRpc));}
 async networkInfo():Promise<NetworkInfo>{return await this.execute(new TypedCall(new RPCRequest('getnetworkinfo'),NetworkInfo.fromRpc));}
 async privateBroadcastInfo(options: {readonly limit?: bigint; readonly cursor?: string} = {}): Promise<PrivateBroadcastPage> {
  const params: Record<string, bigint | string> = {};
  if (options.limit !== undefined) {
   if (typeof options.limit !== 'bigint' || options.limit < 1n || options.limit > 512n) throw new ValidationError(4004);
   params['limit'] = options.limit;
  }
  if (options.cursor !== undefined) {
   if (typeof options.cursor !== 'string' || options.cursor.length < 1 || options.cursor.length > 85) throw new ValidationError(4004);
   params['cursor'] = options.cursor;
  }
  return await this.execute(new TypedCall(new RPCRequest('getprivatebroadcastinfo', Object.keys(params).length ? params : []), PrivateBroadcastPage.fromRpc));
 }
 async blockHash(request:BlockHashRequest):Promise<string>{if(!(request instanceof BlockHashRequest))throw new ValidationError(4004);return await this.execute(new TypedCall(request.toRpc(),hashIdentifier));}
 async blockHeader(request:BlockHeaderRequest):Promise<BlockHeader>{if(!(request instanceof BlockHeaderRequest))throw new ValidationError(4004);return await this.execute(new TypedCall(request.toRpc(),BlockHeader.fromRpc));}
 async txOut(request:TxOutRequest):Promise<UTXOInfo|null>{if(!(request instanceof TxOutRequest))throw new ValidationError(4004);return await this.execute(new TypedCall(request.toRpc(),UTXOInfo.fromRpc));}
 async walletInfo():Promise<WalletInfo>{return await this.execute(new TypedCall(new RPCRequest('getwalletinfo'),WalletInfo.fromRpc));}
 async walletTransaction(txid:string):Promise<WalletTransaction>{return await this.execute(new TypedCall(new RPCRequest('gettransaction',{txid:hashIdentifier(txid)}),WalletTransaction.fromRpc));}
 async capability(method:string):Promise<Capability>{if(!Object.hasOwn(METHODS,method))return Capability.UNSUPPORTED;let help:JSONValue;try{help=await this.client.call('help');}catch(error){if(error instanceof CoreRPCError)return error.coreRpcCode===-32601?Capability.UNSUPPORTED:Capability.UNKNOWN;throw error;}if(typeof help!=='string'||Buffer.byteLength(help)>16777216)return Capability.UNKNOWN;const names=new Set(help.split('\n').filter(line=>/^[a-z][a-z0-9_]*(?:\s|\(|$)/.test(line)).map(line=>line.split(/[\s(]/)[0]!));return names.has(method)?Capability.AVAILABLE:Capability.UNAVAILABLE;}
}
