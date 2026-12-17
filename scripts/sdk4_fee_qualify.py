#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Live exact fee policy and same-workload Standard PQ/MercaWeave comparison."""
import argparse
import json
from pathlib import Path
from sdk4_batch_resource_qualify import main

if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path);args=parser.parse_args()
    results=main(qualify_fees=True)
    if args.output:args.output.write_text(json.dumps(results,indent=2)+'\n')
