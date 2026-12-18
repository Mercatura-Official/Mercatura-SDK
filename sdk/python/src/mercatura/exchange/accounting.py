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

    def reconcile(self,*,maximum_rows=128):
        from .reconciliation import SourceReconciliation
        if type(maximum_rows) is not int or not 1<=maximum_rows<=self.store.policy.maximum_page_size:raise ValidationError(4005)
        def waiting(reason):
            report=dict(schema_version=2,status='RECONCILING',alias=self.alias,reasons=[reason],complete_trading_ledger=False)
            self.store.record_accounting_report(self.instance,self.alias,report)
            return ReconciliationReport(freeze(report))
        try:
            settlement=self.engine.advance(maximum_rows=maximum_rows)
            if not settlement['complete']:return waiting('settlement_work_pending')
            status=self.store.monitor(self.instance,self.alias)
            if status['status']!='READY':return waiting('history_reconciliation_pending')
            source=SourceReconciliation(self.store,self.instance,self.alias)
            for _ in range(3):
                local=source.advance(maximum_rows=maximum_rows)
                if local.local_complete:break
            if not local.local_complete:return waiting('source_reconciliation_pending')
            audit=self.store.advance_core_audit(self.instance,self.alias,maximum_rows=maximum_rows)
            if not audit['complete']:return waiting('core_identity_audit_pending')
            binding,client,info=self.registry._binding(self.alias)
            balances=client.balances()
            if not balances.available:raise FinancialSafetyError(8011)
            actual=checked_total((balances.trusted,balances.unconfirmed_pending,balances.immature))
            totals={key:int(value) for key,value in local.totals.items()}
            incoming=totals['incoming'];outgoing=totals['outgoing'];expected=incoming-outgoing
            reasons=[]
            if actual.units!=expected:reasons.append('balance_discrepancy')
            for key,reason in (('unexpected','unexpected_transactions'),('missing','missing_transaction_evidence'),('unknown','unknown_transaction_status')):
                if audit['value'][key]:reasons.append(reason)
            if self.registry.journal.has_unresolved():reasons.append('journal_reconciliation_required')
            if self.store.financial_hold_exists(self.instance,self.alias):reasons.append('financial_reconciliation_required')
            history=self.store.history_state(self.instance,self.alias)
            native_count=self.monitor.rpc.call('getwalletinfo').get('txcount')
            if type(native_count) is not int or not self.store.history_ready(self.instance,self.alias,native_count):return waiting('wallet_history_changed')
            if self.monitor.rpc.call('getbestblockhash')!=status['tip']:raise FinancialSafetyError(8008)
            report=dict(schema_version=2,status='RECONCILIATION_REQUIRED' if reasons else 'READY',alias=self.alias,
                genesis=self.monitor.exchange.identity.network.genesis_hash,tip=status['tip'],
                confirmed_units=balances.confirmed.units,trusted_units=balances.trusted.units,
                unconfirmed_units=balances.unconfirmed_pending.units,immature_units=balances.immature.units,
                actual_wallet_units=actual.units,known_incoming_units=incoming,known_outgoing_and_fee_units=outgoing,
                expected_wallet_units=expected,difference_units=actual.units-expected,reasons=reasons,
                unexpected_transactions=list(audit['samples']['unexpected']),missing_transactions=list(audit['samples']['missing']),
                unexpected_count=audit['value']['unexpected'],missing_count=audit['value']['missing'],transaction_list_limit=128,
                credit_requests=totals['credits'],network_fee_units=totals['withdrawal_fees'],
                internal_incoming_units=totals['internal_incoming'],internal_outgoing_and_fee_units=totals['internal_outgoing'],
                consolidation_network_fee_units=totals['consolidation_fees'],treasury_network_fee_units=totals['treasury_fees'],
                customer_charge_units=totals['customer_charges'],customer_network_charge_instructions_units=totals['customer_network'],
                external_charge_execution_proven=False,complete_trading_ledger=False,native_core_txcount=native_count,
                opening_balance_policy='zero; unexplained pre-existing funds require explicit operator reconciliation',
                large_aggregate_encoding='Exact decimal strings outside signed64; never floating point')
            for key,value in list(report.items()):
                if type(value) is int and not -2**63<=value<2**63:report[key]=str(value)
            self.store.record_accounting_report(self.instance,self.alias,report,source_revision=local.revision,history_revision=history['revision'])
            return ReconciliationReport(freeze(report))
        except Exception:
            self.store.record_accounting_report(self.instance,self.alias,dict(schema_version=2,status='RECONCILIATION_REQUIRED',alias=self.alias,reasons=['accounting_evidence_unavailable']))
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
