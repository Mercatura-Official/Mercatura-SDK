// SPDX-License-Identifier: MIT
/** Node connectivity never substitutes for fresh wallet recovery/accounting evidence. */
import {jsonObject,type JSONValue} from './rpc-codec.js';
import {hashIdentifier} from './rpc-models.js';
import type {RPCInterface,CallOptions} from './rpc-client.js';
import {FinancialSafetyError,ExecutionState} from './errors.js';
export class WalletReadiness{
 private constructor(readonly ready:boolean,readonly reasons:readonly string[],readonly observedTip:string|null){Object.freeze(this.reasons);Object.freeze(this);}
 static evaluate(chain:unknown,wallet:unknown,options:{readonly mercaweave?:boolean}={}):WalletReadiness{
  if(!jsonObject(chain)||!jsonObject(wallet))return new WalletReadiness(false,['missing_evidence'],null);const reasons:string[]=[];let tip:string|null;try{tip=hashIdentifier(chain['bestblockhash']);}catch{tip=null;}const height=chain['blocks'];
  if(tip===null||typeof height!=='bigint'||height<0n||chain['initialblockdownload']!==false||typeof chain['headers']!=='bigint'||height!==chain['headers'])reasons.push('chain_not_synchronized');
  const processed=wallet['lastprocessedblock'];if(!jsonObject(processed)||processed['hash']!==tip||typeof processed['height']!=='bigint'||processed['height']!==height)reasons.push('wallet_not_synchronized');
  if(wallet['private_keys_enabled']!==true||wallet['scanning']!==false)reasons.push('signer_unavailable');if(wallet['accounting_complete']!==true)reasons.push('accounting_incomplete');for(const key of['pq_group_authentication_pending','pq_group_catchup_pending','pq_recovery_pending'])if(wallet[key]!==false)reasons.push(key);if(wallet['pq_group_catchup_error']!=='')reasons.push('recovery_error');
  const recovery=wallet['mercaweave_recovery'];if(!jsonObject(recovery)||recovery['status']!=='complete'||recovery['error']!==''||['authentication_pending','authentication_failed','catchup_pending','catchup_in_progress'].some(k=>recovery[k]!==false))reasons.push('recovery_incomplete');
  const capabilities=wallet['pq_capabilities'];if(!jsonObject(capabilities)||capabilities['native_wallet_initialized']!==true||capabilities['locked']!==false||capabilities['signature_algorithm']!=='ML-DSA-65'||capabilities['standard_pq_available']!==true||capabilities['standard_pq_requires_unlock']!==false)reasons.push('pq_signer_unavailable');
  if(options.mercaweave&&(!jsonObject(capabilities)||capabilities['mercaweave_active']!==true||capabilities['mercaweave_available']!==true||capabilities['mercaweave_requires_unlock']!==false))reasons.push('mercaweave_unavailable');return new WalletReadiness(reasons.length===0,reasons,tip);
 }
}
export async function requireWalletReady(rpc:RPCInterface,options:CallOptions&{readonly mercaweave?:boolean}={}):Promise<WalletReadiness>{if(rpc.endpoint.wallet===undefined)throw new FinancialSafetyError(8011,undefined,{executionState:ExecutionState.NOT_SUBMITTED});const chain=await rpc.call('getblockchaininfo',[],options),wallet=await rpc.call('getwalletinfo',[],options),result=WalletReadiness.evaluate(chain,wallet,options);if(!result.ready||await rpc.call('getbestblockhash',[],options)!==result.observedTip)throw new FinancialSafetyError(8011,undefined,{executionState:ExecutionState.NOT_SUBMITTED});return result;}
