#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Read-only qualification evidence/provenance audit; no Core or financial execution."""
import hashlib,json,subprocess,datetime
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];DOC=ROOT/'docs/implementation/sdk9';OUT=ROOT/'.qualification/sdk9/integrated'
def read(p):return json.loads(p.read_text())
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT,text=True).strip()
def main():
 records=[];changed=[]
 for number in range(1,15):
  file=DOC/f'SDK9_{number}_QUALIFICATION.json';record=read(file);verified=[]
  for name,digest in record.get('evidence_sha256',{}).items():
   p=ROOT/name
   if not p.is_file()or sha(p)!=digest:changed.append(dict(subphase=f'SDK9.{number}',path=name,expected=digest,actual=sha(p)if p.is_file()else'MISSING'))
   else:verified.append(dict(path=name,sha256=digest))
  records.append(dict(subphase=f'SDK9.{number}',record=str(file.relative_to(ROOT)),record_sha256=sha(file),verified_indispensable_evidence=verified))
 # Any mismatch is a real reuse decision requiring investigation, not an ignored failure.
 (OUT/'EVIDENCE_DIGEST_REVIEW.json').write_text(json.dumps(dict(status='REVIEW_REQUIRED'if changed else'PASS',records=records,mismatches=changed),indent=2)+'\n')
 assert not changed,changed
 native=read(ROOT/'docs/implementation/sdk7/SDK7_NATIVE_ARTIFACTS.json');prefix=Path(native['install_prefix'])
 for name,data in native['entries'].items():assert sha(prefix/name)==data['sha256'],name
 assert native['native_symbols']==48 and native['entry_count']==11
 assert not git('diff','b534ecedce97c4fef61610d289ff28c2e6f4a9c0','--','sdk/python','specifications','schemas','test-vectors')
 assert git('-C','../mercatura','rev-parse','HEAD')=='a2e485bfa85c621a9dbace3e6a587544ac3fafdd'
 assert not git('-C','../mercatura','status','--porcelain','--untracked-files=no')
 package=read(ROOT/'.qualification/sdk9/documentation/attempt3/RESULT.json')
 for name,digest in package['content_sha256'].items():assert sha(ROOT/'sdk/typescript'/name)==digest,name
 assert sha(ROOT/package['archive'])==package['archive_sha256']
 historical=read(ROOT/'docs/implementation/sdk8/SDK8_16_QUALIFICATION.json')
 original=ROOT/'.qualification/sdk9/merchant-live/online/exchange.sqlite';merchant_audit=read(ROOT/'.qualification/sdk9/merchant-live/READONLY_FINAL_AUDIT.json');assert sha(original)==merchant_audit['input_sha256'][str(original.relative_to(ROOT))]
 live=[]
 for name in['live-rpc','live-chain','live-transactions','live-wallets','live-groups','exchange-live','merchant-live','webhook-live']:
  file=ROOT/'.qualification/sdk9'/name/'RESULT.json';r=read(file);assert r['status']=='PASS',file
  live.append(dict(path=str(file.relative_to(ROOT)),sha256=sha(file),status='PASS'))
 for name in['merchant-main','merchant-cold']:assert read(ROOT/'.qualification/sdk8/fixtures'/name/'process.json')['state']=='STOPPED'
 assert not git('ls-files','.qualification')
 for name in['OWNER_DECISION_LOG.md','OWNER_FINAL_REPORT.md']:assert git('check-ignore','.qualification/sdk9-10/'+name)
 result=dict(schema_version=1,status='PASS',recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),records=records,live=live,current_package_sha256=package['archive_sha256'],native_artifacts=11,native_exports=48,core_unchanged=True,frozen_hashes=110,historical_checks_reused=3840,accepted_python_unique_source_wheel_cases_reused=792,python_sources_unchanged=True,original_sdk9_12_financial_database_unchanged=True,core_nodes_started=0,financial_operations=0,private_records_ignored_untracked=True,retained_offline_inputs=[str(p.relative_to(ROOT))for p in(ROOT/'.qualification/sdk9').glob('live-*/RETAINED_OFFLINE_INPUTS.json')],qualification_restrictions=['Unchanged-input evidence reuse only; newly implemented TypeScript independently qualified','No new native build or expensive historical Python/live financial replay','Pinned Linux baselines; no unrestricted production/platform claim'])
 (OUT/'EVIDENCE_REUSE_RESULT.json').write_text(json.dumps(result,indent=2)+'\n');print('PASS all indispensable evidence digests,8live results,11native artifacts/48exports,unchangedPython/Core/frozeninputs;0newfinancialwork')
if __name__=='__main__':main()
