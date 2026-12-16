# SPDX-License-Identifier: MIT
"""Foundation contract tests, using only the standard library."""
import importlib.metadata
import pathlib
import subprocess
import sys
import tempfile
import unittest

ROOT = pathlib.Path(__file__).resolve().parents[3]


class FoundationTests(unittest.TestCase):
    def test_version_and_public_exports(self):
        import mercatura
        self.assertEqual(mercatura.__all__, ["__version__"])
        raw = (ROOT / "VERSION").read_text().strip()
        self.assertEqual(raw, "1.0.0-dev")
        self.assertEqual(mercatura.__version__, raw.replace("-dev", ".dev0"))
        self.assertEqual(importlib.metadata.version("mercatura-sdk"), mercatura.__version__)

    def test_metadata(self):
        metadata = importlib.metadata.metadata("mercatura-sdk")
        self.assertEqual(metadata["Name"], "mercatura-sdk")
        self.assertEqual(metadata["Requires-Python"], ">=3.10")
        self.assertEqual(metadata["License-Expression"], "MIT")
        self.assertFalse(metadata.get_all("Requires-Dist"))

    def test_typing_marker(self):
        import mercatura
        self.assertTrue(pathlib.Path(mercatura.__file__).with_name("py.typed").is_file())

    def test_import_outside_tree_without_external_resources(self):
        script = r'''
import sys
# Import's own Python files are allowed. No other resource access is needed.
def audit(event, args):
    if event.startswith(('socket.', 'subprocess.', 'sqlite3.', 'ctypes.dlopen')):
        raise AssertionError(event)
    if event == 'open':
        name = str(args[0])
        if not name.endswith(('.py', '.pyc')):
            raise AssertionError('unexpected file access: ' + name)
sys.addaudithook(audit)
import os, threading
before = threading.active_count()
def forbidden(*args, **kwargs):
    raise AssertionError('external resource access')
os.getenv = forbidden
os.environ.__class__.__getitem__ = forbidden
threading.Thread.start = forbidden
import mercatura
import mercatura.network
import mercatura.amounts
import mercatura.errors
import mercatura.rpc
import mercatura.addresses
import mercatura.blockchain
import mercatura.transactions
import mercatura.wallet
import mercatura.events
import mercatura.exchange
assert mercatura.__version__ == '1.0.0.dev0'
assert threading.active_count() == before
'''
        with tempfile.TemporaryDirectory() as directory:
            result = subprocess.run([sys.executable, "-I", "-B", "-c", script],
                                    cwd=directory, capture_output=True, text=True)
        self.assertEqual(result.returncode, 0, result.stderr)


if __name__ == "__main__":
    unittest.main()
