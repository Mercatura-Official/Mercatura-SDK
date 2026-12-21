# SPDX-License-Identifier: MIT
from pathlib import Path
import tempfile
import json
import unittest
from dataclasses import replace
from mercatura.network import network_parameters
from mercatura.rpc import RPCClient,Endpoint,Credentials,StaticCredentials
from mercatura.rpc.transport import TransportResponse
from mercatura.blockchain.utxo import OutPoint,UTXOState
from mercatura.transactions.models import digest,vector
from mercatura.wallet.provider import CoreBlockchainProvider,ProviderPolicy,BlockCursor,Availability
from mercatura.errors import MercaturaError,CompatibilityError,WalletError,FinancialSafetyError,ResourceError,ValidationError


class DataTransport:
    """Simulated public RPC only; live Core qualification is a separate script."""
    def __init__(self):
        self.network=network_parameters('regtest');self.hashes=[self.network.genesis_hash]+[f'{i:064x}' for i in range(1,4)]
        self.chain=dict(chain='regtest',blocks=3,headers=3,bestblockhash=self.hashes[3],initialblockdownload=False,pruned=False)
        self.version=10004;self.calls=[];self.header_extra={};self.transaction_value=None;self.fail_transaction=False;self.too_many_transactions=False
    def set_connection_verifier(self,value):self.verifier=value
    def close(self):pass
    def request(self,payload,credentials,**kwargs):
        req=json.loads(payload);method=req['method'];params=req['params'];self.calls.append((method,params))
        if method=='getblockchaininfo':value=self.chain
        elif method=='getnetworkinfo':value=dict(version=self.version,subversion='synthetic',protocolversion=70016,networkactive=False,connections=0)
        elif method=='getblockhash':value=self.hashes[params['height'] if type(params) is dict else params[0]]
        elif method=='getbestblockhash':value=self.hashes[-1]
        elif method=='getblockheader':
            block=params['blockhash'] if type(params) is dict else params[0];height=self.hashes.index(block)
            value=dict(hash=block,height=height,confirmations=4-height);value.update(self.header_extra)
            if height>0:value['previousblockhash']=self.hashes[height-1]
        elif method=='gettxout':value=None
        elif method=='getrawtransaction':
            if self.fail_transaction or self.transaction_value is None:
                return TransportResponse(200,json.dumps(dict(jsonrpc='2.0',id=req['id'],error=dict(code=-5,message='synthetic-unavailable'))).encode())
            value=self.transaction_value
        elif method=='getblock':
            height=self.hashes.index(params[0]);value=dict(hash=params[0],height=height,confirmations=4-height,coinbase_tx=dict(coinbase='00'),tx=[self.transaction_value]*(2 if self.too_many_transactions else 1))
            if height>0:value['previousblockhash']=self.hashes[height-1]
        else:raise AssertionError('Unexpected provider RPC')
        return TransportResponse(200,json.dumps(dict(jsonrpc='2.0',id=req['id'],result=value)).encode())


def transaction_fixture():
    script=b'\x52\x20'+bytes(32)
    raw=b'\x02\0\0\0'+b'\x01'+bytes(32)+bytes(4)+b'\0'+bytes.fromhex('ffffffff')+b'\x01'+(123).to_bytes(8,'little')+vector(script)+bytes(4)
    txid=digest(raw)
    return dict(version=2,locktime=0,txid=txid,hash=txid,size=len(raw),vsize=len(raw),weight=len(raw)*4,hex=raw.hex(),vin=[dict(txid='0'*64,vout=0,sequence=4294967295,scriptSig=dict(hex=''))],vout=[dict(n=0,value='1.23',scriptPubKey=dict(hex=script.hex()))])


class WalletProviderTests(unittest.TestCase):
    def setUp(self):
        self.transport=DataTransport();self.network=self.transport.network
        self.rpc=RPCClient(Endpoint(self.network),StaticCredentials(Credentials('synthetic','synthetic')),transport=self.transport,maximum_retries=0)
        self.provider=CoreBlockchainProvider(self.rpc,self.network)
    def tearDown(self):self.rpc.close()

    def test_status_identity_no_financial_or_wallet_authority(self):
        status=self.provider.status();self.assertTrue(status.synchronized);self.assertFalse(status.financially_ready);self.assertTrue(status.can_scan_from(0))
        self.assertEqual(status.core_version,10004);self.assertFalse(status.can_scan_from(1000))
        self.transport.version=10005
        self.assertEqual(self.provider.status().core_version,10005)
        self.transport.version=10006
        with self.assertRaises(CompatibilityError):self.provider.status()
        self.transport.version=10004;self.transport.hashes[0]='f'*64
        with self.assertRaises(CompatibilityError):self.provider.status()

    def test_full_network_binding_and_resource_policy(self):
        with self.assertRaises(CompatibilityError):CoreBlockchainProvider(self.rpc,network_parameters('testnet'))
        with self.assertRaises(CompatibilityError):CoreBlockchainProvider(self.rpc.for_wallet('synthetic'),self.network)
        with self.assertRaises(ResourceError):CoreBlockchainProvider(self.rpc,self.network,policy=ProviderPolicy(maximum_rpc_bytes=4096))
        with self.assertRaises(ValidationError):ProviderPolicy(header_batch=True)
        with self.assertRaises(AttributeError):self.provider.network=network_parameters('testnet')
        self.rpc.endpoint=Endpoint(network_parameters('testnet'))
        with self.assertRaises(CompatibilityError):self.provider.unspent(OutPoint('0'*64,0))

    def test_bounded_header_pagination_and_restart_cursor(self):
        page=self.provider.header_page(limit=2);self.assertEqual(len(page.headers),2);self.assertFalse(page.complete_at_observed_tip)
        cursor=BlockCursor(page.cursor.network,page.cursor.height,page.cursor.block_hash)
        last=self.provider.header_page(cursor,limit=2);self.assertEqual(len(last.headers),1);self.assertTrue(last.complete_at_observed_tip)
        self.assertEqual(last.cursor.height,3);self.assertEqual(self.provider.header_page(last.cursor).headers,())
        with self.assertRaises(ValidationError):self.provider.header_page(limit=129)
        from mercatura.wallet.independent import WalletSession,WalletKind
        from mercatura.wallet.independent_store import WalletDatabase
        from mercatura.wallet.storage import WalletStateStore
        with tempfile.TemporaryDirectory() as directory,WalletSession.create(WalletKind.WATCH_ONLY,self.network) as session:
            path=Path(directory)/'wallet.sqlite'
            with WalletDatabase(path,identity=session.identity) as db:
                WalletStateStore(db).save_checkpoint('headers',dict(height=page.cursor.height,block_hash=page.cursor.block_hash))
            with WalletDatabase(path) as db:
                stored=WalletStateStore(db).checkpoint('headers')['cursor']
                resumed=self.provider.header_page(BlockCursor(db.identity.network,stored['height'],stored['block_hash']))
                self.assertEqual(resumed.cursor,last.cursor)
        with self.assertRaises(CompatibilityError):self.provider.header_page(BlockCursor(network_parameters('testnet'),0,network_parameters('testnet').genesis_hash))

    def test_reorganization_does_not_silently_advance_cursor(self):
        page=self.provider.header_page(limit=2);self.transport.hashes[2]='c'*64
        with self.assertRaises(FinancialSafetyError) as caught:self.provider.header_page(page.cursor)
        self.assertEqual(caught.exception.sdk_code,8016)

    def test_pruning_and_sync_limits_are_explicit(self):
        self.transport.chain.update(pruned=True,pruneheight=2)
        status=self.provider.status();self.assertFalse(status.can_scan_from(1));self.assertTrue(status.can_scan_from(2))
        self.transport.chain['initialblockdownload']=True;self.assertFalse(self.provider.status().can_scan_from(2))
        del self.transport.chain['pruneheight']
        with self.assertRaises(WalletError):self.provider.status()

    def test_unknown_transaction_and_utxo_are_not_absence(self):
        evidence=self.provider.transaction('0'*64);self.assertEqual(evidence.availability,Availability.UNKNOWN)
        previous=self.provider.previous_output(OutPoint('0'*64,0));self.assertEqual(previous.availability,Availability.UNKNOWN)
        utxo=self.provider.unspent(OutPoint('0'*64,0));self.assertEqual(utxo.state,UTXOState.UNKNOWN);self.assertIsNone(utxo.amount)
        self.assertFalse(any('wallet' in method for method,params in self.transport.calls))

    def test_validated_transaction_and_known_invalid_output_index(self):
        self.transport.transaction_value=transaction_fixture();txid=self.transport.transaction_value['txid']
        evidence=self.provider.transaction(txid);self.assertEqual(evidence.availability,Availability.PRESENT)
        previous=self.provider.previous_output(OutPoint(txid,0));self.assertEqual(previous.output.amount.units,123);self.assertEqual(previous.reason,'HISTORICAL_OUTPUT_NOT_UNSPENT_PROOF')
        self.assertEqual(self.provider.previous_output(OutPoint(txid,1)).availability,Availability.ABSENT)
        self.transport.transaction_value['vout'][0]['value']='2.00'
        with self.assertRaises(MercaturaError):self.provider.transaction(txid)

    def test_block_view_lazy_transactions_and_per_block_budget(self):
        self.transport.transaction_value=transaction_fixture();block=self.provider.block(self.transport.hashes[1])
        self.assertEqual(block.transaction_count,1);self.assertEqual(block.transaction(0).outputs[0].amount.units,123)
        self.assertNotIn('hex',repr(block))
        small=CoreBlockchainProvider(self.rpc,self.network,policy=ProviderPolicy(maximum_block_transactions=1));self.transport.too_many_transactions=True
        with self.assertRaises(ResourceError):small.block(self.transport.hashes[1])
        with self.assertRaises(ValidationError):block.transaction(1)
        self.transport.header_extra={'oversized':'x'*1025}
        with self.assertRaises(ResourceError):self.provider.header(self.transport.hashes[1])
