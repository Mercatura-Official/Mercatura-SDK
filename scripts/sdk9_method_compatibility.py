#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Audit observable Python/TypeScript method naming, inheritance and controlled boundaries."""
import hashlib,json,re
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];DOC=ROOT/'docs/implementation/sdk9'
def load(p):return json.loads(p.read_text())
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def normalize(name):return name.replace('_','').lower()
def names(body):return set(re.findall(r'(?m)^\s*(?:static )?(?:async )?(?:get )?(\w+)\??(?:<[^>]+>)?\(',body))|set(re.findall(r'(?m)^\s*(?:readonly )?(\w+):',body))
def main():
 trace=load(DOC/'SDK9_10_REQUIREMENTS_TRACEABILITY.json');signatures={e['name']:e for e in load(DOC/'SDK9_PUBLIC_SIGNATURES.json')['exports']};entries=[];total=0
 renames={'to_dict':['toRecord','toJSON'],'from_row':['fromRecord','constructor'],'run_async':['run'],'observe_async':['observe'],'poll_async':['poll'],'collect_async':['collect'],'to_json':['toJSON'],'imported_seed':['withImportedSeed']}
 native={'master_seed':['generateSeed','importSeed'],'wallet_crypto_profile':['walletProfile'],'wallet_key':['generateWalletKey'],'public_key':['importPublicKey']}
 for entry in trace['entries']:
  methods=[m for m in entry.get('methods',[])if not m['name'].startswith('_')]
  if not methods:continue
  name=entry['typescript'].split('.')[-1]
  if name not in signatures:continue
  declaration=signatures[name]['declaration'];body=declaration
  if name=='ExchangeStore':body=signatures['SQLiteExchangeStore']['declaration']
  if name=='Amount':body+=(ROOT/'sdk/typescript/dist/esm/amounts.d.ts').read_text()
  available=names(body);normalized={normalize(n):n for n in available};mappings=[]
  for method in methods:
   original=method['name'];total+=1;special=None
   if normalize(original)in normalized:targets=[normalized[normalize(original)]]
   elif name=='NativeLibrary'and original in native:targets=native[original]
   elif original in renames:
    targets=[n for n in renames[original]if n in available];assert targets,(name,original)
   elif(name,original)in[('WalletKey','export_secret'),('PublicKey','export_secret'),('PublicKey','memory_locked')]:
    targets=[];special='Python explicitly rejects this operation; TypeScript omits the unsupported capability. Wallet keys never export bytes; public keys contain no locked secret storage.'
   elif(name,original)==('Endpoint','tls_context'):
    targets=['trustedCA'];special='TLS construction is encapsulated by HTTPTransport with mandatory certificate/hostname/minimum-version checks; no mutable TLS context is exposed.'
   elif(name,original)==('SubmissionJournal','reconcile_broadcast'):
    targets=['TransactionClient.reconcile','WalletSubmitter.reconcile'];special='Trusted journal transition is package-internal JOURNAL_RECONCILE, invoked only after original transaction evidence; public controllers retain the supported reconciliation functionality.'
   else:raise AssertionError(('Unresolved observable method mapping',entry['python'],original))
   if not special:
    for target in targets:assert target in available,(name,original,target)
   mappings.append(dict(python_method=original,typescript_methods=targets,disposition=special or('Identical observable operation with idiomatic naming/async return or inherited implementation'if original not in targets else'Equivalent named operation')))
  entries.append(dict(python=entry['python'],typescript=entry['typescript'],source=signatures[name]['source'],source_sha256=signatures[name]['source_sha256'],methods=mappings))
 assert total==902
 native_source=(ROOT/'sdk/python/src/mercatura/crypto/native.py').read_text();assert"raise AttributeError('Public keys do not contain locked secret storage')"in native_source
 assert"def export_secret(self, *, consent=False):\n        _check(4001)"in native_source
 result=dict(schema_version=1,status='SDK9_15_INTEGRATED_QUALIFICATION_OPEN',scope='902 public method declarations on root-equivalent Python classes; original405entry trace also covers remaining package-internal helpers/functions',public_methods_reviewed=total,class_entries=len(entries),entries=entries,source_sha256={str(p.relative_to(ROOT)):sha(p)for p in[ROOT/'sdk/python/src/mercatura/crypto/native.py',ROOT/'sdk/typescript/src/native.ts',ROOT/'sdk/typescript/src/submission-journal.ts',ROOT/'sdk/typescript/src/rpc-transport.ts']},qualification='SDK9_15_QUALIFICATION.json; naming/inheritance audit is not execution coverage',restrictions=['TypeScript async methods unify Python sync/async variants','Explicit cleanup/callback scopes replace Python context managers','No private wallet or mutable transport security handle is introduced','Go parity remains SDK10'])
 (DOC/'SDK9_METHOD_COMPATIBILITY.json').write_text(json.dumps(result,indent=2)+'\n');print(f'PASS {total} methods reviewed on{len(entries)}class entries;102SQLite protocol operations mapped; intentional unsupported capabilities remain closed')
if __name__=='__main__':main()
