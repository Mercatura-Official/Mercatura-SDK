#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Generate the stable error registry from its approved source."""
import json
from pathlib import Path
import pprint
import sys
ROOT = Path(__file__).resolve().parents[1]
source = json.loads((ROOT/'specifications/SDK_ERROR_CODES.json').read_text())
registry = {int(code): (name, category) for category, record in source['categories'].items() for code, name in record['errors'].items()}
content = '# SPDX-License-Identifier: MIT\n# Generated from specifications/SDK_ERROR_CODES.json.\nREGISTRY_DATA = '+pprint.pformat(registry, sort_dicts=True)+'\n'
target = ROOT/'sdk/python/src/mercatura/errors/_registry.py'
if '--check' in sys.argv:
    if target.read_text() != content: raise SystemExit('error registry drift')
else: target.write_text(content)
