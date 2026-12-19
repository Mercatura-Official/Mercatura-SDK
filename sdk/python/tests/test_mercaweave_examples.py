# SPDX-License-Identifier: MIT
"""Execute safe documentation against the current source or installed package."""
from pathlib import Path
from contextlib import redirect_stdout
import hashlib,importlib,inspect,io,json,runpy,unittest

ROOT=Path(__file__).resolve().parents[3]


class MercaWeaveDocumentationTests(unittest.TestCase):
    def test_safe_offline_example_uses_actual_current_package(self):
        output=io.StringIO()
        with redirect_stdout(output):runpy.run_path(str(ROOT/'examples/python_mercaweave_wallet.py'),run_name='__main__')
        result=json.loads(output.getvalue())
        self.assertFalse(result['broadcast']);self.assertTrue(result['offline']);self.assertTrue(result['synthetic_previous_transaction'])
        self.assertEqual(result['repeated_outputs'],2);self.assertEqual(result['signatures'],1);self.assertEqual(result['fee_units'],6)
        self.assertTrue(result['restored_reconciliation_required'])

    def test_documented_signatures_and_provenance_match_loaded_source_or_wheel(self):
        data=json.loads((ROOT/'docs/mercaweave/API_INVENTORY.json').read_text())
        for entry in data['entrypoints']:
            parts=entry['name'].split('.')
            for count in range(len(parts),1,-1):
                try:value=importlib.import_module('.'.join(parts[:count]))
                except ModuleNotFoundError:continue
                for name in parts[count:]:value=getattr(value,name)
                break
            else:self.fail('Missing documented public interface')
            self.assertEqual(str(inspect.signature(value)),entry['signature'],entry['name'])
            self.assertEqual(hashlib.sha256(Path(inspect.getsourcefile(value)).read_bytes()).hexdigest(),entry['source_sha256'],entry['name'])
            for parameter in entry['parameters']:self.assertTrue(parameter['type'])


if __name__=='__main__':unittest.main()
