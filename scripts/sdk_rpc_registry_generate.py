#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Generate public RPC provenance; execution safety remains explicitly curated."""
import json
from pathlib import Path
import pprint
import sys
ROOT=Path(__file__).resolve().parents[1]
data=json.loads((ROOT/'specifications/CORE_RPC_CATALOGUE.json').read_text())
records={row['candidate_rpc_name']:(row['category'],row['wallet_table'],row['source'],row['line'])
         for row in data['commands'] if not row['hidden']}
content='# SPDX-License-Identifier: MIT\n# Generated from pinned specifications/CORE_RPC_CATALOGUE.json.\nPUBLIC_RPC = '+pprint.pformat(records,sort_dicts=True)+'\n'
target=ROOT/'sdk/python/src/mercatura/rpc/_catalogue.py'
if '--check' in sys.argv:
    if target.read_text()!=content:raise SystemExit('RPC catalogue drift')
else:target.write_text(content)
