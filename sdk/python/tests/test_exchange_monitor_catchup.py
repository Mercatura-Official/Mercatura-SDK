# SPDX-License-Identifier: MIT
"""Durable catch-up/backpressure tests; simulated chain, no live Core claims."""
from pathlib import Path
import tempfile
import threading
from types import SimpleNamespace
import unittest

from mercatura.events import SQLiteEventStore,EventPoller,stream_identity
from mercatura.exchange import SQLiteExchangeStore
from mercatura.exchange.deposits import DepositMonitor
from mercatura.exchange.history import WalletHistoryPager
from test_events import Chain
import test_exchange_deposits as deposit_fixtures


class MonitorCatchupTests(unittest.TestCase):
    def monitor(self,store,events,chain):
        # Exercise actual durable stores and the header poller. Wallet identity,
        # recovery and RPC checks belong to their existing dedicated qualification.
        monitor=object.__new__(DepositMonitor)
        monitor.store=store;monitor.events=events;monitor.rpc=chain
        monitor.instance='exchange';monitor.alias='deposit';monitor.maximum=128
        monitor.subscription='recognition';monitor._lock=threading.Lock()
        monitor.registry=SimpleNamespace(journal=SimpleNamespace(has_unresolved=lambda:False))
        monitor.poller=EventPoller(chain,events,source_id='catchup',stream_id='headers',recent_history=64)
        original=chain.call
        def call(method,params=None):
            if method=='getwalletinfo':return dict(txcount=0)
            if method=='listtransactions':return []
            if method=='getblock':return dict(tx=[])
            return original(method,params)
        chain.call=call
        monitor._accounting=lambda:(chain.blocks[-1],len(chain.blocks)-1,None)
        store.bind_monitor('exchange','deposit',dict(start_height=0))
        events.subscribe(monitor.subscription)
        monitor.history=WalletHistoryPager(monitor)
        return monitor

    def test_long_header_catchup_drains_before_advancing_and_survives_restart(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory);chain=Chain();chain.extend('catchup',500)
            identity=stream_identity(chain,source_id='catchup',stream_id='headers')
            with SQLiteExchangeStore(path/'exchange') as store:
                deposit_fixtures.ExchangeDepositTests().setup_store(store)
                store.finish_allocation('exchange','allocation',dict(synthetic=True))
                with SQLiteEventStore(path/'events',identity,maximum_pending=128) as events:
                    monitor=self.monitor(store,events,chain)
                    monitor.maximum=16
                    first=monitor.poll()
                    self.assertEqual(first['status'],'RECONCILING')
                    self.assertEqual(events.checkpoint.value['block_height'],64)
                    monitor.poll()
                    self.assertEqual(events.checkpoint.value['block_height'],64)
                with SQLiteEventStore(path/'events',identity,maximum_pending=128) as events:
                    monitor=self.monitor(store,events,chain)
                    monitor.maximum=16
                    for _ in range(60):
                        result=monitor.poll()
                        if result['status']=='READY':break
                        self.assertLessEqual(events.checkpoint.value['block_height'],500)
                    else:self.fail('bounded catch-up did not complete')
                    self.assertEqual(events.checkpoint.value['block_height'],500)
                    self.assertEqual(events.read(monitor.subscription),())

    def test_existing_transaction_event_is_refreshed_before_acknowledgement(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory);chain=Chain();chain.extend('catchup',128)
            identity=stream_identity(chain,source_id='catchup',stream_id='headers')
            with SQLiteExchangeStore(path/'exchange') as store,SQLiteEventStore(path/'events',identity) as events:
                deposit_fixtures.ExchangeDepositTests().setup_store(store);monitor=self.monitor(store,events,chain)
                monitor.poller.poll()
                for event in events.read(monitor.subscription,1000):events.acknowledge(monitor.subscription,event['sequence'])
                for event in events.read(monitor.subscription,1000):events.acknowledge(monitor.subscription,event['sequence'])
                revision,state=events.snapshot()
                events.commit(revision,state,[('TRANSACTION_DETECTED',dict(txid='a'*64))])
                def unavailable(*args,**kwargs):raise RuntimeError('synthetic interrupted recognition')
                monitor._transaction=unavailable
                with self.assertRaises(RuntimeError):monitor.poll()
                self.assertEqual(store.monitor('exchange','deposit')['status'],'RECONCILIATION_REQUIRED')
                self.assertEqual(events.read(monitor.subscription)[0]['payload']['txid'],'a'*64)
                observed=[];monitor._transaction=lambda txid,*args,**kwargs:observed.append(txid)
                result=monitor.poll()
                self.assertEqual(observed,['a'*64])
                self.assertEqual(events.read(monitor.subscription),())
                self.assertEqual(result['status'],'RECONCILING')

    def test_ready_checkpoint_at_old_tip_cannot_release_financial_gate(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory);chain=Chain();chain.extend('catchup',2)
            identity=stream_identity(chain,source_id='catchup',stream_id='headers')
            with SQLiteExchangeStore(path/'exchange') as store,SQLiteEventStore(path/'events',identity) as events:
                deposit_fixtures.ExchangeDepositTests().setup_store(store)
                store.finish_allocation('exchange','allocation',dict(synthetic=True))
                monitor=self.monitor(store,events,chain)
                monitor.poller.poll();self.assertTrue(events.checkpoint.ready)
                chain.extend('new-tip',1)
                self.assertEqual(monitor.poll()['status'],'RECONCILING')
                self.assertEqual(events.checkpoint.value['block_height'],2)
                self.assertEqual(monitor.poll()['status'],'READY')


if __name__=='__main__':unittest.main()
