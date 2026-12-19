#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Actual HTTPS notification delivery from the preserved regtest merchant outbox."""
import hashlib
import argparse
import http.server
import json
import ssl
import sys
import threading
import time
from sdk8_live_context import ROOT,live_context
from sdk8_core_fixture import durable
sys.path.insert(0,str(ROOT/'sdk/python/tests'))
from test_merchant_webhook_transport import MerchantWebhookTransportTests
from mercatura.events import SQLiteEventStore
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity
from mercatura.merchant import (MerchantStore,MerchantEventStream,WebhookSecret,NotificationSecrets,
    WebhookEndpoint,PinnedWebhookHTTPS,WebhookDispatcher,WebhookInbox)


class Receiver(http.server.BaseHTTPRequestHandler):
    protocol_version='HTTP/1.1'
    def log_message(self,*args):pass
    def do_POST(self):
        length=int(self.headers['Content-Length'])
        if not 0<=length<=262144:raise RuntimeError('fixture payload exceeds qualified maximum')
        body=self.rfile.read(length);record=self.server.inbox.accept(self.headers,body,now=self.server.clock['now'])
        if not record.acknowledged:
            if record.event_id not in self.server.callbacks:self.server.callbacks.append(record.event_id)
            self.server.inbox.acknowledge(record.sequence)
        self.server.requests.append(dict(event_id=record.event_id,duplicate=record.duplicate,
            timestamp=self.headers['X-Mercatura-Timestamp'],authentication=self.headers['X-Mercatura-Signature'],
            body_sha256=hashlib.sha256(body).hexdigest()))
        status=500 if self.server.fail_first and len(self.server.requests)==1 else 200
        self.send_response(status);self.send_header('Content-Length','0');self.end_headers()


def start_receiver(port,inbox,clock,requests,callbacks,*,fail_first):
    server=http.server.ThreadingHTTPServer(('127.0.0.1',port),Receiver)
    tls=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER);tls.load_cert_chain(str(MerchantWebhookTransportTests.cert),str(MerchantWebhookTransportTests.key))
    server.socket=tls.wrap_socket(server.socket,server_side=True)
    server.inbox=inbox;server.clock=clock;server.requests=requests;server.callbacks=callbacks;server.fail_first=fail_first
    thread=threading.Thread(target=lambda:server.serve_forever(poll_interval=.02),daemon=True);thread.start()
    return server,thread


def stop_receiver(server,thread):
    server.shutdown();server.server_close();thread.join(timeout=2)
    if thread.is_alive():raise RuntimeError('owned HTTPS fixture did not stop')


def qualify(run_id='live'):
    if run_id not in ('live','callback-order-qualified'):raise RuntimeError('unknown owned webhook qualification run')
    started=time.monotonic();work=ROOT/'.qualification/sdk8/webhooks'/run_id;work.mkdir(mode=0o700,exist_ok=True)
    checkpoint=work/'checkpoint.json'
    if checkpoint.exists():raise RuntimeError('existing webhook live checkpoint: inspect original delivery/inbox state before rerun; never reset attempt counters')
    state=dict(stage='INITIALIZED',synthetic_regtest=True);durable(checkpoint,state)
    subscription='sdk8-live-https' if run_id=='live' else 'sdk8-live-https-'+run_id
    MerchantWebhookTransportTests.setUpClass()
    requests=[];callbacks=[];clock=dict(now=int(time.time()))
    with live_context() as context:
        height=context.cli('getblockcount')
        identity=ExchangeIdentity('sdk8-webhook-receiver',context.network)
        secrets=NotificationSecrets({'sdk8-notification-fixture':WebhookSecret(bytes(range(32)))})
        receiver_path=work/'receiver.sqlite';receiver_store=SQLiteExchangeStore(receiver_path)
        merchants=MerchantStore(receiver_store,identity);merchants.register('native-shop',authorize=True)
        inbox=WebhookInbox(merchants,'native-shop','sdk8-live','sdk8-notification-fixture',secrets,authorize=True)
        event_path=context.root/'native-merchant-notifications.sqlite'
        with SQLiteEventStore(event_path,MerchantEventStream.identity(context.merchants,'native-shop')) as event_store:
            stream=MerchantEventStream(context.merchants,'native-shop',event_store)
            for _ in range(100):
                if stream.publish(maximum_rows=16)['complete']:break
            else:raise RuntimeError('bounded original event publication incomplete')
            server,thread=start_receiver(0,inbox,clock,requests,callbacks,fail_first=True)
            try:
                port=server.server_port
                endpoint=WebhookEndpoint('https://localhost:'+str(port)+'/merchant-notifications',('127.0.0.1',),('127.0.0.1',))
                tls=ssl.create_default_context(cafile=str(MerchantWebhookTransportTests.cert))
                transport=PinnedWebhookHTTPS(endpoint,tls_context=tls)
                WebhookDispatcher.register(stream,subscription,endpoint,'sdk8-notification-fixture',authorize=True)
                sender=WebhookDispatcher(stream,subscription,secrets,transport=transport,clock=lambda:clock['now'])
                state.update(stage='BEFORE_INITIAL_DELIVERY',url=endpoint.url,port=port,clock=clock['now']);durable(checkpoint,state)
                first=sender.step()[0]
                if first.state!='RETRY_WAIT' or first.attempts!=1 or first.next_at!=clock['now']+15:raise RuntimeError('actual HTTPS failure/backoff inconsistent')
                state.update(stage='FIRST_DELIVERY_RECEIVED_AND_ACKED_REMOTELY',event_id=first.event_id,next_at=first.next_at);durable(checkpoint,state)
            finally:stop_receiver(server,thread)
            # Physical receiver database/server restart and a new sender object.
            receiver_store.close();receiver_store=SQLiteExchangeStore(receiver_path);merchants=MerchantStore(receiver_store,identity)
            inbox=WebhookInbox(merchants,'native-shop','sdk8-live','sdk8-notification-fixture',secrets)
            clock['now']=first.next_at
            server,thread=start_receiver(port,inbox,clock,requests,callbacks,fail_first=False)
            try:
                sender=WebhookDispatcher(stream,subscription,secrets,transport=transport,clock=lambda:clock['now'])
                restored=sender.step()[0]
                if restored.state!='ACKED' or restored.attempts!=2:raise RuntimeError('original retried HTTPS event not acknowledged')
                if (requests[0]['event_id']!=requests[1]['event_id'] or requests[0]['body_sha256']!=requests[1]['body_sha256']
                        or requests[0]['timestamp']==requests[1]['timestamp'] or requests[0]['authentication']==requests[1]['authentication']
                        or requests[1]['duplicate'] is not True or callbacks.count(first.event_id)!=1):raise RuntimeError('fresh authentication/stable body/durable recipient dedup mismatch')
                for _ in range(100):
                    outcomes=sender.step(maximum_events=16)
                    if not outcomes:break
                    if any(o.state!='ACKED' for o in outcomes):raise RuntimeError('live notification stream delivery failed')
                else:raise RuntimeError('bounded live notification drain incomplete')
                before=len(requests)
                if sender.step() or len(requests)!=before:raise RuntimeError('duplicate HTTP send after durable acknowledgement')
                with context.store._read() as db:
                    source_count=db.execute('SELECT count(*) FROM m_outbox WHERE instance=? AND merchant=?',('sdk8-live','native-shop')).fetchone()[0]
                    acknowledged=db.execute("SELECT count(*) FROM m_delivery WHERE instance=? AND merchant=? AND subscription=? AND state='ACKED'",('sdk8-live','native-shop',subscription)).fetchone()[0]
                with receiver_store._read() as db:
                    received=db.execute("SELECT count(*) FROM m_notification_inbox WHERE state='ACKED'").fetchone()[0]
                    for table in ('m_invoices','m_receipts','m_refunds','m_effects'):
                        if db.execute('SELECT count(*) FROM '+table).fetchone()[0]!=0:raise RuntimeError('webhook notification created financial authority/effects')
                if source_count!=acknowledged or received!=source_count or len(callbacks)!=source_count:raise RuntimeError('live notification inventory incomplete')
                if context.cli('getblockcount')!=height:raise RuntimeError('notification gate unexpectedly mined')
                state.update(stage='QUALIFIED',source_events=source_count,acknowledged=acknowledged,https_requests=len(requests),callbacks=len(callbacks),receiver_financial_records=0);durable(checkpoint,state)
                modules=['merchant/events.py','merchant/webhook_auth.py','merchant/webhook_transport.py','merchant/webhooks.py','events/store.py','exchange/store.py','exchange/merchant_schema.py']
                report=dict(schema_version=1,status='PASS',scope='Actual authenticated HTTPS notifications from previously qualified pinned-regtest merchant events; no financial authorization',
                    synthetic_regtest=True,core_version='1.0.4',regtest_height=height,blocks_mined=0,mature_chain_regenerated=False,
                    source_events=source_count,acknowledged_events=acknowledged,https_requests=len(requests),receiver_callbacks=len(callbacks),
                    sender_restart=True,receiver_database_server_restart=True,remote_ack_before_failed_response=True,
                    retry_delay_seconds=15,clock='Trusted injected UTC advance for retry scheduling; no15second wall-clock sleep',
                    fresh_retry_timestamp_mac=True,stable_original_event_body=True,receiver_durable_dedup=True,
                    incoming_financial_records=0,no_post_ack_resubmission=True,certificate_sha256=hashlib.sha256(MerchantWebhookTransportTests.cert.read_bytes()).hexdigest(),
                    private_custody_keys_loaded=False,private_qualification_evidence=str(work.relative_to(ROOT)),
                    notification_callback_precedes_acknowledgement=True,distributed_exactly_once_claimed=False,
                    input_sha256={name:hashlib.sha256((ROOT/'sdk/python/src/mercatura'/name).read_bytes()).hexdigest() for name in modules},
                    seconds=round(time.monotonic()-started,3),owned_servers_after_context='STOPPED')
                durable(ROOT/'docs/implementation/sdk8/SDK8_8_LIVE_QUALIFICATION.json',report)
            finally:stop_receiver(server,thread);receiver_store.close()
    print('PASS:actual pinned-regtest merchant notifications over validated pinnedHTTPS; sender/receiverrestart, freshretryMAC/samebody, durable dedup,0financialeffects,0mining')


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--run-id',default='live');args=parser.parse_args();qualify(args.run_id)
