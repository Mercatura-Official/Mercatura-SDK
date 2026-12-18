# SPDX-License-Identifier: MIT
import unittest
import base64
from dataclasses import replace
from mercatura.amounts import Amount
from mercatura.addresses import Address
from mercatura.network import network_parameters
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionInput,TransactionOutput,vector
from mercatura.transactions.independent import construct_standard
from mercatura.transactions.psbt import StandardPSBT,PUBLIC_KEY,SIGNATURE
from mercatura.wallet.psbt import prepare_psbt
from mercatura.errors import MercaturaError
from test_wallet_sync import raw_transaction


class PSBTCodecTests(unittest.TestCase):
    def setUp(self):
        self.net=network_parameters('regtest');self.address=Address(self.net,2,bytes(32));self.previous=raw_transaction(OutPoint('f'*64,0),[(2000,self.address.script_pub_key)],42)
        self.unsigned=bytes.fromhex(construct_standard(self.net,(TransactionInput(OutPoint(self.previous.txid.value,0)),),(TransactionOutput(self.address,Amount(1990)),)).transaction.raw)
        self.psbt=prepare_psbt(self.unsigned,(bytes.fromhex(self.previous.raw),))
    def test_prepare_parse_roundtrip_full_previous_evidence(self):
        parsed=StandardPSBT.parse(self.psbt.encode());self.assertEqual(parsed,self.psbt);self.assertEqual(parsed.previous_outputs()[0].amount,Amount(2000))
    def test_unknown_fields_preserved_and_merge_conflict_preflight(self):
        extended=StandardPSBT(self.psbt.global_map+((b'\xfc\x04Test\x01',b'public'),),self.psbt.input_maps,self.psbt.output_maps)
        merged=self.psbt.merge(extended);self.assertEqual(dict(StandardPSBT.parse(merged.encode()).global_map)[b'\xfc\x04Test\x01'],b'public')
        other=replace(extended,global_map=self.psbt.global_map+((b'\xfc\x04Test\x01',b'changed'),))
        with self.assertRaises(MercaturaError):extended.merge(other)
        self.assertEqual(dict(extended.global_map)[b'\xfc\x04Test\x01'],b'public')
    def test_duplicate_key_noncanonical_and_trailing_data_rejected(self):
        raw=base64.b64decode(self.psbt.encode())
        for value in (raw+b'\0',b'psbt\xff'+vector(b'\0')+vector(self.unsigned)+vector(b'\0')+vector(self.unsigned)+b'\0\0\0',raw[:5]+b'\xfd\x01\x00'+raw[6:]):
            with self.assertRaises(MercaturaError):StandardPSBT.parse(value)
        with self.assertRaises(MercaturaError):StandardPSBT.parse(self.psbt.encode()+'\n')
    def test_recognized_dimensions_keydata_and_sighash(self):
        for key,value in ((PUBLIC_KEY,b'x'),(SIGNATURE,b'x'),(PUBLIC_KEY+b'\0',bytes(1952)),(b'\x03',b'\x01\0\0\0'),(b'\x02'+bytes(33),bytes(64)),(b'\x07',b'x')):
            with self.assertRaises(MercaturaError):StandardPSBT(self.psbt.global_map,(self.psbt.input_maps[0]+((key,value),),),self.psbt.output_maps)
    def test_direct_construction_bounds_and_map_count(self):
        with self.assertRaises(MercaturaError):StandardPSBT(self.psbt.global_map,(),self.psbt.output_maps)
        with self.assertRaises(MercaturaError):StandardPSBT(self.psbt.global_map+((b'\xff',b'bad'),),self.psbt.input_maps,self.psbt.output_maps)
        with self.assertRaises(MercaturaError):StandardPSBT(self.psbt.global_map+((b'\x50',bytes(8388608)),),self.psbt.input_maps,self.psbt.output_maps)
    def test_wrong_full_previous_hash_and_conflicting_witness_utxo(self):
        bad=StandardPSBT(self.psbt.global_map,(((b'\0',bytes.fromhex(self.previous.raw)[:-1]+b'\x01'),),),self.psbt.output_maps)
        with self.assertRaises(MercaturaError):bad.previous_outputs()
        conflicting=StandardPSBT(self.psbt.global_map,(self.psbt.input_maps[0]+((b'\x01',(2001).to_bytes(8,'little')+vector(self.address.script_pub_key)),),),self.psbt.output_maps)
        with self.assertRaises(MercaturaError):conflicting.previous_outputs()

    def test_core_nonwitness_normalization_preserves_same_previous_identity(self):
        from mercatura.transactions.wire import serialize_transaction
        witness_raw=serialize_transaction(self.previous,witnesses=((bytes(32),),))
        with_witness=StandardPSBT(self.psbt.global_map,(((b'\0',witness_raw),),),self.psbt.output_maps)
        merged=with_witness.merge(self.psbt)
        self.assertEqual(merged.previous_outputs(),self.psbt.previous_outputs())
        self.assertEqual(dict(merged.input_maps[0])[b'\0'],bytes.fromhex(self.previous.raw))
