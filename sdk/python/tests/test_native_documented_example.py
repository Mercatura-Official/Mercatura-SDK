# SPDX-License-Identifier: MIT
"""Exercise the documented disposable example with the selected package/library."""
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
import mercatura


class NativeExampleTests(unittest.TestCase):
    def test_disposable_example(self):
        root=Path(__file__).resolve().parents[3]
        environment=dict(os.environ,PYTHONPATH=str(Path(mercatura.__file__).resolve().parents[1]))
        with tempfile.TemporaryDirectory(prefix='sdk5-example-') as directory:
            result=subprocess.run([sys.executable,'-B',str(root/'examples/native_crypto.py'),
                '--library',os.environ['SDK5_NATIVE_LIBRARY'],'--genesis-raw',bytes(range(32)).hex()],
                cwd=directory,env=environment,capture_output=True,text=True,timeout=30)
        self.assertEqual(result.returncode,0,'Disposable native example failed; no secret diagnostics')
        self.assertEqual(result.stdout.strip(),'PASS: disposable Python Standard PQ/MercaWeave primitives; no addresses distributed')
        self.assertEqual(result.stderr,'')
