#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Offline wheel/content and fresh isolated installation qualification for SDK5."""
import argparse
import hashlib
import json
import os
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import runpy
import shutil
import subprocess
import sys
import tempfile
import zipfile
import warnings
from sdk3_gate import ROOT


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True);parser.add_argument('--tests-pattern',action='append');parser.add_argument('--coverage-output',type=Path)
    parser.add_argument('--source-coverage-output',type=Path);parser.add_argument('--parallel-source-wheel',action='store_true');parser.add_argument('--test-timeout',type=int,default=600);args=parser.parse_args()
    if args.coverage_output and args.tests_pattern:raise ValueError('coverage mode requires the complete unit suite')
    if args.source_coverage_output and not args.coverage_output or args.parallel_source_wheel and not args.source_coverage_output:raise ValueError('paired source mode requires complete coverage qualification')
    if not 60<=args.test_timeout<=14400:raise ValueError('test timeout outside qualification budget')
    patterns=args.tests_pattern or ['test*.py'];selected=set()
    for pattern in patterns:
        matches=set((ROOT/'sdk/python/tests').glob(pattern))
        if not matches or selected&matches:raise ValueError('test patterns must select nonempty disjoint files')
        selected.update(matches)
    with tempfile.TemporaryDirectory(prefix='sdk5-package-') as directory:
        path=Path(directory);log=Path(tempfile.mkdtemp(prefix='sdk5-package-logs-'))
        def run(command,name,*,timeout=600,**kwargs):
            output=log/(name+'.stdout');errors=log/(name+'.stderr')
            try:
                with output.open('w') as stdout,errors.open('w') as stderr:
                    result=subprocess.run(command,stdout=stdout,stderr=stderr,text=True,timeout=timeout,**kwargs)
            finally:(log/name).write_text(output.read_text()+errors.read_text())
            result=subprocess.CompletedProcess(command,result.returncode,output.read_text(),errors.read_text())
            if result.returncode:raise RuntimeError('package qualification failed; see '+str(log/name))
            return result
        run([sys.executable,'-m','pip','wheel','--no-index','--no-deps','--no-build-isolation','--wheel-dir',str(path/'wheel'),str(ROOT)],'build.log')
        wheel=next((path/'wheel').glob('*.whl'));validate=runpy.run_path(str(ROOT/'scripts/sdk_python_wheel_validate.py'))['validate'];validate(wheel)
        negative={}
        for mode in ('modified_sdk_bytes','unexpected_entry','duplicate_entry'):
            candidate=path/(mode+'.whl')
            with zipfile.ZipFile(wheel) as original,zipfile.ZipFile(candidate,'w') as altered:
                for name in original.namelist():
                    value=original.read(name)
                    if mode=='modified_sdk_bytes' and name=='mercatura/_version.py':value+=b'\n# inert artifact qualification fixture\n'
                    altered.writestr(name,value)
                if mode=='unexpected_entry':altered.writestr('unexpected.txt',b'inert fixture')
                if mode=='duplicate_entry':
                    with warnings.catch_warnings():
                        warnings.simplefilter('ignore',UserWarning)
                        altered.writestr('mercatura/_version.py',original.read('mercatura/_version.py'))
            try:validate(candidate)
            except ValueError:negative[mode]='REJECTED'
            else:raise RuntimeError('artifact guard accepted negative qualification fixture')
        run([sys.executable,'-m','venv','--without-pip',str(path/'venv')],'venv.log')
        site=next((path/'venv/lib').glob('python*/site-packages'))
        run([sys.executable,'-m','pip','install','--no-index','--no-deps','--target',str(site),str(wheel)],'install.log')
        import re
        def installed():
            count=0
            for index,pattern in enumerate(patterns):
                command=([str(path/'venv/bin/python'),'-I','-B',str(ROOT/'scripts/sdk4_unit_coverage.py'),'--tests',str(ROOT/'sdk/python/tests'),'--output',str(args.coverage_output.resolve())]
                    if args.coverage_output else [str(path/'venv/bin/python'),'-I','-B','-m','unittest','discover','-s',str(ROOT/'sdk/python/tests'),'-p',pattern,'-q'])
                tests=run(command,'installed.log' if index==0 else 'installed-'+str(index)+'.log',cwd=path,timeout=args.test_timeout)
                if re.search(r'skipped=\d+',tests.stderr):raise RuntimeError('mandatory installed qualification contains skipped tests')
                executed=int(re.search(r'Ran (\d+) tests?',tests.stderr)[1])
                if executed==0:raise RuntimeError('selected mandatory tests did not execute')
                count+=executed
            return count
        def source():
            # Source parent imports the checkout; isolated -I children see the
            # exact qualified wheel in the same interpreter, not an uninstalled
            # global Python. Neither mode can silently count the other as source.
            environment=os.environ.copy();environment['PYTHONPATH']=str(ROOT/'sdk/python/src')
            run([str(path/'venv/bin/python'),'-B',str(ROOT/'scripts/sdk4_unit_coverage.py'),'--tests',str(ROOT/'sdk/python/tests'),'--output',str(args.source_coverage_output.resolve())],'source.log',cwd=path,env=environment,timeout=args.test_timeout)
            result=json.loads(args.source_coverage_output.read_text())
            if result['status']!='PASS' or Path(result['package_root'])!=ROOT/'sdk/python/src/mercatura':raise RuntimeError('source qualification did not load checkout')
            return result['tests_run']
        source_count=None
        if args.parallel_source_wheel:
            with ThreadPoolExecutor(max_workers=2) as pool:
                source_job=pool.submit(source);wheel_job=pool.submit(installed)
                source_count=source_job.result();count=wheel_job.result()
        else:
            if args.source_coverage_output:source_count=source()
            count=installed()
        with zipfile.ZipFile(wheel) as archive:
            names=archive.namelist()
            content_hashes={name:hashlib.sha256(archive.read(name)).hexdigest() for name in names}
        dependencies=runpy.run_path(str(ROOT/'scripts/sdk_dependency_qualify.py'))['qualify']()
        retained=log/wheel.name
        shutil.copyfile(wheel,retained);retained.chmod(0o600)
        report=dict(schema_version=1,status='PASS',wheel_sha256=hashlib.sha256(wheel.read_bytes()).hexdigest(),
            inventory=names,inventory_count=len(names),content_sha256=content_hashes,artifact_negative_checks=negative,installed_tests=count,installed_mode='fresh venv, no build/test dependencies, -I outside source tree',
            qualification_scope='FOCUSED' if args.tests_pattern else 'COMPLETE',installed_test_patterns=patterns,
            runtime_dependencies=[],dependencies=dependencies,logs=str(log),retained_wheel=str(retained),source_distribution='NOT_QUALIFIED',publication='NOT_AUTHORIZED')
        if source_count is not None:report.update(source_tests=source_count,source_mode='checkout parent plus same qualified installed wheel for isolated children',source_coverage=str(args.source_coverage_output),parallel_source_wheel=args.parallel_source_wheel)
        args.output.write_text(json.dumps(report,indent=2)+'\n')
        print('PASS:',len(names),'exact wheel files;',count,'isolated installed tests; zero runtime dependencies')


if __name__=='__main__':main()
