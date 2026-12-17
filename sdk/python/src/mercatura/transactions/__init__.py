# SPDX-License-Identifier: MIT
"""Explicit Core-backed construction, signing, testing and durable submission."""
import base64
from dataclasses import dataclass,field
from decimal import Decimal
from mercatura.addresses import Address
from mercatura.amounts import Amount,FeeLimits,FeeRate,transaction_balance
from mercatura.errors import (MercaturaError,FinancialSafetyError,CompatibilityError,
                              ValidationError,ExecutionState,CoreRPCError)
from mercatura.rpc.models import field_value,freeze,hash_identifier,hex_bytes
from .models import (TransactionID,WitnessTransactionID,TransactionState,TransactionInput,
                     TransactionOutput,Transaction,SpentOutput,TransactionStatus,MAX_RAW_BYTES,uint)
from .journal import SubmissionJournal,JournalStoragePolicy
from .readiness import WalletReadiness,require_ready


@dataclass(frozen=True)
class FundedTransaction:
    transaction: Transaction
    fee: Amount
    change_position: int


@dataclass(frozen=True)
class SigningResult:
    transaction: Transaction
    complete: bool


@dataclass(frozen=True)
class PSBTResult:
    psbt: str=field(repr=False)
    complete: bool | None=None
    transaction: Transaction | None=None
    fee: Amount | None=None
    change_position: int | None=None
    def __post_init__(self):
        _psbt(self.psbt)


def _psbt(value):
    if type(value) is not str or not 1<=len(value)<=12*1024*1024:raise ValidationError(4005)
    try:data=base64.b64decode(value,validate=True)
    except ValueError:raise ValidationError(4005) from None
    if not data.startswith(b'psbt\xff'):raise ValidationError(4005)
    return value


def _authorize(value):
    if value is not True:raise FinancialSafetyError(8001,execution_state=ExecutionState.NOT_SUBMITTED)


def _rate(rate):
    if type(rate) is not FeeRate or rate.numerator==0:raise ValidationError(4005)
    scaled,remainder=divmod(rate.numerator*1000,rate.denominator)
    if remainder:raise ValueError('wallet fee_rate requires exact thousandth base units/vB')
    return Decimal(f'{scaled//1000}.{scaled%1000:03d}')


class TransactionClient:
    def __init__(self,rpc,journal: SubmissionJournal):
        if type(journal) is not SubmissionJournal:raise FinancialSafetyError(8014,execution_state=ExecutionState.NOT_SUBMITTED)
        self.rpc=rpc;self.journal=journal

    def _scope(self):
        n=self.rpc.endpoint.network
        return dict(network=n.network.value,genesis=n.genesis_hash,
                    signet_challenge=n.expected_signet_challenge.hex() if n.expected_signet_challenge else None,
                    mercahash_v2_height=n.mercahash_v2_height,mercaweave_height=n.mercaweave_height,
                    witness_resource_height=n.witness_resource_height,wallet=self.rpc.endpoint.wallet)

    def _operation(self,method,params,operation_id,kind,evidence,decode=lambda value:value):
        self.journal.prepare(operation_id,kind,dict(scope=self._scope(),**evidence))
        try:
            response=self.rpc._controlled_call(method,params)
        except MercaturaError as error:
            self.journal.record(operation_id,error.execution_state.value)
            raise
        except Exception:
            self.journal.record(operation_id,'AMBIGUOUS')
            raise FinancialSafetyError(8017) from None
        try:
            result=decode(response)
        except Exception:
            # A subsequent read or local decoder failure cannot establish that the
            # original mutation was rejected or never transmitted.
            self.journal.record(operation_id,'AMBIGUOUS')
            raise FinancialSafetyError(8017) from None
        self.journal.record(operation_id,'COMPLETED')
        return result

    def _address(self,address):
        if type(address) is not Address or address.network!=self.rpc.endpoint.network:raise CompatibilityError(5001)
        return address.text

    def _draft(self,inputs,outputs,locktime,replaceable):
        if type(inputs) is not tuple or len(inputs)>1000 or any(type(i) is not TransactionInput for i in inputs):raise ValidationError(4005)
        if len(set(i.outpoint for i in inputs))!=len(inputs):raise FinancialSafetyError(8005,execution_state=ExecutionState.NOT_SUBMITTED)
        if type(outputs) is not tuple or not 1<=len(outputs)<=1000 or any(type(o) is not TransactionOutput for o in outputs):raise ValidationError(4005)
        addresses=[self._address(o.address) for o in outputs]
        if len(set(addresses))!=len(addresses):
            # Core ParseOutputs rejects repeated destinations: never combine payments.
            raise CompatibilityError(5009,execution_state=ExecutionState.NOT_SUBMITTED)
        from mercatura.amounts import checked_total
        checked_total(o.amount for o in outputs)
        uint(locktime)
        if type(replaceable) is not bool:raise ValidationError(4005)
        return [[i.to_rpc() for i in inputs],[{a:o.amount} for a,o in zip(addresses,outputs)],locktime,replaceable]

    def construct(self,inputs: tuple[TransactionInput,...],outputs: tuple[TransactionOutput,...],*,locktime=0,replaceable=False):
        params=self._draft(inputs,outputs,locktime,replaceable)
        value=self.rpc._controlled_call('createrawtransaction',params)
        hex_bytes(value,maximum_bytes=MAX_RAW_BYTES)
        transaction=self.decode(value)
        if (transaction.inputs!=inputs or transaction.locktime!=locktime
                or [(o.amount,o.script) for o in transaction.outputs]!=[(o.amount,o.address.script_pub_key) for o in outputs]):
            raise ValidationError(4005)
        return value

    def decode(self,raw):
        hex_bytes(raw,maximum_bytes=MAX_RAW_BYTES)
        return Transaction.from_rpc(self.rpc.call('decoderawtransaction',[raw]),raw)

    def construct_ordered(self,inputs,outputs,*,locktime=0):
        from .ordered import ordered_unsigned
        raw=ordered_unsigned(self.rpc.endpoint.network,inputs,outputs,locktime=locktime)
        transaction=self.decode(raw)
        if (transaction.inputs!=inputs or transaction.locktime!=locktime or transaction.version!=2
                or [(o.amount,o.script) for o in transaction.outputs]!=[(o.amount,o.address.script_pub_key) for o in outputs]):raise FinancialSafetyError(8006)
        return raw

    def psbt_convert(self,raw,*,limits,operation_id,authorize=False):
        """Core conversion and wallet metadata enrichment explicitly without signing."""
        _authorize(authorize)
        original=self.decode(raw)
        if not 1<=len(original.inputs)<=1000 or not 1<=len(original.outputs)<=1000 or any(i.script_sig or i.witness or i.coinbase for i in original.inputs):raise ValidationError(4005)
        balance=self._limits(original,limits)
        require_ready(self.rpc,mercaweave=self._mercaweave(original))
        psbt=_psbt(self.rpc._controlled_call('converttopsbt',[raw,False,False]))
        before=field_value(self.rpc.call('decodepsbt',[psbt]),'tx',dict)
        if Transaction.from_rpc(before,raw).txid!=original.txid:raise FinancialSafetyError(8006)
        def validate(value):
            result=_psbt(field_value(value,'psbt',str));complete=field_value(value,'complete',bool)
            decoded=self.rpc.call('decodepsbt',[result])
            if field_value(decoded,'tx',dict)!=before:raise FinancialSafetyError(8006)
            after,_=self._psbt_accounting(decoded,limits)
            if after!=balance:raise FinancialSafetyError(8006)
            return PSBTResult(result,complete=complete,fee=balance.fee)
        # Existing journal processing category; evidence explicitly distinguishes
        # metadata-only enrichment from signing. No automatic mutation retry.
        return self._operation('walletprocesspsbt',[psbt,False,'DEFAULT',True,False],operation_id,'psbt_sign',dict(psbt=psbt,sign=False,raw=raw),validate)

    def raw_transaction(self,txid: TransactionID,*,block_hash=None):
        if type(txid) is not TransactionID:raise ValidationError(4013)
        params=[txid.value,False]
        if block_hash is not None:params.append(hash_identifier(block_hash))
        return self.decode(self.rpc.call('getrawtransaction',params))

    def wallet_transaction(self,txid: TransactionID):
        from mercatura.rpc.models import WalletTransaction
        if type(txid) is not TransactionID:raise ValidationError(4013)
        return WalletTransaction.from_rpc(self.rpc.call('gettransaction',[txid.value]))

    def status(self,txid: TransactionID,*,required_confirmations=1):
        uint(required_confirmations,1000000)
        if required_confirmations==0:raise ValidationError(4005)
        tip=hash_identifier(self.rpc.call('getbestblockhash'))
        state=TransactionState.UNKNOWN;confirmations=None;block=None;source='wallet'
        try:
            value=self.wallet_transaction(txid)
        except CoreRPCError as error:
            if error.core_rpc_code not in (-5,-18,-19):raise
        else:
            confirmations=value.confirmations
            block=value.additional_fields.get('blockhash')
            if block is not None:block=hash_identifier(block)
            if confirmations<0:state=TransactionState.CONFLICTED
            elif confirmations>=required_confirmations:state=TransactionState.CONFIRMATION_REQUIREMENT_MET
            elif confirmations>0:state=TransactionState.CONFIRMED
        if state==TransactionState.UNKNOWN:
            source='wallet+mempool'
            if txid.value in self.rpc.call('getrawmempool'):state=TransactionState.MEMPOOL_OBSERVED
        if self.rpc.call('getbestblockhash')!=tip:raise FinancialSafetyError(8008)
        return TransactionStatus(txid,state,confirmations,block,tip,source)

    def estimate_rate(self,confirmation_target=6):
        if type(confirmation_target) is not int or not 1<=confirmation_target<=1008:raise ValidationError(4005)
        result=self.rpc.call('estimatesmartfee',[confirmation_target,'CONSERVATIVE'])
        # An unavailable estimate stays unavailable; never choose a fallback fee.
        if 'feerate' not in result:return None
        return FeeRate(Amount.from_rpc(result['feerate']).units,1000)

    def spent_outputs(self,transaction):
        result=[]
        for item in transaction.inputs:
            if item.coinbase:raise ValidationError(4005)
            previous=self.rpc.call('gettxout',[item.outpoint.txid,item.outpoint.index,True])
            if previous is None:raise FinancialSafetyError(8008,execution_state=ExecutionState.NOT_SUBMITTED)
            tip=previous.get('bestblock')
            result.append(SpentOutput(item.outpoint,Amount.from_rpc(previous.get('value')),
                hex_bytes(previous.get('scriptPubKey',{}).get('hex')),None if tip is None else hash_identifier(tip)))
        return tuple(result)

    def _accounting(self,transaction):
        # Null/missing prevouts refuse accounting; never infer a zero input.
        inputs=[(str(item.outpoint),item.amount) for item in self.spent_outputs(transaction)]
        return transaction_balance(inputs,(o.amount for o in transaction.outputs))

    def _mercaweave(self,transaction):
        if any(o.script[:2]==b'\x53\x20' for o in transaction.outputs):return True
        for item in transaction.inputs:
            value=self.rpc.call('gettxout',[item.outpoint.txid,item.outpoint.index,True])
            if value is None:raise FinancialSafetyError(8008,execution_state=ExecutionState.NOT_SUBMITTED)
            if value.get('scriptPubKey',{}).get('hex','').startswith('5320'):return True
        return False

    def _limits(self,transaction,limits):
        if type(limits) is not FeeLimits:raise ValidationError(4005)
        balance=self._accounting(transaction)
        limits.validate(balance.fee,transaction.metrics.serialized)
        return balance

    def _options(self,change,rate,limits,change_position,add_inputs,spending_mode):
        if type(limits) is not FeeLimits or type(rate) is not FeeRate or rate>limits.maximum_rate:raise FinancialSafetyError(8007,execution_state=ExecutionState.NOT_SUBMITTED)
        if type(add_inputs) is not bool or spending_mode not in ('automatic','v2','v3'):raise ValidationError(4005)
        options=dict(changeAddress=self._address(change),fee_rate=_rate(rate),add_inputs=add_inputs,
                     lockUnspents=False,replaceable=False,spending_mode=spending_mode)
        if change_position is not None:options['changePosition']=uint(change_position,1000)
        return options

    def fund(self,raw,*,change: Address,rate: FeeRate,limits: FeeLimits,operation_id: str,
             authorize=False,change_position=None,add_inputs=False,spending_mode='automatic'):
        _authorize(authorize)
        hex_bytes(raw,maximum_bytes=MAX_RAW_BYTES)
        options=self._options(change,rate,limits,change_position,add_inputs,spending_mode)
        require_ready(self.rpc,mercaweave=spending_mode=='v3')
        # An empty input vector is supported only for deliberate Core coin selection.
        original=self.rpc.call('decoderawtransaction',[raw])
        original_outputs=field_value(original,'vout',list)
        original_inputs=field_value(original,'vin',list)
        def validate(value):
            transaction=self.decode(field_value(value,'hex',str))
            fee=Amount.from_rpc(value.get('fee'));position=field_value(value,'changepos',int)
            if position < -1 or position>=len(transaction.outputs):raise ValidationError(4005)
            if change_position is not None and position not in (-1,change_position):raise ValidationError(4005)
            if position>=0 and transaction.outputs[position].script!=change.script_pub_key:raise ValidationError(4005)
            actual=[(o.amount,o.script) for o in transaction.outputs if o.index!=position]
            expected=[(Amount.from_rpc(o.get('value')),hex_bytes(o['scriptPubKey']['hex'])) for o in original_outputs]
            if actual!=expected:raise ValidationError(4005)
            before=[(i.get('txid'),i.get('vout'),i.get('sequence')) for i in original_inputs]
            after=[(i.outpoint.txid,i.outpoint.index,i.sequence) for i in transaction.inputs]
            if any(i not in after for i in before) or not add_inputs and before!=after:raise ValidationError(4005)
            if transaction.version!=original.get('version') or transaction.locktime!=original.get('locktime'):raise ValidationError(4005)
            if self._limits(transaction,limits).fee!=fee:raise FinancialSafetyError(8006)
            return FundedTransaction(transaction,fee,position)
        return self._operation('fundrawtransaction',[raw,options],operation_id,'fund',dict(raw=raw,change=change.text),validate)

    def sign(self,raw,*,limits: FeeLimits,operation_id: str,authorize=False):
        _authorize(authorize)
        transaction=self.decode(raw);self._limits(transaction,limits)
        require_ready(self.rpc,mercaweave=self._mercaweave(transaction))
        def validate(value):
            signed=self.decode(field_value(value,'hex',str));complete=field_value(value,'complete',bool)
            if (signed.inputs!=transaction.inputs or signed.outputs!=transaction.outputs
                    or signed.version!=transaction.version or signed.locktime!=transaction.locktime):raise ValidationError(4005)
            self._limits(signed,limits)
            return SigningResult(signed,complete)
        return self._operation('signrawtransactionwithwallet',[raw],operation_id,'sign',dict(raw=raw),validate)

    def psbt_create(self,inputs,outputs,*,locktime=0):
        params=self._draft(inputs,outputs,locktime,False)
        return PSBTResult(_psbt(self.rpc._controlled_call('createpsbt',params)))

    def psbt_inspect(self,psbt,*,analyze=False):
        if type(analyze) is not bool:raise ValidationError(4005)
        value=self.rpc.call('analyzepsbt' if analyze else 'decodepsbt',[_psbt(psbt)])
        if type(value) is not dict:raise ValidationError(4005)
        return freeze(value)

    def _psbt_accounting(self,decoded,limits):
        tx=field_value(decoded,'tx',dict);inputs=field_value(tx,'vin',list);outputs=field_value(tx,'vout',list)
        entries=field_value(decoded,'inputs',list)
        if not 1<=len(inputs)<=1000 or not 1<=len(outputs)<=1000 or len(inputs)!=len(entries):raise ValidationError(4005)
        incoming=[];mercaweave=False
        from mercatura.blockchain.utxo import OutPoint
        for point,item in zip(inputs,entries):
            outpoint=OutPoint(field_value(point,'txid',str),field_value(point,'vout',int))
            previous=self.rpc.call('gettxout',[outpoint.txid,outpoint.index,True])
            if previous is None:raise FinancialSafetyError(8008,execution_state=ExecutionState.NOT_SUBMITTED)
            amount=Amount.from_rpc(previous.get('value'))
            supplied=field_value(item,'witness_utxo',dict)
            if Amount.from_rpc(supplied.get('amount'))!=amount or supplied.get('scriptPubKey',{}).get('hex')!=previous.get('scriptPubKey',{}).get('hex'):
                raise FinancialSafetyError(8006,execution_state=ExecutionState.NOT_SUBMITTED)
            mercaweave|=previous.get('scriptPubKey',{}).get('hex','').startswith('5320')
            incoming.append((str(outpoint),amount))
        balance=transaction_balance(incoming,(Amount.from_rpc(o.get('value')) for o in outputs))
        if Amount.from_rpc(decoded.get('fee'))!=balance.fee:raise FinancialSafetyError(8006)
        if type(limits) is not FeeLimits:raise ValidationError(4005)
        limits.validate(balance.fee,uint(tx.get('size')))
        return balance,mercaweave or any(o.get('scriptPubKey',{}).get('hex','').startswith('5320') for o in outputs)

    def psbt_fund(self,inputs,outputs,*,change,rate,limits,operation_id,authorize=False,locktime=0,
                  change_position=None,add_inputs=False,spending_mode='automatic'):
        _authorize(authorize)
        params=self._draft(inputs,outputs,locktime,False)
        options=self._options(change,rate,limits,change_position,add_inputs,spending_mode)
        require_ready(self.rpc,mercaweave=spending_mode=='v3')
        def validate(value):
            psbt=_psbt(field_value(value,'psbt',str));fee=Amount.from_rpc(value.get('fee'))
            decoded=self.rpc.call('decodepsbt',[psbt]);transaction=field_value(decoded,'tx',dict)
            balance,_=self._psbt_accounting(decoded,limits)
            vouts=field_value(transaction,'vout',list)
            position=field_value(value,'changepos',int)
            if position < -1 or position>=len(vouts):raise ValidationError(4005)
            if change_position is not None and position not in (-1,change_position):raise ValidationError(4005)
            if position>=0 and hex_bytes(vouts[position]['scriptPubKey']['hex'])!=change.script_pub_key:raise ValidationError(4005)
            actual=[(Amount.from_rpc(o.get('value')),hex_bytes(o['scriptPubKey']['hex'])) for i,o in enumerate(vouts) if i!=position]
            if actual!=[(o.amount,o.address.script_pub_key) for o in outputs] or fee!=balance.fee:raise FinancialSafetyError(8006)
            before=[i.to_rpc() for i in inputs]
            after=[{k:i[k] for k in ('txid','vout','sequence')} for i in transaction['vin']]
            if any(i not in after for i in before) or not add_inputs and before!=after:raise ValidationError(4005)
            if transaction.get('locktime')!=locktime:raise ValidationError(4005)
            limits.validate(fee,uint(transaction.get('size')))
            return PSBTResult(psbt,fee=fee,change_position=position)
        return self._operation('walletcreatefundedpsbt',[params[0],params[1],locktime,options,True],operation_id,'psbt_fund',dict(outputs=[dict(address=o.address.text,units=o.amount.units) for o in outputs]),validate)

    def psbt_process(self,psbt,*,limits,operation_id,authorize=False):
        _authorize(authorize);_psbt(psbt)
        # Extract the unsigned container with Core, then use the same prevout/fee gates.
        decoded=self.rpc.call('decodepsbt',[psbt]);tx=field_value(decoded,'tx',dict)
        balance,mercaweave=self._psbt_accounting(decoded,limits)
        fee=balance.fee
        require_ready(self.rpc,mercaweave=mercaweave)
        def validate(value):
            complete=field_value(value,'complete',bool)
            result=_psbt(field_value(value,'psbt',str))
            after=self.rpc.call('decodepsbt',[result])
            if field_value(after,'tx',dict)!=tx:raise ValidationError(4005)
            return PSBTResult(result,complete=complete,fee=fee)
        return self._operation('walletprocesspsbt',[psbt,True,'DEFAULT',True,False],operation_id,'psbt_sign',dict(psbt=psbt),validate)

    def psbt_finalize(self,psbt):
        value=self.rpc._controlled_call('finalizepsbt',[_psbt(psbt),True])
        complete=field_value(value,'complete',bool)
        if complete:return PSBTResult(psbt,True,self.decode(field_value(value,'hex',str)))
        return PSBTResult(_psbt(field_value(value,'psbt',str)),False)

    def test_acceptance(self,raw,*,limits):
        transaction=self.decode(raw);balance=self._limits(transaction,limits)
        # Core's method-specific maximum rate is a second guard; local limits remain
        # exact even where Core cannot represent an arbitrary rational rate.
        # Use default Core cap (0.10 MCA/kvB), never zero (which disables that guard).
        result=self.rpc._controlled_call('testmempoolaccept',[[raw]])
        if type(result) is not list or len(result)!=1:raise ValidationError(4005)
        item=result[0]
        if hash_identifier(field_value(item,'txid',str))!=transaction.txid.value:raise ValidationError(4013)
        allowed=field_value(item,'allowed',bool)
        if allowed:
            if hash_identifier(field_value(item,'wtxid',str))!=transaction.wtxid.value:raise ValidationError(4013)
            fee=Amount.from_rpc(field_value(item,'fees',dict).get('base'))
            size=uint(field_value(item,'fee_size',int))
            if fee!=balance.fee or size<transaction.metrics.serialized:raise FinancialSafetyError(8006)
            limits.validate(fee,size)
        return freeze(item)

    def broadcast(self,raw,*,limits,operation_id,authorize=False):
        _authorize(authorize)
        transaction=self.decode(raw)
        require_ready(self.rpc,mercaweave=self._mercaweave(transaction))
        # A successful policy test verifies current complete authorization in Core;
        # it promises neither future broadcast acceptance nor confirmation.
        acceptance=self.test_acceptance(raw,limits=limits)
        if acceptance['allowed'] is not True:raise FinancialSafetyError(8013,execution_state=ExecutionState.NOT_SUBMITTED)
        def validate(value):
            if hash_identifier(value)!=transaction.txid.value:raise ValidationError(4013)
            return transaction.txid
        return self._operation('sendrawtransaction',[raw],operation_id,'broadcast',dict(raw=transaction.raw,
            txid=transaction.txid.value,wtxid=transaction.wtxid.value,
            outputs=[dict(index=o.index,units=o.amount.units,script=o.script.hex()) for o in transaction.outputs]),validate)

    def reconcile(self,operation_id):
        record=self.journal.evidence(operation_id)
        if record is None or record['kind']!='broadcast' or record['evidence'].get('scope')!=self._scope():raise FinancialSafetyError(8008)
        txid=TransactionID(record['evidence']['txid'])
        # Absence is UNKNOWN, including a prepared operation interrupted before send.
        if txid.value in self.rpc.call('getrawmempool'):
            self.journal.reconcile_broadcast(operation_id)
            return TransactionState.MEMPOOL_OBSERVED
        try:
            tx=self.wallet_transaction(txid)
        except CoreRPCError as error:
            if error.core_rpc_code not in (-5,-18,-19):raise
            return TransactionState.UNKNOWN
        if tx.confirmations<0:return TransactionState.CONFLICTED
        if tx.confirmations>0:
            self.journal.reconcile_broadcast(operation_id)
            return TransactionState.CONFIRMED
        return TransactionState.UNKNOWN


__all__=['TransactionClient','SubmissionJournal','WalletReadiness','TransactionID',
         'WitnessTransactionID','TransactionState','TransactionInput','TransactionOutput',
         'Transaction','SpentOutput','TransactionStatus','FundedTransaction','SigningResult','PSBTResult']

from .ordered import ordered_unsigned,verify_ordered_outputs
__all__+=['ordered_unsigned','verify_ordered_outputs']
