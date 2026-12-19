# SPDX-License-Identifier: MIT
"""Explicit, claim-owned withdrawal steps with durable evidence before submission."""
from dataclasses import dataclass,field
import hashlib
import json
from typing import Protocol
from mercatura.addresses import Address,AddressClient
from mercatura.amounts import Amount,FeeLimits,FeeRate,MAX_MONEY
from mercatura.blockchain.utxo import UTXOClient,OutPoint
from mercatura.errors import FinancialSafetyError,ValidationError,CompatibilityError,CoreRPCError
from mercatura.transactions import TransactionInput,TransactionOutput,TransactionState
from .models import identifier,canonical,OperationClaim,network_scope
from .accounting import AccountingService
from mercatura.rpc.models import freeze
from .fees import FeePolicy,approved_fee_policy,customer_debit_limit,allocate_network_fee


class ExternalApprovalPolicy(Protocol):
    policy_id: str
    minimum_approvers: int
    def approvers(self,immutable_details,evidence):...


class ExplicitApprovalPolicy:
    policy_id='explicit-owner-authorization-v1'
    minimum_approvers=1
    def approvers(self,immutable_details,evidence):
        if evidence is not None:raise ValidationError(4005)
        return ('explicit-owner',)


@dataclass(frozen=True)
class WithdrawalLimits:
    maximum_transaction: Amount=Amount(MAX_MONEY)
    maximum_pending: Amount=Amount(MAX_MONEY)
    def __post_init__(self):
        if any(type(v) is not Amount or v.units==0 for v in (self.maximum_transaction,self.maximum_pending)):raise ValidationError(4005)


@dataclass(frozen=True)
class WithdrawalObservation:
    operation_id: str
    state: str
    txid: str | None
    fee: Amount | None
    output_mapping: object=field(repr=False)


class WithdrawalService:
    _wallet_role='hot'
    _operation_purpose=None
    def __init__(self,registry,*,accounting,limits=None,approval_policy=None):
        self.registry=registry;self.exchange=registry.exchange;self.store=registry.store
        self.instance=self.exchange.identity.instance_id
        if type(accounting) is not AccountingService or accounting.registry is not registry:raise ValidationError(4005)
        self.accounting=accounting
        self.limits=WithdrawalLimits() if limits is None else limits
        self.approval=ExplicitApprovalPolicy() if approval_policy is None else approval_policy
        if type(self.limits) is not WithdrawalLimits:raise ValidationError(4005)
        identifier(self.approval.policy_id)
        if type(self.approval.minimum_approvers) is not int or not 1<=self.approval.minimum_approvers<=16:raise ValidationError(4005)
        self._approval_id=self.approval.policy_id;self._minimum_approvers=self.approval.minimum_approvers
        self.store.bind_withdrawal_settings(self.instance,dict(maximum_transaction=self.limits.maximum_transaction.units,maximum_pending=self.limits.maximum_pending.units,policy_id=self._approval_id,minimum_approvers=self._minimum_approvers))

    def _journal_id(self,operation,stage):
        return 'sdk4-wd-'+hashlib.sha256(canonical([self.instance,self.exchange.node_id,operation,stage]).encode()).hexdigest()

    @staticmethod
    def _view(row):
        return WithdrawalObservation(row['operation_id'],row['state'],row['txid'],None if row['fee'] is None else Amount(row['fee']),freeze(row['mapping']))

    @staticmethod
    def _fees(row):
        value=row['approved']
        return FeeLimits(Amount(value['maximum_network_fee']),FeeRate(*value['maximum_rate']))

    def _row(self,claim,states):
        if type(claim) is not OperationClaim:raise FinancialSafetyError(8009)
        row=self.store.withdrawal(self.instance,claim.operation_id)
        self.store.verify_withdrawal_claim(row,claim,states)
        if row['approved']['node']!=self.exchange.node_id or row['approved']['scope']!=network_scope(self.exchange.identity.network):raise CompatibilityError(5001)
        if 'members' in row['approved']:self.store.verify_batch_membership(self.instance,row['operation_id'],row['approved'])
        return row

    @staticmethod
    def _requests(row):
        if 'members' in row['approved']:return tuple(row['approved']['members'])
        return (dict(operation_id=row['operation_id'],units=row['approved']['units'],script=row['approved']['script'],destination=row['approved']['destination']),)

    def _check_fee_shares(self,row,fee):
        if 'members' not in row['approved']:return
        shares=allocate_network_fee(fee,row['approved']['members'],row['approved'].get('fee_allocation','proportional'))
        if any(shares[m['operation_id']].units>m['maximum_network_fee'] for m in row['approved']['members']):raise FinancialSafetyError(8007)

    def _wallet(self,row,*,spending=True):
        if row['approved'].get('purpose')!=self._operation_purpose:raise FinancialSafetyError(8009)
        alias=row['approved']['wallet_alias'];self.registry.select(self._wallet_role,alias)
        binding,client,info=self.registry._binding(alias)
        if alias!=self.accounting.alias:raise CompatibilityError(5001)
        if not spending:self.accounting.monitor._accounting()
        if spending:
            self.store.require_execution_enabled(self.instance)
            if self.registry.journal.has_unresolved():raise FinancialSafetyError(8008)
            if alias!=self.accounting.alias:raise CompatibilityError(5001)
            self.accounting.require_ready()
            if self.store.financial_hold_exists(self.instance,alias):raise FinancialSafetyError(8011)
            if 'members' in row['approved'] and row.get('operation_id') is not None:
                members=self.store.verify_batch_membership(self.instance,row['operation_id'],row['approved'])
                if any(m['state']!='BATCHED' for m in members):raise FinancialSafetyError(8009)
            group=(any(m['script'].startswith('5320') for m in self._requests(row)) or any(i['script'].startswith('5320') for i in (row['inputs'] or ())))
            if not self._spending_ready(alias,group):raise FinancialSafetyError(8011)
            gate=self.store.accounting_gate(self.instance,alias)
            if gate is not None and gate['status']!='READY':raise FinancialSafetyError(8011)
        return client._operations

    def _spending_ready(self,alias,mercaweave):
        return self.registry.health(alias,mercaweave=mercaweave).withdrawal_ready

    def authorize(self,operation_id,*,wallet_alias,destination,amount,fee_limits,customer_charge=Amount(0),fee_policy=None,approval_evidence=None,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(operation_id);identifier(wallet_alias)
        if (type(destination) is not Address or destination.network!=self.exchange.identity.network or type(amount) is not Amount
                or amount.units==0 or type(fee_limits) is not FeeLimits or type(customer_charge) is not Amount):raise ValidationError(4005)
        if fee_policy is None:fee_policy=FeePolicy(fixed_charge=customer_charge)
        if type(fee_policy) is not FeePolicy or customer_charge not in (Amount(0),fee_policy.fixed_charge):raise ValidationError(4005)
        customer_charge=fee_policy.fixed_charge
        debit_limit=customer_debit_limit(amount,fee_limits.maximum_fee,fee_policy)
        budget=amount+fee_limits.maximum_fee
        if amount>self.limits.maximum_transaction or budget>self.limits.maximum_pending:raise FinancialSafetyError(8007)
        binding=self.registry.select('hot',wallet_alias)
        details=dict(genesis=destination.network.genesis_hash,node=self.exchange.node_id,wallet_alias=wallet_alias,
            destination=destination.text,script=destination.script_pub_key.hex(),units=amount.units,maximum_network_fee=fee_limits.maximum_fee.units)
        approved=dict(details,scope=network_scope(self.exchange.identity.network),maximum_rate=[fee_limits.maximum_rate.numerator,fee_limits.maximum_rate.denominator],
            change=binding['anchor'],customer_charge=customer_charge.units,policy=self._approval_id)
        previous=self.store.withdrawal(self.instance,operation_id)
        if previous is None or 'fee_policy' in previous['approved']:
            approved.update(fee_policy=fee_policy.to_dict(),maximum_customer_debit_units=debit_limit.units)
        elif approved_fee_policy(previous['approved'])!=fee_policy:raise FinancialSafetyError(8009)
        evidence_payload=canonical(approval_evidence)
        approvers=self.approval.approvers(freeze(approved),freeze(json.loads(evidence_payload)))
        if type(approvers) is not tuple or not self._minimum_approvers<=len(approvers)<=16 or len(set(approvers))!=len(approvers):raise FinancialSafetyError(8001)
        for value in approvers:identifier(value)
        approved.update(approvers=sorted(approvers),evidence_digest=hashlib.sha256(evidence_payload.encode()).hexdigest())
        temporary=dict(operation_id=operation_id,approved=approved,inputs=None)
        tx=self._wallet(temporary)
        if not AddressClient(tx.rpc).validate(destination).core_valid:raise CompatibilityError(5001)
        self.store.record_financial_operation(self.instance,wallet_alias,operation_id,'WITHDRAWAL',details,customer_charge.units)
        return self._view(self.store.authorize_withdrawal(self.instance,operation_id,approved))

    def claim(self,operation_id):
        identifier(operation_id);row=self.store.withdrawal(self.instance,operation_id)
        if row is None or row['state']!='AUTHORIZED':raise FinancialSafetyError(8009)
        self._wallet(row)
        return self.store.claim_withdrawal(self.instance,operation_id)

    def reserve(self,claim):
        row=self._row(claim,('CLAIMED',));tx=self._wallet(row)
        values=UTXOClient(tx.rpc).wallet_candidates(minimum_confirmations=1,maximum_outputs=1000,eligible_only=True).outputs
        candidates=[dict(txid=u.outpoint.txid,vout=u.outpoint.index,units=u.amount.units,script=u.script_pub_key.raw.hex()) for u in values]
        required=row['approved']['units']+row['approved']['maximum_network_fee']
        return self._view(self.store.reserve_withdrawal(self.instance,claim,candidates,required,self.limits.maximum_pending.units))

    def _verify(self,row,transaction,change_position):
        expected={(i['txid'],i['vout']) for i in row['inputs']}
        if ({(i.outpoint.txid,i.outpoint.index) for i in transaction.inputs}!=expected
                or any(i.sequence!=2**32-1 for i in transaction.inputs) or transaction.locktime!=0 or transaction.version!=2):raise FinancialSafetyError(8006)
        change=Address.parse(row['approved']['change'],self.exchange.identity.network)
        if type(change_position) is not int or change_position < -1 or change_position>=len(transaction.outputs):raise FinancialSafetyError(8006)
        if change_position>=0 and transaction.outputs[change_position].script!=change.script_pub_key:raise FinancialSafetyError(8006)
        recipients=[o for o in transaction.outputs if o.index!=change_position]
        requests=self._requests(row)
        if [(o.amount.units,o.script.hex()) for o in recipients]!=[(m['units'],m['script']) for m in requests]:raise FinancialSafetyError(8006)
        return [dict(operation_id=m['operation_id'],vout=o.index,units=o.amount.units,script=o.script.hex()) for m,o in zip(requests,recipients)]

    def construct(self,claim):
        row=self._row(claim,('RESERVED',));tx=self._wallet(row)
        inputs=tuple(TransactionInput(OutPoint(i['txid'],i['vout'])) for i in row['inputs'])
        outputs=tuple(TransactionOutput(Address.parse(m['destination'],self.exchange.identity.network),Amount(m['units'])) for m in self._requests(row))
        raw=tx.construct_ordered(inputs,outputs) if 'members' in row['approved'] else tx.construct(inputs,outputs)
        self._verify(row,tx.decode(raw),-1)
        return self._view(self.store.transition_withdrawal(self.instance,claim,('RESERVED',),'CONSTRUCTED',raw=raw))

    def fund(self,claim,*,rate,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        row=self._row(claim,('CONSTRUCTED',));tx=self._wallet(row)
        if type(rate) is not FeeRate or rate>self._fees(row).maximum_rate:raise FinancialSafetyError(8007)
        try:
            result=tx.fund(row['raw'],change=Address.parse(row['approved']['change'],self.exchange.identity.network),rate=rate,
                limits=self._fees(row),operation_id=self._journal_id(claim.operation_id,'fund'),authorize=True,add_inputs=False)
            mapping=self._verify(row,result.transaction,result.change_position)
            self._check_fee_shares(row,result.fee)
            return self._view(self.store.transition_withdrawal(self.instance,claim,('CONSTRUCTED',),'FUNDED',raw=result.transaction.raw,fee=result.fee.units,change_position=result.change_position,mapping=mapping))
        except Exception:self.store.hold_withdrawal(self.instance,claim);raise

    def sign(self,claim,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        row=self._row(claim,('FUNDED',));tx=self._wallet(row)
        self._verify(row,tx.decode(row['raw']),row['change_position'])
        try:
            result=tx.sign(row['raw'],limits=self._fees(row),operation_id=self._journal_id(claim.operation_id,'sign'),authorize=True)
            if not result.complete:raise FinancialSafetyError(8013)
            mapping=self._verify(row,result.transaction,row['change_position'])
            return self._view(self.store.transition_withdrawal(self.instance,claim,('FUNDED',),'SIGNED',raw=result.transaction.raw,
                txid=result.transaction.txid.value,wtxid=result.transaction.wtxid.value,mapping=mapping))
        except Exception:self.store.hold_withdrawal(self.instance,claim);raise

    def validate(self,claim):
        row=self._row(claim,('SIGNED',));tx=self._wallet(row)
        self._verify(row,tx.decode(row['raw']),row['change_position'])
        self._check_fee_shares(row,tx._limits(tx.decode(row['raw']),self._fees(row)).fee)
        if tx.test_acceptance(row['raw'],limits=self._fees(row))['allowed'] is not True:raise FinancialSafetyError(8013)
        return self._view(self.store.transition_withdrawal(self.instance,claim,('SIGNED',),'VALIDATED'))

    def broadcast(self,claim,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        row=self._row(claim,('VALIDATED',));tx=self._wallet(row)
        transaction=tx.decode(row['raw']);mapping=self._verify(row,transaction,row['change_position'])
        if transaction.txid.value!=row['txid'] or transaction.wtxid.value!=row['wtxid'] or mapping!=row['mapping']:raise FinancialSafetyError(8006)
        self._check_fee_shares(row,tx._limits(transaction,self._fees(row)).fee)
        submission=self._journal_id(claim.operation_id,'broadcast')
        # Durable signed identity, bytes and exact approved output mapping precede any send.
        self.store.transition_withdrawal(self.instance,claim,('VALIDATED',),'SUBMISSION_PREPARED',submission=submission)
        try:
            result=tx.broadcast(row['raw'],limits=self._fees(row),operation_id=submission,authorize=True)
            if result.value!=row['txid']:raise FinancialSafetyError(8006)
            return self._view(self.store.transition_withdrawal(self.instance,claim,('SUBMISSION_PREPARED',),'SUBMITTED'))
        except Exception:self.store.hold_withdrawal(self.instance,claim);raise

    def reconcile(self,claim):
        row=self._row(claim,('SUBMISSION_PREPARED','SUBMITTED','CONFIRMED','RECONCILIATION_REQUIRED'))
        tx=self._wallet(row,spending=False)
        if row['submission'] is None:self.store.hold_withdrawal(self.instance,claim);return self._view(self.store.withdrawal(self.instance,claim.operation_id))
        evidence=self.registry.journal.evidence(row['submission'])
        if evidence is None or evidence['kind']!='broadcast' or evidence['evidence'].get('raw')!=row['raw']:
            self.store.hold_withdrawal(self.instance,claim);return self._view(self.store.withdrawal(self.instance,claim.operation_id))
        try:value=tx.rpc.call('gettransaction',[row['txid']])
        except CoreRPCError as error:
            if error.core_rpc_code!=-5:raise
            self.store.hold_withdrawal(self.instance,claim);return self._view(self.store.withdrawal(self.instance,claim.operation_id))
        observed=tx.decode(value['hex'])
        if observed.txid.value!=row['txid'] or observed.wtxid.value!=row['wtxid']:
            self.store.hold_withdrawal(self.instance,claim);raise FinancialSafetyError(8008)
        self._verify(row,observed,row['change_position'])
        tip,height,_=self.accounting.monitor._accounting()
        count=value.get('confirmations')
        if type(count) is not int:raise FinancialSafetyError(8008)
        if count>0:
            block=value.get('blockhash');header=tx.rpc.call('getblockheader',[block])
            if (header.get('confirmations')!=count or type(header.get('height')) is not int or height-header['height']+1!=count
                    or tx.rpc.call('getblockhash',[header['height']])!=block):raise FinancialSafetyError(8008)
        status=tx.reconcile(row['submission'])
        if status not in (TransactionState.MEMPOOL_OBSERVED,TransactionState.CONFIRMED) or tx.rpc.call('getbestblockhash')!=tip:
            self.store.hold_withdrawal(self.instance,claim);return self._view(self.store.withdrawal(self.instance,claim.operation_id))
        target='CONFIRMED' if status==TransactionState.CONFIRMED else 'SUBMITTED'
        if row['state']==target:return self._view(self.store.confirm_withdrawal_observation(self.instance,claim,target))
        if row['state']=='CONFIRMED':self.store.hold_withdrawal(self.instance,claim);return self._view(self.store.withdrawal(self.instance,claim.operation_id))
        return self._view(self.store.transition_withdrawal(self.instance,claim,(row['state'],),target))

    def recover_submission(self,operation_id,*,authorize=False):
        """Explicit operator recovery after claim loss; grants reconciliation only.

        A live old worker loses local ownership. Its possible remote execution is
        still ambiguous. No expiry, cancellation, reservation release, rebuilding or
        broadcasting is inferred or enabled by this local compare-and-update.
        """
        if authorize is not True:raise FinancialSafetyError(8001)
        row=self.store.withdrawal(self.instance,identifier(operation_id))
        if row is None:raise FinancialSafetyError(8009)
        if row['approved']['node']!=self.exchange.node_id or row['approved']['scope']!=network_scope(self.exchange.identity.network):raise CompatibilityError(5001)
        if 'members' in row['approved']:self.store.verify_batch_membership(self.instance,row['operation_id'],row['approved'])
        self._wallet(row,spending=False)
        return self.store.recover_submission_claim(self.instance,row)

    def cancel(self,claim,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        row=self._row(claim,('CLAIMED','RESERVED','CONSTRUCTED','FUNDED','SIGNED','VALIDATED'))
        if self.registry.journal.evidence(self._journal_id(claim.operation_id,'broadcast')) is not None or self.registry.journal.has_unresolved():raise FinancialSafetyError(8008)
        self.store.cancel_withdrawal(self.instance,claim)
        return self._view(self.store.withdrawal(self.instance,claim.operation_id))
