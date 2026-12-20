#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Consolidate independent Go Standard PQ wallet evidence without replay."""
import datetime,hashlib,json,re,subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];D=ROOT/'docs/implementation/sdk10';E=ROOT/'.qualification/sdk10/wallet'
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def write(p,d):p.write_text(json.dumps(d,indent=2)+'\n')
def events(p):return[json.loads(v)for v in p.read_text().splitlines()if v.startswith('{')]
def context(p,excluded_package=None):
 data=events(p);assert data and not any(e.get('Action')in('fail','build-fail')and e.get('Package')!=excluded_package for e in data),p
 passed={(v['Package'],v['Test'])for v in data if v.get('Action')=='pass'and v.get('Test')and v.get('Package')!=excluded_package}
 leaf={v for v in passed if not any(p==v[0]and t.startswith(v[1]+'/')for p,t in passed)}
 return dict(status='PASS',unique_leaf_cases=len(leaf),passed_named_records=len(passed),sha256=sha(p),skipped_tests=[v['Test']for v in data if v.get('Action')=='skip'and v.get('Test')]),leaf
def implementation():
 return{str(p.relative_to(ROOT/'sdk/go')):sha(p)for p in(ROOT/'sdk/go').rglob('*')if p.is_file()and(p.suffix=='.h'or p.suffix=='.go'and not p.name.endswith('_test.go')or str(p.relative_to(ROOT/'sdk/go'))in['go.mod','internal/financialdb/schema.json'])}
def main():
 checkpoint=json.loads((ROOT/'.qualification/sdk10/CONTINUATION.json').read_text());assert checkpoint['sdk10_accepted_percent']==41
 names=['source-final-attempt1.jsonl','race-final-attempt1.jsonl','cgocheck2-final-attempt1.jsonl','asan-ubsan-lsan-final-attempt1.jsonl','partial-outcome-source-attempt1.jsonl','partial-outcome-race-attempt1.jsonl','partial-outcome-cgocheck2-attempt1.jsonl','partial-outcome-asan-ubsan-lsan-attempt1.jsonl','signing-kill-buildguard-source-attempt1.jsonl','signing-kill-buildguard-race-attempt1.jsonl','signing-kill-buildguard-cgocheck2-attempt1.jsonl','signing-kill-buildguard-asan-ubsan-lsan-attempt1.jsonl','interchange-export-attempt1.jsonl','interchange-import-attempt2.jsonl','consumer/copied-cgo0-attempt1.jsonl','consumer/copied-wallet-cgo0-attempt3.jsonl']
 contexts={};cases={};source=set();wallet=set()
 for name in names:
  excluded='git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/wallet'if name=='consumer/copied-cgo0-attempt1.jsonl'else None
  contexts[name],cases[name]=context(E/name,excluded)
  if excluded:
   failures=[v for v in events(E/name)if v.get('Action')in('fail','build-fail')]
   assert len(failures)==2 and {v.get('Test')for v in failures}=={None,'TestSigningProcessKillPreservesOriginalCompletedPartial'}
   contexts[name].update(status='PARTIAL_PASS_UNCHANGED_OTHER_PACKAGES',excluded_failed_package=excluded,failed_case='TestSigningProcessKillPreservesOriginalCompletedPartial',replacement='consumer/copied-wallet-cgo0-attempt3.jsonl',reason='Native-only parent helper lacked cgo-disabled skip; original source and failed attempt retained, affected package rerun independently')
  if name in['source-final-attempt1.jsonl','partial-outcome-source-attempt1.jsonl']:source|=cases[name]
 wallet={v for v in source if v[0].endswith('/wallet')}
 assert source==cases['race-final-attempt1.jsonl']|cases['partial-outcome-race-attempt1.jsonl']
 assert cases['partial-outcome-source-attempt1.jsonl']<=cases['partial-outcome-cgocheck2-attempt1.jsonl']and cases['partial-outcome-source-attempt1.jsonl']<=cases['partial-outcome-asan-ubsan-lsan-attempt1.jsonl']
 negative=events(E/'partial-outcome-negative-attempt1.jsonl');assert any('first completed signature classified as unperformed'in v.get('Output','')for v in negative)
 assert (E/'vet-final-attempt1.txt').read_text()==''
 assert 'PASS SDK9 receipt/current snapshots/evidence'in(E/'BASELINE_RECHECK.txt').read_text()
 for name in ['backup-header-fuzz-attempt1.txt','psbt-structural-fuzz-attempt1.txt']:assert '\nPASS\n'in(E/name).read_text()
 for name in ['consumer/runtime-cgo-attempt1.txt','consumer/runtime-cgo0-attempt1.txt']:assert(E/name).read_text().endswith('PASS\n')
 assert 'Regtest receiving address:'in(E/'example-runtime-attempt1.txt').read_text()
 for path in ['.qualification/sdk9-10/OWNER_DECISION_LOG.md','.qualification/sdk9-10/OWNER_FINAL_REPORT.md']:subprocess.run(['git','check-ignore','--quiet',path],cwd=ROOT,check=True)
 assert subprocess.check_output(['git','ls-files','.qualification'],cwd=ROOT)==b''
 current=implementation();copied=json.loads((E/'consumer/INPUT_MANIFEST.json').read_text());initial=json.loads((E/'FINAL_SOURCE_INPUTS.json').read_text())['files']
 assert all(copied.get(p)==digest for p,digest in current.items()),'consumer implementation differs'
 assert all(initial.get('sdk/go/'+p)==digest for p,digest in current.items()),'accumulated qualification implementation differs'
 # One additional regression was appended after the accumulated run; every old
 # function body and input remains byte-identical in its retained copied context.
 old=(E/'consumer/inputs-before-buildguard/signing_durability_test.go').read_text();new=(ROOT/'sdk/go/wallet/signing_durability_test.go').read_text()
 extra='TestPartialStandardSignatureGenerationRevocationReportsCompleted'
 stripped=re.sub(r'\nfunc '+extra+r'\(.*?(?=\nfunc )','',new,flags=re.S)
 guard='\tif !native.Available() {\n\t\tt.Skip("actual native signing interruption requires cgo")\n\t}\n'
 assert stripped.count(guard)==1;stripped=stripped.replace(guard,'')
 assert old==stripped,'prior durability cases changed instead of appending regression'
 interop={}
 for name in ['PYTHON_GO_AUTHORIZATION_RESULT.json','PYTHON_TS_AUTHORIZATION_RESULT.json','TS_GO_AUTHORIZATION_RESULT_attempt1.json','PYTHON_WALLET_INTEROP_attempt2.json','TYPESCRIPT_WALLET_INTEROP_attempt3.json','PYTHON_REVERSE_PORTABLES_attempt2.json','TYPESCRIPT_REVERSE_PORTABLES_attempt1.json']:
  data=json.loads((E/'interop'/name).read_text());assert data['status']=='PASS';interop[name]=data
 live=json.loads((E/'live/RESULT.json').read_text());assert live['status']=='PASS'and live['historical_recovery']['status']=='PASS'
 assert live['application']['online_fee']==live['application']['offline_fee']=='6'
 assert len(live['reserved_inputs_unchanged'])==3 and live['final_height']==183 and live['source_coinbase_height']==13
 attempts=json.loads((E/'live/ATTEMPTS.json').read_text())['attempts'];modes={a['mode']for a in attempts if a['status']=='PASS'};assert modes=={'prepare','fund','online','offline','confirm','restore'}
 assert all(v['state']=='STOPPED'for v in checkpoint['owned_fixtures'])
 findings=json.loads((D/'SDK10_FINDINGS_REGISTER.json').read_text());assert findings['unresolved_sdk10_high']==findings['unresolved_sdk10_critical']==0
 for finding in findings['sdk10_findings']:
  if finding['id']in ['SDK10-DISCOVERY-001','SDK10-READINESS-002','SDK10-SIGNING-001']:
   assert finding['state']=='RESOLVED';finding['evidence']=list(dict.fromkeys(finding['evidence']+['SDK10_9_QUALIFICATION.json']))
 write(D/'SDK10_FINDINGS_REGISTER.json',findings)
 deps=json.loads((D/'SDK10_MODULE_AND_DEPENDENCY_INVENTORY.json').read_text())
 deps['packages']=subprocess.check_output([str(ROOT/'scripts/sdk10_go.sh'),'list','-C','sdk/go','./...'],cwd=ROOT,text=True).splitlines()
 modules=subprocess.check_output([str(ROOT/'scripts/sdk10_go.sh'),'list','-C','sdk/go','-m','all'],cwd=ROOT,text=True).splitlines();assert modules==['git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go']
 deps['sdk10_9']=dict(new_external_go_modules=[],native_engine='unchanged qualified libmercatura ABI65536/capabilities1023,48exports,11artifacts',sqlite='existing approved SQLite3.37.2-2ubuntu0.10; in-process cgo snapshot, no child application process',application_python_node_javascript_dependencies=[],qualification='SDK10_9_QUALIFICATION.json',private_resource_owners='Encrypted owns Database; Session owns adopted native master/imports; Library and controllers explicitly borrowed/closed; timers bounded and drained',api_inventory_rule='Exported symbols on exported receiver types only; methods of inaccessible private receivers excluded; sealed internal-permit methods classified separately')
 write(D/'SDK10_MODULE_AND_DEPENDENCY_INVENTORY.json',deps)
 api=json.loads((D/'SDK10_API_INVENTORY.json').read_text());mapping=json.loads((D/'SDK10_9_INTERFACE_MAP.json').read_text());assert mapping['mapped_declarations']==79 and mapping['qualified_methods']==118
 evidence={str(p.relative_to(ROOT)):sha(p)for p in E.rglob('*')if p.is_file()and p.suffix in['.json','.jsonl','.txt','.log']and not p.name.startswith('CONSOLIDATION_')and not any(v in str(p.relative_to(E))for v in ['consumer/sdk/','partial-outcome-negative/sdk/'])}
 record=dict(schema_version=1,subphase='SDK10.9',status='PASS_PENDING_COMMIT_AND_AUTHORITATIVE_SYNCHRONIZATION',recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),last_synchronized_commit=checkpoint['last_synchronized_commit'],accepted_sdk10_before_sync=41,accepted_overall_before_sync=84.46,target_sdk10_after_sync=50,target_overall_after_sync=85,
  implementation='Independent opaque Standard PQ RAM/encrypted/watch/offline custody; exact bounded chain/mempool/reorg discovery; immutable intent, one-time claims, selection/reservations/fees; native transaction authorization; offline and multi-owner PSBT; original-byte journaled public submission/reconciliation; authenticated full backups/native SQLite snapshots/portable seed-child restoration/historical recovery',
  contexts=contexts,unique_accumulated_source_leaf_cases=len(source),unique_current_wallet_leaf_cases=len(wallet),source_case_ids=[p+'::'+t for p,t in sorted(source)],additional_opt_in_go_interchange_leaf_cases=len(cases['interchange-export-attempt1.jsonl']|cases['interchange-import-attempt2.jsonl']),owned_live_unique_stages=sorted(modes),owned_live_successful_stage_executions=sum(a['status']=='PASS'for a in attempts),coverage_counting='Source named leaf identifiers; one appended regression has separate exact-current source/race/cgocheck/sanitizer contexts. Identical prior test bodies and implementation hashes verified. Repeated compiler/race/sanitizer/consumer/producer executions do not add unique source cases. Opt-in portable cases, six live stage scenarios and reference assertions are separately reported; failed attempts not accepted.',
  public_inventory_entries=len(api['entries']),public_wallet_inventory_entries=sum(x['package']=='sdk/go/wallet'for x in api['entries']),interface_map='SDK10_9_INTERFACE_MAP.json',mapped_reference_declarations=79,mapped_reference_methods=118,
  interop=interop,interop_scope='Actual Python/TypeScript/Go authenticated wallet archives, permanent ownership, opaque custody, retained recovery holds, native portable seed/child records, repeated-output signed PSBT and16digest/signature contexts over8network/input cases. Randomized signatures verified, not required byte-identical. No simultaneous live database interchange.',
  financial_qualification=live,financial_runtime='Independent Go native executable with PATH=/nonexistent; maintainer only owns fixture lifecycle and explicit synthetic mining',
  custody=dict(local_epoch_revocation=True,durable_generation_fencing=True,actual_argon_unlock_lock_race=True,automatic_lock=True,close_drains_completed_evidence=True,watch_controllers_retain_private_owner=False,partial_native_signatures_retained_before_next_input=True,completed_native_outcomes_retained=True),
  durability=dict(actual_sigkill_after_partial_native_signing=True,permanent_claim_and_reservations_retained=True,unavailable_mempool_possible_spend_fails_closed=True,newly_mined_capture_requires_active_scanned_chain=True,exact_large_aggregates=True,backup_snapshot='existing sqlite3_backup in-process; cancellation/no overwrite/file ownership/size budget qualified',atomic_restore_publication='owned empty directory claim + exact Linux POSIX rename; Go os.Rename directory precheck requires narrow syscall adapter',restoration='locked/unknown freshness/separate issuance and financial evidence/full chain replay/original journal positive reconciliation',no_unknown_financial_automatic_replay=True),
  resource_policy=dict(native_active_and_pending_bounded=True,sqlite_admission_bounded=True,contexts_and_expensive_crypto_bounded=True,indexed_keyset_queries=True,lifetime_record_ceiling=None,core_internal_wallet_history_cost_bounded_claim=False,backup_default_chunk_bytes=65536,backup_default_maximum_snapshot_bytes=1073741824,backup_default_maximum_seconds=120,chain_default_events_per_step=128,mempool_default_maximum_transactions=10000,coin_selection_default_maximum_candidates=4096,coin_selection_default_maximum_inputs=128),
  sanitizers=dict(go_race='PASS; separate Go concurrency claim',cgocheck2='PASS',address_undefined_leak='PASS, detect_leaks=1/halt_on_error=1; no suppressions',required_native_lock='actual zero RLIMIT_MEMLOCK tested by separately hashed current normal binary because ASan intentionally intercepts mlock as no-op',native_shared_libraries='accepted native engine and SQLite remain unchanged; new Go/cgo boundaries instrumented, not a claim that shared engines were rebuilt',owned_killed_child='crash durability evidence, not graceful teardown/leak claim'),
  structural_fuzz=dict(backup_header_executions=1886,psbt_executions=158146,scope='Bounded format parsing only; no private cryptographic work'),isolated_consumer=dict(runtime_cgo='PASS PATH=/nonexistent',runtime_cgo0='PASS PATH=/nonexistent',copied_module_cgo0='PASS; no hidden native/reference-language application dependency',implementation_sha256_manifest=sha(E/'consumer/INPUT_MANIFEST.json')),documentation=['docs/go/INDEPENDENT_WALLETS.md','sdk/go/README.md','sdk/go/examples/independent-wallet/main.go'],example='Compiled and executed regtest-only creation/issuance/lock; no signing/spending/RPC',
  implementation_sha256=current,evidence_sha256=evidence,failed_attempts_preserved=['HIGH Go unavailable-mempool evidence negative, corrected before acceptance','MEDIUM Go restored-readiness negative and corrected qualification','MEDIUM Go partial-signature execution outcome copied negative and corrected qualification','Maintainer-only compile/type/property/base64-fixture corrections retained; application behavior not weakened','TypeScript child SQLite snapshot timeout under restricted execution; unchanged accepted producer succeeds with its required process allowance','Live confirmation expected SUBMITTED instead of actual CONFIRMED; harness assertion corrected, only retained originals rechecked without signing/broadcast replay','Go runtime directory rename precheck rejected empty owned destination; exact POSIX behavior independently qualified and narrow Linux adapter implemented'],findings='SDK10-DISCOVERY-001 HIGH, SDK10-READINESS-002 MEDIUM and SDK10-SIGNING-001 MEDIUM resolved; no unresolved SDK10 HIGH/CRITICAL',inherited_matters='All six explicitly retained in SDK10_FINDINGS_REGISTER.json; no accepted Python/TypeScript/Core/native modifications',limitations=['Qualified Linuxamd64/Go1.27.5/cgo/SQLite existing-engine development baseline only','Independent Standard PQ complete; group/mixed/namespace/distribution/retirement orchestration remains SDK10.10 and integration/events remainSDK10.11–13','Plaintext portable export requires explicit consent and creates a managed buffer; Go does not guarantee erasure','External evidence attestations identify operator proofs, do not independently authenticate their completeness; known missing original financial evidence remains held','No direct simultaneous live cross-language SQLite access, anti-rollback proof, universal savings/finality/performance guarantee, additional-platform/stable-release/security-certification claim'])
 write(D/'SDK10_9_QUALIFICATION.json',record)
 gates=json.loads((D/'SDK10_REQUIREMENT_GATES.json').read_text());phase=gates['subphases'][8];phase['status']='QUALIFIED_PENDING_SYNC'
 for requirement in phase['requirements']:requirement.update(status='QUALIFIED_PENDING_SYNC',evidence=['SDK10_9_QUALIFICATION.json','SDK10_9_INTERFACE_MAP.json','SDK10_9_INDEPENDENT_WALLETS.md'])
 write(D/'SDK10_REQUIREMENT_GATES.json',gates)
 checkpoint.update(status='SDK10_9_QUALIFIED_PENDING_COMMIT_AND_SYNC',running_sdk10_jobs=[],sdk10_9_pending_gates=['Commit/push/direct authoritative main verification before accepting50%/85%'],updated_utc=record['recorded_utc'],exact_next_action='Commit/push/direct-sync qualified SDK10.9 then SDK10.10 MercaWeave full wallets and grouped/mixed transactions; no SDK11/12. BothownedCorefixturesSTOPPED; neverreplaySDK10.9finance.')
 write(ROOT/'.qualification/sdk10/CONTINUATION.json',checkpoint)
 write(ROOT/'.qualification/sdk10/PARTIAL_SOURCE_SNAPSHOT.json',dict(recorded_utc=record['recorded_utc'],source_files={str(p.relative_to(ROOT)):sha(p)for p in(ROOT/'sdk/go').rglob('*')if p.is_file()}))
 print('PASS SDK10.9 gates;',len(source),'unique accumulated source cases;',len(wallet),'wallet cases; accepted remains41/84.46 until authoritative synchronization')
if __name__=='__main__':main()
