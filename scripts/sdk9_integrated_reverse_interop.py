#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintainer-only verification of newly executed Node signatures; no application Python dependency."""
import argparse,hashlib,json
from pathlib import Path
from mercatura.crypto import NativeLibrary
ROOT=Path(__file__).resolve().parents[1];OUT=ROOT/'.qualification/sdk9/integrated'
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def main():
 parser=argparse.ArgumentParser();parser.add_argument('--scope',choices=['source22','final'],default='final');args=parser.parse_args()
 oracle=ROOT/'.qualification/sdk9/native/interop-python.json';expected=json.loads(oracle.read_text());native=NativeLibrary(str(ROOT/'build/sdk7-native-install/lib/libmercatura.so'))
 files=sorted((ROOT/'.qualification/sdk9/native/interop-node').glob('node-*-integrated-*.json'))
 if args.scope=='source22':files=[p for p in files if p.name=='node-22.24.0-integrated-source-22.json'];assert len(files)==1
 else:
  assert {p.name for p in files}=={f'node-{version}-integrated-{kind}.json'for version,major in[('22.24.0',22),('24.24.0',24)]for kind in[f'source-{major}',f'{major}-esm',f'{major}-cjs']}
 results=[]
 for path in files:
  actual=json.loads(path.read_text());assert len(actual['contexts'])==3
  for wanted,found in zip(expected['contexts'],actual['contexts'],strict=True):
   assert wanted['kind']==found['kind']and wanted['public']==found['public']
   with native.public_key(bytes.fromhex(found['public']))as public:assert public.verify(bytes.fromhex(expected['message']),bytes.fromhex(found['signature']),context=bytes.fromhex(wanted['context']))
  assert actual['group_records_mac']==expected['group_records_mac'];results.append(dict(path=str(path.relative_to(ROOT)),sha256=sha(path),verified_signatures=3))
 result=dict(schema_version=1,status='PASS',scope=args.scope,oracle_sha256=sha(oracle),contexts=len(files),verified_signatures=3*len(files),results=results,python_role='Maintainer-only independent accepted-binding verifier; never a Node application runtime',native_backend_unchanged=True)
 output=OUT/('NATIVE_REVERSE_INTEROP_SOURCE22.json'if args.scope=='source22'else'NATIVE_REVERSE_INTEROP_FINAL.json');assert not output.exists(),'Preserve previous execution evidence';output.write_text(json.dumps(result,indent=2)+'\n');output.chmod(0o600);print(f'PASS independently verified{3*len(files)} current Node signatures in{len(files)} contexts; original interoperability receipts unchanged')
if __name__=='__main__':main()
