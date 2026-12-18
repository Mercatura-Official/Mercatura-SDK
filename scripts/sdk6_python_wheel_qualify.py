#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Restricted local build, exact content checks, fresh isolated wheel tests. No download."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile
import venv
import zipfile
from sdk_python_wheel_validate import validate

ROOT=Path(__file__).resolve().parents[1]


def qualify(tests,output,log):
    for name in ('SDK6_NATIVE_LIBRARY','SDK6_CORE_ORACLE'):
        if name not in os.environ or not Path(os.environ[name]).is_file():raise RuntimeError('qualification prerequisite missing: '+name)
    temporary=Path(tempfile.mkdtemp(prefix='mercatura-sdk6-wheel-'));artifacts=temporary/'artifacts';artifacts.mkdir()
    with log.open('w') as stream:
        subprocess.run([str(ROOT/'.venv/bin/python'),'-c','from setuptools.build_meta import build_wheel; import sys; build_wheel(sys.argv[1])',str(artifacts)],cwd=ROOT,stdout=stream,stderr=subprocess.STDOUT,check=True)
        wheels=list(artifacts.glob('*.whl'))
        if len(wheels)!=1:raise RuntimeError('ambiguous wheel inventory')
        wheel=wheels[0];validate(wheel)
        with zipfile.ZipFile(wheel) as archive:
            names=archive.namelist();content={name:hashlib.sha256(archive.read(name)).hexdigest() for name in names}
            payload={name:archive.read(name) for name in names}
        # Validator must reject unexpected, duplicate and changed SDK entries.
        for mutation in ('unexpected','duplicate','changed'):
            negative=temporary/(mutation+'.whl')
            with zipfile.ZipFile(negative,'w') as archive:
                for name,value in payload.items():archive.writestr(name,value+b'\n' if mutation=='changed' and name=='mercatura/__init__.py' else value)
                if mutation=='unexpected':archive.writestr('unapproved.txt',b'fixture')
                if mutation=='duplicate':archive.writestr('mercatura/__init__.py',payload['mercatura/__init__.py'])
            try:validate(negative)
            except ValueError:pass
            else:raise RuntimeError('wheel negative control accepted')
        environment=temporary/'environment';venv.EnvBuilder(with_pip=True).create(environment)
        python=environment/'bin/python'
        subprocess.run([str(python),'-m','pip','install','--no-deps','--no-index',str(wheel)],cwd=temporary,stdout=stream,stderr=subprocess.STDOUT,check=True)
        program="""
import pathlib,sys,unittest
import mercatura
assert pathlib.Path(mercatura.__file__).is_relative_to(pathlib.Path(sys.prefix))
sys.path.insert(0,sys.argv[1])
suite=unittest.TestLoader().loadTestsFromNames(sys.argv[3:])
result=unittest.TextTestRunner(verbosity=1).run(suite)
pathlib.Path(sys.argv[2]).write_text(str(result.testsRun))
assert not result.skipped, 'skipped qualification cases'
sys.exit(not result.wasSuccessful())
"""
        environment_vars=os.environ.copy();environment_vars.pop('PYTHONPATH',None)
        count_path=temporary/'test_count'
        subprocess.run([str(python),'-I','-c',program,str(ROOT/'sdk/python/tests'),str(count_path),*tests],cwd=temporary,env=environment_vars,stdout=stream,stderr=subprocess.STDOUT,check=True)
    result=dict(status='PASS',wheel_path=str(wheel),wheel_sha256=hashlib.sha256(wheel.read_bytes()).hexdigest(),inventory_count=len(names),inventory=names,content_sha256=content,installed_tests=int(count_path.read_text()),installed_test_modules=tests,installed_mode='fresh isolated venv; -I outside source tree; no runtime dependency installation',runtime_dependencies=[],builder='setuptools84.2.1 existing restricted local environment',restriction='SDK3-BUILD-001 mitigations retained; source distribution and unrestricted/public distribution not approved',negative_controls=['unexpected entry rejected','duplicate entry rejected','changed SDK bytes rejected'],log_sha256=hashlib.sha256(log.read_bytes()).hexdigest())
    output.write_text(json.dumps(result,indent=2)+'\n');print('PASS fresh wheel',len(names),'entries;',result['installed_tests'],'tests')


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--tests',nargs='+',required=True);parser.add_argument('--output',type=Path,required=True);parser.add_argument('--log',type=Path,required=True);a=parser.parse_args();qualify(a.tests,a.output,a.log)
