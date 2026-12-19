# SPDX-License-Identifier: MIT
"""Real journal projections and policy execution with controlled chain anchors."""
from concurrent.futures import ThreadPoolExecutor
from dataclasses import replace
import json
import os
import sqlite3
import unittest
from unittest.mock import patch
import test_merchant_payments as receipt_fixture
from mercatura.amounts import Amount,MAX_MONEY
from mercatura.blockchain.utxo import OutPoint
from mercatura.errors import MercaturaError
from mercatura.exchange import SQLiteExchangeStore
from mercatura.exchange.settlement import ConfirmationPolicy
from mercatura.merchant import MerchantSettlementEngine,MerchantPaymentMonitor,MerchantStore,InvoiceState
from mercatura.wallet.storage import OutputObservation
from mercatura.wallet.sync import SyncProgress,CURSOR,_save


class MerchantSettlementTests(unittest.TestCase):
    def setUp(self):
        self.receipts=receipt_fixture.MerchantPaymentTests();self.receipts.setUp()
        self.receipts.advance_patch.stop()
        self.ready_patch=patch.object(self.receipts.sync,'step',side_effect=self.advance);self.ready_patch.start()
        self.monitor=self.receipts.monitor;self.engine=MerchantSettlementEngine(self.monitor)
    def tearDown(self):self.ready_patch.stop();self.receipts.tearDown()

    def advance(self):
        fixture=self.receipts;height=fixture.provider.value.height;tip=fixture.provider.value.block_hash
        with fixture.db._atomic() as db:
            db.execute('UPDATE wallet_sync SET state=?,height=?,block_hash=?,revision=revision+1',('READY' if fixture.ready else 'SCANNING',height,tip))
            _save(db,'__sdk6_bootstrap',dict(done=True),True)
            high=db.execute('SELECT coalesce(max(sequence),0) FROM wallet_addresses').fetchone()[0]
            _save(db,CURSOR,dict(height=height+1,block_hash=None,transaction=0,phase='inputs',item=0,owned=False,address_highwater=high),True)
        return SyncProgress('READY' if fixture.ready else 'SCANNING',height,0,fixture.ready)

    def height(self,height):
        self.receipts.provider.value=replace(self.receipts.provider.value,height=height,block_hash=(format(height,'064x') if height!=1 else '2'*64))

    def finish(self,maximum_rows=16):
        for _ in range(100):
            result=self.engine.step(maximum_rows=maximum_rows)
            self.assertLessEqual(result['processed'],2*maximum_rows)
            if result['complete']:return
        self.fail('bounded settlement failed to complete')

    def effects(self):
        with self.engine.store._read() as db:
            return db.execute("SELECT kind,details FROM m_effects WHERE kind IN ('MERCHANT_SETTLEMENT_ELIGIBLE','MERCHANT_SETTLEMENT_REVERSED') ORDER BY sequence").fetchall()

    def test_default_six_threshold_and_duplicate_evaluation_have_one_effect(self):
        self.receipts.observe('a',100);self.height(5);self.finish()
        self.assertEqual(self.engine.settlement('invoice').current_eligible_units,0)
        self.height(6);self.finish()
        self.assertEqual(self.engine.totals('invoice').settled,100)
        self.assertEqual(self.monitor.get('invoice').state,InvoiceState.PAID)
        self.finish();self.assertEqual(len(self.effects()),1)
        self.assertFalse(self.engine.settlement('invoice').to_dict()['finality_guaranteed'])

    def test_configured_two_and_default_six_are_independent_of_exchange_twentyfour(self):
        fixture=self.receipts.fixture
        invoice=fixture.service.create('short','short-order',Amount(20),required_confirmations=2,authorize=True)
        address=fixture.merchants.allocation('b','short').address
        self.receipts.observe('b',20,sequence=self.receipts.db.address_lookup(address.script_pub_key)[0])
        self.receipts.observe('a',100);self.height(2);self.finish()
        self.assertEqual(self.engine.settlement('short').current_eligible_units,20)
        self.assertEqual(self.engine.settlement('invoice').current_eligible_units,0)
        self.assertEqual(ConfirmationPolicy().confirmations,24)

    def test_depth_loss_with_surviving_receipt_block_reverses_once_and_can_restore(self):
        self.receipts.observe('a',100);self.height(6);self.finish()
        with self.receipts.db._atomic(write=False) as db:high=db.execute('SELECT max(sequence) FROM wallet_audit').fetchone()[0]
        self.height(5)
        self.assertIsNone(self.engine.settlement('invoice').current_eligible_units)
        self.finish();self.assertEqual(self.engine.settlement('invoice').current_eligible_units,0)
        self.assertEqual(self.receipts.provider.block_hash(1),'2'*64)
        with self.receipts.db._atomic(write=False) as db:self.assertEqual(high,db.execute('SELECT max(sequence) FROM wallet_audit').fetchone()[0])
        self.finish();self.assertEqual(len(self.effects()),2)
        self.assertEqual(self.monitor.get('invoice').state,InvoiceState.REORGANIZED)
        self.assertEqual(self.monitor.totals('invoice').known_observed,100)
        self.height(6);self.finish()
        self.assertEqual([json.loads(row[1])['delta_base_units'] for row in self.effects()],['100','-100','100'])

    def test_conflict_removes_eligibility_but_never_erases_receipt_journal(self):
        self.receipts.observe('a',100);self.height(6);self.finish()
        self.receipts.observe('a',100,status='CONFLICTED');self.finish()
        value=self.engine.totals('invoice')
        self.assertEqual((value.known_observed,value.sdk_accounted,value.current_confirmed,value.settled),(100,100,0,0))
        self.assertEqual(len(self.effects()),2)

    def test_incomplete_source_holds_known_projection_without_inventing_zero_or_reversal(self):
        self.receipts.observe('a',100);self.height(6);self.finish()
        self.receipts.ready=False;self.assertFalse(self.engine.step()['complete'])
        value=self.engine.settlement('invoice')
        self.assertEqual(value.known_eligible_units,100);self.assertIsNone(value.current_eligible_units)
        self.assertEqual(len(self.effects()),1)
        self.receipts.ready=True;self.finish();self.assertEqual(self.engine.totals('invoice').settled,100)

    def test_settlement_event_failure_rolls_back_projection_effect_and_work_acknowledgement(self):
        self.receipts.observe('a',100);self.height(5);self.finish();self.height(6)
        with patch.object(self.monitor.lifecycle,'_event',side_effect=RuntimeError('interrupted settlement event')):
            with self.assertRaises(RuntimeError):self.engine.step()
        self.assertFalse(self.effects())
        self.assertEqual(self.engine.settlement('invoice').known_eligible_units,0)
        self.finish();self.assertEqual(len(self.effects()),1)

    def test_schema19_atomic_upgrade_preserves_receipts_and_seeds_bounded_work(self):
        self.receipts.observe('a',100);self.receipts.finish()
        fixture=self.receipts.fixture.fixture;path=fixture.path;fixture.store.close()
        with sqlite3.connect(path) as db:
            for sql in reversed(SQLiteExchangeStore._schema[len(SQLiteExchangeStore._schema_v19):]):
                name=sql.split()[2];db.execute('DROP TABLE '+name);db.execute('DELETE FROM ex_storage_counts WHERE name=?',(name,))
            db.execute('PRAGMA user_version=19')
        import mercatura.exchange.store as module
        with patch.object(module,'MERCHANT_SETTLEMENT_SCHEMA',module.MERCHANT_SETTLEMENT_SCHEMA+('INVALID SQL',)):
            with self.assertRaises(MercaturaError):SQLiteExchangeStore(path)
        with sqlite3.connect(path) as db:
            self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],19)
            self.assertIsNone(db.execute("SELECT 1 FROM sqlite_master WHERE name='m_settlements'").fetchone())
        fixture.store=SQLiteExchangeStore(path);merchants=MerchantStore(fixture.store,fixture.identity)
        self.monitor=MerchantPaymentMonitor(merchants,'b',self.receipts.source);self.engine=MerchantSettlementEngine(self.monitor)
        self.height(6);self.finish(maximum_rows=1)
        self.assertEqual(self.engine.settlement('invoice').current_eligible_units,100)
        self.assertEqual(len(self.monitor.payments('invoice')),1)

    def test_due_queue_and_seed_queries_use_indexes_without_history_materialization(self):
        with self.engine.store._read() as db:
            cases=[('SELECT receipt FROM m_settlements WHERE source=? AND eligible=1 AND required_height>? ORDER BY required_height,receipt LIMIT ?',('source',5,2),'m_settlement_due'),
                   ('SELECT receipt FROM m_settlements WHERE source=? AND eligible=0 AND required_height<=? ORDER BY required_height,receipt LIMIT ?',('source',6,2),'m_settlement_due'),
                   ('SELECT receipt FROM m_settlement_work WHERE source=? ORDER BY receipt LIMIT ?',('source',2),'m_settlement_queue'),
                   ('SELECT receipt FROM m_receipt_projections WHERE source=? AND receipt>? ORDER BY receipt LIMIT ?',('source',0,2),'m_projection_source')]
            for sql,args,index in cases:
                plan=db.execute('EXPLAIN QUERY PLAN '+sql,args).fetchall()
                self.assertTrue(any(index in row[3] for row in plan),plan)
                self.assertFalse(any('TEMP B-TREE' in row[3] for row in plan),plan)

    def test_coinbase_candidate100_and_wallet101_remain_separate(self):
        self.receipts.state.observe_output(OutputObservation(OutPoint('a'*64,0),Amount(100),self.receipts.sequence,'CONFIRMED',1,'2'*64,True,None))
        self.height(100);self.finish()
        self.assertEqual(self.engine.settlement('invoice').current_eligible_units,0)
        with self.engine.store._read() as db:
            evidence=json.loads(db.execute('SELECT evidence FROM m_settlements').fetchone()[0])['policy']
        self.assertTrue(evidence['coinbase_consensus_next_candidate']);self.assertFalse(evidence['coinbase_normal_wallet'])
        self.height(101);self.finish();self.assertEqual(self.engine.totals('invoice').settled,100)

    def test_actual_process_death_inside_settlement_commit_replays_one_effect(self):
        self.receipts.observe('a',100);self.height(5);self.finish();self.height(6)
        pid=os.fork()
        if pid==0:
            self.monitor.lifecycle._event=lambda *args,**kwargs:os._exit(73)
            try:self.finish()
            except BaseException:os._exit(74)
            os._exit(75)
        _,status=os.waitpid(pid,0);self.assertEqual(os.waitstatus_to_exitcode(status),73)
        self.assertFalse(self.effects());self.finish();self.assertEqual(len(self.effects()),1)

    def test_concurrent_controllers_do_not_duplicate_financial_effect(self):
        self.receipts.observe('a',100);self.height(5);self.finish();self.height(6)
        def worker(_):
            try:return self.engine.step()
            except MercaturaError:return None  # Coherent CAS/source race holds are retried.
        with ThreadPoolExecutor(max_workers=2) as pool:list(pool.map(worker,range(2)))
        self.finish();self.assertEqual(len(self.effects()),1)

    def test_exact_settlement_aggregate_can_exceed_single_transaction_maximum(self):
        self.receipts.observe('a',MAX_MONEY);self.receipts.observe('b',MAX_MONEY)
        self.height(6);self.finish()
        self.assertEqual(self.engine.totals('invoice').settled,2*MAX_MONEY)
        self.assertEqual(self.engine.settlement('invoice').to_dict()['known_eligible_base_units'],str(2*MAX_MONEY))
