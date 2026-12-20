#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Write LOCAL-ONLY combined owner report/checkpoint; never stage private history."""
import datetime,hashlib,json,shutil,subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];PRIVATE=ROOT/'.qualification/sdk9-10';D=ROOT/'docs/implementation/sdk10'
def read(p):return json.loads(p.read_text())
def write(p,v):p.write_text(json.dumps(v,indent=2)+'\n')
def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT,text=True).strip()
def main():
 target=PRIVATE/'OWNER_FINAL_REPORT.md';original=PRIVATE/'OWNER_FINAL_REPORT.md.before-sdk10-20261220T055232Z';assert original.is_file();preserved=PRIVATE/'OWNER_FINAL_REPORT.SDK9_PRESERVED.md'
 if not preserved.exists():shutil.copyfile(original,preserved)
 assert preserved.read_bytes()==original.read_bytes()
 for p in (target,PRIVATE/'OWNER_DECISION_LOG.md',preserved):
  subprocess.run(['git','check-ignore','--quiet',str(p.relative_to(ROOT))],cwd=ROOT,check=True);assert not git('ls-files','--',str(p.relative_to(ROOT)))
 state=read(ROOT/'.qualification/sdk10/CONTINUATION.json');a=read(D/'SDK10_ACCEPTANCE_RECORDS.json');q=read(D/'SDK10_15_QUALIFICATION.json');now=datetime.datetime.now(datetime.timezone.utc);start=datetime.datetime.fromisoformat(state['sdk10_started_utc']);seconds=(now-start).total_seconds();h=int(seconds)//3600;m=int(seconds)%3600//60;s=int(seconds)%60
 history=(PRIVATE/'OWNER_DECISION_LOG.md').read_text();technical=(D/'SDK10_COMPLETION_REPORT.md').read_text();commits='\n'.join('- '+p['id']+': '+(p.get('commit')or'qualified; final commit pending')+' ('+p['status']+')'for p in a['subphases']);deferred=read(D/'SDK10_DEFERRED_REQUIREMENTS_DISPOSITION.json')
 summary=f'''# Combined SDK9–SDK10 LOCAL-ONLY owner final report

Recorded UTC: {now.isoformat()}
SDK10 wall-clock execution start: {start.isoformat()}
SDK10 wall-clock elapsed through this record: {h}h {m}m {s}s ({seconds:.3f}seconds).
Wall-clock includes recorded continuation/reset intervals; it is not CPU time.
SDK9 elapsed/completion information is preserved verbatim below where recorded;
no unsupported combined active-time total is invented.

SDK9 owner acceptance: explicit standalone SDK10 directive accepted completedSDK9.
SDK9 implementation:5fd581b3792ad23cf880f3871d65eb3e679d71cf.
SDK9 synchronized receipt:9a18ba2a85a694adb9d2bb54ee51059a31cff594.
SDK10 accepted progress:{a['sdk10_accepted_percent']}%; overall:{a['overall_accepted_percent']}%.
Current last verified synchronized commit:{state['last_synchronized_commit']}.
Owner-report generation HEAD:{git('rev-parse','HEAD')}.

SDK10 implements the complete approved Go observable scope:405reference declarations,
179classes/902methods,102SQLite provider operations,124errors,160RPC catalogue,
2633Go declarations/19public packages,156documented constructors and7examples.
Current source/race:1122unique cases each (2244leaf executions). Copied currentCGO0:
819leaf executions, separately counted; externalCGO1/0 application binaries alsoPASS.
Applicable pointer/sanitizer/fuzz,36migration versions, actual SIGKILL, owned-Core
original transactions/reorgs and bidirectional native/PSBT/backup/webhook formats
remain independently qualified with exact relevant hash/runtime evidence.
No unresolved SDK10 HIGH/CRITICAL or mandatory in-scope deferred requirement.
No production/mainnet wallet/funds, Core/consensus/policy change, package publication,
release tag or SDK11/12 implementation. Both ownedfixturesSTOPPED234; all3reserved
never-spend inputs and sealedSDK9DB preserved. No backgroundfinancialjob executing.

All6maintenance matters remain: restrictedPythonsetuptools;100/101maturity;
repeated-destinationCoreconstruction;SDK4-HISTORY-001;Node24exitallocation;
Python concurrentportablegroupexport. ExplicitPython/TypeScript retirement-attestation
grammars also remain. LOWSDK10-EVIDENCE-001 excludes3derivedsummaryhash mismatches;
617underlying recorded files match; current/fresh gates pass. Original expected
hashes and actual files retained; original overwritten initial summary bytes are
not falsely claimed recoverable. All findings/technical restrictions are public.

Exact SDK10 implementation commit inventory:
{commits}

Frozen deferred register remains unchanged. DEF-019/020 are qualified SDK10;
DEF-001–018 preserve historical accepted completion/restrictions. DEF-021–027
remain SDK11/12; DEF-028–030 remain FUTURE. No mandatorySDK10 item deferred.
Full disposition:docs/implementation/sdk10/SDK10_DEFERRED_REQUIREMENTS_DISPOSITION.json.

Owner attention: acceptSDK10 after final synchronized receipt; authorizeSDK11
separately if desired. Recommended SDK11 starting point: final comprehensive
security, independent binary provenance and approved additional-platform qualification
from the exact synchronized checkpoint. Maintain all6matters; any Core maintenance
or Python correction needs its separately scoped authorization. SDK11checkpoint
preparation alone starts no implementation.

This report includes the complete preserved SDK9report and complete combined
SDK9+SDK10 autonomous engineering history. It remains Gitignored/untracked.
No private decisions are copied into tracked technical records.

## SDK10 technical completion and qualification report

{technical}

## Preserved accepted SDK9 owner report — verbatim

{preserved.read_text()}

## Complete preserved combined autonomous engineering decision history

{history}
'''
 target.write_text(summary)
 next_dir=ROOT/'.qualification/sdk11';next_dir.mkdir(parents=True,exist_ok=True)
 continuation=dict(schema_version=1,status='PREPARED_ONLY_NOT_STARTED_AWAIT_OWNER_SDK10_ACCEPTANCE_AND_SDK11_AUTHORIZATION',recorded_utc=now.isoformat(),sdk10_accepted_percent=a['sdk10_accepted_percent'],overall_sdk_percent=a['overall_accepted_percent'],last_synchronized_commit=state['last_synchronized_commit'],sdk10_subphases=a['subphases'],sdk9_receipt='9a18ba2a85a694adb9d2bb54ee51059a31cff594',core_reference='a2e485bfa85c621a9dbace3e6a587544ac3fafdd',core_version='1.0.4',sdk_version='1.0.0-dev',stable_target='1.0.0',current_unique_go_source_race_cases=1122,public_traceability='docs/implementation/sdk10/SDK10_THREE_LANGUAGE_COMPATIBILITY.json',technical_completion='docs/implementation/sdk10/SDK10_COMPLETION_REPORT.md',private_owner_report='.qualification/sdk9-10/OWNER_FINAL_REPORT.md',private_decisions='.qualification/sdk9-10/OWNER_DECISION_LOG.md',continuation='.qualification/sdk10/CONTINUATION.json',owned_fixtures=state['owned_fixtures'],never_spend=state['never_spend_retained_outpoints'],running_jobs=[],six_inherited_matters=read(D/'SDK10_FINDINGS_REGISTER.json')['inherited_matters'],future_scope=['Final security qualification','Independent release-binary provenance','Approved additional-platform qualification'],requirements_deferred=[r['id']for r in deferred['requirements']if r['current_disposition']=='DEFERRED_TO_AUTHORIZED_FUTURE_PHASE'],prohibited_without_new_authorization=['SDK11implementation','SDK12implementation','Core/consensus/policy/Pythonreference changes','Production/mainnet wallets/funds','Dependency additions requiring approval','Publicpublication/stabletags'],next_action='STOP. Wait for owner SDK10 acceptance and explicit SDK11authorization; verify direct originmain/clean tree, frozen/Core/native/PyTS and private fixtureownership before future work.')
 write(next_dir/'CONTINUATION.json',continuation);write(ROOT/'.qualification/sdk10/SDK11_CONTINUATION.json',continuation)
 write(ROOT/'.qualification/sdk10/final/OWNER_REPORT_RECORD.json',dict(status='PASS_LOCAL_ONLY',recorded_utc=now.isoformat(),sdk10_start_utc=start.isoformat(),sdk10_elapsed_wall_seconds=seconds,owner_report_sha256=hashlib.sha256(target.read_bytes()).hexdigest(),decision_log_sha256=hashlib.sha256(history.encode()).hexdigest(),sdk9_preserved_report_sha256=hashlib.sha256(preserved.read_bytes()).hexdigest(),owner_report_ignored=True,sdk11_implementation_started=False))
 print('PASS LOCAL-ONLY owner report and prepared-only SDK11checkpoint; no private contents emitted')
if __name__=='__main__':main()
