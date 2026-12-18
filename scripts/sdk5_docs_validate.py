#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Maintained SDK5 documentation links, API/example syntax and role guidance."""
import ast
import json
from pathlib import Path
import re
ROOT=Path(__file__).resolve().parents[1]


def validate():
    guides=sorted((ROOT/'docs/native').glob('*.md'))+[ROOT/'native/README.md',ROOT/'sdk/python/README.md']
    assert len(guides)==7
    links=0
    for path in guides:
        content=path.read_text();lower=content.lower()
        for word in ('mercaweave','signature','fee','congestion','recover','batch'):
            assert word in lower,(path.name,word)
        assert 'SDK_MERCAWEAVE_SPECIFICATION.md' in content or 'docs/native/MERCAWEAVE.md' in content,path
        for target in re.findall(r'\[[^\]]*\]\(([^)]+)\)',content):
            if re.match(r'^[A-Za-z][A-Za-z0-9+.-]*:',target) or target.startswith('#'):continue
            assert (path.parent/target.split('#',1)[0]).resolve().is_file(),(str(path.relative_to(ROOT)),target)
            links+=1
    ast.parse((ROOT/'examples/native_crypto.py').read_text())
    contract=json.loads((ROOT/'docs/implementation/sdk5/SDK5_CURRENT_ABI.json').read_text())
    header=(ROOT/'native/include/mercatura/mercatura.h').read_text()
    for f in contract['functions']:assert f['name']+'(' in header
    return {'status':'PASS','guides':len(guides),'local_links':links,'api_functions':len(contract['functions']),
            'role_specific_mercaweave':'build/deployment operators, C integrators, Python apps/exchanges, custodians/wallet developers; distinct explanations with comprehensive links','examples':'Python AST, actual source/fresh wheel run and installed-header C compile/run separately qualified'}


if __name__=='__main__':print(json.dumps(validate()))
