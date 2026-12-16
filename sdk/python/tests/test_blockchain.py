# SPDX-License-Identifier: MIT
from decimal import Decimal
import unittest
from mercatura.blockchain import BlockchainClient, EmissionInfo, HistoricalAvailability
from mercatura.network import network_parameters
from mercatura.rpc import Endpoint, JSONRPCCodec, RPCClient, StaticCredentials, Credentials
from mercatura.errors import MercaturaError

HASH='0'*64
OTHER='1'*64


class Fake:
    endpoint=Endpoint(network_parameters('regtest'))
    def __init__(self):self.changed=False;self.pruned=False
    def call(self,method,params=None):
        if method=='getblockchaininfo':return dict(chain='regtest',blocks=10,headers=10,bestblockhash=HASH,initialblockdownload=False,pruned=self.pruned,pruneheight=5 if self.pruned else None,verificationprogress=Decimal('1'),difficulty=Decimal('1'),chainwork='0'*63+'1')
        if method=='getbestblockhash':return OTHER if self.changed else HASH
        if method=='getblockheader':return dict(hash=params['blockhash'],height=10 if params['blockhash']==HASH else 5,confirmations=1)
        if method=='getblockhash':return HASH if params['height']==10 else OTHER
        raise AssertionError(method)


class BlockchainTests(unittest.TestCase):
    def test_observation_and_availability(self):
        client=BlockchainClient(Fake());state=client.observation()
        self.assertTrue(state.synchronized);self.assertEqual(state.chainwork,1)
        self.assertEqual(client.historical_availability(11)[0],HistoricalAvailability.NOT_DOWNLOADED)
        client.rpc.pruned=True
        self.assertEqual(client.historical_availability(4)[0],HistoricalAvailability.PRUNED)
        self.assertEqual(client.historical_availability(5)[0],HistoricalAvailability.BODY_EXPECTED)

    def test_confirmation_membership_and_range(self):
        client=BlockchainClient(Fake())
        self.assertEqual(client.confirmations(OTHER).confirmations,6)
        self.assertEqual(list(client.iter_block_hashes(5,7)),[(5,OTHER),(6,OTHER)])
        with self.assertRaises(MercaturaError):list(client.iter_block_hashes(0,1001))
        original=client.rpc.call;calls=0
        def changing(method,params=None):
            nonlocal calls
            if method=='getbestblockhash':
                calls+=1
                return HASH if calls==1 else OTHER
            return original(method,params)
        client.rpc.call=changing
        with self.assertRaises(MercaturaError):client.confirmations(OTHER)

    def test_emission_units_and_limits(self):
        info=EmissionInfo.from_rpc(dict(height=0,bestblockhash=HASH,phase='genesis',current={},next={'height':1,'subsidy':2378234}))
        self.assertIsNone(info.current_subsidy);self.assertEqual(info.next_subsidy.units,2378234)
        with self.assertRaises(MercaturaError):EmissionInfo.from_rpc(dict(height=0,bestblockhash=HASH,phase='genesis',current={},next={'height':2,'subsidy':1}))
        with self.assertRaises(ValueError):JSONRPCCodec(response_limit=67108865)
        self.assertEqual(JSONRPCCodec(response_limit=67108865,allow_large_response=True).response_limit,67108865)
        with RPCClient(Fake.endpoint,StaticCredentials(Credentials('u','p')),max_response_bytes=67108865) as rpc:
            self.assertEqual(rpc.codec.response_limit,rpc.transport.response_limit)
