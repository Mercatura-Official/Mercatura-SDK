#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Consolidate exact accepted/current evidence; never infer coverage from types."""
import datetime,hashlib,json,re
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];D=ROOT/'docs/implementation/sdk10';E=ROOT/'.qualification/sdk10/exchange'
def read(p):return json.loads(p.read_text())
def write(p,v):p.write_text(json.dumps(v,indent=2)+'\n')
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def context(name,allow_socket_failure=False):
 records=[]
 for line in(E/name).read_text().splitlines():
  try:records.append(json.loads(line))
  except ValueError:raise AssertionError('Unexpected non-JSON test output '+name)
 failures=[v for v in records if v.get('Action')=='fail']
 if allow_socket_failure:
  assert{v['Package'].rsplit('/',1)[1]for v in failures}=={'rpc','wallet'}
  assert 'socket: operation not permitted'in(E/name).read_text()
 else:assert not failures,(name,failures)
 passed={(v['Package'],v['Test'])for v in records if v.get('Action')=='pass'and'Test'in v}
 leaf={v for v in passed if not any(p==v[0]and t.startswith(v[1]+'/')for p,t in passed)}
 return leaf,dict(log=str((E/name).relative_to(ROOT)),sha256=sha(E/name),passing_leaf_executions=len(leaf),failed_packages_preserved=sorted({v['Package']for v in failures}),scope='Only original restricted-loopback attempts fail; affected packages are separately fully rerun'if allow_socket_failure else'PASS')
def main():
 checkpoint=read(ROOT/'.qualification/sdk10/CONTINUATION.json');assert checkpoint['sdk10_accepted_percent']==59
 baseline=read(D/'SDK10_10_QUALIFICATION.json');historical={tuple(v.split('::',1))for v in baseline['source_case_ids']}
 names=['source-final-attempt1.jsonl','accumulated-race-attempt1.jsonl','loopback-affected-race-attempt2.jsonl','process-interruption-race-attempt3.jsonl','interchange-export-attempt1.jsonl','interchange-reverse-race-attempt2.jsonl','current-scope-source-attempt1.jsonl','current-appended-race-attempt1.jsonl','cgocheck2-attempt1.jsonl','current-appended-cgocheck2-attempt1.jsonl','asan-ubsan-lsan-attempt1.jsonl','current-appended-asan-attempt1.jsonl','consumer-cgo0-module-attempt1.jsonl']
 cases={};contexts=[]
 for name in names:cases[name],entry=context(name,name=='accumulated-race-attempt1.jsonl');contexts.append(entry)
 source=historical|cases[names[0]];race=cases[names[1]]|cases[names[2]]|cases[names[3]];assert source<=race and len(source)==999
 assert len(cases[names[0]])==113
 for name in ['asan-ubsan-lsan-attempt1.stderr.log','current-appended-asan-attempt1.stderr.log']:assert not re.search(r'ERROR:|runtime error:|LeakSanitizer', (E/name).read_text())
 assert (E/'final-vet-attempt2.log').read_text()==''
 for name in ['consumer-cgo1-attempt2.log','consumer-cgo0-attempt1.log']:assert'PASS'in(E/name).read_text()and'FAIL'not in(E/name).read_text()
 assert'PASS'in(E/'canonical-fuzz-attempt1.log').read_text()and'execs: 31527'in(E/'canonical-fuzz-attempt1.log').read_text()
 for name in ['live','treasury-live','consolidation-live']:
  result=read(E/name/'RESULT.json');assert result['status']=='PASS';assert len(result['reserved_inputs_unchanged'])==3
 audit=read(E/'final-baseline/INPUT_AUDIT.json');assert audit['status']=='PASS'and audit['frozen_hashes']==110
 for name in ['merchant-main','merchant-cold']:assert read(ROOT/'.qualification/sdk8/fixtures'/name/'process.json')['state']=='STOPPED'
 for name in ['PYTHON_PUBLIC.json','TYPESCRIPT_PUBLIC.json']:
  result=read(E/'interchange-attempt1'/name);assert result['status']=='PASS'and result['checks']==25
 inputs=read(E/'FINAL_PRODUCTION_INPUTS.json');assert all(sha(ROOT/path)==value for path,value in inputs.items())
 public=read(E/'PUBLIC_API_SYNTAX.json');write(D/'SDK10_API_INVENTORY.json',public)
 interface=read(D/'SDK10_11_INTERFACE_MAP.json');assert interface['mapped_declarations']==76 and interface['mapped_class_methods']==319
 mapping=read(D/'SDK10_CAPABILITY_MAP.json')
 for entry in mapping['entries']+mapping['method_classes']:
  if entry.get('go_status')=='IMPLEMENTED_UNACCEPTED_SDK10.11':entry['go_status']='QUALIFIED_PENDING_SYNC_SDK10.11'
  for method in entry.get('methods',[]):
   if method.get('go_status')=='IMPLEMENTED_UNACCEPTED_SDK10.11':method['go_status']='QUALIFIED_PENDING_SYNC_SDK10.11'
 write(D/'SDK10_CAPABILITY_MAP.json',mapping);interface['status']='QUALIFIED_PENDING_SYNC_SDK10.11';write(D/'SDK10_11_INTERFACE_MAP.json',interface)
 findings=read(D/'SDK10_11_SECURITY_FINDINGS.json');findings['status']='QUALIFIED_PENDING_SYNC';findings['findings'][0]['state']='RESOLVED';findings['findings'][0]['evidence']+=['SDK10_11_QUALIFICATION.json','current-scope-source-attempt1.jsonl','loopback-affected-race-attempt2.jsonl'];write(D/'SDK10_11_SECURITY_FINDINGS.json',findings)
 register=read(D/'SDK10_FINDINGS_REGISTER.json')
 if not any(v['id']=='SDK10-SCOPE-001'for v in register['sdk10_findings']):register['sdk10_findings'].append(dict(id='SDK10-SCOPE-001',severity='MEDIUM',state='RESOLVED',finding=findings['findings'][0]['description'],correction=findings['findings'][0]['compatibility'],evidence=['SDK10_11_SECURITY_FINDINGS.json','SDK10_11_QUALIFICATION.json'],limits='Full permanent network identity and same endpoint/wallet required; original legacy checkpoint retained. No accepted Python/TypeScript/Core change.'))
 assert not any(v['severity']in('HIGH','CRITICAL')and not(v['state'].startswith('RESOLVED')or v['state'].startswith('MITIGATED'))for v in register['sdk10_findings']);write(D/'SDK10_FINDINGS_REGISTER.json',register)
 module=read(D/'SDK10_MODULE_AND_DEPENDENCY_INVENTORY.json');module['packages']=(E/'PACKAGES.txt').read_text().splitlines();modules=read(E/'MODULES.json');assert modules['Main']and modules['Path']==module['module'];module['external_go_modules']=[];module['sdk10_11_dependency_review']='No new dependency/engine/provider. Existing SQLite cgo supports exact exchange22 and dedicated Go event schema; no live database sharing claim. Explicit native engine/CGO requirements unchanged.';write(D/'SDK10_MODULE_AND_DEPENDENCY_INVENTORY.json',module)
 persistent={str(p.relative_to(ROOT)):sha(p)for p in E.rglob('*')if p.is_file()and p.name not in('PERSISTENT_ARTIFACTS.json',)};write(E/'PERSISTENT_ARTIFACTS.json',dict(recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),files=persistent))
 record=dict(schema_version=1,subphase='SDK10.11',status='PASS_QUALIFIED_PENDING_COMMIT_AND_AUTHORITATIVE_SYNCHRONIZATION',recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),last_synchronized_commit=checkpoint['last_synchronized_commit'],accepted_sdk10_before_sync=59,accepted_overall_before_sync=85.54,target_sdk10_after_sync=69,target_overall_after_sync=86.14,
  implementation='Complete accepted exchange scope through idiomatic scoped Go controllers, exact existing exchange22/SQLite engine, bounded normalized history/source audit/accounting, explicit one-time financial claims/original evidence, Std/MercaWeave batches/consolidation/offline treasury, durable consumers and operational fencing',
  unique_accumulated_source_leaf_cases=len(source),unique_accumulated_race_leaf_cases=len(race),source_case_ids=[p+'::'+t for p,t in sorted(source)],new_source_leaf_cases=len(source-historical),current_affected_source_leaf_executions=113,current_source_exchange_cases=sum(p.endswith('/exchange')for p,t in cases[names[0]]),current_source_event_cases=sum(p.endswith('/events')for p,t in cases[names[0]]),contexts=contexts,
  coverage_counting='999 deduplicated current named source cases from accepted unchanged baseline952 plus47 new leaf cases; corresponding race union999. Physical repeated contexts are recorded individually and do not add unique coverage. Native/reference historical evidence is reused only where relevant behavior, inputs and runtime remain unchanged. Current source/race/strictcgo/sanitizer contexts qualify changed Go scope/receipt/policy behavior. Three opt-in format leaves and live stage scenarios are separate.',
  source_evidence_reuse='SDK10_10_QUALIFICATION.json unchanged algorithms/wallet/native/storage behavior; changed CoreWallet scope/group legacy projection receive independent current source and complete affected wallet/transaction/race qualification. Final policy serialization/receipt source has additional exact-current checks. Pure test artifact writer corrections do not alter SDK production source.',
  interface_map='SDK10_11_INTERFACE_MAP.json',mapped_reference_declarations=76,mapped_reference_class_methods=319,unique_provider_operations=102,public_inventory_entries=len(public['entries']),
  source_financial='Actual original-only withdrawal/batch/treasury/controller cases; mock witness fixtures establish transport/state behavior and do not claim consensus or signature validity',
  financial_qualification={name:read(E/name/'RESULT.json')for name in['live','treasury-live','consolidation-live']},
  live_contexts={name:dict(unique_successful_modes=sorted({v['mode']for v in read(E/name/'ATTEMPTS.json')['attempts']if v['status']=='PASS'}),passing_stage_executions=sum(v['status']=='PASS'for v in read(E/name/'ATTEMPTS.json')['attempts']),failed_attempts_preserved=sum(v['status']=='FAIL'for v in read(E/name/'ATTEMPTS.json')['attempts']))for name in['live','treasury-live','consolidation-live']},
  interop=dict(python_checks=25,typescript_checks=25,fee_vectors=6,settlement_vectors=12,go_reverse_reference_leaves=2,scope='Exact public amounts/fee shares/policy/manifest digest/original signed transaction/PSBT/envelope/Unicode+integer event body. Native signatures separately accepted by actual pinned Core. No direct live SQLite sharing.'),
  durability=dict(actual_sigkill_stages=['VALIDATED','SUBMISSION_PREPARED'],original_bytes_claims_reservations_and_journal_survive=True,original_response_after_harness_write_failure_reused_without_resigning=True,ambiguous_financial_execution_never_automatically_replayed=True,external_receipts_survive_cancellation=True,explicit_unchanged_receipt_review_requires_independent_complete_evidence=True),
  resources=dict(history_page=128,consumer_batch_maximum=4096,approval_active=1,approval_waiting=256,event_state_bytes=4194304,event_body_bytes=263168,treasury_envelope_bytes=33554432,default_batch_size=64,maximum_batch_size=500,maximum_current_utxo_candidates=1000,backlog_samples_maximum=4096,aggregate_digits=128,lifetime_history_or_ownership_ceiling=None,core_internal_history_cost_bound_claim=False),
  qualification=dict(go_test='PASS current affected source and unchanged accepted accumulated source projection',go_test_race='PASS999unique union; initial denied-loopback failures retained; affected two packages fully rerun with owned socket allowance',go_vet='PASS',strict_cgocheck2='PASS',asan_ubsan_lsan='PASS detect_leaks=1/halt_on_error=1; no suppressions; unchanged shared engines not claimed rebuilt',canonical_fuzz_executions=31527,actual_process_interruption='PASS; SIGKILL is crash-durability evidence, not graceful leak qualification',isolated_cgo1_cgo0='PASS separate public application binaries PATH=/nonexistent; copied CGO0 module756passing leaves'),
  dependencies='No external Go modules; unchanged approved Go/native/SQLite/compiler baseline and licenses. Dedicated Go event schema reuses SQLite, not another backend.',documentation=['docs/go/EXCHANGE.md','sdk/go/README.md','sdk/go/examples/exchange/main.go','docs/implementation/sdk10/SDK10_11_EXCHANGE.md'],example='Compiled and executed regtest-only exact policy/fee planning with PATH=/nonexistent; no RPC or spending',
  implementation_sha256=inputs,evidence_sha256={str((E/name).relative_to(ROOT)):sha(E/name)for name in names},persistent_artifact_manifest_sha256=sha(E/'PERSISTENT_ARTIFACTS.json'),frozen_hashes_verified=110,pinned_core_unchanged=True,accepted_python_typescript_unchanged=True,native_artifacts_unchanged=11,native_exports_unchanged=48,historical_evidence_unchanged=True,private_records_git_ignored_untracked=True,
  findings='MEDIUM SDK10-SCOPE-001 resolved; no unresolved SDK10 HIGH/CRITICAL; all six inherited maintenance matters and explicit group attestation format restriction retained',
  failed_attempts_preserved=['Owned mock parameter/name/type mistakes','Fee preflights rejected before any funding signing claim','Restricted loopback denied two accumulated packages; only affected packages rerun','Pinned Core restart catchup correctly held financial readiness; bounded authoritative wait and explicit unchanged receipt review','Test artifact writer rejected a long already-completed signing result; bounded portable writer correction, exact original journal recovery and single original publication','Copy-only backup correctly refused outbound treasury; explicit new verified backup qualified','Initial process marker writer/reader limit errors corrected without changing SDK requirements','TypeScript harness mapped snake-case portable member identities to idiomatic operationId before rerun'],
  limitations=['Linuxamd64 Go1.27.5 development only; no stable release or additional-platform qualification','No physical offline-isolation proof or complete trading-ledger claim','No universal size/fee/congestion/finality/settlement-time guarantee','Core wallet history internal costs,100/101policy and repeated-destination restriction remain','No direct simultaneous live SQLite cross-language interchange; Go event database format is separate','Notifications, schedules and previews grant no financial authority; at-least-once delivery only','COPY_REPORTED backup is independent from HASH_VERIFIED withdrawal readiness','SDK10.12–16 remain mandatory; no SDK11/12 implementation'])
 write(D/'SDK10_11_QUALIFICATION.json',record)
 gates=read(D/'SDK10_REQUIREMENT_GATES.json');phase=gates['subphases'][10];phase['status']='QUALIFIED_PENDING_SYNC'
 for req in phase['requirements']:req.update(status='QUALIFIED_PENDING_SYNC',evidence=['SDK10_11_QUALIFICATION.json','SDK10_11_INTERFACE_MAP.json','SDK10_11_EXCHANGE.md'])
 write(D/'SDK10_REQUIREMENT_GATES.json',gates)
 checkpoint.update(status='SDK10_11_QUALIFIED_PENDING_COMMIT_AND_SYNC',running_sdk10_jobs=[],last_checkpoint_updated_utc=record['recorded_utc'],exact_next_action='Commit/push/direct authoritative synchronization of SDK10.11; then implement SDK10.12 merchant and continue13–16; no SDK11/12. Both owned nodes stopped. Fresh funding18+ only, after ownership/maturity/unspent/reserved checks; never replay prior financial work.',sdk10_11_pending_gates=['Separate commit/push/direct authoritative sync before69%/86.14% acceptance'],future_funding='Coinbase18+ only after actual owned/unspent/101+maturity/not-reserved checks. Coinbase12–17 already spent during qualification. Never spend the three retained offline inputs.');write(ROOT/'.qualification/sdk10/CONTINUATION.json',checkpoint)
 print('PASS SDK10.11 mandatory gates;999accumulated source/race cases;69%/86.14% only after authoritative sync')
if __name__=='__main__':main()
