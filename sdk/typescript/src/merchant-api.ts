// SPDX-License-Identifier: MIT
/** Typed application capabilities. Trusted in-process administrators retain direct SDK access. */
import {Amount} from './amounts.js';
import {MerchantProcessor,MerchantScope,ProcessorMode} from './merchant-processor.js';
import {merchantRow,merchantHash} from './merchant-storage.js';
import {InvoiceService,InvoiceLifecycle,type InvoiceCreateOptions} from './merchant-invoices.js';
import {WatchOnlyMerchantIssuer} from './merchant-addresses.js';
import {MerchantSettlementEngine} from './merchant-settlement.js';
import {MerchantEventStream} from './merchant-events.js';
import {RefundService} from './merchant-refunds.js';
import {MerchantPayouts,MerchantColdTreasury,merchantFinancialPolicy} from './merchant-treasury.js';
import {MerchantConsolidation,IndependentMerchantConsolidation} from './merchant-consolidation.js';
import {withdrawalApprovalIdentity} from './exchange-withdrawals.js';
import {WalletKind} from './wallet-identity.js';
import {groupManagerState} from './wallet-groups.js';
import {SQLiteEventStore} from './event-store.js';
import {exchangeAtomic} from './exchange-store.js';
import {exchangeJSON,exchangeObject} from './exchange-store-utils.js';
import {canonicalExchange,identifier} from './exchange-models.js';
import {MAX_MERCHANT_UTC} from './merchant-invoices.js';
import type {MerchantReceiptSource} from './merchant-payment-sources.js';
import type {CallOptions} from './rpc-client.js';
import type {RPCInput} from './rpc-codec.js';
import {ValidationError,FinancialSafetyError,CompatibilityError,ExecutionState} from './errors.js';

export enum MerchantPermission{READ='READ',ISSUE='ISSUE',MUTATE_INVOICE='MUTATE_INVOICE',MONITOR='MONITOR',EVENTS='EVENTS',NOTIFY='NOTIFY',AUTHORIZE_REFUND='AUTHORIZE_REFUND',AUTHORIZE_TREASURY='AUTHORIZE_TREASURY',AUTHORIZE_CONSOLIDATION='AUTHORIZE_CONSOLIDATION',PREPARE='PREPARE',FUND='FUND',SIGN='SIGN',SUBMIT='SUBMIT',RECONCILE='RECONCILE'}Object.freeze(MerchantPermission);
const financial=new Set([MerchantPermission.AUTHORIZE_REFUND,MerchantPermission.AUTHORIZE_TREASURY,MerchantPermission.AUTHORIZE_CONSOLIDATION,MerchantPermission.PREPARE,MerchantPermission.FUND,MerchantPermission.SIGN,MerchantPermission.SUBMIT,MerchantPermission.RECONCILE]);
function deny():never{throw new FinancialSafetyError(8001,undefined,{executionState:ExecutionState.NOT_SUBMITTED});}
function grantName(scope:MerchantScope,actor:string,grant:string):string{return'merchant-access-'+merchantHash([scope.deployment,identifier(actor),identifier(grant)]);}
const clientScopes=new WeakMap<MerchantClient,MerchantScope>();
function clientScope(client:MerchantClient):MerchantScope{const scope=clientScopes.get(client);if(!scope)throw new ValidationError(4005);return scope;}
interface ScopedService{readonly store:MerchantScope['store'];readonly instance:string;readonly merchant:string;}
function owned(client:MerchantClient,service:ScopedService):void{const scope=clientScope(client);if(service.store!==scope.store||service.instance!==scope.instance||service.merchant!==scope.merchant)throw new CompatibilityError(5001);}
export class MerchantAccessAdmin {
 constructor(readonly processor:MerchantProcessor){if(!(processor instanceof MerchantProcessor))throw new ValidationError(4005);Object.freeze(this);}
 grant(merchant:string,actor:string,grant:string,permissions:readonly MerchantPermission[],options:{readonly authorize:true}):MerchantClient{
  if(options.authorize!==true)deny();identifier(actor);identifier(grant);const scope=this.processor.scope(merchant);if(!Array.isArray(permissions)||permissions.length<1||permissions.length>Object.values(MerchantPermission).length||permissions.some(p=>!Object.values(MerchantPermission).includes(p))||new Set(permissions).size!==permissions.length)throw new ValidationError(4005);
  if(permissions.some(p=>financial.has(p))&&!scope.policy.financialRoleAvailable||scope.policy.mode===ProcessorMode.WATCH_ONLY_GATEWAY&&permissions.some(p=>p===MerchantPermission.ISSUE||p===MerchantPermission.MUTATE_INVOICE))deny();
  const value={schema_version:1n,deployment:scope.deployment,merchant,actor,grant,policy:scope.policy.toRecord(),permissions:[...permissions].sort(),state:'ACTIVE'},encoded=canonicalExchange(value),name=grantName(scope,actor,grant);
  exchangeAtomic(scope.store,db=>{merchantRow(scope.merchants,db,merchant,true);const old=db.one('SELECT value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',[scope.instance,merchant,name]);if(old){if(old['value']!==encoded)throw new FinancialSafetyError(8018);}else db.run('INSERT INTO m_checkpoints VALUES (?,?,?,0,?)',[scope.instance,merchant,name,encoded]);});return new MerchantClient(scope,actor,grant);
 }
 revoke(merchant:string,actor:string,grant:string,options:{readonly authorize:true}):void{if(options.authorize!==true)deny();const scope=this.processor.scope(merchant),name=grantName(scope,actor,grant);exchangeAtomic(scope.store,db=>{const old=db.one('SELECT revision,value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',[scope.instance,merchant,name]);if(!old)deny();const revision=old['revision'];if(typeof revision!=='bigint'||revision<0n||revision>=MAX_MERCHANT_UTC)throw new FinancialSafetyError(8011);const value={...exchangeObject(exchangeJSON(old['value']as string)),state:'REVOKED'};db.run('UPDATE m_checkpoints SET revision=?,value=? WHERE instance=? AND merchant=? AND name=?',[revision+1n,canonicalExchange(value),scope.instance,merchant,name]);});}
}
export class MerchantClient {
 constructor(scope:MerchantScope,readonly actor:string,readonly grant:string){if(!(scope instanceof MerchantScope))throw new ValidationError(4005);identifier(actor);identifier(grant);clientScopes.set(this,scope);Object.freeze(this);}
 require(permission:MerchantPermission,options:{readonly active?:boolean}={}):void{if(!Object.values(MerchantPermission).includes(permission))throw new ValidationError(4005);const scope=clientScope(this),row=exchangeAtomic(scope.store,db=>{merchantRow(scope.merchants,db,scope.merchant,options.active??false);return db.one('SELECT value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',[scope.instance,scope.merchant,grantName(scope,this.actor,this.grant)]);},false);if(!row)deny();const value=exchangeObject(exchangeJSON(row['value']as string));if(value['schema_version']!==1n||value['deployment']!==scope.deployment||value['merchant']!==scope.merchant||value['actor']!==this.actor||value['grant']!==this.grant||canonicalExchange(value['policy']!)!==canonicalExchange(scope.policy.toRecord())||value['state']!=='ACTIVE'||!Array.isArray(value['permissions'])||!value['permissions'].includes(permission)||financial.has(permission)&&!scope.policy.financialRoleAvailable)deny();}
 invoice(invoice:string){this.require(MerchantPermission.READ);return clientScope(this).invoices().get(invoice);}
 invoices(options:Parameters<ReturnType<MerchantScope['invoices']>['page']>[0]={}){this.require(MerchantPermission.READ);return clientScope(this).invoices().page(options);}
 paymentTotals(invoice:string,options:CallOptions={}){this.require(MerchantPermission.READ);return clientScope(this).payments().totals(invoice,options);}
 lifecycle(invoice:string,options:{readonly cancel?:boolean;readonly now?:bigint;readonly authorize:true}){this.require(MerchantPermission.MUTATE_INVOICE,{active:true});if(options.cancel!==undefined&&typeof options.cancel!=='boolean')throw new ValidationError(4005);const scope=clientScope(this),engine=new InvoiceLifecycle(scope.merchants,scope.merchant);return options.cancel===true?engine.cancel(invoice,options):engine.expire(invoice,options);}
 issuer(service:InvoiceService):MerchantInvoiceAPI{return new MerchantInvoiceAPI(this,service);}
 async monitor(source:MerchantReceiptSource,options:CallOptions={}):Promise<MerchantMonitorAPI>{return MerchantMonitorAPI.open(this,await clientScope(this).settlement(source,options),options);}
 events(store:SQLiteEventStore):MerchantEventsAPI{return new MerchantEventsAPI(this,clientScope(this).events(store));}
 finance<S extends MerchantFinancialService>(service:S):MerchantFinanceAPI<S>{return new MerchantFinanceAPI(this,service);}
}
export class MerchantInvoiceAPI {
 readonly #client:MerchantClient;readonly #service:InvoiceService;
 constructor(client:MerchantClient,service:InvoiceService){if(!(service instanceof InvoiceService))throw new ValidationError(4005);owned(client,service);this.#client=client;this.#service=service;this.#check(false);Object.freeze(this);}
 #check(active:boolean):void{owned(this.#client,this.#service);this.#client.require(MerchantPermission.ISSUE,{active});this.#client.require(MerchantPermission.MUTATE_INVOICE,{active});const scope=clientScope(this.#client);if(this.#service.allocator.issuer instanceof WatchOnlyMerchantIssuer&&[ProcessorMode.NONCUSTODIAL_PROCESSOR,ProcessorMode.WATCH_ONLY_GATEWAY].includes(scope.policy.mode))deny();}
 create(invoice:string,orderReference:string,amount:Amount,options:InvoiceCreateOptions){this.#check(true);clientScope(this.#client).requireWalletRole(this.#service.allocator.issuer.binding.walletId,'issue',{active:true});return this.#service.create(invoice,orderReference,amount,options);}
}
export class MerchantMonitorAPI {
 readonly #client:MerchantClient;readonly #engine:MerchantSettlementEngine;
 private constructor(client:MerchantClient,engine:MerchantSettlementEngine){this.#client=client;this.#engine=engine;Object.freeze(this);}
 static async open(client:MerchantClient,engine:MerchantSettlementEngine,options:CallOptions={}):Promise<MerchantMonitorAPI>{if(!(engine instanceof MerchantSettlementEngine))throw new ValidationError(4005);owned(client,engine.monitor);const probe=await clientScope(client).monitor(engine.source,options);probe.close();return new MerchantMonitorAPI(client,engine);}
 async step(options:Parameters<MerchantSettlementEngine['step']>[0]={}){this.#client.require(MerchantPermission.MONITOR);owned(this.#client,this.#engine.monitor);const scope=clientScope(this.#client);scope.requireWalletRole(this.#engine.source.walletId,'monitor');const probe=await scope.monitor(this.#engine.source,options);probe.close();return this.#engine.step(options);}
 settlement(invoice:string,options:CallOptions={}){this.#client.require(MerchantPermission.READ);return this.#engine.settlement(invoice,options);}
}
export class MerchantEventsAPI {
 readonly #client:MerchantClient;readonly #stream:MerchantEventStream;
 constructor(client:MerchantClient,stream:MerchantEventStream){if(!(stream instanceof MerchantEventStream))throw new ValidationError(4005);owned(client,stream);this.#client=client;this.#stream=stream;Object.freeze(this);}
 #consumer(consumer:string):string{const scope=clientScope(this.#client);return'merchant-app-'+merchantHash([scope.deployment,this.#client.actor,this.#client.grant,identifier(consumer)]);}
 publish(options:Parameters<MerchantEventStream['publish']>[0]={}){this.#client.require(MerchantPermission.NOTIFY);return this.#stream.publish(options);}
 subscribe(consumer:string):void{this.#client.require(MerchantPermission.EVENTS);this.#stream.subscribe(this.#consumer(consumer));}
 read(consumer:string,options:Parameters<MerchantEventStream['read']>[1]={}){this.#client.require(MerchantPermission.EVENTS);return this.#stream.read(this.#consumer(consumer),options);}
 acknowledge(consumer:string,sequence:string):void{this.#client.require(MerchantPermission.EVENTS);this.#stream.acknowledge(this.#consumer(consumer),sequence);}
 closeSubscription(consumer:string):void{this.#stream.closeSubscription(this.#consumer(consumer));}
}
export type MerchantFinancialService=RefundService|MerchantPayouts|MerchantColdTreasury|MerchantConsolidation|IndependentMerchantConsolidation;
type Args<S,K extends PropertyKey>=K extends keyof S?S[K]extends(...args:infer A)=>unknown?A:never:never;
type Result<S,K extends PropertyKey>=K extends keyof S?S[K]extends(...args:never[])=>infer R?R:never:never;
function invoke<S,K extends PropertyKey>(service:S,key:K,args:Args<S,K>):Result<S,K>{const method=(service as Record<PropertyKey,unknown>)[key];if(typeof method!=='function')throw new ValidationError(4005);return Reflect.apply(method,service,args as unknown[])as Result<S,K>;}
/** No private service or scope handles are exposed through a read-only facade. */
export class MerchantFinanceAPI<S extends MerchantFinancialService=MerchantFinancialService> {
 readonly #client:MerchantClient;readonly #service:S;
 constructor(client:MerchantClient,service:S){if(![RefundService,MerchantPayouts,MerchantColdTreasury,MerchantConsolidation,IndependentMerchantConsolidation].some(type=>service instanceof type))throw new ValidationError(4005);owned(client,service);this.#client=client;this.#service=service;this.#public();Object.freeze(this);}
 #public():void{const service=this.#service,scope=clientScope(this.#client);if(service instanceof IndependentMerchantConsolidation){const identity=service.planner.database.identity;if(identity.walletId!==service.walletId||!identity.network.equals(scope.merchants.identity.network))throw new CompatibilityError(5001);}if([ProcessorMode.NONCUSTODIAL_PROCESSOR,ProcessorMode.WATCH_ONLY_GATEWAY].includes(scope.policy.mode)){if(!(service instanceof IndependentMerchantConsolidation))deny();if(service.planner.database.identity.kind!==WalletKind.WATCH_ONLY||service.planner.database.vault()!==null||groupManagerState(service.planner.groups).wallet!==null)deny();}}
 #check(permission:MerchantPermission,active=true):void{const service=this.#service,scope=clientScope(this.#client);owned(this.#client,service);this.#public();this.#client.require(permission,{active});scope.requireWalletRole(service instanceof RefundService?service.financeWallet:service.walletId,permission===MerchantPermission.READ?'monitor':'spend',{active});if(permission!==MerchantPermission.READ){if(service instanceof IndependentMerchantConsolidation)deny();const policy=service instanceof RefundService?withdrawalApprovalIdentity(service.engine):merchantFinancialPolicy(service);if(policy!==scope.policy.spendingPolicyId)deny();}}
 preview(...args:Args<S,'preview'>):Result<S,'preview'>{this.#check(MerchantPermission.READ,false);return invoke(this.#service,'preview',args);}
 balance(...args:Args<S,'balance'>):Result<S,'balance'>{this.#check(MerchantPermission.READ,false);return invoke(this.#service,'balance',args);}
 get(local:string):S extends RefundService?ReturnType<RefundService['getRefund']>:S extends IndependentMerchantConsolidation?never:ReturnType<MerchantPayouts['get']>{this.#check(MerchantPermission.READ,false);const service=this.#service;if(service instanceof IndependentMerchantConsolidation)throw new ValidationError(4005);return(service instanceof RefundService?service.getRefund(local):service.get(local))as S extends RefundService?ReturnType<RefundService['getRefund']>:S extends IndependentMerchantConsolidation?never:ReturnType<MerchantPayouts['get']>;}
 authorizeRefund(...args:S extends RefundService?Parameters<RefundService['authorize']>:never):Result<RefundService,'authorize'>{this.#check(MerchantPermission.AUTHORIZE_REFUND);if(!(this.#service instanceof RefundService))throw new ValidationError(4005);return invoke<RefundService,'authorize'>(this.#service,'authorize',args);}
 authorizePayout(...args:Args<S,'authorizePayout'>):Result<S,'authorizePayout'>{this.#check(MerchantPermission.AUTHORIZE_TREASURY);return invoke(this.#service,'authorizePayout',args);}
 authorizeBatch(...args:Args<S,'authorizeBatch'>):Result<S,'authorizeBatch'>{this.#check(MerchantPermission.AUTHORIZE_TREASURY);return invoke(this.#service,'authorizeBatch',args);}
 authorizeTransfer(...args:Args<S,'authorizeTransfer'>):Result<S,'authorizeTransfer'>{this.#check(MerchantPermission.AUTHORIZE_TREASURY);return invoke(this.#service,'authorizeTransfer',args);}
 requestReplenishment(...args:Args<S,'requestReplenishment'>):Result<S,'requestReplenishment'>{this.#check(MerchantPermission.AUTHORIZE_TREASURY);return invoke(this.#service,'requestReplenishment',args);}
 authorizeConsolidation(...args:S extends MerchantConsolidation?Parameters<MerchantConsolidation['authorize']>:never):Result<MerchantConsolidation,'authorize'>{this.#check(MerchantPermission.AUTHORIZE_CONSOLIDATION);if(!(this.#service instanceof MerchantConsolidation))throw new ValidationError(4005);return invoke<MerchantConsolidation,'authorize'>(this.#service,'authorize',args);}
 claim(...args:Args<S,'claim'>):Result<S,'claim'>{this.#check(MerchantPermission.PREPARE);return invoke(this.#service,'claim',args);}
 reserve(...args:Args<S,'reserve'>):Result<S,'reserve'>{this.#check(MerchantPermission.PREPARE);return invoke(this.#service,'reserve',args);}
 construct(...args:Args<S,'construct'>):Result<S,'construct'>{this.#check(MerchantPermission.PREPARE);return invoke(this.#service,'construct',args);}
 fund(...args:Args<S,'fund'>):Result<S,'fund'>{this.#check(MerchantPermission.FUND);return invoke(this.#service,'fund',args);}
 sign(...args:Args<S,'sign'>):Result<S,'sign'>{this.#check(MerchantPermission.SIGN);return invoke(this.#service,'sign',args);}
 validate(...args:Args<S,'validate'>):Result<S,'validate'>{this.#check(MerchantPermission.PREPARE);return invoke(this.#service,'validate',args);}
 broadcast(...args:Args<S,'broadcast'>):Result<S,'broadcast'>{this.#check(MerchantPermission.SUBMIT);return invoke(this.#service,'broadcast',args);}
 reconcile(...args:Args<S,'reconcile'>):Result<S,'reconcile'>{this.#check(MerchantPermission.RECONCILE,false);return invoke(this.#service,'reconcile',args);}
 cancel(...args:Args<S,'cancel'>):Result<S,'cancel'>{this.#check(MerchantPermission.RECONCILE,false);return invoke(this.#service,'cancel',args);}
 recoverSubmission(...args:Args<S,'recoverSubmission'>):Result<S,'recoverSubmission'>{this.#check(MerchantPermission.RECONCILE,false);return invoke(this.#service,'recoverSubmission',args);}
 enqueue(...args:Args<S,'enqueue'>):Result<S,'enqueue'>{this.#check(MerchantPermission.PREPARE);return invoke(this.#service,'enqueue',args);}
 previewSchedule(...args:Args<S,'previewSchedule'>):Result<S,'previewSchedule'>{this.#check(MerchantPermission.READ,false);return invoke(this.#service,'previewSchedule',args);}
 claimReplenishment(...args:Args<S,'claimReplenishment'>):Result<S,'claimReplenishment'>{this.#check(MerchantPermission.PREPARE);return invoke(this.#service,'claimReplenishment',args);}
 importReplenishment(...args:Args<S,'importReplenishment'>):Result<S,'importReplenishment'>{this.#check(MerchantPermission.SIGN);return invoke(this.#service,'importReplenishment',args);}
 broadcastReplenishment(...args:Args<S,'broadcastReplenishment'>):Result<S,'broadcastReplenishment'>{this.#check(MerchantPermission.SUBMIT);return invoke(this.#service,'broadcastReplenishment',args);}
 recoverReplenishment(...args:Args<S,'recoverReplenishment'>):Result<S,'recoverReplenishment'>{this.#check(MerchantPermission.RECONCILE,false);return invoke(this.#service,'recoverReplenishment',args);}
}
