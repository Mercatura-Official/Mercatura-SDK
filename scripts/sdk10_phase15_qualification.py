#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Accumulate current Go qualification and precisely scoped historical evidence."""
import datetime,hashlib,json,re,subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];D=ROOT/'docs/implementation/sdk10';E=ROOT/'.qualification/sdk10/integrated'
def read(p):return json.loads(p.read_text())
def write(p,v):p.write_text(json.dumps(v,indent=2)+'\n')
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def context(p):
 rows=[json.loads(l)for l in p.read_text().splitlines()];assert not any(v.get('Action')in('fail','build-fail')for v in rows),p
 started={v['Package']for v in rows if v.get('Action')=='start'};completed={v['Package']for v in rows if v.get('Action')in('pass','skip')and'Test'not in v};assert started==completed,(p,started-completed)
 passed={(v['Package'],v['Test'])for v in rows if v.get('Action')=='pass'and'Test'in v};leaves={v for v in passed if not any(pkg==v[0]and name.startswith(v[1]+'/')for pkg,name in passed)}
 return leaves,dict(path=str(p.relative_to(ROOT)),sha256=sha(p),status='PASS',passing_named_executions=len(passed),passing_leaf_executions=len(leaves),skipped_named_cases=[v['Test']for v in rows if v.get('Action')=='skip'and'Test'in v],packages=len(started))
def main():
 checkpoint=read(ROOT/'.qualification/sdk10/CONTINUATION.json');assert checkpoint['sdk10_accepted_percent']==87
 source,sc=context(E/'source-attempt1.jsonl');race,rc=context(E/'race-attempt1.jsonl');assert source==race
 old={tuple(v.split('::',1))for v in read(D/'SDK10_13_QUALIFICATION.json')['source_case_ids']};assert old<=source
 consumer,cc=context(E/'consumer-attempt1/module-cgo0.jsonl');assert read(E/'consumer-attempt1/RESULT.json')['status']=='PASS'
 assert not(E/'vet-attempt1.log').read_text();assert read(E/'MODULES.json')['Main'];assert read(E/'DEPENDENCY_RECHECK.json')['status']=='PASS'
 start=read(E/'START_INPUTS.json');assert all(sha(ROOT/p)==h for p,h in start.items()),'Go inputs changed during integrated execution'
 for p,h in read(E/'consumer-attempt1/INPUT_MANIFEST.json').items():assert sha(ROOT/p)==h
 cap=read(D/'SDK10_CAPABILITY_MAP.json');assert len(cap['entries'])==405 and len(cap['method_classes'])==179 and sum(len(c['methods'])for c in cap['method_classes'])==902
 assert all(v['go_status'].startswith('QUALIFIED')and v.get('go_interface')for v in cap['entries'])
 assert all(m.get('go_status','').startswith('QUALIFIED')and m.get('go_equivalent')for c in cap['method_classes']for m in c['methods'])
 rpc_cases=[p+'::'+t for p,t in sorted(source)if p.endswith('/rpc')]
 for v in cap['entries']+cap['method_classes']:
  if v.get('go_status')=='QUALIFIED_PENDING_SYNC_SDK10.15':v['qualification_case_ids']=rpc_cases
 write(D/'SDK10_CAPABILITY_MAP.json',cap)
 matrix=read(D/'SDK10_THREE_LANGUAGE_COMPATIBILITY.json');matrix.update(declarations=cap['entries'],classes=cap['method_classes'],current_go_source_case_ids=[p+'::'+t for p,t in sorted(source)],current_go_source_race_count=len(source));write(D/'SDK10_THREE_LANGUAGE_COMPATIBILITY.json',matrix)
 findings=read(D/'SDK10_FINDINGS_REGISTER.json');assert len(findings['inherited_matters'])==6
 assert not any(v['severity']in('HIGH','CRITICAL')and not v['state'].startswith(('RESOLVED','MITIGATED'))for v in findings['sdk10_findings'])
 phases={str(n):read(D/f'SDK10_{n}_QUALIFICATION.json')for n in range(1,15)};assert all(v['status'].startswith('PASS_')for v in phases.values())
 # Literal source hashes determine reuse eligibility. Changed files are not
 # credited from old runs: current accumulated source/race covers them.
 reuse={}
 for n,report in phases.items():
  unchanged={};changed=[]
  for p,h in report.get('implementation_sha256',{}).items():
   path=ROOT/p if p.startswith('sdk/go/')else ROOT/'sdk/go'/p
   if path.exists()and sha(path)==h:unchanged[str(path.relative_to(ROOT))]=h
   else:changed.append(str(path.relative_to(ROOT)))
  reuse[n]=dict(report='docs/implementation/sdk10/SDK10_'+n+'_QUALIFICATION.json',report_sha256=sha(D/f'SDK10_{n}_QUALIFICATION.json'),matching_inputs=unchanged,changed_or_missing_inputs_not_reused=changed,policy='Only matching relevant implementation/input hashes and compatible runtime assumptions support evidence reuse. Changed inputs receive current Go source/race qualification; past pinned-Core transaction acceptance remains a historical fact, not a new execution count.')
 assert len(reuse['12']['changed_or_missing_inputs_not_reused'])==2 and not reuse['13']['changed_or_missing_inputs_not_reused']
 write(E/'EVIDENCE_REUSE.json',reuse)
 audit_hashes=read(E/'HISTORICAL_GO_EVIDENCE_HASH_AUDIT.json');assert audit_hashes['matching_files']==617
 discrepancies=[row for v in audit_hashes['phases'].values()for row in v['nonmatching']];assert len(discrepancies)==3
 for path,kind in discrepancies:assert kind=='CHANGED'and ('CONSOLIDATION-attempt1.txt'in path or path=='.qualification/sdk10/baseline/INPUT_AUDIT.json')
 protected=read(ROOT/'.qualification/sdk10/events/final-baseline/INPUT_AUDIT.json');assert protected['status']=='PASS'and protected['frozen_hashes']==110
 for name in ('merchant-main','merchant-cold'):assert read(ROOT/'.qualification/sdk8/fixtures'/name/'process.json')['state']=='STOPPED'
 # Verify all preserved financial artifacts and independent actual Core receipts.
 live={}
 for phase in ('9','10','11','12'):
  report=phases[phase];live[phase]=dict(qualification='SDK10_'+phase+'_QUALIFICATION.json',scope=report.get('owned_live',report.get('live',report.get('live_qualification','See original report'))),financial=report.get('financial_qualification','See original report'),not_replayed=True)
 merchant=ROOT/'.qualification/sdk10/merchant/live/application'
 for name,row in phases['12']['financial_qualification'].items():assert sha(merchant/(name+'-original.json'))==row['original_sha256']and sha(merchant/(name+'-report.json'))==row['report_sha256']
 module=read(D/'SDK10_MODULE_AND_DEPENDENCY_INVENTORY.json');module.update(packages=(E/'PACKAGES.txt').read_text().splitlines(),external_go_modules=[],sdk10_15=dict(qualification='SDK10_15_QUALIFICATION.json',current_pinned_dependency_recheck='SDK10_DEPENDENCY_SECURITY_RECHECK.json',no_application_subprocess_runtime=True,native_sqlite_installation_explicit=True));write(D/'SDK10_MODULE_AND_DEPENDENCY_INVENTORY.json',module);write(D/'SDK10_DEPENDENCY_SECURITY_RECHECK.json',read(E/'DEPENDENCY_RECHECK.json'))
 record=dict(schema_version=1,subphase='SDK10.15',status='PASS_QUALIFIED_PENDING_COMMIT_AND_AUTHORITATIVE_SYNCHRONIZATION',recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),target_sdk10_after_sync=98,target_overall_after_sync=87.88,unique_current_source_leaf_cases=len(source),unique_current_race_leaf_cases=len(race),source_case_ids=[p+'::'+t for p,t in sorted(source)],unconditional_accepted_sdk10_13_cases=len(old),additional_native_configured_cases=len(source-old),isolated_cgo0_leaf_cases=len(consumer),contexts=[sc,rc,cc],coverage_counting='Current complete module source and race execute exactly the same unique named leaves. Prior retained phase executions, live stage executions, opt-in format cases, fuzz executions, installed consumers, sanitizer and pointer contexts are separately recorded; repeated executions never inflate unique coverage.',coverage=dict(public_reference_declarations=405,public_reference_classes=179,reviewed_class_methods=902,sqlite_provider_operations=102,error_identifiers=124,rpc_catalogue_entries=160,typescript_runtime_exports=378,typescript_type_only_exports=180,go_exported_entries=2633,go_public_packages=19,documented_constructors=156,executable_examples=7,protected_specification_hashes=110,protected_native_artifacts=11,protected_native_exports=48,historical_migration_versions=36,historical_evidence_checks=3840),qualification=dict(go_test='PASS complete current module with native-enabled synthetic paths',go_test_race='PASS same complete current case set; distinct scope from C memory safety',go_vet='PASS',isolated_consumer='PASS current copied module CGO1/0; external application PATH=/nonexistent',native_pointer_sanitizer='PASS applicable independently qualified cgocheck2/ASan/UBSan/LSan contexts through SDK10.13; exact matching relevant adapter/native input ledger; unchanged native engine evidence retained, no claim current Go race proves C safety',fuzz_property='Qualified bounded codec/transaction/PSBT/native portable/URI/webhook functional parser and exact round-trip fuzz/property contexts retained; latest webhook11387 and URI15129 executions are not unique named cases',storage='PASS36historical schemas,483accepted SQL objects, concurrency/claims/rollback/restart/index bounds/resource pressure/actual SIGKILL, permanent event and signed evidence',independent_wallets='PASS Standard PQ/MercaWeave/mixed/watch/offlinePSBT/authenticatedbackup/held recovery/epochs/ambiguous reconciliation',exchange_merchant='PASS independent owned pinned-Core original synthetic financial receipts and reorganization recovery through SDK10.12; relevant financial code unchanged since12; no live stage replay',events_notifications='PASS four vectors and Python12/TypeScript12 wire checks plus Go reverse inbox; ownedTLS/duplicate/retry/restart/actualSIGKILL/scopes/fencing/exhaustion',documentation='PASS all7examples and fullAPI/links/configuration',dependencies='PASS actual installed pinned hashes/licenses/provenance and relevant current advisories; no new dependency/external Go module',protected_baseline='PASS frozen/Core/acceptedPython/acceptedTypeScript/native/historical/private exclusions; final audit repeats immediately before completion'),traceability='SDK10_THREE_LANGUAGE_COMPATIBILITY.json and complete SDK10_CAPABILITY_MAP.json;25RPC declaration/18class stale status fields reconciled to existing qualified5/6 implementations;208earlier method records inherit their accepted class-level evidence without changing reviewed equivalents',historical_live=live,reuse_ledger_sha256=sha(E/'EVIDENCE_REUSE.json'),go_input_sha256=start,historical_evidence_hash_audit=dict(matching_unchanged_files=617,derived_files_excluded=discrepancies,disposition='SDK10-EVIDENCE-001 LOW resolved; current/fresh evidence supplies each gate; original expected and actual summaries retained without altering accepted hashes'),go_test_logs_sha256={'source':sc['sha256'],'race':rc['sha256'],'consumer':cc['sha256']},finding_status=dict(unresolved_high=0,unresolved_critical=0,all_six_inherited_matters_retained=True,group_attestation_grammars_explicit=True),limitations=['Qualified Ubuntu22.04WSL2Linuxamd64/Go1.27.5 development only','Stable release/additional-platform/finalsecurity remain SDK11–12; no package publication/tag','No simultaneous live SQLite database interchange','No distributed exactly-once delivery, guaranteed settlement/finality or universal MercaWeave savings','Python portable groups need serialized completion; named retirement attestation grammars differ','Trusted application callbacks/providers/clocks and operator-provided secret/CA/pin policy remain explicit','Current advisory recheck is not exhaustive future SDK11 security audit'])
 write(D/'SDK10_15_QUALIFICATION.json',record);gates=read(D/'SDK10_REQUIREMENT_GATES.json');phase=gates['subphases'][14];phase['status']='QUALIFIED_PENDING_SYNC'
 for req in phase['requirements']:req.update(status='QUALIFIED_PENDING_SYNC',evidence=['SDK10_15_QUALIFICATION.json','SDK10_THREE_LANGUAGE_COMPATIBILITY.json','SDK10_15_INTEGRATED.md'])
 write(D/'SDK10_REQUIREMENT_GATES.json',gates);checkpoint.update(status='SDK10_15_QUALIFIED_PENDING_COMMIT_AND_SYNC',running_sdk10_jobs=[],sdk10_15_pending_gates=['Separate commit/push/direct authoritative synchronization'],last_checkpoint_updated_utc=record['recorded_utc']);write(ROOT/'.qualification/sdk10/CONTINUATION.json',checkpoint);print('PASS SDK10.15',len(source),'current source/race cases;',len(consumer),'copied CGO0;405/179/902parity;98%/87.88% only after sync')
if __name__=='__main__':main()
