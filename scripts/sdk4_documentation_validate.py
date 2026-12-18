#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Current documentation links, snippets, role audit and interface/fact inventory."""
import argparse
import ast
import hashlib
import importlib
import inspect
import json
from pathlib import Path
import re
from sdk4_documentation_inventory import ROOT,BASE,inventories

ROLES={
    'ACCOUNTING':'External accounting/receipt teams: distinct deposits, charges and recovery evidence',
    'ADDRESSES':'Address issuers: explicit v3 policy, authenticated eligibility and issued-range backups',
    'API':'Python API consumers: exact money, Core-backed grouping interfaces and final verification',
    'BACKUP_RECOVERY':'Backup operators: native group state, issued ranges and isolated restore drills',
    'BATCHING':'Withdrawal schedulers: eligible group economics while preserving every approved output',
    'CONSOLIDATION':'Deposit treasury operators: group-aware candidates, fee economics and competing reservations',
    'CORE_SETUP':'Node operators: activation identity, native catch-up, group data and backup prerequisites',
    'DEPOSITS':'Deposit processors: v3 recognition and metadata for future spending, not sender compression',
    'FEES':'Fee/accounting operators: measured witness/whole-size/verification-cost/fee distinctions',
    'LISTING':'Listing teams: PQ authorization, optional services, measured economics and release limitations',
    'MERCAWEAVE':'Exchange UTXO planners: eligibility, economical candidates and realistic measured comparisons',
    'ORDERED_TRANSACTIONS':'Batch implementers: repeated outputs preserved independently of authorization groups',
    'PYTHON_SETUP':'Python integrators: Core-backed APIs, zero native crypto, exact fees and artifact restrictions',
    'QUICKSTART':'Exchange integration leads: allocation, group-aware batching and readiness before optimization',
    'RECOVERY':'Incident operators: original transaction identity and grouped state across forks/restarts',
    'SECURITY_OPERATIONS':'Security operators: recovery metrics, suspension and private metadata protection',
    'SETTLEMENT':'Settlement operators: same confirmation/accounting rules for v2/v3 and no finality shortcut',
    'STORAGE':'Storage operators: permanent grouped identities/evidence, bounded processing and retention',
    'TREASURY':'Custodians: offline group-aware replenishment, public handoff and private recovery state',
    'TROUBLESHOOTING':'Responders: preserve grouping evidence and never bypass holds for compression',
    'WALLETS':'Wallet operators: role/group distinction, authenticated readiness and backups',
    'WITHDRAWALS':'Withdrawal engineers: exact authorized recipients, group eligibility and financial limits',
}


def snippet_interfaces(code):
    """Bind real SDK signatures without executing any documented RPC/mutation."""
    tree=ast.parse(code);symbols={};variables={};calls=0
    for node in ast.walk(tree):
        if isinstance(node,ast.ImportFrom):
            if not node.module or not node.module.startswith('mercatura.'):raise RuntimeError('unreviewed snippet import')
            module=importlib.import_module(node.module)
            for name in node.names:symbols[name.asname or name.name]=getattr(module,name.name)
    def resolve(callable_node):
        if isinstance(callable_node,ast.Name):return symbols.get(callable_node.id)
        if isinstance(callable_node,ast.Attribute):
            target=callable_node.value
            parent=variables.get(target.id) if isinstance(target,ast.Name) else resolve(target.func) if isinstance(target,ast.Call) else None
            return getattr(parent,callable_node.attr,None) if parent is not None else None
        return None
    for node in ast.walk(tree):
        if isinstance(node,ast.Assign) and isinstance(node.value,ast.Call):
            value=resolve(node.value.func)
            if inspect.isclass(value):
                for target in node.targets:
                    if isinstance(target,ast.Name):variables[target.id]=value
        if isinstance(node,ast.withitem) and isinstance(node.context_expr,ast.Call) and isinstance(node.optional_vars,ast.Name):
            value=resolve(node.context_expr.func)
            if inspect.isclass(value):variables[node.optional_vars.id]=value
    for node in ast.walk(tree):
        if not isinstance(node,ast.Call):continue
        if isinstance(node.func,ast.Name) and node.func.id=='print':continue
        target=resolve(node.func)
        if target is None or not callable(target):raise RuntimeError('unresolved snippet callable; explicit review required')
        sig=inspect.signature(target);args=[object() for _ in node.args]
        if next(iter(sig.parameters),None)=='self':args.insert(0,object())
        if any(k.arg is None for k in node.keywords) or any(isinstance(a,ast.Starred) for a in node.args):raise RuntimeError('unbounded snippet arguments')
        sig.bind(*args,**{k.arg:object() for k in node.keywords});calls+=1
    return calls


def validate():
    guides=sorted((ROOT/'docs/exchange').glob('*.md'))
    if {p.stem for p in guides}!=set(ROLES):raise RuntimeError('new or missing guide requires explicit role review')
    reviewed=guides+[ROOT/'docs/python/INTEGRATION_GUIDE.md'];links=0;snippets=0;snippet_calls=0;sections=set();inventory={}
    for path in reviewed:
        content=path.read_text()
        if 'MercaWeave' not in content or 'SDK_MERCAWEAVE_SPECIFICATION.md' not in content:raise RuntimeError('missing comprehensive MercaWeave guidance: '+path.name)
        if path in guides:
            if path.stem=='MERCAWEAVE':section=content
            else:
                start=content.find('## MercaWeave')
                if start<0:raise RuntimeError('missing role-specific section: '+path.name)
                section=content[start:]
            if len(section.split())<100 or section in sections:raise RuntimeError('incomplete/copied role section: '+path.name)
            sections.add(section)
        for target in re.findall(r'\[[^\]]*\]\(([^)]+)\)',content):
            if re.match(r'^[A-Za-z][A-Za-z0-9+.-]*:',target) or target.startswith('#'):continue
            relative=target.split('#',1)[0]
            if relative and not (path.parent/relative).resolve().is_file():raise RuntimeError('broken local link: '+path.name+' -> '+relative)
            links+=1
        for code in re.findall(r'```python\s*\n(.*?)```',content,re.S):snippet_calls+=snippet_interfaces(code);snippets+=1
        inventory[str(path.relative_to(ROOT))]=dict(sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
            role_review=ROLES[path.stem] if path in guides else 'Maintained SDK3 all-role Python rundown preserved, including other integrator/language roles')
    generated=inventories()
    for name,value in generated.items():
        if json.loads((BASE/name).read_text())!=value:raise RuntimeError('stale current API/listing inventory: '+name)
    examples=sorted((ROOT/'examples').glob('python*.py'))
    for path in examples:ast.parse(path.read_text())
    report=dict(status='PASS',scope='Maintained SDK4 documentation, real interface signatures, pinned listing facts and role-specific MercaWeave audit',
        exchange_guides=len(guides),maintained_python_guides=1,local_links=links,python_fenced_snippets=snippets,snippet_sdk_calls_signature_bound=snippet_calls,
        example_scripts_syntax_checked=len(examples),public_api_exports=len(generated['SDK4_PUBLIC_API.json']['exports']),
        listing_networks=len(generated['SDK4_LISTING_FACTS.json']['networks']),guides=inventory,
        review='Explicit per-role editorial review plus structural/link/digest checks; keyword checks alone are not proof of educational completeness',
        storage_finding=next(item['status'] for item in json.loads((BASE/'SDK4_PATCH_REGISTER.json').read_text())['items'] if item.get('id',item.get('finding_id'))=='SDK4-STORAGE-001'),
        artifacts_publication=False)
    print('PASS:',len(guides),'exchange guides;',links,'local links;',len(examples),'example scripts; API/listing facts current')
    return report


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    args.output.write_text(json.dumps(validate(),indent=2)+'\n')
