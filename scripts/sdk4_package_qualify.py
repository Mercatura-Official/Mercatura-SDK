#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Offline wheel/content and fresh isolated installation qualification for SDK4."""
import argparse
import hashlib
import json
from pathlib import Path
import runpy
import subprocess
import sys
import tempfile
import zipfile
from sdk3_gate import ROOT


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    with tempfile.TemporaryDirectory(prefix='sdk4-package-') as directory:
        path=Path(directory);log=Path(tempfile.mkdtemp(prefix='sdk4-package-logs-'))
        def run(command,name,**kwargs):
            result=subprocess.run(command,capture_output=True,text=True,timeout=180,**kwargs)
            (log/name).write_text(result.stdout+result.stderr)
            if result.returncode:raise RuntimeError('package qualification failed; see '+str(log/name))
            return result
        run([sys.executable,'-m','pip','wheel','--no-index','--no-deps','--no-build-isolation','--wheel-dir',str(path/'wheel'),str(ROOT)],'build.log')
        wheel=next((path/'wheel').glob('*.whl'));runpy.run_path(str(ROOT/'scripts/sdk_python_wheel_validate.py'))['validate'](wheel)
        run([sys.executable,'-m','venv','--without-pip',str(path/'venv')],'venv.log')
        site=next((path/'venv/lib').glob('python*/site-packages'))
        run([sys.executable,'-m','pip','install','--no-index','--no-deps','--target',str(site),str(wheel)],'install.log')
        tests=run([str(path/'venv/bin/python'),'-I','-B','-m','unittest','discover','-s',str(ROOT/'sdk/python/tests'),'-q'],'installed.log',cwd=path)
        import re
        count=int(re.search(r'Ran (\d+) tests',tests.stderr)[1])
        with zipfile.ZipFile(wheel) as archive:names=archive.namelist()
        dependencies=runpy.run_path(str(ROOT/'scripts/sdk_dependency_qualify.py'))['qualify']()
        report=dict(schema_version=1,status='PASS',wheel_sha256=hashlib.sha256(wheel.read_bytes()).hexdigest(),
            inventory=names,inventory_count=len(names),installed_tests=count,installed_mode='fresh venv, no build/test dependencies, -I outside source tree',
            runtime_dependencies=[],dependencies=dependencies,logs=str(log),source_distribution='NOT_QUALIFIED',publication='NOT_AUTHORIZED')
        args.output.write_text(json.dumps(report,indent=2)+'\n')
        print('PASS:',len(names),'exact wheel files;',count,'isolated installed tests; zero runtime dependencies')


if __name__=='__main__':main()
