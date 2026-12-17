# SPDX-License-Identifier: MIT
"""Configurable conservative credit eligibility, never external ledger crediting."""
from dataclasses import dataclass
from mercatura.amounts import Amount
from mercatura.errors import ValidationError,FinancialSafetyError


@dataclass(frozen=True)
class ConfirmationTier:
    minimum_amount: Amount
    confirmations: int
    def __post_init__(self):
        if type(self.minimum_amount) is not Amount or self.minimum_amount.units==0:raise ValidationError(4005)
        if type(self.confirmations) is not int or not 1<=self.confirmations<=1000000:raise ValidationError(4005)


@dataclass(frozen=True)
class ConfirmationPolicy:
    confirmations: int=24
    tiers: tuple[ConfirmationTier,...]=()
    minimum_deposit: Amount=Amount(0)
    def __post_init__(self):
        if type(self.confirmations) is not int or not 1<=self.confirmations<=1000000:raise ValidationError(4005)
        if type(self.minimum_deposit) is not Amount or type(self.tiers) is not tuple or len(self.tiers)>128:raise ValidationError(4005)
        amount=0;count=self.confirmations
        for tier in self.tiers:
            if type(tier) is not ConfirmationTier or tier.minimum_amount.units<=amount or tier.confirmations<count:raise ValidationError(4005)
            amount=tier.minimum_amount.units;count=tier.confirmations

    def to_dict(self):
        return dict(confirmations=self.confirmations,minimum_deposit=self.minimum_deposit.units,
            tiers=[dict(minimum_amount=t.minimum_amount.units,confirmations=t.confirmations) for t in self.tiers],
            zero_confirmation_settlement=False,coinbase_consensus_next_candidate=100,coinbase_normal_wallet=101)

    def required(self,amount,*,coinbase=False):
        if type(amount) is not Amount or type(coinbase) is not bool:raise ValidationError(4005)
        count=self.confirmations
        for tier in self.tiers:
            if amount>=tier.minimum_amount:count=tier.confirmations
        return max(count,101 if coinbase else 1)

    def evaluate(self,amount,observation,*,coinbase=False,accounting_ready=False):
        if type(amount) is not Amount or type(coinbase) is not bool or type(accounting_ready) is not bool or type(observation) is not dict:raise ValidationError(4005)
        count=observation.get('confirmations');active=observation.get('active_chain')
        if count is not None and (type(count) is not int or not -2**31<=count<2**31):raise ValidationError(4005)
        if active is not None and type(active) is not bool:raise ValidationError(4005)
        required=self.required(amount,coinbase=coinbase)
        below=amount<self.minimum_deposit
        consensus=coinbase and count is not None and count>=100 and active is True
        wallet=coinbase and count is not None and count>=101 and active is True
        if not accounting_ready:state='SUSPENDED'
        elif count is None or active is None or observation.get('status')=='UNKNOWN':state='UNKNOWN'
        elif count<0 or observation.get('status') in ('CONFLICTED','REPLACED'):state='CONFLICTED'
        elif below:state='BELOW_MINIMUM'
        elif active is True and count>=required and observation.get('status')=='CONFIRMED':state='ELIGIBLE'
        else:state='PENDING'
        return dict(state=state,eligible=state=='ELIGIBLE',units=amount.units,required_confirmations=required,
            observed_confirmations=count,below_minimum=below,coinbase=coinbase,
            coinbase_consensus_next_candidate=consensus,coinbase_normal_wallet=wallet)


class SettlementEngine:
    def __init__(self,monitor,*,policy=None):
        self.monitor=monitor;self.store=monitor.store;self.instance=monitor.instance;self.alias=monitor.alias
        self.policy=ConfirmationPolicy(monitor.exchange.policy.deposit_confirmations) if policy is None else policy
        if type(self.policy) is not ConfirmationPolicy:raise ValidationError(4005)
        self.store.bind_settlement_policy(self.instance,self.alias,self.policy.to_dict())

    def advance(self,*,maximum_rows=128):
        """Process a bounded durable batch; no full historical result allocation."""
        if type(maximum_rows) is not int or not 1<=maximum_rows<=self.store.policy.maximum_page_size:raise ValidationError(4005)
        try:
            self.store.begin_settlement_work(self.instance,self.alias)
            self.store.flush_settlement_notice(self.instance,self.alias)
            status=self.monitor.poll()
            if status['status']!='READY':
                self.store.suspend_settlements(self.instance,self.alias)
                return dict(self.store.settlement_work_state(self.instance,self.alias),complete=False,processed=0)
            def evaluate(deposit):
                result=self.policy.evaluate(Amount(deposit['units']),deposit['observation'],coinbase=deposit['coinbase'],accounting_ready=True)
                return dict(genesis=deposit['genesis'],txid=deposit['txid'],vout=deposit['vout'],**result)
            if self.monitor.rpc.call('getbestblockhash')!=status['tip']:raise FinancialSafetyError(8008)
            result=self.store.advance_settlement_work(self.instance,self.alias,status['tip'],maximum_rows,evaluate)
            if self.monitor.rpc.call('getbestblockhash')!=status['tip']:raise FinancialSafetyError(8008)
            return result
        except Exception:
            self.store.suspend_settlements(self.instance,self.alias)
            raise

    def poll(self):
        # Compatibility convenience: bounded materialized legacy result. Scalable
        # integrations use advance and indexed point/page reads instead.
        self.advance()
        return self.store.settlements(self.instance,self.alias)
