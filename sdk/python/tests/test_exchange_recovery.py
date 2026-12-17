# SPDX-License-Identifier: MIT
from pathlib import Path
from types import SimpleNamespace
import json
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import Mock
from mercatura.errors import FinancialSafetyError,ValidationError
from mercatura.exchange import SQLiteExchangeStore,WithdrawalService,RecoveryService
from mercatura.transactions import SubmissionJournal
import test_exchange_withdrawals as fixtures


# Actual abrupt process termination and real SQLite transactions. Remote execution
# in the final two cases is an explicitly simulated IPC marker, not live Core.
CHILD=r'''
import os,sqlite3,sys,json
from pathlib import Path
from types import SimpleNamespace
sys.path.insert(0,sys.argv[1])
import test_exchange_withdrawals as f
from mercatura.exchange import SQLiteExchangeStore
from mercatura.transactions import SubmissionJournal,TransactionClient
from mercatura.rpc import Endpoint
from mercatura.network import network_parameters
root=Path(sys.argv[2]);mode=sys.argv[3]
store=SQLiteExchangeStore(root/'exchange');helper=f.ExchangeWithdrawalTests();helper.prepare(store)
def stop_at(action,table):
 def authorize(code,one,*others):
  if code==action and one==table:os._exit(73)
  return sqlite3.SQLITE_OK
 store._db.set_authorizer(authorize)
if mode.startswith('deposit-'):
 if mode=='deposit-before':stop_at(sqlite3.SQLITE_INSERT,'ex_deposit_events')
 store.recognize_deposit('exchange','deposit','allocation','d'*64,1,101,False,dict(status='UNCONFIRMED',confirmations=0,active_chain=False))
 os._exit(73)
if mode.startswith('ack-'):
 store.subscribe_accounting('exchange','ledger');event=store.accounting_events('exchange','ledger',limit=1)[0]
 (root/'event').write_text(event['event_id'])
 if mode=='ack-before':stop_at(sqlite3.SQLITE_UPDATE,'ex_event_delivery')
 store.acknowledge_accounting('exchange','ledger',event['event_id']);os._exit(73)
claim=store.claim_withdrawal('exchange','withdraw')
(root/'claim').write_text(claim.token)
if mode=='reservation-during':stop_at(sqlite3.SQLITE_INSERT,'ex_input_reservations')
store.reserve_withdrawal('exchange',claim,helper.candidates(),200,400)
for previous,current in (('RESERVED','CONSTRUCTED'),('CONSTRUCTED','FUNDED'),('FUNDED','SIGNED'),('SIGNED','VALIDATED')):
 store.transition_withdrawal('exchange',claim,(previous,),current,raw='00',txid='e'*64,wtxid='f'*64,fee=6)
 if mode==current.lower()+'-after':os._exit(73)
store.transition_withdrawal('exchange',claim,('VALIDATED',),'SUBMISSION_PREPARED',submission='submission')
journal=SubmissionJournal(root/'journal')
class RPC:
 endpoint=Endpoint(network_parameters('regtest'),wallet='wallet')
 def _controlled_call(self,method,params):
  (root/'remote-executed').write_text('one simulated remote execution')
  if mode=='rpc-during':os._exit(73)
  return 'e'*64
client=TransactionClient(RPC(),journal)
evidence=dict(raw='00',txid='e'*64,wtxid='f'*64,outputs=[])
if mode=='evidence-after':
 journal.prepare('submission','broadcast',dict(scope=client._scope(),**evidence));os._exit(73)
client._operation('sendrawtransaction',['00'],'submission','broadcast',evidence)
os._exit(73)
'''


class ExchangeRecoveryTests(unittest.TestCase):
    def test_abrupt_process_termination_at_ten_critical_boundaries(self):
        modes=('deposit-before','deposit-after','ack-before','ack-after','reservation-during',
            'funded-after','signed-after','evidence-after','rpc-during','rpc-success-before-local')
        for mode in modes:
            with self.subTest(boundary=mode),tempfile.TemporaryDirectory() as directory:
                root=Path(directory)
                result=subprocess.run([sys.executable,'-c',CHILD,str(Path(__file__).parent),directory,mode],capture_output=True,text=True,timeout=30)
                self.assertEqual(result.returncode,73,result.stderr)
                with SQLiteExchangeStore(root/'exchange') as store:
                    self.assertEqual(store._db.execute('PRAGMA integrity_check').fetchone()[0],'ok')
                    if mode.startswith('deposit-'):
                        expected=1 if mode=='deposit-before' else 2
                        self.assertEqual(len(store.deposits('exchange','deposit')),expected)
                        # Original customer address identity never changes.
                        self.assertEqual(store.customer_allocation('exchange','opaque')['id'],'allocation')
                    elif mode.startswith('ack-'):
                        event=(root/'event').read_text();pending=store.accounting_events('exchange','ledger',limit=100)
                        self.assertEqual(any(v['event_id']==event for v in pending),mode=='ack-before')
                        store.subscribe_accounting('exchange','independent-audit')
                        audit=store.accounting_events('exchange','independent-audit',limit=100)
                        self.assertTrue(any(v['event_id']==event for v in audit))
                    else:
                        row=store.withdrawal('exchange','withdraw')
                        expected={'reservation-during':'CLAIMED','funded-after':'FUNDED','signed-after':'SIGNED'}.get(mode,'SUBMISSION_PREPARED')
                        self.assertEqual(row['state'],expected)
                        self.assertEqual(store._db.execute('SELECT count(*) FROM ex_input_reservations').fetchone()[0],0 if mode=='reservation-during' else 1)
                        with self.assertRaises(FinancialSafetyError):store.claim_withdrawal('exchange','withdraw')
                        if expected=='SUBMISSION_PREPARED':
                            self.assertTrue(store.financial_hold_exists('exchange','deposit'))
                            self.assertEqual((row['raw'],row['txid'],row['submission']),('00','e'*64,'submission'))
                            with SubmissionJournal(root/'journal') as journal:
                                state='COMPLETED' if mode=='rpc-success-before-local' else 'PREPARED'
                                self.assertEqual(journal.evidence('submission')['state'],state)
                                if state=='PREPARED':
                                    with self.assertRaises(FinancialSafetyError):journal.prepare('replacement','broadcast',{})
                                else:
                                    # A completed RPC does not release the separate local hold.
                                    self.assertTrue(store.financial_hold_exists('exchange','deposit'))
                            self.assertEqual((root/'remote-executed').exists(),mode!='evidence-after')

    def service(self,store):
        service=object.__new__(WithdrawalService);service.store=store;service.instance='exchange'
        service.accounting=SimpleNamespace(alias='deposit');service.registry=SimpleNamespace(journal=SimpleNamespace(has_unresolved=lambda:False))
        return service

    def test_bounded_review_uses_indexed_cursor_and_never_grants_execution(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'exchange') as store:
            fixture=fixtures.ExchangeWithdrawalTests()
            for name in ('a','b','c','d','e'):fixture.prepare(store,name)
            recovery=RecoveryService(self.service(store));seen=[];after=''
            while True:
                page=recovery.review(after=after,maximum_records=2)
                self.assertLessEqual(len(page.records),2);self.assertFalse(page.financially_ready)
                self.assertFalse(page.complete_core_reconciliation)
                seen.extend(row['operation_id'] for row in page.records)
                self.assertNotIn('raw',page.records[0]);self.assertNotIn('owner',page.records[0])
                if page.next_after is None:break
                after=page.next_after
            self.assertEqual(seen,['a','b','c','d','e'])
            plan=store._db.execute('EXPLAIN QUERY PLAN SELECT id FROM ex_financial_ops INDEXED BY ex_financial_wallet WHERE instance=? AND alias=? AND id>? ORDER BY id LIMIT 3',('exchange','deposit','')).fetchall()
            self.assertTrue(any('SEARCH' in row[3] and 'ex_financial_wallet' in row[3] for row in plan))
            with self.assertRaises(ValidationError):recovery.review(maximum_records=0)

    def test_recovery_delegates_explicitly_to_original_submission_only(self):
        with tempfile.TemporaryDirectory() as directory,SQLiteExchangeStore(Path(directory)/'exchange') as store:
            fixtures.ExchangeWithdrawalTests().prepare(store)
            service=self.service(store);service.recover_submission=Mock(return_value='reconciliation-only')
            recovery=RecoveryService(service)
            with self.assertRaises(FinancialSafetyError):recovery.recover_submission('withdraw')
            self.assertEqual(recovery.recover_submission('withdraw',authorize=True),'reconciliation-only')
            service.recover_submission.assert_called_once_with('withdraw',authorize=True)
            self.assertEqual(store.withdrawal('exchange','withdraw')['state'],'AUTHORIZED')


if __name__=='__main__':unittest.main()
