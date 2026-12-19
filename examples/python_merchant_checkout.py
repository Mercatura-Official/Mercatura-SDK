#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Injected qualified checkout APIs; default execution is an offline URI demo.

No daemon, private key, signing, submission or financial authorization at import
or default execution. Synthetic regtest destination is a payload example only.
"""
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.network import network_parameters
from mercatura.merchant import (MerchantClient,InvoiceService,PaymentURI,parse_payment_uri,
    InvoicePolicy,WebhookSecret,webhook_headers,verify_webhook)


def create_checkout(client: MerchantClient,service: InvoiceService,invoice_id: str,
                    order_reference: str,amount: Amount,*,scheme: str='STANDARD_PQ',authorize: bool=False):
    """Owner/issuance worker only; reuse original IDs, amount and explicit policy."""
    invoice=client.issuer(service).create(invoice_id,order_reference,amount,scheme=scheme,authorize=authorize)
    return invoice,invoice.payment_request(label=order_reference).text


def monitor_once(client: MerchantClient,source,invoice_id: str):
    """Bounded public worker; current unknown remains unknown, never coerced to0."""
    monitor=client.monitor(source);progress=monitor.step(maximum_rows=32)
    return progress,client.payment_totals(invoice_id),monitor.settlement(invoice_id)


def notifications_once(client: MerchantClient,event_store,consumer: str,callback):
    """Callback must be notification-only and durably idempotent by event_id."""
    events=client.events(event_store);events.subscribe(consumer)
    count=0
    for event in events.read(consumer,limit=8):
        callback(event.event_id,event.body)
        events.acknowledge(consumer,event.sequence);count+=1
    return count


def offline_demo():
    network=network_parameters('regtest');destination=Address(network,3,bytes(range(32)))
    request=PaymentURI(destination,Amount(1250),label='Synthetic order',message='Offline payload example')
    parsed=parse_payment_uri(request.text,network)
    if parsed!=request or InvoicePolicy().required_confirmations!=6:raise RuntimeError('qualified payload contract changed')
    # PUBLIC synthetic notification secret; never deploy this reference value.
    secret=WebhookSecret(bytes(range(32)));body=b'{"notification_only":true}'
    headers=webhook_headers(secret,1700000000,'synthetic-event-1',body)
    verify_webhook(secret,headers,body,now=1700000000)
    return dict(network='regtest',uri=request.text,amount_base_units='1250',merchant_confirmations=6,
        notification_authenticated=True,spending_authorized=False,finality_guaranteed=False)


if __name__=='__main__':
    import json
    print(json.dumps(offline_demo(),sort_keys=True))
