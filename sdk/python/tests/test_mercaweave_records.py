# SPDX-License-Identifier: MIT
"""Real native group ownership/monitoring checks on disposable local keys."""
from dataclasses import replace
import hashlib,os,struct,subprocess,unittest
from mercatura.crypto import NativeLibrary
from mercatura.errors import MercaturaError
from mercatura.network import network_parameters
from mercatura.wallet.group_records import GroupEntry,GroupRecords,MonitoringCertificate,MONITORING_CONTEXT


class GroupRecordsTests(unittest.TestCase):
    def setUp(self):
        self.native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY']);self.network=network_parameters('regtest')
        self.master=self.native.master_seed(bytes(range(32)))
        secret,public=self.master.derive_mercaweave(self.network.genesis_bytes,0,0,0)
        with secret,public:
            self.entries=tuple(GroupEntry(0,0,0,i,public.export(),self.master.address_nonce(self.network.genesis_bytes,0,0,0,i)) for i in range(2))
        records=GroupRecords(self.network,self.entries,bytes(48))
        self.records=replace(records,mac=self.master.group_records_mac(self.network.genesis_bytes,records.metadata))

    def tearDown(self):self.master.close()

    def test_exact_public_container_layout_and_private_ownership(self):
        data=self.records.encode();self.assertEqual(len(data),4095)
        self.assertEqual(data[:20],b'MCAPQGRP'+struct.pack('<III',1,1,1));self.assertEqual(data[20:52],self.network.genesis_bytes)
        self.assertEqual(data[52],2);self.assertEqual(data[53:66],struct.pack('<IBII',0,0,0,0))
        parsed=GroupRecords.parse(data,self.network);self.assertEqual(parsed,self.records)
        parsed.verify_private(self.master);parsed.verify_public(self.native)

    def test_mac_is_not_deterministic_ownership(self):
        forged=GroupRecords(self.network,(replace(self.entries[0],nonce=bytes([5])*32),),bytes(48))
        forged=replace(forged,mac=self.master.group_records_mac(self.network.genesis_bytes,forged.metadata))
        with self.assertRaises(MercaturaError):forged.verify_private(self.master)
        with self.native.master_seed(bytes(32)) as other:
            with self.assertRaises(MercaturaError):self.records.verify_private(other)

    def test_canonical_counts_network_and_record_order(self):
        data=self.records.encode()
        for value in (data[:-1],data+b'0',data[:52]+b'\xfd\x02\x00'+data[53:],b'WRONGMAG'+data[8:]):
            with self.assertRaises(MercaturaError):GroupRecords.parse(value,self.network)
        with self.assertRaises(MercaturaError):GroupRecords.parse(data,network_parameters('testnet'))
        with self.assertRaises(MercaturaError):GroupRecords(self.network,self.entries[::-1],self.records.mac)
        with self.assertRaises(MercaturaError):GroupRecords(self.network,(self.entries[1],),self.records.mac)

    def test_trusted_monitoring_certificate_is_required(self):
        secret,public=self.master.derive_standard(self.network.genesis_bytes,0,1,0)
        with secret,public:
            signature=secret.sign(self.records.serialized,context=MONITORING_CONTEXT)
            certificate=MonitoringCertificate(public.export(),signature);trusted=public.standard_commitment()
            self.assertEqual(MonitoringCertificate.parse(certificate.encode()),certificate)
            certificate.verify(self.records,self.native,trusted_commitment=trusted)
            with self.assertRaises(MercaturaError):certificate.verify(self.records,self.native,trusted_commitment=bytes(32))
            changed=replace(certificate,signature=bytes([signature[0]^1])+signature[1:])
            with self.assertRaises(MercaturaError):changed.verify(self.records,self.native,trusted_commitment=trusted)
            with self.assertRaises(MercaturaError):certificate.verify(replace(self.records,mac=bytes(48)),self.native,trusted_commitment=trusted)

    def test_certificate_grammar_and_resource_configuration(self):
        for value in (bytes(5264),bytes(5265),struct.pack('<I',2)+bytes(5261)):
            with self.assertRaises(MercaturaError):MonitoringCertificate.parse(value)
        with self.assertRaises(MercaturaError):self.records.verify_private(self.master,maximum_groups=0)
        with self.assertRaises(MercaturaError):GroupEntry(0,3,0,0,bytes(1952),bytes(32))
        with self.assertRaises(MercaturaError):GroupEntry(0,0,0,64,bytes(1952),bytes(32))

    def test_pinned_core_actual_serializer_container_parity(self):
        for count in (1,64,253,4096):
            records=GroupRecords(self.network,tuple(GroupEntry(0,0,i//64,i%64,bytes(1952),i.to_bytes(4,'little')+bytes(28)) for i in range(count)),bytes(48))
            expected=subprocess.check_output([os.environ['SDK7_CORE_ORACLE'],'--sdk7-record-container',self.network.genesis_bytes.hex(),str(count)],text=True,timeout=15).strip()
            self.assertEqual(hashlib.sha256(records.encode()).hexdigest(),expected)


if __name__=='__main__':unittest.main()
