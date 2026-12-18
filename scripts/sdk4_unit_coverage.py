#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Standard-library line measurement during one complete source or wheel run."""
import argparse
from collections import defaultdict
import hashlib
import json
from pathlib import Path
import sys
import threading
import time
import trace
import unittest
import mercatura


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--tests',type=Path,required=True)
    parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    root=Path(mercatura.__file__).resolve().parent;prefix=str(root)+'/';counts=defaultdict(set)
    def tracer(frame,event,arg):
        filename=frame.f_code.co_filename
        if not filename.startswith(prefix):return None
        if event=='line':counts[filename].add(frame.f_lineno)
        return tracer
    start=time.monotonic();sys.settrace(tracer);threading.settrace(tracer)
    try:
        suite=unittest.defaultTestLoader.discover(str(args.tests))
        result=unittest.TextTestRunner(verbosity=1).run(suite)
    finally:sys.settrace(None);threading.settrace(None)
    modules={}
    for path in sorted(root.rglob('*.py')):
        executable=set(trace._find_executable_linenos(str(path)))
        reached=counts[str(path)]&executable
        modules[str(path.relative_to(root))]=dict(sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
            executable_lines=len(executable),executed_lines=len(reached))
    total=sum(v['executable_lines'] for v in modules.values());reached=sum(v['executed_lines'] for v in modules.values())
    success=result.wasSuccessful() and not result.skipped
    report=dict(status='PASS' if success else 'FAIL',tests_run=result.testsRun,failures=len(result.failures),
        errors=len(result.errors),skipped=len(result.skipped),elapsed_seconds=time.monotonic()-start,
        coverage=dict(executable_lines=total,executed_lines=reached,percent=round(100*reached/total,2),modules=modules,
            scope='In-process SDK Python line coverage during complete unit run; excludes child processes/live Core/native internals; no branch or correctness proof'),
        package_root=str(root),python=sys.version.split()[0])
    args.output.write_text(json.dumps(report,indent=2)+'\n')
    if not success:raise SystemExit(1)


if __name__=='__main__':main()
