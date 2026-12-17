# SPDX-License-Identifier: MIT
from pathlib import Path
import os
import sqlite3
import tempfile
import unittest
from mercatura.exchange import (ExchangeIdentity,SQLiteExchangeStore,UnlockPolicy,LocalBackupVerifier,BackupEvidence)
from mercatura.exchange.models import canonical,network_scope
from mercatura.exchange.store import APPLICATION_ID
from mercatura.errors import CompatibilityError,FinancialSafetyError,ResourceError,ValidationError
from mercatura.addresses import Address
from mercatura.network import network_parameters


class ExchangeWalletTests(unittest.TestCase):
    def test_v1_migration_preserves_operation_and_audit(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with sqlite3.connect(path) as db:
                for statement in SQLiteExchangeStore._schema_v1:db.execute(statement)
                db.execute('PRAGMA application_id='+str(APPLICATION_ID));db.execute('PRAGMA user_version=1')
                db.execute('INSERT INTO ex_instances VALUES (?,?)',('exchange',canonical(network_scope(network_parameters('regtest')))))
                db.execute('INSERT INTO ex_nodes VALUES (?,?,?)',('exchange','node','{}'))
                db.execute("INSERT INTO ex_operations VALUES ('exchange','op','node','configuration','{}','CLAIMED','old-owner')")
                db.execute("INSERT INTO ex_history(instance,operation,previous,current,timestamp) VALUES ('exchange','op','REQUESTED','CLAIMED',1)")
            os.chmod(path,0o600)
            with SQLiteExchangeStore(path) as store:
                self.assertEqual(store.operation('exchange','op').state,'CLAIMED')
                self.assertEqual(len(store.history('exchange','op')),1)
                self.assertEqual(store.wallets('exchange'),())
                with self.assertRaises(FinancialSafetyError):store.claim('exchange','op')

    def test_binding_roles_idempotency_and_cross_instance_wallet_exclusion(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            profile=network_parameters('regtest');endpoint=dict(scope=network_scope(profile),host='127.0.0.1',port=1234,scheme='http',wallet=None)
            for name in ('first','second'):
                store.bind_instance(ExchangeIdentity(name,profile));store.bind_node(name,'node',endpoint)
            anchor=Address(profile,2,bytes(32)).text
            store.bind_wallet('first','wallet','node','core_wallet',anchor,('deposit','hot'),'online_signer')
            store.bind_wallet('first','wallet','node','core_wallet',anchor,('hot','deposit'),'online_signer')
            self.assertEqual(store.wallets('first','wallet')[0]['roles'],('deposit','hot'))
            with self.assertRaises(FinancialSafetyError):store.bind_wallet('first','wallet','node','other_wallet',anchor,('deposit',),'online_signer')
            with self.assertRaises(FinancialSafetyError):store.bind_wallet('second','wallet','node','core_wallet',anchor,('deposit',),'online_signer')

    def test_unlock_policy_and_backup_evidence_are_conservative(self):
        self.assertFalse(UnlockPolicy().allow_unlock)
        with self.assertRaises(ValidationError):UnlockPolicy(maximum_seconds=True)
        with self.assertRaises(FinancialSafetyError):LocalBackupVerifier()
        with self.assertRaises(ValidationError):BackupEvidence('HASH_VERIFIED',None,1)
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'fixture';path.write_bytes(b'SQLite format 3\x00'+bytes(4080));os.chmod(path,0o600)
            verifier=LocalBackupVerifier(assert_local_core=True)
            evidence=verifier.verify(str(path));self.assertEqual(evidence.bytes_verified,4096)
            self.assertNotIn(evidence.digest,repr(evidence))
            link=Path(d)/'link';link.symlink_to(path)
            with self.assertRaises(ResourceError):verifier.verify(str(link))
            os.chmod(path,0o644)
            with self.assertRaises(ResourceError):verifier.verify(str(path))

    def test_explicit_large_backup_budget_preserves_bounded_private_file_checks(self):
        self.assertEqual(LocalBackupVerifier(assert_local_core=True).maximum_bytes,268435456)
        verifier=LocalBackupVerifier(assert_local_core=True,maximum_bytes=4*1024**3)
        with self.assertRaises(ValidationError):LocalBackupVerifier(assert_local_core=True,maximum_bytes=2**63)
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'synthetic';path.write_bytes(b'SQLite format 3\x00'+bytes(4080));os.chmod(path,0o600)
            result=verifier.verify(str(path));self.assertEqual(result.bytes_verified,4096)
            os.chmod(path,0o644)
            with self.assertRaises(ResourceError):verifier.verify(str(path))


if __name__=='__main__':unittest.main()
