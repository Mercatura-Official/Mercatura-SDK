# SPDX-License-Identifier: MIT
"""Durable submission evidence capacity and recovery invariants."""
from pathlib import Path
import hashlib
import json
import sqlite3
import subprocess
import sys
import tempfile
import unittest
from mercatura.transactions import SubmissionJournal,JournalStoragePolicy
from mercatura.errors import FinancialSafetyError,ResourceError,ValidationError


class JournalStorageTests(unittest.TestCase):
    def predecessor(self,path):
        payload=json.dumps(dict(raw='synthetic-signed-evidence'),sort_keys=True,separators=(',',':'))
        with sqlite3.connect(path) as db:
            db.execute(SubmissionJournal._operations_schema);db.execute(SubmissionJournal._recovery_schema)
            db.execute('INSERT INTO operations VALUES (?,?,?,?,?)',('original','broadcast',payload,hashlib.sha256(payload.encode()).hexdigest(),'AMBIGUOUS'))
            db.execute('PRAGMA user_version=2')
        path.chmod(0o600)

    def test_optional_quota_does_not_forget_duplicate_identity_or_evidence(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'journal'
            with SubmissionJournal(path,storage_policy=JournalStoragePolicy(maximum_operations=1)) as journal:
                journal.prepare('original','sign',dict(raw='synthetic-evidence'));journal.record('original','COMPLETED')
                with self.assertRaises(FinancialSafetyError):journal.prepare('original','sign',{})
                with self.assertRaises(ResourceError):journal.prepare('new','sign',{})
                self.assertEqual(journal.storage_status()['operations'],1)
            with SubmissionJournal(path) as journal:
                journal.prepare('new','sign',{});journal.record('new','COMPLETED')
                self.assertEqual(journal.evidence('original')['evidence']['raw'],'synthetic-evidence')
                with self.assertRaises(sqlite3.IntegrityError):
                    with journal._db:journal._db.execute("DELETE FROM operations WHERE id='original'")
                with self.assertRaises(sqlite3.IntegrityError):
                    with journal._db:journal._db.execute("UPDATE operations SET evidence='{}' WHERE id='original'")

    def test_global_recovery_hold_and_exact_allowed_scope_are_unchanged(self):
        with tempfile.TemporaryDirectory() as directory,SubmissionJournal(Path(directory)/'journal') as journal:
            journal.prepare('restore','wallet_mutation',dict(method='restorewallet',scope=dict(wallet=None),wallet='recovering'))
            journal.record('restore','COMPLETED')
            with self.assertRaises(FinancialSafetyError):journal.prepare('spend-other','sign',dict(scope=dict(wallet='other')))
            with self.assertRaises(FinancialSafetyError):journal.prepare('unlock-other','wallet_mutation',dict(method='walletpassphrase',scope=dict(wallet='other')))
            journal.prepare('unlock-recovering','wallet_mutation',dict(method='walletpassphrase',scope=dict(wallet='recovering')))
            journal.record('unlock-recovering','COMPLETED')
            self.assertTrue(journal.recovery_required(dict(wallet='recovering')))
            with self.assertRaises(FinancialSafetyError):journal.prepare('spend-recovering','sign',dict(scope=dict(wallet='recovering')))

    def test_version2_migration_failed_ddl_and_pending_hold_preservation(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'journal';self.predecessor(path)
            class Broken(SubmissionJournal):_auxiliary=SubmissionJournal._auxiliary+('INVALID MIGRATION STATEMENT',)
            with self.assertRaises(ResourceError):Broken(path)
            with sqlite3.connect(path) as db:
                self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],2)
                self.assertIsNone(db.execute("SELECT name FROM sqlite_master WHERE name='journal_capacity'").fetchone())
            with SubmissionJournal(path) as journal:
                self.assertEqual(journal.storage_status()['operations'],1)
                self.assertEqual(journal.evidence('original')['state'],'AMBIGUOUS')
                with self.assertRaises(FinancialSafetyError):journal.prepare('new','sign',{})
                plan=[row[3] for row in journal._db.execute("EXPLAIN QUERY PLAN SELECT 1 FROM operations WHERE state IN ('PREPARED','AMBIGUOUS','RPC_ERROR') LIMIT 1")]
                self.assertTrue(any('journal_unresolved' in row for row in plan))

    def test_process_exit_during_real_migration_preserves_version2(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'journal';self.predecessor(path)
            code="""import os,sys,sqlite3
from mercatura.transactions import SubmissionJournal
class Interrupted(SubmissionJournal):
 def _initialize(self):
  def authorize(action,one,two,database,source):
   if action==sqlite3.SQLITE_PRAGMA and one=='user_version' and two=='3':os._exit(73)
   return sqlite3.SQLITE_OK
  self._db.set_authorizer(authorize)
  super()._initialize()
Interrupted(sys.argv[1])
"""
            result=subprocess.run([sys.executable,'-c',code,str(path)],capture_output=True,timeout=20)
            self.assertEqual(result.returncode,73)
            with sqlite3.connect(path) as db:
                self.assertEqual(db.execute('PRAGMA user_version').fetchone()[0],2)
                self.assertEqual(db.execute('SELECT state FROM operations').fetchone()[0],'AMBIGUOUS')
            with SubmissionJournal(path) as journal:self.assertTrue(journal.has_unresolved())

    def test_sqlite_full_rolls_back_new_evidence_and_operator_capacity_recovery(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'journal'
            with SubmissionJournal(path,storage_policy=JournalStoragePolicy(maximum_database_bytes=1048576)) as journal:
                journal.prepare('retained','sign',dict(raw='synthetic-retained'));journal.record('retained','COMPLETED')
                with self.assertRaises(ResourceError):journal.prepare('cannot-fit','sign',dict(raw='x'*(2*1048576)))
                self.assertIsNone(journal.evidence('cannot-fit'));self.assertEqual(journal.storage_status()['operations'],1)
            with SubmissionJournal(path) as journal:
                self.assertEqual(journal.evidence('retained')['evidence']['raw'],'synthetic-retained')
                journal.prepare('after-provisioning','sign',{});journal.record('after-provisioning','COMPLETED')

    def test_policy_validation(self):
        for kwargs in (dict(maximum_operations=True),dict(maximum_operations=0),dict(maximum_database_bytes=1),dict(minimum_free_bytes=-1),dict(cache_kib=1)):
            with self.assertRaises(ValidationError):JournalStoragePolicy(**kwargs)


if __name__=='__main__':unittest.main()
