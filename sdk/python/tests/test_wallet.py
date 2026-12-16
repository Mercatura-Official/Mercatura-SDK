# SPDX-License-Identifier: MIT
from decimal import Decimal
from pathlib import Path
import tempfile
import unittest
from mercatura.amounts import Amount
from mercatura.errors import FinancialSafetyError,ValidationError
from mercatura.network import network_parameters
from mercatura.rpc import Endpoint
from mercatura.transactions import SubmissionJournal
from mercatura.wallet import WalletClient


class RPC:
    endpoint=Endpoint(network_parameters('regtest'),wallet='fixture')
    tip='1'*64
    def call(self,method,params=None):
        if method=='getwalletinfo':return dict(accounting_complete=self.accounting,lastprocessedblock=dict(hash=self.tip))
        if method=='getbalances':return dict(mine=dict(trusted=Decimal('1.25'),untrusted_pending=Decimal('0.10'),immature=Decimal('2.00')),lastprocessedblock=dict(hash=self.tip))
        if method=='getbalance':return Decimal('1.00')
        if method=='getbestblockhash':return self.tip
        if method=='listtransactions':return [dict(txid=self.tip,amount=Decimal('-1.01'),confirmations=-1,category='send')]
        raise AssertionError('unexpected call')
    def _controlled_call(self,method,params):self.params=params;return None


class WalletTests(unittest.TestCase):
    def test_unavailable_is_not_zero_and_trusted_is_not_confirmed(self):
        with tempfile.TemporaryDirectory() as d,SubmissionJournal(Path(d)/'journal') as journal:
            rpc=RPC();wallet=WalletClient(rpc,journal);rpc.accounting=False
            self.assertIsNone(wallet.balances().confirmed)
            rpc.accounting=True;balances=wallet.balances()
            self.assertEqual(balances.confirmed,Amount(100));self.assertEqual(balances.trusted,Amount(125))
            self.assertEqual(balances.immature,Amount(200))

    def test_explicit_authorization_and_secret_excluded_from_evidence(self):
        with tempfile.TemporaryDirectory() as d,SubmissionJournal(Path(d)/'journal') as journal:
            wallet=WalletClient(RPC(),journal)
            with self.assertRaises(FinancialSafetyError):wallet.unlock('fixture-secret',seconds=1,operation_id='no')
            wallet.unlock('fixture-secret',seconds=1,operation_id='yes',authorize=True)
            self.assertNotIn('fixture-secret',str(journal.evidence('yes')))
            with self.assertRaises(ValidationError):wallet.unlock('fixture-secret',seconds=True,operation_id='bad',authorize=True)

    def test_history_preserves_negative_amount_and_conflict(self):
        with tempfile.TemporaryDirectory() as d,SubmissionJournal(Path(d)/'journal') as journal:
            wallet=WalletClient(RPC(),journal);item=wallet.history()[0]
            self.assertEqual(item.amount.units,-101);self.assertEqual(item.confirmations,-1)
            with self.assertRaises(ValidationError):wallet.history(count=1001)

    def test_restore_requires_explicit_issued_range_reconciliation(self):
        with tempfile.TemporaryDirectory() as d,SubmissionJournal(Path(d)/'journal') as journal:
            rpc=RPC();rpc.endpoint=Endpoint(network_parameters('regtest'));wallet=WalletClient(rpc,journal)
            with self.assertRaises(FinancialSafetyError):wallet.restore('restored','/fixture/backup',operation_id='r',authorize=True)
            with self.assertRaises(ValidationError):wallet.create('../escape',operation_id='c',authorize=True)

    def test_restore_gate_survives_restart_and_blocks_financial_mutation(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'journal'
            rpc=RPC();rpc.endpoint=Endpoint(network_parameters('regtest'))
            with SubmissionJournal(path) as journal:
                wallet=WalletClient(rpc,journal)
                wallet.restore('fixture','/fixture/backup',issued_ranges_reconciled=True,operation_id='r',authorize=True)
            with SubmissionJournal(path) as journal:
                rpc.endpoint=Endpoint(network_parameters('regtest'),wallet='fixture');wallet=WalletClient(rpc,journal)
                self.assertFalse(wallet.balances().available)
                self.assertFalse(wallet.readiness().ready)
                with self.assertRaises(FinancialSafetyError):journal.prepare('payment','broadcast',dict(scope=wallet._operations._scope()))
                wallet.unlock('fixture-secret',seconds=1,operation_id='u',authorize=True)


if __name__=='__main__':unittest.main()
