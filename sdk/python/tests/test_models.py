# SPDX-License-Identifier: MIT
from decimal import Decimal
import json
from pathlib import Path
import unittest
from mercatura.rpc import *
from mercatura.rpc.client import METHODS, READ_ONLY
from mercatura.rpc.models import field_value
from mercatura.errors import MercaturaError, ValidationError, CoreRPCError

ROOT=Path(__file__).resolve().parents[3]
HASH='0'*64


class ModelTests(unittest.TestCase):
    def test_registry_and_classification(self):
        source=json.loads((ROOT/'specifications/CORE_RPC_CATALOGUE.json').read_text())
        self.assertEqual(set(METHODS),{r['candidate_rpc_name'] for r in source['commands'] if not r['hidden']})
        for method in READ_ONLY:self.assertEqual(METHODS[method].execution_class,ExecutionClass.READ_ONLY)
        self.assertEqual(METHODS['sendrawtransaction'].execution_class,ExecutionClass.BROADCAST)
        self.assertEqual(METHODS['getwalletinfo'].wallet_scope,'wallet_required')
        self.assertEqual(METHODS['listwallets'].wallet_scope,'node')

    def test_semantic_permanent_vectors(self):
        vectors=json.loads((ROOT/'test-vectors/rpc-schema-v1.json').read_text())['categories']
        for category,validator in (('hash_identifiers',hash_identifier),('hex_encoding',hex_bytes),('block_heights',lambda v:BlockHashRequest(v)),('outpoint_indexes',lambda v:TxOutRequest(HASH,v))):
            for row in vectors[category]:
                with self.subTest(category=category,value=str(row['value'])[:20]):
                    if row['valid']:validator(row['value'])
                    else:
                        with self.assertRaises(MercaturaError):validator(row['value'])

    def test_missing_null_unknown_and_exact_money(self):
        self.assertIs(field_value({},'x',str,required=False),MISSING)
        self.assertIsNone(field_value({'x':None},'x',str,nullable=True))
        with self.assertRaises(ValidationError):field_value({'x':None},'x',str)
        model=UTXOInfo.from_rpc(dict(bestblock=HASH,confirmations=1,value=Decimal('90071992547409.93'),coinbase=True,scriptPubKey={'hex':'5220'+'11'*32},future={'x':1}))
        self.assertEqual(model.amount.units,9007199254740993)
        self.assertEqual(model.additional_fields['future']['x'],1)
        with self.assertRaises(TypeError):model.additional_fields['future']['x']=2
        self.assertIsNone(UTXOInfo.from_rpc(None))
        with self.assertRaises(ValueError):UTXOInfo.from_rpc(dict(bestblock=HASH,confirmations=1,value=0.1,coinbase=True,scriptPubKey={'hex':''}))

    def test_chain_header_and_wallet_models(self):
        chain=ChainInfo.from_rpc(dict(chain='regtest',blocks=0,headers=0,bestblockhash=HASH,initialblockdownload=True,pruned=False,future=1))
        self.assertEqual(chain.additional_fields['future'],1)
        with self.assertRaises(MercaturaError):ChainInfo.from_rpc({'chain':'regtest'})
        header=BlockHeader.from_rpc(dict(hash=HASH,confirmations=1,height=0))
        self.assertIsNone(header.previous_block_hash)
        with self.assertRaises(MercaturaError):BlockHeader.from_rpc(dict(hash=HASH,confirmations=True,height=0))
        wallet=WalletInfo.from_rpc(dict(walletname='synthetic',walletversion=1,scanning=False))
        self.assertIs(wallet.scanning,False)
        tx=WalletTransaction.from_rpc(dict(txid=HASH,amount=Decimal('-1.23'),fee=Decimal('-0.01'),confirmations=-1))
        self.assertEqual(tx.amount.units,-123);self.assertEqual(tx.fee.units,-1)

    def test_typed_error_mapping_and_capabilities(self):
        class Fake:
            def call(self,method,params):
                if method=='help':return 'getblockhash height\ngetnetworkinfo\n'
                raise CoreRPCError(-32601)
        typed=TypedRPC(Fake())
        self.assertEqual(typed.capability('getblockhash'),Capability.AVAILABLE)
        self.assertEqual(typed.capability('getzmqnotifications'),Capability.UNAVAILABLE)
        self.assertEqual(typed.capability('invented_method'),Capability.UNSUPPORTED)
        with self.assertRaises(MercaturaError) as error:typed.block_hash(BlockHashRequest(0))
        self.assertEqual(error.exception.sdk_code,5005)
        self.assertEqual(error.exception.core_rpc_code,-32601)

    def test_typed_extension_uses_execution_gate(self):
        class Fake:
            def call(self,method,params):
                if method!='getblockhash':raise CoreRPCError(-32601)
                return HASH
        request=BlockHashRequest(0).to_rpc()
        self.assertEqual(TypedRPC(Fake()).execute(TypedCall(request,hash_identifier)),HASH)
        self.assertFalse(METHODS['exportpqseed'].operational)
        self.assertEqual(METHODS['getwalletinfo'].domain,RPCDomain.WALLET)
        with self.assertRaises(MercaturaError):TypedCall(RPCRequest('invented_method'),hash_identifier)

        from mercatura.network import network_parameters
        from mercatura.rpc import RPCClient,Endpoint,StaticCredentials,Credentials
        with RPCClient(Endpoint(network_parameters('regtest')),StaticCredentials(Credentials('synthetic-user','synthetic-password'))) as client:
            with self.assertRaises(MercaturaError):
                TypedRPC(client).execute(TypedCall(RPCRequest('sendrawtransaction',['00']),lambda value:value))
            with self.assertRaises(MercaturaError) as error:client.call('getwalletinfo')
            self.assertEqual(error.exception.sdk_code,6001)
            self.assertFalse(client.transport._connections)
