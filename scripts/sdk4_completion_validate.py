#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Final SDK4 evidence/traceability/inventory validation; no Core mutations."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
from sdk3_gate import ROOT,integrity

BASE=ROOT/'docs/implementation/sdk4'


def read(name):return json.loads((BASE/name).read_text())
def digest(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT,text=True).strip()


def validate():
    traceability=read('SDK4_TRACEABILITY.json');master=(BASE/'SDK4_MASTER_WORK_ORDER.md').read_text()
    expected=set()
    for match in re.finditer(r'^## \d+\. (SDK4\.\d+) .*?\n(.*?)(?=^## |\Z)',master,re.M|re.S):
        expected.update(match[1]+'.'+letter for letter in re.findall(r'^([A-Z])\. ',match[2],re.M))
    rows=traceability['requirements']
    assert len(expected)==268 and len(rows)==268 and {r['id'] for r in rows}==expected
    for row in rows:
        assert row['status']=='ACCEPTED' or (row['id'].startswith('SDK4.18.') and row['status']=='QUALIFIED_PENDING_SYNC')
        assert row.get('evidence')
    phases=traceability['subphases'];assert len(phases)==18 and sum(p['weight'] for p in phases)==100
    for index,phase in enumerate(phases,1):
        assert phase['id']=='SDK4.'+str(index)
        assert phase['status']=='ACCEPTED' or (index==18 and phase['status']=='QUALIFIED_PENDING_SYNC')
        if phase.get('commit'):
            subprocess.run(['git','merge-base','--is-ancestor',phase['commit'],'HEAD'],cwd=ROOT,check=True)
    closure=read('SDK4_STORAGE_CLOSURE.json')
    assert closure['status']=='RESOLVED_ACCEPTED_SDK4.17' and len(closure['requirements'])==11
    assert all(x['status']=='ACCEPTED' for x in closure['requirements'].values())
    source=read('SDK4_17_FINAL_SOURCE_QUALIFICATION.json')
    assert source['status']=='PASS' and source['tests_run']==273
    source_paths={str(p.relative_to(ROOT)) for p in (ROOT/'sdk/python/src/mercatura').rglob('*.py')}
    assert source_paths==set(source['source_sha256'])
    for group in ('source_sha256','test_sha256'):
        for name,sha in source[group].items():assert digest(ROOT/name)==sha,(group,name)
    installed=read('SDK4_17_FINAL_INSTALLED_COVERAGE.json')
    assert installed['status']=='PASS' and installed['tests_run']==273 and installed['skipped']==0
    for name,value in installed['coverage']['modules'].items():assert digest(ROOT/'sdk/python/src/mercatura'/name)==value['sha256']
    package=read('SDK4_18_PACKAGE_QUALIFICATION.json')
    assert package['status']=='PASS' and package['inventory_count']==52 and package['installed_tests']==5
    assert len(package['inventory'])==len(set(package['inventory']))==52 and not package['runtime_dependencies']
    assert set(package['inventory'])==set(read('SDK4_17_FINAL_PACKAGE_QUALIFICATION.json')['inventory'])
    sdk_files={name:sha for name,sha in package['content_sha256'].items() if name.startswith('mercatura/')}
    assert len(sdk_files)==46
    for name,sha in sdk_files.items():assert digest(ROOT/'sdk/python/src'/name)==sha,name
    assert set(package['artifact_negative_checks'].values())=={'REJECTED'} and len(package['artifact_negative_checks'])==3
    assert package['dependencies']['versions']==read('SDK4_17_FINAL_PACKAGE_QUALIFICATION.json')['dependencies']['versions']
    historical=read('SDK4_18_HISTORICAL_QUALIFICATION.json')
    assert historical['status']=='PASS' and historical['passed']==3840 and historical['failed']==0 and len(historical['suites'])==16
    for name,sha in historical['validator_sha256'].items():assert digest(ROOT/name)==sha
    security=read('SDK4_17_SECURITY_REVIEW.json');assert security['known_open_blocking_high_critical_unknown']==0
    issues=read('SDK4_PATCH_REGISTER.json')['items']
    states={item.get('id',item.get('finding_id')):item['status'] for item in issues}
    assert states['SDK3-BUILD-001']=='MITIGATED_OPEN_RESTRICTED_BUILD'
    assert states['SDK4-HISTORY-001']=='DEFERRED_OWNER_APPROVED_CORE_RPC_LIMITATION'
    assert states['SDK4-STORAGE-001']=='RESOLVED_ACCEPTED_SDK4.17'
    assert 'RESOLVED' in states['REPEATED_DESTINATION_OUTPUTS'] and 'DEFERRED' in states['CORE_WALLET_MATURITY_POLICY']
    policy=read('SDK4_COMPATIBILITY_MATRIX.json');assert policy['core_modified'] is False and not policy['runtime_dependencies']
    assert policy['core_commit']=='a2e485bfa85c621a9dbace3e6a587544ac3fafdd'
    assert policy['core_rpc_resource_disposition']['unrestricted_production_scalability'] is False
    assert git('-C',str(ROOT.parent/'mercatura'),'rev-parse','HEAD')==policy['core_commit']
    assert git('-C',str(ROOT.parent/'mercatura'),'branch','--show-current')=='v1.0.4'
    assert git('-C',str(ROOT.parent/'mercatura'),'diff','HEAD','--name-only')==''
    origin='https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK'
    assert git('remote','get-url','origin')==origin and git('remote','get-url','--push','origin')==origin
    integrity()
    from sdk4_documentation_validate import validate as documentation
    docs=documentation()
    for name in ('README.md','sdk/python/README.md'):
        path=ROOT/name
        for target in re.findall(r'\[[^\]]*\]\(([^)]+)\)',path.read_text()):
            if re.match(r'^[A-Za-z][A-Za-z0-9+.-]*:',target) or target.startswith('#'):continue
            assert (path.parent/target.split('#',1)[0]).resolve().is_file(),(name,target)
    return dict(status='PASS',lettered_requirements=268,subphases=18,storage_requirements=11,
        sdk4_18_status=phases[-1]['status'],source_and_installed_tests=273,final_metadata_wheel_tests=5,
        byte_identical_sdk_files=46,exact_wheel_entries=52,wheel_sha256=package['wheel_sha256'],
        coverage_percent=installed['coverage']['percent'],historical_checks=3840,historical_suites=16,
        baseline_hashes=110,sdk3_snapshot_files=139,core_version='1.0.4',core_commit=policy['core_commit'],
        core_tracked_source_unchanged=True,preexisting_core_untracked_files='Observed and left untouched; not a claim of a fully clean Core working tree',
        source_wheel_reuse='Final SDK4.17 runtime/test hashes match; SDK4.18 package README/METADATA changed only; all46 SDK file bytes match qualified source and installed273 evidence; final fresh wheel passes5 examples and negative artifact checks',
        documentation=docs,production_release='NOT_AUTHORIZED_NOT_UNRESTRICTED_QUALIFIED',sdk5='NOT_STARTED')


def inventory():
    prefixes=('sdk/python/src/','sdk/python/tests/','scripts/','examples/','docs/exchange/','docs/python/')
    names=set(git('ls-files').splitlines())|set(git('ls-files','--others','--exclude-standard').splitlines())
    selected={n for n in names if n.startswith(prefixes) or n in ('README.md','sdk/python/README.md','pyproject.toml','LICENSE') or n.startswith('requirements')}
    files={name:digest(ROOT/name) for name in sorted(selected) if (ROOT/name).is_file() and '__pycache__' not in name}
    return dict(schema_version=1,scope='Exact current implementation, tests, build/qualification scripts, examples and integration documentation; lifecycle/acceptance reports tracked separately to avoid self-reference',files=files,count=len(files))


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True);parser.add_argument('--write-inventory',action='store_true');args=parser.parse_args()
    report=validate();current=inventory();target=BASE/'SDK4_IMPLEMENTATION_INVENTORY.json'
    if args.write_inventory:target.write_text(json.dumps(current,indent=2)+'\n')
    else:assert read(target.name)==current,'Implementation inventory changed'
    report['implementation_inventory_files']=current['count']
    args.output.write_text(json.dumps(report,indent=2)+'\n')
    print('PASS: SDK4 final audit;268 requirements;18 subphases;',current['count'],'implementation files; no unrestricted production/SDK5 claim')


if __name__=='__main__':main()
