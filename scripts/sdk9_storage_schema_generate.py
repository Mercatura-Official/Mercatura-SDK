# SPDX-License-Identifier: MIT
"""Maintainer-only extraction of accepted SQL, never a package runtime dependency."""
import json,hashlib,sqlite3,os,uuid
from pathlib import Path
from mercatura.wallet import independent_store as w
from mercatura.wallet.independent import WalletIdentity,WalletKind
from mercatura.network import network_parameters
from mercatura.exchange.store import SQLiteExchangeStore,APPLICATION_ID as EX_ID,SCHEMA_VERSION as EX_VERSION
from mercatura.transactions import SubmissionJournal
from mercatura.events.store import SQLiteEventStore
root=Path(__file__).resolve().parents[1];out=root/'.qualification/sdk9/storage/schema-oracle';out.mkdir(parents=True,exist_ok=True,mode=0o700)
def metadata(file):
    with sqlite3.connect(file) as db:return [dict(type=t,name=n,sql=s) for t,n,s in db.execute("SELECT type,name,sql FROM sqlite_master WHERE sql IS NOT NULL AND name NOT LIKE 'sqlite_%' ORDER BY type,name")]
files={k:out/(k+'.sqlite') for k in ['wallet','exchange','journal','events']}
if not files['wallet'].exists():w.WalletDatabase(files['wallet'],identity=WalletIdentity(str(uuid.uuid4()),WalletKind.WATCH_ONLY,network_parameters('regtest'))).close()
if not files['exchange'].exists():SQLiteExchangeStore(files['exchange']).close()
if not files['journal'].exists():SubmissionJournal(files['journal']).close()
if not files['events'].exists():SQLiteEventStore(files['events'],dict(source_id='sdk9-schema-oracle',stream_id='synthetic')).close()
catalogue={}
for kind in files:
    m=metadata(files[kind]);tables=[v['sql'] for v in m if v['type']=='table'];catalogue[kind]=dict(version=16 if kind=='wallet' else 22 if kind=='exchange' else 3,application=w.APPLICATION_ID if kind=='wallet' else EX_ID if kind=='exchange' else 0,objects=m,tables=tables)
    if kind=='wallet':catalogue[kind]['history']={str(i):list(getattr(w,'SCHEMA_V'+str(i))) for i in range(1,16)}
    elif kind=='exchange':catalogue[kind]['history']={str(i):list(getattr(SQLiteExchangeStore,'_schema_v'+str(i))) for i in range(1,22)}
    else:catalogue[kind]['history']={}
# Deduplicate statement text across historical snapshots; no duplicate SQL bodies.
statements=[];ids={}
def statement(s):
    if s not in ids:ids[s]=len(statements);statements.append(s)
    return ids[s]
for v in catalogue.values():
    v['tables']=[statement(s) for s in v['tables']]
    for row in v['objects']:row['sql']=statement(row['sql'])
    v['history']={k:[statement(s) for s in rows] for k,rows in v['history'].items()}
value=dict(statements=statements,stores=catalogue)
source_paths=sorted(set(['sdk/python/src/mercatura/transactions/journal.py','sdk/python/src/mercatura/events/store.py','sdk/python/src/mercatura/exchange/store.py','sdk/python/src/mercatura/exchange/merchant_schema.py','sdk/python/src/mercatura/exchange/reconciliation.py',*[str(p.relative_to(root)) for p in (root/'sdk/python/src/mercatura/wallet').glob('*schema.py')],'sdk/python/src/mercatura/wallet/independent_store.py']))
provenance=dict(schema_version=1,authoritative_python_receipt='b534ecedce97c4fef61610d289ff28c2e6f4a9c0',source_sha256={p:hashlib.sha256((root/p).read_bytes()).hexdigest() for p in source_paths},statements=len(statements),objects={k:len(v['objects']) for k,v in catalogue.items()},runtime_python_required=False)
text='// SPDX-License-Identifier: MIT\n// Generated from accepted Python SQL by scripts/sdk9_storage_schema_generate.py.\nexport interface SchemaObject{readonly type:string;readonly name:string;readonly sql:number;}\nexport interface StoreSchema{readonly version:number;readonly application:number;readonly objects:readonly SchemaObject[];readonly tables:readonly number[];readonly history:Readonly<Record<string,readonly number[]>>;}\nexport const STORAGE_SCHEMAS:{readonly statements:readonly string[];readonly stores:Readonly<Record<\'wallet\'|\'exchange\'|\'journal\'|\'events\',StoreSchema>>}='+json.dumps(value,separators=(',',':'))+';\n'
(root/'sdk/typescript/src/storage-schemas.ts').write_text(text)
(root/'docs/implementation/sdk9/SDK9_8_SCHEMA_PROVENANCE.json').write_text(json.dumps(provenance,indent=2)+'\n')
print('PASS: accepted SQL exported; statements='+str(len(statements))+'; objects='+json.dumps(provenance['objects'])+'; no private database content exported')
