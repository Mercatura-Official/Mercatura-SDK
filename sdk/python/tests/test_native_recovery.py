# SPDX-License-Identifier: MIT
"""Disposable vectors; real native operations, no wallets/nodes/private diagnostics."""
import os,unittest
from mercatura.crypto import NativeLibrary
from mercatura.errors import MercaturaError,ValidationError

class NativeRecoveryTests(unittest.TestCase):
    def setUp(self):self.native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY'])
    def test_exact_seed_layout_metadata_and_native_roundtrip(self):
        genesis=bytes(reversed(range(32)))
        with self.native.master_seed(bytes(range(32))) as master:
            encoded=master.export_portable(genesis,format=1,metadata=(3,17,29),consent=True)
            self.assertEqual((len(encoded),encoded[:8],encoded[12:44]),(144,b'MCAPQSED',genesis))
            seed,metadata=self.native.import_portable(encoded,genesis,format=1)
            with seed:
                self.assertEqual(metadata,(3,17,29))
                secret,public=seed.derive_standard(genesis,3,0,16)
                expected_secret,expected_public=master.derive_standard(genesis,3,0,16)
                with secret,public,expected_secret,expected_public:self.assertEqual(public.export(),expected_public.export())
    def test_explicit_plaintext_export_and_index_bounds(self):
        with self.native.master_seed() as master:
            for metadata in ((0,0,2**32),(False,0,0),(),(0,0,-1)):
                with self.assertRaises(MercaturaError):master.export_portable(bytes(32),format=1,metadata=metadata,consent=True)
            with self.assertRaises(ValidationError):master.export_portable(bytes(32),format=1,metadata=(0,0,0))
    def test_private_key_commitment_verified_even_with_valid_mac(self):
        raw_seed=bytes(range(32));genesis=bytes(32)
        with self.native.master_seed(raw_seed) as master:
            record=master.export_portable(genesis,format=2,consent=True)
            child,metadata=self.native.import_portable(record,genesis,format=2)
            with child:self.assertEqual(metadata,(0,0,0))
            corrupt=bytearray(record);corrupt[48]^=1
            auth=self.native.hmac_sha3_384(raw_seed,b'Mercatura/PQPortable/PrivateKey/v1'+genesis)
            corrupt[112:]=self.native.hmac_sha3_384(auth,bytes(corrupt[:112]))
            with self.assertRaises(MercaturaError):self.native.import_portable(corrupt,genesis,format=2)
    def test_wrong_network_truncation_and_authentication_rejected(self):
        with self.native.master_seed() as master:
            record=master.export_portable(bytes(32),format=1,metadata=(0,0,0),consent=True)
            for wrong in (record[:-1],record+b'\0',record[:-1]+bytes([record[-1]^1])):
                with self.assertRaises(MercaturaError):self.native.import_portable(wrong,bytes(32),format=1)
            with self.assertRaises(MercaturaError):self.native.import_portable(record,b'1'*32,format=1)
    def test_chunks_fresh_nonces_bound_header_context_and_failure(self):
        ctx=b'SDK6BAK1'+bytes(104)
        with self.native.wallet_key() as key:
            first=key.seal_chunk(b'disposable encrypted database snapshot',ctx);second=key.seal_chunk(b'disposable encrypted database snapshot',ctx)
            self.assertNotEqual(first[12:36],second[12:36]);self.assertEqual(key.open_chunk(first,ctx),b'disposable encrypted database snapshot')
            for value,context in ((first[:-1],ctx),(first[:-1]+bytes([first[-1]^1]),ctx),(first,ctx[:-1]+b'1')):
                with self.assertRaises(MercaturaError):key.open_chunk(value,context)
            with self.assertRaises(MercaturaError):key.seal_chunk(bytes(1048577),ctx)
    def test_empty_and_megabyte_chunk_boundaries(self):
        ctx=b'SDK6BAK1'+bytes(104)
        with self.native.wallet_key() as key:
            for size in (0,1,65536,1048576):
                plain=b'x'*size;self.assertEqual(key.open_chunk(key.seal_chunk(plain,ctx),ctx),plain)
