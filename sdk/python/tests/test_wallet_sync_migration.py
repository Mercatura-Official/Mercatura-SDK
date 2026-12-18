# SPDX-License-Identifier: MIT
"""Real SQLite5->8 migration and killed DDL transaction; synthetic public records."""
from pathlib import Path
import os
import sqlite3
import subprocess
import sys
import tempfile
import unittest
from mercatura.network import network_parameters
from mercatura.addresses import Address
from mercatura.wallet.independent import WalletSession,WalletKind
from mercatura.wallet.independent_store import WalletDatabase,SCHEMA_V5,APPLICATION_ID
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.sync import WalletSynchronizer,SyncPolicy
from test_wallet_sync import PoolProvider


class DiscoveryMigrationTests(unittest.TestCase):
    def test_financial_legacy_migration_and_interrupted_recovery(self):
        network=network_parameters('regtest')
        with tempfile.TemporaryDirectory() as directory,WalletSession.create(WalletKind.WATCH_ONLY,network) as session:
            source=Path(directory)/'source.sqlite';target=Path(directory)/'legacy.sqlite'
            with WalletDatabase(source,identity=session.identity) as current:
                AddressManager(current).watch('receive',Address(network,2,bytes(32)),authorize=True)
                provider=PoolProvider(network);sync=WalletSynchronizer(current,provider)
                for _ in range(100):
                    if sync.step().complete:break
                else:self.fail('source fixture incomplete')
                self.assertEqual(sync.balances().available,369)
            with sqlite3.connect(target) as raw:
                for statement in SCHEMA_V5:raw.execute(statement)
                raw.execute('ATTACH DATABASE ? AS prior',(str(source),))
                tables=[row[0] for row in raw.execute("SELECT name FROM main.sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'")]
                for table in tables:
                    sql='INSERT INTO main.'+table+' SELECT * FROM prior.'+table
                    if table=='wallet_checkpoints':sql+=" WHERE name NOT GLOB '__sdk6_*'"
                    raw.execute(sql)
                raw.execute('PRAGMA application_id='+str(APPLICATION_ID));raw.execute('PRAGMA user_version=5')
            target.chmod(0o600)
            code="""
import os,sqlite3,sys
from mercatura.wallet.sync_schema import SYNC_SCHEMA
with sqlite3.connect(sys.argv[1],isolation_level=None) as db:
 db.execute('BEGIN IMMEDIATE')
 for statement in SYNC_SCHEMA[:5]:db.execute(statement)
 os._exit(29)
"""
            result=subprocess.run([sys.executable,'-c',code,str(target)],capture_output=True,timeout=10);self.assertEqual(result.returncode,29)
            with sqlite3.connect(target) as raw:
                self.assertEqual(raw.execute('PRAGMA user_version').fetchone()[0],5)
                self.assertIsNone(raw.execute("SELECT name FROM sqlite_master WHERE name='wallet_chain_anchors'").fetchone())
                self.assertEqual(raw.execute('SELECT count(*) FROM wallet_outputs').fetchone()[0],3)
            with WalletDatabase(target) as migrated:
                self.assertEqual(migrated.identity,session.identity)
                sync=WalletSynchronizer(migrated,provider,policy=SyncPolicy(events_per_step=1))
                self.assertIsNone(sync.balances().available)
                for i in range(300):
                    result=sync.step();self.assertLessEqual(result.events,1)
                    if result.complete:break
                else:self.fail('bounded migration discovery did not finish')
                self.assertEqual(sync.balances().available,369)
                with migrated._atomic(write=False) as raw:
                    self.assertEqual(raw.execute('SELECT count(*) FROM wallet_addresses').fetchone()[0],1)
                    self.assertEqual(raw.execute('SELECT count(*) FROM wallet_outputs').fetchone()[0],3)
                    self.assertEqual(raw.execute('SELECT count(*) FROM wallet_history').fetchone()[0],3)
