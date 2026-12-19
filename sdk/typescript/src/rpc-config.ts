// SPDX-License-Identifier: MIT
const inspectSymbol:unique symbol=Symbol.for('nodejs.util.inspect.custom');
import {constants} from 'node:fs';
import {open} from 'node:fs/promises';
import {isIP} from 'node:net';
import {NetworkParameters} from './network.js';
import {AuthenticationError,ValidationError,ExecutionState} from './errors.js';
const notSubmitted={executionState:ExecutionState.NOT_SUBMITTED};
function auth(code:number):AuthenticationError{return new AuthenticationError(code,undefined,notSubmitted);}
function invalid():ValidationError{return new ValidationError(4020,undefined,notSubmitted);}
function string(value:unknown):value is string{return typeof value==='string'&&value.length>=1&&value.length<=4096&&!/[\x00-\x1f\x7f]/.test(value)&&Buffer.from(value).toString('utf8')===value;}
export class Credentials{
 #username:string;#password:string;
 constructor(username:string,password:string){if(!string(username)||!string(password)||username.includes(':'))throw auth(2004);this.#username=username;this.#password=password;Object.freeze(this);}
 basicHeader():string{return 'Basic '+Buffer.from(this.#username+':'+this.#password,'utf8').toString('base64');}
 toJSON():string{return '[REDACTED]';}toString():string{return 'Credentials([REDACTED])';}[inspectSymbol]():string{return this.toString();}
}
export interface CredentialProvider{getCredentials(options?:{readonly refresh?:boolean}):Credentials|Promise<Credentials>;}
export class StaticCredentials implements CredentialProvider{
 #credentials:Credentials;constructor(credentials:Credentials){if(!(credentials instanceof Credentials))throw auth(2004);this.#credentials=credentials;Object.freeze(this);}
 getCredentials():Credentials{return this.#credentials;}toJSON():string{return '[REDACTED]';}[inspectSymbol]():string{return 'StaticCredentials([REDACTED])';}
}
export class EnvironmentCredentials implements CredentialProvider{
 #usernameVariable:string;#passwordVariable:string;
 constructor(usernameVariable:string,passwordVariable:string){for(const v of[usernameVariable,passwordVariable])if(typeof v!=='string'||!/^[A-Za-z_][A-Za-z0-9_]{0,127}$/.test(v))throw auth(2004);this.#usernameVariable=usernameVariable;this.#passwordVariable=passwordVariable;Object.freeze(this);}
 getCredentials():Credentials{return new Credentials(process.env[this.#usernameVariable]!,process.env[this.#passwordVariable]!);}
 toJSON():string{return '[REDACTED]';}[inspectSymbol]():string{return 'EnvironmentCredentials([REDACTED])';}
}
export class ApplicationCredentials implements CredentialProvider{
 #callback:()=>Credentials|Promise<Credentials>;
 constructor(callback:()=>Credentials|Promise<Credentials>){if(typeof callback!=='function')throw auth(2010);this.#callback=callback;Object.freeze(this);}
 async getCredentials():Promise<Credentials>{try{const c=await this.#callback();if(!(c instanceof Credentials))throw auth(2010);return c;}catch{throw auth(2010);}}
 toJSON():string{return '[REDACTED]';}[inspectSymbol]():string{return 'ApplicationCredentials([REDACTED])';}
}
export class CookieCredentials implements CredentialProvider{
 #path:string;constructor(path:string){if(typeof path!=='string'||path.length<1||path.length>4096||path.includes('\0'))throw auth(2005);this.#path=path;Object.freeze(this);}
 async getCredentials():Promise<Credentials>{
  if(process.platform==='win32'||typeof process.getuid!=='function')throw auth(2006);let fd:Awaited<ReturnType<typeof open>>|undefined;let raw:Buffer|undefined;
  try{fd=await open(this.#path,constants.O_RDONLY|constants.O_NOFOLLOW|constants.O_NONBLOCK);const stat=await fd.stat();if(!stat.isFile()||stat.uid!==process.getuid()||(stat.mode&0o077)!==0)throw auth(2006);if(stat.size>8192)throw auth(2005);raw=Buffer.alloc(8193);const{bytesRead}=await fd.read(raw,0,8193,0);if(bytesRead>8192)throw auth(2005);const text=new TextDecoder('utf-8',{fatal:true}).decode(raw.subarray(0,bytesRead)).replace(/\n$/,'');const colon=text.indexOf(':');if(colon<0)throw auth(2005);return new Credentials(text.slice(0,colon),text.slice(colon+1));}
  catch(e){if(e instanceof AuthenticationError)throw e;throw auth(2005);}finally{raw?.fill(0);await fd?.close();}
 }
 toJSON():string{return '[REDACTED]';}[inspectSymbol]():string{return 'CookieCredentials([REDACTED])';}
}
export interface EndpointOptions{readonly host?:string;readonly port?:number;readonly scheme?:'http'|'https';readonly wallet?:string;readonly caFile?:string;readonly privateTunnel?:boolean;}
export class Endpoint{
 readonly network:NetworkParameters;readonly host:string;readonly port:number;readonly scheme:'http'|'https';readonly wallet:string|undefined;readonly privateTunnel:boolean;#caFile:string|undefined;
 constructor(network:NetworkParameters,options:EndpointOptions={}){
  this.network=network;this.host=options.host??'127.0.0.1';this.scheme=options.scheme??'http';this.port=options.port??network.rpcPort;this.wallet=options.wallet;this.privateTunnel=options.privateTunnel??false;this.#caFile=options.caFile;
  if(!(network instanceof NetworkParameters)||!['http','https'].includes(this.scheme)||typeof this.privateTunnel!=='boolean'||typeof this.host!=='string'||this.host.length<1||this.host.length>253||/[\/@?#%\\]/.test(this.host)||(!isIP(this.host)&&!/^[A-Za-z0-9](?:[A-Za-z0-9.-]*[A-Za-z0-9])?$/.test(this.host))||!Number.isInteger(this.port)||this.port<1||this.port>65535)throw invalid();
  const loopback=this.host.toLowerCase()==='localhost'||this.host==='::1'||(isIP(this.host)===4&&this.host.startsWith('127.'));
  if(this.scheme==='http'&&!loopback&&!this.privateTunnel)throw auth(2008);
  if(this.wallet!==undefined&&(typeof this.wallet!=='string'||this.wallet.length<1||this.wallet.length>256||/[\x00-\x1f\x7f]/.test(this.wallet)||Buffer.from(this.wallet).toString('utf8')!==this.wallet))throw new ValidationError(4017,undefined,notSubmitted);
  if(this.#caFile!==undefined&&(this.scheme!=='https'||typeof this.#caFile!=='string'||!this.#caFile.length||this.#caFile.length>4096))throw invalid();Object.freeze(this);
 }
 static fromURL(network:NetworkParameters,url:string,options:Pick<EndpointOptions,'caFile'|'privateTunnel'>={}):Endpoint{
  if(typeof url!=='string'||url.length>2048||/[\x00-\x20\x7f]/.test(url)||url.includes('\\'))throw invalid();try{const raw=/^(https?):\/\/(\[[^\]]+\]|[^:/@?#]+)(?::([0-9]+))?\/?$/.exec(url);if(!raw)throw invalid();const u=new URL(url);if(u.username||u.password||u.search||u.hash||!['','/'].includes(u.pathname)||!['http:','https:'].includes(u.protocol))throw invalid();const host=u.hostname.replace(/^\[|\]$/g,'');return new Endpoint(network,{...options,host,scheme:u.protocol==='http:'?'http':'https',...(raw[3]?{port:Number(raw[3])}:{})});}catch{throw invalid();}
 }
 get path():string{return this.wallet===undefined?'/':'/wallet/'+encodeURIComponent(this.wallet).replace(/[!'()*]/g,c=>'%'+c.charCodeAt(0).toString(16).toUpperCase());}
 forWallet(name:string):Endpoint{if(this.wallet!==undefined)throw invalid();return new Endpoint(this.network,{host:this.host,port:this.port,scheme:this.scheme,privateTunnel:this.privateTunnel,wallet:name,...(this.#caFile===undefined?{}:{caFile:this.#caFile})});}
 async trustedCA():Promise<Uint8Array|undefined>{if(this.scheme!=='https')throw invalid();if(this.#caFile===undefined)return undefined;let fd:Awaited<ReturnType<typeof open>>|undefined;try{fd=await open(this.#caFile,constants.O_RDONLY|constants.O_NONBLOCK);const stat=await fd.stat();if(!stat.isFile()||stat.size>1048576)throw auth(2007);const out=Buffer.alloc(1048577),{bytesRead}=await fd.read(out,0,out.length,0);if(bytesRead>1048576)throw auth(2007);return out.subarray(0,bytesRead);}catch{throw auth(2007);}finally{await fd?.close();}}
}
