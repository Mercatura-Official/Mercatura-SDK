# SPDX-License-Identifier: MIT
import concurrent.futures
import hmac
import os
from pathlib import Path
import struct
import unittest
from mercatura.crypto.native import NativeLibrary
from mercatura.errors import MercaturaError


class GroupNativeTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY'])

    def test_record_mac_parity_boundaries_and_concurrency(self):
        seed=bytes(range(32));genesis=bytes(range(31,-1,-1))
        with self.native.master_seed(seed) as master:
            for count in (0,1,252,253,4096):
                encoded=bytes([count]) if count<253 else b'\xfd'+count.to_bytes(2,'little')
                metadata=struct.pack('<II',1,1)+genesis+encoded+bytes(count*1997)
                expected=hmac.digest(seed,b'Mercatura/PQGroupCWalletRecords/v1'+metadata,'sha3_384')
                self.assertEqual(master.group_records_mac(genesis,metadata),expected)
            metadata=struct.pack('<II',1,1)+genesis+b'\x00'
            expected=master.group_records_mac(genesis,metadata)
            with concurrent.futures.ThreadPoolExecutor(max_workers=4) as workers:
                self.assertEqual(list(workers.map(lambda _:master.group_records_mac(genesis,metadata),range(32))),[expected]*32)

    def test_invalid_metadata_network_and_closed_handle(self):
        genesis=bytes(32);metadata=struct.pack('<II',1,1)+genesis+b'\x00'
        with self.native.master_seed(bytes(32)) as master:
            for value in (b'',metadata[:-1],metadata+b'\x00',metadata[:40]+b'\xfd\x00\x00',metadata[:40]+b'\xfd\x01\x10',metadata[:40]+b'\xfe'+bytes(4),b'\x02'+metadata[1:]):
                with self.assertRaises(MercaturaError):master.group_records_mac(genesis,value)
            with self.assertRaises(MercaturaError):master.group_records_mac(bytes([1])*32,metadata)
        with self.assertRaises(MercaturaError):master.group_records_mac(genesis,metadata)

    def test_legacy_native_absence_is_capability_error(self):
        library=Path(os.environ['SDK6_LEGACY_NATIVE_LIBRARY'])
        if not library.is_file():self.fail('Qualified prior SDK6 library required for compatibility fixture')
        old=NativeLibrary(library)
        self.assertFalse(old.capabilities&512)
        with old.master_seed(bytes(32)) as master:
            with self.assertRaises(MercaturaError) as caught:master.group_records_mac(bytes(32),bytes(41))
            self.assertEqual(caught.exception.sdk_code,5004)

    def test_group_derivation_context_and_network_binding(self):
        with self.native.master_seed(bytes(range(32))) as master:
            observed=set()
            for purpose in range(3):
                secret,public=master.derive_mercaweave(bytes(32),0,purpose,0)
                with secret,public:
                    observed.add(public.export())
            self.assertEqual(len(observed),3)
            first=master.address_nonce(bytes(32),0,0,0,0)
            self.assertNotEqual(first,master.address_nonce(bytes([1])*32,0,0,0,0))
            self.assertNotEqual(first,master.address_nonce(bytes(32),0,0,0,1))


if __name__=='__main__':unittest.main()
