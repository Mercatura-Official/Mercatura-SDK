# SPDX-License-Identifier: MIT
from concurrent.futures import ThreadPoolExecutor
import json
import os
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

from mercatura.addresses import Address
from mercatura.errors import MercaturaError,FinancialSafetyError
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity
from mercatura.exchange.store import SCHEMA_VERSION,APPLICATION_ID
from mercatura.merchant import MerchantStore,MerchantWalletBinding,MerchantAddressAllocator,IndependentMerchantIssuer
from mercatura.network import network_parameters


class MerchantStorageTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.path=Path(self.temp.name)/'merchant.sqlite'
        self.network=network_parameters('regtest');self.identity=ExchangeIdentity('processor',self.network)
        self.store=SQLiteExchangeStore(self.path);self.merchants=MerchantStore(self.store,self.identity)
        self.merchants.register('a',authorize=True);self.merchants.register('b',authorize=True)
        self.binding=MerchantWalletBinding('wallet',self.network,'PRIVATE','original-wallet',('monitor','issue'))
        self.merchants.bind_wallet('a',self.binding,authorize=True)
    def tearDown(self):self.store.close();self.temp.cleanup()

    def test_identity_idempotency_and_capability_isolation(self):
        self.merchants.register('a',authorize=True);self.merchants.bind_wallet('a',self.binding,authorize=True)
        with self.assertRaises(MercaturaError):self.merchants.register('a',details={'changed':True},authorize=True)
        with self.assertRaises(MercaturaError):self.merchants.register('x')
        with self.assertRaises(MercaturaError):self.merchants.bind_wallet('b',self.binding,authorize=True)
        with self.assertRaises(MercaturaError):self.merchants.wallet('b','wallet')
        with self.assertRaises(MercaturaError):MerchantWalletBinding('watch',self.network,'WATCH_ONLY','watch',('monitor','spend'))
        watch=MerchantWalletBinding('watch',self.network,'WATCH_ONLY','watch')
        self.merchants.bind_wallet('b',watch,authorize=True)
        with self.assertRaises(MercaturaError):self.merchants.reserve_allocation('b','i','o','watch',authorize=True)

    def test_error_registry_names_match_authority_and_identity_rejection(self):
        with self.assertRaises(FinancialSafetyError) as missing:self.merchants.register('no-authority')
        self.assertEqual((missing.exception.sdk_code,missing.exception.name),(8011,'FINANCIAL_READINESS_FAILED'))
        with self.assertRaises(FinancialSafetyError) as conflict:self.merchants.register('a',details={'different':True},authorize=True)
        self.assertEqual((conflict.exception.sdk_code,conflict.exception.name),(8018,'OPERATION_ID_CONFLICT'))
        self.merchants.reserve_allocation('a','invoice','order','wallet',authorize=True)
        with self.assertRaises(FinancialSafetyError) as reused:self.merchants.reserve_allocation('a','invoice','other','wallet',authorize=True)
        self.assertEqual(reused.exception.sdk_code,8018)

    def test_original_intent_order_and_explicit_authority(self):
        with self.assertRaises(MercaturaError):self.merchants.reserve_allocation('a','i','o','wallet')
        first,token,new=self.merchants.reserve_allocation('a','i','o','wallet',details={'amount':'100'},authorize=True)
        same,again,fresh=self.merchants.reserve_allocation('a','i','o','wallet',details={'amount':'100'},authorize=True)
        self.assertTrue(new);self.assertFalse(fresh);self.assertEqual(first,same);self.assertEqual(token,again)
        for invoice,order,details in [('i','different',{'amount':'100'}),('other','o',{'amount':'100'}),('i','o',{'amount':'101'})]:
            with self.assertRaises(MercaturaError):self.merchants.reserve_allocation('a',invoice,order,'wallet',details=details,authorize=True)

    def test_permanent_address_retirement_and_restart(self):
        row,token,_=self.merchants.reserve_allocation('a','i','o','wallet',authorize=True)
        address=Address(self.network,2,bytes(range(32)))
        final=self.merchants.complete_allocation('a','i',token,address,evidence={'owned':'qualified-issuer-boundary'})
        self.assertEqual(final.address,address)
        with self.assertRaises(MercaturaError):self.merchants.complete_allocation('a','i','x'*32,address,evidence={})
        other,other_token,_=self.merchants.reserve_allocation('a','j','p','wallet',authorize=True)
        with self.assertRaises(MercaturaError):self.merchants.complete_allocation('a','j',other_token,address,evidence={})
        self.merchants.retire('a',authorize=True)
        with self.assertRaises(MercaturaError):self.merchants.reserve_allocation('a','new','new','wallet',authorize=True)
        self.store.close();self.store=SQLiteExchangeStore(self.path);self.merchants=MerchantStore(self.store,self.identity)
        self.assertEqual(self.merchants.allocation('a','i').address,address)
        for sql in ["DELETE FROM m_addresses","UPDATE m_addresses SET address='reassigned'","DELETE FROM m_allocations","UPDATE m_merchants SET retired=0 WHERE id='a'"]:
            with self.assertRaises(MercaturaError):
                with self.store._atomic() as db:db.execute(sql)

    def test_bounded_keysets_and_actual_index(self):
        for name in ['d','a','c','b']:
            self.merchants.reserve_allocation('a',name,name,'wallet',authorize=True)
        first=self.merchants.allocations('a',limit=2);second=self.merchants.allocations('a',after=first[-1].invoice_id,limit=2)
        self.assertEqual([r.invoice_id for r in first+second],['a','b','c','d']);self.assertFalse(self.merchants.allocations('b'))
        for value in [0,True,65537]:
            with self.assertRaises(MercaturaError):self.merchants.allocations('a',limit=value)
        with self.store._read() as db:
            plan=db.execute('EXPLAIN QUERY PLAN SELECT invoice FROM m_allocations WHERE instance=? AND merchant=? AND invoice>? ORDER BY invoice LIMIT ?',('processor','a','',2)).fetchall()
        self.assertTrue(any('INDEX' in r[3] for r in plan));self.assertFalse(any('TEMP B-TREE' in r[3] for r in plan))

    def test_concurrent_allocation_claim_is_unique(self):
        stores=[SQLiteExchangeStore(self.path) for _ in range(8)]
        try:
            controllers=[MerchantStore(s,self.identity) for s in stores]
            def worker(i):return controllers[i].reserve_allocation('a','one','order','wallet',authorize=True)
            with ThreadPoolExecutor(max_workers=8) as pool:rows=list(pool.map(worker,range(8)))
            self.assertEqual(sum(new for row,token,new in rows),1);self.assertEqual(len({token for row,token,new in rows}),1)
        finally:
            for store in stores:store.close()

    def test_actual_native_wallet_allocation_and_original_only_reconciliation(self):
        from mercatura.crypto import NativeLibrary
        from mercatura.wallet.encryption import EncryptedWallet
        from mercatura.wallet.addresses import AddressManager
        native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY'])
        with EncryptedWallet.create(Path(self.temp.name)/'wallet.sqlite',self.network,b'synthetic-password',native=native) as wallet:
            wallet.unlock(b'synthetic-password')
            issuer=IndependentMerchantIssuer(AddressManager(wallet.database,wallet=wallet))
            self.merchants.bind_wallet('b',issuer.binding,authorize=True)
            allocator=MerchantAddressAllocator(self.merchants,'b',issuer)
            first=allocator.allocate('invoice1','order1',authorize=True)
            self.assertEqual(first,allocator.allocate('invoice1','order1',authorize=True))
            self.assertEqual(first,allocator.reconcile('invoice1',authorize=True))
            with patch.object(self.merchants,'complete_allocation',side_effect=RuntimeError('process-interruption-after-native-commit')):
                with self.assertRaises(RuntimeError):allocator.allocate('invoice2','order2',authorize=True)
            with self.assertRaises(MercaturaError):allocator.allocate('invoice2','order2',authorize=True)
            pending,_,_=self.merchants.reserve_allocation('b','not-issued','order3',issuer.binding.wallet_id,authorize=True)
            with self.assertRaises(MercaturaError):allocator.reconcile('not-issued',authorize=True)
            self.merchants.retire('b',authorize=True)
            recovered=allocator.reconcile('invoice2',authorize=True)
            self.assertEqual(recovered.state,'READY');self.assertNotEqual(first.address,recovered.address)
            with self.assertRaises(MercaturaError):allocator.allocate('new','new',authorize=True)
            self.assertEqual(len(AddressManager(wallet.database,wallet=wallet).page(limit=10)),2)

    def test_actual_mw_allocation_and_pinned_group_context(self):
        from mercatura.crypto import NativeLibrary
        from mercatura.wallet.encryption import EncryptedWallet
        from mercatura.wallet.groups import GroupManager
        from mercatura.wallet.group_addresses import GroupAddressManager
        native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY'])
        with EncryptedWallet.create(Path(self.temp.name)/'group.sqlite',self.network,b'synthetic-password',native=native) as wallet:
            wallet.unlock(b'synthetic-password');groups=GroupManager(wallet.database,wallet=wallet)
            group=groups.create('receive',authorize=True);other=groups.create('other',authorize=True)
            issuer=IndependentMerchantIssuer(GroupAddressManager(groups),group=group)
            self.merchants.bind_wallet('b',issuer.binding,authorize=True)
            allocator=MerchantAddressAllocator(self.merchants,'b',issuer)
            row=allocator.allocate('mw','mw-order',scheme='MERCAWEAVE',authorize=True)
            self.assertEqual(row.address.kind.value,'MERCAWEAVE')
            self.assertEqual(row,allocator.reconcile('mw',authorize=True))
            changed=MerchantAddressAllocator(self.merchants,'b',IndependentMerchantIssuer(GroupAddressManager(groups),group=other))
            with self.assertRaises(MercaturaError):changed.allocate('mw','mw-order',scheme='MERCAWEAVE',authorize=True)
            with self.assertRaises(MercaturaError):changed.reconcile('mw',authorize=True)

    def test_notification_metadata_cannot_reference_other_merchant(self):
        with self.store._atomic() as db:
            db.execute("INSERT INTO m_outbox(instance,merchant,event,kind,body) VALUES ('processor','a','event1','INVOICE_CREATED','{}')")
        with self.assertRaises(MercaturaError):
            with self.store._atomic() as db:
                db.execute("INSERT INTO m_delivery(instance,merchant,subscription,event,state,details) VALUES ('processor','b','consumer','event1','PENDING','{}')")

    def test_rpc_adapter_preserves_original_claim_and_delegate_contract(self):
        from types import SimpleNamespace
        from mercatura.exchange.addresses import AddressAllocator,AddressAllocation
        from mercatura.merchant import RPCMerchantIssuer
        from mercatura.exchange.models import network_scope
        anchor=Address(self.network,2,bytes(32))
        endpoint=dict(scope=network_scope(self.network),host='127.0.0.1',port=1234,scheme='http',wallet=None)
        exchange=SimpleNamespace(identity=self.identity,node_id='node',_endpoint=endpoint)
        record=dict(wallet='rpc-wallet',anchor=anchor.text)
        registry=SimpleNamespace(exchange=exchange,store=self.store,select=lambda role,alias:record)
        base=AddressAllocator(registry);issuer=RPCMerchantIssuer(base,'rpc',Path(self.temp.name)/'backup')
        self.merchants.bind_wallet('b',issuer.binding,authorize=True)
        allocator=MerchantAddressAllocator(self.merchants,'b',issuer)
        delegated=AddressAllocation('original','assigned','rpc',None,anchor,None)
        with patch.object(base,'allocate',return_value=delegated) as issue,patch.object(base,'reconcile',return_value=delegated) as recover:
            row=allocator.allocate('rpc-invoice','rpc-order',authorize=True)
            same=allocator.allocate('rpc-invoice','rpc-order',authorize=True)
            self.assertEqual(row,same);self.assertEqual(issue.call_count,1)
            self.assertEqual(issue.call_args.kwargs['operation_id'],row.operation_id)
            self.assertEqual(row,allocator.reconcile('rpc-invoice',authorize=True))
            self.assertEqual(recover.call_args.args,(row.operation_id,))
        record['wallet']='different-wallet'
        with self.assertRaises(MercaturaError):allocator.allocate('new','new',authorize=True)

    def test_consistent_sqlite_snapshot_retains_permanent_ownership(self):
        _,token,_=self.merchants.reserve_allocation('a','restore','restore-order','wallet',authorize=True)
        address=Address(self.network,2,bytes([42])*32)
        self.merchants.complete_allocation('a','restore',token,address,evidence={'owned':'trusted-test-boundary'})
        target=Path(self.temp.name)/'snapshot.sqlite'
        with self.store._read() as db,sqlite3.connect(target) as backup:db.backup(backup)
        target.chmod(0o600)
        with SQLiteExchangeStore(target) as restored:
            controller=MerchantStore(restored,self.identity)
            self.assertEqual(controller.allocation('a','restore').address,address)
            prior,_,new=controller.reserve_allocation('a','restore','restore-order','wallet',authorize=True)
            self.assertFalse(new);self.assertEqual(prior.address,address)

    def test_schema17_transactional_upgrade_and_failure_rollback(self):
        self.store.close();self.path.unlink()
        with sqlite3.connect(self.path) as db:
            for sql in SQLiteExchangeStore._schema_v17:db.execute(sql)
            tables=[sql.split()[2] for sql in SQLiteExchangeStore._schema_v17]
            for name in tables:
                if name!='ex_storage_counts':db.execute('INSERT INTO ex_storage_counts VALUES (?,0)',(name,))
            db.execute("INSERT INTO ex_event_sequence_guard VALUES(1,0,'READY')")
            db.execute('UPDATE ex_storage_counts SET records=1 WHERE name=\'ex_event_sequence_guard\'')
            db.execute('PRAGMA application_id='+str(APPLICATION_ID));db.execute('PRAGMA user_version=17')
        self.path.chmod(0o600)
        import mercatura.exchange.store as module
        original=module.MERCHANT_SCHEMA
        with patch.object(module,'MERCHANT_SCHEMA',original+('INVALID SQL',)):
            with self.assertRaises(MercaturaError):SQLiteExchangeStore(self.path)
        with sqlite3.connect(self.path) as db:
            self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],17)
            self.assertIsNone(db.execute("SELECT 1 FROM sqlite_master WHERE name='m_merchants'").fetchone())
        self.store=SQLiteExchangeStore(self.path)
        self.assertEqual(self.store._db.execute('PRAGMA user_version').fetchone()[0],SCHEMA_VERSION)
        self.assertEqual(self.store._db.execute('PRAGMA foreign_key_check').fetchall(),[])

    def test_actual_process_death_keeps_original_pending_intent(self):
        code='''import os,sys
from mercatura.exchange import SQLiteExchangeStore,ExchangeIdentity
from mercatura.merchant import MerchantStore
from mercatura.network import network_parameters
s=SQLiteExchangeStore(sys.argv[1]);m=MerchantStore(s,ExchangeIdentity('processor',network_parameters('regtest')))
m.reserve_allocation('a','interrupted','external-order','wallet',authorize=True)
os._exit(73)
'''
        result=subprocess.run([sys.executable,'-c',code,str(self.path)],capture_output=True,text=True,timeout=20)
        self.assertEqual(result.returncode,73,result.stderr)
        old=self.merchants.allocation('a','interrupted');self.assertEqual(old.state,'CLAIMED')
        row,_,new=self.merchants.reserve_allocation('a','interrupted','external-order','wallet',authorize=True)
        self.assertFalse(new);self.assertEqual(old,row)
