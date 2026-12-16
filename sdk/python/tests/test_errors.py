# SPDX-License-Identifier: MIT
import json
from pathlib import Path
import subprocess
import sys
import unittest
from mercatura.errors import *

ROOT = Path(__file__).resolve().parents[3]


class ErrorTests(unittest.TestCase):
    def test_registry_parity(self):
        source = json.loads((ROOT/'specifications/SDK_ERROR_CODES.json').read_text())
        expected = {int(code): (name, category) for category,record in source['categories'].items() for code,name in record['errors'].items()}
        self.assertEqual(REGISTRY,expected)
        self.assertEqual(len(ErrorCode),124)
        for code,(name,category) in expected.items():
            error=MercaturaError(code)
            self.assertEqual(error.to_dict()['name'],name)
            self.assertEqual(error.to_dict()['category'],category)
        subprocess.run([sys.executable,str(ROOT/'scripts/sdk_errors_generate.py'),'--check'],check=True)

    def test_secret_safe_diagnostics(self):
        secret='Authorization: Basic synthetic-secret'
        for error in (MercaturaError(1001,secret),CoreRPCError(-123,secret),FinancialSafetyError(8001,secret)):
            self.assertNotIn(secret,str(error))
            self.assertNotIn(secret,repr(error))
            self.assertNotIn(secret,json.dumps(error.to_dict()))
            self.assertNotIn(secret,str(error.args))
            self.assertNotIn(secret,str(error.__dict__))
        self.assertEqual(CoreRPCError(-123).to_dict()['core_rpc_code'],-123)

    def test_execution_safety(self):
        self.assertEqual(TransportError(1005).execution_state,ExecutionState.AMBIGUOUS)
        self.assertTrue(CoreRPCError(-1,financially_sensitive=True).reconciliation_required)
        for state in (ExecutionState.AMBIGUOUS,ExecutionState.RPC_ERROR):
            e=FinancialSafetyError(8001,execution_state=state)
            self.assertTrue(e.reconciliation_required)
            self.assertFalse(e.retryable)
        for kwargs in (dict(retryable=True),dict(retryable=True,operation_read_only=True,reconciliation_required=True),dict(retryable=True,operation_read_only=True,financially_sensitive=True)):
            with self.assertRaises(ValueError): MercaturaError(1001,**kwargs)
        self.assertTrue(TransportError(1001,retryable=True,operation_read_only=True).retryable)
        with self.assertRaises(ValueError): TransportError(4001)
        with self.assertRaises(ValueError): MercaturaError(True)
        with self.assertRaises(ValueError): MercaturaError(9999)
        with self.assertRaises(ValueError): MercaturaError(1001,core_rpc_code=True)

    def test_schema_required_shape(self):
        schema=json.loads((ROOT/'schemas/rpc-error.schema.json').read_text())
        for code in REGISTRY:
            obj=MercaturaError(code).to_dict()
            self.assertTrue(set(schema['required']) <= obj.keys())
            self.assertTrue(obj.keys() <= schema['properties'].keys())
            self.assertIn(obj['category'],schema['properties']['category']['enum'])
