#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Validate the versioned SDK3 snapshot without freezing future working files.

Default: read the manifest and blobs from its first containing commit.
--workspace explicitly compares current files; --live-integrity additionally checks
the current pinned Core environment. Neither mode publishes or changes a repository.
"""
import argparse
import hashlib
import json
import re
from pathlib import Path
import subprocess
from sdk3_gate import ROOT,integrity

MANIFEST='docs/implementation/SDK3_IMPLEMENTATION_BASELINE.json'


def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT)


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--workspace',action='store_true');parser.add_argument('--reference')
    parser.add_argument('--live-integrity',action='store_true');args=parser.parse_args()
    if args.workspace:
        record=json.loads((ROOT/MANIFEST).read_text());read=lambda name:(ROOT/name).read_bytes()
        reference='working tree (explicit audit)'
    else:
        reference=args.reference or git('log','--diff-filter=A','--format=%H','--',MANIFEST).decode().splitlines()[-1]
        record=json.loads(git('show',reference+':'+MANIFEST));read=lambda name:git('show',reference+':'+name)
    assert record['schema_version']==1 and record['scope']=='SDK3_VERSIONED_IMPLEMENTATION_SNAPSHOT'
    assert record['historical_sdk_commit']=='a774a53994a798c2a8c2775647551bc64cd1f732'
    assert set(record['subphases'])=={'SDK3.'+str(i) for i in range(1,17)}
    assert MANIFEST not in record['files'] and record['files']
    for name,digest in record['files'].items():
        path=Path(name)
        assert not path.is_absolute() and '..' not in path.parts
        if hashlib.sha256(read(name)).hexdigest()!=digest:raise RuntimeError('SDK3 snapshot mismatch: '+name)
    historical=read('specifications/SDK_SPECIFICATION_BASELINE.sha256').decode().splitlines()
    assert len(historical)==110
    for line in historical:
        digest,name=line.split(maxsplit=1);path=Path(name)
        assert not path.is_absolute() and '..' not in path.parts
        if hashlib.sha256(read(name)).hexdigest()!=digest:raise RuntimeError('historical snapshot mismatch: '+name)
    assert read('specifications/CORE_REFERENCE_COMMIT').decode().strip()==record['core_reference']
    traceability=json.loads(read('docs/implementation/SDK3_REQUIREMENTS_TRACEABILITY.json'))
    assert len(traceability['historical_major_requirements'])==34 and len({r['id'] for r in traceability['historical_major_requirements']})==34
    assert len(traceability['historical_deferred_requirements'])==30
    required={r['id'] for r in traceability['master_requirements']}
    master=read('docs/implementation/SDK3_MASTER_WORK_ORDER.md').decode();expected=set()
    for header in re.finditer(r'^# \d+\. SDK3\.(\d+) — .+$',master,re.M):
        start=header.end();following=re.search(r'^# \d+\.',master[start:],re.M)
        end=start+following.start() if following else len(master)
        expected.update('SDK3.'+header[1]+'.'+match[1] for match in re.finditer(r'^([A-Z])\. ',master[start:end],re.M))
    assert required==expected and len(required)==len(traceability['master_requirements'])
    for phase in ('SDK3_15','SDK3_16'):
        evidence=json.loads(read('docs/implementation/'+phase+'_QUALIFICATION.json'))
        assert evidence['result']=='PASS' and evidence['unit_tests']['failures']==evidence['unit_tests']['errors']==evidence['unit_tests']['skipped']==0
        assert evidence['historical']['passed']==3840 and evidence['historical']['failed']==0
        assert evidence['packaging']['runtime_dependencies']==[] and evidence['packaging']['inventory_files']==32
    if args.live_integrity:integrity()
    print('PASS: SDK3 snapshot',reference,';',len(record['files']),'file digests; 16 phases, traceability and final qualification')


if __name__=='__main__':main()
