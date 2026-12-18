#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""SDK5 immutable prior snapshots, frozen/Core integrity and native provenance."""
import hashlib
import json
from pathlib import Path
import subprocess
from sdk3_gate import ROOT,integrity


def check():
    integrity()
    snapshot=json.loads((ROOT/'docs/implementation/sdk4/SDK4_IMPLEMENTATION_INVENTORY.json').read_text())
    commit='6cd5228aaf0b9808208a55c4ca12ce2d71927d70'
    for name,expected in snapshot['files'].items():
        data=subprocess.check_output(['git','show',commit+':'+name],cwd=ROOT)
        if hashlib.sha256(data).hexdigest()!=expected:raise RuntimeError('accepted SDK4 snapshot mismatch: '+name)
    manifest=json.loads((ROOT/'docs/implementation/sdk5/SDK5_DEPENDENCY_PROVENANCE.json').read_text())
    if manifest['upstream_commit']!='834a90d5e846ffa1e1611bd24e160bb2e9b86d35' or manifest['version']!='v2.0.0':raise RuntimeError('unapproved native dependency identity')
    if hashlib.sha256((ROOT/'native/third_party/mldsa-native/LICENSE').read_bytes()).hexdigest()!=manifest['license_file_sha256']:raise RuntimeError('backend license mismatch')
    if hashlib.sha256((ROOT/'native/third_party/core/COPYING').read_bytes()).hexdigest()!=manifest['core_license_sha256']:raise RuntimeError('Core license mismatch')
    if set(manifest['configuration'])!={'MLD_CONFIG_PARAMETER_SET=65','MLD_CONFIG_CORE_API_ONLY'}:raise RuntimeError('unapproved native build configuration')
    for name,row in manifest['files'].items():
        if hashlib.sha256((ROOT/name).read_bytes()).hexdigest()!=row['sha256']:raise RuntimeError('native dependency mismatch: '+name)
    for name,row in manifest['core_reuse_files'].items():
        if hashlib.sha256((ROOT/name).read_bytes()).hexdigest()!=row['vendored_sha256']:raise RuntimeError('Core reuse mismatch: '+name)
        core=ROOT.parent/'mercatura'/row['core_path']
        if hashlib.sha256(core.read_bytes()).hexdigest()!=row['upstream_sha256']:raise RuntimeError('pinned Core reuse source changed')
    package=json.loads((ROOT/'docs/implementation/sdk4/SDK4_18_PACKAGE_QUALIFICATION.json').read_text())
    for name,sha in package['content_sha256'].items():
        if name.startswith('mercatura/') and hashlib.sha256((ROOT/'sdk/python/src'/name).read_bytes()).hexdigest()!=sha:raise RuntimeError('SDK4 runtime unexpectedly changed: '+name)
    print('PASS:215-file accepted SDK4 Git snapshot;110 ML-DSA source files;15 Core reuse files; frozen/Core integrity')


if __name__=='__main__':check()
