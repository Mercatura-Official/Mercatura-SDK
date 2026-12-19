# SPDX-License-Identifier: MIT
from pathlib import Path
import tempfile
import unittest
from mercatura.addresses import Address
from mercatura.amounts import Amount,MAX_MONEY
from mercatura.blockchain.utxo import OutPoint
from mercatura.errors import WalletError
from mercatura.network import network_parameters
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.provider import ProviderStatus
from mercatura.wallet.storage import WalletStateStore,OutputObservation
from mercatura.wallet.sync import WalletSynchronizer,_save,CURSOR


class AggregateProvider:
    def __init__(self,network):self.network=network;self.height=200;self.tip='1'*64
    def status(self):return ProviderStatus(self.network,self.height,self.tip,True,False,0,10004)


class WalletAggregateTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.network=network_parameters('regtest')
        self.session=WalletSession.create(WalletKind.WATCH_ONLY,self.network)
        self.db=WalletDatabase(Path(self.temp.name)/'wallet.sqlite',identity=self.session.identity)
        self.provider=AggregateProvider(self.network);self.sync=WalletSynchronizer(self.db,self.provider)
        with self.db._atomic() as db:db.execute("UPDATE wallet_sync SET height=200,block_hash=?",(self.provider.tip,))
        addresses=AddressManager(self.db)
        store=WalletStateStore(self.db)
        for i in range(2):
            address=addresses.watch('receive-'+str(i),Address(self.network,2,bytes([i])*32),authorize=True)
            store.observe_output(OutputObservation(OutPoint(str(i+2)*64,0),Amount(MAX_MONEY),address.sequence,'CONFIRMED',1,'3'*64))
        with self.db._atomic() as db:
            db.execute("UPDATE wallet_sync SET state='READY',height=200,block_hash=?,revision=revision+1",(self.provider.tip,))
            _save(db,'__sdk6_bootstrap',dict(address_after=0,address_target=0,output_after=0,output_target=0,done=True),True)
            _save(db,CURSOR,dict(height=201,block_hash=None,transaction=0,phase='inputs',item=0,owned=False,address_highwater=2),True)
    def tearDown(self):self.db.close();self.session.close();self.temp.cleanup()

    def test_ready_watch_assets_can_exceed_individual_transaction_limit(self):
        snapshot=self.sync.balances()
        self.assertTrue(snapshot.complete_at_anchor)
        self.assertEqual(snapshot.confirmed,2*MAX_MONEY)
        self.assertEqual(snapshot.available,2*MAX_MONEY)
        self.assertFalse(self.session.readiness.private_key_loaded)

    def test_source_anchor_and_recovery_holds_remain_closed(self):
        self.provider.height=199
        self.assertIsNone(self.sync.balances().available)
        self.provider.height=200
        with self.db._atomic() as db:db.execute("UPDATE wallet_sync SET state='RECONCILIATION'")
        self.assertIsNone(self.sync.balances().available)

    def test_protocol_amount_and_counter_integrity_guards_remain(self):
        with self.assertRaises(ValueError):Amount(MAX_MONEY+1)
        with self.assertRaises(ValueError):Amount(1.0)
        with self.db._atomic() as db:db.execute("UPDATE wallet_balance_totals SET reserved_confirmed=?,reserved=?",(str(3*MAX_MONEY),str(3*MAX_MONEY)))
        with self.assertRaises(WalletError):self.sync.balances()
