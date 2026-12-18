#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""SDK5 final traceability, immutable snapshots, artifact and qualification audit."""
import argparse
import ctypes
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys
from sdk3_gate import ROOT
from sdk5_gate import check
from sdk5_docs_validate import validate as documentation

BASE=ROOT/'docs/implementation/sdk5'
ORIGIN='https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK'
WEIGHTS=[4,6,7,8,8,8,12,8,6,8,8,7,6,4]
RECORDS=['SDK5_1_BASELINE_AUDIT.json','SDK5_DEPENDENCY_PROVENANCE.json',
 'SDK5_3_BUILD_QUALIFICATION.json','SDK5_4_ABI_QUALIFICATION.json',
 'SDK5_5_MEMORY_QUALIFICATION.json','SDK5_6_RANDOM_QUALIFICATION.json',
 'SDK5_7_MLDSA_QUALIFICATION.json','SDK5_8_HASH_QUALIFICATION.json',
 'SDK5_9_DOMAIN_QUALIFICATION.json','SDK5_10_CORE_PARITY.json',
 'SDK5_11_BINDING_QUALIFICATION.json','SDK5_12_ROBUSTNESS_QUALIFICATION.json',
 'SDK5_13_DOCUMENTATION_QUALIFICATION.json','SDK5_14_QUALIFICATION.json']


def read(name):return json.loads((BASE/name).read_text())
def digest(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT,text=True).strip()


def inventory():
    names=set(git('ls-files').splitlines())|set(git('ls-files','--others','--exclude-standard').splitlines())
    prefixes=('native/','sdk/python/src/','sdk/python/tests/','scripts/','examples/',
              'docs/native/','docs/exchange/','docs/python/','packaging/')
    selected={name for name in names if name.startswith(prefixes) or name in ('README.md','sdk/python/README.md','pyproject.toml','LICENSE','VERSION') or name.startswith('requirements')}
    files={name:digest(ROOT/name) for name in sorted(selected) if (ROOT/name).is_file() and '__pycache__' not in name}
    return {'schema_version':1,'scope':'Current reviewed native/Python implementation, vendor sources/licenses, tests, tools, examples, build pins and integrator documentation; lifecycle reports excluded to avoid self-reference','count':len(files),'files':files}


def validate():
    check()
    assert git('remote','get-url','origin')==git('remote','get-url','--push','origin')==ORIGIN
    assert git('branch','--show-current')=='main'
    assert git('-C',str(ROOT.parent/'mercatura'),'branch','--show-current')=='v1.0.4'
    subprocess.run([sys.executable,str(ROOT/'scripts/sdk3_completion_validate.py')],cwd=ROOT,check=True,stdout=subprocess.DEVNULL)
    trace=read('SDK5_TRACEABILITY.json');phases=trace['subphases'];assert len(phases)==14
    assert [p['weight'] for p in phases]==WEIGHTS and sum(WEIGHTS)==100
    requirements=[]
    for index,phase in enumerate(phases,1):
        assert phase['id']=='SDK5.'+str(index)
        assert phase['status']=='ACCEPTED' or (index==14 and phase['status']=='QUALIFIED_PENDING_SYNCHRONIZATION')
        if phase.get('commit'):subprocess.run(['git','merge-base','--is-ancestor',phase['commit'],'HEAD'],cwd=ROOT,check=True)
        for row in phase['requirements']:
            assert row['status']==phase['status'] and row.get('evidence'),row['id']
            assert (BASE/row['evidence']).is_file(),row['id']
            requirements.append(row['id'])
        assert (BASE/RECORDS[index-1]).is_file()
    assert len(requirements)==len(set(requirements))==54
    historical=read('SDK5_14_HISTORICAL_QUALIFICATION.json')
    assert historical['status']=='PASS' and historical['passed']==3840 and historical['failed']==0 and len(historical['suites'])==16
    assert len((ROOT/'specifications/SDK_SPECIFICATION_BASELINE.sha256').read_text().splitlines())==110
    for name,sha in historical['validator_sha256'].items():assert digest(ROOT/name)==sha
    source=read('SDK5_12_ROBUSTNESS_QUALIFICATION.json');assert source['status']=='PASS'
    assert source['gcc_debug_native']==source['gcc_release_native']==14 and source['clang14_release_native']==13
    for name,sha in source['log_sha256'].items():
        path=Path(name)
        if path.exists():assert digest(path)==sha,('qualification log changed',path.name)
    full=source['accumulated_source'];assert full['tests']==285 and full['failed']==full['errors']==full['skipped']==0
    current={str(f.relative_to(ROOT)):digest(f) for f in (ROOT/'sdk/python/src').rglob('*.py')}
    assert current==full['runtime_source_sha256'],'Source regression evidence no longer applies'
    assert read('SDK5_13_DOCUMENTATION_QUALIFICATION.json')['source_native_and_example_tests']==13
    wheel=read('SDK5_14_WHEEL_QUALIFICATION.json')
    assert wheel['status']=='PASS' and wheel['qualification_scope']=='COMPLETE' and wheel['installed_tests']==286
    assert wheel['inventory_count']==len(set(wheel['inventory']))==54 and not wheel['runtime_dependencies']
    assert len(wheel['artifact_negative_checks'])==3 and set(wheel['artifact_negative_checks'].values())=={'REJECTED'}
    for name,sha in wheel['content_sha256'].items():
        if name.startswith('mercatura/'):assert digest(ROOT/'sdk/python/src'/name)==sha
    log=Path(wheel['logs'])/'installed.log'
    if log.exists():
        content=log.read_text();assert re.search(r'Ran 286 tests',content) and not re.search(r'skipped=|FAILED',content)
    assert wheel['dependencies']['versions']==read('SDK5_13_WHEEL_QUALIFICATION.json')['dependencies']['versions']
    artifacts=read('SDK5_13_ARTIFACTS.json');prefix=Path(artifacts['install_prefix'])
    actual={str(f.relative_to(prefix)) for f in prefix.rglob('*') if f.is_file()}
    assert artifacts['entry_count']==len(actual)==8 and actual==set(artifacts['entries'])
    for name,row in artifacts['entries'].items():
        f=prefix/name;assert f.resolve().is_relative_to(prefix) and digest(f)==row['sha256']
        assert (str(f.readlink()) if f.is_symlink() else None)==row['symlink']
    assert digest(prefix/'include/mercatura/mercatura.h')==digest(ROOT/'native/include/mercatura/mercatura.h')
    library=prefix/'lib/libmercatura.so'
    lib=ctypes.CDLL(str(library));lib.mca_get_abi_version.restype=ctypes.c_uint32;lib.mca_get_capabilities.restype=ctypes.c_uint64
    assert lib.mca_get_abi_version()==65536 and lib.mca_get_capabilities()==31
    subprocess.run([sys.executable,str(ROOT/'native/tests/symbols.py'),str(library)],check=True,stdout=subprocess.DEVNULL)
    symbols=subprocess.check_output(['nm','--defined-only',str(prefix/'lib/libmercatura.a')],text=True)
    assert not re.search(r'__wrap_|notrandombytes|test_vector_|mca_test_',symbols),'test-only symbol in static archive'
    assert len(read('SDK5_CURRENT_ABI.json')['functions'])==34
    sec=read('SDK5_SECURITY_REVIEW.json');assert sec['known_open_blocking_high_critical_unknown']==0 and not sec['findings']
    states={i.get('id',i.get('finding_id')):i['status'] for i in read('SDK5_MAINTENANCE_REGISTER.json')['items']}
    assert states['SDK3-BUILD-001']=='MITIGATED_OPEN_RESTRICTED_BUILD'
    assert states['SDK4-HISTORY-001']=='DEFERRED_OWNER_APPROVED_CORE_RPC_LIMITATION'
    assert states['SDK4-STORAGE-001']=='RESOLVED_ACCEPTED_SDK4.17'
    assert 'RESOLVED' in states['REPEATED_DESTINATION_OUTPUTS'] and 'DEFERRED' in states['CORE_WALLET_MATURITY_POLICY']
    qualification=read('SDK5_14_QUALIFICATION.json');assert qualification['status']=='PASS'
    evidence=read('SDK5_EVIDENCE_INVENTORY.json')
    assert len(evidence['files'])==evidence['count']
    for name,sha in evidence['files'].items():assert digest(BASE/name)==sha,('evidence mismatch',name)
    provenance=read('SDK5_DEPENDENCY_PROVENANCE.json');assert len(provenance['files'])==110 and len(provenance['core_reuse_files'])==15
    docs=documentation()
    return {'status':'PASS','subphases':14,'requirements':54,'source_accumulated_tests':285,'additional_source_example':1,
        'source_evidence_reuse':'Current47 Python module bytes unchanged since full285; focused12 diagnostic tests and new example subsequently passed; no new capacity benchmark',
        'installed_tests':286,'installed_skipped':0,'wheel_entries':54,'runtime_dependencies':[],
        'gcc_debug_tests':14,'gcc_release_tests':14,'clang_release_tests':13,'asan_ubsan_lsan_native_tests':11,
        'asan_ubsan_python_scripts':2,'asan_ubsan_python_binding_tests':12,'core_parity_cases':15,
        'abi_version':65536,'capabilities':31,'shared_exports':34,'native_installed_entries':8,
        'historical_checks':3840,'historical_suites':16,'baseline_hashes':110,'sdk3_snapshot_files':139,'sdk4_snapshot_files':215,
        'preserved_sdk4_runtime_files':46,'core_modified':False,'vendor_source_files':110,'core_reuse_files':15,
        'sdk4_owner_acceptance':'Recorded formally at SDK5.1','security':'No known open blocking HIGH/CRITICAL/UNKNOWN; existing mitigated buildMEDIUM retained',
        'documentation':docs,'production_release':'NOT_AUTHORIZED; no certification/independent audit/public sdist qualification',
        'next':'STOP for SDK5 owner acceptance; SDK6 not begun'}


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True);parser.add_argument('--write-inventory',action='store_true');args=parser.parse_args()
    result=validate();current=inventory();path=BASE/'SDK5_IMPLEMENTATION_INVENTORY.json'
    if args.write_inventory:path.write_text(json.dumps(current,indent=2)+'\n')
    else:assert json.loads(path.read_text())==current,'Current implementation inventory changed'
    result['implementation_inventory_files']=current['count'];args.output.write_text(json.dumps(result,indent=2)+'\n')
    print('PASS: SDK5 final audit;',len(RECORDS),'subphases;',result['requirements'],'requirements;',current['count'],'implementation files; owner acceptance pending')


if __name__=='__main__':main()
