# SPDX-License-Identifier: MIT
"""Small offline legacy event/cursor fixture; no node, signing or financial claim."""
from pathlib import Path
import sqlite3,json,uuid,hashlib,shutil
from mercatura.exchange.store import SQLiteExchangeStore,APPLICATION_ID
from mercatura.exchange.models import network_scope,canonical
from mercatura.network import network_parameters
root=Path(__file__).resolve().parents[1];base=root/'.qualification/sdk9/storage';pointer=base/'EVENT_MIGRATION_FIXTURES.json'
if pointer.exists():
    value=json.loads(pointer.read_text())
    for file in value['files']:assert hashlib.sha256((root/file['file']).read_bytes()).hexdigest()==file['sha256']
    print('PASS: reused verified populated event/cursor fixtures');raise SystemExit()
out=base/('event-fixtures-'+str(uuid.uuid4()));out.mkdir(mode=0o700);file=out/'prefix-v8.sqlite';network=network_parameters('regtest');genesis=network.genesis_hash;schema=SQLiteExchangeStore._schema_v8
with sqlite3.connect(file) as db:
    for sql in schema:db.execute(sql)
    scope=network_scope(network);endpoint=canonical(dict(scope=scope,host='127.0.0.1',port=58875,scheme='http',wallet=None));db.execute('INSERT INTO ex_instances VALUES(?,?)',('events',canonical(scope)));db.execute('INSERT INTO ex_nodes VALUES(?,?,?)',('events','node',endpoint));db.execute('INSERT INTO ex_wallets VALUES(?,?,?,?,?,?,?,?,NULL)',('events','watch','node','synthetic-watch','',canonical(['monitoring']),'watch_only',endpoint));db.execute('INSERT INTO ex_allocations VALUES(?,?,?,?,?,?,?,?,?,?,?,?)',('events','allocation','watch','customer','STANDARD_PQ','synthetic','READY',genesis,'5220'+'01'*32,'synthetic-address',None,None))
    for i in range(1,4):
        txid=f'{i:064x}';observation=canonical(dict(status='CONFIRMED',confirmations=1));db.execute('INSERT INTO ex_deposits VALUES(?,?,?,?,?,?,?,?,?)',('events',genesis,txid,0,'watch','allocation',9007199254740993,0,observation));db.execute('INSERT INTO ex_deposit_events VALUES(?,?,?,?,?,?,?,0)',('event'+str(i),'events',genesis,txid,0,'DEPOSIT_OBSERVED','{}'))
    db.executemany('INSERT INTO ex_event_consumers VALUES(?,?)',[('events','first'),('events','second')]);db.executemany('INSERT INTO ex_event_delivery VALUES(?,?,?,?)',[('events','first','event1',1),('events','first','event2',0),('events','second','event1',0)]);db.execute('PRAGMA application_id='+str(APPLICATION_ID));db.execute('PRAGMA user_version=8');assert db.execute('PRAGMA foreign_key_check').fetchone() is None
file.chmod(0o600);gap=out/'gap-v8.sqlite';shutil.copy2(file,gap)
with sqlite3.connect(gap) as db:db.execute("DELETE FROM ex_event_delivery WHERE consumer='first' AND event='event1'")
value=dict(schema_version=1,scope='Offline synthetic storage-only observations; no live financial settlement evidence',files=[dict(kind=kind,file=str(f.relative_to(root)),sha256=hashlib.sha256(f.read_bytes()).hexdigest())for kind,f in [('prefix',file),('gap',gap)]],expected_cursors={'first':'2','second':'1'},expected_pending={'event1':{'sequence':'1','deliveries':'1'},'event2':{'sequence':'2','deliveries':'1'}},exact_total_units=str(3*9007199254740993))
pointer.write_text(json.dumps(value,indent=2)+'\n');pointer.chmod(0o600);print('PASS: populated legacy consumer-prefix fixture and deliberate gap variant; exact3output amounts;0financialexecution')
