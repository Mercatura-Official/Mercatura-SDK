# SPDX-License-Identifier: MIT
"""An unchanged, freshly verified original can reconcile a later accounting epoch."""
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import Mock
import tempfile
import unittest
import test_exchange_withdrawals as fixture
from mercatura.exchange import SQLiteExchangeStore,WithdrawalService
from mercatura.exchange.models import OperationClaim
from mercatura.errors import MercaturaError
from mercatura.transactions import TransactionState


class WithdrawalObservationTests(unittest.TestCase):
    def setUp(self):
        self.directory=tempfile.TemporaryDirectory();self.addCleanup(self.directory.cleanup)
        self.store=SQLiteExchangeStore(Path(self.directory.name)/'store');self.addCleanup(self.store.close)
        helper=fixture.ExchangeWithdrawalTests();helper.prepare(self.store)
        self.claim=self.store.claim_withdrawal('exchange','withdraw')
        self.store.reserve_withdrawal('exchange',self.claim,helper.candidates(),200,400)
        for before,after in (('RESERVED','CONSTRUCTED'),('CONSTRUCTED','FUNDED'),('FUNDED','SIGNED'),('SIGNED','VALIDATED'),('VALIDATED','SUBMISSION_PREPARED'),('SUBMISSION_PREPARED','SUBMITTED')):
            self.store.transition_withdrawal('exchange',self.claim,(before,),after,raw='original-test-artifact',txid='e'*64,wtxid='f'*64,fee=6,submission='original-journal')
    def hold(self):self.store.record_accounting_report('exchange','deposit',dict(status='RECONCILIATION_REQUIRED',reasons=['test_epoch']))

    def test_unchanged_submitted_original_refreshes_epoch_without_releasing_inputs(self):
        before=self.store.withdrawal('exchange','withdraw');self.hold()
        self.assertTrue(self.store.financial_hold_exists('exchange','deposit'))
        history=self.store._db.execute('SELECT count(*) FROM ex_withdrawal_history').fetchone()[0]
        self.store.confirm_withdrawal_observation('exchange',self.claim,'SUBMITTED')
        self.assertFalse(self.store.financial_hold_exists('exchange','deposit'))
        self.assertEqual(self.store.withdrawal('exchange','withdraw'),before)
        self.assertEqual(self.store._db.execute('SELECT count(*) FROM ex_input_reservations').fetchone()[0],1)
        self.assertEqual(self.store._db.execute('SELECT count(*) FROM ex_withdrawal_history').fetchone()[0],history)

    def test_unchanged_confirmed_original_refreshes_epoch_idempotently(self):
        self.store.transition_withdrawal('exchange',self.claim,('SUBMITTED',),'CONFIRMED');self.hold()
        self.assertEqual(self.store.financial_operations('exchange','deposit')[-1]['state'],'RECONCILIATION_REQUIRED')
        for _ in range(2):self.store.confirm_withdrawal_observation('exchange',self.claim,'CONFIRMED')
        self.assertFalse(self.store.financial_hold_exists('exchange','deposit'))
        self.assertEqual(self.store.withdrawal('exchange','withdraw')['state'],'CONFIRMED')

    def test_wrong_claim_or_unobserved_state_cannot_release_epoch(self):
        self.hold()
        for claim,state in ((OperationClaim('withdraw','0'*32),'SUBMITTED'),(self.claim,'CONFIRMED'),(self.claim,'AUTHORIZED')):
            with self.assertRaises(MercaturaError):self.store.confirm_withdrawal_observation('exchange',claim,state)
            self.assertTrue(self.store.financial_hold_exists('exchange','deposit'))

    def test_engine_same_target_branch_requires_original_journal_and_current_core_evidence(self):
        self.store.transition_withdrawal('exchange',self.claim,('SUBMITTED',),'CONFIRMED');self.hold()
        row=self.store.withdrawal('exchange','withdraw')
        engine=object.__new__(WithdrawalService);engine.store=self.store;engine.instance='exchange'
        engine._row=Mock(return_value=row);engine._verify=Mock()
        engine.accounting=SimpleNamespace(monitor=SimpleNamespace(_accounting=lambda:('tip',10,None)))
        engine.registry=SimpleNamespace(journal=SimpleNamespace(evidence=lambda op:dict(kind='broadcast',evidence=dict(raw=row['raw']))))
        transaction=SimpleNamespace(txid=SimpleNamespace(value=row['txid']),wtxid=SimpleNamespace(value=row['wtxid']))
        def call(method,params=None):
            return {'gettransaction':dict(hex=row['raw'],confirmations=2,blockhash='block'),
                'getblockheader':dict(confirmations=2,height=9),'getblockhash':'block','getbestblockhash':'tip'}[method]
        tx=SimpleNamespace(rpc=SimpleNamespace(call=call),decode=lambda raw:transaction,reconcile=lambda op:TransactionState.CONFIRMED)
        engine._wallet=Mock(return_value=tx)
        self.assertEqual(engine.reconcile(self.claim).state,'CONFIRMED')
        self.assertFalse(self.store.financial_hold_exists('exchange','deposit'))
        engine._verify.assert_called_once()
        self.hold();engine.registry.journal.evidence=lambda op:None
        self.assertEqual(engine.reconcile(self.claim).state,'RECONCILIATION_REQUIRED')
        self.assertTrue(self.store.financial_hold_exists('exchange','deposit'))
