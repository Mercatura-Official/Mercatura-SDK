# SPDX-License-Identifier: MIT
"""Durable private controller with actual native signatures/synthetic provider."""
from dataclasses import replace
from pathlib import Path
from unittest.mock import patch
from concurrent.futures import ThreadPoolExecutor
import os,tempfile,unittest
from mercatura.crypto import NativeLibrary
from mercatura.crypto.native import SecretKey
from mercatura.network import network_parameters
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.addresses import Address
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import SpentOutput,TransactionOutput
from mercatura.transactions.group_authorization import verify_grouped
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent import WalletKind
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_addresses import GroupAddressManager
from mercatura.wallet.group_selection import GroupCoinSelector
from mercatura.wallet.group_fees import GroupFeePlanner
from mercatura.wallet.group_signing import GroupWalletSigner
from mercatura.wallet.storage import WalletStateStore,OutputObservation
from mercatura.wallet.sync import CURSOR,_save
from mercatura.errors import MercaturaError,ResourceError
from test_wallet_signing import SigningProvider
from test_wallet_sync import raw_transaction
import test_mercaweave_authorization as authorization_fixture


class GroupSigningTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.network=replace(network_parameters('regtest'),mercaweave_height=0)
        self.native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY']);self.wallet=EncryptedWallet.create(Path(self.temp.name)/'wallet.sqlite',self.network,b'fixture-password',native=self.native,kind=getattr(self,'wallet_kind',WalletKind.PRIVATE));self.wallet.unlock(b'fixture-password')
        self.groups=GroupManager(self.wallet.database,wallet=self.wallet);self.group=self.groups.create('receiving',authorize=True);self.change_group=self.groups.create('change',purpose=1,authorize=True)
        self.addresses=GroupAddressManager(self.groups).page(self.group,limit=2)
        self.planner=GroupFeePlanner(self.groups);self.change=self.planner.issue_change('change-0',self.change_group,authorize=True)
        self.provider=SigningProvider(self.network);self.store=WalletStateStore(self.wallet.database)
        previous=raw_transaction(OutPoint('f'*64,0),[(100000,address.script) for address in self.addresses],1)
        self.provider.transactions={previous.txid.value:previous};self.spent=[]
        for index,address in enumerate(self.addresses):
            point=OutPoint(previous.txid.value,index);self.store.observe_output(OutputObservation(point,Amount(100000),address.record.sequence,'CONFIRMED',100,self.provider.tip));self.spent.append(SpentOutput(point,Amount(100000),address.script))
        self.ready();self.selector=GroupCoinSelector(self.groups,self.provider)
        self.plan=self.selector.plan(Amount(150000),fee_rate=FeeRate(1,1000),base_size=100,maximum_fee=Amount(1000))
        self.preview=self.planner.preview(self.plan,(TransactionOutput(Address(self.network,2,bytes(32)),Amount(150000)),),spent_outputs=tuple(self.spent),change=self.change,limits=FeeLimits(Amount(1000),FeeRate(1,100)))
        self.signer=GroupWalletSigner(self.groups,self.provider)

    def ready(self):
        with self.wallet.database._atomic() as db:
            db.execute("UPDATE wallet_sync SET state='READY',height=200,block_hash=?,revision=revision+1 WHERE singleton=1",(self.provider.tip,))
            maximum=db.execute('SELECT MAX(sequence) FROM wallet_addresses').fetchone()[0]
            _save(db,CURSOR,dict(height=201,block_hash=None,transaction=0,phase='inputs',item=0,owned=False,address_highwater=maximum),True)

    def tearDown(self):self.wallet.close();self.temp.cleanup()

    def test_authorized_signing_local_and_core_verification_locked_evidence(self):
        ticket=self.signer.approve('pay',self.preview,authorize=True)
        signed=self.signer.sign('pay',claim=ticket.claim,authorize=True)
        self.assertEqual(signed.encoded_fee.units,6);self.assertTrue(verify_grouped(self.native,self.preview.prepared,signed.raw))
        core=authorization_fixture.GroupAuthorizationTests.core(self,self.preview.prepared,signed.raw)
        self.assertTrue(core['signatures_valid']);self.assertEqual(self.store.operation('pay').state,'SIGNED')
        self.wallet.lock();self.assertEqual(self.signer.evidence('pay',claim=ticket.claim).raw,signed.raw)
        with self.assertRaises(MercaturaError):self.signer.sign('pay',claim=ticket.claim,authorize=True)

    def test_unknown_remote_context_never_begins_signing(self):
        ticket=self.signer.approve('pay',self.preview,authorize=True);self.provider.unknown=True
        with self.assertRaises(MercaturaError):self.signer.sign('pay',claim=ticket.claim,authorize=True)
        with self.wallet.database._atomic(write=False) as db:self.assertEqual(db.execute('SELECT count(*) FROM wallet_signing_claims').fetchone()[0],0)
        self.assertEqual(self.store.operation('pay').state,'CONSTRUCTED')

    def test_native_failure_retains_one_time_hold_and_no_partial_evidence(self):
        ticket=self.signer.approve('pay',self.preview,authorize=True)
        with patch.object(SecretKey,'sign',side_effect=ResourceError(9008)):
            with self.assertRaises(MercaturaError):self.signer.sign('pay',claim=ticket.claim,authorize=True)
        self.assertEqual(self.store.operation('pay').state,'EXTERNAL_SIGNING');self.assertIsNone(self.store.signed_evidence('pay'))
        with self.assertRaises(MercaturaError):self.signer.sign('pay',claim=ticket.claim,authorize=True)
        with self.assertRaises(MercaturaError):self.selector.cancel_unsigned(ticket,authorize=True)

    def test_missing_authorization_changed_preview_and_lock_do_not_approve(self):
        with self.assertRaises(MercaturaError):self.signer.approve('no',self.preview)
        with self.assertRaises(MercaturaError):self.signer.approve('changed',replace(self.preview,encoded_fee=Amount(1)),authorize=True)
        self.wallet.lock()
        with self.assertRaises(MercaturaError):self.signer.approve('locked',self.preview,authorize=True)
        self.assertIsNone(self.store.operation('changed'));self.assertIsNone(self.store.operation('locked'))

    def test_concurrent_signers_cannot_execute_the_same_claim_twice(self):
        ticket=self.signer.approve('pay',self.preview,authorize=True)
        def sign(_):
            try:return self.signer.sign('pay',claim=ticket.claim,authorize=True)
            except MercaturaError:return None
        with ThreadPoolExecutor(max_workers=2) as workers:results=list(workers.map(sign,range(2)))
        self.assertEqual(sum(value is not None for value in results),1)
        with self.wallet.database._atomic(write=False) as db:self.assertEqual(db.execute('SELECT count(*) FROM wallet_signing_claims').fetchone()[0],1)

    def test_custody_revocation_quarantines_durable_signed_evidence(self):
        ticket=self.signer.approve('pay',self.preview,authorize=True);original=SecretKey.sign
        def revoke(secret,*args,**options):
            signature=original(secret,*args,**options)
            with self.wallet.database._atomic() as db:db.execute('UPDATE encrypted_vault SET generation=generation+1 WHERE singleton=1')
            return signature
        with patch.object(SecretKey,'sign',revoke):
            with self.assertRaises(MercaturaError):self.signer.sign('pay',claim=ticket.claim,authorize=True)
        self.assertEqual(self.store.operation('pay').state,'RECONCILIATION');self.assertIsNotNone(self.store.signed_evidence('pay'))


if __name__=='__main__':unittest.main()
