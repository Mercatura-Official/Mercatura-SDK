# SPDX-License-Identifier: MIT
import json
from pathlib import Path
import unittest
from mercatura.addresses import Address,AddressKind,ScriptPubKey,recognize
from mercatura.network import Network,network_parameters
from mercatura.blockchain.utxo import OutPoint,coinbase_mature,observation_state
from mercatura.errors import MercaturaError


class AddressUTXOTests(unittest.TestCase):
    def test_all_native_roundtrips_and_context(self):
        for network in Network:
            params=network_parameters(network)
            for version in (2,3):
                for program in (bytes(32),bytes(range(32)),bytes([255])*32):
                    address=Address(params,version,program)
                    self.assertEqual(Address.parse(address.text,params),address)
                    self.assertEqual(Address.parse(address.text.upper(),params),address)
                    self.assertEqual(ScriptPubKey(address.script_pub_key).address(params),address)
                    self.assertEqual(address.kind,AddressKind.STANDARD_PQ if version==2 else AddressKind.MERCAWEAVE)
        test=Address(network_parameters('testnet'),2,bytes(32))
        signet=Address(network_parameters('signet'),2,bytes(32))
        self.assertEqual(test.text,signet.text)
        self.assertNotEqual(test.network,signet.network)

    def test_malformed_and_wrong_network(self):
        params=network_parameters('regtest');address=Address(params,2,bytes(32)).text
        for text in ('',address[:-1]+'q' if address[-1]!='q' else address[:-1]+'p',address[:2].upper()+address[2:],address+' ',address+'\x00','x'*91):
            with self.assertRaises(MercaturaError):Address.parse(text,params)
        with self.assertRaises(MercaturaError):Address.parse(address,network_parameters('mainnet'))
        for version,program in ((True,bytes(32)),(1,bytes(32)),(2,bytes(31)),(3,bytes(33))):
            with self.assertRaises(MercaturaError):Address(params,version,program)

    def test_permanent_utxo_primitives(self):
        rows=json.loads((Path(__file__).resolve().parents[3]/'test-vectors/blockchain-v1.json').read_text())['categories']
        for row in rows['coinbase_maturity']:self.assertEqual(coinbase_mature(row['created'],row['candidate']),row['expected'])
        for row in rows['utxo_observations']:self.assertEqual(observation_state(row['found'],spent_evidence=row['spent_evidence']).value,row['expected'])
        for row in rows['authorization_recognition']:self.assertEqual(recognize(row['version'],row['program_bytes']).value,row['expected'])
        self.assertEqual(OutPoint('A'*64,1),OutPoint('a'*64,1))
        for index in (-1,2**32,True):
            with self.assertRaises(MercaturaError):OutPoint('0'*64,index)

    def test_wallet_unknown_locks_and_no_truncation(self):
        from decimal import Decimal
        from mercatura.rpc import Endpoint
        from mercatura.blockchain.utxo import UTXOClient,UTXOState
        params=network_parameters('regtest');address=Address(params,2,bytes(32));txid='1'*64;anchor='2'*64
        row=dict(txid=txid,vout=0,amount=Decimal('1.23'),confirmations=2,scriptPubKey=address.script_pub_key.hex(),spendable=True,solvable=True,safe=True)
        class Node:
            endpoint=Endpoint(params)
            found=True
            confirmations=2
            coinbase=False
            def call(self,method,params=None):
                if method=='getbestblockhash':return anchor
                if method=='gettxout':
                    return dict(bestblock=anchor,confirmations=self.confirmations,value=Decimal('1.23'),coinbase=self.coinbase,scriptPubKey={'hex':address.script_pub_key.hex()}) if self.found else None
                raise AssertionError(method)
        node=Node();node._root=node
        class Wallet:
            endpoint=node.endpoint.for_wallet('fixture')
            _root=node
            rows=[row]
            locked=True
            selected=True
            def call(self,method,params=None):
                if method=='listlockunspent':return [dict(txid=txid,vout=0)] if self.locked else []
                if method=='listunspent':return self.rows if self.selected or params[4]['include_immature_coinbase'] else []
                raise AssertionError(method)
        wallet=Wallet();client=UTXOClient(wallet)
        values=client.wallet_unspent()
        self.assertTrue(values[0].locked);self.assertFalse(values[0].eligible)
        self.assertEqual(client.total(values).units,123)
        node.found=False
        values=client.wallet_unspent()
        self.assertEqual(values[0].observation.state,UTXOState.UNKNOWN)
        with self.assertRaises(MercaturaError):client.total(values)
        wallet.rows=[row,row]
        with self.assertRaises(MercaturaError):client.wallet_unspent(maximum_outputs=1)
        candidates=client.wallet_candidates(maximum_outputs=1)
        self.assertEqual(len(candidates.outputs),1)
        self.assertFalse(candidates.complete)
        wallet.rows=[row,row,row]
        with self.assertRaises(MercaturaError):client.wallet_candidates(maximum_outputs=1)

        wallet.rows=[row];wallet.locked=False;wallet.selected=False
        node.found=True;node.confirmations=100;node.coinbase=True;row['confirmations']=100
        values=client.wallet_unspent(include_immature=True)
        self.assertTrue(values[0].observation.mature)
        self.assertFalse(values[0].wallet_eligible)
        self.assertFalse(values[0].eligible)
