# SPDX-License-Identifier: MIT
"""Bounded group-aware planning; reuse the shared one-time reservation controller.

Fee strategies are deterministic bounded heuristics, not global optimization.
Planning grants neither spending authority nor permission to broadcast.
"""
from dataclasses import dataclass,field
import hashlib,json
from collections import Counter
from mercatura.amounts import Amount,FeeRate,FeeSize,MAX_MONEY,authorization_witness_size,authorization_cost
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import compact
from mercatura.transactions.independent import TransactionResources
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError,ResourceError
from .groups import GroupManager
from .group_storage import _uuid
from .selection import SelectionPlan,SelectionPolicy,WalletCoinSelector
from .storage import _OUTPUT_COLUMNS
from .sync import WalletSynchronizer

STRATEGIES=('automatic','prefer_mercaweave','lowest_estimated_fee','standard_only','selected_groups','manual','consolidation')


@dataclass(frozen=True)
class GroupSelectionPolicy:
    strategy: str='automatic'
    maximum_candidates: int=4096
    maximum_inputs: int=128
    page_size: int=128
    minimum_confirmations: int=1
    selected_groups: tuple[str,...]=()
    maximum_strategy_trials: int=16

    def __post_init__(self):
        if self.strategy not in STRATEGIES:raise ValidationError(4001)
        for value,maximum in ((self.maximum_candidates,65536),(self.maximum_inputs,1000),(self.page_size,4096),(self.minimum_confirmations,2147483647),(self.maximum_strategy_trials,256)):
            if type(value) is not int or not 1<=value<=maximum:raise ValidationError(4001)
        if type(self.selected_groups) is not tuple or len(self.selected_groups)>256:raise ValidationError(4001)
        for value in self.selected_groups:_uuid(value)
        if len(set(self.selected_groups))!=len(self.selected_groups):raise ValidationError(4001)
        if bool(self.selected_groups)!=(self.strategy=='selected_groups'):raise ValidationError(4001)


@dataclass(frozen=True)
class GroupInput:
    output_sequence: int
    group_id: str
    public_key: bytes=field(repr=False)
    nonce: bytes=field(repr=False)

    def __post_init__(self):
        _uuid(self.group_id)
        if type(self.output_sequence) is not int or not 1<=self.output_sequence<2**63 or type(self.public_key) is not bytes or len(self.public_key)!=1952 or type(self.nonce) is not bytes or len(self.nonce)!=32:raise ValidationError(4001)


def selection_metrics(base_size,count,group_inputs):
    grouped=len(group_inputs);keys=Counter(entry.public_key for entry in group_inputs)
    if grouped>count or len(keys)>256 or any(value>1024 for value in keys.values()):raise ResourceError(9008)
    stripped=base_size+41*count+len(compact(count))-1
    cost=authorization_cost(count-grouped,len(keys),grouped)
    return FeeSize(stripped+2+authorization_witness_size(count-grouped,len(keys),grouped),stripped,cost)


@dataclass(frozen=True)
class GroupSelectionPlan(SelectionPlan):
    _strategies=STRATEGIES
    group_inputs: tuple[GroupInput,...]=()
    resources: TransactionResources=field(default_factory=TransactionResources)
    candidate_limit_reached: bool=False

    def __post_init__(self):
        super().__post_init__()
        if type(self.group_inputs) is not tuple or any(type(item) is not GroupInput for item in self.group_inputs) or len({item.output_sequence for item in self.group_inputs})!=len(self.group_inputs) or type(self.resources) is not TransactionResources or type(self.candidate_limit_reached) is not bool:raise ValidationError(4001)
        if not {item.output_sequence for item in self.group_inputs}<={row.sequence for row in self.outputs}:raise ValidationError(4001)
        if len(self.outputs)>self.resources.maximum_inputs:raise ResourceError(9008)
        self.resources.validate(self.metrics,self.metrics.sigop_cost)

    @property
    def metrics(self) -> FeeSize:return selection_metrics(self.base_size,len(self.outputs),self.group_inputs)

    def approval(self):
        result=super().approval()
        # Bind all public authorization metadata without duplicating large public
        # keys in the bounded operation approval. Original records remain durable.
        metadata=[[entry.output_sequence,entry.group_id,entry.public_key.hex(),entry.nonce.hex()] for entry in self.group_inputs]
        result.update(group_inputs_sha256=hashlib.sha256(json.dumps(metadata,separators=(',',':')).encode('ascii')).hexdigest(),resources=dict(vars(self.resources)))
        return result


class GroupCoinSelector(WalletCoinSelector):
    _plan_type=GroupSelectionPlan

    def __init__(self,groups: GroupManager,provider,*,policy: GroupSelectionPolicy|None=None,resources: TransactionResources|None=None):
        if type(groups) is not GroupManager:raise ValidationError(4001)
        policy=GroupSelectionPolicy() if policy is None else policy
        resources=TransactionResources() if resources is None else resources
        if type(policy) is not GroupSelectionPolicy or type(resources) is not TransactionResources or policy.maximum_inputs>resources.maximum_inputs:raise ValidationError(4001)
        base_policy=SelectionPolicy(maximum_candidates=policy.maximum_candidates,maximum_inputs=policy.maximum_inputs,page_size=policy.page_size)
        super().__init__(groups.database,provider,policy=base_policy)
        self._source=WalletCoinSelector(groups.database,provider,policy=base_policy)
        self.groups=groups;self.policy=policy;self.resources=resources

    def _describe(self,db,row):
        raw=db.execute("SELECT CASE WHEN typeof(script)='blob' AND length(script)=34 THEN script END FROM wallet_addresses WHERE sequence=?",(row.observation.address_sequence,)).fetchone()
        if raw is None or raw[0] is None:raise WalletError(6008)
        script=raw[0]
        if script[:2]==b'\x52\x20':return None
        if script[:2]!=b'\x53\x20':raise WalletError(6008)
        member=db.execute("SELECT g.record_id,CASE WHEN typeof(m.nonce)='blob' AND length(m.nonce)=32 THEN m.nonce END FROM wallet_group_members m JOIN wallet_groups g ON g.sequence=m.group_sequence WHERE m.address_sequence=?",(row.observation.address_sequence,)).fetchone()
        if member is None or type(member[1]) is not bytes:raise WalletError(6008)
        group=self.groups.store._row(db,member[0])
        if group is None or group.state!='READY':raise WalletError(6007)
        if self.groups.native is None:raise WalletError(6014)
        with self.groups.native.public_key(group.public_key) as public:
            if public.mercaweave_commitment(self.database.identity.network.genesis_bytes,member[1])!=script[2:]:raise WalletError(6008)
        return GroupInput(row.sequence,group.record_id,group.public_key,member[1])

    def _eligible(self,db,row,height):
        old=row.observation
        return old.state=='CONFIRMED' and old.height is not None and height-old.height+1>=max(self.policy.minimum_confirmations,101 if old.coinbase else 1) and db.execute('SELECT 1 FROM wallet_reservations WHERE output_sequence=? AND active=1',(row.sequence,)).fetchone() is None and db.execute('SELECT 1 FROM wallet_psbt_reservations WHERE txid=? AND vout=? AND active=1',(old.outpoint.txid,old.outpoint.index)).fetchone() is None

    def _allowed(self,entry):
        if self.policy.strategy=='standard_only':return entry is None
        if self.policy.strategy=='selected_groups':return entry is not None and entry.group_id in self.policy.selected_groups
        return True

    def _plan_estimate(self,plan):
        if plan.resources!=self.resources or plan.strategy!=self.policy.strategy:raise FinancialSafetyError(8006)
        with self.database._atomic(write=False) as db:
            entries=[]
            for row in plan.outputs:
                entry=self._describe(db,row)
                if not self._allowed(entry) or not self._eligible(db,row,plan.height):raise WalletError(6007)
                if entry is not None:entries.append(entry)
        if tuple(entries)!=plan.group_inputs:raise FinancialSafetyError(8006)
        metrics=plan.metrics;self.resources.validate(metrics,metrics.sigop_cost)
        return metrics.serialized,plan.rate.fee(metrics.effective)

    def plan(self,target: Amount,*,fee_rate: FeeRate,base_size: int,maximum_fee: Amount,explicit_inputs: tuple[OutPoint,...]|None=None) -> GroupSelectionPlan:
        if type(target) is not Amount or target.units<=0 or type(fee_rate) is not FeeRate or type(maximum_fee) is not Amount or type(base_size) is not int or not 10<=base_size<=400000:raise ValidationError(4001)
        if explicit_inputs is not None:
            if type(explicit_inputs) is not tuple or not 1<=len(explicit_inputs)<=self.policy.maximum_inputs or any(type(point) is not OutPoint for point in explicit_inputs):raise ValidationError(4001)
            if len(set(explicit_inputs))!=len(explicit_inputs):raise FinancialSafetyError(8005)
        elif self.policy.strategy=='manual':raise ValidationError(4001)
        if not WalletSynchronizer(self.database,self.provider).balances().complete_at_anchor:raise WalletError(6007)
        with self.database._atomic(write=False) as db:
            state,height,anchor,revision=db.execute('SELECT state,height,block_hash,revision FROM wallet_sync WHERE singleton=1').fetchone()
            if state!='READY':raise WalletError(6007)
            for group_id in self.policy.selected_groups:
                group=self.groups.store._row(db,group_id)
                if group is None or group.state!='READY':raise WalletError(6007)
            candidates=[];cursor=None;examined=0;more=False
            while examined<self.policy.maximum_candidates:
                limit=min(self.policy.page_size,self.policy.maximum_candidates-examined)
                if explicit_inputs is not None:
                    if len(explicit_inputs)>self.policy.maximum_candidates:raise ResourceError(9008)
                    rows=tuple(self.store._output(db.execute('SELECT '+_OUTPUT_COLUMNS+' FROM wallet_outputs WHERE txid=? AND vout=?',(point.txid,point.index)).fetchone()) for point in explicit_inputs)
                    if any(row is None for row in rows):raise FinancialSafetyError(8004)
                else:rows=self._source._candidate_page(db,cursor,limit)
                for row in rows:
                    examined+=1;cursor=(row.observation.amount.units,row.sequence)
                    if not self._eligible(db,row,height):
                        if explicit_inputs is not None:raise WalletError(6007)
                        continue
                    entry=self._describe(db,row)
                    if not self._allowed(entry):
                        if explicit_inputs is not None:raise WalletError(6007)
                        continue
                    candidates.append((row,entry))
                if explicit_inputs is not None or len(rows)<limit:break
            if explicit_inputs is None and examined>=self.policy.maximum_candidates:more=bool(self._source._candidate_page(db,cursor,1))
        # Candidate data is bounded; the captured revision is rechecked atomically
        # by the inherited reservation controller before any spending claim.
        def attempt(order,*,manual=False,consolidate=False):
            chosen=[];entries=[];seen=set();seen_keys=set();uneconomic_keys=set();total=0;by_key={}
            for row,entry in order:
                if entry is not None:by_key.setdefault(entry.public_key,[]).append((row,entry))
            result=None
            for row,entry in order:
                if row.sequence in seen or entry is not None and entry.public_key in uneconomic_keys:continue
                bundle=[(row,entry)]
                if not manual and entry is not None and entry.public_key not in seen_keys:bundle=by_key[entry.public_key]
                trial=[];trial_entries=[];units=0;baseline=selection_metrics(base_size,len(chosen),tuple(entries)).effective if chosen else base_size
                for candidate,authorization in bundle:
                    if candidate.sequence in seen:continue
                    trial.append(candidate);units+=candidate.observation.amount.units
                    if authorization is not None:trial_entries.append(authorization)
                    metrics=selection_metrics(base_size,len(chosen)+len(trial),tuple(entries+trial_entries))
                    if manual or units*fee_rate.denominator>(metrics.effective-baseline)*fee_rate.numerator:break
                if not trial:continue
                if len(chosen)+len(trial)>self.policy.maximum_inputs:raise ResourceError(9008)
                self.resources.validate(metrics,metrics.sigop_cost)
                if metrics.serialized>self.database.storage_policy.maximum_transaction_bytes:raise ResourceError(9008)
                if not manual and units*fee_rate.denominator<=(metrics.effective-baseline)*fee_rate.numerator:
                    if entry is not None:uneconomic_keys.add(entry.public_key)
                    continue
                chosen.extend(trial);entries.extend(trial_entries);seen.update(item.sequence for item in trial);total+=units
                seen_keys.update(value.public_key for value in trial_entries)
                if total>MAX_MONEY:raise FinancialSafetyError(8006)
                fee=fee_rate.fee(metrics.effective)
                if fee>maximum_fee:raise FinancialSafetyError(8002)
                if total>=target.units+fee.units:
                    result=GroupSelectionPlan(self.database.identity.wallet_id,self.database.identity.network.genesis_hash,tuple(chosen),target,fee,metrics.serialized,base_size,fee_rate,maximum_fee,height,anchor,revision,self.policy.strategy,tuple(entries),self.resources,more)
                    if not manual and not consolidate:return result
                else:result=None
            return result
        orders=[candidates]
        grouped={}
        for pair in candidates:
            if pair[1] is not None:grouped.setdefault(pair[1].public_key,[]).append(pair)
        groups=sorted(grouped.values(),key=lambda members:(-sum(row.observation.amount.units for row,_ in members),members[0][0].sequence))
        if explicit_inputs is None:
            if self.policy.strategy=='prefer_mercaweave':orders=[[pair for group in groups for pair in group]+[pair for pair in candidates if pair[1] is None]]
            elif self.policy.strategy in ('automatic','lowest_estimated_fee'):
                orders+=[[pair for pair in candidates if pair[1] is None],[pair for group in groups for pair in group]+[pair for pair in candidates if pair[1] is None]]+groups[:self.policy.maximum_strategy_trials]
        orders=orders[:self.policy.maximum_strategy_trials]
        plans=[];failures=[]
        for order in orders:
            try:
                result=attempt(order,manual=explicit_inputs is not None,consolidate=self.policy.strategy=='consolidation')
                if result is not None:plans.append(result)
            except (ResourceError,FinancialSafetyError) as error:failures.append(error)
        if plans:return min(plans,key=lambda plan:(plan.estimated_fee.units,len(plan.outputs),tuple(row.sequence for row in plan.outputs)))
        if failures:raise failures[0]
        if more:raise ResourceError(9008)
        raise FinancialSafetyError(8003)

    def reserve(self,operation,plan,*,wallet,intent,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8007)
        if wallet is None or wallet is not self.groups.wallet or type(plan) is not GroupSelectionPlan:raise WalletError(6014)
        with wallet._custody():
            with wallet.session._private_material() as master:
                for group_id in sorted({entry.group_id for entry in plan.group_inputs}):
                    group=self.groups.store.lookup(group_id)
                    if group is None or group.origin not in ('DERIVED','RECOVERED'):raise WalletError(6014)
                    secret,public=master.derive_mercaweave(self.database.identity.network.genesis_bytes,group.account,group.purpose,group.group_index,require_lock=wallet.session._requires_locked_memory)
                    try:
                        with public:
                            if public.export()!=group.public_key:raise WalletError(6008)
                    finally:secret.close()
            return super().reserve(operation,plan,wallet=wallet,intent=intent,authorize=True)
