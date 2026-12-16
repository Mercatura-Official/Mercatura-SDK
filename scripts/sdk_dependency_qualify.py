#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Reverify installed versions, RECORD digests and previously qualified licenses."""
import base64
import hashlib
import importlib.metadata
import json
from pathlib import Path

ROOT=Path(__file__).resolve().parents[1]


def qualify():
    build=json.loads((ROOT/'packaging/python-build-qualification.json').read_text())
    schemas=json.loads((ROOT/'packaging/python-schema-qualification.json').read_text())
    expected={build['artifact']['name']:build['artifact']['version']}
    expected.update({item['name']:item['version'] for item in schemas['artifacts']})
    files=0;licenses=0
    for name,version in expected.items():
        distribution=importlib.metadata.distribution(name)
        if distribution.version!=version:raise RuntimeError('unqualified installed dependency version: '+name)
        for item in distribution.files or ():
            if item.hash is None:continue  # Installer-generated pyc and RECORD itself.
            digest=hashlib.new(item.hash.mode,distribution.locate_file(item).read_bytes()).digest()
            actual=base64.urlsafe_b64encode(digest).decode().rstrip('=')
            if actual!=item.hash.value:raise RuntimeError('installed dependency RECORD mismatch: '+name)
            files+=1
    records=[(importlib.metadata.distribution('setuptools'),component) for component in build['components']]
    records.extend((importlib.metadata.distribution(component['name']),component) for component in schemas['artifacts'])
    for distribution,component in records:
        for name,digest in component['license_files'].items():
            if hashlib.sha256(distribution.locate_file(name).read_bytes()).hexdigest()!=digest:
                raise RuntimeError('qualified license mismatch: '+component['name'])
            licenses+=1
    result=dict(versions=expected,installed_record_files_verified=files,license_files_verified=licenses,
        provenance='Existing exact hash-pinned qualification records retained; installed RECORD and license digests reverified; no upgrade or new dependency',
        runtime_dependencies=[],security_disposition='SDK3-BUILD-001 MEDIUM restricted-build disposition retained with exact 32-file wheel allowlist; previous component security/provenance evidence reused for unchanged versions')
    print('PASS:',len(expected),'installed dependency versions;',files,'RECORD files;',licenses,'qualified license digests')
    return result


if __name__=='__main__':qualify()
