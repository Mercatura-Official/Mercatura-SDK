#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Verify the exact adopted wallet crypto subset; never downloads or repairs it."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
ROOT=Path(__file__).resolve().parents[1]
DOC=ROOT/'docs/implementation/sdk6'


def validate(archive=None):
    data=json.loads((DOC/'SDK6_WALLET_DEPENDENCY_MANIFEST.json').read_text())
    expected_pins={'sodium':'77e1ce5d6dee871c49ef211222ba18ef0c486bda','argon2':'62358ba2123abd17fccf2a108a301d4b52c01a7c'}
    total=0
    for name,pin in expected_pins.items():
        row=data[name];assert row['upstream_commit']==pin
        root=ROOT/'native/third_party'/('wallet-'+name)
        files={str(p.relative_to(root)) for p in root.rglob('*') if p.is_file()}
        assert files==set(row['files']),'Unexpected/missing dependency source'
        for path,digest in row['files'].items():
            assert hashlib.sha256((root/path).read_bytes()).hexdigest()==digest,path
        total+=len(files)
    assert 'salt32' in data['scope']
    if archive:
        symbols=set()
        for line in subprocess.check_output(['nm','-g','--defined-only',str(archive)],text=True).splitlines():
            fields=line.split()
            if len(fields)==3:symbols.add(fields[2])
        for namespace in ['argon2','sodium']:
            header=(ROOT/'native/config'/('wallet_'+namespace+'_namespace.h')).read_text()
            mappings=re.findall(r'^#define (\w+) (\w+)$',header,re.M)
            assert mappings
            assert not {old for old,new in mappings}&symbols,'Unprefixed dependency symbol'
            assert any(new in symbols for old,new in mappings),'Dependency missing'
    return {'status':'PASS','files':total,'source_edits':0,'namespaces':'private Argon2 and sodium','archive_checked':str(archive) if archive else None}


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--archive',type=Path);args=parser.parse_args()
    print(json.dumps(validate(args.archive),sort_keys=True))
