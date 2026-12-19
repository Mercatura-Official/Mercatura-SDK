// SPDX-License-Identifier: MIT
/** Explicit sockets: the HTTP layer has no authority to open or reconnect one. */
import {Agent,request as httpRequest,type IncomingMessage} from 'node:http';
import {connect as tcpConnect,type Socket} from 'node:net';
import {connect as tlsConnect} from 'node:tls';
import {performance} from 'node:perf_hooks';
import {Endpoint,Credentials} from './rpc-config.js';
import {MercaturaError,TransportError,HTTPError,ResourceError,ExecutionState} from './errors.js';
export interface TransportResponse{readonly status:number;readonly body:Uint8Array;}
export interface RequestOptions{readonly path?:string;readonly deadline?:number;readonly signal?:AbortSignal;}
export interface TransportConnection{request(payload:Uint8Array,credentials:Credentials,options?:RequestOptions):Promise<TransportResponse>;}
export type ConnectionVerifier=(connection:TransportConnection,deadline:number,signal:AbortSignal|undefined)=>Promise<void>;
export interface Transport{setConnectionVerifier(verifier:ConnectionVerifier):void;request(payload:Uint8Array,credentials:Credentials,options?:RequestOptions):Promise<TransportResponse>;close():void;}
function state(submitted:boolean):ExecutionState{return submitted?ExecutionState.AMBIGUOUS:ExecutionState.NOT_SUBMITTED;}
function transport(code:number,submitted=false):TransportError{return new TransportError(code,undefined,{executionState:state(submitted)});}
function duration(value:number):void{if(typeof value!=='number'||!Number.isFinite(value)||value<=0||value>2147483647)throw new RangeError('Positive bounded millisecond timeout required');}
export function checkDeadline(deadline:number,signal?:AbortSignal):void{if(!Number.isFinite(deadline))throw new RangeError('Finite monotonic deadline required');if(signal?.aborted)throw transport(1007);if(performance.now()>=deadline)throw transport(1004);}
/** Per-operation bounded waiters; cancellation removes its waiter immediately. */
export class OperationQueue{
 #active=0;#closed=false;#waiting:Array<()=>void>=[];
 constructor(readonly limit:number,readonly maxQueued:number,readonly poolTimeoutMs:number){if(!Number.isInteger(limit)||limit<1||limit>4||!Number.isInteger(maxQueued)||maxQueued<1||maxQueued>256)throw new RangeError('Invalid queue bounds');duration(poolTimeoutMs);}
 async acquire(deadline:number,signal?:AbortSignal):Promise<()=>void>{
  if(this.#closed)throw transport(1006);checkDeadline(deadline,signal);
  let reserved=false;
  if(this.#active>=this.limit){if(this.#waiting.length>=this.maxQueued)throw new ResourceError(9006,undefined,{executionState:ExecutionState.NOT_SUBMITTED});await new Promise<void>((resolve,reject)=>{
   let done=false;const finish=(error?:MercaturaError)=>{if(done)return;done=true;clearTimeout(timer);signal?.removeEventListener('abort',abort);const i=this.#waiting.indexOf(wake);if(i>=0)this.#waiting.splice(i,1);error?reject(error):resolve();};
   const wake=()=>{if(!this.#closed){this.#active++;reserved=true;}finish(this.#closed?transport(1006):undefined);},abort=()=>finish(transport(1007));const remaining=deadline-performance.now(),timer=setTimeout(()=>finish(transport(remaining<=this.poolTimeoutMs?1004:1008)),Math.min(remaining,this.poolTimeoutMs));this.#waiting.push(wake);signal?.addEventListener('abort',abort,{once:true});if(signal?.aborted)abort();
  });}
  try{if(this.#closed)throw transport(1006);checkDeadline(deadline,signal);}catch(error){if(reserved){this.#active--;this.#waiting[0]?.();}throw error;}if(!reserved)this.#active++;let released=false;return()=>{if(released)return;released=true;this.#active--;this.#waiting[0]?.();};
 }
 close():void{this.#closed=true;for(const wake of[...this.#waiting])wake();}
}
export interface TransportOptions{readonly connectionTimeoutMs?:number;readonly responseTimeoutMs?:number;readonly totalTimeoutMs?:number;readonly poolTimeoutMs?:number;readonly idleTimeoutMs?:number;readonly maxConnections?:number;readonly maxQueued?:number;readonly requestLimit?:number;readonly responseLimit?:number;readonly allowLargeResponse?:boolean;}
interface Connection{readonly socket:Socket;readonly agent:Agent;lastUsed:number;}
export class HTTPTransport implements Transport{
 readonly endpoint:Endpoint;readonly requestLimit:number;readonly responseLimit:number;#connectionTimeout:number;#responseTimeout:number;#totalTimeout:number;#idleTimeout:number;#queue:OperationQueue;#idle:Connection[]=[];#connections=new Set<Connection>();#connecting=new Set<Socket>();#verifier:ConnectionVerifier|undefined;#started=false;#closed=false;
 constructor(endpoint:Endpoint,options:TransportOptions={}){
  if(!(endpoint instanceof Endpoint))throw new TypeError('Endpoint required');this.endpoint=endpoint;
  this.#connectionTimeout=options.connectionTimeoutMs??5000;this.#responseTimeout=options.responseTimeoutMs??30000;this.#totalTimeout=options.totalTimeoutMs??60000;this.#idleTimeout=options.idleTimeoutMs??60000;for(const v of[this.#connectionTimeout,this.#responseTimeout,this.#totalTimeout,this.#idleTimeout])duration(v);
  this.#queue=new OperationQueue(options.maxConnections??4,options.maxQueued??256,options.poolTimeoutMs??5000);this.requestLimit=options.requestLimit??16777216;this.responseLimit=options.responseLimit??67108864;
  if(options.allowLargeResponse!==undefined&&typeof options.allowLargeResponse!=='boolean')throw new TypeError('Explicit large response policy required');if(!Number.isInteger(this.requestLimit)||this.requestLimit<1||this.requestLimit>16777216||!Number.isInteger(this.responseLimit)||this.responseLimit<1||this.responseLimit>(options.allowLargeResponse?1073741824:67108864))throw new RangeError('Invalid transport size bounds');
  Object.freeze(this);
 }
 setConnectionVerifier(verifier:ConnectionVerifier):void{if(this.#started||this.#verifier!==undefined||typeof verifier!=='function')throw new TypeError('Verifier must be installed once before use');this.#verifier=verifier;}
 #discard(c:Connection):void{c.agent.destroy();c.socket.destroy();this.#connections.delete(c);}
 #check(deadline:number,signal?:AbortSignal):void{if(this.#closed)throw transport(1006);checkDeadline(deadline,signal);}
 async #connect(deadline:number,signal?:AbortSignal):Promise<Connection>{
  this.#check(deadline,signal);const ca=this.endpoint.scheme==='https'?await this.endpoint.trustedCA():undefined;this.#check(deadline,signal);
  const socket=await new Promise<Socket>((resolve,reject)=>{
   const options={host:this.endpoint.host,port:this.endpoint.port};let done=false;
   const s=this.endpoint.scheme==='https'?tlsConnect({...options,minVersion:'TLSv1.2',rejectUnauthorized:true,...(ca===undefined?{}:{ca:Buffer.from(ca)}),...(this.endpoint.host.includes(':')||/^\d+\.\d+\.\d+\.\d+$/.test(this.endpoint.host)?{}:{servername:this.endpoint.host})}):tcpConnect(options);this.#connecting.add(s);
   const finish=(error?:MercaturaError)=>{if(done)return;done=true;clearTimeout(timer);signal?.removeEventListener('abort',abort);this.#connecting.delete(s);if(error){s.destroy();reject(error);}else resolve(s);};
   const abort=()=>finish(transport(1007)),timer=setTimeout(()=>finish(transport(performance.now()>=deadline?1004:1002)),Math.min(this.#connectionTimeout,deadline-performance.now()));signal?.addEventListener('abort',abort,{once:true});
   s.once(this.endpoint.scheme==='https'?'secureConnect':'connect',()=>finish());s.on('error',error=>{const code=(error as NodeJS.ErrnoException).code??'';finish(this.endpoint.scheme==='https'&&(/CERT|TLS|SELF_SIGNED|VERIFY|ALTNAME/.test(code))?new HTTPError(2007,undefined,{executionState:ExecutionState.NOT_SUBMITTED}):transport(1001));});s.once('close',()=>{if(!done)finish(transport(this.#closed?1006:1001));});if(signal?.aborted)abort();
  });
  this.#check(deadline,signal);socket.setNoDelay(true);const agent=new Agent({keepAlive:true,maxSockets:1,maxFreeSockets:1});
  // A dead socket cannot be replaced by Agent's ordinary reconnect path.
  agent.createConnection=(_options,callback)=>{if(socket.destroyed||socket.connecting||!socket.writable){queueMicrotask(()=>callback?.(transport(1005),socket));return undefined;}return socket;};
  const c={socket,agent,lastUsed:performance.now()};this.#connections.add(c);return c;
 }
 #raw(c:Connection,payload:Uint8Array,credentials:Credentials,options:RequestOptions):Promise<TransportResponse>{
  const deadline=options.deadline??performance.now()+this.#totalTimeout,signal=options.signal;this.#check(deadline,signal);const path=options.path??this.endpoint.path;
  if(typeof path!=='string'||path.length>4096||!(path==='/'||path.startsWith('/wallet/'))||/[\r\n?#\x80-\uffff]/.test(path)||(this.endpoint.wallet!==undefined&&path!==this.endpoint.path))throw new TypeError('Explicit same-origin RPC path required');
  if(!(payload instanceof Uint8Array)||!(credentials instanceof Credentials))throw new TypeError('Exact payload and credentials required');if(payload.length>this.requestLimit)throw new ResourceError(9001,undefined,{executionState:ExecutionState.NOT_SUBMITTED});
  return new Promise((resolve,reject)=>{
   let submitted=false,done=false;let response:IncomingMessage|undefined;
   const req=httpRequest({host:this.endpoint.host,port:this.endpoint.port,path,method:'POST',agent:c.agent,maxHeaderSize:65536,headers:{'Content-Type':'application/json','Authorization':credentials.basicHeader(),'Accept-Encoding':'identity','Content-Length':String(payload.length)}});
   const finish=(error?:MercaturaError,result?:TransportResponse)=>{if(done)return;done=true;clearTimeout(timer);signal?.removeEventListener('abort',abort);if(error){response?.destroy();req.destroy();this.#discard(c);reject(error);}else resolve(result!);};
   const abort=()=>finish(transport(1007,submitted)),timer=setTimeout(()=>finish(transport(1004,submitted)),Math.max(1,deadline-performance.now()));signal?.addEventListener('abort',abort,{once:true});req.setTimeout(this.#responseTimeout,()=>finish(transport(1003,submitted)));
   req.on('socket',s=>{if(s!==c.socket||s.destroyed||s.connecting||!s.writable){finish(transport(1005,submitted));return;}try{this.#check(deadline,signal);submitted=true;req.end(payload);}catch(error){finish(error instanceof MercaturaError?error:transport(1005,submitted));}});
   req.on('error',error=>finish(error instanceof MercaturaError?error:transport(1005,submitted)));
   req.once('close',()=>{if(!done)finish(transport(this.#closed?1006:1005,submitted));});
   req.once('response',res=>{
    response=res;const status=res.statusCode??0;if(status>=300&&status<400){finish(new HTTPError(2009,undefined,{httpStatus:status,executionState:state(submitted)}));return;}if(status===401||status===403){finish(new HTTPError(status===401?2002:2003,undefined,{httpStatus:status,executionState:ExecutionState.REJECTED}));return;}
    const lengths:string[]=[];for(let i=0;i<res.rawHeaders.length;i+=2)if(res.rawHeaders[i]!.toLowerCase()==='content-length')lengths.push(res.rawHeaders[i+1]!);
    if((res.headers['content-encoding']??'identity').toLowerCase()!=='identity'||lengths.length>1||(lengths.length===1&&(!/^[0-9]{1,20}$/.test(lengths[0]!)||res.headers['transfer-encoding']!==undefined))){finish(new HTTPError(2001,undefined,{executionState:state(submitted),httpStatus:status}));return;}
    if(lengths.length&&BigInt(lengths[0]!)>BigInt(this.responseLimit)){finish(new ResourceError(9002,undefined,{executionState:state(submitted)}));return;}
    const chunks:Buffer[]=[];let size=0;res.on('data',(chunk:Buffer)=>{size+=chunk.length;if(size>this.responseLimit){finish(new ResourceError(9002,undefined,{executionState:state(submitted)}));return;}chunks.push(chunk);});
    res.once('aborted',()=>finish(transport(1005,submitted)));res.once('error',()=>finish(transport(1005,submitted)));res.once('end',()=>{if(!res.complete||(lengths.length&&BigInt(size)!==BigInt(lengths[0]!))){finish(new HTTPError(2001,undefined,{executionState:state(submitted),httpStatus:status}));return;}finish(undefined,{status,body:Buffer.concat(chunks,size)});});
   });if(signal?.aborted)abort();
  });
 }
 async request(payload:Uint8Array,credentials:Credentials,options:RequestOptions={}):Promise<TransportResponse>{
  if(!(payload instanceof Uint8Array)||!(credentials instanceof Credentials))throw new TypeError('Exact payload and credentials required');if(payload.length>this.requestLimit)throw new ResourceError(9001,undefined,{executionState:ExecutionState.NOT_SUBMITTED});
  this.#started=true;const deadline=options.deadline??performance.now()+this.#totalTimeout;this.#check(deadline,options.signal);const release=await this.#queue.acquire(deadline,options.signal);let c:Connection|undefined,reusable=false;
  try{this.#check(deadline,options.signal);while(this.#idle.length){const candidate=this.#idle.pop()!;if(!candidate.socket.destroyed&&performance.now()-candidate.lastUsed<this.#idleTimeout){c=candidate;break;}this.#discard(candidate);}
   if(c===undefined){c=await this.#connect(deadline,options.signal);const pinned=c;if(this.#verifier)await this.#verifier(Object.freeze({request:(p:Uint8Array,credentials:Credentials,o:RequestOptions={})=>this.#raw(pinned,p,credentials,{...o,deadline,...(options.signal?{signal:options.signal}:{})})}),deadline,options.signal);}
   const result=await this.#raw(c,payload,credentials,{...options,deadline});reusable=!c.socket.destroyed;return result;
  }finally{if(c){if(reusable&&!this.#closed){c.lastUsed=performance.now();this.#idle.push(c);}else this.#discard(c);}release();}
 }
 close():void{if(this.#closed)return;this.#closed=true;this.#queue.close();for(const c of this.#connections)this.#discard(c);for(const s of this.#connecting)s.destroy();this.#connecting.clear();this.#idle=[];}
}
