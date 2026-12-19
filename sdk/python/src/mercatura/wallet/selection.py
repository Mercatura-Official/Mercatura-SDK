# SPDX-License-Identifier: MIT
"""Bounded deterministic Standard PQ input planning and authorized reservations.

A reservation is not transaction-signing or broadcast authorization. No provider
receives private material. Plans are estimates, not final transaction fee evidence.
"""
from dataclasses import dataclass
from mercatura.amounts import Amount,FeeRate,MAX_MONEY,authorization_witness_size
from mercatura.blockchain.utxo import OutPoint,UTXOState
from mercatura.transactions.models import compact
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError,ResourceError
from .independent_store import WalletDatabase
from .storage import WalletStateStore,StoredOutput,_OUTPUT_COLUMNS,_OPERATION_COLUMNS,identifier
from .sync import WalletSynchronizer
from .keys import operation_id


@dataclass(frozen=True)
class SelectionPolicy:
    strategy: str='largest_first'
    maximum_candidates: int=4096
    maximum_inputs: int=128
    page_size: int=128

    def __post_init__(self):
        if self.strategy not in ('largest_first','oldest_first'):raise ValidationError(4001)
        for value,maximum in ((self.maximum_candidates,65536),(self.maximum_inputs,16384),(self.page_size,4096)):
            if type(value) is not int or not 1<=value<=maximum:raise ValidationError(4001)


@dataclass(frozen=True)
class SelectionPlan:
    _strategies=('largest_first','oldest_first')
    wallet_id: str
    genesis_hash: str
    outputs: tuple[StoredOutput,...]
    target: Amount
    estimated_fee: Amount
    estimated_signed_size: int
    base_size: int
    rate: FeeRate
    maximum_fee: Amount
    height: int
    block_hash: str
    revision: int
    strategy: str

    def __post_init__(self):
        import uuid
        try:
            if str(uuid.UUID(self.wallet_id))!=self.wallet_id:raise ValueError()
            identifier(self.genesis_hash);identifier(self.block_hash)
        except (ValueError,TypeError,AttributeError):raise ValidationError(4001) from None
        if type(self.outputs) is not tuple or not 1<=len(self.outputs)<=16384 or any(type(row) is not StoredOutput for row in self.outputs):raise ValidationError(4001)
        if len({row.observation.outpoint for row in self.outputs})!=len(self.outputs):raise FinancialSafetyError(8005)
        if any(type(value) is not Amount for value in (self.target,self.estimated_fee,self.maximum_fee)) or self.target.units<=0 or type(self.rate) is not FeeRate or self.strategy not in self._strategies:raise ValidationError(4001)
        for value,low,high in ((self.height,0,2147483647),(self.revision,0,2**63-2),(self.base_size,10,400000),(self.estimated_signed_size,1,8388608)):
            if type(value) is not int or not low<=value<=high:raise ValidationError(4001)

    @property
    def total(self):return Amount(sum(row.observation.amount.units for row in self.outputs))

    def approval(self):
        return dict(wallet_id=self.wallet_id,genesis_hash=self.genesis_hash,target=self.target.units,
                    estimated_fee=self.estimated_fee.units,estimated_signed_size=self.estimated_signed_size,
                    base_size=self.base_size,rate=[self.rate.numerator,self.rate.denominator],maximum_fee=self.maximum_fee.units,
                    height=self.height,block_hash=self.block_hash,revision=self.revision,strategy=self.strategy,
                    inputs=[dict(txid=row.observation.outpoint.txid,vout=row.observation.outpoint.index,units=row.observation.amount.units,version=row.version) for row in self.outputs])


@dataclass(frozen=True)
class InputReservation:
    operation: str
    claim: str
    operation_version: int
    input_sequences: tuple[int,...]
    state: str


class WalletCoinSelector:
    _plan_type=SelectionPlan
    def __init__(self,database,provider,*,policy=None):
        if type(database) is not WalletDatabase or provider.network!=database.identity.network:raise ValidationError(4001)
        self.database=database;self.provider=provider;self.store=WalletStateStore(database)
        self.policy=SelectionPolicy() if policy is None else policy
        if type(self.policy) is not SelectionPolicy:raise ValidationError(4001)
        if self.policy.maximum_inputs>database.storage_policy.mutation_batch:raise ValidationError(4001)

    @staticmethod
    def _estimate(base_size,count,rate):
        size=base_size+41*count+authorization_witness_size(count,0,0)+len(compact(count))-1+(2 if count else 0)
        try:return size,rate.fee(size)
        except ValueError:raise FinancialSafetyError(8002) from None

    def _plan_estimate(self,plan):
        return self._estimate(plan.base_size,len(plan.outputs),plan.rate)

    def plan(self,target,*,fee_rate,base_size,maximum_fee,explicit_inputs=None):
        if type(target) is not Amount or target.units<=0 or type(fee_rate) is not FeeRate or type(maximum_fee) is not Amount or type(base_size) is not int or not 10<=base_size<=400000:raise ValidationError(4001)
        marginal_size=41+authorization_witness_size(1,0,0)
        if explicit_inputs is not None:
            if type(explicit_inputs) is not tuple or not 1<=len(explicit_inputs)<=self.policy.maximum_inputs or any(type(point) is not OutPoint for point in explicit_inputs):raise ValidationError(4001)
            if len(set(explicit_inputs))!=len(explicit_inputs):raise FinancialSafetyError(8005)
        if not WalletSynchronizer(self.database,self.provider).balances().complete_at_anchor:raise WalletError(6007)
        with self.database._atomic(write=False) as db:
            state,height,block_hash,revision=db.execute('SELECT state,height,block_hash,revision FROM wallet_sync WHERE singleton=1').fetchone()
            if state!='READY':raise WalletError(6007)
            chosen=[];total=0;examined=0;cursor=None;more=False
            while examined<self.policy.maximum_candidates:
                if explicit_inputs is not None:
                    if examined:break
                    page=tuple(self.store._output(db.execute('SELECT '+_OUTPUT_COLUMNS+' FROM wallet_outputs WHERE txid=? AND vout=?',(point.txid,point.index)).fetchone()) for point in explicit_inputs)
                    if any(row is None for row in page):raise FinancialSafetyError(8004)
                else:
                    limit=min(self.policy.page_size,self.policy.maximum_candidates-examined)
                    page=self._candidate_page(db,cursor,limit)
                    more=len(page)==limit
                if not page:break
                for row in page:
                    examined+=1;old=row.observation
                    if explicit_inputs is None:cursor=(old.amount.units if self.policy.strategy=='largest_first' else old.height,row.sequence)
                    eligible=old.state=='CONFIRMED' and old.height is not None and old.height<=height and (not old.coinbase or height-old.height+1>=101) and db.execute('SELECT 1 FROM wallet_reservations WHERE output_sequence=? AND active=1',(row.sequence,)).fetchone() is None
                    eligible=eligible and db.execute('SELECT 1 FROM wallet_psbt_reservations WHERE txid=? AND vout=? AND active=1',(old.outpoint.txid,old.outpoint.index)).fetchone() is None
                    # This legacy/default policy authorizes Standard PQ only.
                    # Group-aware selection supplies its own qualified policy.
                    script=db.execute("SELECT CASE WHEN typeof(script)='blob' AND length(script)=34 THEN script END FROM wallet_addresses WHERE sequence=?",(old.address_sequence,)).fetchone()
                    eligible=eligible and script is not None and script[0] is not None and script[0][:2]==b'\x52\x20'
                    if not eligible:
                        if explicit_inputs is not None:raise WalletError(6007)
                        continue
                    # Compare exact rational marginal cost, not a rounded-up fee
                    # per input: independent rounding can discard economically
                    # useful small inputs whose combined transaction pays one fee.
                    if old.amount.units*fee_rate.denominator<=marginal_size*fee_rate.numerator:
                        if explicit_inputs is not None:raise FinancialSafetyError(8003)
                        continue
                    chosen.append(row);total+=old.amount.units
                    if total>MAX_MONEY:raise FinancialSafetyError(8006)
                    size,fee=self._estimate(base_size,len(chosen),fee_rate)
                    if size>self.database.storage_policy.maximum_transaction_bytes:raise ResourceError(9008)
                    if fee>maximum_fee:raise FinancialSafetyError(8002)
                    if total>=target.units+fee.units and (explicit_inputs is None or len(chosen)==len(explicit_inputs)):
                        return SelectionPlan(self.database.identity.wallet_id,self.database.identity.network.genesis_hash,tuple(chosen),target,fee,size,base_size,fee_rate,maximum_fee,height,block_hash,revision,self.policy.strategy)
                    if len(chosen)>=self.policy.maximum_inputs:raise ResourceError(9008)
                if explicit_inputs is not None or not more:break
            if explicit_inputs is None and more and examined>=self.policy.maximum_candidates:raise ResourceError(9008)
            raise FinancialSafetyError(8003)

    def _candidate_page(self,db,cursor,limit):
        if self.policy.strategy=='largest_first':
            prefix='SELECT '+_OUTPUT_COLUMNS+" FROM wallet_outputs INDEXED BY selection_largest WHERE state='CONFIRMED'"
            order=' ORDER BY amount DESC,sequence LIMIT ?'
            if cursor is None:raw=tuple(db.execute(prefix+order,(limit,)))
            else:
                # Two disjoint indexed ranges avoid scanning earlier equal-value
                # records repeatedly with a mixed-direction OR cursor predicate.
                raw=tuple(db.execute(prefix+' AND amount=? AND sequence>?'+order,(*cursor,limit)))
                if len(raw)<limit:raw+=tuple(db.execute(prefix+' AND amount<?'+order,(cursor[0],limit-len(raw))))
        else:
            prefix='SELECT '+_OUTPUT_COLUMNS+" FROM wallet_outputs INDEXED BY selection_oldest WHERE state='CONFIRMED'"
            where='' if cursor is None else ' AND (height,sequence)>(?,?)'
            raw=tuple(db.execute(prefix+where+' ORDER BY height,sequence LIMIT ?',(() if cursor is None else cursor)+(limit,)))
        return tuple(self.store._output(row) for row in raw)

    def reserve(self,operation,plan,*,wallet,intent,authorize=False):
        from .encryption import EncryptedWallet
        if authorize is not True:raise FinancialSafetyError(8007)
        operation_id(operation)
        if type(wallet) is not EncryptedWallet or wallet.database is not self.database or type(plan) is not self._plan_type or plan.wallet_id!=self.database.identity.wallet_id or plan.genesis_hash!=self.database.identity.network.genesis_hash or type(intent) is not dict:raise ValidationError(4001)
        if not 1<=len(plan.outputs)<=self.policy.maximum_inputs or len({row.sequence for row in plan.outputs})!=len(plan.outputs):raise ValidationError(4001)
        size,fee=self._plan_estimate(plan)
        if size>self.database.storage_policy.maximum_transaction_bytes:raise ResourceError(9008)
        if size!=plan.estimated_signed_size or fee!=plan.estimated_fee or fee>plan.maximum_fee or plan.total.units<plan.target.units+fee.units:raise FinancialSafetyError(8006)
        with wallet._custody():
            status=self.provider.status()
            if not status.synchronized or (status.height,status.block_hash)!=(plan.height,plan.block_hash):raise WalletError(6007)
            with self.database._atomic(write=False) as db:
                if db.execute('SELECT state,height,block_hash,revision FROM wallet_sync WHERE singleton=1').fetchone()!=('READY',plan.height,plan.block_hash,plan.revision):raise WalletError(6011)
                scripts={row.sequence:db.execute('SELECT script FROM wallet_addresses WHERE sequence=?',(row.observation.address_sequence,)).fetchone() for row in plan.outputs}
            for row in plan.outputs:
                old=row.observation;observed=self.provider.unspent(old.outpoint)
                if observed.state!=UTXOState.UNSPENT or observed.best_block_hash!=plan.block_hash or observed.amount!=old.amount or observed.coinbase!=old.coinbase or observed.script_pub_key is None or scripts[row.sequence]!=(observed.script_pub_key.raw,) or type(observed.confirmations) is not int or observed.confirmations<(101 if old.coinbase else 1) or plan.height-observed.confirmations+1!=old.height:raise WalletError(6007)
            if self.provider.status().block_hash!=plan.block_hash:raise WalletError(6007)
            op=self.store.record_operation(operation,'PAYMENT',dict(intent=intent,selection=plan.approval()))
            claim=self.store._claim_once(operation,expected_version=op.version)
            # _reserve_inputs atomically rechecks exact output versions, readiness,
            # generation, global holds and concurrent reservations. No expired claim
            # or disconnected caller releases funds or grants a new execution claim.
            self.store._reserve_inputs(operation,plan.outputs,generation=wallet._generation,claim=claim,expected_sync_revision=plan.revision)
            return self.reservation(operation,claim=claim)

    def reservation(self,operation,*,claim):
        operation_id(operation)
        with self.database._atomic(write=False) as db:
            op=self.store._operation(db.execute('SELECT '+_OPERATION_COLUMNS+' FROM wallet_operations WHERE operation=?',(operation,)).fetchone())
            if op is None or op.claim!=claim or claim is None:raise WalletError(6011)
            rows=tuple(row[0] for row in db.execute('SELECT output_sequence FROM wallet_reservations WHERE operation_sequence=? AND active=1 ORDER BY sequence LIMIT ?',(op.sequence,self.policy.maximum_inputs+1)))
            if len(rows)>self.policy.maximum_inputs:raise ResourceError(9008)
            return InputReservation(operation,claim,op.version,rows,op.state)

    def cancel_unsigned(self,reservation,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8007)
        if type(reservation) is not InputReservation:raise ValidationError(4001)
        self.store._cancel_unsigned(reservation.operation,claim=reservation.claim)
