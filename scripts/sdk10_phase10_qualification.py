#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Consolidate actual SDK10.10 gates; acceptance requires later authoritative sync."""
import datetime,hashlib,json,re,subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];D=ROOT/'docs/implementation/sdk10';E=ROOT/'.qualification/sdk10/mercaweave'
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def read(p):return json.loads(p.read_text())
def write(p,v):p.write_text(json.dumps(v,indent=2)+'\n')
def events(name):return [json.loads(line)for line in(E/name).read_text().splitlines()if line.strip()]
def passing(name,allow_failure=False):
 log=events(name)
 if not allow_failure:assert not any(x.get('Action')in['fail','build-fail']for x in log),name
 assert any(x.get('Action')=='pass'and'Test'not in x for x in log),name
 passed={(x['Package'],x['Test'])for x in log if x.get('Action')=='pass'and'Test'in x}
 return {(p,t)for p,t in passed if not any(pp==p and tt.startswith(t+'/')for pp,tt in passed)}
def main():
 checkpoint=read(ROOT/'.qualification/sdk10/CONTINUATION.json');assert checkpoint['sdk10_accepted_percent']==50
 acceptance=read(D/'SDK10_ACCEPTANCE_RECORDS.json');assert all(v['status']=='ACCEPTED'for v in acceptance['subphases'][:9])
 source=passing('source-final-attempt1.jsonl')|passing('core-delegation-source-attempt1.jsonl')|passing('watch-group-backup-source-attempt1.jsonl')
 race=passing('race-final-attempt1.jsonl')|passing('core-delegation-race-attempt1.jsonl')|passing('watch-group-backup-race-attempt1.jsonl');assert source==race and len(source)==952
 contexts={}
 for name in ['source-final-attempt1.jsonl','race-final-attempt1.jsonl','core-delegation-source-attempt1.jsonl','core-delegation-race-attempt1.jsonl','watch-group-backup-source-attempt1.jsonl','watch-group-backup-race-attempt1.jsonl','cgocheck2-attempt1.jsonl','asan-ubsan-lsan-attempt1.jsonl','adjacent-current-cgocheck2-attempt1.jsonl','adjacent-current-asan-ubsan-lsan-attempt1.jsonl','watch-group-backup-cgocheck2-attempt1.jsonl','watch-group-backup-asan-ubsan-lsan-attempt1.jsonl','group-durability-race-attempt1.jsonl','portable-format-race-attempt2.jsonl','group-reverse-archives-race-attempt1.jsonl','group-attestation-race-attempt1.jsonl','canonical-export-capacity-race-attempt1.jsonl','public-maximum-record-race-attempt1.jsonl','cgo0-wallet-attempt2.jsonl']:
  contexts[name]=len(passing(name))
 cgo0=passing('cgo0-final-attempt1.jsonl',True)|passing('cgo0-wallet-attempt2.jsonl');assert len(cgo0)==751
 before=read(E/'FINAL_SOURCE_INPUTS.json')['source_sha256'];current={str(p.relative_to(ROOT)):sha(p)for p in(ROOT/'sdk/go').rglob('*')if p.is_file()}
 changed={name for name,digest in current.items()if before.get(name)!=digest};assert changed=={'sdk/go/wallet/group_core_test.go','sdk/go/wallet/group_watch_backup_test.go','sdk/go/wallet/group_import_test.go'},changed
 reconciliation=read(E/'FINAL_SOURCE_INPUT_RECONCILIATION.json');assert reconciliation['unchanged_after_gofmt']=='sdk/go/wallet/group_import_test.go'
 copied=read(E/'consumer/INPUT_MANIFEST.json');assert copied=={str(Path(name).relative_to('sdk/go')):digest for name,digest in current.items()}
 for name in ['runtime-cgo1.log','runtime-cgo0.log']:
  text=(E/'consumer'/name).read_text();assert '--- PASS: TestIsolatedPublicMercaWeaveApplication'in text and 'FAIL'not in text
 assert 'Wallet locked.'in(E/'consumer/example-runtime.log').read_text()
 assert not(E/'go-vet-final-attempt1.stderr.log').read_text().strip()
 for name in ['group-records-fuzz-attempt1.log','group-psbt-fuzz-attempt1.log']:assert '\nPASS\n'in(E/name).read_text()
 for name in ['asan-ubsan-lsan-attempt1.stderr.log','adjacent-current-asan-ubsan-lsan-attempt1.stderr.log','watch-group-backup-asan-ubsan-lsan-attempt1.stderr.log']:assert not re.search(r'ERROR:|runtime error:|LeakSanitizer', (E/name).read_text())
 interop={}
 for name in ['PYTHON_VERIFY_RESULT.json','TYPESCRIPT_VERIFY_RESULT.json']:
  result=read(E/'format-interop-attempt1'/name);assert result['status']=='PASS'and len(result['results'])==4;interop[name]=result
 for name,checks in [('PYTHON_RESULT.json',210),('TYPESCRIPT_RESULT-attempt2.json',211)]:
  result=read(E/'backup-interop-attempt1'/name);assert result['status']=='PASS'and result['checks']==checks;interop[name]=result
 live=read(E/'live/RESULT.json');assert live['status']=='PASS'and live['source_coinbase_height']==14 and live['final_height']==185 and live['application_subprocess_dependencies']==[]
 assert live['application']['online_fee']=='17'and live['application']['offline_fee']=='6'and live['application']['online_balance']=='11483'and live['application']['watch_balance']=='3494'
 assert live['historical_recovery']['status']=='PASS'and live['historical_recovery']['complete_at_anchor']and not live['historical_recovery']['automatic_resubmission']
 attempts=read(E/'live/ATTEMPTS.json')['attempts'];assert len(attempts)==6 and all(v['status']=='PASS'for v in attempts)
 for name in ['merchant-main','merchant-cold']:assert read(ROOT/f'.qualification/sdk8/fixtures/{name}/process.json')['state']=='STOPPED'
 baseline=read(E/'final-baseline/INPUT_AUDIT.json');assert baseline['status']=='PASS'and baseline['frozen_hashes']==110
 assert subprocess.check_output(['git','check-ignore','.qualification/sdk9-10/OWNER_DECISION_LOG.md','.qualification/sdk9-10/OWNER_FINAL_REPORT.md'],cwd=ROOT,text=True).splitlines()==['.qualification/sdk9-10/OWNER_DECISION_LOG.md','.qualification/sdk9-10/OWNER_FINAL_REPORT.md']
 assert not subprocess.check_output(['git','ls-files','.qualification'],cwd=ROOT,text=True).strip()
 api=read(D/'SDK10_API_INVENTORY.json');mapping=read(D/'SDK10_10_INTERFACE_MAP.json');assert mapping['mapped_declarations']==47 and mapping['qualified_methods']==52
 mapping['status']='QUALIFIED_PENDING_SYNC_SDK10.10'
 for row in mapping['declarations']+mapping['classes']:
  row['go_status']='QUALIFIED_PENDING_SYNC_SDK10.10'
  for method in row.get('methods',[]):method['go_status']='QUALIFIED_PENDING_SYNC_SDK10.10'
 write(D/'SDK10_10_INTERFACE_MAP.json',mapping)
 cap=read(D/'SDK10_CAPABILITY_MAP.json')
 for row in cap['entries']+cap['method_classes']:
  if row.get('go_status')=='IMPLEMENTED_QUALIFICATION_FINALIZATION_SDK10.10':row['go_status']='QUALIFIED_PENDING_SYNC_SDK10.10'
  for method in row.get('methods',[]):
   if method.get('go_status')=='IMPLEMENTED_QUALIFICATION_FINALIZATION_SDK10.10':method['go_status']='QUALIFIED_PENDING_SYNC_SDK10.10'
 write(D/'SDK10_CAPABILITY_MAP.json',cap)
 findings=read(D/'SDK10_FINDINGS_REGISTER.json');assert findings['unresolved_sdk10_high']==findings['unresolved_sdk10_critical']==0 and len(findings['inherited_matters'])==6
 for finding in findings['sdk10_findings']:
  if finding['id']=='SDK10-GROUP-INTEROP-001':
   finding['state']='MITIGATED_GO_QUALIFIED_REFERENCE_RESTRICTION'
   finding['evidence']+=['.qualification/sdk10/mercaweave/backup-interop-attempt1/GO_ATTESTATION_FORMATS.json','.qualification/sdk10/mercaweave/backup-interop-attempt1/TYPESCRIPT_RESULT-attempt2.json','.qualification/sdk10/mercaweave/group-reverse-archives-race-attempt1.jsonl']
   finding['limits']='Accepted Python/TypeScript default local recovery attestation digests differ. Go explicitly supports both exact named grammars and preserves all original source evidence and completeness gates. Core commitments/portable formats/signatures are unaffected; reference sources unchanged. Default cross-language digest equality is not claimed.'
 write(D/'SDK10_FINDINGS_REGISTER.json',findings)
 dependencies=read(D/'SDK10_MODULE_AND_DEPENDENCY_INVENTORY.json');dependencies['packages']=subprocess.check_output([str(ROOT/'scripts/sdk10_go.sh'),'list','-C','sdk/go','./...'],cwd=ROOT,text=True).splitlines();assert subprocess.check_output([str(ROOT/'scripts/sdk10_go.sh'),'list','-C','sdk/go','-m','all'],cwd=ROOT,text=True).splitlines()==['git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go']
 dependencies['sdk10_10']=dict(new_external_go_modules=[],native_engine='unchanged libmercatura ABI65536/capabilities1023/48exports/11artifacts; no new algorithm',sqlite='same accepted SQLite/schema/provider',application_subprocess_dependencies=[],qualification='SDK10_10_QUALIFICATION.json',public_types='native opaque custody; immutable group/record/transaction values; caller-owned exact rational comparison results')
 write(D/'SDK10_MODULE_AND_DEPENDENCY_INVENTORY.json',dependencies)
 evidence={str(p.relative_to(ROOT)):sha(p)for p in E.rglob('*')if p.is_file()and p.suffix in['.json','.jsonl','.log','.txt']and not any(v in str(p.relative_to(E))for v in ['consumer/sdk/','consumer/runtime-','consumer/example-runtime/'])}
 artifacts={str(p.relative_to(ROOT)):sha(p)for p in E.rglob('*')if p.is_file()and p.suffix in['.backup','.records','.certificate','.psbt','.raw','.sqlite']and not any(v in str(p.relative_to(E))for v in ['consumer/sdk/'])}
 write(E/'PERSISTENT_ARTIFACTS.json',dict(schema_version=1,artifacts=artifacts,scope='Owned synthetic financial/portable evidence only; no production funds, no plaintext private key inventory'))
 record=dict(schema_version=1,subphase='SDK10.10',status='PASS_PENDING_COMMIT_AND_AUTHORITATIVE_SYNCHRONIZATION',recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),last_synchronized_commit=checkpoint['last_synchronized_commit'],accepted_sdk10_before_sync=50,accepted_overall_before_sync=85,target_sdk10_after_sync=59,target_overall_after_sync=85.54,
  implementation='Independent opaque MercaWeave grouped/mixed wallets,permanent namespace/distribution/retirement,canonical export,authenticated import/recovery,bounded selection/exact fees/native one-time signing,offline/watch/separate-owner PSBT,shared original-byte submission/backup,public bounded group reports and consolidation',
  unique_accumulated_source_leaf_cases=len(source),unique_current_wallet_leaf_cases=sum(p.endswith('/wallet')for p,t in source),qualified_source_executions=len(source),qualified_race_executions=len(race),source_case_ids=[p+'::'+t for p,t in sorted(source)],contexts=contexts,coverage_counting='Named passing leaf identifiers, parents excluded. Appended Core/watch-backup cases have separate exact-current plain/race/cgo/sanitizer logs. Original full input manifest and verified whitespace-only reconciliation preserved; all implementation bytes unchanged after final source/race start. Opt-in interoperability/live/ref assertions separately reported. Failed attempts not accepted; repeated executions do not add unique coverage.',
  cgo_disabled=dict(qualified_cases=len(cgo0),unchanged_packages_cases=707,corrected_wallet_cases=44,scope='Isolated copied module; two stale test callers synchronized, only affected wallet rerun; exact copied manifests preserved; current appended native tests skip cleanly',application_cgo1='PASS with PATH=/nonexistent',application_cgo0='PASS with PATH=/nonexistent'),
  public_inventory_entries=len(api['entries']),public_wallet_inventory_entries=sum(v['package']=='sdk/go/wallet'for v in api['entries']),interface_map='SDK10_10_INTERFACE_MAP.json',mapped_reference_declarations=47,mapped_reference_methods=52,
  interop=interop,interop_scope='Four accepted Python/TypeScript record/certificate/mixed-PSBT formats verified by Go; new Go randomized signatures verified by both references; actual authenticated group archives preserve193owners,original distribution/retirement,MAC/certificate/mixed signed evidence/recovery holds; Go verifies both reverse archives. No simultaneous live database interchange.',attestation_compatibility='SDK10-GROUP-INTEROP-001 explicit Python-v1 integer/TypeScript-v1 boolean retirement grammar; no guessing or accepted source changes; original source evidence retained atomically',
  financial_qualification=live,owned_live_unique_stages=[v['mode']for v in attempts],application_runtime='Go/native/SQLite only; PATH=/nonexistent; maintainer owns isolated fixture start/stop and explicit mining',
  durability=dict(original_partial_before_next_private_dispatch=True,actual_cancel_lock_close=True,actual_sigkill=True,permanent_claims_and_65_reservations_survive=True,watch_backup_no_private_owner=True,actual_sqlite_import_failure_resume=True,original_signed_bytes_preserved=True,no_ambiguous_automatic_replay=True,restored_group_standard_issuance_history_journal_independently_reconciled=True),
  resources=dict(indexed_bounded_export_sample=4097,portable_export_records=4096,portable_maximum_bytes=8179815,lifetime_group_or_address_ceiling=None,larger_65_group_4160_address_ownership_preserved=True,monitor_default_records_per_step=128,selection_default_candidates=4096,selection_default_inputs=128,selection_strategies=7,maximum_strategy_trials_default=16,protocol_manifest_groups=256,protocol_manifest_members_per_group=1024,protocol_manifest_grouped_inputs=4096,independent_wallet_operational_inputs_outputs=1000,independent_container_maximum_bytes=8388608,core_internal_history_cost_bound_claim=False),
  qualification=dict(go_test='PASS',go_test_race='PASS; distinct Go concurrency claim',go_vet='PASS',strict_cgocheck2='PASS',asan_ubsan_lsan='PASS detect_leaks=1/halt_on_error=1; no suppressions; unchanged native/SQLite engines not claimed rebuilt',structural_psbt_fuzz_executions=9007,structural_record_fuzz_executions=5650,process_kill='Actual owned SIGKILL; crash durability, not graceful teardown/leak claim'),
  documentation=['docs/go/MERCAWEAVE.md','docs/go/INDEPENDENT_WALLETS.md','sdk/go/README.md','sdk/go/examples/mercaweave/main.go','docs/implementation/sdk10/SDK10_10_MERCAWEAVE_WALLETS.md'],example='Compiled and executed new regtest-only group creation/distribution/lock; no RPC/signing/spending; PATH=/nonexistent',
  implementation_sha256=current,evidence_sha256=evidence,persistent_artifact_manifest_sha256=sha(E/'PERSISTENT_ARTIFACTS.json'),frozen_hashes_verified=110,pinned_core_unchanged=True,accepted_python_typescript_unchanged=True,native_artifacts_unchanged=11,native_exports_unchanged=48,historical_evidence_unchanged=True,private_records_git_ignored_untracked=True,
  failed_attempts_preserved=['Fixture reader string-vs-integer normalization and constructor/compiler mistakes retained','SQLite immutable member trigger correctly rejects attempted corruption; owned fault fixture explicitly preserves/reinstalls exact trigger then independent consistency check persists hold','Bounded test synchronization loop adjusted for actual permanent64member groups; no requirement weakened','Repeated-destination test compared full output identity including differing indexes; corrected recipient/script/value assertion','Default restricted sandbox prevented owned localhost fixture; only affected case rerun with required allowance','TypeScript recovery digest comparison exposed actual reference integer/boolean difference; explicit adapter and rerun qualified','Two stale copied-module test callers caused CGO0 wallet build failure; exact source manifests and only affected rerun retained','Live harness rejected newly created0755evidence directory before node start; mode0700correction, all six actual stages then PASS'],
  findings='No unresolved SDK10 HIGH/CRITICAL. MEDIUM local attestation grammar reference restriction explicitly mitigated in Go and documented; all six inherited matters retained',limitations=['Qualified Linuxamd64/Go1.27.5/cgo/native/SQLite development baseline only','No default Python/TypeScript local attestation digest equality; select the named source grammar','No direct simultaneous live cross-language SQLite database interchange','Portable export4096record bound is not a lifetime ownership ceiling; full backups preserve larger state','Attestation hashes identify external operator assertions; they do not authenticate their completeness or freshness','No universal transaction savings/finality/performance or stable-release/security-certification claim','SDK10.11–16 acceptance remains separate; no SDK11/12 implementation authorized'])
 write(D/'SDK10_10_QUALIFICATION.json',record)
 gates=read(D/'SDK10_REQUIREMENT_GATES.json');phase=gates['subphases'][9];phase['status']='QUALIFIED_PENDING_SYNC'
 for requirement in phase['requirements']:requirement.update(status='QUALIFIED_PENDING_SYNC',evidence=['SDK10_10_QUALIFICATION.json','SDK10_10_INTERFACE_MAP.json','SDK10_10_MERCAWEAVE_WALLETS.md'])
 write(D/'SDK10_REQUIREMENT_GATES.json',gates)
 checkpoint.update(status='SDK10_10_QUALIFIED_PENDING_COMMIT_AND_SYNC',running_sdk10_jobs=[],updated_utc=record['recorded_utc'],exact_next_action='Commit/push/direct authoritative synchronization of qualified SDK10.10, then implement SDK10.11 full exchange and continue12–16; no SDK11/12. Fresh funding coinbase15+ only; never replay SDK10.6/9/10 financial work. Both owned Core fixtures stopped.',sdk10_10_pending_gates=['Separate commit/push/direct authoritative main equality before59%/85.54% acceptance'])
 write(ROOT/'.qualification/sdk10/CONTINUATION.json',checkpoint);write(ROOT/'.qualification/sdk10/PARTIAL_SOURCE_SNAPSHOT.json',dict(recorded_utc=record['recorded_utc'],source_files=current))
 print('PASS SDK10.10 mandatory gates;',len(source),'unique current cases;',sum(p.endswith('/wallet')for p,t in source),'wallet cases; accepted remains50/85 until authoritative sync')
if __name__=='__main__':main()
