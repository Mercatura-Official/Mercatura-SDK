#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Generate the import-safe protocol reference; use --check to detect drift."""
import json
from pathlib import Path
import pprint
import sys

ROOT = Path(__file__).resolve().parents[1]
target = ROOT / 'sdk/python/src/mercatura/network/_reference.py'
data = json.loads((ROOT / 'specifications/PROTOCOL_CONSTANTS.json').read_text())
content = '# SPDX-License-Identifier: MIT\n# Generated from specifications/PROTOCOL_CONSTANTS.json; do not edit.\nREFERENCE = ' + pprint.pformat(data, sort_dicts=False, width=100) + '\n'
if '--check' in sys.argv:
    if target.read_text() != content:
        raise SystemExit('protocol reference drift')
else:
    target.write_text(content)
