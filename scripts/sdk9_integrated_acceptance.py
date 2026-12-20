#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Assemble SDK9.15 from actual accumulated execution and verified unchanged evidence."""
import datetime,hashlib,json,re,subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];DOC=ROOT/'docs/implementation/sdk9';OUT=ROOT/'.qualification/sdk9/integrated';RUN=OUT/'attempt1';PRIOR='77f83822cdb7e72c0250a9d8f0b6b985ded7ab7d'
def read(path):return json.loads(path.read_text())
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def write(path,value):path.write_text(json.dumps(value,indent=2)+'\n')
def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT,text=True).strip()
def counts(path):
 text=path.read_text();result={}
 for name in['tests','pass','fail','cancelled','skipped','todo']:
  matches=re.findall(r'(?m)^(?:# |ℹ )'+name+r' (\d+)\s*$',text)
  assert matches,(path,name);result[name]=int(matches[-1])
 return result
def main():
 assert git('rev-parse','HEAD')==PRIOR and git('branch','--show-current')=='main'
 assert git('remote','get-url','origin')=='https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK'
 run=read(RUN/'RESULT.json');assert run['status']=='PASS'and len(run['test_files'])==64 and len(run['contexts'])==6
 assert(run['unique_cases'],run['source_executions'],run['installed_executions'])==(525,1050,2100)
 for file,digest in run['content_sha256'].items():assert sha(ROOT/'sdk/typescript'/file)==digest,file
 for file,digest in run['test_input_sha256'].items():assert sha(ROOT/file)==digest,file
 assert sha(ROOT/run['archive'])==run['archive_sha256']
 for log in run['logs']:assert sha(ROOT/log['path'])==log['sha256']and log['signal']is None and log['error']is None
 current_logs=[RUN/'installed-22-esm.tap',RUN/'installed-24-esm.tap',RUN/'installed-24-cjs.tap',RUN/'source-24.tap']
 for file in current_logs:assert counts(file)==dict(tests=525,**{'pass':525},fail=0,cancelled=0,skipped=0,todo=0)
 reuse=read(RUN/'SOURCE22_REUSE.json');assert reuse['status']=='PASS'and reuse['reused_unchanged_passes']==524 and reuse['new_affected_passes']==1
 assert sha(RUN/'source-22.tap')==reuse['first_log_sha256']and sha(RUN/'source-22-tls-corrected.tap')==reuse['affected_log_sha256']
 assert counts(RUN/'source-22.tap')['fail']==1 and counts(RUN/'source-22-tls-corrected.tap')['pass']==1
 cjs_reuse=read(RUN/'INSTALLED22_CJS_REUSE.json');assert cjs_reuse['status']=='PASS'and cjs_reuse['reused_unchanged_passes']==524 and cjs_reuse['new_affected_passes']==1
 assert sha(RUN/'installed-22-cjs.tap')==cjs_reuse['first_log_sha256']and sha(RUN/'installed-22-cjs-import-corrected.tap')==cjs_reuse['affected_log_sha256']
 assert counts(RUN/'installed-22-cjs.tap')['fail']==1 and counts(RUN/'installed-22-cjs-import-corrected.tap')['pass']==1
 assert all(not(OUT/name).read_text().strip()for name in['strict-esm.txt','strict-cjs.txt'])
 integrity=(OUT/'integrity-first.txt').read_text();assert'PASS: 110 baseline hashes'in integrity
 provenance=read(OUT/'EVIDENCE_REUSE_RESULT.json');assert provenance['status']=='PASS'and provenance['native_artifacts']==11 and provenance['native_exports']==48
 verified=0
 for record in provenance['records']:
  assert sha(ROOT/record['record'])==record['record_sha256']
  for evidence in record['verified_indispensable_evidence']:assert sha(ROOT/evidence['path'])==evidence['sha256'];verified+=1
 assert verified==139
 reverse=read(OUT/'NATIVE_REVERSE_INTEROP_FINAL.json');assert reverse['status']=='PASS'and reverse['contexts']==6 and reverse['verified_signatures']==18
 for result in reverse['results']:assert sha(ROOT/result['path'])==result['sha256']
 dependencies=read(OUT/'DEPENDENCY_RESULT.json');assert dependencies['status']=='PASS'and len(dependencies['qualified_installed_build_packages'])==4 and not dependencies['external_npm_runtime_dependencies']
 method=read(DOC/'SDK9_METHOD_COMPATIBILITY.json');assert method['public_methods_reviewed']==902 and method['class_entries']==179
 trace=read(DOC/'SDK9_10_REQUIREMENTS_TRACEABILITY.json');assert len(trace['entries'])==405 and all(e['typescript']for e in trace['entries'])
 guides=read(DOC/'SDK9_DOCUMENTATION_INVENTORY.json')
 for item in guides['guides']+guides['examples']:assert sha(ROOT/item['path'])==item['sha256']
 assert len(guides['guides'])==11 and len(guides['examples'])==6
 source={str(p.relative_to(ROOT)):sha(p)for p in sorted((ROOT/'sdk/typescript/src').glob('*.ts'))};assert len(source)==123
 sdk13=read(DOC/'SDK9_13_QUALIFICATION.json');assert source==sdk13['typescript_source_sha256'],'No runtime changes expected during integrated qualification'
 assert not git('diff','b534ecedce97c4fef61610d289ff28c2e6f4a9c0','--','sdk/python','specifications','schemas','test-vectors')
 assert not git('ls-files','.qualification')
 logs=[RUN/'source-22.tap',RUN/'source-22-tls-corrected.tap',RUN/'installed-22-cjs.tap',RUN/'installed-22-cjs-import-corrected.tap',*current_logs];physical={k:sum(counts(p)[k]for p in logs)for k in['tests','pass','fail','cancelled','skipped','todo']};assert physical==dict(tests=3152,**{'pass':3150},fail=2,cancelled=0,skipped=0,todo=0)
 gates=[
  ('SDK9-COMPILE','Strict ESM/CommonJS compilation','strict-esm.txt;strict-cjs.txt'),
  ('SDK9-PACKAGE','Exact499-file isolated package and ESM/CommonJS consumption','attempt1/RESULT.json;SDK9_14_PACKAGE_QUALIFICATION.json'),
  ('SDK9-AMOUNTS','Exact monetary/rational fees,1MCA=100units,checked wire/JSON precision','primitives.test.mjs;rpc.test.mjs'),
  ('SDK9-NETWORK','Four network profiles,genesis/signet/Coreidentity and reconnection protections','rpc.test.mjs;live-rpc/RESULT.json'),
  ('SDK9-ERRORS','124stable errors and originalCore/outcome semantics','errors.test.mjs;rpc.test.mjs'),
  ('SDK9-RPC','160-entry qualified catalogue,HTTP/TLS,routing,cancel,bounds,no financial retries','rpc.test.mjs;live-rpc/RESULT.json'),
  ('SDK9-CHAIN','Blockchain/headers/outpoints/UTXO/mempool/miningcatalogue and uncertain evidence','blockchain*.test.mjs;live-chain/RESULT.json'),
  ('SDK9-TRANSACTIONS','Ordered wire construction,IDs,fees,PSBT,explicitCorefinancial workflow','transactions.test.mjs;live-transactions/RESULT.json'),
  ('SDK9-NATIVE','All48CABIexports,opaquehandles,asynccancel/Workercleanup and18currentreverse signatures','native.test.mjs;NATIVE_REVERSE_INTEROP_FINAL.json;SDK9_7_QUALIFICATION.json'),
  ('SDK9-STORAGE','IndependentSQLite16/22schemas,36historicalversions,atomicrollback,concurrentclaims,capacity/indexbounds','storage*.test.mjs;SDK9_8_QUALIFICATION.json'),
  ('SDK9-STANDARD','Independentcustody/issuance/select/fees/sign/raw/PSBT/submission','wallet-*.test.mjs;live-wallets/RESULT.json'),
  ('SDK9-GROUPS','MercaWeavegroupdistribution/retirement/mixedsign/PSBT/consolidation/portablecanonicalorder','wallet-group*.test.mjs;mercaweave-protocol.test.mjs;live-groups/RESULT.json'),
  ('SDK9-RECOVERY','Authenticatedbackup/restore,currentissuance/financialattestation,replayholds/originalsignedbytes','wallet-backup.test.mjs;wallet-recovery.test.mjs;wallet-group-recovery.test.mjs;live-wallets/RESULT.json;live-groups/RESULT.json'),
  ('SDK9-EXCHANGE','Permanentdeposits/24default/duplicatecredits/reorg/withdrawals/batches/orderedmapping','exchange-*.test.mjs;exchange-live/RESULT.json'),
  ('SDK9-TREASURY','Authorizedhot/cold/liquidity/PSBT/payout/consolidation/receiptproof/recovery','exchange-treasury.test.mjs;exchange-replenishment.test.mjs;exchange-live/RESTORED_FUNDED_AUDIT.json;merchant-live/RESULT.json'),
  ('SDK9-MERCHANT','URI/QR/invoices/idempotency/permanentownership/exactpartial/excess/expiry/late/6default/reorg','merchant-*.test.mjs;merchant-live/RESULT.json'),
  ('SDK9-REFUNDS','Explicitdestination/partialfullbudgets/concurrentexclusion/uncertainoriginalone-send','merchant-refunds.test.mjs;merchant-live/RESULT.json;SDK9_12_QUALIFICATION.json'),
  ('SDK9-ISOLATION','Merchant/processor scopes,readpermissions,no privatewalletleakSDK8-ACCESS-001','merchant-api.test.mjs;merchant-events-processor.test.mjs;merchant-live/RESULT.json'),
  ('SDK9-EVENTS','Durablesequences,independentconsumers/ack/replay/boundedretention/reorganizations','events.test.mjs;merchant-events-processor.test.mjs'),
  ('SDK9-WEBHOOKS','Approved4vectors,HMACv1/300sec/6attempts/retryfreshMAC/originalbody/dedup/TLSbounds','merchant-webhook*.test.mjs;webhook-live/RESULT.json'),
  ('SDK9-INTERRUPTION','Actualownedprocess/Workerexit,transactionalrollback,durableresume,originalclaims','storage.test.mjs;journal.test.mjs;native.test.mjs;wallet-group-recovery.test.mjs;merchant-webhook-interruption.test.mjs'),
  ('SDK9-INTEROP','Publicprotocol/address/transaction/PSBT/derivation/signature/recovery/webhookformats','wallet-interop.test.mjs;mercaweave-protocol.test.mjs;NATIVE_REVERSE_INTEROP_FINAL.json;SDK9_9_QUALIFICATION.json;SDK9_10_QUALIFICATION.json'),
  ('SDK9-PROPERTIES','1000primitive/512wire/256standard(490digests)/256group(476digests),retainedfinancialpropertyevidence','primitives.test.mjs;transactions.test.mjs;wallet-interop.test.mjs;SDK9_10_QUALIFICATION.json;SDK9_11_QUALIFICATION.json;SDK9_12_QUALIFICATION.json'),
  ('SDK9-DOCUMENTATION','11guides/6examples/20offlineexecutions/8strictworkflow-guidechecks/558rootexports','SDK9_14_QUALIFICATION.json;SDK9_PUBLIC_SIGNATURES.json'),
  ('SDK9-TRACEABILITY','405originaldeclarations and902publicclassmethods;authoritativefrozenrequirements','SDK9_10_REQUIREMENTS_TRACEABILITY.json;SDK9_METHOD_COMPATIBILITY.json'),
  ('SDK9-PROVENANCE','11nativeartifacts/48exports,110frozenhashes,3840historical/acceptedPython792reused onunchangedinputs','EVIDENCE_REUSE_RESULT.json;integrity-first.txt;SDK9_1_QUALIFICATION.json'),
  ('SDK9-DEPENDENCIES','PinnedNode/TS/compiler-declarations;zeroexternalnpmruntimepackages;retainedlicenses/advisoryreview','SDK9_TOOLCHAIN_PROVENANCE.json;SDK9_1_QUALIFICATION.json;SDK9_6_SQLITE_PROVIDER_QUALIFICATION.json'),
  ('SDK9-SECURITY','No unresolvedSDK9HIGH/CRITICAL;recordedLOWruntime/MEDIUMinheritedPythonrestrictions retained','SDK9_7_QUALIFICATION.json;SDK9_10_QUALIFICATION.json;SDK9_11_QUALIFICATION.json;SDK9_12_QUALIFICATION.json;SDK9_13_QUALIFICATION.json'),
 ]
 write(DOC/'SDK9_REQUIREMENT_GATES.json',dict(schema_version=1,status='QUALIFIED_PENDING_SYNCHRONIZATION',scope='SDK9 complete independent TypeScript mandatory categories;recordedrestrictionsapply;SDK10separate',gates=[dict(id=i,requirement=q,status='PASS',evidence=e)for i,q,e in gates]))
 evidence=[RUN/'RESULT.json',RUN/'SOURCE22_REUSE.json',RUN/'INSTALLED22_CJS_REUSE.json',RUN/'PACKAGE_CJS_FIRST_ATTEMPT.mjs',OUT/'EVIDENCE_REUSE_RESULT.json',OUT/'EVIDENCE_DIGEST_REVIEW.json',OUT/'BASELINE_PROVENANCE.json',OUT/'DEPENDENCY_RESULT.json',OUT/'NATIVE_REVERSE_INTEROP_FINAL.json',OUT/'NATIVE_REVERSE_INTEROP_SOURCE22.json',OUT/'integrity-first.txt',OUT/'strict-esm.txt',OUT/'strict-cjs.txt',OUT/'method-audit-first.txt',OUT/'DOCUMENTATION_FORMAT_CHANGE.json',OUT/'evidence-audit-first.txt',OUT/'evidence-audit-attempt2.txt',*logs]
 auxiliary=sorted(set((ROOT/'scripts').glob('sdk9_integrated*'))|{ROOT/'scripts/sdk9_evidence_audit.py',ROOT/'scripts/sdk9_method_compatibility.py',ROOT/'scripts/sdk9_documentation_inventory.mjs'})
 record=dict(schema_version=1,subphase='SDK9.15',status='QUALIFIED_PENDING_SYNCHRONIZATION',recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),prior_synchronized_commit=PRIOR,accepted_sdk9_percent_before_sync=87,accepted_overall_percent_before_sync=81.22,qualified_pending_weight=11,accepted_sdk9_percent_after_verified_sync=98,accepted_overall_percent_after_verified_sync=81.88,unique_current_framework_cases=525,source_current_qualified_executions=1050,installed_current_executions=2100,full_contexts=6,actual_source22_reuse=reuse,actual_installed22_cjs_reuse=cjs_reuse,physical_accumulated_attempt_totals=physical,skips_or_cancellations=0,all_current_contexts=run['contexts'],package_archive_sha256=run['archive_sha256'],package_inventory_count=499,public_runtime_exports=378,public_type_exports=180,declaration_files=246,typescript_source_sha256=source,auxiliary_sha256={str(p.relative_to(ROOT)):sha(p)for p in auxiliary},evidence_sha256={str(p.relative_to(ROOT)):sha(p)for p in evidence},requirements=len(gates),python_declarations_mapped=405,public_methods_reviewed=902,public_method_class_entries=179,indispensable_prior_evidence_files_verified=139,live_results_reused=provenance['live'],native_reverse_interoperability=reverse,native_sanitizer='Unchanged C++adapter/backend;acceptedNode22ASan/UBSan/LSan20casesreused;currentfullsuitefunctionalcleanuprequalified. NewJSownerWeakMapadditionsretainexistingprivateowneranddo notalterCpointerownership. Node24builtinOpenSSL24Bexitallocationrestrictionnotwaived.',frozen_hashes=110,historical_checks_reused=3840,accepted_python_unique_source_wheel_cases_reused=792,core_source_binaries_unchanged=True,python_source_unchanged=True,no_new_live_financial_work=True,new_core_nodes=0,new_blocks=0,new_live_financial_signatures_or_submissions=0,unresolved_sdk9_high=0,unresolved_sdk9_critical=0,failed_attempts=['CompleteNode22source525cases:524P/1FmissingpreservedTLSfixtureatnewharnessroot; exactfailedpathdiagnosed, originalfixturelocationreused, affected1PASS;524unchangedpassesreused','InstalledNode22CJS525cases:524P/1F;adapterrewroteESMchildprogramtoanundefinedrequirehelper; preservedoriginalprograms,affected1PASS;524unchangedpassesreused','Firstread-onlyevidenceauditusedlen()onintegernative-symbolcount; correctedschemaaccess, all139evidencedigestsverified;failurepreserved'],documentation_format_only='OnegeneratedAPItrailingblanklineremoved;normalizedcontentidentical;updatedinventoryhash.No runtime/docbehaviorchange.',retained_maintenance=['SDK3-BUILD-001','Coinbase100candidate/101normalwallet','Ordered repeated destinations withoutmerging','SDK4-HISTORY-001'],restrictions=['QualifiedpinnedLinuxx86-64Node22.24.0/24.24.0only','No unrestrictedproduction/cross-platform/stablerelease/publicationclaim','Node22builtinSQLiteAPIexperimental','SDK9-NATIVE-003LOWNode24OpenSSLexitallocationrestriction','SDK9-GROUP-001-PYTHONMEDIUMconcurrentportableexportrestriction;fullbackupownershippreserved','No live concurrentdatabaseinterchangeclaim','No distributedexactly-onceorguaranteedconfirmationfinalityclaim','SDK9.16finalauditopen;owneramendmentrequiresSTOPafterSDK9;SDK10NOT_STARTED;SDK11notbegun'],private_owner_records_excluded=True)
 write(DOC/'SDK9_15_QUALIFICATION.json',record);write(DOC/'SDK9_15_PACKAGE_QUALIFICATION.json',run);write(DOC/'SDK9_15_IMPLEMENTATION_SNAPSHOT.json',dict(schema_version=1,status='QUALIFIED_PENDING_SYNCHRONIZATION',source_sha256=source,auxiliary_sha256=record['auxiliary_sha256'],package_content_sha256=run['content_sha256']))
 acceptance=read(DOC/'SDK9_ACCEPTANCE_RECORDS.json');assert acceptance['sdk9_accepted_percent']==87;next(s for s in acceptance['subphases']if s['id']=='SDK9.15')['status']='QUALIFIED_PENDING_SYNCHRONIZATION';write(DOC/'SDK9_ACCEPTANCE_RECORDS.json',acceptance)
 method['status']='SDK9_15_QUALIFIED_PENDING_SYNCHRONIZATION';write(DOC/'SDK9_METHOD_COMPATIBILITY.json',method)
 print('PASS SDK9.15 all mandatorygates:525unique/1050source/2100installed;3152physical3150P2correctedharnessF;18reverse signatures;139indispensabledigests;0newfinancialwork;acceptancepending synchronization')
if __name__=='__main__':main()
