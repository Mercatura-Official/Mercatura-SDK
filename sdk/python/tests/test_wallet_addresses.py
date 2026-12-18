# SPDX-License-Identifier: MIT
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
import os
import sqlite3
import subprocess
import sys
import tempfile
import unittest
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.addresses import Address,AddressKind
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase,SCHEMA_V3,APPLICATION_ID,_encode
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.addresses import AddressManager
from mercatura.errors import MercaturaError,WalletError,FinancialSafetyError


class WalletAddressTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.path=Path(self.temp.name)/'wallet.sqlite';self.native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);self.network=network_parameters('regtest')
        self.wallet=EncryptedWallet.create(self.path,self.network,b'fixture-password',native=self.native);self.wallet.unlock(b'fixture-password');self.addresses=AddressManager(self.wallet.database,wallet=self.wallet)
    def tearDown(self):self.wallet.close();self.temp.cleanup()

    def test_issuance_receive_change_account_lookup_and_restart(self):
        first=self.addresses.allocate('receive');self.assertEqual(first,self.addresses.allocate('receive'))
        change=self.addresses.allocate('change',branch=1);account=self.addresses.allocate('account',account=1)
        self.assertEqual(self.addresses.lookup(first.script),first);self.assertEqual(len({first.address,change.address,account.address}),3)
        self.assertEqual(self.wallet.database.key_record('receive')[6],0)
        with self.assertRaises(WalletError):self.addresses.allocate('receive',branch=1)
        self.wallet.close();self.wallet=EncryptedWallet(WalletDatabase(self.path),self.native);self.addresses=AddressManager(self.wallet.database,wallet=self.wallet)
        self.assertEqual(self.addresses.page(),(first,change,account))
        with self.assertRaises(WalletError):self.addresses.allocate('locked')
        self.wallet.unlock(b'fixture-password');self.assertEqual(self.addresses.allocate('receive'),first)
        self.addresses.allocate('next');self.assertEqual(self.wallet.database.key_record('next')[6],1)

    def test_core_encoder_parity_all_networks(self):
        for name in ['mainnet','testnet','signet','regtest']:
            network=network_parameters(name);path=Path(self.temp.name)/(name+'.sqlite')
            with EncryptedWallet.create(path,network,b'fixture-password',native=self.native) as wallet:
                wallet.unlock(b'fixture-password');addresses=AddressManager(wallet.database,wallet=wallet)
                for operation,account,branch in [('receive',0,0),('change',0,1),('account',4294967295,0)]:
                    record=addresses.allocate(operation,account=account,branch=branch)
                    program=Address.parse(record.address,network).program
                    core=subprocess.check_output([os.environ['SDK6_CORE_ORACLE'],'--sdk6-encode',network.bech32_hrp,program.hex()],text=True,timeout=10).strip()
                    self.assertEqual(record.address,core)

    def test_imported_key_address_requires_recoverable_cipher(self):
        key=self.wallet.import_child_seed('import',bytes(range(32)),authorize=True)
        address=self.addresses.allocate_imported('import-address',key)
        self.assertEqual(address.origin,'IMPORTED');self.assertEqual(address.script[2:].hex(),key.commitment)
        self.assertEqual(address,self.addresses.allocate_imported('import-address',key))
        with self.assertRaises(WalletError):self.addresses.allocate_imported('reassign',key)
        with self.assertRaises(WalletError):self.addresses.allocate('import',account=1)

    def test_watch_only_records_no_signing_and_network_substitution(self):
        address=Address.parse(self.addresses.allocate('receive').address,self.network)
        with WalletSession.create(WalletKind.WATCH_ONLY,self.network) as session:
            with WalletDatabase(Path(self.temp.name)/'watch.sqlite',identity=session.identity) as db:
                watch=AddressManager(db)
                with self.assertRaises(FinancialSafetyError):watch.watch('watch',address)
                record=watch.watch('watch',address,authorize=True);self.assertEqual(record.origin,'WATCH_ONLY')
                self.assertEqual(record,watch.watch('watch',address,authorize=True))
                with self.assertRaises(WalletError):watch.allocate('spend')
                with self.assertRaises(WalletError):watch.watch('watch',Address(self.network,2,bytes(32)),authorize=True)
                with self.assertRaises(WalletError):watch.watch('wrong-network',Address(network_parameters('testnet'),2,bytes(32)),authorize=True)
                self.assertFalse(session.readiness.private_key_loaded)

    def test_permanence_pagination_vacuum_and_v3_recognition(self):
        records=[self.addresses.allocate('address'+str(i)) for i in range(8)]
        collected=[];after=0
        while True:
            page=self.addresses.page(after=after,limit=3)
            if not page:break
            collected.extend(page);after=page[-1].sequence
        self.assertEqual(records,collected)
        raw=sqlite3.connect(self.path)
        for sql in ['DELETE FROM wallet_addresses','UPDATE wallet_addresses SET operation=operation']:
            with self.assertRaises(sqlite3.IntegrityError):raw.execute(sql)
            raw.rollback()
        raw.execute('VACUUM');raw.close();self.assertEqual(records,list(self.addresses.page()))
        self.assertEqual(self.addresses.destination(Address(self.network,3,bytes(32)).text).kind,AddressKind.MERCAWEAVE)
        with self.assertRaises(MercaturaError):self.addresses.page(limit=4097)

    def test_concurrent_issuance_separate_connections(self):
        with EncryptedWallet(WalletDatabase(self.path),self.native) as other:
            other.unlock(b'fixture-password');second=AddressManager(other.database,wallet=other)
            def allocate(item):return (self.addresses if item%2 else second).allocate('concurrent'+str(item))
            with ThreadPoolExecutor(max_workers=2) as pool:records=list(pool.map(allocate,range(8)))
            self.assertEqual(len({r.address for r in records}),8);self.assertEqual(len(self.addresses.page()),8)

    def test_interruption_before_and_after_address_commit(self):
        code='''
import os,sys
from mercatura.crypto import NativeLibrary
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.addresses import AddressManager
path,library,operation,mode=sys.argv[1:]
w=EncryptedWallet(WalletDatabase(path),NativeLibrary(library));w.unlock(b'fixture-password');original=w.database.register_address
def interrupt(*args,**kw):
 if mode=='after':original(*args,**kw)
 os._exit(25 if mode=='before' else 26)
w.database.register_address=interrupt
AddressManager(w.database,wallet=w).allocate(operation)
'''
        for mode,exit_code in [('before',25),('after',26)]:
            result=subprocess.run([sys.executable,'-c',code,str(self.path),os.environ['SDK6_NATIVE_LIBRARY'],mode,mode],capture_output=True,timeout=30)
            self.assertEqual(result.returncode,exit_code,result.stderr.decode()[:200])
            page=self.addresses.page();self.assertEqual(len(page),0 if mode=='before' else 3)
            following=self.addresses.allocate('following-'+mode)
            restored=self.addresses.allocate(mode);self.assertNotEqual(following.address,restored.address)
            self.assertEqual(restored,self.addresses.allocate(mode))

    def test_v3_schema_migration_preserves_encrypted_custody(self):
        key=self.wallet.derive('existing');source=sqlite3.connect(self.path);target=Path(self.temp.name)/'v3.sqlite';raw=sqlite3.connect(target)
        for statement in SCHEMA_V3:raw.execute(statement)
        for table in ['wallet_identity','key_counters','wallet_keys','encrypted_vault','encrypted_imports']:
            for row in source.execute('SELECT * FROM '+table):raw.execute('INSERT INTO '+table+' VALUES('+','.join('?' for _ in row)+')',row)
        raw.execute('PRAGMA application_id='+str(APPLICATION_ID));raw.execute('PRAGMA user_version=3');raw.commit();raw.close();source.close();target.chmod(0o600)
        with EncryptedWallet(WalletDatabase(target),self.native) as restored:
            restored.unlock(b'fixture-password');addresses=AddressManager(restored.database,wallet=restored)
            self.assertEqual(addresses.allocate('existing').script[2:].hex(),key.commitment)
