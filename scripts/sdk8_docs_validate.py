#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Actual merchant public API, local guide and safe example inventories."""
import argparse
import hashlib
import inspect
import json
from pathlib import Path
import re
import sys
from enum import Enum
ROOT=Path(__file__).resolve().parents[1];sys.path.insert(0,str(ROOT/'sdk/python/src'))
from mercatura import merchant
D=ROOT/'docs/merchant'


def inventory():
    entries=[]
    for name in sorted(merchant.__all__):
        value=getattr(merchant,name)
        if not callable(value):continue
        source=Path(inspect.getfile(value)).resolve()
        if not source.is_relative_to(ROOT/'sdk/python/src/mercatura/merchant'):raise ValueError('public export outside merchant package')
        entry=dict(name=name,module=value.__module__,signature=str(inspect.signature(value)),source=str(source.relative_to(ROOT)),source_sha256=hashlib.sha256(source.read_bytes()).hexdigest())
        if isinstance(value,type):
            if issubclass(value,Enum):entry['values']=[x.value for x in value]
            methods={}
            for method in dir(value):
                if method.startswith('_'):continue
                target=getattr(value,method)
                if inspect.isfunction(target) or inspect.ismethod(target):methods[method]=str(inspect.signature(target))
            entry['methods']=methods
        entries.append(entry)
    return dict(schema_version=1,sdk_version='1.0.0-dev',pinned_core='1.0.4',public_import='mercatura.merchant',entrypoints=entries,
        transport='Python typed models; exact integer money/portable decimal strings; inherited delegated parameters retain underlying contracts',
        reviewed_semantics='docs/implementation/sdk8/SDK8_2 through SDK8_13_API_CONTRACT.json as present; see CONFIGURATION_REFERENCE.md',
        authentication='external application; actor/grant identifiers are not credentials',authorization='explicit per-operation financial approval, no webhook financial authority',
        unrestricted_production_qualified=False)


def validate(write=False):
    data=inventory();path=D/'API_INVENTORY.json'
    if write:path.write_text(json.dumps(data,indent=2)+'\n')
    if json.loads(path.read_text())!=data:raise ValueError('merchant public API inventory drift')
    guides=sorted(D.glob('*.md'));links=0
    for guide in guides:
        body=guide.read_text();low=body.lower()
        for term in ('mercaweave','standard pq','eligible','shar','authoriz','fee','storag','custody','congestion','recover','configur'):
            if term not in low:raise ValueError('missing role guidance '+guide.name+':'+term)
        for target in re.findall(r'\]\(([^)]+)\)',body):
            if '://' not in target and not target.startswith('#') and not (guide.parent/target.split('#')[0]).exists() and not (write and target=='DOCUMENT_INVENTORY.json'):raise ValueError('missing local link '+guide.name+':'+target)
            links+=1
        for block in body.split('```python\n')[1:]:compile(block.split('```')[0],str(guide),'exec')
    examples=[ROOT/'examples/python_merchant_checkout.py']
    for p in examples:compile(p.read_text(),str(p),'exec')
    files=guides+examples+[path]
    manifest=dict(schema_version=1,count=len(files),guides=len(guides),examples=len(examples),files={str(p.relative_to(ROOT)):hashlib.sha256(p.read_bytes()).hexdigest() for p in files})
    manifest_path=D/'DOCUMENT_INVENTORY.json'
    if write:manifest_path.write_text(json.dumps(manifest,indent=2)+'\n')
    if json.loads(manifest_path.read_text())!=manifest:raise ValueError('merchant documentation inventory drift')
    result=dict(status='PASS',api_entries=len(data['entrypoints']),public_methods=sum(len(e.get('methods',{})) for e in data['entrypoints']),guides=len(guides),examples=len(examples),local_links=links,documentation_files=len(files))
    print(json.dumps(result,sort_keys=True));return result


if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--write-inventory',action='store_true');args=p.parse_args();validate(args.write_inventory)
