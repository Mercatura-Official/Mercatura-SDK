#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only verification oracle; no Python dependency in Node applications."""
import hashlib,json,sqlite3,os
from pathlib import Path
from mercatura.crypto import NativeLibrary
from mercatura.wallet.independent_store import _decode,WalletDatabase
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.backup import restore_backup,create_backup
from mercatura.transactions.wire import decode_transaction
from mercatura.transactions.authorization import standard_auth_digest,STANDARD_CONTEXT
from mercatura.transactions.models import SpentOutput
from mercatura.transactions.psbt import StandardPSBT
from mercatura.blockchain.utxo import OutPoint
from mercatura.amounts import Amount,FeeRate,FeeLimits
ROOT=Path(__file__).resolve().parents[1];OUT=ROOT/'.qualification/sdk9/wallet-interop';OUT.mkdir(mode=0o700,parents=True,exist_ok=True);NATIVE=ROOT/'build/sdk7-native-install/lib/libmercatura.so'
def digest(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def write(path,value):
 with path.open('x') as f:json.dump(value,f,sort_keys=True,indent=2);f.write('\n');f.flush();os.fsync(f.fileno())
 path.chmod(0o600)
def main():
 if (OUT/'PYTHON_RESULT.json').exists():raise RuntimeError('Preserve existing interoperability evidence; verify its hashes rather than repeating custody restoration')
 native=NativeLibrary(str(NATIVE));vectors=[];sources=[]
 for prefix in ('standard-','imported-'):
  candidates=sorted((ROOT/'.qualification/sdk9/wallet-signing').glob(prefix+'*/wallet.sqlite'))
  for file in candidates:
   with sqlite3.connect(file.as_uri()+'?mode=ro',uri=True) as db:
    payload=db.execute('SELECT payload FROM wallet_identity').fetchone()[0];identity=_decode(payload)
    row=db.execute('SELECT unsigned_raw,request FROM wallet_constructions').fetchone();held=db.execute('SELECT raw FROM wallet_signed_evidence').fetchone()
   if row is None or held is None:continue
   unsigned=decode_transaction(row[0]);signed=decode_transaction(held[0]);request=json.loads(row[1]);spent=tuple(SpentOutput(OutPoint(v['txid'],v['vout']),Amount(v['units']),bytes.fromhex(v['script'])) for v in request['selected']);digests=[]
   for index,item in enumerate(signed.inputs):
    calculated=standard_auth_digest(native,identity.network,unsigned,spent,index);digests.append(calculated.hex())
    with native.public_key(item.witness[1]) as public:
     assert public.verify(calculated,item.witness[0],context=STANDARD_CONTEXT)
     assert b'\x52\x20'+public.standard_commitment()==spent[index].script
   vectors.append(dict(kind=prefix.rstrip('-'),genesis=identity.network.genesis_hash,unsigned=row[0].hex(),signed=held[0].hex(),spent=[dict(txid=o.outpoint.txid,index=str(o.outpoint.index),units=str(o.amount.units),script=o.script.hex()) for o in spent],digests=digests));sources.append(dict(path=str(file.relative_to(ROOT)),sha256=digest(file)));break
  else:raise RuntimeError('Required original Node signature evidence unavailable: '+prefix)
 psbt_source=None
 for file in sorted((ROOT/'.qualification/sdk9/wallet-signing').glob('psbt-*/wallet.sqlite')):
  with sqlite3.connect(file.as_uri()+'?mode=ro',uri=True) as db:
   row=db.execute("SELECT payload FROM wallet_psbt_artifacts WHERE kind='SIGNED' ORDER BY sequence DESC LIMIT 1").fetchone();held=db.execute('SELECT raw FROM wallet_signed_evidence').fetchone()
   if row is None or held is None:continue
   identity=_decode(db.execute('SELECT payload FROM wallet_identity').fetchone()[0]);psbt=StandardPSBT.parse(row[0]);raw=psbt.finalize(native,identity.network,limits=FeeLimits(Amount(100),FeeRate(1,1)));assert raw==held[0]
   psbt_source=dict(path=str(file.relative_to(ROOT)),sha256=digest(file),payload_sha256=hashlib.sha256(row[0]).hexdigest());break
 assert psbt_source
 backups=sorted((ROOT/'.qualification/sdk9/wallet-signing').glob('backup-private-*/wallet.mca6'));assert backups
 source=backups[0];original=source.parent/'wallet.sqlite'
 with WalletDatabase(original) as database:network=database.identity.network;expected=database.identity
 restored=restore_backup(source,OUT/'python-restored-node',b'separate-synthetic-backup-password',network,native=native,authorize=True)
 with EncryptedWallet(WalletDatabase(restored/'wallet.sqlite'),native,automatic_lock_seconds=0) as wallet:
  wallet.unlock(b'separate-synthetic-backup-password');assert wallet.identity==expected
  with wallet.database._atomic(write=False) as db:addresses=db.execute('SELECT count(*) FROM wallet_addresses').fetchone()[0];imports=db.execute('SELECT count(*) FROM encrypted_imports').fetchone()[0]
  receipt=create_backup(wallet,OUT/'python-generated.mca6',b'cross-language-synthetic-password',authorize=True)
 assert addresses==2 and imports==1
 write(OUT/'vectors-python.json',dict(schema_version=1,vectors=vectors,python_backup=str(receipt.path),backup_password_test_only='cross-language-synthetic-password'))
 write(OUT/'PYTHON_RESULT.json',dict(status='PASS',node_signatures_independently_verified=sum(len(v['digests']) for v in vectors),node_authorization_vectors=len(vectors),node_psbt_finalization_identical=True,psbt_source=psbt_source,source_databases=sources,node_backup_source=dict(path=str(source.relative_to(ROOT)),sha256=digest(source)),node_backup_restored_by_python=True,restored_addresses=addresses,restored_encrypted_imports=imports,python_backup=dict(path=str(receipt.path.relative_to(ROOT)),sha256=digest(receipt.path)),oracle_sha256=digest(OUT/'vectors-python.json'),native_sha256=digest(NATIVE),scope='Offline supported format interoperability only; no direct concurrent/live database interchange claim',python_is_qualification_oracle_only=True))
 print('PASS: Python verified2Node StandardPQ authorizations, identical PSBT finalization, and authenticated Node backup restoration; persisted Python backup for Node verification')
if __name__=='__main__':main()
