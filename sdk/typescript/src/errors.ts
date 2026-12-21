// SPDX-License-Identifier: MIT
/** Stable, secret-safe error identities; uncertainty is never erased by a local failure. */
import {ERROR_REGISTRY_DATA,ErrorCode} from './error-registry.js';
export {ErrorCode};
export enum ExecutionState{NOT_SUBMITTED='NOT_SUBMITTED',REJECTED='REJECTED',COMPLETED='COMPLETED',RPC_ERROR='RPC_ERROR',AMBIGUOUS='AMBIGUOUS'}
Object.freeze(ExecutionState);Object.freeze(ErrorCode);
export interface RegistryEntry{readonly name:string;readonly category:string;}
for(const value of Object.values(ERROR_REGISTRY_DATA))Object.freeze(value);
export const REGISTRY:Readonly<Record<number,RegistryEntry>>=Object.freeze(ERROR_REGISTRY_DATA);
export interface ErrorOptions{
 readonly executionState?:ExecutionState;
 readonly retryable?:boolean;
 readonly reconciliationRequired?:boolean;
 readonly operationReadOnly?:boolean;
 readonly financiallySensitive?:boolean;
 readonly coreRpcCode?:number;
 readonly httpStatus?:number;
}
export interface ErrorRecord{
 readonly schema_version:1;readonly sdk_code:number;readonly name:string;readonly category:string;readonly message:string;readonly retryable:boolean;readonly execution_state:ExecutionState;readonly reconciliation_required:boolean;readonly core_rpc_code?:number;readonly http_status?:number;
}
function boolean(value:boolean|undefined):boolean{if(value===undefined)return false;if(typeof value!=='boolean')throw new TypeError('Boolean error metadata required');return value;}
function display(name:string):string{const s=name.replaceAll('_',' ').toLowerCase();return s[0]!.toUpperCase()+s.slice(1);}
export class MercaturaError extends Error{
 readonly sdkCode:number;override readonly name:string;readonly category:string;readonly executionState:ExecutionState;readonly retryable:boolean;readonly reconciliationRequired:boolean;readonly coreRpcCode:number|undefined;readonly httpStatus:number|undefined;
 constructor(sdkCode:number,_untrustedMessage?:string,options:ErrorOptions={},categoryConstraint?:string){
  if(!Number.isSafeInteger(sdkCode)||!Object.hasOwn(REGISTRY,sdkCode))throw new RangeError('Unknown SDK error code');const entry=REGISTRY[sdkCode]!;
  if(categoryConstraint!==undefined&&entry.category!==categoryConstraint)throw new RangeError('Error category mismatch');
  const state=options.executionState===undefined?ExecutionState.AMBIGUOUS:options.executionState;if(!Object.values(ExecutionState).includes(state))throw new TypeError('Explicit execution state required');
  const retry=boolean(options.retryable),readOnly=boolean(options.operationReadOnly),sensitive=boolean(options.financiallySensitive)||entry.category==='financial_safety';let reconcile=boolean(options.reconciliationRequired);
  if(sensitive&&(state===ExecutionState.AMBIGUOUS||state===ExecutionState.RPC_ERROR))reconcile=true;
  if(retry&&(!readOnly||sensitive||reconcile||state===ExecutionState.COMPLETED||state===ExecutionState.REJECTED))throw new RangeError('Inconsistent retry metadata');
  if(options.coreRpcCode!==undefined&&(!Number.isInteger(options.coreRpcCode)||options.coreRpcCode < -2147483648||options.coreRpcCode>2147483647))throw new RangeError('Invalid Core RPC code');
  if(options.httpStatus!==undefined&&(!Number.isInteger(options.httpStatus)||options.httpStatus<100||options.httpStatus>599))throw new RangeError('Invalid HTTP status');
  super(display(entry.name));this.sdkCode=sdkCode;this.name=entry.name;this.category=entry.category;this.executionState=state;this.retryable=retry;this.reconciliationRequired=reconcile;this.coreRpcCode=options.coreRpcCode;this.httpStatus=options.httpStatus;Object.freeze(this);
 }
 toJSON():ErrorRecord{return{schema_version:1,sdk_code:this.sdkCode,name:this.name,category:this.category,message:display(this.name),retryable:this.retryable,execution_state:this.executionState,reconciliation_required:this.reconciliationRequired,...(this.coreRpcCode===undefined?{}:{core_rpc_code:this.coreRpcCode}),...(this.httpStatus===undefined?{}:{http_status:this.httpStatus})};}
 override toString():string{return display(this.name);}
}
export class TransportError extends MercaturaError{constructor(code:number,message?:string,options:ErrorOptions={}){super(code,message,options,'transport');}}
export class HTTPError extends MercaturaError{constructor(code:number,message?:string,options:ErrorOptions={}){super(code,message,options,'http_authentication');}}
export class AuthenticationError extends HTTPError{}
export class SecurityError extends HTTPError{}
export class ProtocolError extends MercaturaError{constructor(code:number,message?:string,options:ErrorOptions={}){super(code,message,options,'protocol');}}
export class ValidationError extends MercaturaError{constructor(code:number,message?:string,options:ErrorOptions={}){super(code,message,options,'validation');}}
export class CompatibilityError extends MercaturaError{constructor(code:number,message?:string,options:ErrorOptions={}){super(code,message,options,'compatibility');}}
export class WalletError extends MercaturaError{constructor(code:number,message?:string,options:ErrorOptions={}){super(code,message,options,'wallet_recovery');}}
export class RecoveryError extends WalletError{}
export class CryptographyError extends MercaturaError{constructor(code:number,message?:string,options:ErrorOptions={}){super(code,message,options,'cryptography');}}
export class FinancialSafetyError extends MercaturaError{constructor(code:number,message?:string,options:ErrorOptions={}){super(code,message,options,'financial_safety');}}
export class ResourceError extends MercaturaError{constructor(code:number,message?:string,options:ErrorOptions={}){super(code,message,options,'resource_internal');}}
export class InternalError extends ResourceError{}
export class CoreRPCError extends ProtocolError{constructor(coreRpcCode:number,message?:string,options:{financiallySensitive?:boolean}={}){super(ErrorCode.CORE_RPC_ERROR,message,{executionState:ExecutionState.RPC_ERROR,coreRpcCode,...(options.financiallySensitive===undefined?{}:{financiallySensitive:options.financiallySensitive})});}
 get privateBroadcastQueueFull(): boolean { return this.coreRpcCode === -37; }
}
