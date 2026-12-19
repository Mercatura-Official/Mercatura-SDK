#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Preserve frozen specifications and accepted SDK3-6 Git snapshots during SDK7."""
import hashlib
import json
from pathlib import Path
import subprocess
from sdk6_gate import ROOT, check as earlier

BASE = ROOT / 'docs/implementation/sdk7'
SDK6_COMMIT = '8edb2c15f7cb2166a1304e35bcc2526790ee8450'


def check():
    earlier()
    inventory = json.loads(subprocess.check_output([
        'git', 'show', SDK6_COMMIT + ':docs/implementation/sdk6/SDK6_IMPLEMENTATION_INVENTORY.json'], cwd=ROOT))
    assert inventory['count'] == len(inventory['files']) == 628
    for name, sha in inventory['files'].items():
        value = subprocess.check_output(['git', 'show', SDK6_COMMIT + ':' + name], cwd=ROOT)
        assert hashlib.sha256(value).hexdigest() == sha, name
    provenance = json.loads((BASE / 'SDK7_1_INPUT_PROVENANCE.json').read_text())
    for name, sha in provenance['specifications'].items():
        assert hashlib.sha256((ROOT / 'specifications' / name).read_bytes()).hexdigest() == sha, name
    for name, sha in provenance['core_sources'].items():
        assert hashlib.sha256((ROOT.parent / 'mercatura' / name).read_bytes()).hexdigest() == sha, name
    print('PASS: SDK7 frozen110, prior SDK3/4/5/6 snapshots139/215/410/628 and pinned Core unchanged')


if __name__ == '__main__':
    check()
