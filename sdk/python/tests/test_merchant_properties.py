# SPDX-License-Identifier: MIT
"""1,000 generated merchant state transitions against an independent exact model."""
import json
from pathlib import Path
import random
import unittest
from mercatura.events import SQLiteEventStore
from mercatura.merchant import MerchantEventStream
import test_merchant_settlement as fixture


class MerchantPropertyTests(unittest.TestCase):
    def test_generated_receipt_depth_status_duplicate_and_history_hold_model(self):
        f=fixture.MerchantSettlementTests();f.setUp();self.addCleanup(f.tearDown)
        rng=random.Random(800015);r=f.receipts;merchant=r.fixture.merchants
        with SQLiteEventStore(Path(r.fixture.fixture.temp.name)/'property-events.sqlite',MerchantEventStream.identity(merchant,'b')) as events:
            stream=MerchantEventStream(merchant,'b',events);stream.subscribe('property-consumer')
            for case in range(1000):
                height=rng.randrange(1,13);status=rng.choice(('CONFIRMED','SPENT','UNCONFIRMED','CONFLICTED'))
                r.observe('a',100,status=status);f.height(height);f.finish(maximum_rows=1)
                expected=100 if status in ('CONFIRMED','SPENT') and height>=6 else 0
                totals=f.engine.totals('invoice')
                self.assertEqual((totals.known_observed,totals.sdk_accounted,totals.current_confirmed,totals.settled),
                    (100,100,100 if status in ('CONFIRMED','SPENT') else 0,expected),case)
                effects=f.effects();self.assertEqual(sum(int(json.loads(row[1])['delta_base_units']) for row in effects),expected,case)
                f.finish(maximum_rows=1);self.assertEqual(f.effects(),effects,case)
                if case%17==0:
                    r.ready=False;self.assertFalse(f.engine.step(maximum_rows=1)['complete'])
                    self.assertIsNone(f.engine.settlement('invoice').current_eligible_units)
                    self.assertEqual(f.effects(),effects);r.ready=True;f.finish(maximum_rows=1)
                if case%8==0:
                    stream.publish(maximum_rows=128)
                    for event in stream.read('property-consumer',limit=128):stream.acknowledge('property-consumer',event.sequence)
            self.assertEqual(len(f.monitor.payments('invoice')),1)
            with f.engine.store._read() as db:
                self.assertEqual(db.execute("SELECT count(*) FROM m_effects WHERE kind='SDK_RECEIPT_RECORDED'").fetchone()[0],1)
