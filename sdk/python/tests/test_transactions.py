# SPDX-License-Identifier: MIT
from decimal import Decimal
from pathlib import Path
import tempfile
import subprocess
import sys
import unittest
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.blockchain.utxo import OutPoint
from mercatura.errors import FinancialSafetyError,TransportError,ExecutionState
from mercatura.network import network_parameters
from mercatura.rpc import Endpoint
from mercatura.transactions import (TransactionClient,SubmissionJournal,TransactionInput,
    TransactionOutput,Transaction,WalletReadiness)
from mercatura.transactions.models import compact,digest,vector


class FakeRPC:
    endpoint=Endpoint(network_parameters('regtest'),wallet='fixture')
    calls=0
    def _controlled_call(self,*args):
        self.calls+=1
        raise TransportError(1005,execution_state=ExecutionState.AMBIGUOUS)


class TransactionTests(unittest.TestCase):
    def test_exact_wire_hash_and_metrics(self):
        script=b'\x52\x20'+bytes(32)
        body=b'\x01'+bytes(32)+(0).to_bytes(4,'little')+b'\x00'+bytes.fromhex('ffffffff')
        body+=b'\x01'+(123).to_bytes(8,'little')+vector(script)
        raw=(b'\x02\x00\x00\x00'+body+bytes(4)).hex()
        txid=digest(bytes.fromhex(raw))
        value=dict(version=2,locktime=0,txid=txid,hash=txid,size=len(raw)//2,vsize=len(raw)//2,weight=len(raw)*2,
            vin=[dict(txid='0'*64,vout=0,sequence=2**32-1,scriptSig=dict(hex=''))],
            vout=[dict(n=0,value=Decimal('1.23'),scriptPubKey=dict(hex=script.hex()))])
        tx=Transaction.from_rpc(value,raw)
        self.assertEqual(tx.outputs[0].amount,Amount(123))
        value['txid']='1'*64
        with self.assertRaises(ValueError):Transaction.from_rpc(value,raw)
        self.assertEqual(compact(253),b'\xfd\xfd\x00')

    def test_draft_authorization_duplicates_and_network(self):
        with tempfile.TemporaryDirectory() as directory,SubmissionJournal(Path(directory)/'journal') as journal:
            rpc=FakeRPC();tx=TransactionClient(rpc,journal)
            address=Address(rpc.endpoint.network,2,bytes(32));out=TransactionOutput(address,Amount(1))
            point=TransactionInput(OutPoint('1'*64,0))
            with self.assertRaises(FinancialSafetyError):tx._draft((point,point),(out,),0,False)
            with self.assertRaises(Exception):tx.construct((point,),(out,out))
            with self.assertRaises(FinancialSafetyError):tx.sign('00',limits=FeeLimits(Amount(1),FeeRate(1,1)),operation_id='sign')
            self.assertEqual(rpc.calls,0)

    def test_durable_ambiguity_blocks_new_operation_after_restart(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'journal'
            with SubmissionJournal(path) as journal:
                rpc=FakeRPC();tx=TransactionClient(rpc,journal)
                with self.assertRaises(TransportError):tx._operation('sendrawtransaction',[], 'payment-1','broadcast',dict(txid='1'*64))
                self.assertEqual(rpc.calls,1)
            with SubmissionJournal(path) as journal:
                self.assertEqual(journal.evidence('payment-1')['state'],'AMBIGUOUS')
                with self.assertRaises(FinancialSafetyError):journal.prepare('payment-2','broadcast',{})

    def test_journal_claim_is_atomic_and_does_not_log_evidence(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'journal'
            with SubmissionJournal(path) as first,SubmissionJournal(path) as second:
                first.prepare('a','sign',dict(raw='sensitive-fixture'))
                with self.assertRaises(FinancialSafetyError):second.prepare('a','sign',{})
                first.record('a','COMPLETED')
                with self.assertRaises(FinancialSafetyError):second.prepare('a','sign',{})
                self.assertNotIn('sensitive-fixture',repr(first))

    def test_post_execution_read_failure_remains_ambiguous(self):
        with tempfile.TemporaryDirectory() as directory,SubmissionJournal(Path(directory)/'journal') as journal:
            rpc=FakeRPC()
            rpc._controlled_call=lambda *args:'submitted'
            tx=TransactionClient(rpc,journal)
            def decode(value):raise TransportError(1005,execution_state=ExecutionState.NOT_SUBMITTED)
            with self.assertRaises(FinancialSafetyError):tx._operation('sendrawtransaction',[], 'a','broadcast',{},decode)
            self.assertEqual(journal.evidence('a')['state'],'AMBIGUOUS')

    def test_missing_readiness_fails_closed(self):
        self.assertFalse(WalletReadiness.evaluate({},{}).ready)
        self.assertFalse(WalletReadiness.evaluate(None,None).ready)

    def test_unresolved_claim_visibility_does_not_release_it(self):
        with tempfile.TemporaryDirectory() as directory,SubmissionJournal(Path(directory)/'journal') as journal:
            self.assertFalse(journal.has_unresolved())
            journal.prepare('uncertain','broadcast',{})
            self.assertTrue(journal.has_unresolved())
            with self.assertRaises(FinancialSafetyError):journal.prepare('another','broadcast',{})
            journal.record('uncertain','AMBIGUOUS');self.assertTrue(journal.has_unresolved())

    def test_abrupt_process_exit_preserves_prepared_claim(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'journal'
            result=subprocess.run([sys.executable,'-c',
                "import sys,os;from mercatura.transactions import SubmissionJournal;j=SubmissionJournal(sys.argv[1]);j.prepare('interrupted','broadcast',{'txid':'1'*64});os._exit(17)",str(path)],capture_output=True,timeout=20)
            self.assertEqual(result.returncode,17)
            with SubmissionJournal(path) as journal:
                self.assertEqual(journal.evidence('interrupted')['state'],'PREPARED')
                with self.assertRaises(FinancialSafetyError):journal.prepare('new-payment','broadcast',{})


if __name__=='__main__':unittest.main()
