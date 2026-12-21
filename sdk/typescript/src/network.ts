// SPDX-License-Identifier: MIT
import {createHash} from 'node:crypto';
import type {NetworkName} from './contracts.js';
import {REFERENCE} from './reference.js';
function deepFreeze(value:unknown):void{if(value&&typeof value==='object'){for(const item of Object.values(value))deepFreeze(item);Object.freeze(value);}}
deepFreeze(REFERENCE);
export const PROTOCOL=REFERENCE;
export const PROTOCOL_VERSION=70017;
export const CURRENT_TRANSACTION_VERSION=2;

export function supportedCoreVersion(version: unknown): version is bigint {
 return version === 10004n || version === 10005n;
}
const SIGNET_CHALLENGE='5220a61fde7ab59366186f3270da2f342cd7d05ea76b11c885d6711d55c2ae21a997';
export interface NetworkOptions{readonly genesisHash?:string;readonly mercahashV2Height?:bigint|null;readonly mercaweaveHeight?:bigint|null;readonly witnessResourceHeight?:bigint|null;readonly signetChallenge?:Uint8Array|null;}
interface Defaults{readonly genesis_hash:string;readonly rpc_chain:string;readonly rpc_port:number;readonly p2p_port:number;readonly bech32_hrp:string;readonly message_start_hex:string;readonly initial_capacity_bytes:number;readonly capacity_4mib_height:number|null;readonly mercahash_v2_height:number|null;readonly mercaweave_height:number|null;readonly witness_resource_height:number|null;}
const defaults=REFERENCE.networks as Readonly<Record<NetworkName,Defaults>>;
function height(value:bigint):void{if(typeof value!=='bigint'||value<0n||value>9223372036854775807n)throw new RangeError('Nonnegative signed64 height required');}
function hash(value:string):void{if(typeof value!=='string'||!/^[0-9a-f]{64}$/.test(value))throw new RangeError('Lowercase256bit hash required');}
function activationHeight(value:bigint|null):void{if(value!==null){height(value);if(value>=2147483647n)throw new RangeError('Activation exceeds Core configuration range');}}
function configured(value:bigint|null|undefined,fallback:number|null):bigint|null{return value===undefined?(fallback===null?null:BigInt(fallback)):value;}
export class NetworkParameters{
 readonly network:NetworkName;readonly genesisHash:string;readonly mercahashV2Height:bigint|null;readonly mercaweaveHeight:bigint|null;readonly witnessResourceHeight:bigint|null;#challenge:Uint8Array|null;
 constructor(network:NetworkName,options:NetworkOptions={}){
  if(!Object.hasOwn(defaults,network))throw new RangeError('Explicit recognized network required');this.network=network;const d=defaults[network];this.genesisHash=options.genesisHash??d.genesis_hash;hash(this.genesisHash);
  this.mercahashV2Height=configured(options.mercahashV2Height,d.mercahash_v2_height);this.mercaweaveHeight=configured(options.mercaweaveHeight,d.mercaweave_height);this.witnessResourceHeight=configured(options.witnessResourceHeight,d.witness_resource_height);
  for(const h of [this.mercahashV2Height,this.mercaweaveHeight,this.witnessResourceHeight])activationHeight(h);
  if(network==='mainnet'||network==='testnet'){if(this.genesisHash!==d.genesis_hash||this.mercahashV2Height!==configured(undefined,d.mercahash_v2_height)||this.mercaweaveHeight!==configured(undefined,d.mercaweave_height)||this.witnessResourceHeight!==configured(undefined,d.witness_resource_height))throw new RangeError('Public network overrides forbidden');}
  if(network==='regtest'){const allowed=this.mercahashV2Height===0n?Object.values(REFERENCE.networks.regtest.alternative_genesis):[d.genesis_hash];if(!allowed.includes(this.genesisHash)||this.witnessResourceHeight!==null)throw new RangeError('Inconsistent regtest configuration');}
  if(network==='signet'&&(this.genesisHash!==d.genesis_hash||this.mercahashV2Height!==configured(undefined,d.mercahash_v2_height)||this.mercaweaveHeight!==configured(undefined,d.mercaweave_height)||this.witnessResourceHeight!==configured(undefined,d.witness_resource_height)))throw new RangeError('Signet overrides unsupported');
  const challenge=options.signetChallenge??null;if(challenge!==null&&(network!=='signet'||!(challenge instanceof Uint8Array)||challenge.length<1||challenge.length>10000))throw new RangeError('Invalid explicit signet challenge');this.#challenge=challenge===null?null:Uint8Array.from(challenge);Object.freeze(this);
 }
 get defaults():Readonly<Defaults>{return defaults[this.network];}
 get rpcChain():string{return this.defaults.rpc_chain;}
 get rpcPort():number{return this.defaults.rpc_port;}
 get p2pPort():number{return this.defaults.p2p_port;}
 get bech32Hrp():string{return this.defaults.bech32_hrp;}
 get genesisBytes():Uint8Array{return Uint8Array.from(Buffer.from(this.genesisHash,'hex').reverse());}
 get signetChallenge():Uint8Array|null{return this.#challenge===null?null:Uint8Array.from(this.#challenge);}
 get expectedSignetChallenge():Uint8Array|null{return this.network!=='signet'?null:Uint8Array.from(this.#challenge??Buffer.from(SIGNET_CHALLENGE,'hex'));}
 get messageStart():Uint8Array{if(this.#challenge!==null){const n=this.#challenge.length,length=n<253?Buffer.from([n]):Buffer.from([253,n&255,n>>>8]);return createHash('sha256').update(createHash('sha256').update(Buffer.concat([length,this.#challenge])).digest()).digest().subarray(0,4);}return Uint8Array.from(Buffer.from(this.defaults.message_start_hex,'hex'));}
 verifyIdentity(chain:string,genesisHash:string,signetChallenge:Uint8Array|null=null):void{hash(genesisHash);if(chain!==this.rpcChain||genesisHash!==this.genesisHash)throw new RangeError('Node network identity mismatch');const expected=this.expectedSignetChallenge;if(expected!==null&&(!(signetChallenge instanceof Uint8Array)||!Buffer.from(expected).equals(signetChallenge)))throw new RangeError('Signet challenge evidence missing/inconsistent');}
 activation(feature:'mercahash_v2'|'mercaweave'|'witness_resource',at:bigint):boolean{height(at);const value=feature==='mercahash_v2'?this.mercahashV2Height:feature==='mercaweave'?this.mercaweaveHeight:feature==='witness_resource'?this.witnessResourceHeight:undefined;if(value===undefined)throw new RangeError('Unknown activation feature');return value!==null&&at>=value;}
 capacityBytes(at:bigint):bigint{height(at);let initial=BigInt(this.defaults.initial_capacity_bytes);const transition=this.defaults.capacity_4mib_height;if(transition!==null&&at>=BigInt(transition))initial=BigInt(REFERENCE.consensus.block_capacity.initial_bytes);const schedule=REFERENCE.consensus.block_capacity;const exponent=at/BigInt(schedule.doubling_interval_blocks);const capped=exponent>BigInt(schedule.maximum_legacy_schedule_doublings)?BigInt(schedule.maximum_legacy_schedule_doublings):exponent;const result=initial<<capped,maximum=BigInt(schedule.maximum_bytes);return result>maximum?maximum:result;}
 equals(other:unknown):boolean{return other instanceof NetworkParameters&&other.network===this.network&&other.genesisHash===this.genesisHash&&other.mercahashV2Height===this.mercahashV2Height&&other.mercaweaveHeight===this.mercaweaveHeight&&other.witnessResourceHeight===this.witnessResourceHeight&&Buffer.from(other.expectedSignetChallenge??[]).equals(Buffer.from(this.expectedSignetChallenge??[]));}
}
export function networkParameters(network:NetworkName,options:NetworkOptions={}):NetworkParameters{return new NetworkParameters(network,options);}
