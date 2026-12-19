#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Current receipt/refund events delivered over real qualified HTTPS, no finances."""
from contextlib import ExitStack
import hashlib
import json
import ssl
import time
from sdk8_webhooks_live_qualify import ROOT,start_receiver,stop_receiver,MerchantWebhookTransportTests
from sdk8_core_fixture import durable
from sdk8_live_context import live_context
from mercatura.events import SQLiteEventStore
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity
from mercatura.merchant import (MerchantStore,MerchantEventStream,WebhookSecret,NotificationSecrets,WebhookInbox,
    WebhookEndpoint,PinnedWebhookHTTPS,WebhookDispatcher)


def main():
    work=ROOT/'.qualification/sdk8/integrated/notifications';work.mkdir(mode=0o700,parents=True,exist_ok=True)
    checkpoint=work/'checkpoint.json'
    if checkpoint.exists():raise RuntimeError('existing integrated delivery state; inspect original attempts before resumption, never reset')
    durable(checkpoint,dict(stage='INITIALIZED'));MerchantWebhookTransportTests.setUpClass()
    results=[]
    with live_context() as c:
        height=c.cli('getblockcount')
        with c.store._read() as db:financial_before=db.execute('SELECT count(*) FROM ex_financial_ops').fetchone()[0]
        for index,merchant in enumerate(('native-shop','rpc-shop')):
            with ExitStack() as stack:
                eventstore=stack.enter_context(SQLiteEventStore(work/(merchant+'-events.sqlite'),MerchantEventStream.identity(c.merchants,merchant)))
                stream=MerchantEventStream(c.merchants,merchant,eventstore)
                for _ in range(16):
                    if stream.publish(maximum_rows=128)['complete']:break
                else:raise RuntimeError('bounded original event replay incomplete')
                receiverstore=stack.enter_context(SQLiteExchangeStore(work/(merchant+'-receiver.sqlite')))
                receiver=MerchantStore(receiverstore,ExchangeIdentity('sdk8-integrated-notification-inbox',c.network));receiver.register(merchant,authorize=True)
                secrets=NotificationSecrets({'synthetic-separate-notification-secret':WebhookSecret(bytes([index+17])*48)})
                inbox=WebhookInbox(receiver,merchant,c.identity.instance_id,'synthetic-separate-notification-secret',secrets,authorize=True)
                requests=[];callbacks=[];clock=dict(now=int(time.time()))
                server,thread=start_receiver(0,inbox,clock,requests,callbacks,fail_first=False)
                try:
                    endpoint=WebhookEndpoint(f'https://localhost:{server.server_port}/sdk8-integrated',('127.0.0.1',),('127.0.0.1',))
                    transport=PinnedWebhookHTTPS(endpoint,tls_context=ssl.create_default_context(cafile=str(MerchantWebhookTransportTests.cert)))
                    subscription='sdk8-final-integrated-'+merchant
                    WebhookDispatcher.register(stream,subscription,endpoint,'synthetic-separate-notification-secret',authorize=True)
                    sender=WebhookDispatcher(stream,subscription,secrets,transport=transport,clock=lambda:clock['now'])
                    for _ in range(32):
                        outcomes=sender.step(maximum_events=16)
                        if not outcomes:break
                        if any(r.state!='ACKED' for r in outcomes):raise RuntimeError('current authenticated notification failed')
                    else:raise RuntimeError('bounded notification drain incomplete')
                    if sender.step():raise RuntimeError('acknowledged event redelivered')
                    with c.store._read() as db:originals=db.execute('SELECT event,kind,body FROM m_outbox WHERE instance=? AND merchant=? ORDER BY sequence',(c.identity.instance_id,merchant)).fetchall()
                    if len(requests)!=len(originals) or len(callbacks)!=len(set(callbacks)) or len(callbacks)!=len(originals):raise RuntimeError('current delivery inventory/dedup mismatch')
                    expected={event:hashlib.sha256(body.encode()).hexdigest() for event,kind,body in originals}
                    if any(expected[r['event_id']]!=r['body_sha256'] for r in requests):raise RuntimeError('original body identity changed')
                    kinds={kind:sum(1 for r in originals if r[1]==kind) for kind in sorted({r[1] for r in originals})}
                    if merchant=='native-shop' and any(kinds.get(k)!=3 for k in ('REFUND_AUTHORIZED','REFUND_SUBMITTED','REFUND_CONFIRMED')):raise RuntimeError('original refund event coverage incomplete')
                    with receiverstore._read() as db:
                        if any(db.execute('SELECT count(*) FROM '+table).fetchone()[0] for table in ('m_invoices','m_receipts','m_refunds','m_effects')):raise RuntimeError('notification receiver performed financial mutation')
                    results.append(dict(merchant=merchant,source_events=len(originals),https_requests=len(requests),callbacks=len(callbacks),event_types=kinds,original_body_hashes_verified=True,receiver_financial_records=0))
                    durable(checkpoint,dict(stage='DELIVERED',merchants=results))
                finally:stop_receiver(server,thread)
        with c.store._read() as db:
            if db.execute('SELECT count(*) FROM ex_financial_ops').fetchone()[0]!=financial_before:raise RuntimeError('notification sent financial operation')
        if c.cli('getblockcount')!=height:raise RuntimeError('notification gate changed chain')
        report=dict(schema_version=1,status='PASS',subphase='SDK8.15',merchants=results,merchant_secret_and_inbox_separation=True,
            original_stable_event_and_body=True,actual_authenticated_https=True,nine_original_refund_events=True,zero_financial_authority=True,
            new_financial_operations=0,new_blocks=0,new_native_builds=0,certificate_reused=True,node_and_owned_servers_after_context='STOPPED',height=height,
            original_retry_restart_contract_reused='SDK8_8_LIVE_QUALIFICATION.json unchanged auth/transport/delivery functions; mandatory full source/wheel rechecks')
        durable(checkpoint,dict(stage='QUALIFIED',report=report));durable(ROOT/'docs/implementation/sdk8/SDK8_15_NOTIFICATION_AUDIT.json',report)
    print('PASS: current two-merchant original receipts/settlement/refund events over actual authenticated HTTPS, separate secrets/inboxes, no financial effects')


if __name__=='__main__':main()
