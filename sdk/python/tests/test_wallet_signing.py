# SPDX-License-Identifier: MIT
"""Actual native signatures over synthetic trusted-provider contexts, not live Core."""
from dataclasses import replace
from pathlib import Path
from unittest.mock import patch
import os
import tempfile
import unittest
from mercatura.crypto import NativeLibrary
from mercatura.crypto.native import SecretKey
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.addresses import Address,ScriptPubKey
from mercatura.blockchain.utxo import OutPoint,UTXOState,UTXOObservation
from mercatura.network import network_parameters
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.fees import WalletFeePlanner
from mercatura.wallet.storage import WalletStateStore,OutputObservation
from mercatura.wallet.selection import WalletCoinSelector
from mercatura.wallet.provider import ProviderStatus,PreviousOutputEvidence,Availability
from mercatura.wallet.signing import StandardWalletSigner
from mercatura.wallet.sync import CURSOR,_save
from mercatura.transactions.authorization import standard_auth_digest,STANDARD_CONTEXT
from mercatura.transactions.models import SpentOutput
from mercatura.transactions.wire import decode_transaction
from mercatura.errors import WalletError,FinancialSafetyError,ResourceError,MercaturaError
from test_wallet_sync import raw_transaction


class SigningProvider:
    def __init__(self,network):self.network=network;self.height=200;self.tip='a'*64;self.transactions={};self.unknown=False
    def status(self):return ProviderStatus(self.network,self.height,self.tip,True,False,0,10004)
    def unspent(self,point):
        if self.unknown:return UTXOObservation(point,UTXOState.UNKNOWN,self.tip,None,None,None,None)
        output=self.transactions[point.txid].outputs[point.index]
        return UTXOObservation(point,UTXOState.UNSPENT,self.tip,output.amount,101,False,ScriptPubKey(output.script))
    def previous_output(self,point,*,block_hash=None):
        transaction=self.transactions.get(point.txid)
        return PreviousOutputEvidence(Availability.UNKNOWN,None,None,'SYNTHETIC') if transaction is None else PreviousOutputEvidence(Availability.PRESENT,transaction.outputs[point.index],transaction,'SYNTHETIC_FULL_TRANSACTION')


class WalletSigningTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);self.network=network_parameters('regtest');self.wallet=EncryptedWallet.create(Path(self.temp.name)/'wallet.sqlite',self.network,b'fixture-password',native=self.native);self.wallet.unlock(b'fixture-password');self.db=self.wallet.database;addresses=AddressManager(self.db,wallet=self.wallet)
        self.receiving=addresses.allocate('receive');self.fees=WalletFeePlanner(self.wallet);self.change=self.fees.issue_change('change',authorize=True)
        key=self.wallet.import_child_seed('import',bytes(range(32)),authorize=True);self.imported=addresses.allocate_imported('imported-address',key)
        self.provider=SigningProvider(self.network);self.store=WalletStateStore(self.db)
        with self.db._atomic() as db:
            db.execute("UPDATE wallet_sync SET state='READY',height=200,block_hash=?,revision=revision+1 WHERE singleton=1",(self.provider.tip,));_save(db,CURSOR,dict(height=201,block_hash=None,transaction=0,phase='inputs',item=0,owned=False,address_highwater=3),True)
        for i,(record,units) in enumerate(((self.receiving,50000),(self.imported,60000))):
            previous=raw_transaction(OutPoint('e'*64,i),[(units,record.script)],i+3);self.provider.transactions[previous.txid.value]=previous
            self.store.observe_output(OutputObservation(OutPoint(previous.txid.value,0),Amount(units),record.sequence,'CONFIRMED',100,'b'*64))
        with self.db._atomic() as db:db.execute("UPDATE wallet_sync SET state='READY',revision=revision+1 WHERE singleton=1")
        self.selector=WalletCoinSelector(self.db,self.provider);self.signer=StandardWalletSigner(self.wallet,self.provider)
    def tearDown(self):self.wallet.close();self.temp.cleanup()
    def preview(self):
        from mercatura.transactions.models import TransactionOutput
        selection=self.selector.plan(Amount(80000),fee_rate=FeeRate(1,1000),base_size=139,maximum_fee=Amount(1000))
        recipients=tuple(TransactionOutput(Address.parse(self.receiving.address,self.network),Amount(40000)) for _ in range(2))
        return self.fees.preview(selection,recipients,change=self.change,limits=FeeLimits(Amount(1000),FeeRate(1,100)),sequences=(4294967294,4294967295),locktime=45)
    def test_derived_imported_actual_native_signatures_repeated_outputs_and_locked_replay(self):
        preview=self.preview();ticket=self.signer.approve('pay',preview,authorize=True);signed=self.signer.sign('pay',claim=ticket.claim,authorize=True)
        transaction=decode_transaction(signed.raw);self.assertEqual(tuple(item.amount.units for item in transaction.outputs[:2]),(40000,40000));self.assertEqual(signed.encoded_fee,preview.encoded_fee)
        spent=tuple(SpentOutput(row.observation.outpoint,row.observation.amount,self.provider.transactions[row.observation.outpoint.txid].outputs[0].script) for row in preview.selection.outputs)
        for index,row in enumerate(preview.selection.outputs):
            with self.signer._owned_key(row.observation.address_sequence,spent[index].script) as (_,public):
                self.assertTrue(public.verify(standard_auth_digest(self.native,self.network,transaction,spent,index),transaction.inputs[index].witness[0],context=STANDARD_CONTEXT))
        with self.assertRaises(WalletError):self.signer.sign('pay',claim=ticket.claim,authorize=True)
        self.wallet.lock();self.assertEqual(self.signer.evidence('pay',claim=ticket.claim).raw,signed.raw)
    def test_missing_approval_and_changed_preview_create_no_operation(self):
        preview=self.preview()
        with self.assertRaises(FinancialSafetyError):self.signer.approve('pay',preview)
        with self.assertRaises(FinancialSafetyError):self.signer.approve('pay',replace(preview,encoded_fee=Amount(1)),authorize=True)
        self.assertIsNone(self.store.operation('pay'))
    def test_unknown_previous_output_stops_before_signing_claim(self):
        ticket=self.signer.approve('pay',self.preview(),authorize=True);self.provider.unknown=True
        with self.assertRaises(WalletError):self.signer.sign('pay',claim=ticket.claim,authorize=True)
        self.assertEqual(self.store.operation('pay').state,'CONSTRUCTED')
        with self.db._atomic(write=False) as db:self.assertEqual(db.execute('SELECT count(*) FROM wallet_signing_claims').fetchone()[0],0)
    def test_signing_failure_retains_one_time_hold_without_retry_or_release(self):
        ticket=self.signer.approve('pay',self.preview(),authorize=True)
        with patch.object(SecretKey,'sign',side_effect=ResourceError(9008)):
            with self.assertRaises(ResourceError):self.signer.sign('pay',claim=ticket.claim,authorize=True)
        self.assertEqual(self.store.operation('pay').state,'EXTERNAL_SIGNING');self.assertIsNone(self.store.signed_evidence('pay'))
        with self.assertRaises(WalletError):self.signer.sign('pay',claim=ticket.claim,authorize=True)
        with self.assertRaises(WalletError):self.selector.cancel_unsigned(ticket,authorize=True)
    def test_concurrent_custody_revocation_quarantines_durable_signed_evidence(self):
        ticket=self.signer.approve('pay',self.preview(),authorize=True);original=SecretKey.sign;count=0
        def change_generation(secret,*args,**kwargs):
            nonlocal count
            result=original(secret,*args,**kwargs);count+=1
            if count==2:
                with self.db._atomic() as db:db.execute('UPDATE encrypted_vault SET generation=generation+1 WHERE singleton=1')
            return result
        with patch.object(SecretKey,'sign',change_generation):
            with self.assertRaises(FinancialSafetyError):self.signer.sign('pay',claim=ticket.claim,authorize=True)
        self.assertEqual(self.store.operation('pay').state,'RECONCILIATION');self.assertIsNotNone(self.store.signed_evidence('pay'))
    def test_locked_wallet_cannot_approve_or_sign(self):
        preview=self.preview();self.wallet.lock()
        with self.assertRaises(WalletError):self.signer.approve('pay',preview,authorize=True)

    def test_declared_previous_transaction_cannot_replace_raw_hash_evidence(self):
        ticket=self.signer.approve('pay',self.preview(),authorize=True)
        key=next(iter(self.provider.transactions));previous=self.provider.transactions[key]
        self.provider.transactions[key]=replace(previous,raw='03000000'+previous.raw[8:])
        with self.assertRaises(FinancialSafetyError):self.signer.sign('pay',claim=ticket.claim,authorize=True)
        self.assertEqual(self.store.operation('pay').state,'CONSTRUCTED')
