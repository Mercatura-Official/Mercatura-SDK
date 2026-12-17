# SPDX-License-Identifier: MIT
"""Verify documentation helpers against actual SDK signatures and safety boundaries."""
import contextlib
import io
from pathlib import Path
import runpy
import unittest
from unittest.mock import Mock,create_autospec
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.errors import FinancialSafetyError,ValidationError
from mercatura.exchange import AddressAllocator,AddressPolicy,AccountingService,WithdrawalService
from mercatura.exchange.models import OperationClaim
from mercatura.network import network_parameters

EXAMPLE=Path(__file__).resolve().parents[3]/'examples/python_exchange_workflow.py'


class DocumentedExampleTests(unittest.TestCase):
    def setUp(self):self.example=runpy.run_path(str(EXAMPLE))

    def test_default_cli_is_configuration_only(self):
        output=io.StringIO()
        with contextlib.redirect_stdout(output):self.example['main']([])
        self.assertIn('no RPC, wallet or financial mutation',output.getvalue())

    def test_allocation_uses_explicit_authorization_and_qualified_address_policy(self):
        allocator=create_autospec(AddressAllocator,instance=True)
        call=self.example['allocate_customer'];kwargs=dict(operation_id='allocate',backup_path='/private/test-backup')
        with self.assertRaises(FinancialSafetyError):call(allocator,'opaque','deposit',**kwargs)
        allocator.allocate.assert_not_called()
        call(allocator,'opaque','deposit',**kwargs,mercaweave=True,authorize=True)
        allocator.allocate.assert_called_once_with('opaque','deposit',policy=AddressPolicy.MERCAWEAVE,**kwargs,authorize=True)
        with self.assertRaises(ValidationError):call(allocator,'opaque','deposit',**kwargs,mercaweave=1,authorize=True)

    def test_claim_handoff_precedes_reservation_and_broadcast_is_separate(self):
        service=create_autospec(WithdrawalService,instance=True);claim=OperationClaim('withdraw','a'*32)
        service.claim.return_value=claim
        kwargs=dict(wallet_alias='hot',destination=Address(network_parameters('regtest'),2,bytes(32)),
            amount=Amount(100),fee_limits=FeeLimits(Amount(10),FeeRate(1,1)))
        with self.assertRaises(FinancialSafetyError):self.example['prepare_authorized_withdrawal'](service,'withdraw',**kwargs)
        service.authorize.assert_not_called()
        self.assertEqual(self.example['prepare_authorized_withdrawal'](service,'withdraw',**kwargs,authorize=True),claim)
        service.reserve.assert_not_called();service.fund.assert_not_called();service.broadcast.assert_not_called()
        self.example['prepare_claimed_withdrawal'](service,claim,rate=FeeRate(1,1000),authorize=True)
        self.assertEqual([call[0] for call in service.method_calls],['authorize','claim','reserve','construct','fund','sign','validate'])
        service.broadcast.assert_not_called()

    def test_uncertain_funding_never_retries_signs_or_broadcasts(self):
        service=create_autospec(WithdrawalService,instance=True);claim=OperationClaim('withdraw','b'*32)
        service.fund.side_effect=FinancialSafetyError(8017)
        with self.assertRaises(FinancialSafetyError):self.example['prepare_claimed_withdrawal'](service,claim,rate=FeeRate(1,1000),authorize=True)
        self.assertEqual(service.fund.call_count,1);service.sign.assert_not_called()
        service.validate.assert_not_called();service.broadcast.assert_not_called()

    def test_external_delivery_acknowledges_only_successful_handler_and_keeps_ids(self):
        accounting=create_autospec(AccountingService,instance=True)
        events=({'event_id':'a','kind':'CREDIT_REQUESTED'},{'event_id':'b','kind':'DEPOSIT_ELIGIBILITY_REVOKED'})
        accounting.events.return_value=events;ledger=Mock()
        self.assertEqual(self.example['deliver_ledger_events'](accounting,'ledger',ledger,maximum_events=2),2)
        self.assertEqual([call.args for call in accounting.acknowledge.call_args_list],[('ledger','a'),('ledger','b')])
        accounting.reset_mock();ledger.accept.side_effect=RuntimeError('simulated external uncertainty')
        with self.assertRaises(RuntimeError):self.example['deliver_ledger_events'](accounting,'ledger',ledger)
        accounting.acknowledge.assert_not_called()
        with self.assertRaises(ValidationError):self.example['deliver_ledger_events'](accounting,'ledger',ledger,maximum_events=0)


if __name__=='__main__':unittest.main()
