# SPDX-License-Identifier: MIT
"""Independent provider fee estimates reuse SDK4; synthetic read-only RPC only."""
import json
import unittest
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.rpc import RPCClient,Endpoint,StaticCredentials,Credentials
from mercatura.rpc.transport import TransportResponse
from mercatura.wallet.provider import CoreBlockchainProvider
from mercatura.errors import WalletError,MercaturaError
from test_wallet_provider import DataTransport


class FeeTransport(DataTransport):
    def __init__(self):super().__init__();self.estimated=None;self.change_tip=False
    def request(self,payload,credentials,**kwargs):
        req=json.loads(payload);method=req['method']
        if method=='getmempoolinfo':
            value=dict(mempoolminfee='0.01')
            if self.change_tip:self.hashes[-1]='c'*64;self.chain['bestblockhash']=self.hashes[-1]
        elif method=='estimatesmartfee':value=dict(errors=['Insufficient synthetic history']) if self.estimated is None else dict(feerate=self.estimated)
        elif method=='getnetworkinfo':
            response=super().request(payload,credentials,**kwargs);body=json.loads(response.body);body['result']['relayfee']='0.01'
            return TransportResponse(200,json.dumps(body).encode())
        else:return super().request(payload,credentials,**kwargs)
        return TransportResponse(200,json.dumps(dict(jsonrpc='2.0',id=req['id'],result=value)).encode())


class FeeProviderTests(unittest.TestCase):
    def setUp(self):
        self.transport=FeeTransport();self.rpc=RPCClient(Endpoint(self.transport.network),StaticCredentials(Credentials('synthetic','synthetic')),transport=self.transport,maximum_retries=0);self.provider=CoreBlockchainProvider(self.rpc,self.transport.network);self.limits=FeeLimits(Amount(100),FeeRate(1,100))
    def tearDown(self):self.rpc.close()
    def test_unavailable_estimate_has_no_automatic_fallback(self):
        quote=self.provider.fee_quote(5407,4,limits=self.limits);self.assertFalse(quote.available);self.assertIsNone(quote.rate);self.assertIsNone(quote.network_fee)
    def test_estimated_and_explicit_rates_preserve_relay_and_exact_fee_limits(self):
        self.transport.estimated='0.02';quote=self.provider.fee_quote(5407,4,limits=self.limits);self.assertEqual(quote.network_fee.units,11);self.assertEqual(quote.fee_size,5407)
        explicit=self.provider.fee_quote(5407,4,limits=self.limits,rate=FeeRate(1,1000));self.assertEqual(explicit.network_fee.units,6)
        with self.assertRaises(MercaturaError):self.provider.fee_quote(5407,4,limits=self.limits,rate=FeeRate(0,1))
    def test_unsynchronized_or_changed_tip_cannot_supply_qualified_quote(self):
        self.transport.chain['initialblockdownload']=True
        with self.assertRaises(WalletError):self.provider.fee_quote(5407,4,limits=self.limits)
        self.transport.chain['initialblockdownload']=False;self.transport.change_tip=True
        with self.assertRaises(MercaturaError):self.provider.fee_quote(5407,4,limits=self.limits,rate=FeeRate(1,1000))
