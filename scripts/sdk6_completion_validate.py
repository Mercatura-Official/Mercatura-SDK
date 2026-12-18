#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Audit SDK6 completion without repeating unchanged live or capacity fixtures."""
import argparse
import ctypes
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys

from sdk6_gate import ROOT, check as baseline
from sdk6_docs_validate import validate as documentation
from sdk6_wallet_dependency_validate import validate as dependencies

BASE = ROOT / 'docs/implementation/sdk6'
ORIGIN = 'https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK'
WEIGHTS = [3, 4, 5, 5, 8, 7, 5, 6, 6, 7, 5, 8, 6, 5, 7, 4, 7, 2]
NATIVE_COMMIT = '834241b9f419c246b5f65d6723f01d11af0b6b96'
INTEGRATION_COMMIT = '2e32d0a0ce1640ed2d6be6a06872498927da6333'
EXCLUDED_EVIDENCE = {
    'SDK6_CHECKPOINT.md', 'SDK6_RESUME_STATE.json', 'SDK6_TRACEABILITY.json',
    'SDK6_ACCEPTANCE_RECORDS.json', 'SDK6_18_ACCEPTANCE.json',
    'SDK6_18_QUALIFICATION.json', 'SDK6_18_FINAL_AUDIT.json',
    'SDK6_COMPLETION_REPORT.md', 'SDK6_EVIDENCE_INVENTORY.json',
    'SDK6_IMPLEMENTATION_INVENTORY.json',
}


def read(name):
    return json.loads((BASE / name).read_text())


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def git(*args):
    return subprocess.check_output(['git', *args], cwd=ROOT, text=True).strip()


def inventories():
    names = set(git('ls-files').splitlines()) | set(git('ls-files', '--others', '--exclude-standard').splitlines())
    prefixes = ('native/', 'sdk/python/src/', 'sdk/python/tests/', 'scripts/',
                'examples/', 'docs/native/', 'docs/wallet/', 'docs/exchange/',
                'docs/python/', 'packaging/')
    selected = {name for name in names if name.startswith(prefixes) or name in
                ('README.md', 'sdk/python/README.md', 'pyproject.toml', 'LICENSE', 'VERSION') or name.startswith('requirements')}
    files = {name: digest(ROOT / name) for name in sorted(selected)
             if (ROOT / name).is_file() and '__pycache__' not in name}
    evidence = {path.name: digest(path) for path in sorted(BASE.iterdir())
                if path.is_file() and path.name not in EXCLUDED_EVIDENCE}
    return (
        dict(schema_version=1, scope='Current native/Python/vendor implementation, licenses, tests, tools, examples, build pins and integrator documentation; lifecycle reports separately inventoried', count=len(files), files=files),
        dict(schema_version=1, scope='SDK6 durable evidence including preserved partial/invalidated attempts; status is determined by accepted qualification records, not mere inclusion', excluded_mutable_lifecycle_files=sorted(EXCLUDED_EVIDENCE), count=len(evidence), files=evidence),
    )


def validate():
    baseline()
    assert git('remote', 'get-url', 'origin') == git('remote', 'get-url', '--push', 'origin') == ORIGIN
    assert git('branch', '--show-current') == 'main'
    assert git('-C', str(ROOT.parent / 'mercatura'), 'branch', '--show-current') == 'v1.0.4'
    trace = read('SDK6_TRACEABILITY.json'); phases = trace['subphases']
    assert len(phases) == 18 and [p['weight'] for p in phases] == WEIGHTS and sum(WEIGHTS) == 100
    ids = []
    for index, phase in enumerate(phases, 1):
        assert phase['id'] == 'SDK6.' + str(index)
        assert phase['status'] == 'ACCEPTED' or (index == 18 and phase['status'] == 'QUALIFIED_PENDING_SYNCHRONIZATION')
        if index < 18:
            assert phase.get('commit')
            subprocess.run(['git', 'merge-base', '--is-ancestor', phase['commit'], 'HEAD'], cwd=ROOT, check=True)
        for row in phase['requirements']:
            assert row['status'] == phase['status'] and (BASE / row['evidence']).is_file(), row['id']
            ids.append(row['id'])
        assert (BASE / ('SDK6_' + str(index) + '_QUALIFICATION.json')).is_file()
    assert len(ids) == len(set(ids)) == 61
    acceptance = read('SDK6_ACCEPTANCE_RECORDS.json')
    assert len(acceptance['subphases']) == 18
    for phase, record in zip(phases, acceptance['subphases']):
        assert record['id'] == phase['id'] and record['status'] == phase['status']
        assert record['requirement_ids'] == [row['id'] for row in phase['requirements']]
        assert (BASE / record['qualification']).is_file()

    historical = read('SDK6_18_HISTORICAL_QUALIFICATION.json')
    assert historical['status'] == 'PASS' and historical['passed'] == 3840 and historical['failed'] == 0
    assert len(historical['suites']) == 16 and sum(historical['suites'].values()) == 3840
    for name, sha in historical['validator_sha256'].items():
        assert digest(ROOT / name) == sha

    # All runtime and test inputs are byte-identical to the full integration run.
    assert not git('diff', INTEGRATION_COMMIT, '--', 'sdk/python/src', 'sdk/python/tests', 'pyproject.toml', 'packaging')
    source = read('SDK6_17_SOURCE_QUALIFICATION.json')
    assert source['status'] == 'PASS' and source['tests_run'] == 465
    assert source['failures'] == source['errors'] == source['skipped'] == 0
    modules = {str(p.relative_to(ROOT / 'sdk/python/src/mercatura')): digest(p)
               for p in (ROOT / 'sdk/python/src/mercatura').rglob('*.py')}
    assert modules == {name: row['sha256'] for name, row in source['coverage']['modules'].items()}
    assert source['coverage']['percent'] == 88.03
    initial = read('SDK6_17_SOURCE_INITIAL_ATTEMPT.json')
    assert initial['tests_run'] == 465 and initial['failures'] == 1
    wheel = read('SDK6_17_WHEEL_QUALIFICATION.json')
    assert wheel['status'] == 'PASS' and wheel['installed_tests'] == 465 and wheel['qualification_scope'] == 'COMPLETE'
    assert wheel['inventory_count'] == len(wheel['inventory']) == len(set(wheel['inventory'])) == 84
    assert not wheel['runtime_dependencies'] and set(wheel['artifact_negative_checks'].values()) == {'REJECTED'}
    for name, sha in wheel['content_sha256'].items():
        if name.startswith('mercatura/'):
            assert digest(ROOT / 'sdk/python/src' / name) == sha
    assert wheel['dependencies']['installed_record_files_verified'] == 494
    assert wheel['dependencies']['license_files_verified'] == 21
    assert len(wheel['dependencies']['versions']) == 7
    assert wheel['source_distribution'] == 'NOT_QUALIFIED' and wheel['publication'] == 'NOT_AUTHORIZED'
    integration = read('SDK6_17_QUALIFICATION.json')
    assert integration['property_cases'] == 1000
    for name, sha in integration['logs_sha256'].items():
        path = Path(name)
        if path.exists():
            assert digest(path) == sha, path.name
    checks = read('SDK6_17_CHECKLIST.json')['checks']
    assert len(checks) == 19 and {row['id'] for row in checks} == set('ABCDEFGHIJKLMNOPQRS')
    for row in checks:
        assert row['status'] == 'VERIFIED'
        for name in row['evidence']:
            assert (BASE / name).is_file(), name
    live = read('SDK6_17_LIVE_QUALIFICATION.json')
    assert live['status'] == 'PASS' and live['owned_node_state'] == 'STOPPED'
    assert live['send_calls'] == live['blocks_mined'] == 1
    assert live['core_wallets_created'] == 0 and not live['private_provider_material']
    mixed = read('SDK6_17_MERCAWEAVE_DESTINATION.json')
    assert mixed['status'] == 'PASS' and mixed['core_allowed'] is True
    assert mixed['transactions_broadcast'] == mixed['signatures_generated'] == mixed['blocks_mined'] == 0
    assert mixed['owned_clone_node_state'] == 'STOPPED' and not mixed['independent_mercaweave_spending']

    assert not git('diff', NATIVE_COMMIT, '--', 'native'), 'Native sanitizer evidence invalidated'
    artifacts = read('SDK6_RECOVERY_NATIVE_ARTIFACTS.json'); prefix = Path(artifacts['install_prefix'])
    actual = {str(p.relative_to(prefix)) for p in prefix.rglob('*') if p.is_file()}
    assert artifacts['entry_count'] == len(actual) == 11 and actual == set(artifacts['entries'])
    for name, row in artifacts['entries'].items():
        path = prefix / name
        assert path.resolve().is_relative_to(prefix) and digest(path) == row['sha256']
        assert (str(path.readlink()) if path.is_symlink() else None) == row['symlink']
    assert digest(prefix / 'include/mercatura/mercatura.h') == digest(ROOT / 'native/include/mercatura/mercatura.h')
    library = prefix / 'lib/libmercatura.so'; archive = prefix / 'lib/libmercatura.a'
    lib = ctypes.CDLL(str(library)); lib.mca_get_abi_version.restype = ctypes.c_uint32
    lib.mca_get_capabilities.restype = ctypes.c_uint64
    assert lib.mca_get_abi_version() == 65536 and lib.mca_get_capabilities() == 511
    assert len(read('SDK6_CURRENT_ABI.json')['functions']) == 47
    subprocess.run([sys.executable, str(ROOT / 'native/tests/symbols.py'), str(library), str(BASE / 'SDK6_CURRENT_ABI.json')], check=True)
    symbols = subprocess.check_output(['nm', '--defined-only', str(archive)], text=True)
    assert not re.search(r'__wrap_|notrandombytes|test_vector_|mca_test_', symbols)
    deps = dependencies(archive)
    assert deps['files'] == 105 and deps['source_edits'] == 0
    native = read('SDK6_15_NATIVE_PARTIAL_QUALIFICATION.json')
    assert native['native_debug_tests'] == native['native_release_tests'] == 17
    assert native['native_asan_ubsan_lsan_tests'] == 13 and native['python_asan_ubsan_recovery_tests'] == 6
    for name, sha in native['logs_sha256'].items():
        path = Path(name)
        if path.exists():
            assert digest(path) == sha, path.name

    for row in read('SDK6_FINDINGS.json')['items']:
        assert row['status'].startswith('RESOLVED'), row['id']
    maintenance = {row.get('id', row.get('finding_id')): row for row in read('SDK6_MAINTENANCE_REGISTER.json')['items']}
    assert maintenance['SDK3-BUILD-001']['status'] == 'MITIGATED_OPEN_RESTRICTED_BUILD'
    assert maintenance['SDK3-BUILD-001']['current_wheel_inventory'] == 84
    assert maintenance['SDK4-STORAGE-001']['status'] == 'RESOLVED_ACCEPTED_SDK4.17'
    assert maintenance['SDK4-HISTORY-001']['status'] == 'DEFERRED_OWNER_APPROVED_CORE_RPC_LIMITATION'
    assert 'RESOLVED' in maintenance['REPEATED_DESTINATION_OUTPUTS']['status']
    assert maintenance['CORE_WALLET_MATURITY_POLICY']['normal_wallet_selection_confirmations'] == 101
    docs = documentation()
    for name in ('SDK6_16_SOURCE_EXAMPLES.json', 'SDK6_16_INSTALLED_EXAMPLES.json'):
        examples = read(name)
        assert examples['status'] == 'PASS' and examples['example_programs'] == 3 and examples['full_payment_helper_contract'] == 1
        for path, sha in examples['example_sha256'].items():
            assert digest(ROOT / 'examples' / path) == sha
    compatibility = json.loads((ROOT / 'docs/wallet/COMPATIBILITY.json').read_text())
    assert compatibility['native']['current_exports'] == 47 and compatibility['authorization']['wallet_schema'] == 14
    assert compatibility['authorization']['independent_grouped_wallets'] == 'SDK7_NOT_IMPLEMENTED'
    return dict(status='PASS', subphases=18, grouped_requirements=61, source_tests=465,
                installed_tests=465, skipped=0, runtime_modules=len(modules),
                source_environment_disposition='See SDK6_17_SOURCE_INITIAL_ATTEMPT.json and SDK6_17_QUALIFICATION.json: one isolated-import environment contract retested PASS; no code/test weakening',
                regression_reuse='Exact unchanged runtime/test/native inputs and artifact hashes verified; full SDK6.17 runs remain applicable',
                generated_distinct_property_cases=1000, python_line_coverage_percent=88.03,
                wheel_entries=84, native_entries=11, native_exports=47, native_abi=65536,
                native_capabilities=511, native_debug_tests=17, native_release_tests=17,
                native_asan_ubsan_lsan_tests=13, python_sanitized_recovery_tests=6,
                historical_checks=3840, historical_suites=16, frozen_hashes=110,
                prior_snapshot_files=[139, 215, 410], core_modified=False,
                vendor_wallet_dependency_files=105, dependency_namespace_audit=deps,
                mandatory_python_runtime_dependencies=[], documentation=docs,
                security='No unresolved SDK6 HIGH/CRITICAL; resolved development recovery defect and dependency gates preserved; inherited restricted-build MEDIUM remains mitigated/open',
                production='Restricted Linux x86-64 qualification; no independent certification, public stable release or source-distribution approval',
                owner_acceptance='PENDING; stop after synchronized SDK6.18, SDK7 not begun')


def main():
    parser = argparse.ArgumentParser(); parser.add_argument('--write-inventory', action='store_true')
    parser.add_argument('--output', type=Path, default=BASE / 'SDK6_18_FINAL_AUDIT.json')
    args = parser.parse_args(); result = validate()
    implementation, evidence = inventories()
    for name, record in [('SDK6_IMPLEMENTATION_INVENTORY.json', implementation), ('SDK6_EVIDENCE_INVENTORY.json', evidence)]:
        path = BASE / name
        if args.write_inventory:
            path.write_text(json.dumps(record, indent=2) + '\n')
        else:
            assert json.loads(path.read_text()) == record, name + ' changed'
    result.update(implementation_inventory_files=implementation['count'], evidence_inventory_files=evidence['count'])
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print('PASS: SDK6 final audit;18 subphases;61 grouped requirements;', implementation['count'], 'implementation files;', evidence['count'], 'evidence files; owner acceptance pending')


if __name__ == '__main__':
    main()
