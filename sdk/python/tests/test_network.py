# SPDX-License-Identifier: MIT
import dataclasses
import json
from pathlib import Path
import subprocess
import sys
import unittest

from mercatura.network import Network, NetworkParameters, PROTOCOL, network_parameters

ROOT = Path(__file__).resolve().parents[3]


class NetworkTests(unittest.TestCase):
    def test_reference_parity(self):
        source = json.loads((ROOT/'specifications/PROTOCOL_CONSTANTS.json').read_text())
        self.assertEqual(PROTOCOL, source)
        subprocess.run([sys.executable, str(ROOT/'scripts/sdk_protocol_generate.py'), '--check'], check=True)

    def test_default_identities(self):
        for network in Network:
            p = network_parameters(network)
            p.verify_identity(p.rpc_chain, p.genesis_hash, signet_challenge=p.expected_signet_challenge)
            self.assertEqual(p.genesis_bytes[::-1].hex(), p.genesis_hash)
            with self.assertRaises(ValueError): p.verify_identity('unknown', p.genesis_hash)
            with self.assertRaises(ValueError): p.verify_identity(p.rpc_chain, '0'*64)
        self.assertEqual(network_parameters('testnet').defaults['bech32_hrp'], network_parameters('signet').defaults['bech32_hrp'])
        with self.assertRaises(ValueError): network_parameters('tmca')
        with self.assertRaises(TypeError): network_parameters()

    def test_immutable(self):
        p = network_parameters('mainnet')
        with self.assertRaises(dataclasses.FrozenInstanceError): p.genesis_hash = '0'*64
        with self.assertRaises(TypeError): p.defaults['rpc_port'] = 1
        with self.assertRaises(TypeError): PROTOCOL['consensus']['difficulty']['lookback_blocks'] = 1

    def test_capacity(self):
        for network in Network:
            p = network_parameters(network)
            self.assertEqual(p.capacity_bytes(0), p.defaults['initial_capacity_bytes'])
            for n in range(1, 12):
                boundary = n * 1051200
                initial = 1048576 if network == Network.SIGNET else 4194304
                self.assertEqual(p.capacity_bytes(boundary), min(initial << n, 1073741824))
                self.assertEqual(p.capacity_bytes(boundary-1), min(initial << (n-1), 1073741824))
            self.assertEqual(p.capacity_bytes(2**63-1), 1073741824)
        p = network_parameters('testnet')
        self.assertEqual(p.capacity_bytes(7999), 1048576)
        self.assertEqual(p.capacity_bytes(8000), 4194304)

    def test_activation_boundaries(self):
        for network in Network:
            p = network_parameters(network)
            for feature in ('mercahash_v2', 'mercaweave', 'witness_resource'):
                at = getattr(p, feature+'_height')
                if at is None: self.assertFalse(p.activation(feature, 2**63-1))
                else:
                    self.assertTrue(p.activation(feature, at))
                    if at: self.assertFalse(p.activation(feature, at-1))
            for invalid in (-1, True, 1.0, 2**63):
                with self.assertRaises(ValueError): p.capacity_bytes(invalid)
                with self.assertRaises(ValueError): p.activation('mercaweave', invalid)

    def test_custom_regtest(self):
        p = network_parameters('regtest')
        for key in ('mercahash_v2', 'mining_stress'):
            q = dataclasses.replace(p, genesis_hash=p.defaults['alternative_genesis'][key], mercahash_v2_height=0, mercaweave_height=10)
            self.assertTrue(q.activation('mercahash_v2', 0))
            self.assertTrue(q.activation('mercaweave', 10))
        with self.assertRaises(ValueError): dataclasses.replace(p, mercahash_v2_height=0)
        with self.assertRaises(ValueError): dataclasses.replace(p, genesis_hash='0'*64)
        with self.assertRaises(ValueError): dataclasses.replace(p, witness_resource_height=0)
        with self.assertRaises(ValueError): dataclasses.replace(p, mercaweave_height=2**31-1)

    def test_custom_signet(self):
        p = dataclasses.replace(network_parameters('signet'), signet_challenge=b'\x51')
        with self.assertRaises(ValueError): p.verify_identity(p.rpc_chain, p.genesis_hash)
        p.verify_identity(p.rpc_chain, p.genesis_hash, signet_challenge=b'\x51')
        import hashlib
        self.assertEqual(p.message_start, hashlib.sha256(hashlib.sha256(b'\x01\x51').digest()).digest()[:4])
        with self.assertRaises(ValueError): dataclasses.replace(network_parameters('mainnet'), signet_challenge=b'\x51')
        with self.assertRaises(ValueError): dataclasses.replace(network_parameters('testnet'), mercaweave_height=0)

    def test_pinned_version_evidence(self):
        from mercatura.network import PROTOCOL_VERSION, CURRENT_TRANSACTION_VERSION
        core = ROOT.parent/'mercatura'
        ref = PROTOCOL['core_reference']['commit']
        protocol = subprocess.check_output(['git', '-C', str(core), 'show', ref+':src/node/protocol_version.h'], text=True)
        transaction = subprocess.check_output(['git', '-C', str(core), 'show', ref+':src/primitives/transaction.h'], text=True)
        self.assertIn('PROTOCOL_VERSION = '+str(PROTOCOL_VERSION)+';', protocol)
        self.assertIn('CURRENT_VERSION{'+str(CURRENT_TRANSACTION_VERSION)+'}', transaction)

    def test_default_signet_rejects_custom_challenge(self):
        profile=network_parameters('signet')
        with self.assertRaises(ValueError):
            profile.verify_identity(profile.rpc_chain,profile.genesis_hash,signet_challenge=b'\x51')

    def test_default_challenge_source_and_strict_evidence(self):
        import re
        p=network_parameters('signet')
        ref=PROTOCOL['core_reference']['commit']
        source=subprocess.check_output(['git','-C',str(ROOT.parent/'mercatura'),'show',ref+':src/kernel/chainparams.cpp'],text=True)
        section=source[source.index('class SigNetParams'):source.index('class CRegTestParams')]
        expected=bytes.fromhex(re.search(r'bin = "([0-9a-f]+)"_hex_v_u8;',section).group(1))
        self.assertEqual(p.expected_signet_challenge,expected)
        p.verify_identity(p.rpc_chain,p.genesis_hash,signet_challenge=expected)
        self.assertEqual(p.message_start,bytes.fromhex('cefa22d1'))
        for invalid in (None,b'',b'\x51','51',bytearray(expected)):
            with self.assertRaises(ValueError):p.verify_identity(p.rpc_chain,p.genesis_hash,signet_challenge=invalid)
        custom=dataclasses.replace(p,signet_challenge=b'\x51')
        custom.verify_identity(custom.rpc_chain,custom.genesis_hash,signet_challenge=b'\x51')
        with self.assertRaises(ValueError):custom.verify_identity(custom.rpc_chain,custom.genesis_hash,signet_challenge=expected)
