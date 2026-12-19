# SPDX-License-Identifier: MIT
"""Owned small historical-schema fixtures; no native signing or live-node work."""
import sqlite3,json,uuid,hashlib
from pathlib import Path
from mercatura.wallet.independent import WalletIdentity,WalletKind
from mercatura.wallet.independent_store import WalletDatabase,APPLICATION_ID as WALLET_ID
from mercatura.wallet import independent_store as ws
from mercatura.wallet.storage import WalletStateStore,OutputObservation
from mercatura.network import network_parameters
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.blockchain.utxo import OutPoint
from mercatura.exchange.store import SQLiteExchangeStore,APPLICATION_ID as EXCHANGE_ID
from mercatura.exchange.models import ExchangeIdentity,network_scope
root=Path(__file__).resolve().parents[1];base=root/'.qualification/sdk9/storage';pointer=base/'LEGACY_FIXTURES.json'
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
if pointer.exists():
    v=json.loads(pointer.read_text())
    for f in v['fixtures']:assert sha(root/f['file'])==f['sha256']
    print('PASS: independently verified and reused all36historical storage fixtures');raise SystemExit()
out=base/('legacy-fixtures-'+str(uuid.uuid4()));out.mkdir(mode=0o700,parents=True)
network=network_parameters('regtest');source=out/'wallet-source.sqlite';identity=WalletIdentity(str(uuid.uuid4()),WalletKind.WATCH_ONLY,network);db=WalletDatabase(source,identity=identity)
address=Address(network,2,bytes(range(32)));record=db.register_address('owned-receiving',address);db.initialize_vault(str(uuid.uuid4()),bytes(124),bytes(88))
state=WalletStateStore(db);output=state.observe_output(OutputObservation(OutPoint('1'*64,0),Amount(9007199254740993),record[0],'CONFIRMED',1,'2'*64));state.record_operation('retained-intent','PAYMENT',dict(units='9007199254740993',recipient=address.text));claim=state._claim_once('retained-intent',expected_version=0)
# Storage-only readiness injection: no private keys, signing engine or broadcast.
with db._atomic() as conn:conn.execute("UPDATE wallet_sync SET state='READY',height=120,block_hash=?,revision=revision+1",('2'*64,))
state._reserve_inputs('retained-intent',(output,),generation=1,claim=claim)
original=json.loads((root/'.qualification/sdk9/live-transactions/node22-esm/STATE.json').read_text());raw=bytes.fromhex(original['chosen_signed_raw']);state._persist_signed('retained-intent',original['txid'],raw,claim=claim)
with db._atomic() as conn:
    conn.execute("UPDATE wallet_operations SET state='AMBIGUOUS',version=version+1 WHERE operation='retained-intent'");conn.execute("UPDATE wallet_sync SET state='RECONCILIATION',revision=revision+1");conn.execute("UPDATE sqlite_sequence SET seq=100003 WHERE name='wallet_addresses'")
db.close();expath=out/'exchange-source.sqlite';exchange=SQLiteExchangeStore(expath);eid=ExchangeIdentity('sdk9-storage',network);exchange.bind_instance(eid);exchange.bind_node(eid.instance_id,'node',dict(scope=network_scope(network),host='127.0.0.1',port=58875,scheme='http',wallet=None));exchange.bind_wallet(eid.instance_id,'watch','node','synthetic-watch-wallet',address.text,('monitoring',),'watch_only');exchange.record_operation(eid.instance_id,'node','retained-operation','observation',dict(units='9007199254740993'));exchange.suspend(eid.instance_id,exchange.claim(eid.instance_id,'retained-operation'));exchange.close()
def encode(value):
    if type(value) is int:return {'integer':str(value)}
    if type(value) is bytes:return {'bytes':value.hex()}
    return value
fixtures=[]
for kind,source_file,versions,application in [('wallet',source,range(1,16),WALLET_ID),('exchange',expath,range(1,22),EXCHANGE_ID)]:
    for version in versions:
        schema=getattr(ws,'SCHEMA_V'+str(version)) if kind=='wallet' else getattr(SQLiteExchangeStore,'_schema_v'+str(version));target=out/f'{kind}-v{version}.sqlite';tables=[sql.split()[2] for sql in schema if sql.startswith('CREATE TABLE ')];snapshot={}
        with sqlite3.connect(source_file) as current,sqlite3.connect(target) as old:
            for sql in schema:old.execute(sql)
            for table in tables:
                if table=='ex_storage_counts':continue
                columns=[row[1] for row in old.execute('PRAGMA table_info('+table+')')];rows=current.execute('SELECT '+','.join(columns)+' FROM '+table+' ORDER BY rowid').fetchall()
                if kind=='wallet' and table=='wallet_checkpoints' and version<6:rows=[row for row in rows if row[0]!='__sdk6_bootstrap']
                if kind=='exchange' and table=='ex_recon_state' and version<17:
                    new=[]
                    for row in rows:
                        values=list(row);position=columns.index('totals');totals=json.loads(values[position]);values[position]=json.dumps({k:totals[k] for k in ('incoming','outgoing','credits','network_fees','customer_charges','customer_network')},sort_keys=True,separators=(',',':'));new.append(tuple(values))
                    rows=new
                if rows:old.executemany('INSERT INTO '+table+' VALUES('+','.join('?' for _ in columns)+')',rows)
                # Totals and migration metadata intentionally change; ownership/claims/evidence do not.
                if table not in ('ex_recon_state','ex_event_sequence_guard'):
                    snapshot[table]=dict(columns=columns,rows=[[encode(v) for v in row] for row in rows])
            if 'ex_storage_counts'in tables:
                for table in tables:
                    if table!='ex_storage_counts':old.execute('INSERT INTO ex_storage_counts VALUES(?,(SELECT count(*) FROM '+table+'))',(table,))
            if kind=='wallet' and version>=4:
                old.execute('DELETE FROM sqlite_sequence')
                for name,seq in current.execute('SELECT name,seq FROM sqlite_sequence'):
                    if name in tables:old.execute('INSERT INTO sqlite_sequence(name,seq) VALUES(?,?)',(name,seq))
            old.execute('PRAGMA application_id='+str(application));old.execute('PRAGMA user_version='+str(version));assert old.execute('PRAGMA foreign_key_check').fetchone() is None
        target.chmod(0o600);fixtures.append(dict(kind=kind,version=version,file=str(target.relative_to(root)),sha256=sha(target),snapshot=snapshot,wallet_address_highwater=100003 if kind=='wallet' and version>=4 else None))
pointer.write_text(json.dumps(dict(schema_version=1,status='PREPARED',fixtures=fixtures,financial_fixture_scope='Storage-only synthetic observations; native custody/signing/chain readiness NOT qualified by these fixtures',original_signed_bytes_reused_sha256=hashlib.sha256(raw).hexdigest(),no_new_signature_or_financial_submission=True),indent=2)+'\n');pointer.chmod(0o600);print('PASS:36exacthistoricalschemasprepared; originalsignedbytes/reservations/claims preserved;0newsignatures/blocks/submissions')
