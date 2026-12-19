# SPDX-License-Identifier: MIT
"""Owned loopback TLS integration; no third-party probing or production secrets."""
from dataclasses import replace
import fcntl
import http.server
import os
from pathlib import Path
import ssl
import subprocess
import threading
import time
import unittest
from mercatura.errors import MercaturaError
from mercatura.merchant.webhook_auth import WebhookSecret,WebhookRetryPolicy,webhook_headers,verify_webhook
from mercatura.merchant.webhook_transport import WebhookEndpoint,PinnedWebhookHTTPS


class Handler(http.server.BaseHTTPRequestHandler):
    protocol_version='HTTP/1.1'
    def log_message(self,*args):pass
    def do_POST(self):
        body=self.rfile.read(int(self.headers['Content-Length']))
        verified=verify_webhook(self.server.secret,self.headers,body,now=int(time.time()))
        self.server.received.append((verified.event_id,body))
        if self.server.mode=='redirect':
            self.send_response(302);self.send_header('Location','https://127.0.0.1:1/never-followed');self.send_header('Content-Length','0');self.end_headers()
        elif self.server.mode=='large':
            self.send_response(200);self.send_header('Content-Length','100000');self.end_headers()
            try:self.wfile.write(b'x'*100000)
            except OSError:pass
        elif self.server.mode=='slow':
            self.send_response(200);self.send_header('Content-Length','2');self.end_headers()
            try:
                self.wfile.write(b'x');self.wfile.flush();time.sleep(3);self.wfile.write(b'y')
            except OSError:pass
        else:
            self.send_response(200);self.send_header('Content-Length','0');self.end_headers()


class MerchantWebhookTransportTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        root=Path(__file__).resolve().parents[3]/'.qualification/sdk8/webhooks/tls'
        root.mkdir(mode=0o700,parents=True,exist_ok=True);root.chmod(0o700)
        cls.cert=root/'certificate.pem';cls.key=root/'private-key.pem'
        with (root/'creation.lock').open('a+b') as lock:
            fcntl.flock(lock,fcntl.LOCK_EX)
            valid=cls.cert.exists() and cls.key.exists() and subprocess.run(['openssl','x509','-checkend','600','-noout','-in',str(cls.cert)],capture_output=True).returncode==0
            if not valid:
                subprocess.run(['openssl','req','-x509','-newkey','rsa:2048','-nodes','-days','30','-subj','/CN=localhost',
                    '-addext','subjectAltName=DNS:localhost,IP:127.0.0.1','-keyout',str(cls.key),'-out',str(cls.cert)],capture_output=True,check=True,timeout=30)
                cls.key.chmod(0o600);cls.cert.chmod(0o600)

    def setUp(self):
        self.secret=WebhookSecret(bytes(range(32)));self.body=b'{"event_id":"evt-transport","payload":{}}'
        self.server=http.server.ThreadingHTTPServer(('127.0.0.1',0),Handler)
        context=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER);context.load_cert_chain(str(self.cert),str(self.key))
        self.server.socket=context.wrap_socket(self.server.socket,server_side=True)
        self.server.secret=self.secret;self.server.received=[];self.server.mode='normal'
        self.thread=threading.Thread(target=lambda:self.server.serve_forever(poll_interval=.02),daemon=True);self.thread.start()
        self.endpoint=WebhookEndpoint('https://localhost:'+str(self.server.server_port)+'/hooks',('127.0.0.1',),('127.0.0.1',))
        self.context=ssl.create_default_context(cafile=str(self.cert));self.transport=PinnedWebhookHTTPS(self.endpoint,tls_context=self.context)
        self.headers=webhook_headers(self.secret,int(time.time()),'evt-transport',self.body)
    def tearDown(self):self.server.shutdown();self.server.server_close();self.thread.join(timeout=2);self.assertFalse(self.thread.is_alive())

    def test_actual_https_authenticates_exact_body_with_pinned_ip_and_hostname(self):
        result=self.transport.post(self.headers,self.body,WebhookRetryPolicy())
        self.assertEqual(result.status,200);self.assertIn(result.tls_version,('TLSv1.2','TLSv1.3'))
        self.assertEqual(self.server.received,[('evt-transport',self.body)])
        self.assertLessEqual(result.response_bytes,65536)

    def test_redirect_is_returned_and_never_followed(self):
        self.server.mode='redirect';result=self.transport.post(self.headers,self.body,WebhookRetryPolicy())
        self.assertEqual(result.status,302);self.assertEqual(len(self.server.received),1)

    def test_response_size_and_absolute_deadline_are_bounded(self):
        self.server.mode='large'
        with self.assertRaises(MercaturaError):self.transport.post(self.headers,self.body,WebhookRetryPolicy())
        self.server.mode='slow';start=time.monotonic()
        with self.assertRaises(MercaturaError):self.transport.post(self.headers,self.body,replace(WebhookRetryPolicy(),timeout_seconds=1))
        self.assertLess(time.monotonic()-start,2)

    def test_unknown_ca_wrong_hostname_and_later_tls_verification_disable_rejected(self):
        with self.assertRaises(MercaturaError):PinnedWebhookHTTPS(self.endpoint).post(self.headers,self.body,WebhookRetryPolicy())
        wrong=WebhookEndpoint('https://wrong.example:'+str(self.server.server_port)+'/hooks',('127.0.0.1',),('127.0.0.1',))
        with self.assertRaises(MercaturaError):PinnedWebhookHTTPS(wrong,tls_context=self.context).post(self.headers,self.body,WebhookRetryPolicy())
        self.context.check_hostname=False;self.context.verify_mode=ssl.CERT_NONE
        with self.assertRaises(MercaturaError):self.transport.post(self.headers,self.body,WebhookRetryPolicy())
        self.assertFalse(self.server.received)

    def test_endpoint_policy_blocks_unconfigured_dns_internal_metadata_and_credentials(self):
        for url,pins,private in [('http://localhost',('127.0.0.1',),('127.0.0.1',)),('https://localhost',(),()),
                ('https://127.0.0.1',(),()),('https://169.254.169.254',(),('169.254.169.254',)),
                ('https://user:secret@localhost',('127.0.0.1',),('127.0.0.1',)),('https://localhost:0',('127.0.0.1',),('127.0.0.1',)),
                ('https://localhost/#fragment',('127.0.0.1',),('127.0.0.1',)),('https://127.0.0.1',('127.0.0.2',),('127.0.0.2',))]:
            with self.assertRaises(MercaturaError):WebhookEndpoint(url,pins,private)
        self.assertEqual(WebhookEndpoint('https://example.com',('8.8.8.8',)).pinned_ips,('8.8.8.8',))

    def test_header_injection_and_response_control_header_override_are_rejected(self):
        with self.assertRaises(MercaturaError):self.transport.post({**self.headers,'X-Extra':'bad\r\nHost:other'},self.body,WebhookRetryPolicy())
        with self.assertRaises(MercaturaError):self.transport.post({**self.headers,'Host':'other'},self.body,WebhookRetryPolicy())
        self.assertFalse(self.server.received)
