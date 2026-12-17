# SPDX-License-Identifier: MIT
"""Local transfer bookkeeping; synthetic transactions are not live Core evidence."""
from pathlib import Path
import tempfile
import unittest
from mercatura.exchange import SQLiteExchangeStore,SourceReconciliation
from mercatura.errors import FinancialSafetyError,ResourceError
from mercatura.exchange.models import canonical
import test_exchange_internal_destinations as fixtures


class InternalAccountingTests(unittest.TestCase):
    def prepare(self,store,*,same_wallet=False):
        address=fixtures.InternalDestinationTests().prepare(store)
        if same_wallet:
            # Synthetic identity fixture explicitly combines the two roles.
            with store._atomic() as db:db.execute('UPDATE ex_wallets SET roles=? WHERE alias=?',(canonical(['deposit','hot']),'hot'))
        store.protect_internal_destination('exchange','hot',address)
        return dict(purpose='CONSOLIDATION',genesis=address.network.genesis_hash,node='node',
            wallet_alias='hot' if same_wallet else 'deposit',target_alias='hot',destination=address.text,
            script=address.script_pub_key.hex(),units=200,maximum_network_fee=100,customer_charge=0)

    def submitted(self,store,approved):
        store.authorize_internal_transfer('exchange','transfer',approved)
        claim=store.claim_withdrawal('exchange','transfer')
        candidates=[dict(txid='c'*64,vout=0,units=300,script='5220'+'01'*32)]
        store.reserve_withdrawal('exchange',claim,candidates,300,1000)
        mapping=[dict(operation_id='transfer',vout=0,units=200,script=approved['script'])]
        for previous,current in (('RESERVED','CONSTRUCTED'),('CONSTRUCTED','FUNDED'),('FUNDED','SIGNED'),('SIGNED','VALIDATED')):
            store.transition_withdrawal('exchange',claim,(previous,),current,raw='synthetic',txid='d'*64,wtxid='e'*64,fee=6,mapping=mapping)
        store.transition_withdrawal('exchange',claim,('VALIDATED',),'SUBMISSION_PREPARED',submission='synthetic-journal-id')
        store.transition_withdrawal('exchange',claim,('SUBMISSION_PREPARED',),'SUBMITTED')
        return claim

    def finish(self,worker):
        for _ in range(20):
            result=worker.advance(maximum_rows=2)
            if result.local_complete:return result
        self.fail('bounded synthetic source accumulation did not complete')

    def test_cross_wallet_transfer_has_separate_receipt_and_no_customer_credit(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            approved=self.prepare(store);claim=self.submitted(store,approved)
            receipt_id=store._internal_receipt_id('exchange','transfer')
            self.assertEqual(store.financial_operation('exchange',receipt_id)['kind'],'INTERNAL_RECEIPT')
            source=SourceReconciliation(store,'exchange','deposit');target=SourceReconciliation(store,'exchange','hot')
            self.assertEqual(self.finish(source).totals['outgoing'],'206')
            self.assertEqual(self.finish(target).totals['incoming'],'0')
            self.assertTrue(store.financial_hold_exists('exchange','deposit'))
            observation=dict(units=200,script=approved['script'],vout=0,status='UNCONFIRMED',confirmations=0,active_chain=False)
            store.observe_internal_receipt('exchange',claim,'d'*64,observation)
            self.assertEqual(self.finish(target).totals['incoming'],'200')
            self.assertFalse(store.financial_hold_exists('exchange','deposit'))
            self.assertIsNotNone(store.financial_operation('exchange','transfer')['receipt'])
            revision=target.state.revision
            store.observe_internal_receipt('exchange',claim,'d'*64,observation)
            self.assertEqual(target.state.revision,revision)
            self.assertEqual(store._db.execute('SELECT count(*) FROM ex_credit_requests').fetchone()[0],1)
            self.assertEqual(store.financial_operation('exchange','credit')['details']['units'],100)
            self.assertEqual(len(store.deposits('exchange','deposit')),1)
            self.assertEqual(store.deposits('exchange','hot'),())

    def test_self_consolidation_changes_expected_assets_only_by_network_fee(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            approved=self.prepare(store,same_wallet=True);self.submitted(store,approved)
            worker=SourceReconciliation(store,'exchange','hot');result=self.finish(worker)
            self.assertEqual((result.totals['incoming'],result.totals['outgoing'],result.totals['network_fees']),('0','6','6'))
            self.assertEqual(result.totals['customer_charges'],'0')
            self.assertIsNone(store.financial_operation('exchange',store._internal_receipt_id('exchange','transfer')))

    def test_atomic_authorization_rollback_and_immutable_approved_terms(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            approved=self.prepare(store)
            with store._atomic() as db:db.execute("CREATE TRIGGER fixture_fail BEFORE INSERT ON ex_financial_ops WHEN NEW.kind='INTERNAL_RECEIPT' BEGIN SELECT RAISE(ABORT,'fixture'); END")
            with self.assertRaises(ResourceError):store.authorize_internal_transfer('exchange','transfer',approved)
            self.assertIsNone(store.financial_operation('exchange','transfer'));self.assertIsNone(store.withdrawal('exchange','transfer'))
            with store._atomic() as db:db.execute('DROP TRIGGER fixture_fail')
            first=store.authorize_internal_transfer('exchange','transfer',approved)
            self.assertEqual(store.authorize_internal_transfer('exchange','transfer',approved),first)
            with self.assertRaises(FinancialSafetyError):store.authorize_internal_transfer('exchange','transfer',dict(approved,units=201))
            with self.assertRaises(FinancialSafetyError):store.authorize_internal_transfer('exchange','credit',approved)

    def test_cancellation_cancels_unused_receipt_but_retains_ownership(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            approved=self.prepare(store);store.authorize_internal_transfer('exchange','transfer',approved)
            claim=store.claim_withdrawal('exchange','transfer');store.cancel_withdrawal('exchange',claim)
            self.assertEqual(store.financial_operation('exchange',store._internal_receipt_id('exchange','transfer'))['state'],'CANCELLED')
            self.assertEqual(store._db.execute('SELECT count(*) FROM ex_internal_anchors').fetchone()[0],1)

    def test_wrong_receipt_amount_or_transaction_cannot_create_incoming_assets(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'db') as store:
            approved=self.prepare(store);claim=self.submitted(store,approved)
            observation=dict(units=200,script=approved['script'],vout=0,status='CONFIRMED',confirmations=1,active_chain=True)
            for txid,value in (('f'*64,observation),('d'*64,dict(observation,units=201)),('d'*64,dict(observation,vout=1))):
                with self.assertRaises(FinancialSafetyError):store.observe_internal_receipt('exchange',claim,txid,value)
            receipt=store.financial_operation('exchange',store._internal_receipt_id('exchange','transfer'))
            self.assertIsNone(receipt['txid']);self.assertIsNone(receipt['receipt'])
            store.recover_submission_claim('exchange',store.withdrawal('exchange','transfer'))
            with self.assertRaises(FinancialSafetyError):store.observe_internal_receipt('exchange',claim,'d'*64,observation)


if __name__=='__main__':unittest.main()
