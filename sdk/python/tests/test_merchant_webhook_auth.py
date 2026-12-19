# SPDX-License-Identifier: MIT
from email.message import Message
from pathlib import Path
from dataclasses import replace
import hashlib
import hmac
import json
import struct
import unittest
from unittest.mock import patch
from mercatura.errors import MercaturaError
from mercatura.merchant import WebhookSecret,WebhookRetryPolicy,webhook_frame,webhook_mac,webhook_headers,verify_webhook


class MerchantWebhookAuthenticationTests(unittest.TestCase):
    def setUp(self):self.secret=WebhookSecret(bytes(range(32)));self.body=b'{"event_id":"evt-1","payload":{}}';self.time=1700000000

    def test_reference_vectors_from_standard_hmac_and_openssl(self):
        root=Path(__file__).resolve().parents[3]
        vectors=json.loads((root/'docs/implementation/sdk8/SDK8_WEBHOOK_REFERENCE_VECTORS.json').read_text())
        self.assertEqual(len(vectors['cases']),4)
        for vector in vectors['cases']:
            key=WebhookSecret(bytes.fromhex(vector['secret_hex']));timestamp=int(vector['timestamp_uint64_decimal']);event=vector['event_id_utf8'];body=bytes.fromhex(vector['body_hex'])
            self.assertEqual(webhook_frame(timestamp,event,body).hex(),vector['frame_hex'])
            self.assertEqual(webhook_mac(key,timestamp,event,body),vector['hmac_sha3_384_hex'])

    def test_exact_length_framing_uses_big_endian_and_utf8_bytes(self):
        event='é';body=b'\x00x\xff';timestamp=2**63+5
        expected=b'Mercatura/MerchantWebhook/v1\x00'+struct.pack('>Q',timestamp)+b'\x00\x02'+event.encode()+b'\x00\x00\x00\x03'+body
        self.assertEqual(webhook_frame(timestamp,event,body),expected)

    def test_timestamp_tolerance_is_exactly_three_hundred_seconds(self):
        headers=webhook_headers(self.secret,self.time,'evt-1',self.body)
        for offset in (-300,0,300):self.assertEqual(verify_webhook(self.secret,headers,self.body,now=self.time+offset).event_id,'evt-1')
        for offset in (-301,301):
            with self.assertRaises(MercaturaError):verify_webhook(self.secret,headers,self.body,now=self.time+offset)

    def test_fresh_retry_timestamp_changes_code_and_preserves_original_identity_body(self):
        first=webhook_headers(self.secret,self.time,'evt-1',self.body);second=webhook_headers(self.secret,self.time+15,'evt-1',self.body)
        self.assertEqual(first['X-Mercatura-Event-Id'],second['X-Mercatura-Event-Id'])
        self.assertNotEqual(first['X-Mercatura-Signature'],second['X-Mercatura-Signature'])
        self.assertEqual(verify_webhook(self.secret,second,self.body,now=self.time+15).body,self.body)

    def test_changed_body_identity_timestamp_secret_or_version_rejected(self):
        headers=webhook_headers(self.secret,self.time,'evt-1',self.body)
        changes=[('X-Mercatura-Event-Id','evt-2'),('X-Mercatura-Timestamp',str(self.time+1)),('X-Mercatura-Version','2')]
        for name,value in changes:
            with self.assertRaises(MercaturaError):verify_webhook(self.secret,{**headers,name:value},self.body,now=self.time)
        with self.assertRaises(MercaturaError):verify_webhook(self.secret,headers,self.body+b' ',now=self.time)
        with self.assertRaises(MercaturaError):verify_webhook(WebhookSecret(b'x'*32),headers,self.body,now=self.time)

    def test_constant_time_code_comparison_is_used(self):
        headers=webhook_headers(self.secret,self.time,'evt-1',self.body)
        with patch('mercatura.merchant.webhook_auth.hmac.compare_digest',wraps=hmac.compare_digest) as compare:
            verify_webhook(self.secret,headers,self.body,now=self.time)
            self.assertEqual(compare.call_count,1)

    def test_duplicate_case_variant_authenticated_headers_and_noncanonical_fields_rejected(self):
        headers=webhook_headers(self.secret,self.time,'evt-1',self.body);message=Message()
        for k,v in headers.items():message[k]=v
        message['x-mercatura-event-id']='evt-1'
        with self.assertRaises(MercaturaError):verify_webhook(self.secret,message,self.body,now=self.time)
        for name,value in [('X-Mercatura-Timestamp','0'+str(self.time)),('X-Mercatura-Signature',headers['X-Mercatura-Signature'].upper()),('X-Mercatura-Event-Id','evt\n1')]:
            with self.assertRaises(MercaturaError):verify_webhook(self.secret,{**headers,name:value},self.body,now=self.time)

    def test_secret_and_frame_bounds_are_typed_and_representations_hide_secret(self):
        self.assertNotIn('key=',repr(self.secret))
        for key in (b'x'*31,b'x'*4097,'x'*32,object()):
            with self.assertRaises(MercaturaError):WebhookSecret(key)
        for timestamp,event,body in [(True,'e',b''),(-1,'e',b''),(2**64,'e',b''),(1,'',b''),(1,'x'*65536,b''),(1,'e',b'x'*262145),(1,'e','body')]:
            with self.assertRaises(MercaturaError):webhook_frame(timestamp,event,body)
        self.assertTrue(webhook_frame(2**64-1,'e',b'x'*262144))

    def test_default_retry_schedule_and_qualified_configuration_limits(self):
        policy=WebhookRetryPolicy()
        self.assertEqual((policy.maximum_attempts,policy.delays_seconds),(6,(15,60,300,900,3600)))
        self.assertEqual(WebhookRetryPolicy(maximum_attempts=1,delays_seconds=()).maximum_attempts,1)
        invalid=[dict(maximum_attempts=7),dict(delays_seconds=(0,60,300,900,3600)),dict(delays_seconds=(15,60,30,900,3600)),dict(timeout_seconds=31),dict(maximum_response_bytes=65537),dict(maximum_body_bytes=262145),dict(maximum_attempts=True)]
        for args in invalid:
            with self.assertRaises(MercaturaError):replace(policy,**args)
