# SPDX-License-Identifier: MIT
"""Actual SQLite/native audit adapters with controlled public-provider readiness.

These are accounting/adapter unit executions, not live Core financial evidence.
"""
from pathlib import Path
from dataclasses import replace
import json
import os
import sqlite3
from unittest.mock import patch
import unittest
import test_merchant_invoices as invoice_fixture
from mercatura.amounts import Amount,MAX_MONEY
from mercatura.blockchain.utxo import OutPoint
from mercatura.errors import MercaturaError
from mercatura.merchant import NativeReceiptSource,MerchantPaymentMonitor,PaymentReader
from mercatura.wallet.storage import WalletStateStore,OutputObservation
from mercatura.wallet.sync import WalletSynchronizer,SyncProgress,CURSOR,_save
from mercatura.exchange import SQLiteExchangeStore
from mercatura.merchant import MerchantStore
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.addresses import AddressManager
from mercatura.merchant import IndependentMerchantIssuer,InvoiceLifecycle


class MerchantPaymentTests(unittest.TestCase):
    def setUp(self):
        self.fixture=invoice_fixture.MerchantInvoiceTests();self.fixture.setUp()
        self.invoice=self.fixture.service.create('invoice','order',Amount(100),authorize=True)
        self.db=self.fixture.wallet.database;self.state=WalletStateStore(self.db)
        self.provider=self.fixture.provider
        self.provider.block_hash=lambda height: '2'*64 if height==1 else self.provider.value.block_hash
        self.sync=WalletSynchronizer(self.db,self.provider);self.ready=True
        self.advance_patch=patch.object(self.sync,'step',side_effect=self.advance);self.advance_patch.start()
        self.source=NativeReceiptSource(self.sync)
        self.monitor=MerchantPaymentMonitor(self.fixture.merchants,'b',self.source)
        self.address=self.fixture.merchants.allocation('b','invoice').address
        self.sequence=self.db.address_lookup(self.address.script_pub_key)[0]
        with self.db._atomic() as db:db.execute('UPDATE wallet_sync SET height=100,block_hash=?',(self.provider.value.block_hash,))
    def tearDown(self):self.advance_patch.stop();self.fixture.tearDown()

    def advance(self):
        with self.db._atomic() as db:
            db.execute('UPDATE wallet_sync SET state=?,height=100,block_hash=?,revision=revision+1',('READY' if self.ready else 'SCANNING',self.provider.value.block_hash))
            _save(db,'__sdk6_bootstrap',dict(done=True),True)
            maximum=db.execute('SELECT coalesce(max(sequence),0) FROM wallet_addresses').fetchone()[0]
            _save(db,CURSOR,dict(height=101,block_hash=None,transaction=0,phase='inputs',item=0,owned=False,address_highwater=maximum),True)
        return SyncProgress('READY' if self.ready else 'SCANNING',100,0,self.ready)

    def observe(self,char,units,*,status='CONFIRMED',sequence=None):
        point=OutPoint(char*64,0)
        height=1 if status in ('CONFIRMED','SPENT') else None
        block='2'*64 if height is not None else None
        value=OutputObservation(point,Amount(units),self.sequence if sequence is None else sequence,status,height,block,False,'f'*64 if status=='SPENT' else None)
        old=self.state.output(point)
        self.state.observe_output(value,expected_version=None if old is None else old.version)
        return point

    def finish(self,maximum_rows=2):
        for _ in range(200):
            result=self.monitor.step(maximum_rows=maximum_rows)
            self.assertLessEqual(result['processed'],4*maximum_rows)
            if result['complete']:return
        self.fail('bounded receipt channels failed to finish')

    def test_multiple_receipts_deduplicate_audit_and_invoice_replay(self):
        self.observe('a',40);self.observe('b',60,status='UNCONFIRMED');self.finish()
        totals=self.monitor.totals('invoice')
        self.assertEqual((totals.known_observed,totals.sdk_accounted,totals.current_confirmed),(100,100,40))
        self.assertIsNone(totals.settled);self.assertIsNone(totals.refunded)
        self.finish()
        self.assertEqual(len(self.monitor.payments('invoice')),2)
        with self.fixture.fixture.store._read() as db:
            self.assertEqual(db.execute("SELECT count(*) FROM m_effects WHERE kind='SDK_RECEIPT_RECORDED'").fetchone()[0],2)
        self.assertEqual(self.monitor.totals('invoice').known_observed,100)

    def test_historical_and_current_aggregates_above_protocol_single_amount_limit(self):
        self.observe('a',MAX_MONEY);self.observe('b',MAX_MONEY,status='SPENT');self.finish()
        totals=self.monitor.totals('invoice')
        self.assertEqual(totals.known_observed,2*MAX_MONEY)
        self.assertEqual(totals.current_confirmed,2*MAX_MONEY)
        self.assertEqual(totals.to_dict()['known_observed_base_units'],str(2*MAX_MONEY))
        self.assertFalse(hasattr(self.source,'wallet'))

    def test_receipt_seen_before_assignment_is_replayed_when_invoice_is_published(self):
        future=self.fixture.allocator.allocate('later','later-order',details=dict(invoice_request=dict(
            wallet_id=self.fixture.issuer.binding.wallet_id,issuer_context=self.fixture.issuer.context,
            amount_base_units='10',scheme='STANDARD_PQ',created_at=None,lifetime_seconds=1800,required_confirmations=6)),authorize=True)
        sequence=self.db.address_lookup(future.address.script_pub_key)[0]
        self.observe('c',10,sequence=sequence);self.finish()
        self.assertIsNone(self.fixture.service.get('later'))
        invoice=self.fixture.service.create('later','later-order',Amount(10),authorize=True)
        self.finish()
        self.assertEqual(self.monitor.totals('later').known_observed,10)
        self.assertEqual(len(self.monitor.payments('later')),1)

    def test_spending_does_not_erase_received_money_and_conflict_removes_confirmation(self):
        self.observe('a',100);self.finish()
        self.observe('a',100,status='SPENT');self.finish()
        self.assertEqual(self.monitor.totals('invoice').current_confirmed,100)
        self.observe('a',100,status='CONFLICTED');self.finish()
        totals=self.monitor.totals('invoice')
        self.assertEqual((totals.known_observed,totals.current_confirmed),(100,0))

    def test_incomplete_source_is_unknown_and_read_only_snapshots_do_not_claim_currentness(self):
        self.observe('a',100);self.finish();self.ready=False
        self.assertFalse(self.monitor.step()['complete'])
        current=self.monitor.totals('invoice');self.assertIsNone(current.current_confirmed)
        snapshot=PaymentReader(self.fixture.merchants,'b').totals('invoice')
        self.assertEqual(snapshot.known_observed,100);self.assertIsNone(snapshot.current_confirmed)
        self.ready=True;self.fixture.wallet.lock();self.finish()
        self.assertEqual(self.monitor.totals('invoice').current_confirmed,100)

    def test_interrupted_batch_rolls_back_receipt_and_replays_original(self):
        self.observe('a',100)
        with patch.object(self.monitor.lifecycle,'_event',side_effect=RuntimeError('interrupted-local-commit')):
            with self.assertRaises(RuntimeError):self.finish()
        self.assertFalse(self.monitor.payments('invoice'))
        self.finish();self.assertEqual(self.monitor.totals('invoice').known_observed,100)
        self.assertEqual(len(self.monitor.payments('invoice')),1)

    def test_untrusted_sources_and_cross_merchant_wallets_rejected(self):
        with self.assertRaises(MercaturaError):MerchantPaymentMonitor(self.fixture.merchants,'b',object())
        with self.assertRaises(MercaturaError):MerchantPaymentMonitor(self.fixture.merchants,'a',self.source)
        self.assertFalse(PaymentReader(self.fixture.merchants,'a').page())

    def test_changed_immutable_output_is_held_without_overwriting_original(self):
        point=self.observe('a',100);self.finish()
        record=self.source.outpoint(point,self.source.snapshot())
        self.observe('a',100,status='UNCONFIRMED')
        with patch.object(self.source,'outpoint',return_value=replace(record,amount=Amount(101))):
            with self.assertRaises(MercaturaError):self.monitor.step()
        self.assertIsNone(self.monitor.totals('invoice').current_confirmed)
        self.assertEqual(self.monitor.payments('invoice')[0]['amount_base_units'],'100')
        self.finish();self.assertEqual(self.monitor.totals('invoice').known_observed,100)

    def test_changed_tip_or_incomplete_batch_cannot_claim_current_totals(self):
        self.observe('a',100);self.finish()
        self.provider.value=replace(self.provider.value,block_hash='3'*64)
        self.assertIsNone(self.monitor.totals('invoice').current_confirmed)
        first=self.source.snapshot
        with patch.object(self.source,'snapshot',side_effect=lambda:replace(first(),revision=first().revision+1)):
            self.assertFalse(self.monitor.totals('invoice').source_current)
        self.finish();self.assertEqual(self.monitor.totals('invoice').current_confirmed,100)

    def test_committed_checkpoint_reopens_and_duplicate_observation_has_one_effect(self):
        self.observe('a',100);self.finish(maximum_rows=1)
        self.fixture.fixture.store.close()
        self.fixture.fixture.store=SQLiteExchangeStore(self.fixture.fixture.path)
        self.fixture.merchants=MerchantStore(self.fixture.fixture.store,self.fixture.fixture.identity)
        self.monitor=MerchantPaymentMonitor(self.fixture.merchants,'b',self.source)
        self.finish(maximum_rows=1)
        self.assertEqual(self.monitor.totals('invoice').known_observed,100)
        with self.fixture.fixture.store._read() as db:
            self.assertEqual(db.execute("SELECT count(*) FROM m_effects WHERE kind='SDK_RECEIPT_RECORDED'").fetchone()[0],1)

    def test_missing_source_prefix_is_not_silently_reset(self):
        self.observe('a',100);self.finish()
        with patch.object(self.source.state,'audit_page',return_value=()):
            with self.assertRaises(MercaturaError):self.monitor.step()
        self.assertIsNone(self.monitor.totals('invoice').current_confirmed)
        self.finish();self.assertEqual(self.monitor.totals('invoice').known_observed,100)

    def test_query_plans_use_per_invoice_and_unknown_source_indexes(self):
        with self.fixture.fixture.store._read() as db:
            queries=[('SELECT sequence FROM m_receipts WHERE instance=? AND merchant=? AND invoice=? AND sequence>? ORDER BY sequence LIMIT ?',('processor','b','invoice',0,2),'m_receipt_invoice'),
                     ('SELECT 1 FROM m_receipt_projections WHERE source=? AND unknown=1 LIMIT 1',(self.source.key,),'m_projection_unknown')]
            for sql,params,index in queries:
                plan=db.execute('EXPLAIN QUERY PLAN '+sql,params).fetchall()
                self.assertTrue(any(index in r[3] for r in plan),plan)
                self.assertFalse(any('TEMP B-TREE' in r[3] for r in plan))

    def test_schema18_atomic_upgrade_preserves_invoice_and_ownership(self):
        path=self.fixture.fixture.path
        self.fixture.fixture.store.close()
        with sqlite3.connect(path) as db:
            for statement in reversed(SQLiteExchangeStore._schema[len(SQLiteExchangeStore._schema_v18):]):
                name=statement.split()[2]
                db.execute('DROP TABLE '+name)
                db.execute('DELETE FROM ex_storage_counts WHERE name=?',(name,))
            db.execute('PRAGMA user_version=18')
        import mercatura.exchange.store as module
        with patch.object(module,'MERCHANT_ACCOUNTING_SCHEMA',module.MERCHANT_ACCOUNTING_SCHEMA+('INVALID SQL',)):
            with self.assertRaises(MercaturaError):SQLiteExchangeStore(path)
        with sqlite3.connect(path) as db:
            self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],18)
            self.assertIsNone(db.execute("SELECT 1 FROM sqlite_master WHERE name='m_totals'").fetchone())
        self.fixture.fixture.store=SQLiteExchangeStore(path)
        self.fixture.merchants=MerchantStore(self.fixture.fixture.store,self.fixture.fixture.identity)
        self.monitor=MerchantPaymentMonitor(self.fixture.merchants,'b',self.source)
        self.assertEqual(self.monitor.get('invoice'),self.invoice)
        self.observe('a',100);self.finish()
        self.assertEqual(self.monitor.totals('invoice').current_confirmed,100)

    def test_invalid_checkpoint_cannot_skip_or_complete_replay(self):
        self.observe('a',100);self.finish()
        store=self.fixture.fixture.store
        with store._atomic() as db:
            row=db.execute('SELECT value FROM m_checkpoints WHERE name=?',(self.monitor.name,)).fetchone()
            value=json.loads(row[0]);value['replay']={'phase':'SKIP_RECEIPTS'}
            db.execute('UPDATE m_checkpoints SET value=? WHERE name=?',(json.dumps(value),self.monitor.name))
        with self.assertRaises(MercaturaError):self.monitor.totals('invoice')
        with self.assertRaises(MercaturaError):self.monitor.step()

    def test_actual_process_exit_inside_payment_transaction_rolls_back_and_replays(self):
        self.observe('a',100)
        pid=os.fork()
        if pid==0:
            def interrupted(*args,**kwargs):os._exit(73)
            self.monitor.lifecycle._event=interrupted
            try:self.finish()
            except BaseException:os._exit(74)
            os._exit(75)
        _,status=os.waitpid(pid,0)
        self.assertEqual(os.waitstatus_to_exitcode(status),73)
        self.assertFalse(self.monitor.payments('invoice'))
        self.finish();self.assertEqual(self.monitor.totals('invoice').known_observed,100)
        self.assertEqual(len(self.monitor.payments('invoice')),1)

    def test_vacuum_preserves_permanent_event_and_receipt_cursors(self):
        self.observe('a',100);self.finish(maximum_rows=1)
        with self.fixture.fixture.store._read() as db:
            sequence=db.execute('SELECT sequence FROM m_receipts').fetchone()[0]
        with sqlite3.connect(self.fixture.fixture.path) as db:
            db.execute('VACUUM')
        self.observe('b',50);self.finish(maximum_rows=1)
        records=self.monitor.payments('invoice')
        self.assertEqual((records[0]['sequence'],len(records)),(sequence,2))
        self.assertEqual(self.monitor.totals('invoice').known_observed,150)

    def test_genuine_watch_only_database_monitors_preassigned_public_invoice(self):
        # The fixture supplies an authorized public invoice/address assignment;
        # creation/issuance in a watch gateway is a separate integration gate.
        root=Path(self.fixture.fixture.temp.name)
        with WalletSession.create(WalletKind.WATCH_ONLY,self.fixture.fixture.network) as session,WalletDatabase(root/'watch.sqlite',identity=session.identity) as watch,SQLiteExchangeStore(root/'watch-merchant.sqlite') as store:
            manager=AddressManager(watch);record=manager.watch('public-watch',self.address,authorize=True)
            merchants=MerchantStore(store,self.fixture.fixture.identity);merchants.register('b',authorize=True)
            issuer=IndependentMerchantIssuer(manager);merchants.bind_wallet('b',issuer.binding,authorize=True)
            with self.assertRaises(MercaturaError):merchants.reserve_allocation('b','public-invoice','public-order',session.identity.wallet_id,authorize=True)
            terms=dict(schema_version=1,invoice_id='public-invoice',merchant_id='b',wallet_id=session.identity.wallet_id,
                order_reference='public-order',genesis_hash=self.invoice.genesis_hash,address=self.address.text,
                address_scheme='STANDARD_PQ',amount_base_units='100',created_at=1000,expires_at=2800,required_confirmations=6)
            lifecycle=InvoiceLifecycle(merchants,'b')
            with store._atomic() as db:
                # Trusted preassigned public metadata fixture, not a bypass API:
                # a monitoring capability cannot issue a new invoice address.
                request=dict(wallet=session.identity.wallet_id,scheme='STANDARD_PQ',details=dict(application=dict(invoice_request=dict(
                    wallet_id=session.identity.wallet_id,amount_base_units='100',scheme='STANDARD_PQ',created_at=1000,lifetime_seconds=1800,required_confirmations=6))))
                db.execute('INSERT INTO m_allocations VALUES (?,?,?,?,?,?,?,?,?,?)',('processor','b','public-invoice','public-order',session.identity.wallet_id,json.dumps(request),'public-watch','0'*32,1000,'READY'))
                db.execute('INSERT INTO m_addresses VALUES (?,?,?,?,?,?,?)',('processor','b','public-invoice',self.invoice.genesis_hash,self.address.script_pub_key.hex(),self.address.text,json.dumps(dict(wallet=session.identity.wallet_id,sequence=record.sequence,record_id=record.record_id))))
                db.execute('INSERT INTO m_invoices(instance,merchant,id,terms,state) VALUES (?,?,?,?,?)',('processor','b','public-invoice',json.dumps(terms),'AWAITING_PAYMENT'))
                lifecycle._event(db,'INVOICE_CREATED','public-invoice',0,{},1000)
            state=WalletStateStore(watch)
            with watch._atomic() as db:db.execute('UPDATE wallet_sync SET height=100,block_hash=?',(self.provider.value.block_hash,))
            state.observe_output(OutputObservation(OutPoint('a'*64,0),Amount(100),record.sequence,'CONFIRMED',1,'2'*64,False,None))
            sync=WalletSynchronizer(watch,self.provider)
            def ready():
                with watch._atomic() as db:
                    db.execute("UPDATE wallet_sync SET state='READY',height=100,block_hash=?,revision=revision+1",(self.provider.value.block_hash,))
                    _save(db,'__sdk6_bootstrap',dict(done=True),True)
                    _save(db,CURSOR,dict(height=101,block_hash=None,transaction=0,phase='inputs',item=0,owned=False,address_highwater=record.sequence),True)
            with patch.object(sync,'step',side_effect=ready):
                monitor=MerchantPaymentMonitor(merchants,'b',NativeReceiptSource(sync))
                for _ in range(30):
                    if monitor.step(maximum_rows=1)['complete']:break
                else:self.fail('watch-only receipt replay incomplete: '+repr(sync.balances()))
                self.assertEqual(monitor.totals('public-invoice').current_confirmed,100)
            self.assertIsNone(watch.vault())
            self.assertEqual(issuer.binding.capabilities,('monitor',))
