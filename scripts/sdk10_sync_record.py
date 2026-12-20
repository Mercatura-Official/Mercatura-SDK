#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Record acceptance only after independently checking authorized main equality."""
import datetime,json,subprocess,sys
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];DOC=ROOT/'docs/implementation/sdk10'
def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT,text=True).strip()
def write(path,value):path.write_text(json.dumps(value,indent=2)+'\n')
def main():
 phase=int(sys.argv[1]);implementation=git('rev-parse',sys.argv[2]);assert 1<=phase<=16
 assert git('branch','--show-current')=='main'
 assert git('remote','get-url','origin')=='https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK'
 head=git('rev-parse','HEAD');assert head==git('rev-parse','origin/main')==git('ls-remote','--exit-code','origin','refs/heads/main').split()[0]
 subprocess.run(['git','merge-base','--is-ancestor',implementation,head],cwd=ROOT,check=True)
 qualification=json.loads((DOC/f'SDK10_{phase}_QUALIFICATION.json').read_text());assert qualification['status'].startswith('PASS_')
 acceptance=json.loads((DOC/'SDK10_ACCEPTANCE_RECORDS.json').read_text())
 assert all(p['status']=='ACCEPTED'for p in acceptance['subphases'][:phase-1])
 target=acceptance['subphases'][phase-1];target.update(status='ACCEPTED',commit=implementation)
 accepted=sum(p['weight']for p in acceptance['subphases']if p['status']=='ACCEPTED');overall=round(82+.06*accepted,2)
 acceptance.update(sdk10_accepted_percent=accepted,overall_accepted_percent=overall,last_synchronized_commit=head)
 write(DOC/'SDK10_ACCEPTANCE_RECORDS.json',acceptance)
 gates=json.loads((DOC/'SDK10_REQUIREMENT_GATES.json').read_text());gate=gates['subphases'][phase-1];gate.update(status='ACCEPTED',commit=implementation)
 for req in gate['requirements']:assert req['status']=='QUALIFIED_PENDING_SYNC';req['status']='ACCEPTED'
 gates.update(sdk10_accepted_percent=accepted,overall_accepted_percent=overall,accepted_sdk10_percent=accepted,accepted_overall_percent=overall,last_synchronized_commit=head);write(DOC/'SDK10_REQUIREMENT_GATES.json',gates)
 trace=json.loads((DOC/'SDK10_CAPABILITY_MAP.json').read_text())
 for entry in trace['entries']+trace['method_classes']:
  if entry.get('go_status')==f'QUALIFIED_PENDING_SYNC_SDK10.{phase}':entry['go_status']=f'QUALIFIED_SDK10.{phase}'
  for method in entry.get('methods',[]):
   if method.get('go_status')==f'QUALIFIED_PENDING_SYNC_SDK10.{phase}':method['go_status']=f'QUALIFIED_SDK10.{phase}'
 write(DOC/'SDK10_CAPABILITY_MAP.json',trace)
 checkpoint=ROOT/'.qualification/sdk10/CONTINUATION.json';state=json.loads(checkpoint.read_text());state.update(status=f'SDK10_{phase}_ACCEPTED',sdk10_accepted_percent=accepted,current_overall_accepted_percent=overall,last_synchronized_commit=head,local_head=head,running_sdk10_jobs=[],unfinished_sdk10_local_changes=['Acceptance metadata for next subphase commit'],exact_next_action=f'Continue SDK10.{phase+1} implementation and independent qualification; no SDK11/12. All prior accepted subphases have direct authoritative synchronization.',updated_utc=datetime.datetime.now(datetime.timezone.utc).isoformat());state['subphases'][phase-1].update(status='ACCEPTED',commit=implementation);
 if phase==16:state.update(current_subphase='SDK10.16',exact_next_action='Finalize the tracked synchronized acceptance receipt and clean-tree equality; then STOP for owner SDK10 acceptance. Do not begin SDK11/12.')
 write(checkpoint,state)
 receipt=dict(status='PASS',recorded_utc=state['updated_utc'],phase=f'SDK10.{phase}',implementation_commit=implementation,local_head=head,origin_main=head,authoritative_main=head,sdk10_accepted_percent=accepted,overall_accepted_percent=overall)
 write(ROOT/f'.qualification/sdk10/SDK10_{phase}_SYNC.json',receipt)
 print(f'PASS SDK10.{phase} accepted/synchronized {implementation}; SDK10 {accepted}% overall {overall}%; authoritative main {head}')
if __name__=='__main__':main()
