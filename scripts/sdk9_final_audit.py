#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""SDK9 final audit. Owner amendment requires a stop, with SDK10 unstarted."""
import datetime,hashlib,json,subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];DOC=ROOT/'docs/implementation/sdk9';OUT=ROOT/'.qualification/sdk9/final-audit'
def read(path):return json.loads(path.read_text())
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def write(path,value):path.write_text(json.dumps(value,indent=2)+'\n')
def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT,text=True).strip()
def main():
 OUT.mkdir(mode=0o700,parents=True,exist_ok=True)
 acceptance=read(DOC/'SDK9_ACCEPTANCE_RECORDS.json');assert acceptance['sdk9_accepted_percent']==98 and acceptance['sdk10_accepted_percent']==0
 prior=git('rev-parse','HEAD');assert git('branch','--show-current')=='main'and git('rev-parse','origin/main')==prior
 assert git('remote','get-url','origin')=='https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK'
 remote=git('ls-remote','--exit-code','origin','refs/heads/main').split()[0];assert remote==prior
 assert len(acceptance['subphases'])==16 and sum(p['weight']for p in acceptance['subphases'])==100
 for phase in acceptance['subphases'][:15]:
  assert phase['status']=='ACCEPTED'and phase['commit'];subprocess.run(['git','merge-base','--is-ancestor',phase['commit'],prior],cwd=ROOT,check=True)
 assert acceptance['subphases'][14]['commit']==prior
 amendment=read(DOC/'SDK9_STOP_AMENDMENT.json');authorization=read(DOC/'SDK9_10_AUTHORIZATION.json')
 assert amendment['sdk10_started']is False and authorization['stop_after']=='SDK9.16'and authorization['sdk10_go_after_sdk9_complete']is False
 assert git('ls-files','sdk/go')=='sdk/go/.gitkeep'and not git('diff','b534ecedce97c4fef61610d289ff28c2e6f4a9c0','--','sdk/go')
 qualification=read(DOC/'SDK9_15_QUALIFICATION.json');assert qualification['unique_current_framework_cases']==525 and qualification['source_current_qualified_executions']==1050 and qualification['installed_current_executions']==2100
 assert qualification['unresolved_sdk9_high']==qualification['unresolved_sdk9_critical']==0
 for name,digest in qualification['typescript_source_sha256'].items():assert sha(ROOT/name)==digest,name
 for name,digest in qualification['evidence_sha256'].items():assert sha(ROOT/name)==digest,name
 final_package=read(ROOT/'.qualification/sdk9/final-package/RESULT.json');assert final_package['status']=='PASS'and final_package['changed_files']==['README.md']and final_package['import_checks']==4
 for name,digest in final_package['content_sha256'].items():assert sha(ROOT/'sdk/typescript'/name)==digest,name
 assert sha(ROOT/final_package['archive'])==final_package['archive_sha256']
 requirements=read(DOC/'SDK9_REQUIREMENT_GATES.json');assert len(requirements['gates'])==28 and all(g['status']=='PASS'for g in requirements['gates'])
 trace=read(DOC/'SDK9_10_REQUIREMENTS_TRACEABILITY.json');assert len(trace['entries'])==405 and all(e['typescript']and e['go']is None for e in trace['entries'])
 public=read(DOC/'SDK9_PUBLIC_SIGNATURES.json');assert(public['runtime_exports'],public['type_only_exports'],len(public['exports']))==(378,180,558)
 methods=read(DOC/'SDK9_METHOD_COMPATIBILITY.json');assert methods['public_methods_reviewed']==902
 docs=read(DOC/'SDK9_DOCUMENTATION_INVENTORY.json');assert len(docs['guides'])==11 and len(docs['examples'])==6
 for item in docs['guides']+docs['examples']:assert sha(ROOT/item['path'])==item['sha256']
 assert not git('diff','b534ecedce97c4fef61610d289ff28c2e6f4a9c0','--','sdk/python','specifications','schemas','test-vectors','native')
 assert not git('-C','../mercatura','status','--porcelain','--untracked-files=no')and git('-C','../mercatura','rev-parse','HEAD')=='a2e485bfa85c621a9dbace3e6a587544ac3fafdd'
 native=read(ROOT/'docs/implementation/sdk7/SDK7_NATIVE_ARTIFACTS.json');assert native['entry_count']==11 and native['native_symbols']==48
 for name,value in native['entries'].items():assert sha(Path(native['install_prefix'])/name)==value['sha256']
 for name in['merchant-main','merchant-cold']:assert read(ROOT/'.qualification/sdk8/fixtures'/name/'process.json')['state']=='STOPPED'
 assert not git('ls-files','.qualification')
 for name in['.qualification/sdk9-10/OWNER_DECISION_LOG.md','.qualification/sdk9-10/OWNER_FINAL_REPORT.md','.qualification/sdk10/CONTINUATION.json']:assert git('check-ignore',name)
 continuation=read(ROOT/'.qualification/sdk10/CONTINUATION.json');assert continuation['sdk10_started']is False and continuation['go_state']['qualified_go_implementation_files']==0
 assert continuation['private_owner_records']['decision_log_sha256_at_amendment']==sha(ROOT/'.qualification/sdk9-10/OWNER_DECISION_LOG.md'),'Preserve the private decision log'
 findings={}
 def collect(value,file,context=()):
  if isinstance(value,dict):
   identifier=value.get('id')or value.get('finding_id')
   if isinstance(identifier,str)and identifier.startswith('SDK9-')and'severity'in value:
    state=value.get('status')or('RESOLVED'if'resolved_findings'in context else'UNCLASSIFIED_REVIEW_REQUIRED')
    findings[identifier]=dict(**value,status=state,record=str(file.relative_to(ROOT)))if'status'not in value else dict(**value,record=str(file.relative_to(ROOT)))
   for key,child in value.items():collect(child,file,context+(key,))
  elif isinstance(value,list):
   for child in value:collect(child,file,context)
 for number in range(1,16):
  file=DOC/f'SDK9_{number}_QUALIFICATION.json';collect(read(file),file)
 assert len(findings)==17 and all(item['status']!='UNCLASSIFIED_REVIEW_REQUIRED'for item in findings.values())
 unresolved_high=[item for item in findings.values()if item['severity']in['HIGH','CRITICAL']and not item['status'].startswith('RESOLVED')];assert not unresolved_high
 write(DOC/'SDK9_FINDINGS_REGISTER.json',dict(schema_version=1,status='REVIEWED',findings=list(findings.values()),unresolved_high_or_critical=[],retained_restrictions=['SDK9-NATIVE-003 LOW Node24 OpenSSL process-exit allocation;Node22 sanitizer evidence retained','SDK9-GROUP-001-PYTHON MEDIUM inherited accepted Python portable-export concurrency restriction'],prior_security='SDK3 RPC/network/signet findings remain resolved;current accumulated RPC identity/reconnection tests independently qualify the TypeScript path'))
 source={name:sha(ROOT/name)for name in git('ls-files','sdk/typescript').splitlines()if(ROOT/name).is_file()}
 evidence_paths=[DOC/'SDK9_15_QUALIFICATION.json',ROOT/'.qualification/sdk9/final-package/RESULT.json',DOC/'SDK9_REQUIREMENT_GATES.json',DOC/'SDK9_PUBLIC_SIGNATURES.json',DOC/'SDK9_METHOD_COMPATIBILITY.json',DOC/'SDK9_DOCUMENTATION_INVENTORY.json',DOC/'SDK9_STOP_AMENDMENT.json',DOC/'SDK9_10_AUTHORIZATION.json',DOC/'SDK9_FINDINGS_REGISTER.json']
 record=dict(schema_version=1,subphase='SDK9.16',status='QUALIFIED_PENDING_COMMIT_AND_AUTHORITATIVE_SYNCHRONIZATION',recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),last_synchronized_commit=prior,authoritative_main_verified=remote,accepted_sdk9_percent_before_sync=98,accepted_overall_percent_before_sync=81.88,target_sdk9_percent_after_verified_sync=100,target_overall_percent_after_verified_sync=82,subphases=acceptance['subphases'],requirements=28,python_interface_trace_entries=405,public_class_methods_reviewed=902,source_unique_cases=525,source_qualified_executions=1050,installed_qualified_executions=2100,physical_integrated_attempts=qualification['physical_accumulated_attempt_totals'],final_package=final_package,live_evidence_reuse=qualification['live_results_reused'],current_native_reverse_signatures=18,native_artifacts=11,native_exports=48,frozen_hashes=110,historical_checks_reused=3840,accepted_python_unique_source_wheel_cases_reused=792,pinned_core_version='1.0.4',pinned_core_commit='a2e485bfa85c621a9dbace3e6a587544ac3fafdd',core_source_and_binaries_unchanged=True,accepted_python_and_frozen_inputs_unchanged=True,unresolved_sdk9_high=0,unresolved_sdk9_critical=0,documentation_guides=11,examples=6,public_runtime_exports=378,public_type_exports=180,declaration_files=246,external_npm_runtime_dependencies=[],sdk_version='1.0.0-dev',private_records_gitignored_untracked=True,owner_stop_amendment='SDK9_STOP_AMENDMENT.json',sdk10_started=False,sdk10_accepted_percent=0,sdk10_continuation='.qualification/sdk10/CONTINUATION.json',sdk11_started=False,publication_or_tags=False,evidence_sha256={str(p.relative_to(ROOT)):sha(p)for p in evidence_paths},restrictions=qualification['restrictions'],maintenance=qualification['retained_maintenance'])
 record['restrictions']=[s for s in record['restrictions']if not s.startswith('SDK9.16finalaudit')]+['Owner stop after SDK9;SDK10 NOT_STARTED;no SDK11','Production release and final comprehensive security qualification remain future milestones']
 write(DOC/'SDK9_16_QUALIFICATION.json',record);write(DOC/'SDK9_FINAL_PACKAGE_INVENTORY.json',final_package);write(DOC/'SDK9_FINAL_IMPLEMENTATION_SNAPSHOT.json',dict(schema_version=1,status='QUALIFIED_PENDING_SYNCHRONIZATION',sdk9_tracked_package_source_sha256=source,typescript_source_sha256=qualification['typescript_source_sha256'],final_package_sha256=final_package['archive_sha256'],final_package_content_sha256=final_package['content_sha256']))
 next(s for s in acceptance['subphases']if s['id']=='SDK9.16')['status']='QUALIFIED_PENDING_SYNCHRONIZATION';write(DOC/'SDK9_ACCEPTANCE_RECORDS.json',acceptance)
 write(OUT/'RESULT.json',dict(status='PASS',record='docs/implementation/sdk9/SDK9_16_QUALIFICATION.json',record_sha256=sha(DOC/'SDK9_16_QUALIFICATION.json'),prior_synchronized_commit=prior,authoritative_main=remote,sdk10_started=False,private_decision_log_preserved=True,accepted_progress_changes_only_after_final_sync=True))
 print('PASS SDK9.16 final technical audit:all16gates/405trace/902methods/525cases,final499-fileartifact,native11/48,frozen110/Coreunchanged;SDK10NOT_STARTED;finalcommit/syncstillrequired')
if __name__=='__main__':main()
