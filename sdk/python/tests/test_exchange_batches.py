# SPDX-License-Identifier: MIT
from dataclasses import replace
import hashlib
from pathlib import Path
import sqlite3
import tempfile
import unittest
from types import SimpleNamespace
import test_exchange_accounting as helpers
from mercatura.exchange import SQLiteExchangeStore,BatchPolicy,proportional_allocation
from mercatura.exchange import BatchWithdrawalService
from mercatura.exchange.models import canonical,network_scope
from mercatura.amounts import Amount
from mercatura.addresses import Address
from mercatura.network import network_parameters
from mercatura.errors import FinancialSafetyError,ResourceError,ValidationError


class ExchangeBatchTests(unittest.TestCase):
    def test_disabled_batching_and_individual_fee_caps_fail_closed(self):
        from mercatura.exchange import ExchangePolicy
        from mercatura.exchange.withdrawals import WithdrawalService
        disabled=object.__new__(BatchWithdrawalService)
        disabled.exchange=SimpleNamespace(policy=ExchangePolicy())
        with self.assertRaises(FinancialSafetyError):disabled.authorize_batch('batch',(),fee_limits=None,authorize=True)
        validator=object.__new__(WithdrawalService)
        row=dict(approved=dict(members=[dict(operation_id='a',units=1,maximum_network_fee=0),dict(operation_id='b',units=1,maximum_network_fee=3)]))
        with self.assertRaises(FinancialSafetyError):validator._check_fee_shares(row,Amount(1))

    def test_public_preview_honors_window_and_deterministic_chunk_size(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            details,approved,digests=self.prepare(store)
            for operation in digests:store.enqueue_batch('exchange',operation,0)
            scheduler=object.__new__(BatchWithdrawalService)
            scheduler.store=store;scheduler.instance='exchange';scheduler.accounting=SimpleNamespace(alias='deposit');scheduler.policy=BatchPolicy(maximum_size=500)
            queue=store.queued_batches('exchange','deposit')
            self.assertEqual(scheduler.preview(now=min(q['created'] for q in queue)+59),())
            plans=scheduler.preview(now=max(q['created'] for q in queue)+60,maximum_size=1)
            self.assertEqual(plans,tuple((q['operation_id'],) for q in queue))
            # Persisted wall-clock timestamps can differ from insertion order.
            # Scheduling follows the declared priority/time/identifier policy.
            with store._atomic() as db:
                db.execute("UPDATE ex_batch_queue SET created=200 WHERE operation='withdraw-0'")
                db.execute("UPDATE ex_batch_queue SET created=100 WHERE operation='withdraw-1'")
            self.assertEqual(scheduler.preview(now=260,maximum_size=1),(('withdraw-1',),('withdraw-0',)))

    def prepare(self,store):
        helpers.ExchangeAccountingTests().prepare(store)
        profile=network_parameters('regtest');members=[];digests={}
        for index in range(2):
            operation='withdraw-'+str(index)
            address=Address(profile,2,bytes([1])*32)
            details=dict(genesis=profile.genesis_hash,node='node',wallet_alias='deposit',units=100,destination=address.text,script=address.script_pub_key.hex(),maximum_network_fee=10)
            approved=dict(details,scope=network_scope(profile),change=Address(profile,2,bytes(32)).text,maximum_rate=[10,1],customer_charge=0,policy='fixture')
            store.record_financial_operation('exchange','deposit',operation,'WITHDRAWAL',details)
            store.authorize_withdrawal('exchange',operation,approved)
            digest=hashlib.sha256(canonical(approved).encode()).hexdigest();digests[operation]=digest
            members.append(dict(operation_id=operation,units=100,destination=address.text,script=address.script_pub_key.hex(),maximum_network_fee=10,maximum_rate=[10,1],approval_digest=digest))
        details=dict(genesis=profile.genesis_hash,node='node',wallet_alias='deposit',units=200,maximum_network_fee=20,members=list(digests))
        approved=dict(details,scope=network_scope(profile),change=Address(profile,2,bytes(32)).text,members=members,maximum_rate=[10,1])
        return details,approved,digests

    def test_fee_conservation_fractional_remainder_and_identifier_tie_break(self):
        self.assertEqual({k:v.units for k,v in proportional_allocation(Amount(2),{'c':Amount(1),'b':Amount(1),'a':Amount(1)}).items()},{'a':1,'b':1,'c':0})
        values=proportional_allocation(Amount(7),{'a':Amount(1),'b':Amount(3)})
        self.assertEqual((values['a'].units,values['b'].units),(2,5))
        self.assertEqual(sum(a.units for a in proportional_allocation(Amount(0),{'a':Amount(1)}).values()),0)
        with self.assertRaises(ValidationError):proportional_allocation(Amount(1),{'a':Amount(0)})

    def test_atomic_membership_prevents_individual_execution_and_rebatch(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            details,approved,digests=self.prepare(store)
            store.create_batch('exchange','batch','deposit',details,approved,digests)
            self.assertEqual(len(store.verify_batch_membership('exchange','batch',approved)),2)
            for operation in digests:
                with self.assertRaises(FinancialSafetyError):store.claim_withdrawal('exchange',operation)
            with self.assertRaises(FinancialSafetyError):store.create_batch('exchange','other','deposit',details,approved,digests)
            self.assertIsNone(store.withdrawal('exchange','other'))

    def test_attachment_failure_rolls_back_container_and_all_members(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            details,approved,digests=self.prepare(store)
            with store._atomic() as db:db.execute("CREATE TRIGGER fixture_fail BEFORE INSERT ON ex_batch_members WHEN NEW.operation='withdraw-1' BEGIN SELECT RAISE(ABORT,'fixture'); END")
            with self.assertRaises(ResourceError):store.create_batch('exchange','batch','deposit',details,approved,digests)
            self.assertIsNone(store.withdrawal('exchange','batch'))
            self.assertTrue(all(store.withdrawal('exchange',op)['state']=='AUTHORIZED' for op in digests))

    def test_shared_submission_maps_individual_amounts_and_exact_fees_once(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            details,approved,digests=self.prepare(store)
            store.create_batch('exchange','batch','deposit',details,approved,digests)
            claim=store.claim_withdrawal('exchange','batch')
            store.reserve_withdrawal('exchange',claim,[dict(txid='c'*64,vout=0,units=300,script='5220'+'00'*32)],220,1000)
            mapping=[dict(operation_id=op,vout=i,units=100,script=approved['members'][i]['script']) for i,op in enumerate(digests)]
            for previous,current in (('RESERVED','CONSTRUCTED'),('CONSTRUCTED','FUNDED'),('FUNDED','SIGNED'),('SIGNED','VALIDATED'),('VALIDATED','SUBMISSION_PREPARED'),('SUBMISSION_PREPARED','SUBMITTED')):
                store.transition_withdrawal('exchange',claim,(previous,),current,raw='fixture',fee=3,mapping=mapping,txid='e'*64,wtxid='f'*64,submission='broadcast')
            operations=[op for op in store.financial_operations('exchange','deposit') if op['kind']=='WITHDRAWAL']
            self.assertEqual(sum(op['network_fee'] for op in operations),3)
            self.assertEqual(sum(op['details']['units'] for op in operations),200)
            self.assertEqual({store.withdrawal('exchange',op)['mapping'][0]['vout'] for op in digests},{0,1})
            store.hold_withdrawal('exchange',claim)
            self.assertTrue(all(store.withdrawal('exchange',op)['state']=='RECONCILIATION_REQUIRED' for op in digests))
            with self.assertRaises(FinancialSafetyError):store.cancel_withdrawal('exchange',claim)

    def test_known_pre_send_batch_cancellation_preserves_approvals_and_releases_members(self):
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            details,approved,digests=self.prepare(store)
            store.create_batch('exchange','batch','deposit',details,approved,digests)
            claim=store.claim_withdrawal('exchange','batch');store.cancel_withdrawal('exchange',claim)
            self.assertEqual(store.withdrawal('exchange','batch')['approved']['members'],approved['members'])
            self.assertTrue(all(store.withdrawal('exchange',op)['state']=='AUTHORIZED' for op in digests))

    def test_policy_bounds_queue_scheduling_and_version_seven_migration(self):
        self.assertEqual(BatchPolicy().maximum_weight,400000)
        with self.assertRaises(ValidationError):BatchPolicy(maximum_size=501)
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/'exchange'
            with SQLiteExchangeStore(path) as store:
                details,approved,digests=self.prepare(store)
                store.bind_batch_policy('exchange',dict(interval=60))
                with self.assertRaises(FinancialSafetyError):store.bind_batch_policy('exchange',dict(interval=30))
                for operation in digests:store.enqueue_batch('exchange',operation,1 if operation.endswith('1') else 0)
                self.assertEqual(store.queued_batches('exchange','deposit')[0]['operation_id'],'withdraw-1')
            with sqlite3.connect(path) as db:
                for statement in reversed(SQLiteExchangeStore._schema[len(SQLiteExchangeStore._schema_v7):]):db.execute('DROP TABLE '+statement.split()[2])
                db.execute('PRAGMA user_version=7')
            with SQLiteExchangeStore(path) as store:self.assertEqual(store.withdrawal('exchange','withdraw-0')['state'],'AUTHORIZED')

    def test_separate_byte_weight_limits_and_audited_policy_revision(self):
        from dataclasses import asdict
        from mercatura.transactions.models import MAX_RAW_BYTES
        self.assertEqual(BatchPolicy().maximum_serialized_bytes,400000)
        self.assertEqual(BatchPolicy(maximum_serialized_bytes=MAX_RAW_BYTES).maximum_weight,400000)
        with self.assertRaises(ValidationError):BatchPolicy(maximum_weight=400001)
        with tempfile.TemporaryDirectory() as d,SQLiteExchangeStore(Path(d)/'exchange') as store:
            details,approved,digests=self.prepare(store)
            old=asdict(BatchPolicy(maximum_serialized_bytes=100000));legacy=dict(old);legacy.pop('maximum_weight')
            store.bind_batch_policy('exchange',legacy);store.bind_batch_policy('exchange',old)
            expanded=asdict(BatchPolicy())
            store.revise_batch_policy('exchange','node','revision',old,expanded)
            store.revise_batch_policy('exchange','node','revision',expanded,expanded)
            self.assertEqual(store.operation('exchange','revision').state,'COMPLETED')
            with self.assertRaises(FinancialSafetyError):store.bind_batch_policy('exchange',old)
            store.create_batch('exchange','batch','deposit',details,approved,digests)
            with self.assertRaises(FinancialSafetyError):store.revise_batch_policy('exchange','node','unsafe-revision',expanded,old)

    def test_final_resource_checks_distinguish_bytes_from_weight(self):
        from unittest.mock import patch
        checker=object.__new__(BatchWithdrawalService);checker.policy=BatchPolicy();checker.instance='exchange'
        checker.store=SimpleNamespace(batch_selection=lambda *args:None,record_batch_selection=lambda *args:None)
        row=dict(operation_id='batch',inputs=[],fee=1)
        with patch('mercatura.exchange.batches.measure_authorization',return_value=dict(serialized_bytes=150000,verification_cost=4)):
            checker._signed_limits(row,SimpleNamespace(metrics=SimpleNamespace(weight=200000)))
            with self.assertRaises(ResourceError):checker._signed_limits(row,SimpleNamespace(metrics=SimpleNamespace(weight=400001)))
            checker.policy=BatchPolicy(maximum_serialized_bytes=100000)
            with self.assertRaises(ResourceError):checker._signed_limits(row,SimpleNamespace(metrics=SimpleNamespace(weight=200000)))


if __name__=='__main__':unittest.main()
