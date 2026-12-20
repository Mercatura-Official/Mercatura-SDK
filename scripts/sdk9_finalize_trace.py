#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Close current SDK9 trace metadata without changing historical component evidence."""
import hashlib,json,re
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];DOC=ROOT/'docs/implementation/sdk9'
def read(p):return json.loads(p.read_text())
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def main():
 acceptance=read(DOC/'SDK9_ACCEPTANCE_RECORDS.json');assert acceptance['sdk9_accepted_percent']==98
 qualified=read(DOC/'SDK9_15_QUALIFICATION.json');assert qualified['unique_current_framework_cases']==525
 path=DOC/'SDK9_10_REQUIREMENTS_TRACEABILITY.json';trace=read(path);public={e['name']:e for e in read(DOC/'SDK9_PUBLIC_SIGNATURES.json')['exports']};root_exports=0;internal=0
 for entry in trace['entries']:
  target=entry['typescript'];name=target.removeprefix('@mercatura/sdk.')
  if name in public:
   sources=[public[name]['source']];visibility='CONTROLLED_ROOT_EXPORT';root_exports+=1
  else:
   if target=='@mercatura/sdk.freezeJSON (internal)':target='sdk/typescript/src/rpc-models.ts.freezeJSON (package internal)';entry['typescript']=target
   elif target=='@mercatura/sdk.requireWalletReady (internal)':target='sdk/typescript/src/wallet-readiness.ts.requireWalletReady (package internal)';entry['typescript']=target
   match=re.search(r'sdk/typescript/src/[A-Za-z0-9-]+\.ts',target)
   if match:sources=[match.group(0)]
   elif target.startswith('wallet-group-signing.ownedGroupKey'):sources=['sdk/typescript/src/wallet-group-signing.ts']
   elif target.startswith('wallet-group-store.GroupStore'):sources=['sdk/typescript/src/wallet-group-store.ts']
   elif target=='WalletDatabase transactional wallet16 migration and existing schema constraints':sources=['sdk/typescript/src/wallet-database.ts','sdk/typescript/src/storage-migration.ts','sdk/typescript/src/storage-schemas.ts']
   else:raise AssertionError(('Unresolved final implementation source',entry['python'],target))
   visibility='PACKAGE_INTERNAL_OR_COMPOSED_EQUIVALENT';internal+=1
  entry['typescript_current_source_sha256']={source:sha(ROOT/source)for source in sources}
  for source,digest in entry['typescript_current_source_sha256'].items():assert qualified['typescript_source_sha256'][source]==digest
  entry['typescript_visibility']=visibility;entry['typescript_current_status']='QUALIFIED_SDK9_FINAL_SYNCHRONIZATION_PENDING';entry['typescript_final_qualification']=['SDK9_15_QUALIFICATION.json','SDK9_16_QUALIFICATION.json'];entry['go_status']='NOT_STARTED_OWNER_PAUSED';assert entry['go']is None
 trace.update(sdk9_status='QUALIFIED_FINAL_AUDIT_AND_SYNCHRONIZATION_PENDING',sdk10_status='NOT_STARTED_OWNER_PAUSED',owner_stop_amendment='SDK9_STOP_AMENDMENT.json',typescript_current_trace=dict(entries=405,root_exports=root_exports,internal_or_composed_equivalents=internal,current_sources_verified=True,historical_component_evidence_preserved=True),scope='AcceptedPython405declarations mapped to actual TypeScript controlled exports or explicitly identified qualified internal/composed equivalents;902publicclassmethod names separately audited. All original source/evidence fields remain historical. Go is unstarted under owner stop amendment.')
 assert len(trace['entries'])==405 and(root_exports,internal)==(371,34);path.write_text(json.dumps(trace,indent=2)+'\n')
 print('PASS final405trace sources:371controlledroot/34explicitinternal-composed equivalents;currentSDK9.15hashesverified;GoNOT_STARTED')
if __name__=='__main__':main()
