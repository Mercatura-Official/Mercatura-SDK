# SPDX-License-Identifier: MIT
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import os,sqlite3,subprocess,sys,tempfile,unittest
from unittest.mock import patch
from mercatura.crypto import NativeLibrary
from mercatura.addresses import Address
from mercatura.errors import MercaturaError
from mercatura.network import network_parameters
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.groups import GroupManager,WalletGroup
from mercatura.wallet.group_addresses import GroupAddressManager


class GroupAddressTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.root=Path(self.temp.name);self.network=network_parameters('regtest')
        self.native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY']);self.wallet=EncryptedWallet.create(self.root/'wallet.sqlite',self.network,b'fixture-password',native=self.native)
        self.wallet.unlock(b'fixture-password');self.groups=GroupManager(self.wallet.database,wallet=self.wallet);self.group=self.groups.create('group',authorize=True);self.addresses=GroupAddressManager(self.groups)

    def tearDown(self):self.wallet.close();self.temp.cleanup()

    def test_explicit_group_allocation_idempotence_and_authorization(self):
        with self.assertRaises(MercaturaError):self.addresses.allocate('unauthorized',self.group)
        first=self.addresses.allocate('first',self.group,authorize=True)
        self.assertEqual(first,self.addresses.allocate('first',self.group,authorize=True));self.assertEqual(first.position,0)
        self.assertEqual(self.addresses.allocate('next',self.group,authorize=True).position,1)
        self.assertEqual(self.addresses.page(self.group,limit=2)[0],first)
        self.assertEqual(len(self.addresses.page(self.group)),64)
        other=self.groups.create('other',authorize=True)
        with self.assertRaises(MercaturaError):self.addresses.allocate('first',other,authorize=True)

    def test_concurrent_distribution_and_group_exhaustion(self):
        with ThreadPoolExecutor(max_workers=4) as workers:
            records=list(workers.map(lambda i:self.addresses.allocate('address'+str(i),self.group,authorize=True),range(64)))
        self.assertEqual(len({row.script for row in records}),64)
        self.assertEqual(sorted(row.position for row in records),list(range(64)))
        with self.assertRaises(MercaturaError):self.addresses.allocate('overflow',self.group,authorize=True)
        self.assertEqual(self.groups.store.next_group(0,0),1)

    def test_retirement_keeps_original_distribution_and_refuses_new_addresses(self):
        first=self.addresses.allocate('first',self.group,authorize=True);retired=self.groups.retire('retire',self.group,authorize=True)
        self.assertEqual(self.addresses.allocate('first',retired,authorize=True),first)
        with self.assertRaises(MercaturaError):self.addresses.allocate('new',retired,authorize=True)
        self.assertEqual(len(self.addresses.page(retired)),64)

    def test_process_exit_after_committed_distribution_does_not_reissue(self):
        program='''
import os,sys
from pathlib import Path
from mercatura.crypto import NativeLibrary
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_addresses import GroupAddressManager
with EncryptedWallet(WalletDatabase(Path(sys.argv[1])),NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY'])) as wallet:
 wallet.unlock(b'fixture-password');groups=GroupManager(wallet.database,wallet=wallet)
 original=groups.store.issue
 def interrupted(*args):
  original(*args);os._exit(59)
 groups.store.issue=interrupted
 GroupAddressManager(groups).allocate('interrupted',groups.page()[0],authorize=True)
'''
        result=subprocess.run([sys.executable,'-c',program,str(self.root/'wallet.sqlite')],capture_output=True,timeout=30)
        self.assertEqual(result.returncode,59)
        address=self.addresses.allocate('interrupted',self.group,authorize=True);self.assertEqual(address.position,0)
        self.assertEqual(self.addresses.allocate('next',self.group,authorize=True).position,1)

    def test_invalid_ownership_is_never_distributed_or_silently_reused(self):
        # Internal storage primitives do not claim cryptographic authorization.
        with self.wallet._custody(),self.wallet.session._private_material() as master:
            secret,public=master.derive_mercaweave(self.network.genesis_bytes,0,0,1)
            with secret,public:
                stored=self.groups.store.reserve('bad',0,0,1,public.export(),generation=self.wallet._generation)
                members=tuple((i,master.address_nonce(self.network.genesis_bytes,0,0,1,i),Address(self.network,3,(i+1000).to_bytes(32,'little'))) for i in range(64))
                stored=self.groups.store.finish(stored.record_id,members,generation=self.wallet._generation)
        group=WalletGroup(self.wallet.identity.wallet_id,self.network.genesis_hash,stored)
        with self.assertRaises(MercaturaError):self.addresses.allocate('must-fail',group,authorize=True)
        with self.wallet.database._atomic(write=False) as db:
            self.assertEqual(db.execute('SELECT count(*) FROM wallet_group_issuance WHERE operation=?',('must-fail',)).fetchone(),(1,))
            from mercatura.wallet.recovery_state import recovery_state
            self.assertEqual(recovery_state(db)['category'],'MERCAWEAVE_RECORDS')

    def test_actual_core_commitment_and_bech32m_parity_all_network_profiles(self):
        for name in ('mainnet','testnet','signet','regtest'):
            network=network_parameters(name)
            with EncryptedWallet.create(self.root/(name+'.sqlite'),network,b'fixture-password',native=self.native) as wallet:
                wallet.unlock(b'fixture-password');groups=GroupManager(wallet.database,wallet=wallet);group=groups.create('group',purpose=2,authorize=True);manager=GroupAddressManager(groups)
                for address in (manager.page(group,limit=1)[0],manager.page(group,after=62,limit=1)[0]):
                    raw=network.genesis_bytes+group.record.public_key+address.nonce
                    result=subprocess.run([os.environ['SDK7_CORE_ORACLE'],'--sdk7-address',network.bech32_hrp],input=raw,capture_output=True,timeout=15)
                    self.assertEqual(result.returncode,0);self.assertEqual(address.address,result.stdout.decode('ascii').strip())

    def test_inconsistent_record_is_controlled_and_suspends_issuance(self):
        with patch.object(self.groups.store,'issue',return_value=None):
            with self.assertRaises(MercaturaError) as caught:self.addresses.allocate('bad-storage-result',self.group,authorize=True)
        self.assertEqual(caught.exception.sdk_code,6008)
        with self.assertRaises(MercaturaError):self.addresses.allocate('must-remain-held',self.group,authorize=True)


if __name__=='__main__':unittest.main()
