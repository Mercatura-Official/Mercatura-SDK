# SPDX-License-Identifier: MIT
"""Bounded Core mempool dependency snapshots; synthetic transport only."""
import json
import unittest
from mercatura.errors import MercaturaError,ResourceError
from mercatura.rpc import RPCClient,Endpoint,StaticCredentials,Credentials
from mercatura.rpc.transport import TransportResponse
from mercatura.wallet.provider import CoreBlockchainProvider
from test_wallet_provider import DataTransport


class PoolTransport(DataTransport):
    def __init__(self):super().__init__();self.pool={};self.sequence=1;self.change=False;self.reads=0
    def request(self,payload,credentials,**kwargs):
        req=json.loads(payload)
        if req['method']!='getrawmempool':return super().request(payload,credentials,**kwargs)
        params=req['params']
        if params==[True]:value=self.pool
        else:
            self.reads+=1
            value=dict(txids=list(reversed(self.pool)),mempool_sequence=self.sequence+(1 if self.change and self.reads%2==0 else 0))
        return TransportResponse(200,json.dumps(dict(jsonrpc='2.0',id=req['id'],result=value)).encode())


class MempoolProviderTests(unittest.TestCase):
    def setUp(self):
        self.transport=PoolTransport();self.rpc=RPCClient(Endpoint(self.transport.network),StaticCredentials(Credentials('synthetic','synthetic')),transport=self.transport,maximum_retries=0);self.provider=CoreBlockchainProvider(self.rpc,self.transport.network)
    def tearDown(self):self.rpc.close()
    def test_dependency_order_independent_of_rpc_enumeration(self):
        parent='e'*64;child='1'*64;independent='a'*64
        self.transport.pool={child:dict(depends=[parent]),parent:dict(depends=[]),independent:dict(depends=[])}
        snapshot=self.provider.mempool_snapshot(maximum_transactions=3)
        self.assertEqual(snapshot.transaction_ids,(independent,parent,child));self.assertEqual(len(snapshot.fingerprint),64)
    def test_empty_snapshot_and_configured_capacity(self):
        self.assertEqual(self.provider.mempool_snapshot().transaction_ids,())
        self.transport.pool={'1'*64:dict(depends=[]),'2'*64:dict(depends=[])}
        with self.assertRaises(ResourceError):self.provider.mempool_snapshot(maximum_transactions=1)
    def test_cycle_unknown_parent_and_duplicate_dependency_fail_closed(self):
        a='1'*64;b='2'*64
        for pool in ({a:dict(depends=[b]),b:dict(depends=[a])},{a:dict(depends=[b])},{a:dict(depends=[]),b:dict(depends=[a,a])}):
            self.transport.pool=pool
            with self.assertRaises(MercaturaError):self.provider.mempool_snapshot()
    def test_concurrently_changed_snapshot_cannot_be_reported_complete(self):
        self.transport.change=True
        with self.assertRaises(MercaturaError):self.provider.mempool_snapshot()
