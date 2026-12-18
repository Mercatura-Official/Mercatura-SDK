# SPDX-License-Identifier: MIT
"""Bounded exact source accumulation. Local completeness is never Core readiness."""
from dataclasses import dataclass,field
import json
from mercatura.amounts import Amount
from mercatura.errors import FinancialSafetyError,ValidationError
from mercatura.rpc.models import freeze,hash_identifier
from .fees import approved_fee_policy
from .models import identifier

OLD_FIELDS=('incoming','outgoing','credits','network_fees','customer_charges','customer_network')
FIELDS=OLD_FIELDS+('internal_incoming','internal_outgoing','withdrawal_fees','consolidation_fees','treasury_fees')
ZERO=json.dumps({name:'0' for name in FIELDS},sort_keys=True,separators=(',',':'))


def contribution(kind,record,approved):
    result={name:0 for name in FIELDS}
    if kind=='deposit':
        amount=Amount(record['units']).units;observed=record['observation'];count=observed.get('confirmations')
        if observed.get('status') in ('CONFIRMED','UNCONFIRMED') and type(count) is int and count>=0:result['incoming']=amount
        txid=hash_identifier(record['txid'])
    elif kind=='financial':
        if record['kind'] not in ('DEPOSIT_CREDIT','WITHDRAWAL','WITHDRAWAL_BATCH','INTERNAL_TRANSFER','INTERNAL_RECEIPT','TREASURY_OUT','TREASURY_IN'):raise FinancialSafetyError(8011)
        txid=record['txid']
        if txid is not None:hash_identifier(txid)
        if record['kind']=='DEPOSIT_CREDIT':result['credits']=1
        if record['kind']=='WITHDRAWAL':
            fee=Amount(record['network_fee']).units;result['network_fees']=fee
            result['customer_charges']=Amount(record['customer_charge']).units
            if txid is not None:
                result['outgoing']=Amount(record['details']['units']).units+fee
                if approved is None:raise FinancialSafetyError(8011)
                if approved_fee_policy(approved).payer=='customer':result['customer_network']=fee
        elif record['kind']=='INTERNAL_TRANSFER':
            fee=Amount(record['network_fee']).units;result['network_fees']=fee
            if record['customer_charge']!=0:raise FinancialSafetyError(8011)
            if txid is not None:
                same_wallet=record['details']['target_alias']==record['alias']
                result['outgoing']=fee+(0 if same_wallet else Amount(record['details']['units']).units)
        elif record['kind']=='INTERNAL_RECEIPT' and txid is not None:
            receipt=record['receipt'];count=receipt.get('confirmations') if type(receipt) is dict else None
            if (type(count) is not int or count<0 or receipt.get('status') not in ('CONFIRMED','UNCONFIRMED')
                    or receipt.get('units')!=record['details']['units'] or record['customer_charge']!=0):raise FinancialSafetyError(8011)
            result['incoming']=Amount(receipt['units']).units
        elif record['kind']=='TREASURY_OUT':
            if record['customer_charge']!=0:raise FinancialSafetyError(8011)
            result['network_fees']=Amount(record['network_fee']).units
            if txid is not None:result['outgoing']=Amount(record['details']['units']).units+result['network_fees']
        elif record['kind']=='TREASURY_IN' and txid is not None and record['receipt'] is not None:
            receipt=record['receipt'];count=receipt.get('confirmations') if type(receipt) is dict else None
            if (type(count) is not int or count<0 or receipt.get('status')!=('CONFIRMED' if count else 'UNCONFIRMED')
                    or receipt.get('txid')!=txid or receipt.get('units')!=record['details']['units'] or record['customer_charge']!=0):raise FinancialSafetyError(8011)
            result['network_fees']=Amount(record['network_fee']).units
            result['incoming']=Amount(receipt['units']).units
    else:raise FinancialSafetyError(8011)
    if kind=='financial':
        category=record['kind']
        if category in ('INTERNAL_RECEIPT','TREASURY_IN'):result['internal_incoming']=result['incoming']
        if category in ('INTERNAL_TRANSFER','TREASURY_OUT'):result['internal_outgoing']=result['outgoing']
        if category=='WITHDRAWAL':result['withdrawal_fees']=result['network_fees']
        if category=='INTERNAL_TRANSFER':result['consolidation_fees']=result['network_fees']
        if category in ('TREASURY_IN','TREASURY_OUT'):result['treasury_fees']=result['network_fees']
    return result,txid


@dataclass(frozen=True)
class SourceReconciliationState:
    phase: str
    pending: int
    revision: int
    local_complete: bool
    totals: object=field(repr=False)
    financial_authorization: bool=field(default=False,init=False)


class SourceReconciliation:
    """Resume source totals in bounded batches without authorizing financial work.

    Core identity/accounting/history/chain evidence and exact wallet-balance
    comparison remain mandatory before an exchange reports financial readiness.
    """
    def __init__(self,store,instance,alias):
        self.store=store;self.instance=identifier(instance);self.alias=identifier(alias)
        store.begin_source_reconciliation(instance,alias)
    def advance(self,*,maximum_rows=128):
        if type(maximum_rows) is not int or not 1<=maximum_rows<=4096:raise ValidationError(4005)
        value=self.store.advance_source_reconciliation(self.instance,self.alias,maximum_rows,contribution)
        return SourceReconciliationState(value['phase'],value['pending'],value['revision'],value['local_complete'],freeze(value['totals']))
    @property
    def state(self):
        value=self.store.source_reconciliation_state(self.instance,self.alias)
        return SourceReconciliationState(value['phase'],value['pending'],value['revision'],value['local_complete'],freeze(value['totals']))
