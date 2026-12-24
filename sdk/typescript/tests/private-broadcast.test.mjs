import assert from 'node:assert/strict';
import {test} from 'node:test';
import {CoreRPCError, PrivateBroadcastPage, ValidationError} from '../dist/esm/index.js';

test('private broadcast accepts legacy and bounded Core inspection results', () => {
  const row = {txid: '1'.repeat(64), wtxid: '2'.repeat(64), hex: 'ab',
    peers: [{address: 'peer', sent: 10n, received: 11n}]};
  const legacy = PrivateBroadcastPage.fromRpc({transactions: [row]});
  assert.equal(legacy.nextCursor, null);
  assert.equal(legacy.transactions[0].status, null);
  assert.equal(legacy.transactions[0].peers[0].received, 11n);

  const cursor = '2:' + row.wtxid;
  const page = PrivateBroadcastPage.fromRpc({next_cursor: cursor,
    transactions: [{...row, time_added: 7n, status: 'exhausted', attempts_remaining: 0n}]});
  assert.equal(page.nextCursor, cursor);
  assert.equal(page.transactions[0].status, 'exhausted');
  assert.equal(page.transactions[0].attemptsRemaining, 0n);
  assert.throws(() => PrivateBroadcastPage.fromRpc({transactions: [{...row, attempts_remaining: -1n}]}),
    ValidationError);
});

test('queue-full is distinguishable from the inspection limit', () => {
  assert.equal(new CoreRPCError(-37, undefined, {financiallySensitive: true}).privateBroadcastQueueFull, true);
  assert.equal(new CoreRPCError(-38).privateBroadcastQueueFull, false);
});


test('private broadcast continuation cannot report completion or progress from an incomplete page', () => {
  for (const payload of [
    {transactions: [], next_cursor: ''},
    {transactions: [], next_cursor: '1:' + '1'.repeat(64)},
    {transactions: [], next_cursor: 'x'.repeat(86)},
    {next_cursor: '1:' + '1'.repeat(64)},
  ]) assert.throws(() => PrivateBroadcastPage.fromRpc(payload), ValidationError);
  assert.equal(PrivateBroadcastPage.fromRpc({transactions: []}).nextCursor, null);
});
