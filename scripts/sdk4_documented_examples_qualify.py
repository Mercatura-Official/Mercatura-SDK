#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Small owned Core fixture for documented helpers; no mature mining or payment."""
import argparse
import contextlib
import io
import json
from pathlib import Path
import runpy
import tempfile
import time
from sdk_core_model_qualify import isolated_core,ROOT
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate
from mercatura.errors import FinancialSafetyError
from mercatura.events import SQLiteEventStore
from mercatura.exchange import Exchange,ExchangeIdentity,SQLiteExchangeStore,WalletRegistry,AddressAllocator,DepositMonitor,WithdrawalService
from mercatura.transactions import SubmissionJournal
from mercatura.wallet import WalletClient


def main(output):
    started=time.monotonic();example=runpy.run_path(str(ROOT/'examples/python_exchange_workflow.py'))
    with contextlib.redirect_stdout(io.StringIO()):example['main']([])
    with isolated_core(maximum_retries=2,mercaweave=True) as (rpc,cli),tempfile.TemporaryDirectory(prefix='sdk416-examples-') as directory:
        root=Path(directory)
        with SubmissionJournal(root/'journal') as journal,SQLiteExchangeStore(root/'exchange') as store:
            registry=WalletRegistry(Exchange(ExchangeIdentity('example',rpc.endpoint.network),store,rpc,node_id='node'),journal)
            registry.create('example',operation_id='create',authorize=True)
            cli('generatetoaddress','1',Address(rpc.endpoint.network,2,bytes(32)).text)
            wallet=WalletClient(rpc.for_wallet('example'),journal);anchor=wallet.receive(operation_id='anchor',authorize=True)
            registry.register('deposit','example',anchor,roles=('deposit','hot'),authorize=True)
            allocator=AddressAllocator(registry)
            for grouped in (False,True):
                op='grouped' if grouped else 'standard'
                result=example['allocate_customer'](allocator,op,'deposit',operation_id=op,backup_path=str(root/(op+'-backup')),mercaweave=grouped,authorize=True)
                assert result.address.witness_version==(3 if grouped else 2)
            with SQLiteEventStore(root/'events',DepositMonitor.event_identity(registry,'deposit')) as events:
                monitor,engine,accounting=example['deposit_services'](registry,'deposit',events)
                assert accounting.reconcile().ready
                class NoExternalEvents:
                    def accept(self,event):raise AssertionError('no funding means no accounting notification expected')
                assert example['deliver_ledger_events'](accounting,'ledger',NoExternalEvents())==0
                service=WithdrawalService(registry,accounting=accounting)
                claim=example['prepare_authorized_withdrawal'](service,'unfunded',wallet_alias='deposit',destination=anchor,
                    amount=Amount(1),fee_limits=FeeLimits(Amount(1),FeeRate(1,1)),authorize=True)
                # A real application persists this capability privately before any
                # preparation. The fixture keeps it only in its owned private dir.
                cap=root/'worker-capability';cap.write_text(claim.token);cap.chmod(0o600)
                try:example['prepare_claimed_withdrawal'](service,claim,rate=FeeRate(1,1000),authorize=True)
                except FinancialSafetyError:pass
                else:raise AssertionError('empty wallet unexpectedly funded a payment')
                row=store.withdrawal('example','unfunded')
                assert row['state']=='CLAIMED' and row['raw'] is None and row['submission'] is None
            # Existing read/event CLI examples remain generic regtest, whose default
            # activation identity differs from this explicit MercaWeave fixture;
            # reuse their prior actual-Core evidence rather than weakening identity.
    report=dict(status='PASS',elapsed_seconds=time.monotonic()-started,live_core=True,blocks_mined=1,
        default_cli_no_rpc=True,standard_and_mercaweave_allocations=True,verified_backups=True,
        real_deposit_settlement_accounting_construction=True,bounded_empty_ledger_delivery=True,
        authorized_claim_private_handoff=True,unfunded_preparation_fails_before_signing_or_submission=True,
        financial_transfers=0,scope='New sample helper live prerequisites/failure boundary; happy-path funding/signing/broadcast reuses qualified SDK4.13/14 flows and five signature/financial-boundary tests',
        existing_read_event_examples='SDK3 final actual-Core example qualification retained; code unchanged',owned_resources_cleaned=True,core_modified=False)
    output.write_text(json.dumps(report,indent=2)+'\n');print('PASS: actual Core documented allocation/monitor/account/claim helpers; no financial transfer')


if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--output',type=Path,required=True);args=parser.parse_args();main(args.output)
