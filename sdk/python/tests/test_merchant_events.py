# SPDX-License-Identifier: MIT
from pathlib import Path
import json
import os
import tempfile
import unittest
from unittest.mock import patch
from mercatura.events import SQLiteEventStore
from mercatura.events.store import key
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity
from mercatura.merchant import MerchantStore,InvoiceLifecycle,MerchantEventStream,MERCHANT_EVENT_TYPES
from mercatura.network import network_parameters
from mercatura.errors import MercaturaError


class MerchantEventTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.root=Path(self.temp.name);self.root.chmod(0o700)
        self.store=SQLiteExchangeStore(self.root/'merchant.sqlite');self.merchants=MerchantStore(self.store,ExchangeIdentity('source',network_parameters('regtest')))
        for merchant in ('shop','other'):self.merchants.register(merchant,authorize=True)
        self.lifecycle=InvoiceLifecycle(self.merchants,'shop')
        self.events=SQLiteEventStore(self.root/'events.sqlite',MerchantEventStream.identity(self.merchants,'shop'))
        self.stream=MerchantEventStream(self.merchants,'shop',self.events)
    def tearDown(self):self.events.close();self.store.close();self.temp.cleanup()
    def emit(self,index):
        with self.store._atomic() as db:self.lifecycle._event(db,'INVOICE_CREATED','invoice-'+str(index),0,dict(amount_base_units='100'),1000)
    def publish(self):
        for _ in range(30):
            result=self.stream.publish(maximum_rows=2)
            if result['complete']:return
        self.fail('bounded event bridge incomplete')

    def test_original_body_identity_independent_consumers_and_durable_replay(self):
        self.emit(1);self.emit(2);self.publish();self.stream.subscribe('a');self.stream.subscribe('b')
        first=self.stream.read('a');other=self.stream.read('b');self.assertEqual([e.event_id for e in first],[e.event_id for e in other])
        with self.store._read() as db:original=db.execute('SELECT body FROM m_outbox ORDER BY sequence').fetchall()
        self.assertEqual([e.body for e in first],[r[0].encode() for r in original])
        self.stream.acknowledge('a',first[0].sequence)
        self.events.close();self.events=SQLiteEventStore(self.root/'events.sqlite',MerchantEventStream.identity(self.merchants,'shop'));self.stream=MerchantEventStream(self.merchants,'shop',self.events)
        replay=self.stream.read('a');self.assertEqual(len(replay),1);self.assertTrue(replay[0].replay)
        self.assertEqual(len(self.stream.read('b')),2)

    def test_callback_failure_does_not_acknowledge_and_success_replays_same_event(self):
        self.emit(1);self.publish();self.stream.subscribe('callback')
        with self.assertRaises(RuntimeError):self.stream.dispatch_callbacks('callback',lambda event:(_ for _ in ()).throw(RuntimeError('callback interrupted')))
        received=[];self.assertEqual(self.stream.dispatch_callbacks('callback',received.append),1)
        self.assertTrue(received[0].replay);self.assertFalse(self.stream.read('callback'))

    def test_actual_exit_after_event_store_commit_does_not_duplicate_original(self):
        self.emit(1);original=self.events.commit;pid=os.fork()
        if pid==0:
            def interrupted(*args):original(*args);os._exit(73)
            self.events.commit=interrupted
            try:self.stream.publish()
            except BaseException:os._exit(74)
            os._exit(75)
        _,status=os.waitpid(pid,0);self.assertEqual(os.waitstatus_to_exitcode(status),73)
        self.publish();self.stream.subscribe('consumer')
        self.assertEqual(len(self.stream.read('consumer')),1)
        with self.store._read() as db:self.assertEqual(db.execute('SELECT published FROM m_outbox').fetchone()[0],1)

    def test_backpressure_does_not_release_or_skip_source_events(self):
        self.events.close();self.events=SQLiteEventStore(self.root/'events.sqlite',MerchantEventStream.identity(self.merchants,'shop'),maximum_pending=1)
        self.stream=MerchantEventStream(self.merchants,'shop',self.events);self.stream.subscribe('consumer');self.emit(1);self.emit(2)
        with self.assertRaises(MercaturaError):self.stream.publish(maximum_rows=2)
        with self.store._read() as db:self.assertEqual(db.execute('SELECT sum(published) FROM m_outbox').fetchone()[0],0)
        self.stream.publish(maximum_rows=1);event=self.stream.read('consumer')[0];self.stream.acknowledge('consumer',event.sequence)
        self.publish();self.assertEqual(len(self.stream.read('consumer')),1)

    def test_source_prefix_conflict_is_held_instead_of_reset(self):
        self.emit(1);self.publish();revision,state=self.events.snapshot();state['sdk8_outbox_proof']='0'*64;self.events.commit(revision,state,[])
        with self.assertRaises(MercaturaError):self.stream.publish()

    def test_merchant_scope_and_new_stream_replay_preserve_original_ids(self):
        with self.assertRaises(MercaturaError):MerchantEventStream(self.merchants,'other',self.events)
        self.emit(1);self.publish();self.stream.subscribe('old');old=self.stream.read('old')[0]
        with SQLiteEventStore(self.root/'replay.sqlite',MerchantEventStream.identity(self.merchants,'shop')) as restored:
            stream=MerchantEventStream(self.merchants,'shop',restored);stream.publish();stream.subscribe('new')
            current=stream.read('new')[0];self.assertEqual((old.event_id,old.body),(current.event_id,current.body))

    def test_closed_subscription_history_has_no_lifetime_ceiling(self):
        for i in range(1001):
            name='closed-'+str(i);self.events.subscribe(name);self.events.close_subscription(name)
        self.assertEqual(self.events._db.execute('SELECT count(*) FROM subscriptions').fetchone()[0],1001)
        self.events.subscribe('new-active')
        plan=self.events._db.execute('EXPLAIN QUERY PLAN SELECT count(*) FROM subscriptions WHERE active=1').fetchall()
        self.assertTrue(any('subscriptions_active' in row[3] for row in plan))

    def test_active_subscription_cap_also_applies_to_reactivation(self):
        with self.events._lock,self.events._db:
            self.events._db.executemany('INSERT INTO subscriptions VALUES (?,?,?,0,1)',[(str(i),key(0),key(0)) for i in range(1000)])
        with self.assertRaises(MercaturaError):self.events.subscribe('overflow')
        self.events.close_subscription('0');self.events.subscribe('replacement')
        with self.assertRaises(MercaturaError):self.events.subscribe('0')
        self.events.subscribe('1')  # Already active remains idempotent.

    def test_complete_notification_catalog_is_transportable_without_financial_mutation(self):
        for index,kind in enumerate(MERCHANT_EVENT_TYPES):
            with self.store._atomic() as db:self.lifecycle._event(db,kind,'invoice-'+str(index),0,dict(amount_base_units='100'),1000)
        self.publish();self.stream.subscribe('catalog')
        self.assertEqual(tuple(e.event_type for e in self.stream.read('catalog')),MERCHANT_EVENT_TYPES)
        with self.store._read() as db:
            for table in ('m_receipts','m_refunds','m_effects'):self.assertEqual(db.execute('SELECT count(*) FROM '+table).fetchone()[0],0)
