# SPDX-License-Identifier: MIT
"""Representative old schemas with actual financial records, not version relabeling."""
from pathlib import Path
import sqlite3
import tempfile
from mercatura.wallet.independent_store import APPLICATION_ID,SCHEMA_V13,SCHEMA_V14,SCHEMA_V15


def legacy_snapshot(database,target,version=14):
    target=Path(target);schema={13:SCHEMA_V13,14:SCHEMA_V14,15:SCHEMA_V15}[version]
    tables=[statement.split()[2] for statement in schema if statement.startswith('CREATE TABLE ')]
    with tempfile.TemporaryDirectory(dir=target.parent,prefix='.legacy-wallet-') as directory:
        snapshot=Path(directory)/'snapshot.sqlite'
        with database._atomic(write=False) as source,sqlite3.connect(snapshot) as stage:
            if version<15 and source.execute('SELECT 1 FROM wallet_groups LIMIT 1').fetchone():raise ValueError('Cannot erase SDK7 ownership to make a legacy fixture')
            if source.execute('SELECT 1 FROM wallet_group_proofs LIMIT 1').fetchone():raise ValueError('Cannot erase authentication evidence to make a legacy fixture')
            source.backup(stage)
        snapshot.chmod(0o600)
        with sqlite3.connect(target) as old:
            old.execute('PRAGMA trusted_schema=OFF')
            for statement in schema:old.execute(statement)
            old.execute('ATTACH DATABASE ? AS snapshot',(str(snapshot),))
            for table in tables:old.execute('INSERT INTO '+table+' SELECT * FROM snapshot.'+table)
            old.execute('DELETE FROM sqlite_sequence')
            for name,sequence in old.execute('SELECT name,seq FROM snapshot.sqlite_sequence').fetchall():
                if name in tables:old.execute('INSERT INTO sqlite_sequence(name,seq) VALUES(?,?)',(name,sequence))
            old.execute('PRAGMA application_id='+str(APPLICATION_ID));old.execute('PRAGMA user_version='+str(version))
            assert old.execute('PRAGMA foreign_key_check').fetchone() is None
    target.chmod(0o600)
