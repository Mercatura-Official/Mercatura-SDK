# SPDX-License-Identifier: MIT
"""Durable integration accounting; external ledger execution belongs to the caller."""
from dataclasses import dataclass,field
import json
from typing import Protocol
from mercatura.amounts import Amount,checked_total,historical_total
from mercatura.addresses import Address
from mercatura.errors import FinancialSafetyError,ValidationError
from mercatura.rpc.models import freeze,hash_identifier
from .models import identifier
from .fees import approved_fee_policy,allocate_network_fee,charge_summary
from .reconciliation import contribution


class IdempotentLedgerConsumer(Protocol):
    """Persist event_id/operation_id before effects; redelivery must reuse those IDs.

    No distributed transaction or exactly-once external effect is promised. The SDK
    never invokes this interface automatically or blindly retries its financial work.
    """
    def accept(self,event):...


@dataclass(frozen=True)
class AccountingOperation:
    operation_id: str
    kind: str
    state: str
    details: object=field(repr=False)
    receipt: object=field(repr=False)
    network_fee: Amount
    customer_charge: Amount
    @classmethod
    def from_row(cls,row):
        return cls(row['operation_id'],row['kind'],row['state'],freeze(row['details']),freeze(row['receipt']),Amount(row['network_fee']),Amount(row['customer_charge']))


@dataclass(frozen=True)
class ReconciliationReport:
    value: object=field(repr=False)
    @property
    def ready(self):return self.value['status']=='READY'
    def to_json(self):return json.dumps(dict(self.value),sort_keys=True,separators=(',',':'))


class AccountingService:
    def __init__(self,settlement_engine):
        self.engine=settlement_engine;self.monitor=settlement_engine.monitor
        self.registry=self.monitor.registry;self.store=self.monitor.store
        self.instance=self.monitor.instance;self.alias=self.monitor.alias

    def reconcile(self):
        try:
            self.engine.poll()
            status=self.store.monitor(self.instance,self.alias)
            if status['status']!='READY':raise FinancialSafetyError(8011)
            binding,client,info=self.registry._binding(self.alias)
            balances=client.balances()
            if not balances.available:raise FinancialSafetyError(8011)
            actual=checked_total((balances.trusted,balances.unconfirmed_pending,balances.immature))
            deposits=self.store.deposits(self.instance,self.alias)
            operations=self.store.financial_operations(self.instance,self.alias)
            incoming=historical_total((d['units'] for d in deposits if d['observation'].get('status') in ('CONFIRMED','UNCONFIRMED') and d['observation'].get('confirmations',-1)>=0),max_entries=100000,max_digits=18)
            internal_incoming=0;internal_outgoing=0
            for operation in operations:
                if operation['kind'] in ('INTERNAL_TRANSFER','INTERNAL_RECEIPT','TREASURY_OUT','TREASURY_IN'):
                    values,_=contribution('financial',operation,None)
                    internal_incoming+=values['incoming'];internal_outgoing+=values['outgoing']
            incoming+=internal_incoming
            outgoing=internal_outgoing+sum(op['details']['units']+op['network_fee'] for op in operations if op['kind']=='WITHDRAWAL' and op['txid'] is not None)
            customer_network=0
            for operation in operations:
                if operation['kind']=='WITHDRAWAL' and operation['txid'] is not None:
                    approved=self.store.withdrawal(self.instance,operation['operation_id'])
                    if approved is None:raise FinancialSafetyError(8008)
                    if approved_fee_policy(approved['approved']).payer=='customer':customer_network+=operation['network_fee']
            expected=incoming-outgoing
            known={d['txid'] for d in deposits}|{op['txid'] for op in operations if op['txid'] is not None}
            tracked=self.monitor.events.snapshot()[1]['transactions']
            unexpected=sorted(set(tracked)-known);missing=sorted(known-set(tracked))
            reasons=[]
            if actual.units!=expected:reasons.append('balance_discrepancy')
            if unexpected:reasons.append('unexpected_transactions')
            if missing:reasons.append('missing_transaction_evidence')
            if any(v.get('confirmations') is None or v.get('confirmations',0)<0 for v in tracked.values()):reasons.append('unknown_or_conflicted_transactions')
            if self.registry.journal.has_unresolved():reasons.append('journal_reconciliation_required')
            if self.monitor.rpc.call('getbestblockhash')!=status['tip']:raise FinancialSafetyError(8008)
            report=dict(schema_version=1,status='RECONCILIATION_REQUIRED' if reasons else 'READY',alias=self.alias,
                genesis=self.monitor.exchange.identity.network.genesis_hash,tip=status['tip'],
                confirmed_units=balances.confirmed.units,trusted_units=balances.trusted.units,
                unconfirmed_units=balances.unconfirmed_pending.units,immature_units=balances.immature.units,
                actual_wallet_units=actual.units,known_incoming_units=incoming,known_outgoing_and_fee_units=outgoing,
                expected_wallet_units=expected,difference_units=actual.units-expected,reasons=reasons,
                unexpected_transactions=unexpected[:128],missing_transactions=missing[:128],
                unexpected_count=len(unexpected),missing_count=len(missing),transaction_list_limit=128,
                credit_requests=sum(op['kind']=='DEPOSIT_CREDIT' for op in operations),
                network_fee_units=sum(op['network_fee'] for op in operations if op['kind']=='WITHDRAWAL'),
                internal_incoming_units=internal_incoming,internal_outgoing_and_fee_units=internal_outgoing,
                consolidation_network_fee_units=sum(op['network_fee'] for op in operations if op['kind']=='INTERNAL_TRANSFER'),
                treasury_network_fee_units=sum(op['network_fee'] for op in operations if op['kind'] in ('TREASURY_OUT','TREASURY_IN')),
                customer_charge_units=sum(op['customer_charge'] for op in operations if op['kind']=='WITHDRAWAL'),
                customer_network_charge_instructions_units=customer_network,external_charge_execution_proven=False,
                complete_trading_ledger=False,opening_balance_policy='zero; unexplained pre-existing funds require explicit operator reconciliation')
            self.store.record_accounting_report(self.instance,self.alias,report)
            return ReconciliationReport(freeze(report))
        except Exception:
            self.store.record_accounting_report(self.instance,self.alias,dict(schema_version=1,status='RECONCILIATION_REQUIRED',alias=self.alias,reasons=['accounting_evidence_unavailable']))
            raise

    def require_ready(self):
        report=self.reconcile()
        if not report.ready:raise FinancialSafetyError(8011)
        return report

    def request_credit(self,txid,vout,*,operation_id,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(operation_id);hash_identifier(txid)
        if type(vout) is not int or not 0<=vout<=100000:raise ValidationError(4005)
        self.require_ready()
        deposit=next((d for d in self.store.deposits(self.instance,self.alias,txid) if d['vout']==vout),None)
        eligibility=self.store.settlement(self.instance,self.alias,txid,vout)
        if deposit is None or eligibility is None or not eligibility['eligible']:raise FinancialSafetyError(8011)
        allocation=self.store.allocation(self.instance,deposit['allocation'])
        details=dict(genesis=deposit['genesis'],txid=txid,vout=vout,units=deposit['units'],customer=allocation['customer'],allocation=deposit['allocation'])
        return AccountingOperation.from_row(self.store.credit_request(self.instance,self.alias,operation_id,deposit,details))

    def record_credit_receipt(self,operation_id,*,receipt_id,amount,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(operation_id);identifier(receipt_id)
        if type(amount) is not Amount:raise ValidationError(4005)
        # Capture an already-executed external effect even when Core evidence is lost.
        ready=False
        try:ready=self.reconcile().ready
        except Exception:pass  # Preserve the actual external receipt with a held state.
        return AccountingOperation.from_row(self.store.financial_receipt(self.instance,operation_id,dict(receipt_id=receipt_id,units=amount.units),reconciliation_ready=ready))

    def register_withdrawal(self,operation_id,*,wallet_alias,destination,amount,maximum_network_fee,customer_charge=Amount(0),authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(operation_id)
        if (type(destination) is not Address or destination.network!=self.monitor.exchange.identity.network
                or type(amount) is not Amount or amount.units==0 or type(maximum_network_fee) is not Amount or type(customer_charge) is not Amount):raise ValidationError(4005)
        self.registry.select('hot',wallet_alias)
        details=dict(genesis=destination.network.genesis_hash,node=self.monitor.exchange.node_id,wallet_alias=wallet_alias,
            destination=destination.text,script=destination.script_pub_key.hex(),units=amount.units,maximum_network_fee=maximum_network_fee.units)
        # Accounting intent only: no reservation, funding, signing or broadcast here.
        return AccountingOperation.from_row(self.store.record_financial_operation(self.instance,wallet_alias,operation_id,'WITHDRAWAL',details,customer_charge.units))

    def record_credit_reversal_receipt(self,operation_id,*,receipt_id,amount,authorize=False):
        """Attest an external reversal already performed under the owner's policy.

        This records a fact; it never recovers funds or invokes the external ledger.
        """
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(operation_id);identifier(receipt_id)
        if type(amount) is not Amount:raise ValidationError(4005)
        return AccountingOperation.from_row(self.store.financial_reversal_receipt(self.instance,operation_id,dict(receipt_id=receipt_id,units=amount.units)))

    def fees(self,operation_id):
        identifier(operation_id);row=self.store.withdrawal(self.instance,operation_id)
        if row is None or 'members' in row['approved']:raise ValidationError(4005)
        financial=self.store.financial_operation(self.instance,operation_id)
        if financial is None:raise FinancialSafetyError(8008)
        estimate=row['fee'];batch=self.store.member_batch(self.instance,operation_id)
        if estimate is None and batch is not None:
            parent=self.store.withdrawal(self.instance,batch)
            if parent['fee'] is not None:estimate=allocate_network_fee(Amount(parent['fee']),parent['approved']['members'],parent['approved'].get('fee_allocation','proportional'))[operation_id].units
        return freeze(charge_summary(row,financial,estimated_fee=estimate))

    def subscribe(self,consumer):self.store.subscribe_accounting(self.instance,consumer)
    def events(self,consumer,limit=100):return self.store.accounting_events(self.instance,consumer,limit)
    def acknowledge(self,consumer,event_id):self.store.acknowledge_accounting(self.instance,consumer,event_id)

    def acknowledge_batch(self,consumer,event_ids):self.store.acknowledge_accounting_batch(self.instance,consumer,event_ids)
