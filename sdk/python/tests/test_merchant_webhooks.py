# SPDX-License-Identifier: MIT
import json
import os
import sqlite3
import unittest
from unittest.mock import patch
import test_merchant_events as event_fixture
from mercatura.errors import MercaturaError
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity,StoragePolicy
from mercatura.merchant import (MerchantStore,WebhookSecret,WebhookRetryPolicy,WebhookEndpoint,PinnedWebhookHTTPS,
    WebhookHTTPResult,NotificationSecrets,WebhookDispatcher,WebhookInbox,webhook_headers)


class MerchantWebhookDeliveryTests(unittest.TestCase):
    def setUp(self):
        self.base=event_fixture.MerchantEventTests();self.base.setUp();self.base.emit(1)
        self.secret=WebhookSecret(bytes(range(32)));self.secrets=NotificationSecrets({'hook':self.secret});self.now=1000
        self.endpoint=WebhookEndpoint('https://127.0.0.1:1/hooks',(),('127.0.0.1',))
        WebhookDispatcher.register(self.base.stream,'subscription',self.endpoint,'hook',authorize=True)
        self.dispatcher=WebhookDispatcher(self.base.stream,'subscription',self.secrets,clock=lambda:self.now)
        self.receiver_path=self.base.root/'receiver.sqlite';self.receiver=SQLiteExchangeStore(self.receiver_path)
        self.identity=ExchangeIdentity('receiver',self.base.merchants.identity.network)
        self.merchants=MerchantStore(self.receiver,self.identity)
        for merchant in ('shop','other'):self.merchants.register(merchant,authorize=True)
        self.inbox=WebhookInbox(self.merchants,'shop','source','hook',self.secrets,authorize=True)
    def tearDown(self):self.receiver.close();self.base.tearDown()
    def event(self):
        self.base.publish();self.base.stream.subscribe('fixture');return self.base.stream.read('fixture',limit=1)[0]

    def test_six_total_attempts_exact_schedule_and_exhaustion_survive_restart(self):
        timestamps=[]
        def failed(headers,body,policy):
            timestamps.append(int(headers['X-Mercatura-Timestamp']));return WebhookHTTPResult(500,100,'TLSv1.3')
        with patch.object(self.dispatcher.transport,'post',side_effect=failed) as network:
            for index,delay in enumerate((15,60,300,900,3600,None),1):
                result=self.dispatcher.step()[0];self.assertEqual(result.attempts,index)
                if delay is not None:
                    self.assertEqual(result.next_at,self.now+delay);self.now=result.next_at-1
                    self.assertEqual(self.dispatcher.step()[0].state,'DEFERRED');self.assertEqual(network.call_count,index)
                    self.now+=1
                else:self.assertEqual(result.state,'EXHAUSTED')
            self.assertEqual(network.call_count,6)
        reopened=WebhookDispatcher(self.base.stream,'subscription',self.secrets,clock=lambda:self.now)
        with patch.object(reopened.transport,'post') as network:
            self.assertEqual(reopened.step()[0].state,'EXHAUSTED');network.assert_not_called()
        with self.assertRaises(MercaturaError):reopened.acknowledge_failure()
        reopened.acknowledge_failure(authorize=True)
        self.assertEqual(timestamps,[1000,1015,1075,1375,2275,5875])

    def test_success_retry_has_fresh_authentication_same_identity_and_exact_body(self):
        calls=[]
        def deliver(headers,body,policy):
            calls.append((headers,body));return WebhookHTTPResult(500 if len(calls)==1 else 200,100,'TLSv1.3')
        with patch.object(self.dispatcher.transport,'post',side_effect=deliver):
            self.assertEqual(self.dispatcher.step()[0].state,'RETRY_WAIT');self.now+=15
            self.assertEqual(self.dispatcher.step()[0].state,'ACKED')
        self.assertEqual(calls[0][1],calls[1][1]);self.assertEqual(calls[0][0]['X-Mercatura-Event-Id'],calls[1][0]['X-Mercatura-Event-Id'])
        self.assertNotEqual(calls[0][0]['X-Mercatura-Signature'],calls[1][0]['X-Mercatura-Signature'])

    def test_local_success_before_consumer_ack_reconciles_without_another_http_attempt(self):
        with patch.object(self.dispatcher.transport,'post',return_value=WebhookHTTPResult(200,100,'TLSv1.3')):
            with patch.object(self.base.stream,'acknowledge',side_effect=RuntimeError('interrupted consumer acknowledgement')):
                with self.assertRaises(RuntimeError):self.dispatcher.step()
        reopened=WebhookDispatcher(self.base.stream,'subscription',self.secrets,clock=lambda:self.now)
        with patch.object(reopened.transport,'post') as network:
            self.assertEqual(reopened.step()[0].state,'ACKED');network.assert_not_called()

    def test_actual_process_exit_after_attempt_reservation_consumes_one_slot_and_preserves_original(self):
        pid=os.fork()
        if pid==0:
            self.dispatcher.transport.post=lambda *args,**kwargs:os._exit(73)
            try:self.dispatcher.step()
            except BaseException:os._exit(74)
            os._exit(75)
        _,status=os.waitpid(pid,0);self.assertEqual(os.waitstatus_to_exitcode(status),73)
        self.now=1014
        with patch.object(self.dispatcher.transport,'post',return_value=WebhookHTTPResult(200,100,'TLSv1.3')) as network:
            self.assertEqual(self.dispatcher.step()[0].state,'DEFERRED');self.now=1015
            result=self.dispatcher.step()[0];self.assertEqual((result.state,result.attempts,result.next_at),('DEFERRED',1,1030));network.assert_not_called()
            self.now=1030;result=self.dispatcher.step()[0];self.assertEqual((result.state,result.attempts),('ACKED',2))

    def test_configuration_requires_authority_is_immutable_and_keeps_secrets_out_of_store(self):
        with self.assertRaises(MercaturaError):WebhookDispatcher.register(self.base.stream,'unauthorized',self.endpoint,'hook')
        other=WebhookEndpoint('https://127.0.0.1:2/hooks',(),('127.0.0.1',))
        with self.assertRaises(MercaturaError):WebhookDispatcher.register(self.base.stream,'subscription',other,'hook',authorize=True)
        with self.assertRaises(MercaturaError):WebhookDispatcher(self.base.stream,'subscription',self.secrets,transport=PinnedWebhookHTTPS(other))
        with self.base.store._read() as db:
            values=''.join(r[0] for r in db.execute('SELECT value FROM m_checkpoints'))
        self.assertNotIn(self.secret.key.hex(),values)
        self.assertNotIn(self.secret.key.hex(),repr(self.secrets))

    def test_receiver_pending_replay_ack_and_fresh_retry_dedup_survive_restart(self):
        event=self.event();headers=webhook_headers(self.secret,self.now,event.event_id,event.body)
        first=self.inbox.accept(headers,event.body,now=self.now);self.assertFalse(first.duplicate)
        self.assertEqual(len(self.inbox.pending()),1);self.receiver.close();self.receiver=SQLiteExchangeStore(self.receiver_path)
        self.merchants=MerchantStore(self.receiver,self.identity);self.inbox=WebhookInbox(self.merchants,'shop','source','hook',self.secrets)
        self.assertEqual(self.inbox.pending()[0].body,event.body);self.inbox.acknowledge(first.sequence)
        retry=webhook_headers(self.secret,self.now+15,event.event_id,event.body)
        replay=self.inbox.accept(retry,event.body,now=self.now+15)
        self.assertTrue(replay.duplicate);self.assertTrue(replay.acknowledged);self.assertFalse(self.inbox.pending())

    def test_receiver_rejects_changed_body_cross_merchant_sender_genesis_and_bad_auth(self):
        event=self.event();headers=webhook_headers(self.secret,self.now,event.event_id,event.body)
        self.inbox.accept(headers,event.body,now=self.now)
        data=json.loads(event.body);data['payload']['amount_base_units']='101';changed=json.dumps(data,sort_keys=True,separators=(',',':')).encode()
        with self.assertRaises(MercaturaError):self.inbox.accept(webhook_headers(self.secret,self.now,event.event_id,changed),changed,now=self.now)
        for field,value in [('source_id','other-sender'),('genesis_hash','f'*64),('stream_id','other')]:
            data=json.loads(event.body);data[field]=value;body=json.dumps(data).encode()
            with self.assertRaises(MercaturaError):self.inbox.accept(webhook_headers(self.secret,self.now,event.event_id,body),body,now=self.now)
        data=json.loads(event.body);data['payload']['merchant_id']='other';body=json.dumps(data).encode()
        with self.assertRaises(MercaturaError):self.inbox.accept(webhook_headers(self.secret,self.now,event.event_id,body),body,now=self.now)
        with self.assertRaises(MercaturaError):self.inbox.accept({**headers,'X-Mercatura-Signature':'0'*96},event.body,now=self.now)

    def test_incoming_notifications_cannot_create_financial_records_and_use_indexed_pending_pages(self):
        event=self.event();headers=webhook_headers(self.secret,self.now,event.event_id,event.body);self.inbox.accept(headers,event.body,now=self.now)
        with self.receiver._read() as db:
            for table in ('m_invoices','m_receipts','m_refunds','m_effects'):self.assertEqual(db.execute('SELECT count(*) FROM '+table).fetchone()[0],0)
            plan=db.execute("EXPLAIN QUERY PLAN SELECT sequence FROM m_notification_inbox WHERE instance=? AND merchant=? AND sender=? AND state='PENDING' AND sequence>? ORDER BY sequence LIMIT ?",('receiver','shop','source',0,2)).fetchall()
            self.assertTrue(any('m_notification_pending' in r[3] for r in plan))
        with self.assertRaises(MercaturaError):
            with self.receiver._atomic() as db:db.execute("UPDATE m_notification_inbox SET body=x'00'")

    def test_schema21_transactional_inbox_upgrade_failure_rolls_back_and_retries(self):
        self.receiver.close()
        with sqlite3.connect(self.receiver_path) as db:
            db.execute('DROP TABLE m_notification_inbox');db.execute("DELETE FROM ex_storage_counts WHERE name='m_notification_inbox'");db.execute('PRAGMA user_version=21')
        import mercatura.exchange.store as module
        with patch.object(module,'MERCHANT_NOTIFICATION_SCHEMA',module.MERCHANT_NOTIFICATION_SCHEMA+('INVALID SQL',)):
            with self.assertRaises(MercaturaError):SQLiteExchangeStore(self.receiver_path)
        with sqlite3.connect(self.receiver_path) as db:self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],21)
        self.receiver=SQLiteExchangeStore(self.receiver_path);self.merchants=MerchantStore(self.receiver,self.identity)
        self.inbox=WebhookInbox(self.merchants,'shop','source','hook',self.secrets)
        event=self.event();self.inbox.accept(webhook_headers(self.secret,self.now,event.event_id,event.body),event.body,now=self.now)
        self.assertEqual(len(self.inbox.pending()),1)

    def test_pending_inbox_budget_is_bounded_and_acknowledged_history_is_permanent(self):
        self.receiver.close();self.receiver=SQLiteExchangeStore(self.receiver_path,policy=StoragePolicy(maximum_pending_events=1))
        self.merchants=MerchantStore(self.receiver,self.identity);self.inbox=WebhookInbox(self.merchants,'shop','source','hook',self.secrets)
        first=self.event();record=self.inbox.accept(webhook_headers(self.secret,self.now,first.event_id,first.body),first.body,now=self.now)
        self.base.emit(2);self.base.publish();events=self.base.stream.read('fixture',limit=2);second=events[1]
        with self.assertRaises(MercaturaError):self.inbox.accept(webhook_headers(self.secret,self.now,second.event_id,second.body),second.body,now=self.now)
        self.assertTrue(self.inbox.accept(webhook_headers(self.secret,self.now,first.event_id,first.body),first.body,now=self.now).duplicate)
        self.inbox.acknowledge(record.sequence)
        self.inbox.accept(webhook_headers(self.secret,self.now,second.event_id,second.body),second.body,now=self.now)
        with self.receiver._read() as db:self.assertEqual(db.execute('SELECT count(*) FROM m_notification_inbox').fetchone()[0],2)
