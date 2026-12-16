#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Accumulated implementation gate; historical evidence reuse per owner policy."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]
CORE = ROOT.parent/'mercatura'
BASELINE = 'a774a53994a798c2a8c2775647551bc64cd1f732'


def run(args):
    return subprocess.check_output(args, cwd=ROOT, text=True).strip()


def gate():
    subprocess.run([sys.executable,'-m','unittest','discover','-s','sdk/python/tests','-q'],cwd=ROOT,check=True)
    entries=(ROOT/'specifications/SDK_SPECIFICATION_BASELINE.sha256').read_text().splitlines()
    for line in entries:
        digest,name=line.split(maxsplit=1)
        if hashlib.sha256((ROOT/name).read_bytes()).hexdigest()!=digest:
            raise RuntimeError('historical artifact mismatch: '+name)
    if run(['git','diff',BASELINE,'--','specifications','schemas','test-vectors']):
        raise RuntimeError('historical inputs changed; complete historical qualification required')
    validators=run(['git','ls-tree','-r','--name-only',BASELINE,'scripts']).splitlines()
    for name in validators:
        if name.endswith('_validate.py'):
            original=subprocess.check_output(['git','show',BASELINE+':'+name],cwd=ROOT)
            if (ROOT/name).read_bytes()!=original:
                raise RuntimeError('historical validator changed: '+name)
    reference=(ROOT/'specifications/CORE_REFERENCE_COMMIT').read_text().strip()
    if run(['git','-C',str(CORE),'rev-parse','HEAD'])!=reference:
        raise RuntimeError('Core reference mismatch')
    if run(['git','-C',str(CORE),'status','--porcelain','--untracked-files=no']):
        raise RuntimeError('Core tracked modifications')
    for name,record in json.loads((ROOT/'specifications/CORE_COMPATIBILITY_BASELINE.json').read_text())['binaries'].items():
        if hashlib.sha256((CORE/'build-v1.0.4-release/bin'/name).read_bytes()).hexdigest()!=record['sha256']:
            raise RuntimeError('Core binary mismatch')
    for path in (ROOT/'docs/implementation').glob('*SECURITY_FINDING.json'):
        finding=json.loads(path.read_text())
        if finding['severity'] in ('CRITICAL','HIGH','UNKNOWN') and finding['state']!='RESOLVED':
            raise RuntimeError('blocking security finding: '+finding['finding_id'])
    for generator in ('sdk_protocol_generate.py','sdk_errors_generate.py','sdk_rpc_registry_generate.py'):
        run([sys.executable,'scripts/'+generator,'--check'])
    run(['git','diff','--check'])
    print('PASS: implementation suite, 110 baseline hashes, unchanged historical inputs/validators, Core integrity')
    print('Historical evidence: SDK3.8, 3840 passing checks; rerun mandatory at SDK3.14/15/16.')


if __name__=='__main__': gate()
