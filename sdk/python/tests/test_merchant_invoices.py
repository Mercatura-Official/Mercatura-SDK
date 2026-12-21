# SPDX-License-Identifier: MIT
from dataclasses import replace
import os
from pathlib import Path
import subprocess
import sys
import unittest
from unittest.mock import patch
import test_merchant_storage as storage_fixture
from mercatura.amounts import Amount
from mercatura.crypto import NativeLibrary
from mercatura.errors import MercaturaError
from mercatura.exchange import ExchangeIdentity
from mercatura.exchange.settlement import ConfirmationPolicy
from mercatura.merchant import (InvoicePolicy,InvoiceState,InvoiceService,InvoiceReader,InvoiceLifecycle,
    MerchantStore,IndependentMerchantIssuer,MerchantAddressAllocator)
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.provider import ProviderStatus


class InvoiceProvider:
    def __init__(self,network):
        self.network=network;self.value=ProviderStatus(network,100,'1'*64,True,False,0,10004)
    def status(self):return self.value


class MerchantInvoiceTests(unittest.TestCase):
    def setUp(self):
        self.fixture=storage_fixture.MerchantStorageTests();self.fixture.setUp()
        self.native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY'])
        self.wallet_path=Path(self.fixture.temp.name)/'invoice-wallet.sqlite'
        self.wallet=EncryptedWallet.create(self.wallet_path,self.fixture.network,b'synthetic-password',native=self.native)
        self.wallet.unlock(b'synthetic-password')
        self.manager=AddressManager(self.wallet.database,wallet=self.wallet)
        self.issuer=IndependentMerchantIssuer(self.manager)
        self.merchants=self.fixture.merchants;self.merchants.bind_wallet('b',self.issuer.binding,authorize=True)
        self.allocator=MerchantAddressAllocator(self.merchants,'b',self.issuer)
        self.provider=InvoiceProvider(self.fixture.network)
        self.service=InvoiceService(self.allocator,self.provider)
        self.clock=patch('time.time',return_value=1000);self.clock.start()
    def tearDown(self):self.clock.stop();self.wallet.close();self.fixture.tearDown()

    def test_original_terms_idempotency_and_six_vs_twentyfour(self):
        first=self.service.create('invoice','order',Amount(100),authorize=True)
        self.assertEqual((first.created_at,first.expires_at,first.required_confirmations),(1000,2800,6))
        self.assertEqual(first.state,InvoiceState.AWAITING_PAYMENT)
        with patch('time.time',return_value=2000):self.assertEqual(self.service.create('invoice','order',Amount(100),authorize=True),first)
        self.assertEqual(ConfirmationPolicy().confirmations,24)
        self.assertEqual(InvoicePolicy().settlement_policy.confirmations,6)
        self.assertIn('amount=1.00',first.payment_request().text)
        self.assertEqual(len(self.manager.page(limit=10)),1)
        with self.fixture.store._read() as db:self.assertEqual(db.execute('SELECT count(*) FROM m_outbox').fetchone()[0],1)

    def test_conflicting_amount_order_policy_wallet_and_identity_fail(self):
        first=self.service.create('invoice','order',Amount(100),authorize=True)
        for args,kwargs in [(('invoice','order',Amount(101)),{}),(('invoice','other',Amount(100)),{}),
                            (('invoice','order',Amount(100)),{'required_confirmations':24}),
                            (('different','order',Amount(100)),{}),
                            (('invoice','order',Amount(100)),{'lifetime_seconds':10})]:
            with self.assertRaises(MercaturaError) as conflict:self.service.create(*args,**kwargs,authorize=True)
            self.assertEqual(conflict.exception.sdk_code,8018)
        self.assertEqual(self.service.get('invoice'),first)
        with EncryptedWallet.create(Path(self.fixture.temp.name)/'other-wallet',self.fixture.network,b'synthetic-password',native=self.native) as other:
            other.unlock(b'synthetic-password');issuer=IndependentMerchantIssuer(AddressManager(other.database,wallet=other))
            self.merchants.bind_wallet('b',issuer.binding,authorize=True)
            changed=InvoiceService(MerchantAddressAllocator(self.merchants,'b',issuer),self.provider)
            with self.assertRaises(MercaturaError):changed.create('invoice','order',Amount(100),authorize=True)

    def test_expiry_boundary_cancellation_and_permanent_receiving_owner(self):
        first=self.service.create('invoice','order',Amount(1),lifetime_seconds=10,authorize=True)
        self.assertFalse(first.expired_at(1009));self.assertTrue(first.expired_at(1010))
        self.assertEqual(self.service.expire('invoice',now=1009,authorize=True),first)
        expired=self.service.expire('invoice',now=1010,authorize=True)
        self.assertEqual((expired.state,expired.revision),(InvoiceState.EXPIRED,1))
        self.assertEqual(self.service.expire('invoice',now=2000,authorize=True),expired)
        cancelled=self.service.cancel('invoice',authorize=True)
        self.assertEqual((cancelled.state,cancelled.revision),(InvoiceState.CANCELLED,2))
        self.assertEqual(self.service.cancel('invoice',authorize=True),cancelled)
        self.assertEqual(self.merchants.allocation('b','invoice').address,first.address)
        self.assertEqual(self.service.create('invoice','order',Amount(1),lifetime_seconds=10,authorize=True),cancelled)
        with self.fixture.store._read() as db:self.assertEqual(db.execute('SELECT count(*) FROM m_outbox').fetchone()[0],3)

    def test_read_only_watch_access_without_issuer_or_private_keys(self):
        invoice=self.service.create('invoice','order',Amount(1),authorize=True)
        reader=InvoiceReader(self.merchants,'b');self.wallet.lock()
        self.provider.value=replace(self.provider.value,synchronized=False)
        self.assertEqual(reader.get('invoice'),invoice)
        self.assertEqual(self.service.create('invoice','order',Amount(1),authorize=True),invoice)
        self.assertIsNone(InvoiceReader(self.merchants,'a').get('invoice'))
        with self.assertRaises(MercaturaError):self.service.create('new','new',Amount(1),authorize=True)
        self.assertIsNone(self.merchants.allocation('b','new'))
        self.assertFalse(hasattr(reader,'create'));self.assertFalse(hasattr(reader,'cancel'))

    def test_input_validation_before_issuance(self):
        for amount in [Amount(0),1,1.0,True,'1.00']:
            with self.assertRaises(MercaturaError):self.service.create('invoice','order',amount,authorize=True)
        for kwargs in [dict(created_at=True),dict(created_at=-1),dict(created_at=2**63-1),dict(lifetime_seconds=False),dict(lifetime_seconds=0),dict(required_confirmations=0),dict(required_confirmations=True),dict(scheme='UNKNOWN')]:
            with self.assertRaises(MercaturaError):self.service.create('invoice','order',Amount(1),authorize=True,**kwargs)
        with self.assertRaises(MercaturaError):self.service.create('invoice','order',Amount(1))
        self.assertFalse(self.manager.page(limit=10))

    def test_backpressure_retains_original_address_and_creation_clock(self):
        self.fixture.store.policy=replace(self.fixture.store.policy,maximum_pending_events=1)
        self.service.create('first','order1',Amount(1),authorize=True)
        with self.assertRaises(MercaturaError):self.service.create('second','order2',Amount(1),authorize=True)
        self.assertIsNone(self.service.get('second'))
        allocation=self.merchants.allocation('b','second');self.assertEqual(allocation.state,'READY')
        with self.fixture.store._atomic() as db:db.execute('UPDATE m_outbox SET published=1')
        with patch('time.time',return_value=2000):invoice=self.service.create('second','order2',Amount(1),authorize=True)
        self.assertEqual(invoice.address,allocation.address);self.assertEqual(invoice.created_at,1000)
        self.assertEqual(len(self.manager.page(limit=10)),2)

    def test_pages_isolation_expired_creation_and_policy_snapshot(self):
        for name in ['z','a','b']:self.service.create(name,name,Amount(1),created_at=0,lifetime_seconds=1,required_confirmations=12,authorize=True)
        first=self.service.page(limit=2);last=self.service.page(after=first[-1].invoice_id,limit=2)
        self.assertEqual([i.invoice_id for i in first+last],['a','b','z'])
        self.assertTrue(all(i.state==InvoiceState.EXPIRED and i.required_confirmations==12 for i in first+last))
        self.assertFalse(InvoiceReader(self.merchants,'a').page())
        with self.assertRaises(MercaturaError):self.service.page(limit=True)
        self.service.policy=InvoicePolicy(3000,24)
        with self.assertRaises(MercaturaError):self.service.create('a','a',Amount(1),authorize=True)
        self.assertEqual(self.service.get('a'),first[0])

    def test_unknown_mw_activation_and_incomplete_history_source_fail_closed(self):
        with self.assertRaises(MercaturaError):self.service.create('mw','mw',Amount(1),scheme='MERCAWEAVE',authorize=True)
        self.assertIsNone(self.merchants.allocation('b','mw'))
        self.provider.value=replace(self.provider.value,core_version=10005)
        self.service.create('maintenance','maintenance',Amount(1),authorize=True)
        self.provider.value=replace(self.provider.value,core_version=10006)
        with self.assertRaises(MercaturaError):self.service.create('bad-version','bad-version',Amount(1),authorize=True)
        self.assertIsNone(self.merchants.allocation('b','bad-version'))

    def test_actual_native_mw_invoice_in_explicitly_activated_profile(self):
        from mercatura.wallet.groups import GroupManager
        from mercatura.wallet.group_addresses import GroupAddressManager
        profile=replace(self.fixture.network,mercaweave_height=0)
        merchants=MerchantStore(self.fixture.store,ExchangeIdentity('activated-processor',profile))
        merchants.register('shop',authorize=True)
        with EncryptedWallet.create(Path(self.fixture.temp.name)/'active-mw-wallet',profile,b'synthetic-password',native=self.native) as wallet:
            wallet.unlock(b'synthetic-password');groups=GroupManager(wallet.database,wallet=wallet)
            group=groups.create('receiving',authorize=True)
            issuer=IndependentMerchantIssuer(GroupAddressManager(groups),group=group)
            merchants.bind_wallet('shop',issuer.binding,authorize=True)
            service=InvoiceService(MerchantAddressAllocator(merchants,'shop',issuer),InvoiceProvider(profile))
            invoice=service.create('invoice','order',Amount(125),scheme='MERCAWEAVE',authorize=True)
            self.assertEqual(invoice.address_scheme,'MERCAWEAVE')
            self.assertEqual(invoice.amount,Amount(125))
            self.assertEqual(service.get('invoice'),invoice)

    def test_receipt_evidence_blocks_unpaid_cancellation(self):
        invoice=self.service.create('invoice','order',Amount(100),authorize=True)
        with self.fixture.store._atomic() as db:
            db.execute('INSERT INTO m_receipts(instance,merchant,invoice,genesis,txid,vout,units,script,original,observation) VALUES (?,?,?,?,?,?,?,?,?,?)',
                ('processor','b','invoice',invoice.genesis_hash,'2'*64,0,1,invoice.address.script_pub_key.hex(),'{}','{}'))
        with self.assertRaises(MercaturaError):self.service.cancel('invoice',authorize=True)
        self.assertEqual(self.service.get('invoice'),invoice)

    def test_process_exit_during_invoice_commit_recovers_original(self):
        code='''import os,sys
from mercatura.crypto import NativeLibrary
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity
from mercatura.network import network_parameters
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.provider import ProviderStatus
from mercatura.merchant import MerchantStore,IndependentMerchantIssuer,MerchantAddressAllocator,InvoiceService
from mercatura.amounts import Amount
n=network_parameters('regtest');s=SQLiteExchangeStore(sys.argv[1]);m=MerchantStore(s,ExchangeIdentity('processor',n))
w=EncryptedWallet(WalletDatabase(sys.argv[2]),NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']));w.unlock(b'synthetic-password')
i=IndependentMerchantIssuer(AddressManager(w.database,wallet=w))
class Provider:
 network=n
 def status(self):return ProviderStatus(n,100,'1'*64,True,False,0,10004)
v=InvoiceService(MerchantAddressAllocator(m,'b',i),Provider());original=v._event
def killed(*args):
 original(*args);os._exit(73)
v._event=killed
v.create('interrupted','external-order',Amount(1),authorize=True)
'''
        result=subprocess.run([sys.executable,'-c',code,str(self.fixture.path),str(self.wallet_path)],capture_output=True,text=True,timeout=30)
        self.assertEqual(result.returncode,73,result.stderr)
        self.assertIsNone(self.service.get('interrupted'))
        original=self.merchants.allocation('b','interrupted');self.assertEqual(original.state,'READY')
        recovered=self.service.create('interrupted','external-order',Amount(1),authorize=True)
        self.assertEqual(recovered.address,original.address)
        self.assertEqual(recovered.created_at,original.reserved_at)
        self.assertEqual(len(self.manager.page(limit=10)),1)
