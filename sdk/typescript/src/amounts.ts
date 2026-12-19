// SPDX-License-Identifier: MIT
/** Exact monetary primitives; Number is never an accepted financial amount. */
export const MAX_MONEY = 999999999999999999n;
const INT32_MAX=2147483647n;
function integer(value:bigint,low=0n,high=MAX_MONEY):bigint{if(typeof value!=='bigint'||value<low||value>high)throw new RangeError('Integer outside permitted range');return value;}
function count(value:number|bigint,low=0n,high=INT32_MAX):bigint{if(typeof value==='number'&&(!Number.isSafeInteger(value)||value<0))throw new RangeError('Exact count required');return integer(typeof value==='number'?BigInt(value):value,low,high);}
function parseAmount(text:string,signed:boolean):bigint{if(typeof text!=='string'||text.length>20||!(signed?/^-?(?:0|[1-9][0-9]*)(?:\.[0-9]{1,2})?$/:/^(?:0|[1-9][0-9]*)(?:\.[0-9]{1,2})?$/).test(text))throw new RangeError('Invalid canonical amount');const negative=text.startsWith('-');const [whole,part='']=text.replace(/^-/,'').split('.');return (BigInt(whole!)*100n+BigInt(part.padEnd(2,'0')))*(negative?-1n:1n);}
export class ExactDecimal{
 readonly token:string;
 constructor(token:string){if(typeof token!=='string'||token.length>256||!/^\-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?$/.test(token))throw new RangeError('Invalid exact decimal');this.token=token;Object.freeze(this);}
 toString():string{return this.token;}
}
export function rpcUnits(value:string|ExactDecimal|bigint,options:{decimals?:number;signed?:boolean}={}):bigint{
 const decimals=options.decimals??2,signed=options.signed??false;if(!Number.isInteger(decimals)||decimals<0||decimals>3||typeof signed!=='boolean')throw new RangeError('Invalid monetary scaling');
 if(typeof value!=='string'&&typeof value!=='bigint'&&!(value instanceof ExactDecimal))throw new RangeError('Exact RPC monetary token required');
 const text=value.toString();if(text.length>256)throw new RangeError('RPC monetary token too large');const m=/^(-?)(0|[1-9][0-9]*)(?:\.([0-9]+))?(?:[eE]([+-]?[0-9]+))?$/.exec(text);if(!m)throw new RangeError('Invalid RPC monetary token');
 const fraction=m[3]??'';const exponent=BigInt(m[4]??'0')-BigInt(fraction.length);if(exponent < -512n||exponent>512n)throw new RangeError('RPC exponent limit exceeded');
 let coefficient=BigInt(m[2]!+fraction)*(m[1]?-1n:1n);const scale=exponent+BigInt(decimals);
 if(scale>=0n)coefficient*=10n**scale;else{const divisor=10n**(-scale);if(coefficient%divisor!==0n)throw new RangeError('Fractional base units');coefficient/=divisor;}
 return integer(coefficient,signed?-MAX_MONEY:0n);
}
abstract class ExactAmount{
 #units:bigint;
 get units():bigint{return this.#units;}
 protected constructor(units:bigint,signed:boolean){this.#units=integer(units,signed?-MAX_MONEY:0n);Object.freeze(this);}
 protected make(units:bigint):this{return new(this.constructor as new(n:bigint)=>this)(units);}
 toString():string{const value=this.units<0n?-this.units:this.units;return `${this.units<0n?'-':''}${value/100n}.${(value%100n).toString().padStart(2,'0')}`;}
 toJSON():string{return this.units.toString();}
 add(other:this):this{if(!(other instanceof ExactAmount)||other.constructor!==this.constructor)throw new TypeError('Matching exact amount types required');return this.make(this.units+other.units);}
 subtract(other:this):this{if(!(other instanceof ExactAmount)||other.constructor!==this.constructor)throw new TypeError('Matching exact amount types required');return this.make(this.units-other.units);}
 multiply(multiplier:bigint):this{return this.make(this.units*integer(multiplier,this instanceof SignedAmount?-MAX_MONEY:0n));}
 equals(other:unknown):boolean{return other instanceof ExactAmount&&other.constructor===this.constructor&&other.units===this.units;}
}
export class Amount extends ExactAmount{
 constructor(units:bigint){super(units,false);}
 static parse(text:string):Amount{return new Amount(parseAmount(text,false));}
 static fromRpc(value:string|ExactDecimal|bigint):Amount{return new Amount(rpcUnits(value));}
}
export class SignedAmount extends ExactAmount{
 constructor(units:bigint){super(units,true);}
 static parse(text:string):SignedAmount{return new SignedAmount(parseAmount(text,true));}
 static fromRpc(value:string|ExactDecimal|bigint):SignedAmount{return new SignedAmount(rpcUnits(value,{signed:true}));}
}
function gcd(a:bigint,b:bigint):bigint{while(b){const r=a%b;a=b;b=r;}return a;}
export class FeeRate{
 readonly numerator:bigint;readonly denominator:bigint;
 constructor(numerator:bigint,denominator:bigint){integer(numerator);integer(denominator,1n,INT32_MAX);const divisor=gcd(numerator,denominator);this.numerator=numerator/divisor;this.denominator=denominator/divisor;Object.freeze(this);}
 compare(other:FeeRate):number{if(!(other instanceof FeeRate))throw new TypeError('FeeRate required');const difference=this.numerator*other.denominator-other.numerator*this.denominator;return difference<0n?-1:difference>0n?1:0;}
 fee(size:number|bigint):Amount{const n=count(size);return new Amount((this.numerator*n+this.denominator-1n)/this.denominator);}
 static fromRpcMaxFeeRate(value:string|ExactDecimal|bigint):FeeRate{const units=rpcUnits(value);if(units>=100n)throw new RangeError('maxfeerate must be below1MCA/kvB');return new FeeRate(units,1000n);}
 static fromRpcWalletFeeRate(value:string|ExactDecimal|bigint):FeeRate{return new FeeRate(rpcUnits(value,{decimals:3}),1000n);}
}
export class FeeSize{
 readonly serialized:bigint;readonly stripped:bigint;readonly sigopCost:bigint;readonly bytesPerSigop:bigint;
 constructor(serialized:number|bigint,stripped:number|bigint,sigopCost:number|bigint=0n,bytesPerSigop:number|bigint=20n){this.serialized=count(serialized);this.stripped=count(stripped);this.sigopCost=count(sigopCost);this.bytesPerSigop=count(bytesPerSigop);if(this.stripped>this.serialized)throw new RangeError('Stripped size exceeds serialized size');Object.freeze(this);}
 get weight():bigint{return 3n*this.stripped+this.serialized;}
 get virtual():bigint{return (this.weight+3n)/4n;}
 get effective():bigint{const bytes=4n*this.serialized,cost=this.sigopCost*this.bytesPerSigop;return ((bytes>cost?bytes:cost)+3n)/4n;}
}
export function authorizationWitnessSize(pq:number|bigint,groups:number|bigint,grouped:number|bigint):bigint{const p=count(pq),g=count(groups,0n,256n),m=count(grouped,0n,4096n);if(m<g||m>g*1024n)throw new RangeError('Invalid authorization group accounting');return 5268n*p+5301n*g+39n*(m-g);}
export function authorizationCost(pq:number|bigint,groups:number|bigint,grouped:number|bigint):bigint{authorizationWitnessSize(pq,groups,grouped);return 4n*BigInt(pq)+4n*BigInt(groups)+BigInt(grouped);}
export function checkedTotal(values:Iterable<Amount>,limit=100000):Amount{count(limit,1n,100000n);let total=new Amount(0n),index=0;for(const value of values){if(index++>=limit||value?.constructor!==Amount)throw new RangeError('Invalid/excessive monetary entries');total=total.add(value);}return total;}
export class Balance{
 constructor(readonly inputTotal:Amount,readonly outputTotal:Amount,readonly fee:Amount){if([inputTotal,outputTotal,fee].some(v=>v?.constructor!==Amount)||inputTotal.units!==outputTotal.units+fee.units)throw new RangeError('Inconsistent transaction balance');Object.freeze(this);}
}
export function transactionBalance(inputs:Iterable<readonly[string,Amount]>,outputs:Iterable<Amount>):Balance{const seen=new Set<string>(),values:Amount[]=[];for(const[key,value]of inputs){if(seen.size>=100000||typeof key!=='string'||!key||key.length>128||seen.has(key))throw new RangeError('Duplicate/invalid input');seen.add(key);values.push(value);}const outgoing:Amount[]=[];for(const value of outputs){if(outgoing.length>=100000)throw new RangeError('Excessive outputs');outgoing.push(value);}if(!values.length||!outgoing.length)throw new RangeError('Missing transaction amounts');const input=checkedTotal(values),output=checkedTotal(outgoing);return new Balance(input,output,input.subtract(output));}
export class FeeQuote{
 constructor(readonly rate:FeeRate,readonly size:FeeSize,readonly estimated=true){if(!(rate instanceof FeeRate)||!(size instanceof FeeSize)||typeof estimated!=='boolean')throw new TypeError('Invalid fee quote');Object.freeze(this);}
 get fee():Amount{return this.rate.fee(this.size.effective);}
}
export class FeeLimits{
 constructor(readonly maximumFee:Amount,readonly maximumRate:FeeRate){if(maximumFee?.constructor!==Amount||!(maximumRate instanceof FeeRate))throw new TypeError('Explicit fee limits required');Object.freeze(this);}
 validate(fee:Amount,size:number|bigint):void{if(fee?.constructor!==Amount)throw new TypeError('Amount required');const n=count(size,1n);if(fee.units>this.maximumFee.units||new FeeRate(fee.units,n).compare(this.maximumRate)>0)throw new RangeError('Fee safety limit exceeded');}
}
export function historicalTotal(values:Iterable<bigint>,options:{maxEntries:number;maxDigits:number}):bigint{count(options.maxEntries,1n,1000000n);count(options.maxDigits,1n,4096n);const bound=10n**BigInt(options.maxDigits);let total=0n,index=0;for(const value of values){if(index++>=options.maxEntries||typeof value!=='bigint'||value<=-bound||value>=bound)throw new RangeError('Historical aggregate input limit exceeded');total+=value;if(total<=-bound||total>=bound)throw new RangeError('Historical aggregate limit exceeded');}return total;}
