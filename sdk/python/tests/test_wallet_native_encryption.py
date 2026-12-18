# SPDX-License-Identifier: MIT
from pathlib import Path
import ctypes
import os
import unittest
from mercatura.crypto import NativeLibrary,WalletKey
from mercatura.errors import MercaturaError


def context(kind=0):
    return b'SDK6CTX1'+bytes(range(16))+bytes(range(32))+bytes(range(32))+bytes(reversed(range(16)))+kind.to_bytes(4,'little')+b'\x01\0\0\0'


class NativeWalletEncryptionTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):cls.native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY'])

    def test_opaque_roundtrip_profile_and_authentication(self):
        n=self.native
        self.assertEqual(n.wallet_crypto_profile(),dict(profile=1,memory_kib=65536,passes=3,lanes=4,salt_bytes=32))
        with n.wallet_key() as key,n.master_seed(bytes(range(32))) as seed:
            self.assertIsInstance(key,WalletKey);self.assertIsInstance(key.memory_locked,bool)
            self.assertNotIn('password',repr(key))
            with self.assertRaises(MercaturaError):key.export_secret(consent=True)
            encrypted=key.seal_seed(seed,context(1));wrapped=key.wrap(b'disposable-password',context())
            self.assertEqual((len(encrypted),len(wrapped)),(88,124));self.assertNotEqual(encrypted,key.seal_seed(seed,context(1)))
            with n.unwrap_wallet_key(b'disposable-password',context(),wrapped) as restored:
                with restored.open_seed(context(1),encrypted) as master:
                    self.assertEqual(seed.export_secret(consent=True),master.export_secret(consent=True))
            for wrong in [b'',b'wrong-password',b'x'*1025]:
                with self.assertRaises(MercaturaError):n.unwrap_wallet_key(wrong,context(),wrapped)
            altered=bytearray(wrapped);altered[47]^=1
            with self.assertRaises(MercaturaError) as caught:n.unwrap_wallet_key(b'disposable-password',context(),altered)
            self.assertEqual(caught.exception.sdk_code,6009)
            with self.assertRaises(MercaturaError):key.open_seed(context(2),encrypted)
        with self.assertRaises(MercaturaError):key.wrap(b'password',context())

    def test_wallet_and_native_owner_substitution(self):
        n=self.native;other=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY'])
        with n.wallet_key() as key,other.master_seed() as foreign:
            with self.assertRaises(MercaturaError):key.seal_seed(foreign,context(1))
        with n.wallet_key() as key,n.master_seed() as seed:
            encrypted=key.seal_seed(seed,context(1));different=bytearray(context(1));different[8]^=1
            with self.assertRaises(MercaturaError) as caught:key.open_seed(different,encrypted)
            self.assertEqual(caught.exception.sdk_code,6009)

    def test_legacy_library_remains_loadable_with_explicit_capability_failure(self):
        legacy=NativeLibrary(str(Path(__file__).resolve().parents[3]/'build/sdk5-install/lib/libmercatura.so'))
        self.assertFalse(legacy.capabilities&64)
        with self.assertRaises(MercaturaError) as caught:legacy.wallet_key()
        self.assertEqual(caught.exception.sdk_code,5004)
        self.assertEqual(len(legacy.sha256(b'legacy')),32)

    def test_host_sodium_is_independent(self):
        host=ctypes.CDLL('/usr/lib/x86_64-linux-gnu/libsodium.so.23')
        host.sodium_version_string.restype=ctypes.c_char_p
        before=host.sodium_version_string();self.assertGreaterEqual(host.sodium_init(),0)
        with self.native.wallet_key() as key:self.assertEqual(len(key.wrap(b'password',context())),124)
        self.assertEqual(host.sodium_version_string(),before)
        key=(ctypes.c_ubyte*32)();host.crypto_aead_xchacha20poly1305_ietf_keygen(key)
        self.assertNotEqual(bytes(key),bytes(32))
        ctypes.memset(key,0,32)
