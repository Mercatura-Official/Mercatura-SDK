# SPDX-License-Identifier: MIT
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import socket
import threading
import unittest
from mercatura.rpc.client import RPCClient, ConnectionState
from mercatura.rpc import Endpoint, Credentials, StaticCredentials, RPCRequest
from mercatura.network import network_parameters
from mercatura.errors import MercaturaError, ExecutionState


class RPCHandler(BaseHTTPRequestHandler):
    protocol_version='HTTP/1.1'
    chain='regtest';version=10004;failures=0;calls=[];paths=[];bad_response=False;cookie_path=None
    def log_message(self,*args):pass
    def handle(self):
        try:super().handle()
        except (ConnectionResetError,BrokenPipeError):pass
    def do_POST(self):
        request=json.loads(self.rfile.read(int(self.headers['Content-Length'])))
        if RPCHandler.cookie_path is not None:
            RPCHandler.cookie_path.write_text('synthetic-user:rotated-password')
            RPCHandler.cookie_path=None
            self.send_response(401);self.send_header('Content-Length','0');self.end_headers();return
        def result(item):
            method=item['method'];RPCHandler.calls.append(method);RPCHandler.paths.append((method,self.path))
            if method=='getblockchaininfo':value=dict(chain=self.chain,blocks=0,headers=0,initialblockdownload=True)
            elif method=='getnetworkinfo':value=dict(version=self.version)
            elif method=='getblockhash':value=network_parameters('regtest').genesis_hash
            else:value=0
            return dict(jsonrpc='2.0',id=item['id'],result=value)
        if type(request) is list:response=[result(item) for item in request][::-1]
        else:
            if request['method'] in ('getblockcount','ping','sendrawtransaction') and RPCHandler.failures:
                RPCHandler.calls.append(request['method']);RPCHandler.failures-=1
                self.connection.shutdown(socket.SHUT_RDWR);self.connection.close();return
            response=result(request)
            if request['method']=='getblockcount' and self.bad_response:response['id']='wrong'
        body=json.dumps(response).encode()
        self.send_response(200);self.send_header('Content-Length',str(len(body)));self.end_headers();self.wfile.write(body)


class ClientTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.server=ThreadingHTTPServer(('127.0.0.1',0),RPCHandler);cls.server.daemon_threads=True
        cls.thread=threading.Thread(target=cls.server.serve_forever,daemon=True);cls.thread.start()
        cls.endpoint=Endpoint(network_parameters('regtest'),port=cls.server.server_port)
        cls.credentials=StaticCredentials(Credentials('synthetic-user','synthetic-secret'))
    @classmethod
    def tearDownClass(cls):cls.server.shutdown();cls.server.server_close();cls.thread.join(timeout=2)
    def setUp(self):
        RPCHandler.chain='regtest';RPCHandler.version=10004;RPCHandler.failures=0;RPCHandler.calls=[];RPCHandler.paths=[];RPCHandler.bad_response=False

    def test_verification_readiness_and_wallet_sharing(self):
        with RPCClient(self.endpoint,self.credentials) as client:
            self.assertEqual(client.state,ConnectionState.DISCONNECTED)
            self.assertEqual(client.call('getblockcount'),0)
            self.assertEqual(client.state,ConnectionState.READY)
            self.assertFalse(client.synchronized);self.assertFalse(client.financially_ready)
            self.assertEqual(RPCHandler.calls[:3],['getblockchaininfo','getblockhash','getnetworkinfo'])
            wallet=client.for_wallet('test/name');self.assertIs(wallet.transport,client.transport)
            wallet.call('getwalletinfo')
            self.assertIn(('getwalletinfo','/wallet/test%2Fname'),RPCHandler.paths)
            wallet.close();self.assertEqual(client.call('getblockcount'),0)
        self.assertEqual(client.state,ConnectionState.CLOSED)

    def test_mismatch_and_incompatible_version(self):
        for chain,version in (('main',10004),('regtest',10006)):
            RPCHandler.chain=chain;RPCHandler.version=version
            with RPCClient(self.endpoint,self.credentials) as client:
                with self.assertRaises(MercaturaError):client.call('getblockcount')
                self.assertNotIn('getblockcount',RPCHandler.calls)

    def test_maintenance_core_version(self):
        RPCHandler.version=10005
        with RPCClient(self.endpoint,self.credentials) as client:
            self.assertEqual(client.call('getblockcount'),0)

    def test_readonly_retry_and_reverification(self):
        RPCHandler.failures=1
        with RPCClient(self.endpoint,self.credentials) as client:
            self.assertEqual(client.call('getblockcount'),0)
        self.assertEqual(RPCHandler.calls.count('getblockcount'),2)
        self.assertEqual(RPCHandler.calls.count('getnetworkinfo'),2)

    def test_controlled_financial_submission_has_no_retry(self):
        RPCHandler.failures=1
        with RPCClient(self.endpoint,self.credentials) as client:
            with self.assertRaises(MercaturaError) as caught:
                client._controlled_call('sendrawtransaction',['00'])
            self.assertEqual(caught.exception.execution_state,ExecutionState.AMBIGUOUS)
            self.assertTrue(caught.exception.reconciliation_required)
            self.assertFalse(caught.exception.retryable)
        self.assertEqual(RPCHandler.calls.count('sendrawtransaction'),1)

    def test_mutation_unknown_and_batch_safety(self):
        with RPCClient(self.endpoint,self.credentials) as client:
            for method in ('unknown_method','sendrawtransaction','ping'):
                with self.assertRaises(MercaturaError):client.call(method)
            self.assertEqual(RPCHandler.calls,[])
            RPCHandler.failures=1
            with self.assertRaises(MercaturaError) as error:client.call('ping',authorize_mutation=True)
            self.assertEqual(error.exception.execution_state,ExecutionState.AMBIGUOUS)
            self.assertEqual(RPCHandler.calls.count('ping'),1)
            with self.assertRaises(MercaturaError):client.batch([RPCRequest('ping')])
            responses=client.batch([RPCRequest('getblockcount'),RPCRequest('getblockcount')])
            self.assertEqual([r.result for r in responses],[0,0])

    def test_no_protocol_retry_and_cancel(self):
        with RPCClient(self.endpoint,self.credentials) as client:
            RPCHandler.bad_response=True
            with self.assertRaises(MercaturaError):client.call('getblockcount')
            self.assertEqual(RPCHandler.calls.count('getblockcount'),1)
            event=threading.Event();event.set()
            with self.assertRaises(MercaturaError) as error:client.call('getblockcount',cancel=event)
            self.assertEqual(error.exception.execution_state,ExecutionState.NOT_SUBMITTED)

    def test_definitive_cookie_refresh(self):
        from pathlib import Path
        import tempfile
        from mercatura.rpc import CookieCredentials
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'cookie';path.write_text('synthetic-user:old-password');path.chmod(0o600)
            RPCHandler.cookie_path=path
            try:
                with RPCClient(self.endpoint,CookieCredentials(path)) as client:
                    self.assertEqual(client.call('getblockcount'),0)
                    self.assertEqual(client.state,ConnectionState.READY)
            finally:RPCHandler.cookie_path=None

    def test_closed_socket_cannot_reconnect_without_verification(self):
        with RPCClient(self.endpoint,self.credentials) as client:
            client.call('getblockcount')
            connection=client.transport._idle[0][0]
            original=connection.request
            closed=False
            def close_before_send(*args,**kwargs):
                nonlocal closed
                if not closed:
                    closed=True
                    connection.close()
                    RPCHandler.chain='main'
                return original(*args,**kwargs)
            connection.request=close_before_send
            with self.assertRaises(MercaturaError):client.call('getblockcount')
            self.assertEqual(RPCHandler.calls.count('getblockcount'),1)
