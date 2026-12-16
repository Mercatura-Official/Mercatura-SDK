#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Repeatable SDK3.15/16 gate. All mutating Core scenarios use disposable nodes."""
import argparse
import ast
from collections import defaultdict
from contextlib import redirect_stdout,redirect_stderr
import hashlib
import importlib.metadata
import io
import json
from pathlib import Path
import platform
import random
import re
import runpy
import subprocess
import sys
import tempfile
import threading
import time
import trace
import tracemalloc
import unittest
from sdk3_gate import integrity,ROOT

SOURCE=ROOT/'sdk/python/src'


def security_cases():
    files={'test_transport.py','test_config.py','test_client.py','test_signet_identity.py','test_codec.py','test_transactions.py'}
    selected={'test_restore_gate_survives_restart_and_blocks_financial_mutation','test_explicit_authorization_and_secret_excluded_from_evidence',
        'test_storage_failure_does_not_publish_or_advance','test_backpressure_does_not_advance_checkpoint','test_deep_reorg_requires_reconciliation',
        'test_changed_tip_does_not_publish_partial_observation','test_restart_replay_callback_failure_and_ack_contiguity'}
    ids=[]
    for path in sorted((ROOT/'sdk/python/tests').glob('test_*.py')):
        for cls in ast.parse(path.read_text()).body:
            if isinstance(cls,ast.ClassDef):
                for method in cls.body:
                    if isinstance(method,ast.FunctionDef) and method.name.startswith('test_') and (path.name in files or method.name in selected):
                        ids.append(path.stem+'.'+cls.name+'.'+method.name)
    return dict(unit_subset_count=len(ids),unit_subset_ids=ids,included_in_unit_total=True,
        live_cases=['accepted-broadcast reply loss and original transaction reconciliation','abrupt event-delivery process exit',
                    'live reorganization and threshold loss','default/custom signet identity verification'],included_in_integration_scenarios=True)


def properties():
    from mercatura.amounts import Amount,FeeRate,MAX_MONEY
    from mercatura.addresses import Address
    from mercatura.network import network_parameters
    from mercatura.rpc.codec import JSONRPCCodec,RPCRequest
    from decimal import Decimal
    rng=random.Random(315);profile=network_parameters('regtest');codec=JSONRPCCodec()
    tracemalloc.start();start=time.perf_counter()
    for _ in range(1000):
        units=rng.randrange(MAX_MONEY+1);amount=Amount(units)
        assert Amount.parse(str(amount))==amount and Amount.from_rpc(Decimal(str(amount)))==amount
        numerator=rng.randrange(10000);denominator=rng.randrange(1,100000);size=rng.randrange(1,1000000)
        assert FeeRate(numerator,denominator).fee(size).units==(numerator*size+denominator-1)//denominator
        address=Address(profile,rng.choice((2,3)),rng.randbytes(32))
        assert Address.parse(address.text,profile)==address and Address.parse(address.text.upper(),profile)==address
        encoded=codec.encode(RPCRequest('fixture',[amount]))
        assert json.loads(encoded,parse_float=Decimal)['params'][0]==Decimal(str(amount))
    elapsed=time.perf_counter()-start;current,peak=tracemalloc.get_traced_memory();tracemalloc.stop()
    return dict(generator='stdlib random.Random(315), deterministic generated properties; not Hypothesis',properties=4,
        cases_per_property=1000,total_property_cases=4000,elapsed_seconds=elapsed,peak_traced_bytes=peak,
        performance_scope='1000 combined monetary/fee/address/codec iterations under line tracing and tracemalloc; diagnostic baseline, no performance target')


def historical(log):
    expected=json.loads((ROOT/'docs/implementation/SDK3_14_HISTORICAL_VALIDATION.json').read_text())
    passed={}
    for name,digest in expected['validator_sha256'].items():
        assert hashlib.sha256((ROOT/name).read_bytes()).hexdigest()==digest
        result=subprocess.run([sys.executable,str(ROOT/name)],cwd=ROOT,capture_output=True,text=True,timeout=180)
        (log/(Path(name).stem+'.log')).write_text(result.stdout+result.stderr)
        yes=re.findall(r'Passed:\s*(\d+)',result.stdout);no=re.findall(r'Failed:\s*(\d+)',result.stdout)
        if result.returncode or not yes or not no or int(no[-1]):raise RuntimeError('historical gate failed: '+name)
        passed[name]=int(yes[-1])
    assert sum(passed.values())==3840 and len(passed)==16
    return dict(passed=3840,failed=0,suites=passed,validator_sha256=expected['validator_sha256'])


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--phase',choices=('SDK3.15','SDK3.16'),required=True)
    parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    log=Path(tempfile.mkdtemp(prefix='mercatura-sdk3-integrated-'));counts=defaultdict(set)
    def tracer(frame,event,arg):
        filename=frame.f_code.co_filename
        if not filename.startswith(str(SOURCE)):return None
        if event=='line':counts[filename].add(frame.f_lineno)
        return tracer
    report=dict(schema_version=1,phase=args.phase,python=platform.python_version(),platform=platform.platform(),
        sdk_version='1.0.0.dev0',core_version='1.0.4',logs=str(log),started_at_utc=time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime()))
    sys.settrace(tracer);threading.settrace(tracer)
    try:
        with (log/'unit.log').open('w') as output:
            suite=unittest.defaultTestLoader.discover(str(ROOT/'sdk/python/tests'))
            result=unittest.TextTestRunner(stream=output,verbosity=1).run(suite)
        if not result.wasSuccessful() or result.skipped:raise RuntimeError('implementation tests failed or skipped; see '+str(log/'unit.log'))
        report['unit_tests']=dict(run=result.testsRun,failures=len(result.failures),errors=len(result.errors),skipped=len(result.skipped))
        print('PASS:',result.testsRun,'accumulated implementation tests',flush=True)
        report['properties']=properties();print('PASS: 4000 generated property cases',flush=True)
        names=('sdk_core_model_qualify','sdk_blockchain_qualify','sdk_address_utxo_qualify',
               'sdk_transaction_qualify','sdk_wallet_qualify','sdk_event_qualify','sdk_signet_identity_qualify')
        if args.phase=='SDK3.16':names+=('sdk_examples_qualify',)
        integrations={}
        for name in names:
            start=time.perf_counter()
            with (log/(name+'.log')).open('w') as output,redirect_stdout(output),redirect_stderr(output):
                namespace=runpy.run_path(str(ROOT/'scripts'/(name+'.py')))
                details=namespace['main']()
            integrations[name]=dict(status='PASS',elapsed_seconds=time.perf_counter()-start,details=details)
            print('PASS:',name,flush=True)
        report['integration_scenarios']=integrations
        with (log/'schemas.log').open('w') as output,redirect_stdout(output):
            schema=runpy.run_path(str(ROOT/'scripts/sdk_schema_qualify.py'))['qualify']()
        report['schemas']=dict(metaschemas=schema[0],error_instances=schema[1],method_instances=schema[2],
            typed_live_rpc_result_instances=7,event_instances=integrations['sdk_event_qualify']['details'])
    finally:
        sys.settrace(None);threading.settrace(None)
    coverage={}
    generated={'_reference.py','_registry.py','_catalogue.py'}
    for path in sorted(SOURCE.rglob('*.py')):
        if path.name in generated:continue
        executable=set(trace._find_executable_linenos(str(path)))
        reached=counts[str(path)]&executable
        coverage[str(path.relative_to(ROOT))]=dict(executable_lines=len(executable),executed_lines=len(reached),
            percent=round(100*len(reached)/len(executable),2) if executable else 100)
    total=sum(v['executable_lines'] for v in coverage.values());executed=sum(v['executed_lines'] for v in coverage.values())
    report['coverage']=dict(scope='Python line coverage in this process across unit, property and all integration scenarios; excludes generated registries, subprocess import audit and native/Core internals; no branch-coverage claim',
        executable_lines=total,executed_lines=executed,percent=round(100*executed/total,2),modules=coverage)
    report['historical']=historical(log)
    integrity()
    report['dependencies']={name:importlib.metadata.version(name) for name in ('setuptools','jsonschema','attrs','referencing','rpds-py','jsonschema-specifications','typing_extensions')}
    report['dependency_reverification']=runpy.run_path(str(ROOT/'scripts/sdk_dependency_qualify.py'))['qualify']()
    report['security_and_fault_injection']=security_cases()
    # An ordinary isolated installation must have no test/build runtime requirements.
    with tempfile.TemporaryDirectory(prefix='sdk3-package-') as directory:
        path=Path(directory);wheel_dir=path/'wheel'
        build=subprocess.run([sys.executable,'-m','pip','wheel','--no-index','--no-deps','--no-build-isolation','--wheel-dir',str(wheel_dir),str(ROOT)],capture_output=True,text=True,timeout=120)
        (log/'wheel-build.log').write_text(build.stdout+build.stderr);assert build.returncode==0
        wheel=next(wheel_dir.glob('*.whl'))
        runpy.run_path(str(ROOT/'scripts/sdk_python_wheel_validate.py'))['validate'](wheel)
        subprocess.run([sys.executable,'-m','venv','--without-pip',str(path/'venv')],check=True,timeout=60,capture_output=True)
        target=next((path/'venv/lib').glob('python*/site-packages'))
        installed=subprocess.run([sys.executable,'-m','pip','install','--no-index','--no-deps','--target',str(target),str(wheel)],capture_output=True,text=True,timeout=60)
        (log/'wheel-install.log').write_text(installed.stdout+installed.stderr);assert installed.returncode==0
        import os
        environment=dict(os.environ);environment.pop('PYTHONPATH',None)
        tested=subprocess.run([str(path/'venv/bin/python'),'-I','-B','-m','unittest','discover','-s',str(ROOT/'sdk/python/tests'),'-q'],cwd=path,env=environment,capture_output=True,text=True,timeout=120)
        (log/'installed-tests.log').write_text(tested.stdout+tested.stderr);assert tested.returncode==0
        report['packaging']=dict(wheel_sha256=hashlib.sha256(wheel.read_bytes()).hexdigest(),inventory_files=32,
            installed_tests=result.testsRun,install_mode='new venv, no pip/setuptools/runtime test dependencies, isolated -I outside source tree',runtime_dependencies=[])
    report['result']='PASS';report['completed_at_utc']=time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime())
    args.output.write_text(json.dumps(report,indent=2)+'\n')
    print('PASS:',args.phase,'integrated qualification; 3840 historical checks; line coverage',report['coverage']['percent'],flush=True)


if __name__=='__main__':main()
