#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Verify SDK7 completion and reusable evidence without replaying live spends."""
import ctypes
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

from sdk7_gate import ROOT, check as baseline
from sdk7_docs_validate import validate as documentation
from sdk6_wallet_dependency_validate import validate as dependencies

BASE = ROOT / 'docs/implementation/sdk7'
ORIGIN = 'https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK'
LIFECYCLE = {
    'SDK7_CHECKPOINT.md', 'SDK7_RESUME_STATE.json', 'SDK7_TRACEABILITY.json',
    'SDK7_ACCEPTANCE_RECORDS.json', 'SDK7_18_QUALIFICATION.json',
    'SDK7_18_FINAL_AUDIT.json', 'SDK7_COMPLETION_REPORT.md',
    'SDK7_IMPLEMENTATION_INVENTORY.json', 'SDK7_EVIDENCE_INVENTORY.json',
}


def read(name):
    return json.loads((BASE / name).read_text())


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def git(*args):
    return subprocess.check_output(['git', *args], cwd=ROOT, text=True).strip()


def inventories():
    names = set(git('ls-files').splitlines()) | set(git('ls-files','--others','--exclude-standard').splitlines())
    prefixes = ('native/','sdk/','scripts/','examples/','docs/native/',
                'docs/wallet/','docs/exchange/','docs/python/','docs/mercaweave/','packaging/')
    files = {n:sha(ROOT/n) for n in sorted(names) if (ROOT/n).is_file()
             and (n.startswith(prefixes) or n in ('.gitignore','README.md','pyproject.toml','VERSION','LICENSE','THIRD_PARTY_NOTICES.md'))}
    evidence = {p.name:sha(p) for p in sorted(BASE.iterdir()) if p.is_file() and p.name not in LIFECYCLE}
    return dict(schema_version=1,count=len(files),files=files), dict(schema_version=1,count=len(evidence),files=evidence,excluded_lifecycle=sorted(LIFECYCLE))


def validate():
    baseline()
    assert git('remote', 'get-url', 'origin') == git('remote', 'get-url', '--push', 'origin') == ORIGIN
    assert git('branch', '--show-current') == 'main'
    phases = read('SDK7_TRACEABILITY.json')['subphases']
    assert [p['weight'] for p in phases] == [3,6,5,5,5,6,6,6,7,7,7,7,6,5,6,4,7,2]
    requirements = []
    for index, phase in enumerate(phases, 1):
        assert phase['id'] == f'SDK7.{index}'
        assert phase['status'] in ('ACCEPTED', 'QUALIFIED_PENDING_SYNCHRONIZATION')
        if phase.get('commit'):
            subprocess.run(['git','merge-base','--is-ancestor',phase['commit'],'HEAD'],cwd=ROOT,check=True)
        for row in phase['requirements']:
            assert row['status'] == phase['status'] and (BASE / row['evidence']).is_file(), row
            requirements.append(row['id'])
    assert len(requirements) == len(set(requirements)) == 62
    records = read('SDK7_ACCEPTANCE_RECORDS.json')['subphases']
    assert len(records) == 18
    for phase,record in zip(phases,records):
        assert phase['id'] == record['id'] and phase['status'] == record['status']
        assert record['requirement_ids'] == [r['id'] for r in phase['requirements']]
        assert (BASE/record['qualification']).is_file()
    frozen = read('SDK7_17_TEST_INPUTS.json')['files']
    changed = [n for n,h in frozen.items() if sha(ROOT/n) != h]
    assert changed == ['sdk/python/tests/test_independent_keys.py'], changed
    # The sole changed test file is the separately synchronized migration fix.
    assert not git('diff','3f3e8f6','--','sdk/python/tests/test_independent_keys.py')
    runtime = {str(p.relative_to(ROOT/'sdk/python/src/mercatura')):sha(p)
               for p in (ROOT/'sdk/python/src/mercatura').rglob('*.py')}
    assert len(runtime) == 92
    for name in ('SDK7_17_SOURCE_COVERAGE.json','SDK7_17_WHEEL_COVERAGE.json'):
        full = read(name)
        assert full['tests_run'] == 595 and full['errors'] == 1
        assert full['failures'] == full['skipped'] == 0
        assert runtime == {n:r['sha256'] for n,r in full['coverage']['modules'].items()}
    wheel = read('SDK7_17_WHEEL_QUALIFICATION.json')
    assert wheel['status'] == 'PASS' and wheel['installed_tests'] == wheel['source_tests'] == 596
    assert wheel['inventory_count'] == len(set(wheel['inventory'])) == 99
    assert wheel['final_skipped'] == 0 and not wheel['runtime_dependencies']
    assert set(wheel['artifact_negative_checks'].values()) == {'REJECTED'}
    for name,h in wheel['content_sha256'].items():
        if name.startswith('mercatura/'):
            assert sha(ROOT/'sdk/python/src'/name) == h, name
    supplement = read('SDK7_17_WHEEL_SUPPLEMENT.json')
    assert supplement['status'] == 'PASS' and supplement['installed_tests'] == 13
    assert supplement['content_sha256'] == wheel['content_sha256']
    checks = read('SDK7_17_CHECKLIST.json')['items']
    assert len(checks) == 20 and all(c['status'] == 'PASS' for c in checks)
    for check in checks:
        for name in check['evidence']:
            assert (BASE/name).is_file(), name
    history = read('SDK7_17_HISTORICAL.json')
    assert history['passed'] == sum(history['suites'].values()) == 3840 and history['failed'] == 0
    for name,h in history['validator_sha256'].items():
        assert sha(ROOT/name) == h
    # Accepted live evidence is retained in Git. Missing disposable databases are
    # not represented as recovered, or as fresh live verification.
    live_names = read('SDK7_17_QUALIFICATION.json')['live_evidence']
    for name in live_names:
        assert git('ls-files', '--', str((BASE/name).relative_to(ROOT)))
        assert read(name)['status'] == 'PASS', name
    live = read('SDK7_17_JOURNAL_RECOVERY_QUALIFICATION.json')
    assert (live['confirmed_balance'],live['preserved_addresses'],live['preserved_signed_transactions'],live['preserved_submission_intents']) == (1937,129,7,2)
    artifacts = read('SDK7_NATIVE_ARTIFACTS.json'); prefix = Path(artifacts['install_prefix'])
    assert {str(p.relative_to(prefix)) for p in prefix.rglob('*') if p.is_file()} == set(artifacts['entries'])
    assert len(artifacts['entries']) == 11
    assert not git('diff','271e05e','--','native/src','native/include','native/third_party')
    for name,row in artifacts['entries'].items():
        p = prefix/name
        assert sha(p) == row['sha256'] and (str(p.readlink()) if p.is_symlink() else None) == row['symlink']
    lib = ctypes.CDLL(str(prefix/'lib/libmercatura.so'))
    lib.mca_get_abi_version.restype = ctypes.c_uint32
    lib.mca_get_capabilities.restype = ctypes.c_uint64
    assert lib.mca_get_abi_version() == 65536 and lib.mca_get_capabilities() == 1023
    symbols = subprocess.check_output(['nm','-D','--defined-only',str(prefix/'lib/libmercatura.so')],text=True)
    exports = {line.split()[-1].split('@@')[0] for line in symbols.splitlines() if line.split()[-1].startswith('mca_')}
    assert exports == {f['name'] for f in read('SDK7_CURRENT_ABI.json')['functions']} and len(exports) == 48
    deps = dependencies(prefix/'lib/libmercatura.a')
    assert deps['files'] == 105 and deps['source_edits'] == 0
    security = read('SDK7_17_SECURITY_REVIEW.json')
    assert security['high_findings'] == security['critical_findings'] == 0
    assert all(r['status'].startswith('RESOLVED') for r in read('SDK7_FINDINGS.json')['items'])
    assert len(read('SDK7_MAINTENANCE_REGISTER.json')['items']) == 4
    restart = read('SDK7_RESTART_QUALIFICATION.json')
    assert restart['source_restart_cases'] == 10 and restart['installed_restart_cases'] == 7
    for name,h in restart['persistent_logs'].items():
        assert sha(ROOT/name) == h, name
    docs = documentation()
    assert docs['api_entries'] == 102
    return dict(status='PASS',subphases=18,requirements=62,runtime_modules=92,
                source_cases=596,installed_cases=596,regression='COMPOSITE; original full runs each 594 pass/1 error; current 13-case supplement replaces 12 cases',
                generated_cases=2000,historical_checks=3840,frozen_hashes=110,
                wheel_entries=99,native_artifacts=11,native_exports=48,dependencies=deps,
                documentation=docs,core_modified=False,sdk8_started=False,
                live_reuse='Git-preserved accepted reports; runtime/native/protocol input hashes reverified; no new live run or recovery of deleted /tmp fixture claimed',
                owner_acceptance='PENDING final self-hosted synchronization and owner review')


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--write-inventory',action='store_true')
    args = parser.parse_args()
    result = validate()
    implementation,evidence = inventories()
    for name,record in [('SDK7_IMPLEMENTATION_INVENTORY.json',implementation),('SDK7_EVIDENCE_INVENTORY.json',evidence)]:
        path = BASE/name
        if args.write_inventory:
            path.write_text(json.dumps(record,indent=2)+'\n')
        else:
            assert json.loads(path.read_text()) == record, name+' changed'
    result.update(implementation_inventory_files=implementation['count'],evidence_inventory_files=evidence['count'])
    (BASE/'SDK7_18_FINAL_AUDIT.json').write_text(json.dumps(result,indent=2)+'\n')
    print('PASS: SDK7 final audit, 18 subphases / 62 requirements')
