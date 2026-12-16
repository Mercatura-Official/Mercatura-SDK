#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Offline SDK3 schema qualification using qualified development dependencies."""
import json
from pathlib import Path
import jsonschema
from mercatura.errors import MercaturaError, REGISTRY

ROOT=Path(__file__).resolve().parents[1]


def qualify():
    schemas={p.name:json.loads(p.read_text()) for p in (ROOT/'schemas').glob('*.json')}
    for schema in schemas.values():jsonschema.Draft202012Validator.check_schema(schema)
    error_validator=jsonschema.Draft202012Validator(schemas['rpc-error.schema.json'])
    for code in REGISTRY:error_validator.validate(MercaturaError(code).to_dict())
    methods=json.loads((ROOT/'packaging/python-rpc-methods.json').read_text())
    validator=jsonschema.Draft202012Validator(schemas['rpc-method.schema.json'])
    for method in methods:
        validator.validate(method)
        for param in method['parameters']:
            if 'default' in param:jsonschema.Draft202012Validator(param['schema']).validate(param['default'])
    print('PASS:',len(schemas),'metaschemas;',len(REGISTRY),'error instances;',len(methods),'method instances')
    return len(schemas),len(REGISTRY),len(methods)


if __name__=='__main__':qualify()
