# SPDX-License-Identifier: MIT
"""Bounded exact consolidation composition; simulated provider, real native keys."""
from dataclasses import replace
import unittest
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.errors import MercaturaError
from mercatura.network import network_parameters
from mercatura.wallet.group_consolidation import GroupConsolidationPlanner,GroupConsolidationPolicy
from mercatura.wallet.group_selection import GroupSelectionPolicy
from mercatura.wallet.group_signing import GroupWalletSigner
from mercatura.wallet.group_addresses import GroupAddressManager
from mercatura.transactions.group_authorization import verify_grouped
import test_mercaweave_signing as signing_fixture


class GroupConsolidationTests(unittest.TestCase):
    def setUp(self):
        self.fixture=signing_fixture.GroupSigningTests();self.fixture.setUp();f=self.fixture
        self.destination=Address.parse(f.change.address,f.network);self.planner=GroupConsolidationPlanner(f.groups,f.provider)
        self.rate=FeeRate(1,1000);self.limits=FeeLimits(Amount(1000),FeeRate(1,100))

    def tearDown(self):self.fixture.tearDown()

    def preview(self,planner=None,destination=None,**options):
        return (self.planner if planner is None else planner).preview(self.destination if destination is None else destination,rate=self.rate,limits=self.limits,**options)

    def test_preview_is_read_only_then_reuses_qualified_signer(self):
        f=self.fixture
        with f.wallet.database._atomic(write=False) as db:before=tuple(db.execute('SELECT (SELECT count(*) FROM wallet_operations),(SELECT count(*) FROM wallet_reservations)').fetchone())
        preview=self.preview();funding=preview.funding
        self.assertFalse(preview.financial_authorization);self.assertFalse(preview.reservation_created);self.assertTrue(preview.owned_destination)
        self.assertEqual(funding.selection.total.units,200000);self.assertIsNone(funding.change)
        self.assertEqual(funding.recipients[0].amount.units+funding.encoded_fee.units,200000)
        self.assertGreater(preview.comparison.saved_bytes,0)
        with f.wallet.database._atomic(write=False) as db:self.assertEqual(tuple(db.execute('SELECT (SELECT count(*) FROM wallet_operations),(SELECT count(*) FROM wallet_reservations)').fetchone()),before)
        signer=GroupWalletSigner(f.groups,f.provider,selection_policy=self.planner.selection_policy)
        with self.assertRaises(MercaturaError):signer.approve('consolidate',funding)
        ticket=signer.approve('consolidate',funding,authorize=True);signed=signer.sign('consolidate',claim=ticket.claim,authorize=True)
        self.assertTrue(verify_grouped(f.native,funding.prepared,signed.raw))
        self.assertEqual(signed.encoded_fee,funding.encoded_fee)
        with self.assertRaises(MercaturaError):signer.sign('consolidate',claim=ticket.claim,authorize=True)

    def test_group_management_transfer_requires_permanent_destination_issuance(self):
        f=self.fixture;target=f.groups.create('new-receiving',authorize=True);addresses=GroupAddressManager(f.groups)
        unissued=addresses.page(target,limit=1)[0];f.ready()
        with self.assertRaises(MercaturaError):self.preview(destination=Address.parse(unissued.address,f.network))
        issued=addresses.allocate('management-target',target,authorize=True)
        preview=self.preview(destination=Address.parse(issued.address,f.network))
        self.assertTrue(preview.owned_destination);self.assertEqual(preview.funding.recipients[0].address.script_pub_key,issued.script)

    def test_explicit_manual_input_order_is_preserved(self):
        f=self.fixture;points=tuple(output.outpoint for output in reversed(f.spent))
        planner=GroupConsolidationPlanner(f.groups,f.provider,selection_policy=GroupSelectionPolicy(strategy='manual'))
        preview=self.preview(planner,explicit_inputs=points)
        self.assertEqual(tuple(item.outpoint for item in preview.funding.prepared.transaction.inputs),points)
        self.assertEqual(preview.funding.prepared.groups[0].anchor,0)
        with self.assertRaises(MercaturaError):self.preview(planner)

    def test_external_transfer_is_opt_in_and_preview_does_not_authorize_it(self):
        f=self.fixture;external=Address(f.network,2,b'x'*32)
        with self.assertRaises(MercaturaError):self.preview(destination=external)
        planner=GroupConsolidationPlanner(f.groups,f.provider,policy=GroupConsolidationPolicy(allow_external_destinations=True))
        preview=self.preview(planner,destination=external)
        self.assertFalse(preview.owned_destination);self.assertFalse(preview.financial_authorization)
        with self.assertRaises(MercaturaError):self.preview(destination=replace(external,network=network_parameters('testnet')))

    def test_limits_and_unavailable_previous_output_fail_closed(self):
        f=self.fixture
        with self.assertRaises(MercaturaError):self.planner.preview(self.destination,rate=self.rate,limits=FeeLimits(Amount(1),FeeRate(1,100)))
        f.provider.transactions={}
        with self.assertRaises(MercaturaError):self.preview()
        with f.wallet.database._atomic(write=False) as db:self.assertEqual(db.execute('SELECT count(*) FROM wallet_operations').fetchone()[0],0)

    def test_reserved_inputs_and_unrequested_selection_policy_are_not_overridden(self):
        f=self.fixture
        with self.assertRaises(MercaturaError):GroupConsolidationPlanner(f.groups,f.provider,selection_policy=GroupSelectionPolicy(strategy='automatic'))
        f.signer.approve('ordinary-payment',f.preview,authorize=True)
        with self.assertRaises(MercaturaError):self.preview()


if __name__=='__main__':unittest.main()
