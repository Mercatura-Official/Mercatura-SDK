# SPDX-License-Identifier: MIT
"""Explicit native tests. Set SDK5_NATIVE_LIBRARY to qualified local artifact."""
import concurrent.futures
import ctypes
import hashlib
import hmac
import json
import os
from pathlib import Path
import pickle
import subprocess
import sys
import unittest
from unittest.mock import patch
from mercatura.crypto import NativeLibrary, MasterSeed, SecretKey, PublicKey
from mercatura.crypto.native import _check
from mercatura.errors import MercaturaError, CryptographyError, ValidationError, CompatibilityError, ResourceError


class NativeCryptoTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.path = os.environ['SDK5_NATIVE_LIBRARY']
        cls.lib = NativeLibrary(cls.path)

    def test_explicit_identity_and_capabilities(self):
        self.assertEqual(self.lib.abi_version, 65536)
        self.assertEqual(self.lib.version, '1.0.0-dev')
        self.assertEqual(self.lib.capabilities & 31, 31)

    def test_missing_relative_and_incompatible_library(self):
        for path in ['/nonexistent/disposable-library.so', 'libmercatura.so']:
            with self.assertRaises(CryptographyError) as caught:
                NativeLibrary(path)
            self.assertEqual(caught.exception.sdk_code, 7001)
            self.assertNotIn(path, str(caught.exception))
        class Function:
            def __call__(self): return 131072
        class Incompatible:
            mca_get_abi_version = Function()
        with patch('mercatura.crypto.native._c.CDLL', return_value=Incompatible()):
            with self.assertRaises(CompatibilityError) as caught:
                NativeLibrary(self.path)
            self.assertEqual(caught.exception.sdk_code, 5007)

    def test_import_does_not_load_native_or_break_rpc(self):
        script = """
import ctypes,sys
def audit(event,args):
    if event=='ctypes.dlopen':raise AssertionError('implicit native load')
sys.addaudithook(audit)
import mercatura.crypto,mercatura.rpc,mercatura.exchange
"""
        subprocess.run([sys.executable, '-c', script], check=True, capture_output=True)

    def test_error_translation_and_unknown_error(self):
        for code, category in [(4001, ValidationError),(5004,CompatibilityError),(7002,CryptographyError),(9007,ResourceError),(123456,ResourceError)]:
            with self.assertRaises(category) as caught:
                _check(code)
            self.assertEqual(caught.exception.sdk_code, code if code!=123456 else 9009)
            self.assertFalse(caught.exception.retryable)

    def test_master_explicit_secret_export_lifecycle(self):
        data = bytearray(range(32))
        with self.lib.master_seed(data) as master:
            self.assertIsInstance(master, MasterSeed)
            self.assertEqual(type(master.memory_locked), bool)
            self.assertEqual(repr(master),'MasterSeed(opaque)')
            with self.assertRaises(ValidationError): master.export_secret()
            self.assertTrue(master.export_secret(consent=True) == bytes(data))
            self.assertTrue(data == bytearray(range(32)))
            with self.assertRaises(TypeError): pickle.dumps(master)
        master.close()
        with self.assertRaises(ValidationError): master.export_secret(consent=True)
        with self.assertRaises(ValidationError): MasterSeed(self.lib)

    def test_generate_lock_policy_and_integer_validation(self):
        with self.lib.master_seed() as master:
            self.assertEqual(len(master.export_secret(consent=True)),32)
        for invalid in [1,'yes',None]:
            with self.assertRaises(ValidationError): self.lib.master_seed(require_lock=invalid)
        for invalid in [-1,True,2**32]:
            with self.assertRaises(ValidationError): self.lib.random_bytes(invalid)
        self.assertEqual(len(self.lib.random_bytes(32)),32)

    def test_sign_verify_invalid_is_distinct_from_inability(self):
        sk, pk = self.lib.keypair()
        with sk, pk:
            self.assertIsInstance(sk,SecretKey);self.assertIsInstance(pk,PublicKey)
            self.assertEqual(len(sk.export_secret(consent=True)),4032)
            signature = sk.sign(b'disposable message', context=b'Mercatura/PQAuth/v1')
            self.assertTrue(pk.verify(b'disposable message',signature,context=b'Mercatura/PQAuth/v1'))
            self.assertFalse(pk.verify(b'changed message',signature,context=b'Mercatura/PQAuth/v1'))
            with self.assertRaises(ValidationError): pk.verify(b'',b'wrong length')
            with self.assertRaises(ValidationError): sk.sign(b'',context=b'a'*256)
            with sk.public_key() as extracted:self.assertTrue(extracted.export()==pk.export())
            with self.lib.public_key(pk.export()) as imported:self.assertTrue(imported.export()==pk.export())
        with self.assertRaises(ValidationError): pk.verify(b'',signature)

    def test_key_generation_determinism(self):
        a,b = self.lib.keypair(bytes(range(32)))
        c,d = self.lib.keypair(bytes(range(32)))
        with a,b,c,d:self.assertTrue(b.export()==d.export())
        with self.assertRaises(ValidationError): self.lib.keypair(b'bad')
        with self.assertRaises(ValidationError): self.lib.public_key(b'bad')

    def test_hash_kdf(self):
        self.assertEqual(self.lib.sha256(b'abc'),hashlib.sha256(b'abc').digest())
        self.assertEqual(self.lib.sha3_384(b'abc'),hashlib.sha3_384(b'abc').digest())
        self.assertEqual(self.lib.double_sha256(b'abc'),hashlib.sha256(hashlib.sha256(b'abc').digest()).digest())
        t=hashlib.sha256(b'tag').digest()
        self.assertEqual(self.lib.tagged_sha256(b'tag',b'abc'),hashlib.sha256(t+t+b'abc').digest())
        self.assertEqual(self.lib.hmac_sha3_384(b'key',b'abc'),hmac.digest(b'key',b'abc','sha3_384'))
        prk=hmac.digest(b'salt',b'ikm','sha3_384')
        self.assertEqual(self.lib.hkdf_sha3_384(b'ikm',b'salt',b'info',32),hmac.digest(prk,b'info\1','sha3_384')[:32])
        self.assertEqual(self.lib.hkdf_sha3_384(b'',b'',b'',0),b'')
        with self.assertRaises(ValidationError): self.lib.hkdf_sha3_384(b'',b'',b'',12241)
        with self.assertRaises(ValidationError): self.lib.sha256('must be bytes')

    def test_network_domain_and_mercaweave_primitives(self):
        genesis=bytes(range(32))
        with self.lib.master_seed(bytes(32)) as master:
            sk,pk=master.derive_mercaweave(genesis,0,0,0)
            with sk,pk:
                nonce=master.address_nonce(genesis,0,0,0,63)
                self.assertEqual(len(nonce),32)
                self.assertEqual(len(pk.mercaweave_commitment(genesis,nonce)),32)
                sig=sk.sign(b'local',context=self.lib.domain(9))
                self.assertTrue(pk.verify(b'local',sig,context=self.lib.domain(9)))
            a,b=master.derive_standard(genesis,0,0,0)
            with a,b:self.assertEqual(len(b.standard_commitment()),32)
            with self.assertRaises(ValidationError):master.derive_standard(genesis,0,2,0)
        self.lib.validate_protocol_context(9,b'Mercatura/PQGroupAuth/v1')
        with self.assertRaises(ValidationError):self.lib.validate_protocol_context(9,b'Mercatura/PQAuth/v1')
        tag=b'Mercatura/PQGroupAuth/v1/Final'
        self.assertEqual(self.lib.pqh384(tag,b'abc'),hashlib.sha3_384(bytes([len(tag)])+tag+b'abc').digest())

    def test_concurrent_reads_and_close(self):
        sk,pk=self.lib.keypair()
        with sk,pk:
            sig=sk.sign(b'local')
            def verify(_):return pk.verify(b'local',sig)
            with concurrent.futures.ThreadPoolExecutor(max_workers=8) as executor:
                self.assertTrue(all(executor.map(verify,range(64))))
            def close(_):pk.close()
            with concurrent.futures.ThreadPoolExecutor(max_workers=8) as executor:list(executor.map(close,range(16)))
        with self.assertRaises(ValidationError):pk.export()

    def test_binding_inventory_matches_abi(self):
        from mercatura.crypto.native import _SIGNATURES
        root=Path(__file__).resolve().parents[3]
        contract=json.loads((root/'docs/implementation/sdk5/SDK5_CURRENT_ABI.json').read_text())
        expected={f['name'] for f in contract['functions']}
        bound={'mca_'+name for name in _SIGNATURES}|{'mca_get_abi_version','mca_get_library_version','mca_get_capabilities'}
        self.assertEqual(expected,bound)
