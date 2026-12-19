// SPDX-License-Identifier: MIT
/** Explicit Node-API loading and bounded asynchronous access to the existing C ABI. */
import {createRequire}from'node:module';
import{readFile,realpath}from'node:fs/promises';import path from'node:path';import{createHash}from'node:crypto';
import{MercaturaError,ValidationError,CompatibilityError,CryptographyError,ResourceError,ExecutionState,REGISTRY}from'./errors.js';
export interface NativeLoadOptions{readonly addonPath:string;readonly libraryPath:string;readonly addonSHA256?:string;readonly librarySHA256?:string;}
export interface NativeOperationOptions{readonly signal?:AbortSignal;}
export interface NativeLockOptions extends NativeOperationOptions{readonly requireLock?:boolean;}
export interface NativeExportOptions extends NativeOperationOptions{readonly consent:true;}
export interface NativeInfo{readonly abi:65536;readonly capabilities:bigint;readonly resources:number;readonly globalResources:number;readonly environments:number;readonly active:number;readonly queued:number;readonly inputBytes:number;}
export interface NativeWalletProfile{readonly profile:1;readonly memoryKiB:number;readonly passes:number;readonly lanes:number;readonly saltBytes:32;}
export interface NativeKeyPair{readonly secretKey:SecretKey;readonly publicKey:PublicKey;}
export interface PortableImport{readonly seed:MasterSeed;readonly metadata:readonly[number,number,number];}
type Box=object;
interface NativeResult{handles:Box[];bytes:Uint8Array[];numbers:number[];}

interface Addon{open(path:string):Box;close(box:Box):void;inspect(box:Box):NativeInfo;call(owner:Box,op:string,handles:Box[],bytes:readonly Uint8Array[],numbers:readonly number[],complete:(code:number,result:NativeResult|undefined)=>void):()=>void;}
const INSPECT=Symbol.for('nodejs.util.inspect.custom');
let seedHandle:(owner:NativeLibrary,box:Box)=>MasterSeed;let secretHandle:(owner:NativeLibrary,box:Box)=>SecretKey;let publicHandle:(owner:NativeLibrary,box:Box)=>PublicKey;let walletHandle:(owner:NativeLibrary,box:Box)=>WalletKey;
const owners=new WeakMap<object,NativeLibrary>();
export function nativeOwner(handle:MasterSeed|SecretKey|PublicKey|WalletKey):NativeLibrary{const owner=owners.get(handle);if(!owner)throw failure();return owner;}
const TOKEN=Symbol('native ownership');const INTERNAL=Symbol('native invocation');const BOX=Symbol('native handle');const DISPOSE=Symbol('native dispose');
function failure(code=4001):MercaturaError{code=Object.hasOwn(REGISTRY,code)?code:9009;const category=REGISTRY[code]!.category;const Constructor=category==='validation'?ValidationError:category==='compatibility'?CompatibilityError:category==='cryptography'?CryptographyError:category==='resource_internal'?ResourceError:MercaturaError;return new Constructor(code,undefined,{executionState:ExecutionState.NOT_SUBMITTED});}
function translate(e:unknown):MercaturaError{if(e instanceof MercaturaError)return e;const code=typeof e==='object'&&e!==null&&'nativeCode'in e?e.nativeCode:9009;return failure(typeof code==='number'?code:9009);}
function integer(n:number,max=0xffffffff):number{if(!Number.isSafeInteger(n)||n<0||n>max)throw failure();return n;}
function flag(options:NativeLockOptions):number{if(options.requireLock!==undefined&&typeof options.requireLock!=='boolean')throw failure();return options.requireLock===true?1:0;}
function consent(o:NativeExportOptions):1{if(o?.consent!==true)throw failure();return 1;}
function blob(b:Uint8Array):Uint8Array{if(!(b instanceof Uint8Array)||!(b.buffer instanceof ArrayBuffer)||b.byteLength>16*1024*1024)throw failure();return b;}
async function trustedFile(file:string,expected:string|undefined):Promise<string>{if(typeof file!=='string'||!path.isAbsolute(file)||file.includes('\0'))throw failure();const actual=await realpath(file);if(expected!==undefined){if(!/^[0-9a-f]{64}$/.test(expected)||createHash('sha256').update(await readFile(actual)).digest('hex')!==expected)throw failure(5007);}return actual;}
abstract class Handle{
 readonly #owner:NativeLibrary;#box:Box|undefined;
 protected constructor(token:symbol,owner:NativeLibrary,box:Box){if(token!==TOKEN)throw failure();this.#owner=owner;this.#box=box;owners.set(this,owner);Object.freeze(this);}
 [BOX](owner:NativeLibrary):Box{if(owner!==this.#owner||this.#box===undefined)throw failure();return this.#box;}
 protected operation(op:string,bytes:readonly Uint8Array[]=[],numbers:readonly number[]=[],options:NativeOperationOptions={},other:readonly Handle[]=[]):Promise<NativeResult>{return this.#owner[INTERNAL](op,[this,...other],bytes,numbers,options);}
 protected get owner():NativeLibrary{return this.#owner;}
 close():void{if(this.#box!==undefined){this.#owner[DISPOSE](this.#box);this.#box=undefined;}}
 toJSON():never{throw failure();}
 toString():string{return `${this.constructor.name}(opaque)`;}
 [INSPECT]():string{return this.toString();}
}
/** No library search, downloads or loading occurs until load() is explicitly called.
 * Paths must refer to trusted code. Optional digests verify bytes before loading;
 * the administrator must also control the directory (hash/load is not a sandbox). */
export class NativeLibrary{
 readonly #addon:Addon;#box:Box|undefined;
 private constructor(addon:Addon,box:Box){this.#addon=addon;this.#box=box;Object.freeze(this);}
 static async load(options:NativeLoadOptions):Promise<NativeLibrary>{
  try{const addonPath=await trustedFile(options.addonPath,options.addonSHA256),libraryPath=await trustedFile(options.libraryPath,options.librarySHA256);const addon=createRequire(path.join(addonPath,'..','loader.cjs'))(addonPath) as Addon;
   if(!addon||!['open','close','inspect','call'].every(n=>typeof (addon as unknown as Record<string,unknown>)[n]==='function'))throw failure(5007);
   return new NativeLibrary(addon,addon.open(libraryPath));
  }catch(e){if(e instanceof MercaturaError)throw e;const native=typeof e==='object'&&e!==null&&'nativeCode'in e;if(native)throw translate(e);throw failure(7001);}
 }
 get info():NativeInfo{if(!this.#box)throw failure();try{return Object.freeze({...this.#addon.inspect(this.#box)});}catch(e){throw translate(e);}}
 close():void{if(this.#box){this.#addon.close(this.#box);this.#box=undefined;}}
 [DISPOSE](box:Box):void{this.#addon.close(box);}
 async [INTERNAL](op:string,handles:readonly Handle[]=[],bytes:readonly Uint8Array[]=[],numbers:readonly number[]=[],options:NativeOperationOptions={}):Promise<NativeResult>{
  if(!this.#box)throw failure();const signal=options.signal;if(signal!==undefined&&!(signal instanceof AbortSignal))throw failure();if(signal?.aborted)throw failure(1007);
  return await new Promise<NativeResult>((resolve,reject)=>{
   let aborted=false;let cancel:()=>void=()=>{};
   const abort=()=>{aborted=true;cancel();reject(failure(1007));};
   try{cancel=this.#addon.call(this.#box!,op,handles.map(h=>h[BOX](this)),bytes.map(blob),numbers.map(n=>integer(n)),(code,result)=>{
    signal?.removeEventListener('abort',abort);
    if(code!==0){if(!aborted)reject(failure(code));return;}
    if(result===undefined){if(!aborted)reject(failure(9009));return;}
    if(aborted){for(const b of result.bytes)b.fill(0);for(const h of result.handles)this.#addon.close(h);}else resolve(result);
   });}catch(e){reject(translate(e));return;}
   signal?.addEventListener('abort',abort,{once:true});if(signal?.aborted)abort();
  });
 }
 async randomBytes(length:number,options:NativeOperationOptions={}):Promise<Uint8Array>{return (await this[INTERNAL]('random',[],[],[integer(length,1048576)],options)).bytes[0]!;}
 async generateSeed(options:NativeLockOptions={}):Promise<MasterSeed>{return seedHandle(this,(await this[INTERNAL]('seedGenerate',[],[],[flag(options)],options)).handles[0]!);}
 async importSeed(seed:Uint8Array,options:NativeLockOptions={}):Promise<MasterSeed>{return seedHandle(this,(await this[INTERNAL]('seedImport',[],[seed],[flag(options)],options)).handles[0]!);}
 async importPublicKey(bytes:Uint8Array,options:NativeOperationOptions={}):Promise<PublicKey>{return publicHandle(this,(await this[INTERNAL]('publicImport',[],[bytes],[],options)).handles[0]!);}
 async generateWalletKey(options:NativeLockOptions={}):Promise<WalletKey>{return walletHandle(this,(await this[INTERNAL]('walletGenerate',[],[],[flag(options)],options)).handles[0]!);}
 async unwrapWalletKey(password:Uint8Array,context:Uint8Array,envelope:Uint8Array,options:NativeLockOptions={}):Promise<WalletKey>{return walletHandle(this,(await this[INTERNAL]('walletUnwrap',[],[password,context,envelope],[flag(options)],options)).handles[0]!);}
 async walletProfile(options:NativeOperationOptions={}):Promise<NativeWalletProfile>{const r=await this[INTERNAL]('walletProfile',[],[],[1],options);return Object.freeze({profile:1,memoryKiB:r.numbers[0]!,passes:r.numbers[1]!,lanes:r.numbers[2]!,saltBytes:32});}
 async importPortable(format:1|2,genesis:Uint8Array,record:Uint8Array,options:NativeLockOptions={}):Promise<PortableImport>{if(format!==1&&format!==2)throw failure();const r=await this[INTERNAL]('portableImport',[],[genesis,record],[format,flag(options)],options);const d=new DataView(r.bytes[0]!.buffer,r.bytes[0]!.byteOffset,12);return Object.freeze({seed:seedHandle(this,r.handles[0]!),metadata:Object.freeze([d.getUint32(0,true),d.getUint32(4,true),d.getUint32(8,true)] as const)});}
 async keypair(seed?:Uint8Array,options:NativeLockOptions={}):Promise<NativeKeyPair>{return this.pair(seed===undefined?'keypair':'seededKeypair',[],seed===undefined?[]:[seed],[flag(options)],options);}
 private async pair(op:string,handles:readonly Handle[],bytes:readonly Uint8Array[],numbers:readonly number[],options:NativeOperationOptions):Promise<NativeKeyPair>{const r=await this[INTERNAL](op,handles,bytes,numbers,options);return Object.freeze({secretKey:secretHandle(this,r.handles[0]!),publicKey:publicHandle(this,r.handles[1]!)});}
 async sha256(data:Uint8Array,options:NativeOperationOptions={}):Promise<Uint8Array>{return this.hash('sha256',[data],[],options);}
 async sha3_384(data:Uint8Array,options:NativeOperationOptions={}):Promise<Uint8Array>{return this.hash('sha3_384',[data],[],options);}
 async doubleSha256(data:Uint8Array,options:NativeOperationOptions={}):Promise<Uint8Array>{return this.hash('doubleSha256',[data],[],options);}
 async taggedSha256(tag:Uint8Array,data:Uint8Array,options:NativeOperationOptions={}):Promise<Uint8Array>{return this.hash('taggedSha256',[tag,data],[],options);}
 async hmacSha3_384(key:Uint8Array,data:Uint8Array,options:NativeOperationOptions={}):Promise<Uint8Array>{return this.hash('hmacSha3_384',[key,data],[],options);}
 async pqh384(tag:Uint8Array,data:Uint8Array,options:NativeOperationOptions={}):Promise<Uint8Array>{return this.hash('pqh384',[tag,data],[],options);}
 async hkdfSha3_384(ikm:Uint8Array,salt:Uint8Array,info:Uint8Array,length:number,options:NativeOperationOptions={}):Promise<Uint8Array>{return this.hash('hkdfSha3_384',[ikm,salt,info],[integer(length,12240)],options);}
 async domain(identifier:number,options:NativeOperationOptions={}):Promise<Uint8Array>{return this.hash('domain',[],[integer(identifier)],options);}
 async validateProtocolContext(identifier:number,context:Uint8Array,options:NativeOperationOptions={}):Promise<void>{await this[INTERNAL]('validateContext',[],[context],[integer(identifier)],options);}
 private async hash(op:string,bytes:readonly Uint8Array[],numbers:readonly number[],options:NativeOperationOptions):Promise<Uint8Array>{return(await this[INTERNAL](op,[],bytes,numbers,options)).bytes[0]!;}
}
export class MasterSeed extends Handle{
 private constructor(token:symbol,owner:NativeLibrary,box:Box){super(token,owner,box);}
 static{seedHandle=(owner,box)=>new MasterSeed(TOKEN,owner,box);}
 async memoryLocked(options:NativeOperationOptions={}):Promise<boolean>{return Boolean((await this.operation('memoryStatus',[],[],options)).numbers[0]!&1);}
 async exportSecret(options:NativeExportOptions):Promise<Uint8Array>{return(await this.operation('seedExport',[],[consent(options)],options)).bytes[0]!;}
 async keypair(options:NativeLockOptions={}):Promise<NativeKeyPair>{return this.derive('seedKeypair',[],[flag(options)],options);}
 async deriveStandard(genesis:Uint8Array,account:number,branch:0|1,index:number,options:NativeLockOptions={}):Promise<NativeKeyPair>{return this.derive('deriveStandard',[genesis],[integer(account),integer(branch,1),integer(index),flag(options)],options);}
 async deriveMercaWeave(genesis:Uint8Array,account:number,purpose:0|1|2,group:number,options:NativeLockOptions={}):Promise<NativeKeyPair>{return this.derive('deriveMercaWeave',[genesis],[integer(account),integer(purpose,2),integer(group),flag(options)],options);}
 private async derive(op:string,bytes:readonly Uint8Array[],numbers:readonly number[],options:NativeOperationOptions):Promise<NativeKeyPair>{const r=await this.operation(op,bytes,numbers,options);return Object.freeze({secretKey:secretHandle(this.owner,r.handles[0]!),publicKey:publicHandle(this.owner,r.handles[1]!)});}
 async addressNonce(genesis:Uint8Array,account:number,purpose:0|1|2,group:number,index:number,options:NativeOperationOptions={}):Promise<Uint8Array>{return(await this.operation('addressNonce',[genesis],[integer(account),integer(purpose,2),integer(group),integer(index)],options)).bytes[0]!;}
 async groupRecordsMAC(genesis:Uint8Array,metadata:Uint8Array,options:NativeOperationOptions={}):Promise<Uint8Array>{return(await this.operation('groupRecordsMac',[genesis,metadata],[],options)).bytes[0]!;}
 async exportPortable(genesis:Uint8Array,format:1|2,metadata:readonly number[],options:NativeExportOptions):Promise<Uint8Array>{if((format!==1&&format!==2)||metadata.length!==(format===1?3:0))throw failure();const data=new Uint8Array(metadata.length*4),v=new DataView(data.buffer);metadata.forEach((n,i)=>v.setUint32(i*4,integer(n),true));return(await this.operation('portableExport',[genesis,data],[format,consent(options)],options)).bytes[0]!;}
}
export class SecretKey extends Handle{
 private constructor(token:symbol,owner:NativeLibrary,box:Box){super(token,owner,box);}
 static{secretHandle=(owner,box)=>new SecretKey(TOKEN,owner,box);}
 async memoryLocked(options:NativeOperationOptions={}):Promise<boolean>{return Boolean((await this.operation('memoryStatus',[],[],options)).numbers[0]!&1);}
 async exportSecret(options:NativeExportOptions):Promise<Uint8Array>{return(await this.operation('secretExport',[],[consent(options)],options)).bytes[0]!;}
 async publicKey(options:NativeOperationOptions={}):Promise<PublicKey>{return publicHandle(this.owner,(await this.operation('publicKey',[],[],options)).handles[0]!);}
 async sign(message:Uint8Array,context:Uint8Array=new Uint8Array(),options:NativeOperationOptions={}):Promise<Uint8Array>{return(await this.operation('sign',[message,context],[],options)).bytes[0]!;}
}
export class PublicKey extends Handle{
 private constructor(token:symbol,owner:NativeLibrary,box:Box){super(token,owner,box);}
 static{publicHandle=(owner,box)=>new PublicKey(TOKEN,owner,box);}
 async export(options:NativeOperationOptions={}):Promise<Uint8Array>{return(await this.operation('publicExport',[],[],options)).bytes[0]!;}
 async verify(message:Uint8Array,signature:Uint8Array,context:Uint8Array=new Uint8Array(),options:NativeOperationOptions={}):Promise<boolean>{return Boolean((await this.operation('verify',[message,context,signature],[],options)).numbers[0]);}
 async standardCommitment(options:NativeOperationOptions={}):Promise<Uint8Array>{return(await this.operation('standardCommitment',[],[],options)).bytes[0]!;}
 async mercaWeaveCommitment(genesis:Uint8Array,nonce:Uint8Array,options:NativeOperationOptions={}):Promise<Uint8Array>{return(await this.operation('mercaWeaveCommitment',[genesis,nonce],[],options)).bytes[0]!;}
}
export class WalletKey extends Handle{
 private constructor(token:symbol,owner:NativeLibrary,box:Box){super(token,owner,box);}
 static{walletHandle=(owner,box)=>new WalletKey(TOKEN,owner,box);}
 async memoryLocked(options:NativeOperationOptions={}):Promise<boolean>{return Boolean((await this.operation('memoryStatus',[],[],options)).numbers[0]!&1);}
 async wrap(password:Uint8Array,context:Uint8Array,options:NativeOperationOptions={}):Promise<Uint8Array>{return(await this.operation('walletWrap',[password,context],[],options)).bytes[0]!;}
 async sealSeed(seed:MasterSeed,context:Uint8Array,options:NativeOperationOptions={}):Promise<Uint8Array>{return(await this.operation('sealSeed',[context],[],options,[seed])).bytes[0]!;}
 async openSeed(context:Uint8Array,envelope:Uint8Array,options:NativeLockOptions={}):Promise<MasterSeed>{return seedHandle(this.owner,(await this.operation('openSeed',[context,envelope],[flag(options)],options)).handles[0]!);}
 async sealChunk(plaintext:Uint8Array,context:Uint8Array,options:NativeOperationOptions={}):Promise<Uint8Array>{return(await this.operation('sealChunk',[context,plaintext],[],options)).bytes[0]!;}
 async openChunk(envelope:Uint8Array,context:Uint8Array,options:NativeOperationOptions={}):Promise<Uint8Array>{return(await this.operation('openChunk',[context,envelope],[],options)).bytes[0]!;}
}
