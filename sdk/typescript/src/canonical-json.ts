// SPDX-License-Identifier: MIT
/** Exact ASCII canonical evidence, matching accepted Python sorted-key JSON. */
import {jsonObject,type RPCInput} from './rpc-codec.js';
import {ValidationError,ResourceError} from './errors.js';
function compare(a:string,b:string):number{const aa=Array.from(a),bb=Array.from(b);for(let i=0;i<Math.min(aa.length,bb.length);i++){const d=aa[i]!.codePointAt(0)!-bb[i]!.codePointAt(0)!;if(d)return d;}return aa.length-bb.length;}
export function canonicalJSON(value:RPCInput,maximumBytes=17825792):string{
 if(!Number.isSafeInteger(maximumBytes)||maximumBytes<1||maximumBytes>67108864)throw new ValidationError(4005);const parts:string[]=[];let used=0;
 const emit=(text:string)=>{used+=text.length;if(used>maximumBytes)throw new ResourceError(9001);parts.push(text);};
 const string=(s:string)=>{if(s.length>maximumBytes||Buffer.from(s,'utf8').toString('utf8')!==s)throw new ValidationError(4005);return JSON.stringify(s).replace(/[\u007f-\uffff]/g,ch=>'\\u'+ch.charCodeAt(0).toString(16).padStart(4,'0'));};
 const write=(v:RPCInput,depth:number):void=>{if(v===null){emit('null');return;}if(typeof v==='boolean'){emit(v?'true':'false');return;}if(typeof v==='string'){emit(string(v));return;}
  if(typeof v==='bigint'||typeof v==='number'){if(typeof v==='number'&&!Number.isSafeInteger(v))throw new ValidationError(4005);if(typeof v==='bigint'&&(v>=1n<<1024n||v<=-(1n<<1024n)))throw new ResourceError(9004);const token=String(v);if(token.length>256)throw new ResourceError(9004);emit(token);return;}
  if(depth>=64)throw new ResourceError(9003);if(Array.isArray(v)){emit('[');for(let i=0;i<v.length;i++){if(i)emit(',');write(v[i]!,depth+1);}emit(']');return;}
  if(jsonObject(v)){emit('{');let index=0;for(const key of Object.keys(v).sort(compare)){const descriptor=Object.getOwnPropertyDescriptor(v,key);if(!descriptor||!Object.hasOwn(descriptor,'value'))throw new ValidationError(4005);if(index++)emit(',');emit(string(key));emit(':');write(descriptor.value as RPCInput,depth+1);}emit('}');return;}
  throw new ValidationError(4005);
 };write(value,0);return parts.join('');
}
