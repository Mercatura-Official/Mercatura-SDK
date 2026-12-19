# SPDX-License-Identifier: MIT
"""Invoice-linked refund budgets around the qualified withdrawal controller.

Reservations survive failures and uncertain submission. No destination is inferred
from a receipt and no notification constitutes spending authorization.
"""
from dataclasses import dataclass,replace
import json
import time
import threading
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate,FeeSize,FeeQuote
from mercatura.blockchain.utxo import UTXOClient
from mercatura.errors import ValidationError,FinancialSafetyError,CompatibilityError,ResourceError
from mercatura.exchange.models import canonical,identifier,OperationClaim
from mercatura.exchange.withdrawals import WithdrawalService
from mercatura.exchange.selection import economical_inputs
from mercatura.transactions.models import compact
from mercatura.rpc.models import freeze
from .settlement import MerchantSettlementEngine
from .payments import _total
from .storage import _hash
from .invoices import InvoiceReader,MAX_UTC


@dataclass(frozen=True)
class Refund:
    refund_id: str
    invoice_id: str
    operation_id: str
    state: str
    terms: object
    txid: str|None
    submitted: bool


@dataclass(frozen=True)
class RefundBalance:
    eligible_units: int|None
    reserved_units: int
    submitted_units: int
    available_units: int|None
    reconciliation_required: bool


@dataclass(frozen=True)
class RefundPreview:
    invoice_id: str
    destination: Address
    amount: Amount
    balance: RefundBalance
    fee: FeeQuote
    observed_tip: str
    financial_authorization: bool=False
    reservation_created: bool=False


class RefundService(InvoiceReader):
    """Trusted financial facade; keep the underlying engine out of untrusted APIs.

    The finance wallet is explicitly bound to this merchant. It may be a separate
    merchant liquidity wallet; ownership of the original receipt never changes.
    Each call is bounded. Claim tokens belong to the existing SDK4 engine.
    """
    def __init__(self,settlement: MerchantSettlementEngine,engine: WithdrawalService,finance_wallet: str):
        if type(settlement) is not MerchantSettlementEngine or type(engine) is not WithdrawalService:raise ValidationError(4005)
        super().__init__(settlement.monitor.merchants,settlement.merchant)
        if (engine.store is not self.store or engine.instance!=self.instance
                or engine.exchange.identity.network!=self.merchants.identity.network
                or engine.accounting.alias!=finance_wallet):raise CompatibilityError(5001)
        self.settlement=settlement;self.engine=engine;self.finance_wallet=identifier(finance_wallet)
        self._authorization_lock=threading.Lock()
        self._authority(active=False)

    def _authority(self,*,active):
        with self.store._read() as db:
            self.merchants._merchant(db,self.merchant,active=active)
            binding=self.merchants._binding(db,self.merchant,self.finance_wallet)
        registered=self.engine.registry.select('hot',self.finance_wallet)
        source=canonical(dict(endpoint=self.engine.registry.exchange._endpoint,wallet=registered['wallet'],anchor=registered['anchor']))
        if binding['mode']!='RPC_BACKED' or 'spend' not in binding['capabilities'] or binding['source_identity']!=source:raise FinancialSafetyError(8011)

    def _name(self,kind,key):return 'refund-'+kind+'-'+_hash([self.merchant,key])

    def _checkpoint(self,db,name,default):
        row=db.execute('SELECT revision,value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,self.merchant,name)).fetchone()
        return (-1,default) if row is None else (row[0],json.loads(row[1]))

    def _save(self,db,name,revision,value):
        if revision>=MAX_UTC:raise ResourceError(9011)
        db.execute('INSERT INTO m_checkpoints VALUES (?,?,?,?,?) ON CONFLICT(instance,merchant,name) DO UPDATE SET revision=excluded.revision,value=excluded.value',
            (self.instance,self.merchant,name,revision+1,canonical(value)))

    def _budget(self,db,invoice):
        return self._checkpoint(db,self._name('budget',invoice),dict(reserved='0',submitted='0',holds=0))

    def _row(self,db,refund):
        identifier(refund)
        return db.execute('SELECT invoice,details,state,engine_operation FROM m_refunds WHERE instance=? AND merchant=? AND id=?',(self.instance,self.merchant,refund)).fetchone()

    def get_refund(self,refund: str) -> Refund:
        with self.store._read() as db:
            row=self._row(db,refund)
            if row is None:raise ValidationError(4005)
            _,projection=self._checkpoint(db,self._name('operation',refund),dict(txid=None,submitted=False))
            return Refund(refund,row[0],row[3],row[2],freeze(json.loads(row[1])),projection.get('txid'),projection.get('submitted',False))

    def refunds(self,invoice: str,*,after: str='',limit: int=128) -> tuple[Refund,...]:
        if after:identifier(after)
        if type(limit) is not int or not 1<=limit<=min(128,self.store.policy.maximum_page_size):raise ValidationError(4005)
        with self.store._read() as db:
            if self._invoice(db,invoice) is None:raise ValidationError(4005)
            ids=[r[0] for r in db.execute('SELECT id FROM m_refunds WHERE instance=? AND merchant=? AND invoice=? AND id>? ORDER BY id LIMIT ?',(self.instance,self.merchant,invoice,after,limit))]
        return tuple(self.get_refund(value) for value in ids)

    def balance(self,invoice: str) -> RefundBalance:
        eligible=self.settlement.settlement(invoice)
        with self.store._read() as db:_,budget=self._budget(db,invoice)
        reserved,submitted=map(_total,(budget['reserved'],budget['submitted']))
        hold=budget['holds']>0 or (eligible.current and reserved>eligible.current_eligible_units)
        available=None if not eligible.current or hold else eligible.current_eligible_units-reserved
        return RefundBalance(eligible.current_eligible_units,reserved,submitted,available,hold)

    def preview(self,invoice: str,*,destination: Address,amount: Amount,fee_limits: FeeLimits,rate: FeeRate) -> RefundPreview:
        self._terms(invoice,destination,amount,fee_limits)
        if type(rate) is not FeeRate or rate>fee_limits.maximum_rate:raise FinancialSafetyError(8007)
        self._authority(active=True);self.engine.accounting.require_ready()
        balance=self.balance(invoice)
        if balance.available_units is None or amount.units>balance.available_units:raise FinancialSafetyError(8011)
        registry=self.engine.registry;_,client,_=registry._binding(self.finance_wallet)
        tip=client.rpc.call('getbestblockhash')
        values=UTXOClient(client.rpc).wallet_candidates(minimum_confirmations=1,maximum_outputs=1000,eligible_only=True).outputs
        candidates=[dict(txid=u.outpoint.txid,vout=u.outpoint.index,units=u.amount.units,script=u.script_pub_key.raw.hex()) for u in values]
        candidates=self.store.unreserved_candidates(self.merchants.identity.network.genesis_hash,candidates)
        chosen,metrics=economical_inputs(registry,client,candidates,amount.units+fee_limits.maximum_fee.units)
        # Existing SDK4 selection constants; two supported 34-byte outputs.
        stripped=95+len(compact(len(chosen)))+41*len(chosen)
        serialized=97+len(compact(len(chosen)))+metrics['estimated_input_bytes']
        fee=FeeQuote(rate,FeeSize(serialized,stripped,metrics['estimated_verification_cost']))
        fee_limits.validate(fee.fee,fee.size.effective)
        if client.rpc.call('getbestblockhash')!=tip:raise FinancialSafetyError(8016)
        return RefundPreview(invoice,destination,amount,balance,fee,tip)

    def _terms(self,invoice,destination,amount,limits):
        identifier(invoice)
        if (type(destination) is not Address or destination.network!=self.merchants.identity.network
                or type(amount) is not Amount or not amount.units or type(limits) is not FeeLimits):raise ValidationError(4005)
        return dict(invoice_id=invoice,wallet_id=self.finance_wallet,destination=destination.text,script=destination.script_pub_key.hex(),
            amount_base_units=str(amount.units),maximum_fee_base_units=str(limits.maximum_fee.units),
            maximum_rate=[limits.maximum_rate.numerator,limits.maximum_rate.denominator])

    def _event(self,db,refund,invoice,kind,payload):
        current=self._invoice(db,invoice)
        if current is None or current.revision>=MAX_UTC:raise FinancialSafetyError(8011)
        revision=current.revision+1
        self.settlement.monitor.lifecycle._event(db,kind,invoice,revision,dict(refund_id=refund,**payload),int(time.time()))
        db.execute('UPDATE m_invoices SET revision=? WHERE instance=? AND merchant=? AND id=?',(revision,self.instance,self.merchant,invoice))

    def authorize(self,refund: str,invoice: str,*,destination: Address,amount: Amount,fee_limits: FeeLimits,approval_evidence=None,authorize: bool=False) -> Refund:
        # One active intent on this controller; do not concurrently invoke its
        # existing accounting monitor. Cross-worker budgets remain transactional.
        if not self._authorization_lock.acquire(blocking=False):raise ResourceError(9011)
        try:return self._authorize(refund,invoice,destination=destination,amount=amount,fee_limits=fee_limits,approval_evidence=approval_evidence,authorize=authorize)
        finally:self._authorization_lock.release()

    def _authorize(self,refund,invoice,*,destination,amount,fee_limits,approval_evidence,authorize):
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(refund);terms=self._terms(invoice,destination,amount,fee_limits)
        terms['approval_digest']=_hash(approval_evidence);encoded=canonical(terms)
        with self.store._read() as db:prior=self._row(db,refund)
        if prior is not None:
            if prior[1]!=encoded:raise FinancialSafetyError(8018)
            if prior[2]!='RESERVED':return self.get_refund(refund)
        else:
            self._authority(active=True);self.engine.accounting.require_ready()
            snapshot=self.settlement.source.snapshot()
            with self.store._atomic() as db:
                self.merchants._merchant(db,self.merchant,active=True)
                # Recheck idempotency and the source projection under the budget lock.
                prior=self._row(db,refund)
                if prior is not None:
                    if prior[1]!=encoded:raise FinancialSafetyError(8018)
                else:
                    record=self._invoice(db,invoice);_,checkpoint=self.settlement._checkpoint(db)
                    if (record is None or record.wallet_id!=self.settlement.source.wallet_id
                            or not self.settlement._ready(db,snapshot) or not checkpoint['complete']
                            or checkpoint['stamp']!=snapshot.stamp() or self.settlement._due(db,snapshot.height,1)):raise FinancialSafetyError(8011)
                    row=db.execute('SELECT units FROM m_settlement_totals WHERE instance=? AND merchant=? AND invoice=?',(self.instance,self.merchant,invoice)).fetchone()
                    eligible=0 if row is None else _total(row[0]);revision,budget=self._budget(db,invoice)
                    reserved=_total(budget['reserved'])
                    if budget['holds'] or reserved+amount.units>eligible:raise FinancialSafetyError(8007)
                    operation='merchant-refund-'+_hash([self.instance,self.merchant,refund])
                    db.execute("INSERT INTO m_refunds VALUES (?,?,?,?,?,'RESERVED',?)",(self.instance,self.merchant,refund,invoice,encoded,operation))
                    budget['reserved']=str(reserved+amount.units)
                    self._save(db,self._name('budget',invoice),revision,budget)
        # Reservation precedes engine authorization. Any failure retains the budget;
        # a retry can only authorize the same exact operation and financial terms.
        original=self.get_refund(refund)
        if self.store.withdrawal(self.instance,original.operation_id) is not None:return self._refresh(refund)
        self._authority(active=True)
        self.engine.authorize(original.operation_id,wallet_alias=self.finance_wallet,destination=destination,amount=amount,
            fee_limits=fee_limits,approval_evidence=approval_evidence,authorize=True)
        return self._refresh(refund)

    def _refresh(self,refund):
        original=self.get_refund(refund);row=self.store.withdrawal(self.instance,original.operation_id)
        if row is None:return original
        approved=row['approved'];terms=original.terms
        if (approved['wallet_alias']!=self.finance_wallet or approved['destination']!=terms['destination']
                or str(approved['units'])!=terms['amount_base_units'] or approved['script']!=terms['script']
                or str(approved['maximum_network_fee'])!=terms['maximum_fee_base_units']
                or tuple(approved['maximum_rate'])!=tuple(terms['maximum_rate'])):raise FinancialSafetyError(8011)
        with self.store._atomic() as db:
            row=self.store._withdrawal_row(db,self.instance,original.operation_id)
            if row is None:raise FinancialSafetyError(8011)
            current=self._row(db,refund);name=self._name('operation',refund)
            revision,projection=self._checkpoint(db,name,dict(state='RESERVED',authorized=False,submitted=False,txid=None,hold=False,cancelled=False))
            budget_revision,budget=self._budget(db,original.invoice_id)
            amount=_total(terms['amount_base_units']);was_submitted=projection['submitted']
            submitted=was_submitted or row['state'] in ('SUBMITTED','CONFIRMED')
            hold=row['state'] in ('RECONCILIATION_REQUIRED','SUBMISSION_PREPARED')
            if submitted and not was_submitted:budget['submitted']=str(_total(budget['submitted'])+amount)
            if row['state']=='CANCELLED' and not projection['cancelled']:
                if submitted:raise FinancialSafetyError(8011)
                budget['reserved']=str(_total(budget['reserved'])-amount)
                projection['cancelled']=True
            budget['holds']+=int(hold)-int(projection['hold'])
            if budget['holds']<0:raise FinancialSafetyError(8011)
            if not projection['authorized']:
                self._event(db,refund,original.invoice_id,'REFUND_AUTHORIZED',dict(amount_base_units=str(amount),destination=terms['destination']))
                projection['authorized']=True
            if submitted and not was_submitted:self._event(db,refund,original.invoice_id,'REFUND_SUBMITTED',dict(txid=row['txid'],amount_base_units=str(amount)))
            if row['state']=='CONFIRMED' and projection['state']!='CONFIRMED':self._event(db,refund,original.invoice_id,'REFUND_CONFIRMED',dict(txid=row['txid'],confirmations_minimum=1,finality_guaranteed=False))
            if hold and not projection['hold']:self._event(db,refund,original.invoice_id,'RECONCILIATION_REQUIRED',dict(operation_id=original.operation_id,reason='REFUND_ENGINE_HOLD'))
            projection.update(state=row['state'],txid=row['txid'],submitted=submitted,hold=hold)
            self._save(db,name,revision,projection);self._save(db,self._name('budget',original.invoice_id),budget_revision,budget)
            db.execute('UPDATE m_refunds SET state=? WHERE instance=? AND merchant=? AND id=?',(row['state'],self.instance,self.merchant,refund))
        return self.get_refund(refund)

    def claim(self,refund: str) -> OperationClaim:
        original=self.get_refund(refund);self._authority(active=True)
        if self.balance(original.invoice_id).available_units is None:raise FinancialSafetyError(8011)
        claim=self.engine.claim(original.operation_id);self._refresh(refund);return claim

    def _perform(self,refund,claim,method,**kwargs):
        original=self.get_refund(refund)
        if type(claim) is not OperationClaim or claim.operation_id!=original.operation_id:raise FinancialSafetyError(8009)
        self._authority(active=method not in ('reconcile','cancel'))
        if method not in ('reconcile','cancel') and self.balance(original.invoice_id).available_units is None:raise FinancialSafetyError(8011)
        try:getattr(self.engine,method)(claim,**kwargs)
        finally:self._refresh(refund)
        return self.get_refund(refund)

    def reserve(self,refund: str,claim: OperationClaim):return self._perform(refund,claim,'reserve')
    def construct(self,refund: str,claim: OperationClaim):return self._perform(refund,claim,'construct')
    def fund(self,refund: str,claim: OperationClaim,*,rate: FeeRate,authorize=False):return self._perform(refund,claim,'fund',rate=rate,authorize=authorize)
    def sign(self,refund: str,claim: OperationClaim,*,authorize=False):return self._perform(refund,claim,'sign',authorize=authorize)
    def validate(self,refund: str,claim: OperationClaim):return self._perform(refund,claim,'validate')
    def broadcast(self,refund: str,claim: OperationClaim,*,authorize=False):return self._perform(refund,claim,'broadcast',authorize=authorize)
    def reconcile(self,refund: str,claim: OperationClaim):return self._perform(refund,claim,'reconcile')
    def cancel(self,refund: str,claim: OperationClaim,*,authorize=False):return self._perform(refund,claim,'cancel',authorize=authorize)

    def recover_submission(self,refund: str,*,authorize=False) -> OperationClaim:
        original=self.get_refund(refund);self._authority(active=False)
        claim=self.engine.recover_submission(original.operation_id,authorize=authorize)
        self._refresh(refund);return claim

    def totals(self,invoice: str):
        value=self.settlement.totals(invoice);balance=self.balance(invoice)
        return replace(value,refunded=balance.submitted_units)
