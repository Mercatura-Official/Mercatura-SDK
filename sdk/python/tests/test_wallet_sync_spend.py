# SPDX-License-Identifier: MIT
"""Synthetic competing-chain spend restoration with retained reservation evidence."""
from mercatura.addresses import Address,ScriptPubKey
from mercatura.blockchain.utxo import OutPoint,UTXOObservation,UTXOState
from mercatura.wallet.provider import BlockData
from mercatura.wallet.storage import WalletStateStore
from mercatura.wallet.balance_ledger import refresh_output_bucket
import test_wallet_sync as fixtures
from test_wallet_sync import raw_transaction


def test_spend_rollback(self):
    provider=self.provider;original_block=provider.block
    source=original_block(provider.block_hash(1)).transaction(0)
    point=OutPoint(source.txid.value,0);script=Address(self.network,2,bytes(32)).script_pub_key
    spend=raw_transaction(point,[(100,Address(self.network,3,bytes(32)).script_pub_key),(22,script)],39)
    def block(block_hash):
        original=original_block(block_hash)
        if original.header.height!=3:return original
        tx=spend
        data=dict(version=2,locktime=39,txid=tx.txid.value,hash=tx.txid.value,size=len(bytes.fromhex(tx.raw)),vsize=len(bytes.fromhex(tx.raw)),weight=len(bytes.fromhex(tx.raw))*4,hex=tx.raw,vin=[dict(txid=point.txid,vout=0,sequence=4294967295,scriptSig=dict(hex=''))],vout=[dict(n=i,value=str(out.amount),scriptPubKey=dict(hex=out.script.hex())) for i,out in enumerate(tx.outputs)])
        return BlockData(original.header,[data])
    provider.block=block
    provider.unspent=lambda outpoint:UTXOObservation(outpoint,UTXOState.UNSPENT,provider.block_hash(provider.height),source.outputs[0].amount,provider.height,False,ScriptPubKey(script))
    self.finish();self.assertEqual(self.sync.balances().confirmed,145)
    store=WalletStateStore(self.db);operation=store.record_operation('retained','PAYMENT',dict(amount=123));output=store.output(point)
    with self.db._atomic() as db:
        db.execute('INSERT INTO wallet_reservations(output_sequence,operation_sequence,active) VALUES(?,?,1)',(output.sequence,operation.sequence));refresh_output_bucket(db,output.sequence)
    provider.height=2;self.sync.step()
    for _ in range(100):
        if self.sync.step().state=='RECONCILIATION_REQUIRED':break
    else:self.fail('rollback did not reach supported unknown state')
    restored=store.output(point)
    self.assertEqual(restored.observation.state,'CONFIRMED');self.assertIsNone(restored.observation.spending_txid)
    balances=self.sync.balances();self.assertEqual((balances.confirmed,balances.unknown,balances.reserved),(246,22,123));self.assertIsNone(balances.available)
    with self.db._atomic(write=False) as db:self.assertEqual(db.execute('SELECT active FROM wallet_reservations WHERE operation_sequence=?',(operation.sequence,)).fetchone()[0],1)
    provider.height=3;self.finish();self.assertEqual(self.sync.balances().confirmed,145)


# Keep this module's qualification count to its one additional scenario.
import unittest
class SpendRecoveryTests(unittest.TestCase):
    setUp=fixtures.WalletSyncTests.setUp
    tearDown=fixtures.WalletSyncTests.tearDown
    finish=fixtures.WalletSyncTests.finish
    test_spend_rollback=test_spend_rollback
