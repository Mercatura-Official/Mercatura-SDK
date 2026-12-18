#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Preserve accepted SDK3-5 Git snapshots while SDK6 legitimately evolves sources."""
import hashlib
import json
from pathlib import Path
import subprocess
from sdk3_gate import ROOT,integrity


def check():
    integrity()
    manifests=[('6cd5228aaf0b9808208a55c4ca12ce2d71927d70','docs/implementation/sdk4/SDK4_IMPLEMENTATION_INVENTORY.json',215),
        ('96671a07d189ea2c3f03a47f751b7f1caab67ee3','docs/implementation/sdk5/SDK5_IMPLEMENTATION_INVENTORY.json',410)]
    for commit,name,count in manifests:
        record=json.loads(subprocess.check_output(['git','show',commit+':'+name],cwd=ROOT))
        assert len(record['files'])==count
        for path,sha in record['files'].items():
            value=subprocess.check_output(['git','show',commit+':'+path],cwd=ROOT)
            if hashlib.sha256(value).hexdigest()!=sha:raise RuntimeError('Accepted snapshot mismatch: '+path)
    subprocess.run([__import__('sys').executable,str(ROOT/'scripts/sdk3_completion_validate.py')],cwd=ROOT,check=True,stdout=subprocess.DEVNULL)
    print('PASS: SDK3/4/5 snapshots139/215/410; frozen110; pinned Core source/binaries')


if __name__=='__main__':check()
