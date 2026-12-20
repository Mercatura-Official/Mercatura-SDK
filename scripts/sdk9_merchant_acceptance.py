#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Assemble independent SDK9.12 evidence. Accepted weight requires a later verified authoritative push."""
import datetime,hashlib,json,re,subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];DOC=ROOT/'docs/implementation/sdk9';Q=ROOT/'.qualification/sdk9';MERCHANT=Q/'merchant';PACKAGE=Q/'package-12';LIVE=Q/'merchant-live';PRIOR='2e5ab8b97165b1ab74aa0414685f1a9daa0485f1'
def read(path):return json.loads(path.read_text())
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def write(path,value):path.write_text(json.dumps(value,indent=2)+'\n')
def counts(path):
 text=path.read_text();out={}
 for key in ['tests','pass','fail','cancelled','skipped']:
  values=re.findall(r'(?m)^(?:# |ℹ )'+key+r' (\d+)\s*$',text)
  if not values:return None
  out[key]=int(values[-1])
 return out
def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT,text=True).strip()
def main():
 assert git('branch','--show-current')=='main' and git('rev-parse','HEAD')==PRIOR
 assert git('remote','get-url','origin')=='https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK'
 assert not git('diff','b534ecedce97c4fef61610d289ff28c2e6f4a9c0','--','sdk/python','specifications','schemas','test-vectors')
 assert not git('diff',PRIOR,'--','native','sdk/typescript/native','sdk/typescript/package.json','sdk/typescript/package-lock.json')
 package=read(PACKAGE/'RESULT.json');live=read(LIVE/'RESULT.json');audit=read(LIVE/'READONLY_FINAL_AUDIT.json');properties=read(Q/'merchant-properties/RESULT.json');races=[read(MERCHANT/f'concurrency-{n}-RESULT.json')for n in[22,24]]
 assert all(x['status']=='PASS'for x in[package,live,audit,properties,*races])
 assert (package['unique_cases'],package['source_executions'],package['installed_executions'],package['strict_consumer_checks'])==(81,162,324,8)
 assert package['module_count']==120 and package['package_file_count']==487
 assert sha(ROOT/package['archive'])==package['archive_sha256']==live['archive_sha256']==audit['archive_sha256']
 for file,digest in package['content_sha256'].items():assert sha(ROOT/'sdk/typescript'/file)==digest,file
 for file,digest in package['test_input_sha256'].items():assert sha(ROOT/'sdk/typescript/tests'/file)==digest,file
 assert audit['conservation_difference_base_units']==0 and audit['financial_transaction_fees_base_units']==47
 assert audit['merchant_hot_base_units']==13209 and audit['original_and_restored_cold_base_units']==394
 assert audit['merchant_receipts_base_units']=={'shop':725,'other':77,'native-shop':200}
 assert audit['actual_live_attempts']==34 and audit['passed_modes']==31 and audit['failed_preserved_attempts']==3
 assert live['invoice_defaults']==6 and live['exchange_default']==24 and live['uncertain_refund_one_send']==1 and live['confirmation_loss_receipt_block_active']is True
 assert live['mature_chain_regenerated']is False and live['final_height']=='178' and live['cold_final_height']==178
 for node in['merchant-main','merchant-cold']:assert read(ROOT/'.qualification/sdk8/fixtures'/node/'process.json')['state']=='STOPPED'
 assert properties['unique_generated_cases']==128 and properties['financial_observations_per_runtime']==512 and properties['core_uri_cases_per_runtime']==128 and properties['core_oracle_rebuilt']is False
 for race in races:assert race['authorized']==race['competing_refund_rejected']==1 and race['reserved_base_units']=='60' and race['available_base_units']=='40' and race['submitted_base_units']=='0' and race['actual_sends']==0 and race['worker_exit_codes']==[0,0]
 adjacent=counts(MERCHANT/'adjacent-finance-first.tap');assert adjacent=={'tests':39,'pass':39,'fail':0,'cancelled':0,'skipped':0}
 assert 'PASS: 110 baseline hashes' in(MERCHANT/'integrity-first.txt').read_text()
 assert 'PASS:'in(MERCHANT/'example22-first.txt').read_text()
 assert sha(ROOT/'build/sdk7-native-install/lib/libmercatura.so')=='d1a9045178cb86fc408885e88a63addbbe0740e336d826f18cca7c5564f413e2'
 assert sha(ROOT/'native/include/mercatura/mercatura.h')=='8a3a8561a8ca3288279d343ac4aef0668ccb2e81ac4a246a231fff18f74f5137'
 assert not git('ls-files','.qualification')
 for file in['.qualification/sdk9-10/OWNER_DECISION_LOG.md','.qualification/sdk9-10/OWNER_FINAL_REPORT.md']:assert subprocess.run(['git','check-ignore','--quiet',file],cwd=ROOT).returncode==0
 totals={k:0 for k in['tests','pass','fail','cancelled','skipped']};logs=[]
 for folder in[MERCHANT,PACKAGE]:
  for path in sorted(folder.iterdir()):
   if not path.is_file()or path.suffix not in['.tap','.txt']:continue
   count=counts(path)
   if count:
    logs.append(dict(path=str(path.relative_to(ROOT)),sha256=sha(path),counts=count,scope='Current complete matrix'if folder==PACKAGE else'Preserved focused/development/adjacent attempt, not additional unique coverage'))
    for key,value in count.items():totals[key]+=value
 assert totals=={'tests':621,'pass':607,'fail':14,'cancelled':0,'skipped':0}
 diagnostics=[]
 for path in sorted(MERCHANT.glob('*build*.txt')):
  errors=re.findall(r'error TS\d+',path.read_text())
  if errors:diagnostics.append(dict(path=str(path.relative_to(ROOT)),sha256=sha(path),diagnostics=len(errors),disposition='Narrow type correction; current strict source ESM/CJS and all isolated consumers pass'))
 assert sum(x['diagnostics']for x in diagnostics)==11 and len(diagnostics)==3
 source={str(path.relative_to(ROOT)):sha(path)for path in sorted((ROOT/'sdk/typescript/src').glob('*.ts'))};assert len(source)==120
 auxiliary=sorted(set((ROOT/'sdk/typescript/tests').glob('merchant*.mjs'))|set((ROOT/'scripts').glob('sdk9_merchant*'))|{ROOT/'sdk/typescript/README.md',ROOT/'docs/guides/typescript/merchant.md',ROOT/'examples/typescript/merchant-policy.mjs'})
 aux={str(path.relative_to(ROOT)):sha(path)for path in auxiliary if path.is_file()}
 evidence=[PACKAGE/'RESULT.json',LIVE/'RESULT.json',LIVE/'PIPELINE.json',LIVE/'READONLY_FINAL_AUDIT.json',LIVE/'ALLOCATION_DIAGNOSIS.json',LIVE/'SOURCE_READINESS_DIAGNOSIS.json',LIVE/'REFUND_POST_RECONCILIATION_HARNESS_DIAGNOSIS.json',LIVE/'online/PUBLIC_WATCH_RESULT.json',LIVE/'online/REFUND_UNCERTAINTY_RESULT.json',LIVE/'online/FINANCIAL_EVENT_RESULT.json',LIVE/'cold/RESTORED_FUNDED_RESULT.json',Q/'merchant-properties/RESULT.json',Q/'merchant-properties/VECTORS.json',Q/'merchant-properties/RESULT-22.json',Q/'merchant-properties/RESULT-24.json',Q/'merchant-properties/CORE_URI_RESULT-22.json',Q/'merchant-properties/CORE_URI_RESULT-24.json',Q/'merchant-properties/CORE_URI_FIRST_COMPARISON.json',MERCHANT/'REFUND_REFRESH_DIAGNOSIS.json',MERCHANT/'concurrency-22-RESULT.json',MERCHANT/'concurrency-24-RESULT.json',MERCHANT/'integrity-first.txt',MERCHANT/'example22-first.txt',MERCHANT/'API_INVENTORY.json']
 tracked_package=dict(schema_version=1,subphase='SDK9.12',status='PASS',archive=package['archive'],archive_sha256=package['archive_sha256'],module_count=120,package_inventory_count=487,package_files=package['package_files'],content_sha256=package['content_sha256'],unique_cases=81,source_executions=162,installed_executions=324,strict_consumer_checks=8,complete_matrix=package,external_npm_runtime_dependencies=[],python_runtime_required=False);write(DOC/'SDK9_12_PACKAGE_QUALIFICATION.json',tracked_package)
 record=dict(schema_version=1,subphase='SDK9.12',status='QUALIFIED_PENDING_SYNCHRONIZATION',recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),prior_synchronized_commit=PRIOR,accepted_sdk9_percent_before_synchronization=69,accepted_overall_percent_before_synchronization=80.14,qualified_pending_weight=9,accepted_sdk9_percent_after_verified_synchronization=78,accepted_overall_percent_after_verified_synchronization=80.68,scope='Complete accepted merchant functionality excluding authenticated webhooks separately assigned SDK9.13; existing wallet, SQLite, exchange, group, treasury and event engines are reused',source_current_unique_cases=81,source_current_executions=162,installed_current_executions=324,strict_import_declaration_checks=8,adjacent_existing_exchange_event_cases=39,all_preserved_physical_unit_attempt_totals=totals,all_preserved_unit_logs=logs,physical_occurrence_accounting='486 final matrix executions=81unique cases across2source and4installed contexts. Other135physical focused/development/adjacent occurrences include14preserved corrected failures; not additional unique cases. No skipped/cancelled unit cases.',failed_build_attempts=diagnostics,generated_financial_cases_per_runtime=128,generated_financial_observations_per_runtime=512,generated_core_uri_cases_per_runtime=128,generated_qualification=properties,core_uri_compatibility='Exact destination/amount; existing Qt PrettyDecoded reserved escapes retained as raw evidence and compared as decoded semantic text, preserving accepted Python and SDK8 documentation; no Core or SDK behavior change',independent_process_refund_races=races,race_attempts=dict(total=6,passed=2,failed_preserved=4,disposition='Incomplete synthetic read-only whitelist, then overly narrow expected rejection codes. Actual preserved races excluded competing authorization; existing budget/readiness/accounting-resource guards remain unchanged. Final executions independently prove one60-unit refund,40remaining and zero financial sends.'),live_integration=live,live_readonly_audit=audit,live_attempts=dict(total=34,passed_modes=31,failed_preserved=3),live_failed_dispositions=['Harness reused one permanent capital customer identity across different policies; original ready addresses retained, no financial operation created; corrected distinct customer identities','Harness asserted one merchant remained current after another advanced shared event high-water; SDK correctly returned unavailable stale totals; all controllers brought to a common fresh anchor','Harness used operationId on internal snake_case WithdrawalRecord after original uncertain refund was already submitted/recovered; resumed original claim/bytes with zero additional sends'],readonly_audit_attempts=dict(total=2,passed=1,failed_preserved=1,disposition='Distinguish two payout member records from their single signed batch transaction; no missing original signed transaction or repeated financial work'),package_qualification='SDK9_12_PACKAGE_QUALIFICATION.json',package_archive_sha256=package['archive_sha256'],typescript_source_sha256=source,auxiliary_source_sha256=aux,evidence_sha256={str(path.relative_to(ROOT)):sha(path)for path in evidence},public_api_inventory=dict(runtime_exports=360,explicit_type_exports=178,declaration_files=240),merchant_python_declarations_mapped=55,authenticated_webhook_declarations_deferred_to_sdk9_13=15,merchant_default_confirmations=6,exchange_default_confirmations=24,base_units_per_mca=100,native_backend_and_cpp_adapter_unchanged=True,native_artifacts_reused=11,native_exports_reused=48,core_source_and_binaries_unchanged=True,frozen_specification_hashes_verified=110,historical_checks_reused=3840,accepted_python_unique_source_wheel_checks_reused=792,accepted_python_source_unchanged=True,prior_evidence_reuse='Hash-matched accepted inputs, artifacts, source and historical validators; no Python suite, million-record benchmark, unchanged native build or mature regtest chain regenerated',security=dict(unresolved_sdk9_high=0,unresolved_sdk9_critical=0,resolved_findings=[dict(id='SDK9-MERCHANT-001',severity='LOW',actual='Explicit null invoice/handling class policy was silently defaulted',correction='Validate explicit policy classes; default only omitted values',evidence='Original first failure and focused correction retained; all six final matrix contexts pass'),dict(id='SDK9-MERCHANT-002',severity='MEDIUM',actual='New refund refresh queried id rather than the established operation column',correction='Reuse existing withdrawalRow DAO in the current transaction',evidence='Read-only original database diagnosis, preserved original source and seven original failures; seven focused corrections and all final matrix contexts pass')],inherited_restrictions=['SDK9-NATIVE-003 LOW Node24 OpenSSL exit-allocation diagnostic; unchanged adapter/backend Node22 clean sanitizer evidence reused','SDK9-GROUP-001-PYTHON MEDIUM concurrent portable group export restriction; accepted Python source unchanged']),maintenance=['SDK3-BUILD-001','100-confirmation candidate eligibility versus101-confirmation normal Core wallet selection','Ordered repeated destinations without silent merging','SDK4-HISTORY-001'],restrictions=['Recorded Linux x86_64 toolchains only','No unrestricted production/cross-platform/release claim','No direct concurrent live database interchange claim','No automatic financial retry or recreation of uncertain signed transactions','Ordinary confirmations do not guarantee finality','Authenticated webhook parity remains SDK9.13; complete docs/integrated/final SDK9 gates and all SDK10 remain open','No SDK11 implementation or public publication'],private_owner_records_excluded=True)
 write(DOC/'SDK9_12_QUALIFICATION.json',record);write(DOC/'SDK9_12_IMPLEMENTATION_SNAPSHOT.json',dict(schema_version=1,status='QUALIFIED_PENDING_SYNCHRONIZATION',source_sha256=source,auxiliary_source_sha256=aux,package_content_sha256=package['content_sha256'],native_library_sha256=sha(ROOT/'build/sdk7-native-install/lib/libmercatura.so'),native_header_sha256=sha(ROOT/'native/include/mercatura/mercatura.h')))
 acceptance=read(DOC/'SDK9_ACCEPTANCE_RECORDS.json');assert acceptance['sdk9_accepted_percent']==69;phase=next(p for p in acceptance['subphases']if p['id']=='SDK9.12');phase.update(status='QUALIFIED_PENDING_SYNCHRONIZATION',qualification='SDK9_12_QUALIFICATION.json');write(DOC/'SDK9_ACCEPTANCE_RECORDS.json',acceptance)
 trace=read(DOC/'SDK9_10_REQUIREMENTS_TRACEABILITY.json');mapped=0
 for entry in trace['entries']:
  if not entry['source'].startswith('sdk/python/src/mercatura/merchant/')or'/webhook'in entry['source']:continue
  module=Path(entry['source']).stem;name=entry['python'].rsplit('.',1)[1];symbol={'parse_payment_uri':'parsePaymentURI','merchant_custody_identity':'merchantCustodyIdentity','update_activity':'updateMerchantActivity'}.get(name,name);tsmodule='merchant-'+module.replace('_','-')
  if name=='update_activity':tsmodule='merchant-activity'
  path=ROOT/'sdk/typescript/src'/(tsmodule+'.ts');assert path.exists() and re.search(r'\b'+re.escape(symbol)+r'\b',path.read_text()),entry['python']
  entry.update(typescript='sdk/typescript/src/merchant-activity.ts.updateMerchantActivity (package internal)'if name=='update_activity'else'@mercatura/sdk.'+symbol,typescript_source_sha256=sha(path),typescript_behavior_evidence=['SDK9_12_QUALIFICATION.json','SDK9_12_PACKAGE_QUALIFICATION.json','sdk/typescript/tests/merchant-*.test.mjs','scripts/sdk9_merchant_properties.mjs','scripts/sdk9_merchant_concurrency.mjs','sdk/typescript/tests/merchant-live.mjs'],qualification='SDK9_12_QUALIFICATION.json; qualified pending synchronization; Go NOT_IMPLEMENTED',restriction='Qualified recorded Linux baseline; explicit financial authority; SDK8-ACCESS-001 private-handle boundary; no unrestricted production/live database interchange claim');mapped+=1
 assert mapped==55
 for path in[ROOT/'sdk/typescript/src'/name for name in['exchange-withdrawals.ts','exchange-treasury.ts','exchange-consolidation.ts','exchange-events.ts','wallet-addresses.ts']]:
  old=subprocess.check_output(['git','show',PRIOR+':'+str(path.relative_to(ROOT))],cwd=ROOT);digest=hashlib.sha256(old).hexdigest()
  for entry in trace['entries']:
   if entry.get('typescript_source_sha256')==digest:
    entry['typescript_source_sha256']=sha(path);entry.setdefault('typescript_behavior_evidence',[]).append('SDK9_12_QUALIFICATION.json: narrow internal capability adapter; current merchant matrix and adjacent gates')
 write(DOC/'SDK9_10_REQUIREMENTS_TRACEABILITY.json',trace)
 print('PASS SDK9.12 complete independent merchant qualification:81unique/162source/324installed/8strict;128generated per runtime;31live modes;55Python declarations mapped. Acceptance remains pending commit/push/direct remote verification.')
if __name__=='__main__':main()
