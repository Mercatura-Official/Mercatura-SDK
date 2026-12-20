// SPDX-License-Identifier: MIT
/** Safe local demonstration: no wallet, network, database or spending operation. */
import assert from'node:assert/strict';
import{Address,Amount,PaymentURI,parsePaymentURI,QRPayload,InvoicePolicy,ConfirmationPolicy,networkParameters}from'../../sdk/typescript/dist/esm/index.js';
const network=networkParameters('regtest',{mercaweaveHeight:0n}),destination=new Address(network,3,new Uint8Array(32).fill(17)),request=new PaymentURI(destination,{amount:new Amount(123n),label:'Synthetic merchant checkout'}),parsed=parsePaymentURI(request.text,network);
assert.equal(parsed.amount.units,123n);assert.equal(parsed.destination.text,destination.text);assert.equal(new InvoicePolicy().requiredConfirmations,6);assert.equal(new ConfirmationPolicy().confirmations,24);
const qr=request.qrPayload();assert.equal(Buffer.from(qr.data).toString('utf8'),request.text);
console.log('PASS: exact synthetic MercaWeave request; merchant6/exchange24; no financial authorization.');
