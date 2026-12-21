// SPDX-License-Identifier: MIT
import {supportedCoreVersion} from './network.js';
import {performance} from 'node:perf_hooks';
import {Endpoint,Credentials,CookieCredentials,type CredentialProvider} from './rpc-config.js';
import {JSONRPCCodec,RPCRequest,jsonObject,type RPCParameters,type RPCResponse,type JSONValue} from './rpc-codec.js';
import {HTTPTransport,OperationQueue,checkDeadline,type Transport,type TransportConnection,type TransportOptions} from './rpc-transport.js';
import {RPC_CATALOGUE_DATA,READ_ONLY_NAMES,ADMIN_MUTATION_NAMES} from './rpc-catalogue.js';
import {MercaturaError,TransportError,HTTPError,ProtocolError,CompatibilityError,FinancialSafetyError,WalletError,AuthenticationError,ExecutionState} from './errors.js';
export enum ConnectionState{DISCONNECTED='DISCONNECTED',CONNECTING='CONNECTING',VERIFYING='VERIFYING',READY='READY',DEGRADED='DEGRADED',CLOSED='CLOSED'}
Object.freeze(ConnectionState);
const readOnly=new Set<string>(READ_ONLY_NAMES),admin=new Set<string>(ADMIN_MUTATION_NAMES);
export interface CallOptions{readonly authorizeMutation?:boolean;readonly timeoutMs?:number;readonly signal?:AbortSignal;}
export interface ClientOptions{readonly transport?:Transport;readonly timeoutMs?:number;readonly maximumRetries?:number;readonly maxResponseBytes?:number;readonly transportOptions?:TransportOptions;}
export interface RPCInterface{
 readonly endpoint:Endpoint;readonly state:ConnectionState;readonly synchronized:boolean;readonly financiallyReady:false;
 call(method:string,params?:RPCParameters,options?:CallOptions):Promise<JSONValue>;
 batch(requests:readonly RPCRequest[],options?:Omit<CallOptions,'authorizeMutation'>):Promise<readonly RPCResponse[]>;
 close():void;
}
function notSubmitted(code:number):TransportError{return new TransportError(code,undefined,{executionState:ExecutionState.NOT_SUBMITTED});}
function timeout(value:number):void{if(typeof value!=='number'||!Number.isFinite(value)||value<=0||value>2147483647)throw new RangeError('Positive bounded millisecond deadline required');}
/** Race only nonfinancial preparation; abandoned work cannot subsequently submit an RPC. */
async function prepare<T>(value:Promise<T>|T,deadline:number,signal?:AbortSignal):Promise<T>{
 checkDeadline(deadline,signal);return await new Promise<T>((resolve,reject)=>{let done=false;const finish=(error?:unknown,result?:T)=>{if(done)return;done=true;clearTimeout(timer);signal?.removeEventListener('abort',abort);error===undefined?resolve(result!):reject(error);};const abort=()=>finish(notSubmitted(1007)),timer=setTimeout(()=>finish(notSubmitted(1004)),Math.max(1,deadline-performance.now()));signal?.addEventListener('abort',abort,{once:true});Promise.resolve(value).then(v=>finish(undefined,v),e=>finish(e));if(signal?.aborted)abort();});
}
async function pause(delay:number,deadline:number,signal?:AbortSignal):Promise<void>{checkDeadline(deadline,signal);await new Promise<void>((resolve,reject)=>{let done=false;const finish=(error?:MercaturaError)=>{if(done)return;done=true;clearTimeout(timer);signal?.removeEventListener('abort',abort);error?reject(error):resolve();};const abort=()=>finish(notSubmitted(1007)),timer=setTimeout(()=>finish(),delay);signal?.addEventListener('abort',abort,{once:true});if(signal?.aborted)abort();});checkDeadline(deadline,signal);}
const controlledMethods=new Set(['createrawtransaction','fundrawtransaction','createpsbt','converttopsbt','walletcreatefundedpsbt','walletprocesspsbt','finalizepsbt','signrawtransactionwithwallet','testmempoolaccept','sendrawtransaction','createwallet','loadwallet','unloadwallet','getnewaddress','getnewmercaweaveaddress','walletlock','walletpassphrase','backupwallet','restorewallet','rescanblockchain','abortrescan']);
// Internal package-only capability. It is deliberately absent from package exports.
export const CONTROLLED_RPC=Symbol('Mercatura.internal.journal-backed-RPC');
const bindings=new WeakMap<RPCInterface,{readonly root:RPCClient;readonly endpoint:Endpoint}>();
/** Internal package routing; never exposes parent handles through public wallet views. */
export function rpcBinding(view:RPCInterface):{readonly root:RPCClient;readonly endpoint:Endpoint}{const binding=bindings.get(view);if(!binding)throw new CompatibilityError(5009,undefined,{executionState:ExecutionState.NOT_SUBMITTED});return binding;}
export class RPCClient implements RPCInterface{
 readonly endpoint:Endpoint;readonly codec:JSONRPCCodec;readonly timeoutMs:number;readonly maximumRetries:number;#credentials:CredentialProvider;#transport:Transport;#queue=new OperationQueue(1,256,5000);#state=ConnectionState.DISCONNECTED;#closed=false;#chain:Record<string,JSONValue>|null=null;
 constructor(endpoint:Endpoint,credentials:CredentialProvider,options:ClientOptions={}){
  if(!(endpoint instanceof Endpoint)||endpoint.wallet!==undefined)throw new TypeError('Root endpoint required');if(!credentials||typeof credentials.getCredentials!=='function')throw new TypeError('Credential provider required');
  this.endpoint=endpoint;this.#credentials=credentials;this.timeoutMs=options.timeoutMs??60000;timeout(this.timeoutMs);this.maximumRetries=options.maximumRetries??2;if(!Number.isInteger(this.maximumRetries)||this.maximumRetries<0||this.maximumRetries>2)throw new RangeError('Retries must be 0..2');const responseLimit=options.maxResponseBytes??67108864;
  this.codec=new JSONRPCCodec({responseLimit,allowLargeResponse:responseLimit>67108864});this.#transport=options.transport??new HTTPTransport(endpoint,{...options.transportOptions,responseLimit,allowLargeResponse:responseLimit>67108864});
  try{this.#transport.setConnectionVerifier((c,d,s)=>this.#verify(c,d,s));}catch{throw new CompatibilityError(5009,undefined,{executionState:ExecutionState.NOT_SUBMITTED});}
  bindings.set(this,Object.freeze({root:this,endpoint}));Object.freeze(this);
 }
 get state():ConnectionState{return this.#closed?ConnectionState.CLOSED:this.#state;}
 get synchronized():boolean{return this.state===ConnectionState.READY&&this.#chain!==null&&this.#chain['initialblockdownload']===false&&typeof this.#chain['blocks']==='bigint'&&this.#chain['blocks']>=0n&&this.#chain['blocks']===this.#chain['headers'];}
 get financiallyReady():false{return false;}
 async #credentialsAt(deadline:number,signal?:AbortSignal,refresh=false):Promise<Credentials>{try{const value=await prepare(this.#credentials.getCredentials({refresh}),deadline,signal);if(!(value instanceof Credentials))throw new AuthenticationError(2010,undefined,{executionState:ExecutionState.NOT_SUBMITTED});return value;}catch(e){if(e instanceof MercaturaError)throw e;throw new AuthenticationError(2010,undefined,{executionState:ExecutionState.NOT_SUBMITTED});}}
 async #verify(connection:TransportConnection,deadline:number,signal?:AbortSignal):Promise<void>{
  this.#state=ConnectionState.VERIFYING;try{
   const query=async(method:string,params:RPCParameters):Promise<JSONValue>=>{checkDeadline(deadline,signal);const req=new RPCRequest(method,params),response=await connection.request(this.codec.encode(req),await this.#credentialsAt(deadline,signal),{path:'/',deadline,...(signal?{signal}:{})});if(response.status!==200)throw new HTTPError(2001,undefined,{httpStatus:response.status});const decoded=this.codec.decode(response.body,req.requestId);if(decoded.error)throw decoded.error;return decoded.result!;};
   const chain=await query('getblockchaininfo',[]),genesis=await query('getblockhash',[0n]),node=await query('getnetworkinfo',[]);if(!jsonObject(chain)||!jsonObject(node))throw new ProtocolError(3003);
   let challenge:Uint8Array|null=null;if(this.endpoint.network.expectedSignetChallenge!==null){const value=chain['signet_challenge'];if(typeof value!=='string'||value.length>20000||value.length%2||!/^[0-9a-fA-F]+$/.test(value))throw new CompatibilityError(5010);challenge=Buffer.from(value,'hex');}
   try{this.endpoint.network.verifyIdentity(chain['chain'] as string,genesis as string,challenge);}catch{throw new CompatibilityError(5001);}
   if(!supportedCoreVersion(node['version']))throw new CompatibilityError(5003);if(typeof chain['blocks']!=='bigint'||typeof chain['headers']!=='bigint'||chain['blocks']<0n||chain['headers']<0n||typeof chain['initialblockdownload']!=='boolean')throw new ProtocolError(3003);
   this.#chain=chain;this.#state=ConnectionState.READY;
  }catch(error){this.#state=ConnectionState.DEGRADED;throw error;}
 }
 #check():void{if(this.#closed)throw notSubmitted(1006);}
 forWallet(name:string):RPCInterface{
  this.#check();const endpoint=this.endpoint.forWallet(name),parent=this;let closed=false;const check=()=>{if(closed)throw notSubmitted(1006);parent.#check();};
  const view=Object.freeze({endpoint,get state(){return closed?ConnectionState.CLOSED:parent.state;},get synchronized(){return!closed&&parent.synchronized;},get financiallyReady(){return false as const;},async call(method:string,params:RPCParameters=[],options:CallOptions={}){check();return await parent.#invoke(endpoint,method,params,options,false);},async batch(requests:readonly RPCRequest[],options:Omit<CallOptions,'authorizeMutation'>={}){check();return await parent.#batch(endpoint,requests,options);},close(){closed=true;}});bindings.set(view,Object.freeze({root:this,endpoint}));return view;
 }
 async call(method:string,params:RPCParameters=[],options:CallOptions={}):Promise<JSONValue>{return await this.#invoke(this.endpoint,method,params,options,false);}
 /** Package-internal journal-backed transaction workflows only; never exported as raw authority. */
 async [CONTROLLED_RPC](endpoint:Endpoint,method:string,params:RPCParameters,options:Omit<CallOptions,'authorizeMutation'>={}):Promise<JSONValue>{if(!controlledMethods.has(method)||!(endpoint instanceof Endpoint)||!endpoint.network.equals(this.endpoint.network)||endpoint.host!==this.endpoint.host||endpoint.port!==this.endpoint.port||endpoint.scheme!==this.endpoint.scheme)throw new CompatibilityError(5009,undefined,{executionState:ExecutionState.NOT_SUBMITTED});return await this.#invoke(endpoint,method,params,options,true);}
 #routing(endpoint:Endpoint,method:string):void{const metadata=Object.hasOwn(RPC_CATALOGUE_DATA,method)?RPC_CATALOGUE_DATA[method as keyof typeof RPC_CATALOGUE_DATA]:undefined;if(metadata?.walletScope==='wallet_required'&&endpoint.wallet===undefined)throw new WalletError(6001,undefined,{executionState:ExecutionState.NOT_SUBMITTED});}
 async #invoke(endpoint:Endpoint,method:string,params:RPCParameters,options:CallOptions,controlled:boolean):Promise<JSONValue>{
  this.#check();const request=new RPCRequest(method,params);this.#routing(endpoint,method);const readonly=readOnly.has(method);
  if(!readonly&&!controlled){if(!admin.has(method))throw new CompatibilityError(5009,undefined,{executionState:ExecutionState.NOT_SUBMITTED});if(options.authorizeMutation!==true)throw new FinancialSafetyError(8011,undefined,{executionState:ExecutionState.NOT_SUBMITTED});}
  const budget=options.timeoutMs??this.timeoutMs;timeout(budget);const deadline=performance.now()+budget,payload=this.codec.encode(request);const release=await this.#queue.acquire(deadline,options.signal);let cookieRefreshed=false;
  try{for(let attempt=0;attempt<=this.maximumRetries;attempt++){
   this.#check();checkDeadline(deadline,options.signal);if(this.#state===ConnectionState.DISCONNECTED)this.#state=ConnectionState.CONNECTING;
   try{const response=await this.#transport.request(payload,await this.#credentialsAt(deadline,options.signal),{path:endpoint.path,deadline,...(options.signal?{signal:options.signal}:{})});if(response.status!==200)throw new HTTPError(2001,undefined,{httpStatus:response.status});const decoded=this.codec.decode(response.body,request.requestId);if(decoded.error)throw decoded.error;if(method==='getblockchaininfo'&&jsonObject(decoded.result))this.#chain=decoded.result;return decoded.result!;}
   catch(error){if(!(error instanceof MercaturaError))throw new TransportError(1005,undefined,{executionState:ExecutionState.AMBIGUOUS,financiallySensitive:controlled});const e=controlled?new MercaturaError(error.sdkCode,undefined,{executionState:error.executionState,financiallySensitive:true,reconciliationRequired:error.reconciliationRequired,...(error.coreRpcCode===undefined?{}:{coreRpcCode:error.coreRpcCode}),...(error.httpStatus===undefined?{}:{httpStatus:error.httpStatus})}):error;
    if(error instanceof TransportError)this.#state=ConnectionState.DEGRADED;
    if(readonly&&this.#credentials instanceof CookieCredentials&&error instanceof HTTPError&&error.sdkCode===2002&&error.executionState===ExecutionState.REJECTED&&!cookieRefreshed&&attempt<this.maximumRetries){await this.#credentialsAt(deadline,options.signal,true);cookieRefreshed=true;continue;}
    const transient=error instanceof TransportError&&[1001,1002,1003,1004,1005,1008].includes(error.sdkCode);if(controlled||!readonly||!transient||attempt>=this.maximumRetries)throw e;
    const delay=Math.min(5000,500*2**attempt*(0.8+Math.random()*0.4));if(performance.now()+delay>=deadline)throw e;await pause(delay,deadline,options.signal);
   }
  }throw new ProtocolError(3003);
  }finally{release();}
 }
 async batch(requests:readonly RPCRequest[],options:Omit<CallOptions,'authorizeMutation'>={}):Promise<readonly RPCResponse[]>{return await this.#batch(this.endpoint,requests,options);}
 async #batch(endpoint:Endpoint,requests:readonly RPCRequest[],options:Omit<CallOptions,'authorizeMutation'>):Promise<readonly RPCResponse[]>{
  this.#check();if(!Array.isArray(requests)||requests.some(r=>!(r instanceof RPCRequest)||!readOnly.has(r.method)))throw new CompatibilityError(5009,undefined,{executionState:ExecutionState.NOT_SUBMITTED});for(const r of requests)this.#routing(endpoint,r.method);const payload=this.codec.encodeBatch(requests),budget=options.timeoutMs??this.timeoutMs;timeout(budget);const deadline=performance.now()+budget,release=await this.#queue.acquire(deadline,options.signal);
  try{this.#check();const response=await this.#transport.request(payload,await this.#credentialsAt(deadline,options.signal),{path:endpoint.path,deadline,...(options.signal?{signal:options.signal}:{})});if(response.status!==200)throw new HTTPError(2001,undefined,{httpStatus:response.status});return this.codec.decodeBatch(response.body,requests.map(x=>x.requestId));}catch(error){if(error instanceof TransportError)this.#state=ConnectionState.DEGRADED;throw error;}finally{release();}
 }
 close():void{if(this.#closed)return;this.#closed=true;this.#queue.close();this.#transport.close();this.#state=ConnectionState.CLOSED;}
}
