# SPDX-License-Identifier: MIT
"""Controlled loopback signet identity and reconnection acceptance tests."""
from dataclasses import replace
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
import json
import socket
import threading
import unittest
from mercatura.network import network_parameters
from mercatura.rpc import RPCClient,Endpoint,StaticCredentials,Credentials,ConnectionState
from mercatura.errors import MercaturaError


class SignetHandler(BaseHTTPRequestHandler):
    protocol_version='HTTP/1.1'
    challenge=network_parameters('signet').expected_signet_challenge.hex()
    omit=False; unavailable=False; change_on_disconnect=False; applications=0
    def log_message(self,*args):pass
    def handle(self):
        try:super().handle()
        except (ConnectionResetError,BrokenPipeError):pass
    def do_POST(self):
        request=json.loads(self.rfile.read(int(self.headers['Content-Length'])))
        method=request['method']
        if method=='getblockcount' and SignetHandler.change_on_disconnect:
            SignetHandler.change_on_disconnect=False;SignetHandler.challenge='51'
            self.connection.shutdown(socket.SHUT_RDWR);self.connection.close();return
        if method=='getblockchaininfo':
            value=dict(chain='signet',blocks=0,headers=0,initialblockdownload=True)
            if not self.omit:value['signet_challenge']=self.challenge
        elif method=='getblockhash':value=network_parameters('signet').genesis_hash
        elif method=='getnetworkinfo':value=dict(version=10004)
        else:value=0;SignetHandler.applications+=1
        response=dict(jsonrpc='2.0',id=request['id'],result=value)
        if method=='getblockchaininfo' and self.unavailable:
            response=dict(jsonrpc='2.0',id=request['id'],error=dict(code=-32601,message='unavailable'))
        body=json.dumps(response).encode()
        self.send_response(200);self.send_header('Content-Length',str(len(body)));self.end_headers();self.wfile.write(body)


class SignetIdentityTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.server=ThreadingHTTPServer(('127.0.0.1',0),SignetHandler);cls.server.daemon_threads=True
        cls.thread=threading.Thread(target=cls.server.serve_forever,daemon=True);cls.thread.start()
    @classmethod
    def tearDownClass(cls):cls.server.shutdown();cls.server.server_close();cls.thread.join(timeout=2)
    def setUp(self):
        SignetHandler.challenge=network_parameters('signet').expected_signet_challenge.hex()
        SignetHandler.omit=False;SignetHandler.unavailable=False;SignetHandler.change_on_disconnect=False;SignetHandler.applications=0
    def client(self,profile=None):
        return RPCClient(Endpoint(profile or network_parameters('signet'),port=self.server.server_port),StaticCredentials(Credentials('synthetic-user','synthetic-password')))

    def test_correct_default_and_explicit_custom(self):
        with self.client() as client:
            self.assertEqual(client.call('getblockcount'),0)
            self.assertEqual(client.state,ConnectionState.READY)
        SignetHandler.challenge='51'
        profile=replace(network_parameters('signet'),signet_challenge=b'\x51')
        with self.client(profile) as client:self.assertEqual(client.call('getblockcount'),0)

    def test_cross_challenge_rejection(self):
        SignetHandler.challenge='51'
        for profile in (network_parameters('signet'),replace(network_parameters('signet'),signet_challenge=b'\x52')):
            with self.client(profile) as client:
                with self.assertRaises(MercaturaError):client.call('getblockcount')
        self.assertEqual(SignetHandler.applications,0)

    def test_missing_malformed_and_unavailable_fail_closed(self):
        for value in (None,True,123,'','5','gg',' 51','51 ','0'*20002):
            SignetHandler.challenge=value
            with self.client() as client:
                with self.assertRaises(MercaturaError):client.call('getblockcount')
        SignetHandler.omit=True
        with self.client() as client:
            with self.assertRaises(MercaturaError):client.call('getblockcount')
        SignetHandler.omit=False;SignetHandler.unavailable=True
        with self.client() as client:
            with self.assertRaises(MercaturaError):client.call('getblockcount')
        self.assertEqual(SignetHandler.applications,0)

    def test_reconnect_reverifies_expected_challenge(self):
        with self.client() as client:
            client.call('getblockcount')
            SignetHandler.change_on_disconnect=True
            with self.assertRaises(MercaturaError):client.call('getblockcount')
            self.assertEqual(SignetHandler.applications,1)
            self.assertEqual(client.state,ConnectionState.DEGRADED)
