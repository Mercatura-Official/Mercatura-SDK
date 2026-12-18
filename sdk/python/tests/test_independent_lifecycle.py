# SPDX-License-Identifier: MIT
import os
import pickle
import unittest
import uuid
from concurrent.futures import ThreadPoolExecutor
from mercatura.network import network_parameters
from mercatura.errors import ValidationError,CompatibilityError
from mercatura.wallet.independent import WalletKind,WalletIdentity,WalletSession


class IndependentLifecycleTests(unittest.TestCase):
    def test_public_roles_no_native_required(self):
        for kind in [WalletKind.WATCH_ONLY,WalletKind.RPC_BACKED]:
            with WalletSession.create(kind,network_parameters('regtest')) as wallet:
                self.assertFalse(wallet.readiness.private_key_loaded)
                self.assertFalse(wallet.readiness.financial_ready)
                self.assertFalse(wallet.readiness.can_sign_transaction)
                with self.assertRaises(TypeError):pickle.dumps(wallet)
            self.assertTrue(wallet.readiness.closed)

    def test_private_and_offline_native_cleanup(self):
        from mercatura.crypto import NativeLibrary
        native=NativeLibrary(os.environ['SDK5_NATIVE_LIBRARY'])
        for kind in [WalletKind.PRIVATE,WalletKind.OFFLINE_SIGNER]:
            with WalletSession.create(kind,network_parameters('regtest'),native=native) as wallet:
                identity=wallet.identity;self.assertTrue(wallet.readiness.private_key_loaded)
                self.assertFalse(wallet.readiness.can_sign_transaction)
                self.assertFalse(wallet.readiness.financial_ready)
            with WalletSession(identity) as locked:self.assertFalse(locked.readiness.private_key_loaded)
            wallet.close()
            with self.assertRaises(ValidationError):wallet.require_context(identity,identity.network)

    def test_wrong_identity_and_network(self):
        network=network_parameters('regtest')
        with WalletSession.create(WalletKind.WATCH_ONLY,network) as first,WalletSession.create(WalletKind.WATCH_ONLY,network) as second:
            self.assertNotEqual(first.identity.wallet_id,second.identity.wallet_id)
            with self.assertRaises(ValidationError):first.require_context(second.identity,network)
            with self.assertRaises(CompatibilityError):first.require_context(first.identity,network_parameters('mainnet'))

    def test_watch_only_rejects_master_and_wrong_root_rejected(self):
        from mercatura.crypto import NativeLibrary
        native=NativeLibrary(os.environ['SDK5_NATIVE_LIBRARY']);network=network_parameters('regtest')
        with native.master_seed() as master:
            identity=WalletIdentity(str(uuid.uuid4()),WalletKind.WATCH_ONLY,network)
            with self.assertRaises(ValidationError):WalletSession(identity,master=master)
            self.assertIs(type(master.memory_locked),bool)
            wrong=WalletIdentity(str(uuid.uuid4()),WalletKind.PRIVATE,network,'0'*64)
            with self.assertRaises(ValidationError):WalletSession(wrong,master=master)
            self.assertIs(type(master.memory_locked),bool)

    def test_successful_open_transfers_seed_cleanup(self):
        from mercatura.crypto import NativeLibrary
        native=NativeLibrary(os.environ['SDK5_NATIVE_LIBRARY']);network=network_parameters('regtest');master=native.master_seed()
        secret,public=master.derive_standard(network.genesis_bytes,0,0,0)
        with secret,public:commitment=public.standard_commitment().hex()
        wallet=WalletSession(WalletIdentity(str(uuid.uuid4()),WalletKind.PRIVATE,network,commitment),master=master)
        with ThreadPoolExecutor(max_workers=8) as workers:list(workers.map(lambda _:wallet.close(),range(16)))
        with self.assertRaises(ValidationError):_ = master.memory_locked

    def test_invalid_id_kind_and_configuration(self):
        network=network_parameters('regtest')
        for value in ['bad',str(uuid.uuid1()),None]:
            with self.assertRaises(ValidationError):WalletIdentity(value,WalletKind.WATCH_ONLY,network)
        with self.assertRaises(ValidationError):WalletSession.create('PRIVATE',network)
        with self.assertRaises(CompatibilityError):WalletSession.create(WalletKind.PRIVATE,network)
        with self.assertRaises(ValidationError):WalletSession.create(WalletKind.WATCH_ONLY,network,require_lock=True)
