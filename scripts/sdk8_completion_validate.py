#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Verify SDK8 acceptance closure, exact inventories and current qualification."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
from sdk8_docs_validate import validate as documents
ROOT=Path(__file__).resolve().parents[1];D=ROOT/'docs/implementation/sdk8'


def read(name):return json.loads((D/name).read_text())
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def valid_digest_inventory(name,prefix):
    data=read(name)
    if data['count']!=len(data['files']):raise ValueError('inventory count mismatch '+name)
    for path,digest in data['files'].items():
        p=prefix/path
        if sha(p)!=digest:raise ValueError('inventory changed '+path)
    return data['count']


def validate(*,pending=False,remote=False):
    accepted=read('SDK8_ACCEPTANCE_RECORDS.json');trace=read('SDK8_TRACEABILITY.json');phases=trace.get('subphases',trace.get('phases'))
    if len(accepted['subphases'])!=16 or len(phases)!=16:raise ValueError('sixteen subphases required')
    if sum(p['weight'] for p in accepted['subphases'])!=100:raise ValueError('weight mismatch')
    requirements=[]
    for index,(phase,t) in enumerate(zip(accepted['subphases'],phases),1):
        if phase['id']!=f'SDK8.{index}' or t['id']!=phase['id']:raise ValueError('phase ordering mismatch')
        q=read(phase['qualification'])
        if not q['status'].startswith(('PASS','QUALIFIED')):raise ValueError('qualification incomplete '+phase['id'])
        if pending and index==16:
            if phase['status']!='QUALIFIED_PENDING_COMMIT_AND_SYNCHRONIZATION':raise ValueError('final pending acceptance missing')
        else:
            if phase['status']!='ACCEPTED' or not phase['commit']:raise ValueError('unsynchronized phase '+phase['id'])
            subprocess.run(['git','merge-base','--is-ancestor',phase['commit'],'HEAD'],cwd=ROOT,check=True,capture_output=True)
            original=json.loads(subprocess.check_output(['git','show',phase['commit']+':docs/implementation/sdk8/'+phase['qualification']],cwd=ROOT))
            if not original['status'].startswith(('PASS','QUALIFIED')):raise ValueError('phase commit lacks passing evidence')
        ids=[r['id'] for r in t['requirements']]
        if ids!=phase['requirement_ids']:raise ValueError('traceability mismatch')
        if any(r['status'] not in ('ACCEPTED','QUALIFIED') or 'evidence' not in r for r in t['requirements']):raise ValueError('requirement not qualified')
        requirements.extend(ids)
    if len(requirements)!=83 or len(set(requirements))!=83:raise ValueError('83 unique requirements required')
    source=read('SDK8_15_SOURCE_COVERAGE.json');installed=read('SDK8_15_INSTALLED_COVERAGE.json');base=read('SDK8_15_WHEEL_QUALIFICATION.json');inputs=read('SDK8_15_TEST_INPUTS.json')
    correction=read('SDK8_15_ACCESS_QUALIFICATION.json');wheel=read('SDK8_15_ACCESS_WHEEL_QUALIFICATION.json');current=read('SDK8_15_CURRENT_TEST_INPUTS.json')
    for run in (source,installed):
        if run['status']!='PASS' or run['tests_run']!=inputs['discovered_test_count'] or any(run[k] for k in ('failures','errors','skipped')):raise ValueError('full baseline regression gate incomplete')
    if source['package_root']!=str(ROOT/'sdk/python/src/mercatura') or installed['package_root']==source['package_root']:raise ValueError('source/installed isolation invalid')
    if base['qualification_scope']!='COMPLETE' or base['installed_tests']!=installed['tests_run']:raise ValueError('full baseline wheel run missing')
    if correction['status']!='PASS' or correction['source_tests']!=20 or wheel['installed_tests']!=20:raise ValueError('current API correction qualification missing')
    baseline_ids=set(inputs['test_ids']);focused_ids=set(correction['test_ids']);current_ids=set(current['test_ids'])
    if len(inputs['test_ids'])!=796 or len(baseline_ids)!=790 or len(focused_ids)!=20 or len(baseline_ids&focused_ids)!=18 or baseline_ids|focused_ids!=current_ids or len(current['test_ids'])!=798 or len(current_ids)!=792:raise ValueError('complete accumulated current case inventory mismatch')
    if sorted(correction['changed_methods'])!=['MerchantFinanceAPI.__init__','MerchantFinanceAPI._check'] or correction['unchanged_api_functions']!=53:raise ValueError('correction scope drift')
    changes=[n for n in wheel['content_sha256'] if base['content_sha256'].get(n)!=wheel['content_sha256'][n]]
    if sorted(changes)!=['mercatura/merchant/api.py','mercatura_sdk-1.0.0.dev0.dist-info/RECORD']:raise ValueError('unexpected baseline/current wheel input changes')
    if wheel['inventory_count']!=118 or wheel['runtime_dependencies']:raise ValueError('current package integrity failed')
    for artifact in (base,wheel):
        if sha(Path(artifact['retained_wheel']))!=artifact['wheel_sha256']:raise ValueError('retained wheel missing/changed')
    for name,digest in current['files'].items():
        if sha(ROOT/name)!=digest:raise ValueError('current qualification input changed '+name)
    for name,digest in inputs['files'].items():
        if name!='sdk/python/src/mercatura/merchant/api.py' and current['files'].get(name)!=digest:raise ValueError('unqualified baseline input change '+name)
    old_api=subprocess.check_output(['git','show','0de68ae7131661df755c68abd1302caaf0d996a9:sdk/python/src/mercatura/merchant/api.py'],cwd=ROOT)
    if hashlib.sha256(old_api).hexdigest()!=inputs['files']['sdk/python/src/mercatura/merchant/api.py']:raise ValueError('baseline source API snapshot unavailable')
    for name in ('SDK8_15_LIVE_AUDIT.json','SDK8_15_NOTIFICATION_AUDIT.json','SDK8_15_CORE_NATIVE_INTEGRITY.json','SDK8_15_PUBLIC_PREVIEW_LIVE.json'):
        if read(name)['status']!='PASS':raise ValueError('actual gate missing '+name)
    findings=read('SDK8_FINDINGS.json')['items']
    if any(x['severity'] in ('HIGH','CRITICAL') and not x['status'].startswith('RESOLVED') for x in findings):raise ValueError('HIGH/CRITICAL finding remains')
    if accepted['owner_sdk8_completion_acceptance']!='PENDING':raise ValueError('owner acceptance must remain pending')
    implementation=valid_digest_inventory('SDK8_IMPLEMENTATION_INVENTORY.json',ROOT)
    evidence=valid_digest_inventory('SDK8_EVIDENCE_INVENTORY.json',D)
    doc=documents()
    core=ROOT.parent/'mercatura'
    if subprocess.check_output(['git','rev-parse','HEAD'],cwd=core,text=True).strip()!='a2e485bfa85c621a9dbace3e6a587544ac3fafdd':raise ValueError('Core pin changed')
    if subprocess.check_output(['git','status','--porcelain','--untracked-files=no'],cwd=core,text=True):raise ValueError('Core tracked tree changed')
    if remote:
        if subprocess.check_output(['git','status','--porcelain'],cwd=ROOT,text=True):raise ValueError('SDK tree not clean')
        local=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip()
        remote_head=subprocess.check_output(['git','ls-remote','origin','refs/heads/main'],cwd=ROOT,text=True).split()[0]
        if local!=remote_head:raise ValueError('authoritative synchronization failed')
    result=dict(status='PASS',subphases=16,requirements=83,source_tests=len(current['test_ids']),installed_tests=len(current['test_ids']),unique_case_ids_per_mode=len(current_ids),wheel_files=118,
        implementation_files=implementation,evidence_files=evidence,guides=doc['guides'],sdk9_started=False,
        final_acceptance='QUALIFIED_PENDING_COMMIT_AND_SYNCHRONIZATION' if pending else 'SDK8_COMPLETE_OWNER_ACCEPTANCE_PENDING')
    print(json.dumps(result,sort_keys=True));return result


if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--pending-final-commit',action='store_true');p.add_argument('--verify-remote',action='store_true');args=p.parse_args();validate(pending=args.pending_final_commit,remote=args.verify_remote)
