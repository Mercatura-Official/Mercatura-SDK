// SPDX-License-Identifier: MIT
/** Approved notification authentication v1 using the established Node HMAC-SHA3-384 implementation. */
import {createHmac,timingSafeEqual} from 'node:crypto';
import {identifier} from './exchange-models.js';
import {ValidationError} from './errors.js';

const PREFIX=Buffer.from('Mercatura/MerchantWebhook/v1\x00','ascii'),MAX_U64=(1n<<64n)-1n;
export const WEBHOOK_TIMESTAMP_TOLERANCE=300n;
export const WEBHOOK_MAX_BODY_BYTES=262144;
export const WEBHOOK_AUTH_HEADERS=Object.freeze(['x-mercatura-version','x-mercatura-timestamp','x-mercatura-event-id','x-mercatura-signature']as const);
const material=new WeakMap<WebhookSecret,Uint8Array>();
/** Dedicated notification material, separate from wallet/custody/RPC keys. */
export class WebhookSecret {
 constructor(key:Uint8Array){if(!(key instanceof Uint8Array)||key.length<32||key.length>4096)throw new ValidationError(4005);material.set(this,Uint8Array.from(key));Object.freeze(this);}
 close():void{const key=material.get(this);key?.fill(0);material.delete(this);}
 toJSON():never{throw new ValidationError(4005);}
}
Object.defineProperty(WebhookSecret.prototype,Symbol.for('nodejs.util.inspect.custom'),{value:()=> 'WebhookSecret [redacted]',writable:true,configurable:true});
function timestamp(value:bigint):bigint{if(typeof value!=='bigint'||value<0n||value>MAX_U64)throw new ValidationError(4005);return value;}
function utf8(value:string):Buffer{if(typeof value!=='string'||/[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/.test(value))throw new ValidationError(4005);return Buffer.from(value,'utf8');}
export class VerifiedWebhook {
 readonly #body:Uint8Array;
 constructor(readonly eventId:string,readonly timestamp:bigint,body:Uint8Array){this.#body=Uint8Array.from(body);Object.freeze(this);}
 get body():Uint8Array{return Uint8Array.from(this.#body);}
}
export function webhookFrame(deliveryTimestamp:bigint,eventId:string,body:Uint8Array):Uint8Array{timestamp(deliveryTimestamp);if(typeof eventId!=='string'||eventId.length<1||eventId.length>65535||!(body instanceof Uint8Array)||body.length>WEBHOOK_MAX_BODY_BYTES)throw new ValidationError(4005);const event=utf8(eventId);if(event.length<1||event.length>65535||!(body instanceof Uint8Array)||body.length>WEBHOOK_MAX_BODY_BYTES)throw new ValidationError(4005);const prefix=Buffer.alloc(PREFIX.length+10),length=Buffer.alloc(4);PREFIX.copy(prefix);prefix.writeBigUInt64BE(deliveryTimestamp,PREFIX.length);prefix.writeUInt16BE(event.length,PREFIX.length+8);length.writeUInt32BE(body.length);return Buffer.concat([prefix,event,length,body]);}
export function webhookMAC(secret:WebhookSecret,deliveryTimestamp:bigint,eventId:string,body:Uint8Array):string{const key=material.get(secret);if(!(secret instanceof WebhookSecret)||!key)throw new ValidationError(4005);return createHmac('sha3-384',key).update(webhookFrame(deliveryTimestamp,eventId,body)).digest('hex');}
export function webhookHeaders(secret:WebhookSecret,deliveryTimestamp:bigint,eventId:string,body:Uint8Array):Readonly<Record<string,string>>{identifier(eventId);return Object.freeze({'X-Mercatura-Version':'1','X-Mercatura-Timestamp':timestamp(deliveryTimestamp).toString(),'X-Mercatura-Event-Id':eventId,'X-Mercatura-Signature':webhookMAC(secret,deliveryTimestamp,eventId,body)});}
export type WebhookHeaderCollection=Readonly<Record<string,string>>|ReadonlyMap<string,string>|readonly(readonly[string,string])[];
/** Package-only bounded header entries preserve duplicate names for authentication checks. */
export function webhookHeaderEntries(headers:WebhookHeaderCollection):readonly(readonly[string,string])[]{let entries:readonly(readonly[string,string])[];if(headers instanceof Map){if(headers.size>128)throw new ValidationError(4005);entries=[...headers.entries()];}else if(Array.isArray(headers))entries=headers;else if(headers!==null&&typeof headers==='object'){const prototype=Object.getPrototypeOf(headers);if(prototype!==null&&prototype!==Object.prototype)throw new ValidationError(4005);const selected:(readonly[string,string])[]=[];for(const name in headers){if(!Object.prototype.hasOwnProperty.call(headers,name))continue;if(selected.length>=128)throw new ValidationError(4005);selected.push([name,(headers as Readonly<Record<string,string>>)[name]!]);}entries=selected;}else throw new ValidationError(4005);if(entries.length>128||entries.some(entry=>!Array.isArray(entry)||entry.length!==2||typeof entry[0]!=='string'||typeof entry[1]!=='string'))throw new ValidationError(4005);return entries;}
export function verifyWebhook(secret:WebhookSecret,headers:WebhookHeaderCollection,body:Uint8Array,options:{readonly now:bigint}):VerifiedWebhook{timestamp(options.now);const values=new Map<string,string>();for(const[name,value]of webhookHeaderEntries(headers)){const lower=name.toLowerCase();if(!(WEBHOOK_AUTH_HEADERS as readonly string[]).includes(lower))continue;if(values.has(lower))throw new ValidationError(4005);values.set(lower,value);}if(values.size!==4||values.get('x-mercatura-version')!=='1')throw new ValidationError(4005);const text=values.get('x-mercatura-timestamp')!,event=values.get('x-mercatura-event-id')!,code=values.get('x-mercatura-signature')!;if(!/^(?:0|[1-9][0-9]{0,19})$/.test(text)||!/^[0-9a-f]{96}$/.test(code))throw new ValidationError(4005);const time=timestamp(BigInt(text));identifier(event);const expected=webhookMAC(secret,time,event,body),valid=timingSafeEqual(Buffer.from(expected,'hex'),Buffer.from(code,'hex')),skew=options.now>time?options.now-time:time-options.now;if(!valid||skew>WEBHOOK_TIMESTAMP_TOLERANCE)throw new ValidationError(4005);return new VerifiedWebhook(event,time,body);}
export class WebhookRetryPolicy {
 readonly maximumAttempts:number;readonly delaysSeconds:readonly number[];readonly timeoutSeconds:number;readonly maximumBodyBytes:number;readonly maximumResponseBytes:number;
 constructor(options:{readonly maximumAttempts?:number;readonly delaysSeconds?:readonly number[];readonly timeoutSeconds?:number;readonly maximumBodyBytes?:number;readonly maximumResponseBytes?:number}={}){
  if(!options||typeof options!=='object'||Array.isArray(options))throw new ValidationError(4005);this.maximumAttempts=options.maximumAttempts===undefined?6:options.maximumAttempts;this.delaysSeconds=options.delaysSeconds===undefined?[15,60,300,900,3600]:options.delaysSeconds;this.timeoutSeconds=options.timeoutSeconds===undefined?10:options.timeoutSeconds;this.maximumBodyBytes=options.maximumBodyBytes===undefined?WEBHOOK_MAX_BODY_BYTES:options.maximumBodyBytes;this.maximumResponseBytes=options.maximumResponseBytes===undefined?65536:options.maximumResponseBytes;
  if(!Number.isSafeInteger(this.maximumAttempts)||this.maximumAttempts<1||this.maximumAttempts>6||!Array.isArray(this.delaysSeconds)||this.delaysSeconds.length!==this.maximumAttempts-1)throw new ValidationError(4005);let previous=15;for(const delay of this.delaysSeconds){if(!Number.isSafeInteger(delay)||delay<previous||delay>3600)throw new ValidationError(4005);previous=delay;}for(const[value,maximum]of[[this.timeoutSeconds,30],[this.maximumBodyBytes,WEBHOOK_MAX_BODY_BYTES],[this.maximumResponseBytes,65536]]as const)if(!Number.isSafeInteger(value)||value<1||value>maximum)throw new ValidationError(4005);this.delaysSeconds=Object.freeze([...this.delaysSeconds]);Object.freeze(this);
 }
 toRecord():Readonly<{maximum_attempts:number;delays_seconds:readonly number[];timeout_seconds:number;maximum_body_bytes:number;maximum_response_bytes:number}>{return Object.freeze({maximum_attempts:this.maximumAttempts,delays_seconds:this.delaysSeconds,timeout_seconds:this.timeoutSeconds,maximum_body_bytes:this.maximumBodyBytes,maximum_response_bytes:this.maximumResponseBytes});}
}
