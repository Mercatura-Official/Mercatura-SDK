// SPDX-License-Identifier: MIT
import assert from 'node:assert/strict';
import test from 'node:test';
import {readFile} from 'node:fs/promises';
import{Amount,FeeSize,transactionBalance,authorizationCost,coinbaseMature,observationState}from'../dist/esm/index.js';
const vectors=JSON.parse(await readFile(new URL('./vectors/blockchain-v1.json',import.meta.url),'utf8')).categories;
test('frozen blockchain fee vectors preserve exact previous-output accounting',()=>{for(const v of vectors.fees){const exact=n=>new Amount(typeof n==='string'?BigInt(n):n);const call=()=>transactionBalance(v.inputs.map((n,i)=>['input-'+i,exact(n)]),v.outputs.map(exact));if(v.expected===null)assert.throws(call);else assert.equal(call().fee.units,BigInt(v.expected));}});
test('frozen full-byte policy measurements remain distinct from conventional diagnostic weight',()=>{for(const v of vectors.measurements){const call=()=>new FeeSize(v.total,v.stripped,v.cost);if(v.expected===null){assert.throws(call);continue;}const size=call();assert.deepEqual([4n*size.serialized,size.serialized,size.effective],v.expected.map(BigInt));assert.equal(size.weight,3n*size.stripped+size.serialized);}for(const v of vectors.verification_cost){const call=()=>authorizationCost(v.standard_inputs,v.groups,v.grouped_inputs);if(v.expected===null)assert.throws(call);else assert.equal(call(),BigInt(v.expected));}});
test('frozen coinbase candidate maturity and uncertain UTXO observation vectors',()=>{for(const v of vectors.coinbase_maturity)assert.equal(coinbaseMature(BigInt(v.created),BigInt(v.candidate)),v.expected);for(const v of vectors.utxo_observations)assert.equal(observationState(v.found,{spentEvidence:v.spent_evidence}),v.expected);});
