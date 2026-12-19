// SPDX-License-Identifier: MIT
// Encoding follows pinned Core Bech32m; see the retained Bech32 license notice.
import {NetworkParameters,PROTOCOL} from './network.js';
export type AddressKind='STANDARD_PQ'|'MERCAWEAVE'|'UNKNOWN';
const CHARSET=PROTOCOL.address_encoding.charset,CHECKSUM=PROTOCOL.address_encoding.bech32m_checksum_constant;
function invalid():never{throw new RangeError('Invalid native witness address');}
function polymod(values:readonly number[]):number{let checksum=1;for(const value of values){const top=checksum>>>25;checksum=((checksum&0x1ffffff)<<5)^value;for(const[index,generator]of[0x3b6a57b2,0x26508e6d,0x1ea119fa,0x3d4233dd,0x2a1462b3].entries())if((top>>>index)&1)checksum^=generator;}return checksum>>>0;}
function expand(hrp:string):number[]{return[...Array.from(hrp,c=>c.charCodeAt(0)>>>5),0,...Array.from(hrp,c=>c.charCodeAt(0)&31)];}
function bits(values:Iterable<number>,source:number,target:number,pad:boolean):number[]{let accumulator=0,available=0;const result:number[]=[],mask=(1<<target)-1;for(const value of values){if(!Number.isInteger(value)||value<0||(value>>>source)!==0)invalid();accumulator=((accumulator<<source)|value)&((1<<(source+target-1))-1);available+=source;while(available>=target){available-=target;result.push((accumulator>>>available)&mask);}}if(pad){if(available)result.push((accumulator<<(target-available))&mask);}else if(available>=source||((accumulator<<(target-available))&mask))invalid();return result;}
export function recognizeAddress(version:number,programBytes:number):AddressKind{return Number.isInteger(version)&&programBytes===32?(version===2?'STANDARD_PQ':version===3?'MERCAWEAVE':'UNKNOWN'):'UNKNOWN';}
export class Address{
 readonly network:NetworkParameters;readonly witnessVersion:number;#program:Uint8Array;
 constructor(network:NetworkParameters,witnessVersion:number,program:Uint8Array){if(!(network instanceof NetworkParameters))throw new TypeError('Explicit NetworkParameters required');if(!(program instanceof Uint8Array)||recognizeAddress(witnessVersion,program.length)==='UNKNOWN')invalid();this.network=network;this.witnessVersion=witnessVersion;this.#program=Uint8Array.from(program);Object.freeze(this);}
 get program():Uint8Array{return Uint8Array.from(this.#program);}
 get kind():AddressKind{return recognizeAddress(this.witnessVersion,this.#program.length);}
 get text():string{const hrp=this.network.bech32Hrp,values=[this.witnessVersion,...bits(this.#program,8,5,true)],checksum=polymod([...expand(hrp),...values,0,0,0,0,0,0])^CHECKSUM;return hrp+'1'+[...values,...Array.from({length:6},(_,i)=>(checksum>>>(5*(5-i)))&31)].map(v=>CHARSET[v]).join('');}
 toString():string{return this.text;}
 get scriptPubKey():Uint8Array{return Uint8Array.from([0x50+this.witnessVersion,32,...this.#program]);}
 static parse(text:string,network:NetworkParameters):Address{if(!(network instanceof NetworkParameters))throw new TypeError('Explicit NetworkParameters required');if(typeof text!=='string'||text.length<8||text.length>90||[...text].some(c=>c.charCodeAt(0)<33||c.charCodeAt(0)>126)||text!==text.toLowerCase()&&text!==text.toUpperCase())invalid();text=text.toLowerCase();const at=text.lastIndexOf('1');if(at<1||at+7>text.length)invalid();const hrp=text.slice(0,at);if(hrp!==network.bech32Hrp)throw new RangeError('Address network mismatch');const values=[...text.slice(at+1)].map(c=>CHARSET.indexOf(c));if(values.some(x=>x<0)||polymod([...expand(hrp),...values])!==CHECKSUM)invalid();const payload=values.slice(0,-6);if(!payload.length)invalid();return new Address(network,payload[0]!,Uint8Array.from(bits(payload.slice(1),5,8,false)));}
 equals(other:unknown):boolean{return other instanceof Address&&other.network.equals(this.network)&&other.witnessVersion===this.witnessVersion&&Buffer.from(other.#program).equals(this.#program);}
}
export class ScriptPubKey{
 #raw:Uint8Array;
 constructor(raw:Uint8Array){if(!(raw instanceof Uint8Array)||raw.length>16777216)throw new RangeError('Invalid script bytes');this.#raw=Uint8Array.from(raw);Object.freeze(this);}
 get raw():Uint8Array{return Uint8Array.from(this.#raw);}
 get kind():AddressKind{return this.#raw.length===34&&this.#raw[1]===32?recognizeAddress(this.#raw[0]!-0x50,32):'UNKNOWN';}
 address(network:NetworkParameters):Address{if(this.kind==='UNKNOWN')invalid();return new Address(network,this.#raw[0]!-0x50,this.#raw.subarray(2));}
}
