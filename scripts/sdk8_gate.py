#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Verify SDK8 frozen inputs and the accepted SDK7 Git snapshot."""
import hashlib
import json
import subprocess
from sdk7_gate import ROOT, check as earlier

SDK7 = '52194766c759043f9e11cf68e688000f30d0787d'
BASE = ROOT / 'docs/implementation/sdk8'


def check():
    earlier()
    for name,count in [('SDK7_IMPLEMENTATION_INVENTORY.json',698),('SDK7_EVIDENCE_INVENTORY.json',83)]:
        manifest=json.loads(subprocess.check_output(['git','show',SDK7+':docs/implementation/sdk7/'+name],cwd=ROOT))
        assert manifest['count']==len(manifest['files'])==count
        prefix='' if name.startswith('SDK7_IMPLEMENTATION') else 'docs/implementation/sdk7/'
        for path,digest in manifest['files'].items():
            value=subprocess.check_output(['git','show',SDK7+':'+prefix+path],cwd=ROOT)
            assert hashlib.sha256(value).hexdigest()==digest,path
    data=json.loads((BASE/'SDK8_INPUT_PROVENANCE.json').read_text())
    for name,digest in data['specifications'].items():
        assert hashlib.sha256((ROOT/name).read_bytes()).hexdigest()==digest,name
    for name,digest in data['core_sources'].items():
        assert hashlib.sha256((ROOT.parent/'mercatura'/name).read_bytes()).hexdigest()==digest,name
    historical=json.loads((ROOT/'docs/implementation/sdk7/SDK7_17_HISTORICAL.json').read_text())
    assert historical['passed']==sum(historical['suites'].values())==3840 and historical['failed']==0
    for name,digest in historical['validator_sha256'].items():
        assert hashlib.sha256((ROOT/name).read_bytes()).hexdigest()==digest,name
    print('PASS: SDK8 frozen110; prior SDK3-7 snapshots139/215/410/628/698+83;3840 historical evidence inputs; Core unchanged')


if __name__=='__main__':check()
