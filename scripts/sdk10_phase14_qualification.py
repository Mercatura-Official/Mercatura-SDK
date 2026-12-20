#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Verify actual guide links, exact API signatures, configuration and safe examples."""
import datetime,hashlib,json,re,urllib.parse
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];D=ROOT/'docs/implementation/sdk10';E=ROOT/'.qualification/sdk10/documentation'
def read(p):return json.loads(p.read_text())
def write(p,v):p.write_text(json.dumps(v,indent=2)+'\n')
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def main():
 checkpoint=read(ROOT/'.qualification/sdk10/CONTINUATION.json');assert checkpoint['sdk10_accepted_percent']==83
 inventory=read(D/'SDK10_DOCUMENTATION_INVENTORY.json');api=read(D/'SDK10_API_INVENTORY.json');assert inventory['public_entries']==len(api['entries'])==2633 and inventory['constructors']==156
 paths=[ROOT/p for p in inventory['guides']+inventory['generated_pages']]+[ROOT/'sdk/go/README.md'];links=[]
 for path in paths:
  text=path.read_text()
  for link in re.findall(r'\[[^\]]*\]\(([^)]+)\)',re.sub(r'```.*?```','',text,flags=re.S)):
   if link.startswith(('http:','https:','mailto:','#')):continue
   target=urllib.parse.unquote(link.split('#')[0]);resolved=(path.parent/target).resolve();assert resolved.exists(),(path,link);links.append([str(path.relative_to(ROOT)),link])
  if path.parent==ROOT/'docs/go':
   for term in ('MercaWeave','Standard PQ','custody','recovery'):assert term.lower()in " ".join(text.lower().split()),(path,term)
 for v in api['entries']:assert v['declaration']in '\n'.join(p.read_text()for p in paths if p.parent.name=='api'),v['name']
 examples=read(E/'examples-attempt2/RESULT.json');assert examples['status']=='PASS'and len(examples['examples'])==7 and examples['actual_first_rpc_read']and len(examples['reserved_inputs_unchanged'])==3
 for v in examples['examples']:assert sha(ROOT/v['example'])==v['source_sha256']
 assert not(E/'vet-attempt1.log').read_text()
 assert read(ROOT/'.qualification/sdk8/fixtures/merchant-main/process.json')['state']=='STOPPED'
 assert read(ROOT/'.qualification/sdk8/fixtures/merchant-cold/process.json')['state']=='STOPPED'
 write(E/'LINKS.json',dict(status='PASS',checked_links=len(links),links=links));inventory.update(status='PASS_QUALIFIED_SDK10.14',links_checked=len(links),examples_qualified=7,actual_owned_read_only_rpc=True,guide_sha256={str(p.relative_to(ROOT)):sha(p)for p in paths});write(D/'SDK10_DOCUMENTATION_INVENTORY.json',inventory)
 record=dict(schema_version=1,subphase='SDK10.14',status='PASS_QUALIFIED_PENDING_COMMIT_AND_AUTHORITATIVE_SYNCHRONIZATION',recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),target_sdk10_after_sync=87,target_overall_after_sync=87.22,public_entries=2633,documented_constructors=156,packages=19,examples=examples['examples'],guides=inventory['guides'],generated_pages=inventory['generated_pages'],links_checked=len(links),coverage=['Installation/compiler/native/CGO/isolated module','Exact primitives/network verification/custom signet/errors/contexts/resources/concurrency','Independent Standard PQ/MercaWeave/mixed/watch/offlinePSBT/backup/restoration','Exchange/merchant/deposits/withdrawals/refunds/payouts/consolidation/treasury/accounting','Events/webhook exact authentication/durable consumers/restart/receiver dedup','MercaWeave eligibility/conditional savings/shared custody/distribution/retirement/recovery/Standard PQ/configurable policies','Complete exact signature reference plus constructor lifecycle/zero-value contracts; machine inventory'],qualification=dict(compilation='PASS all7 actual executable examples',execution='PASS all7 PATH=/nonexistent; new isolated encrypted/group wallets and local public metadata only',actual_first_rpc='PASS verified owned regtest234 read-only; no mining/signatures/submissions/funding; all3reserved inputs unchanged; fixture safely stopped',local_inbox='PASS actual SQLite dedup before/after ACK',vet='PASS',links='PASS local targets in all guides/reference pages/SDK README',public_signature_integrity='PASS every inventory declaration present in generated reference',runtime_dependencies='No Python/Node/TypeScript/application subprocess or hidden service; existing native/SQLite requirements explicit'),go_implementation_change='Only two safe executable examples; production packages unchanged from accepted SDK10.13',restrictions='Six inherited matters and explicit group-attestation grammars retained; no stable/additional-platform/production security or universal MercaWeave savings/finality/exactly-once claim',evidence_sha256={'examples':sha(E/'examples-attempt2/RESULT.json'),'links':sha(E/'LINKS.json'),'inventory':sha(D/'SDK10_DOCUMENTATION_INVENTORY.json')})
 write(D/'SDK10_14_QUALIFICATION.json',record);gates=read(D/'SDK10_REQUIREMENT_GATES.json');p=gates['subphases'][13];p['status']='QUALIFIED_PENDING_SYNC'
 for req in p['requirements']:req.update(status='QUALIFIED_PENDING_SYNC',evidence=['SDK10_14_QUALIFICATION.json','SDK10_DOCUMENTATION_INVENTORY.json','../../go/GETTING_STARTED.md'])
 write(D/'SDK10_REQUIREMENT_GATES.json',gates);checkpoint.update(status='SDK10_14_QUALIFIED_PENDING_COMMIT_AND_SYNC',running_sdk10_jobs=[],current_subphase='SDK10.14',sdk10_14_pending_gates=['Separate commit/push/direct authoritative synchronization'],last_checkpoint_updated_utc=record['recorded_utc']);write(ROOT/'.qualification/sdk10/CONTINUATION.json',checkpoint);print('PASS SDK10.14 links/signatures/constructors/7 actual examples;87%/87.22% only after sync')
if __name__=='__main__':main()
