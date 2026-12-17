#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Detached qualification only; never implements code, commits, pushes or runs Core."""
import argparse
from datetime import datetime,timezone
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

ROOT=Path(__file__).resolve().parents[1]
STATUS=ROOT/'docs/implementation/sdk4/SDK4_BACKGROUND_QUALIFICATION.json'
REPORT=ROOT/'docs/implementation/sdk4/SDK4_JOURNAL_CAPACITY_QUALIFICATION.json'


def inputs():
    paths=list((ROOT/'sdk/python/src/mercatura').rglob('*.py'))
    paths.append(ROOT/'scripts/sdk4_journal_capacity_qualify.py')
    return {str(path.relative_to(ROOT)):hashlib.sha256(path.read_bytes()).hexdigest() for path in sorted(paths)}


def persist(value):
    fd,name=tempfile.mkstemp(prefix='.sdk4-background-',dir=STATUS.parent)
    try:
        with os.fdopen(fd,'w') as stream:
            json.dump(value,stream,indent=2);stream.write('\n');stream.flush();os.fsync(stream.fileno())
        os.replace(name,STATUS)
    finally:
        if os.path.exists(name):os.unlink(name)


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--log-directory',type=Path,required=True);parser.add_argument('--sizes',nargs='+',type=int,default=[100000]);parser.add_argument('--reason',default='targeted former100000-operation boundary; expected10–60s');args=parser.parse_args()
    before=inputs()
    state=dict(status='RUNNING',scope='owner-authorized detached synthetic journal qualification only; no AI implementation or acceptance',
        reason=args.reason,requested_sizes=args.sizes,started_utc=datetime.now(timezone.utc).isoformat(),pid=os.getpid(),start_ticks=int(Path('/proc/self/stat').read_text().split()[21]),
        git_head=subprocess.run(['git','rev-parse','HEAD'],cwd=ROOT,capture_output=True,text=True,check=True).stdout.strip(),
        input_sha256=before,logs=str(args.log_directory),report=str(REPORT),steps=[])
    persist(state)
    try:
        with (args.log_directory/'journal-capacity.log').open('w') as log:
            result=subprocess.run([sys.executable,'scripts/sdk4_journal_capacity_qualify.py','--output',str(REPORT),'--sizes',*[str(size) for size in args.sizes]],cwd=ROOT,
                stdin=subprocess.DEVNULL,stdout=log,stderr=subprocess.STDOUT,timeout=7200)
        state['steps'].append(dict(name='progressive journal capacity, identity, concurrent ownership, restart and migration',exit_code=result.returncode))
        report=json.loads(REPORT.read_text()) if REPORT.exists() else {}
        if before!=inputs():state.update(status='BLOCKED_INPUT_CHANGE',acceptance='NOT_ACCEPTED; review source drift')
        elif result.returncode or report.get('status')!='PASS':state.update(status='FAILED',acceptance='NOT_ACCEPTED; preserve partial report/fixture and inspect logs')
        else:state.update(status='QUALIFICATION_PASS_AWAITING_REVIEW',acceptance='Not committed/pushed or accepted automatically; parent storage finding remains OPEN')
    except Exception as error:
        state.update(status='FAILED',exception_type=type(error).__name__,acceptance='NOT_ACCEPTED; inspect private logs and preserve the owned fixture')
    state['finished_utc']=datetime.now(timezone.utc).isoformat();persist(state)


if __name__=='__main__':main()
