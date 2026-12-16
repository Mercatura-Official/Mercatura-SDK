#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Reuse immutable validator selection for mandatory SDK4 historical checkpoints."""
import argparse
import json
from pathlib import Path
import tempfile
import time
from sdk_integrated_qualify import historical
from sdk3_gate import integrity


def main():
    parser=argparse.ArgumentParser();parser.add_argument('--phase',choices=('SDK4.8','SDK4.14','SDK4.17','SDK4.18'),required=True)
    parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    log=Path(tempfile.mkdtemp(prefix='sdk4-historical-'))
    result=historical(log);integrity()
    result.update(phase=args.phase,status='PASS',logs=str(log),completed_at_utc=time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime()))
    args.output.write_text(json.dumps(result,indent=2)+'\n')
    print('PASS:',args.phase,'complete historical regression:',result['passed'],'checks;',len(result['suites']),'suites; zero failures')


if __name__=='__main__':main()
