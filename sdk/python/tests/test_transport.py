# SPDX-License-Identifier: MIT
from concurrent.futures import ThreadPoolExecutor
from email.message import Message
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import socket
import threading
import time
import unittest
from unittest.mock import Mock, patch
from mercatura.network import network_parameters
from mercatura.rpc.config import Endpoint, Credentials
from mercatura.rpc.transport import HTTPTransport
from mercatura.errors import MercaturaError, ExecutionState


class Handler(BaseHTTPRequestHandler):
    protocol_version='HTTP/1.1'
    connections=set()
    def log_message(self,*args):pass
    def handle(self):
        try: super().handle()
        except (ConnectionResetError,BrokenPipeError): pass
    def do_POST(self):
        Handler.connections.add(self.client_address)
        body=self.rfile.read(int(self.headers['Content-Length']))
        if body==b'cut':self.connection.shutdown(socket.SHUT_RDWR);self.connection.close();return
        if body==b'slow':time.sleep(.2)
        status=302 if body==b'redirect' else 401 if body==b'auth' else 200
        self.send_response(status)
        if body==b'nolength':self.send_header('Connection','close')
        elif body==b'incomplete':self.send_header('Content-Length','100')
        else:self.send_header('Content-Length',str(len(body)))
        self.end_headers()
        try:self.wfile.write(body);self.wfile.flush()
        except (BrokenPipeError,ConnectionResetError):pass
        if body in (b'nolength',b'incomplete'):self.close_connection=True


class TransportTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.server=ThreadingHTTPServer(('127.0.0.1',0),Handler)
        cls.server.daemon_threads=True
        cls.thread=threading.Thread(target=cls.server.serve_forever,daemon=True);cls.thread.start()
        cls.endpoint=Endpoint(network_parameters('regtest'),port=cls.server.server_port)
        cls.credentials=Credentials('synthetic-user','synthetic-password')

    @classmethod
    def tearDownClass(cls):
        cls.server.shutdown();cls.server.server_close();cls.thread.join(timeout=2)

    def test_connection_reuse_and_cleanup(self):
        Handler.connections.clear()
        with HTTPTransport(self.endpoint) as transport:
            for _ in range(3):self.assertEqual(transport.request(b'hello',self.credentials).body,b'hello')
            self.assertEqual(len(Handler.connections),1)
            self.assertEqual(len(transport._idle),1)
        self.assertFalse(transport._connections)
        with self.assertRaises(MercaturaError):transport.request(b'x',self.credentials)

    def test_http_rejections_and_ambiguity(self):
        with HTTPTransport(self.endpoint) as transport:
            for body,code in ((b'redirect',2009),(b'auth',2002),(b'cut',1005)):
                with self.assertRaises(MercaturaError) as error:transport.request(body,self.credentials)
                self.assertEqual(error.exception.sdk_code,code)
                self.assertEqual(error.exception.execution_state,ExecutionState.REJECTED if body==b'auth' else ExecutionState.AMBIGUOUS)
            with self.assertRaises(MercaturaError):transport.request(b'incomplete',self.credentials)

    def test_response_and_request_limits(self):
        with HTTPTransport(self.endpoint,response_limit=4,request_limit=20) as transport:
            for body in (b'hello',b'nolength'):
                with self.assertRaises(MercaturaError) as error:transport.request(body,self.credentials)
                self.assertEqual(error.exception.sdk_code,9002)
            with self.assertRaises(MercaturaError) as error:transport.request(b'x'*21,self.credentials)
            self.assertEqual(error.exception.execution_state,ExecutionState.NOT_SUBMITTED)

    def test_timeouts_and_cancellation(self):
        with HTTPTransport(self.endpoint,response_timeout=.05,total_timeout=.1) as transport:
            with self.assertRaises(MercaturaError) as error:transport.request(b'slow',self.credentials)
            self.assertIn(error.exception.sdk_code,(1003,1004))
            self.assertEqual(error.exception.execution_state,ExecutionState.AMBIGUOUS)
            cancelled=threading.Event();cancelled.set()
            with self.assertRaises(MercaturaError) as error:transport.request(b'x',self.credentials,cancel=cancelled)
            self.assertEqual(error.exception.execution_state,ExecutionState.NOT_SUBMITTED)
            with self.assertRaises(MercaturaError):transport.request(b'x',self.credentials,deadline=time.monotonic()-1)

    def test_total_deadline_interrupts_buffered_read(self):
        client, peer = socket.socketpair()
        self.addCleanup(client.close)
        self.addCleanup(peer.close)
        response = Mock(status=200, headers=Message(), will_close=False)
        response.getheader.side_effect = response.headers.get
        peer.settimeout(2)
        response.read.side_effect = lambda count: peer.recv(count)
        connection = Mock(sock=client)
        connection.getresponse.return_value = response
        with patch('mercatura.rpc.transport.http.client.HTTPConnection', return_value=connection):
            with HTTPTransport(self.endpoint, total_timeout=.2) as transport:
                with self.assertRaises(MercaturaError) as error:
                    transport.request(b'normal', self.credentials)
                self.assertEqual(error.exception.sdk_code, 1004)
                self.assertEqual(error.exception.execution_state, ExecutionState.AMBIGUOUS)
                self.assertFalse(transport._idle)
        response.read.assert_called_once()

    def test_verification_cannot_replace_the_request_socket(self):
        connection = Mock(sock=Mock())

        def replace_socket(verified, deadline, cancel):
            verified.sock = Mock()

        with patch('mercatura.rpc.transport.http.client.HTTPConnection', return_value=connection):
            with HTTPTransport(self.endpoint) as transport:
                transport.set_connection_verifier(replace_socket)
                with self.assertRaises(MercaturaError) as error:
                    transport.request(b'normal', self.credentials)
                self.assertEqual(error.exception.sdk_code, 1006)
                self.assertEqual(error.exception.execution_state, ExecutionState.NOT_SUBMITTED)
        connection.request.assert_not_called()

    def test_pool_and_concurrency(self):
        with HTTPTransport(self.endpoint,max_connections=2) as transport:
            with ThreadPoolExecutor(max_workers=6) as pool:
                replies=list(pool.map(lambda _:transport.request(b'hello',self.credentials),range(20)))
            self.assertEqual(len(replies),20)
            self.assertLessEqual(len(transport._connections),2)
        with HTTPTransport(self.endpoint,max_connections=1,pool_timeout=.03) as transport:
            transport._active=1
            with self.assertRaises(MercaturaError) as error:transport.request(b'x',self.credentials)
            self.assertEqual(error.exception.sdk_code,1008)
            transport._active=0

    def test_idle_expiry_and_wallet_guard(self):
        with HTTPTransport(self.endpoint,idle_timeout=.01) as transport:
            transport.request(b'x',self.credentials)
            previous=transport._idle[0][0]
            time.sleep(.02)
            transport.request(b'x',self.credentials)
            self.assertNotIn(previous,transport._connections)
        with HTTPTransport(self.endpoint.for_wallet('one')) as transport:
            with self.assertRaises(ValueError):transport.request(b'x',self.credentials,path='/')

    def test_tls_local_private_ca_and_hostname(self):
        from dataclasses import replace
        from pathlib import Path
        import ssl
        import subprocess
        import tempfile
        with tempfile.TemporaryDirectory() as directory:
            cert=Path(directory)/'cert.pem'; key=Path(directory)/'key.pem'
            subprocess.run(['openssl','req','-x509','-newkey','rsa:2048','-nodes','-days','1',
                            '-keyout',str(key),'-out',str(cert),'-subj','/CN=localhost',
                            '-addext','subjectAltName=DNS:localhost'],check=True,
                           stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
            server=ThreadingHTTPServer(('127.0.0.1',0),Handler);server.daemon_threads=True
            context=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER);context.load_cert_chain(cert,key)
            server.socket=context.wrap_socket(server.socket,server_side=True)
            thread=threading.Thread(target=server.serve_forever,daemon=True);thread.start()
            try:
                endpoint=Endpoint(self.endpoint.network,scheme='https',host='localhost',port=server.server_port,ca_file=cert)
                with HTTPTransport(endpoint) as transport:
                    self.assertEqual(transport.request(b'hello',self.credentials).body,b'hello')
                for invalid in (replace(endpoint,ca_file=None),replace(endpoint,host='127.0.0.1')):
                    with HTTPTransport(invalid) as transport:
                        with self.assertRaises(MercaturaError) as error:transport.request(b'hello',self.credentials)
                        self.assertEqual(error.exception.sdk_code,2007)
                        self.assertEqual(error.exception.execution_state,ExecutionState.NOT_SUBMITTED)
            finally:server.shutdown();server.server_close();thread.join(timeout=2)

    def test_cancellation_and_close_after_submission(self):
        for closing in (False,True):
            transport=HTTPTransport(self.endpoint);cancel=threading.Event()
            try:
                with ThreadPoolExecutor(max_workers=1) as pool:
                    future=pool.submit(transport.request,b'slow',self.credentials,cancel=cancel)
                    end=time.monotonic()+2
                    while not transport._active and time.monotonic()<end:time.sleep(.001)
                    time.sleep(.03)
                    if closing:transport.close()
                    else:cancel.set()
                    with self.assertRaises(MercaturaError) as error:future.result(timeout=2)
                    self.assertEqual(error.exception.execution_state,ExecutionState.AMBIGUOUS)
            finally:transport.close()
