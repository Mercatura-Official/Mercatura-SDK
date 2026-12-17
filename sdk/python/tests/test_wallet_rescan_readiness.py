# SPDX-License-Identifier: MIT
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
from mercatura.errors import FinancialSafetyError,ValidationError
from mercatura.network import network_parameters
from mercatura.rpc import Endpoint
from mercatura.transactions import SubmissionJournal,WalletReadiness
from mercatura.wallet import WalletClient


class RPC:
    endpoint=Endpoint(network_parameters('regtest'),wallet='restored')
    tip='1'*64
    mutations=0
    pending=True
    def call(self,method,params=None):
        if method=='getblockchaininfo':return dict(blocks=1,bestblockhash=self.tip)
        if method=='getwalletinfo':return dict(pq_group_catchup_pending=self.pending)
        if method=='getbestblockhash':return self.tip
        raise AssertionError(method)
    def _controlled_call(self,method,params):
        self.mutations+=1
        assert method=='rescanblockchain'
        return dict(start_height=0,stop_height=1)


class RescanReadinessTests(unittest.TestCase):
    def test_scheduled_catchup_waits_using_reads_without_repeating_mutation(self):
        with tempfile.TemporaryDirectory() as d,SubmissionJournal(Path(d)/'journal') as journal:
            rpc=RPC();wallet=WalletClient(rpc,journal)
            pending=WalletReadiness(False,('accounting_incomplete','pq_group_catchup_pending','recovery_incomplete'),rpc.tip)
            ready=WalletReadiness(True,(),rpc.tip)
            with patch('mercatura.wallet.WalletReadiness.evaluate',side_effect=(pending,ready)),patch('mercatura.wallet.time.sleep') as sleep:
                result=wallet.rescan(operation_id='scan',authorize=True)
            self.assertEqual(result['stop_height'],1);self.assertEqual(rpc.mutations,1)
            self.assertEqual(sleep.call_count,1);self.assertEqual(journal.evidence('scan')['state'],'COMPLETED')

    def test_timeout_keeps_original_ambiguity_and_forbids_retry(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'journal';rpc=RPC()
            with SubmissionJournal(path) as journal:
                wallet=WalletClient(rpc,journal)
                with patch('mercatura.wallet.WalletReadiness.evaluate',return_value=WalletReadiness(False,('pq_group_catchup_pending',),rpc.tip)):
                    with self.assertRaises(FinancialSafetyError):wallet.rescan(operation_id='scan',authorize=True,readiness_timeout=0)
                self.assertEqual(journal.evidence('scan')['state'],'AMBIGUOUS')
            with SubmissionJournal(path) as journal:
                with self.assertRaises(FinancialSafetyError):WalletClient(rpc,journal).rescan(operation_id='retry',authorize=True)
            self.assertEqual(rpc.mutations,1)

    def test_other_readiness_failures_do_not_wait_or_complete(self):
        for reasons,pending in [(('recovery_error',),True),(('pq_group_catchup_pending',),False),(('missing_evidence',),True)]:
            with self.subTest(reasons=reasons),tempfile.TemporaryDirectory() as d,SubmissionJournal(Path(d)/'journal') as journal:
                rpc=RPC();rpc.pending=pending
                with patch('mercatura.wallet.WalletReadiness.evaluate',return_value=WalletReadiness(False,reasons,rpc.tip)),patch('mercatura.wallet.time.sleep') as sleep:
                    with self.assertRaises(FinancialSafetyError):WalletClient(rpc,journal).rescan(operation_id='scan',authorize=True)
                sleep.assert_not_called();self.assertEqual(journal.evidence('scan')['state'],'AMBIGUOUS')

    def test_chain_change_during_catchup_remains_ambiguous(self):
        with tempfile.TemporaryDirectory() as d,SubmissionJournal(Path(d)/'journal') as journal:
            rpc=RPC();wallet=WalletClient(rpc,journal)
            def changed(*args):
                rpc.tip='2'*64
                return WalletReadiness(False,('pq_group_catchup_pending',),'1'*64)
            with patch('mercatura.wallet.WalletReadiness.evaluate',side_effect=changed),patch('mercatura.wallet.time.sleep'):
                with self.assertRaises(FinancialSafetyError):wallet.rescan(operation_id='scan',authorize=True)
            self.assertEqual(journal.evidence('scan')['state'],'AMBIGUOUS');self.assertEqual(rpc.mutations,1)

    def test_read_failure_after_rescan_remains_ambiguous(self):
        with tempfile.TemporaryDirectory() as d,SubmissionJournal(Path(d)/'journal') as journal:
            rpc=RPC()
            with patch.object(rpc,'call',side_effect=OSError('synthetic read failure')):
                with self.assertRaises(FinancialSafetyError):WalletClient(rpc,journal).rescan(operation_id='scan',authorize=True)
            self.assertEqual(journal.evidence('scan')['state'],'AMBIGUOUS');self.assertEqual(rpc.mutations,1)

    def test_budget_rejected_before_rpc(self):
        with tempfile.TemporaryDirectory() as d,SubmissionJournal(Path(d)/'journal') as journal:
            rpc=RPC()
            for value in (-1,61,True,1.5):
                with self.assertRaises(ValidationError):WalletClient(rpc,journal).rescan(operation_id='scan',authorize=True,readiness_timeout=value)
            self.assertEqual(rpc.mutations,0)


if __name__=='__main__':unittest.main()
