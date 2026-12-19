# SPDX-License-Identifier: MIT
from concurrent.futures import ThreadPoolExecutor
import threading
import unittest
from unittest.mock import patch
import test_merchant_events as event_fixture
import test_merchant_webhooks as delivery_fixture
from mercatura.errors import MercaturaError
from mercatura.events import SQLiteEventStore
from mercatura.events.store import key
from mercatura.merchant import MerchantEventStream,WebhookDispatcher,WebhookHTTPResult


class MerchantNotificationConcurrencyTests(unittest.TestCase):
    def test_active_subscription_budget_is_atomic_between_connections(self):
        fixture=event_fixture.MerchantEventTests();fixture.setUp()
        try:
            with fixture.events._lock,fixture.events._db:
                fixture.events._db.executemany('INSERT INTO subscriptions VALUES (?,?,?,0,1)',[(str(i),key(0),key(0)) for i in range(999)])
            with SQLiteEventStore(fixture.root/'events.sqlite',MerchantEventStream.identity(fixture.merchants,'shop')) as second:
                def register(pair):
                    store,name=pair
                    try:store.subscribe(name);return True
                    except MercaturaError:return False
                with ThreadPoolExecutor(max_workers=2) as pool:
                    results=list(pool.map(register,[(fixture.events,'contender-a'),(second,'contender-b')]))
                self.assertEqual(sum(results),1)
                self.assertEqual(fixture.events._db.execute('SELECT count(*) FROM subscriptions WHERE active=1').fetchone()[0],1000)
        finally:fixture.tearDown()

    def test_concurrent_delivery_observes_lease_and_cannot_reserve_another_attempt(self):
        fixture=delivery_fixture.MerchantWebhookDeliveryTests();fixture.setUp()
        entered=threading.Event();release=threading.Event();outcomes=[];errors=[]
        try:
            second=WebhookDispatcher(fixture.base.stream,'subscription',fixture.secrets,clock=lambda:fixture.now)
            def post(*args):
                entered.set()
                if not release.wait(2):raise RuntimeError('owned concurrency fixture release timed out')
                return WebhookHTTPResult(200,100,'TLSv1.3')
            def run():
                try:outcomes.extend(fixture.dispatcher.step())
                except Exception as error:errors.append(error)
            with patch.object(fixture.dispatcher.transport,'post',side_effect=post) as first_network,patch.object(second.transport,'post') as second_network:
                worker=threading.Thread(target=run);worker.start()
                try:
                    self.assertTrue(entered.wait(2))
                    result=second.step()[0];self.assertEqual((result.state,result.attempts),('DEFERRED',1))
                    second_network.assert_not_called()
                finally:release.set();worker.join(timeout=2)
                self.assertFalse(worker.is_alive());self.assertFalse(errors)
                self.assertEqual((outcomes[0].state,outcomes[0].attempts),('ACKED',1));self.assertEqual(first_network.call_count,1)
        finally:release.set();fixture.tearDown()
