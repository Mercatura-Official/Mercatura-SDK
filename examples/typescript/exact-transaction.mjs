// SPDX-License-Identifier: MIT
/** Offline synthetic construction only: no custody, network, database or signing. */
import assert from 'node:assert/strict';
import {Address, Amount, OutPoint, TransactionInput, TransactionOutput,
  constructStandard, decodeTransaction, networkParameters} from '@mercatura/sdk';
const network = networkParameters('regtest', {mercaweaveHeight: 0n});
const destination = new Address(network, 2, new Uint8Array(32).fill(17));
const recipients = [new TransactionOutput(destination, new Amount(123n)),
  new TransactionOutput(destination, new Amount(234n))];
const proposal = constructStandard(network,
  [new TransactionInput(new OutPoint('11'.repeat(32), 0n))], recipients);
const decoded = decodeTransaction(Buffer.from(proposal.transaction.raw, 'hex'));
assert.deepEqual(decoded.outputs.map(output => output.amount.units), [123n, 234n]);
assert.deepEqual(proposal.recipientIndexes, [0n, 1n]);
assert.equal(decoded.outputs.length, 2);
console.log('PASS: exact ordered repeated destinations; unsigned synthetic bytes only.');
// MercaWeave uses eligible shared authorization; actual structure determines size,
// fee, storage and congestion benefits. Configure policies and preserve custody,
// group distribution, retirement, backup and recovery evidence. Standard PQ remains
// the separate-authorization alternative. A preview never authorizes spending.
