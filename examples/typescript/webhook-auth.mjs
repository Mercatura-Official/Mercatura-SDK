// SPDX-License-Identifier: MIT
/** Public synthetic reference only. No network, wallet, spending or production secret. */
import assert from'node:assert/strict';
import{WebhookSecret,WebhookRetryPolicy,webhookHeaders,verifyWebhook}from'../../sdk/typescript/dist/esm/index.js';
// Standard PQ and MercaWeave notifications share this envelope; neither authorizes spending.
const secret=new WebhookSecret(new Uint8Array(32).map((_,i)=>i)),body=Buffer.from('{"notification_only":true}');
try{const timestamp=1700000000n,headers=webhookHeaders(secret,timestamp,'synthetic-event',body),verified=verifyWebhook(secret,headers,body,{now:timestamp});assert.equal(verified.eventId,'synthetic-event');assert.deepEqual(Buffer.from(verified.body),body);assert.deepEqual(new WebhookRetryPolicy().delaysSeconds,[15,60,300,900,3600]);console.log('PASS: synthetic notification authentication; zero financial authorization.');}finally{secret.close();}
