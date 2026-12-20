#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Accepted Python verifies Go/TypeScript native exports; public synthetic fixture material only."""
import datetime,hashlib,json,os
from pathlib import Path
from mercatura.crypto import NativeLibrary
ROOT=Path(__file__).resolve().parents[1]
def main():
 native=NativeLibrary(ROOT/'build/sdk7-native-install/lib/libmercatura.so.1.0.0');root=ROOT/'.qualification/sdk10/native/interop';reports=[]
 for path in [root/'GO_EXPORT_attempt2.json',root/'TS_EXPORT.json']:
  v=json.loads(path.read_text());checks=0
  for row in v['signatures']:
   with native.public_key(bytes.fromhex(row['public']))as public:assert public.verify(bytes.fromhex(row['message']),bytes.fromhex(row['signature']),context=bytes.fromhex(row['context']));checks+=1
  for row in v['portable']:
   seed,metadata=native.import_portable(bytes.fromhex(row['record']),bytes.fromhex(v['genesis']),format=row['format'])
   with seed:assert seed.export_secret(consent=True).hex()==v['seed'];checks+=1
  row=v['encryption']
  with native.unwrap_wallet_key(bytes.fromhex(row['password']),bytes.fromhex(row['key_context']),bytes.fromhex(row['wrapped']))as key:
   with key.open_seed(bytes.fromhex(row['seed_context']),bytes.fromhex(row['sealed']))as seed:assert seed.export_secret(consent=True).hex()==v['seed'];checks+=1
   assert key.open_chunk(bytes.fromhex(row['chunk']),bytes.fromhex(row['backup_context'])).hex()==row['plaintext'];checks+=1
  reports.append(dict(source=path.name,status='PASS',signature_verifications=len(v['signatures']),checks=checks,sha256=hashlib.sha256(path.read_bytes()).hexdigest()))
 out=root/'PYTHON_REVERSE_RESULT.json';out.write_text(json.dumps(dict(status='PASS',recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),contexts=reports,production_secrets_used=False),indent=2)+'\n');os.chmod(out,0o600);print('PASS accepted Python reverse verification:',sum(r['checks']for r in reports),'checks;32Go/TypeScript signatures plus portable/custody/backup formats')
if __name__=='__main__':main()
