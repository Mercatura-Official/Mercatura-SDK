# SPDX-License-Identifier: MIT
"""Public custody evidence and explicit Core-backed treasury operations."""
from dataclasses import dataclass,field
from collections.abc import Mapping
import hashlib
import json
from mercatura.network import _supported_core_version
from mercatura.addresses import Address,AddressClient
from mercatura.amounts import Amount,FeeLimits,FeeRate,checked_total
from mercatura.blockchain.utxo import UTXOClient,OutPoint,UTXOState
from mercatura.errors import FinancialSafetyError,CompatibilityError,ValidationError,CoreRPCError,ExecutionState
from mercatura.rpc.models import freeze,hash_identifier
from mercatura.transactions import TransactionClient,TransactionInput,TransactionOutput
from .models import identifier,canonical,network_scope
from .wallets import LocalBackupVerifier
from .withdrawals import WithdrawalService
from .accounting import AccountingService
from .selection import measure_authorization


def _plain(value):
    budget=[0,0]
    def visit(item,depth=0):
        budget[0]+=1
        if depth>16 or budget[0]>8192:raise ValidationError(4005)
        if isinstance(item,Mapping):
            result={}
            for k,v in item.items():
                if type(k) is not str:raise ValidationError(4005)
                result[visit(k,depth+1)]=visit(v,depth+1)
            return result
        if type(item) in (list,tuple):return [visit(v,depth+1) for v in item]
        if type(item) is str:
            budget[1]+=len(item)
            if budget[1]>33554432:raise ValidationError(4005)
        if item is None or type(item) in (str,int,bool):return item
        raise ValidationError(4005)
    return visit(value)


@dataclass(frozen=True)
class TreasuryEnvelope(Mapping):
    value: object=field(repr=False)
    def __post_init__(self):object.__setattr__(self,'value',freeze(_plain(self.value)))
    def __getitem__(self,key):return self.value[key]
    def __iter__(self):return iter(self.value)
    def __len__(self):return len(self.value)
    def to_dict(self):return _plain(self.value)
    def to_json(self):return json.dumps(self.to_dict(),sort_keys=True,separators=(',',':'))
    @classmethod
    def from_json(cls,text):
        from mercatura.rpc.codec import JSONRPCCodec
        if type(text) is not str or len(text)>33554432:raise ValidationError(4005)
        value=JSONRPCCodec(response_limit=33554432,depth_limit=16).loads(text.encode());_plain(value)
        if type(value) is not dict:raise ValidationError(4005)
        return cls(freeze(value))


@dataclass(frozen=True)
class LiquidityPolicy:
    minimum: Amount
    target: Amount
    maximum: Amount
    def __post_init__(self):
        if any(type(v) is not Amount for v in (self.minimum,self.target,self.maximum)) or not self.minimum<=self.target<=self.maximum:raise ValidationError(4005)


@dataclass(frozen=True)
class LiquidityObservation:
    wallet_alias: str
    status: str
    available: Amount | None
    target: Amount
    complete: bool=True
    automatic_execution_authorized: bool=field(default=False,init=False)


class LiquidityMonitor:
    def __init__(self,registry,alias,policy):
        if type(policy) is not LiquidityPolicy:raise ValidationError(4005)
        self.registry=registry;self.alias=identifier(alias);self.policy=policy
        registry.select('hot',alias)
    def observe(self):
        binding,client,_=self.registry._binding(self.alias)
        health=self.registry.health(self.alias)
        if not health.monitoring_ready or not health.withdrawal_ready:
            return LiquidityObservation(self.alias,'READINESS_REQUIRED',None,self.policy.target,False)
        tip=self.registry.exchange.rpc.call('getbestblockhash')
        page=UTXOClient(client.rpc).wallet_candidates(minimum_confirmations=1,maximum_outputs=1000,eligible_only=True);values=page.outputs
        candidates=[dict(txid=v.outpoint.txid,vout=v.outpoint.index,units=v.amount.units,script=v.script_pub_key.raw.hex()) for v in values]
        candidates=self.registry.store.unreserved_candidates(self.registry.exchange.identity.network.genesis_hash,candidates)
        available=checked_total(Amount(v['units']) for v in candidates)
        if self.registry.exchange.rpc.call('getbestblockhash')!=tip:raise FinancialSafetyError(8016)
        status='EXCESS_BALANCE' if available>self.policy.maximum else 'CANDIDATE_LOWER_BOUND' if not page.complete else 'REPLENISHMENT_REQUIRED' if available<self.policy.minimum else 'WITHIN_TARGET_RANGE'
        return LiquidityObservation(self.alias,status,available,self.policy.target,page.complete)


@dataclass(frozen=True)
class OfflineCustodyManifest:
    custody_id: str
    owner_anchor: Address=field(repr=False)
    addresses: tuple[Address,...]=field(repr=False)
    backup_sha256: str=field(repr=False)
    recovery_test_id: str
    snapshot_tip: str
    snapshot_height: int
    def __post_init__(self):
        identifier(self.custody_id);identifier(self.recovery_test_id);hash_identifier(self.backup_sha256);hash_identifier(self.snapshot_tip)
        if type(self.owner_anchor) is not Address or self.owner_anchor.witness_version!=2:raise ValidationError(4005)
        if type(self.snapshot_height) is not int or not 0<=self.snapshot_height<2**31:raise ValidationError(4005)
        if type(self.addresses) is not tuple or not 1<=len(self.addresses)<=1000 or len(set(self.addresses))!=len(self.addresses):raise ValidationError(4005)
        if any(type(a) is not Address or a.network!=self.owner_anchor.network for a in self.addresses) or self.owner_anchor not in self.addresses:raise CompatibilityError(5001)
    def to_dict(self):
        return dict(custody_id=self.custody_id,scope=network_scope(self.owner_anchor.network),owner_anchor=self.owner_anchor.text,
            addresses=[a.text for a in self.addresses],backup_sha256=self.backup_sha256,recovery_test_id=self.recovery_test_id,
            snapshot_tip=self.snapshot_tip,snapshot_height=self.snapshot_height,native_core_recovery_ready=True)
    @property
    def digest(self):return hashlib.sha256(canonical(self.to_dict()).encode()).hexdigest()


class ConfiguredOfflineVerifier:
    """Out-of-band owner provisioning, not software proof of physical isolation.

    Pin the public manifest digest only after independently verifying its native
    Core backup/recovery test and offline operating procedure. No private backup
    or cold RPC credentials are supplied to this online verifier.
    """
    def __init__(self,expected_digest,*,operator_id,recovery_test_id,assert_offline_isolation_verified=False):
        if assert_offline_isolation_verified is not True:raise FinancialSafetyError(8011)
        self.expected=hash_identifier(expected_digest);self.operator=identifier(operator_id);self.recovery=identifier(recovery_test_id)
    def verify(self,manifest):
        if type(manifest) is not OfflineCustodyManifest or manifest.digest!=self.expected or manifest.recovery_test_id!=self.recovery:raise FinancialSafetyError(8011)
        return dict(status='OPERATOR_VERIFIED_OFFLINE',manifest_digest=manifest.digest,operator_id=self.operator,
            recovery_test_id=self.recovery,physical_isolation_proven_by_sdk=False)


class OfflineCoreSigner:
    """Run on the offline custody system, never in the online exchange service."""
    def __init__(self,wallet,*,allowed_hot_destinations=(),assert_offline_operator=False):
        if assert_offline_operator is not True:raise FinancialSafetyError(8011)
        if type(allowed_hot_destinations) is not tuple or len(allowed_hot_destinations)>1000 or any(type(a) is not Address or a.network!=wallet.rpc.endpoint.network for a in allowed_hot_destinations):raise ValidationError(4005)
        self.wallet=wallet;self.rpc=wallet.rpc;self.tx=wallet._operations
        self.allowed=allowed_hot_destinations
    def _ready(self,*,mercaweave=False):
        info=self.rpc.call('getnetworkinfo')
        if not _supported_core_version(info.get('version')) or info.get('networkactive') is not False or type(info.get('connections')) is not int or info['connections']!=0:raise FinancialSafetyError(8011)
        if not self.wallet.readiness(mercaweave=mercaweave).ready:raise FinancialSafetyError(8011)
    def export_manifest(self,custody_id,anchor,addresses,*,backup_path,recovery_test_id,operation_id,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        if type(addresses) is not tuple or not 1<=len(addresses)<=1000:raise ValidationError(4005)
        self._ready(mercaweave=any(a.witness_version==3 for a in addresses))
        for address in addresses:
            if type(address) is not Address or address.network!=self.rpc.endpoint.network:raise CompatibilityError(5001)
            info=self.wallet.address_info(address)
            if info.get('ismine') is not True or info.get('scriptPubKey')!=address.script_pub_key.hex():raise FinancialSafetyError(8011)
        verifier=LocalBackupVerifier(assert_local_core=True);verifier.preflight(backup_path)
        self.wallet.backup(backup_path,operation_id=operation_id,authorize=True);evidence=verifier.verify(backup_path)
        chain=self.rpc.call('getblockchaininfo')
        return OfflineCustodyManifest(custody_id,anchor,addresses,evidence.digest,recovery_test_id,
            hash_identifier(chain['bestblockhash']),chain['blocks'])
    def sign_replenishment(self,request,manifest,*,rate,backup_path,input_addresses=None,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        request=_plain(request)
        if type(manifest) is not OfflineCustodyManifest or request.get('manifest_digest')!=manifest.digest:raise FinancialSafetyError(8009)
        if request.get('scope')!=network_scope(self.rpc.endpoint.network) or manifest.owner_anchor.network!=self.rpc.endpoint.network:raise CompatibilityError(5001)
        identifier(request['operation_id']);self._ready(mercaweave=any(a.witness_version==3 for a in manifest.addresses))
        if request.get('direction')!='COLD_TO_HOT':raise FinancialSafetyError(8009)
        destination=Address.parse(request['destination'],self.rpc.endpoint.network);amount=Amount(request['units'])
        if destination not in self.allowed:raise FinancialSafetyError(8001)
        if LocalBackupVerifier(assert_local_core=True).verify(backup_path).digest!=manifest.backup_sha256:raise FinancialSafetyError(8011)
        if self.wallet.address_info(manifest.owner_anchor).get('ismine') is not True:raise FinancialSafetyError(8011)
        limits=FeeLimits(Amount(request['maximum_network_fee']),FeeRate(*request['maximum_rate']))
        if type(rate) is not FeeRate or rate>limits.maximum_rate or amount.units==0:raise FinancialSafetyError(8007)
        selected=manifest.addresses if input_addresses is None else input_addresses
        if type(selected) is not tuple or not selected or any(a not in manifest.addresses for a in selected):raise FinancialSafetyError(8001)
        allowed={a.script_pub_key.hex() for a in selected}
        values=UTXOClient(self.rpc).wallet_candidates(minimum_confirmations=1,maximum_outputs=1000,eligible_only=True,addresses=selected).outputs
        chosen=[];total=0
        for value in sorted(values,key=lambda u:(-u.amount.units,u.outpoint.txid,u.outpoint.index)):
            if value.script_pub_key.raw.hex() not in allowed:continue
            chosen.append(TransactionInput(value.outpoint));total+=value.amount.units
            if total>=amount.units+limits.maximum_fee.units:break
        if total<amount.units+limits.maximum_fee.units:raise FinancialSafetyError(8006)
        prefix='offline-'+hashlib.sha256(canonical([request['scope'],request['instance'],request['node'],manifest.custody_id,request['operation_id']]).encode()).hexdigest()
        funded=self.tx.psbt_fund(tuple(chosen),(TransactionOutput(destination,amount),),change=manifest.owner_anchor,
            rate=rate,limits=limits,operation_id=prefix+'-fund',authorize=True,add_inputs=False)
        signed=self.tx.psbt_process(funded.psbt,limits=limits,operation_id=prefix+'-sign',authorize=True)
        final=self.tx.psbt_finalize(signed.psbt)
        # walletprocesspsbt(finalize=False) may report complete=False even
        # with all authorization present. Final Core extraction is authoritative.
        if not final.complete:raise FinancialSafetyError(8013)
        transaction=final.transaction
        recipients=[o for o in transaction.outputs if o.index!=funded.change_position]
        if [(o.amount,o.script) for o in recipients]!=[(amount,destination.script_pub_key)]:raise FinancialSafetyError(8006)
        if funded.change_position>=0 and transaction.outputs[funded.change_position].script!=manifest.owner_anchor.script_pub_key:raise FinancialSafetyError(8006)
        return TreasuryEnvelope(freeze(dict(operation_id=request['operation_id'],manifest_digest=manifest.digest,
            request_digest=hashlib.sha256(canonical(request).encode()).hexdigest(),psbt=signed.psbt,
            change_position=funded.change_position,core_backed=True)))


def _manifest(record,network):
    if record.get('scope')!=network_scope(network) or record.get('native_core_recovery_ready') is not True:raise CompatibilityError(5001)
    return OfflineCustodyManifest(record['custody_id'],Address.parse(record['owner_anchor'],network),
        tuple(Address.parse(a,network) for a in record['addresses']),record['backup_sha256'],record['recovery_test_id'],record['snapshot_tip'],record['snapshot_height'])


class TreasuryService(WithdrawalService):
    """Explicit hot-to-cold transfers and file-imported cold replenishment.

    Only the hot-wallet RPC is reachable from this service. OfflineCoreSigner runs
    separately; public manifests and Core-signed PSBT artifacts cross the boundary.
    """
    _operation_purpose='TREASURY_OUT'
    def __init__(self,registry,*,accounting,custody_verifier,allowed_destinations,liquidity_policy,limits=None,approval_policy=None):
        if type(allowed_destinations) is not tuple or not 1<=len(allowed_destinations)<=1000 or any(type(a) is not Address or a.network!=registry.exchange.identity.network for a in allowed_destinations):raise ValidationError(4005)
        super().__init__(registry,accounting=accounting,limits=limits,approval_policy=approval_policy)
        self.verifier=custody_verifier;self.allowed=allowed_destinations
        self.liquidity=LiquidityMonitor(registry,accounting.alias,liquidity_policy)
    def register_custody(self,manifest,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        if type(manifest) is not OfflineCustodyManifest or manifest.owner_anchor.network!=self.exchange.identity.network:raise CompatibilityError(5001)
        evidence=self.verifier.verify(manifest)
        _,client,_=self.registry._binding(self.accounting.alias)
        for address in manifest.addresses:
            if not AddressClient(client.rpc).validate(address).core_valid or client.address_info(address).get('ismine') is not False:raise FinancialSafetyError(8011)
        self.store.bind_custody_profile(self.instance,manifest.to_dict(),evidence)
    def _profile(self,custody_id,digest=None):
        row=self.store.custody_profile(self.instance,identifier(custody_id))
        if row is None or digest is not None and row['digest']!=digest:raise FinancialSafetyError(8011)
        manifest=_manifest(row['record'],self.exchange.identity.network)
        if self.verifier.verify(manifest)!=row['verification']:raise FinancialSafetyError(8011)
        return manifest
    def _approve(self,approved,evidence):
        text=canonical(evidence);approvers=self.approval.approvers(freeze(approved),freeze(json.loads(text)))
        if type(approvers) is not tuple or not self._minimum_approvers<=len(approvers)<=16 or len(set(approvers))!=len(approvers):raise FinancialSafetyError(8001)
        for actor in approvers:identifier(actor)
        approved.update(approvers=sorted(approvers),evidence_digest=hashlib.sha256(text.encode()).hexdigest())
        return approved
    def _terms(self,operation_id,custody_id,destination,amount,limits,direction,evidence):
        identifier(operation_id)
        if type(amount) is not Amount or amount.units==0 or type(limits) is not FeeLimits or type(destination) is not Address:raise ValidationError(4005)
        if amount>self.limits.maximum_transaction or amount+limits.maximum_fee>self.limits.maximum_pending:raise FinancialSafetyError(8007)
        profile=self._profile(custody_id);binding=self.registry.select('hot',self.accounting.alias)
        if direction=='HOT_TO_COLD' and (destination not in self.allowed or destination not in profile.addresses):raise FinancialSafetyError(8001)
        if direction=='COLD_TO_HOT' and destination.text!=binding['anchor']:raise FinancialSafetyError(8006)
        if destination.network!=self.exchange.identity.network:raise CompatibilityError(5001)
        return self._approve(dict(operation_id=operation_id,instance=self.instance,purpose='TREASURY_OUT' if direction=='HOT_TO_COLD' else 'TREASURY_IN',
            direction=direction,custody_id=custody_id,manifest_digest=profile.digest,genesis=destination.network.genesis_hash,
            node=self.exchange.node_id,wallet_alias=self.accounting.alias,scope=network_scope(destination.network),
            destination=destination.text,script=destination.script_pub_key.hex(),units=amount.units,
            maximum_network_fee=limits.maximum_fee.units,maximum_rate=[limits.maximum_rate.numerator,limits.maximum_rate.denominator],
            change=binding['anchor'] if direction=='HOT_TO_COLD' else profile.owner_anchor.text,customer_charge=0,policy=self._approval_id),evidence)
    def _wallet(self,row,*,spending=True):
        self._profile(row['approved']['custody_id'],row['approved']['manifest_digest'])
        return super()._wallet(row,spending=spending)
    def authorize(self,operation_id,*,custody_id,destination,amount,fee_limits,approval_evidence=None,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        approved=self._terms(operation_id,custody_id,destination,amount,fee_limits,'HOT_TO_COLD',approval_evidence)
        available=self.liquidity.observe().available
        if available is None or available.units-amount.units-fee_limits.maximum_fee.units<self.liquidity.policy.minimum.units:raise FinancialSafetyError(8007)
        self._wallet(dict(operation_id=operation_id,approved=approved,inputs=None))
        return self._view(self.store.authorize_treasury(self.instance,operation_id,approved))
    def request_replenishment(self,operation_id,*,custody_id,amount,fee_limits,approval_evidence=None,authorize=False):
        self.store.require_execution_enabled(self.instance)
        if authorize is not True:raise FinancialSafetyError(8001)
        self.accounting.require_ready()
        binding=self.registry.select('hot',self.accounting.alias)
        target=Address.parse(binding['anchor'],self.exchange.identity.network)
        self.store.protect_internal_destination(self.instance,self.accounting.alias,target)
        approved=self._terms(operation_id,custody_id,target,amount,fee_limits,'COLD_TO_HOT',approval_evidence)
        self.store.authorize_treasury(self.instance,operation_id,approved)
        return TreasuryEnvelope(freeze(approved))
    def claim_replenishment(self,operation_id):
        self.store.require_execution_enabled(self.instance)
        row=self.store.withdrawal(self.instance,identifier(operation_id))
        if row is None or row['approved'].get('purpose')!='TREASURY_IN':raise FinancialSafetyError(8009)
        self._profile(row['approved']['custody_id'],row['approved']['manifest_digest'])
        self.accounting.require_ready()
        return self.store.claim_withdrawal(self.instance,operation_id)
    def _in_row(self,claim,states):
        row=self.store.withdrawal(self.instance,claim.operation_id);self.store.verify_withdrawal_claim(row,claim,states)
        if (row['approved'].get('purpose')!='TREASURY_IN' or row['approved']['node']!=self.exchange.node_id
                or row['approved']['scope']!=network_scope(self.exchange.identity.network) or row['approved']['wallet_alias']!=self.accounting.alias):raise CompatibilityError(5001)
        self._profile(row['approved']['custody_id'],row['approved']['manifest_digest'])
        return row
    def import_replenishment(self,claim,artifact,*,authorize=False):
        self.store.require_execution_enabled(self.instance)
        if authorize is not True:raise FinancialSafetyError(8001)
        row=self._in_row(claim,('CLAIMED',));approved=row['approved']
        if (artifact.get('operation_id')!=claim.operation_id or artifact.get('manifest_digest')!=approved['manifest_digest']
                or artifact.get('request_digest')!=hashlib.sha256(canonical(approved).encode()).hexdigest()):raise FinancialSafetyError(8009)
        _,client,_=self.registry._binding(self.accounting.alias);tx=client._operations
        final=tx.psbt_finalize(artifact['psbt'])
        if not final.complete:raise FinancialSafetyError(8013)
        transaction=final.transaction;profile=self._profile(approved['custody_id'],approved['manifest_digest'])
        scripts={a.script_pub_key.hex() for a in profile.addresses};candidates=[]
        tip=self.exchange.rpc.call('getbestblockhash')
        for spent in tx.spent_outputs(transaction):
            observed=UTXOClient(client.rpc).lookup(spent.outpoint)
            if (spent.script.hex() not in scripts or observed.state!=UTXOState.UNSPENT or observed.confirmations<1
                    or observed.coinbase and observed.confirmations<101 or observed.best_block_hash!=tip
                    or observed.amount!=spent.amount or observed.script_pub_key.raw!=spent.script):raise FinancialSafetyError(8008)
            candidates.append(dict(txid=spent.outpoint.txid,vout=spent.outpoint.index,units=spent.amount.units,script=spent.script.hex()))
        fee=tx._limits(transaction,self._fees(row));position=artifact.get('change_position')
        hypothetical=dict(row,inputs=candidates)
        mapping=WithdrawalService._verify(self,hypothetical,transaction,position)
        measured=measure_authorization(transaction,{(v['txid'],v['vout']):v['script'] for v in candidates})
        if transaction.metrics.weight>400000 or measured['verification_cost']>16000:raise FinancialSafetyError(8007)
        if tx.test_acceptance(transaction.raw,limits=self._fees(row))['allowed'] is not True or self.exchange.rpc.call('getbestblockhash')!=tip:raise FinancialSafetyError(8013)
        self.store.reserve_exact_inputs(self.instance,claim,candidates,self.limits.maximum_pending.units)
        # No new transaction is constructed here: these states persist the exact
        # independently Core-signed artifact and its verified accounting evidence.
        for before,after in (('RESERVED','CONSTRUCTED'),('CONSTRUCTED','FUNDED'),('FUNDED','SIGNED'),('SIGNED','VALIDATED')):
            self.store.transition_withdrawal(self.instance,claim,(before,),after,raw=transaction.raw,fee=fee.fee.units,
                txid=transaction.txid.value,wtxid=transaction.wtxid.value,change_position=position,mapping=mapping)
        return self._view(self.store.withdrawal(self.instance,claim.operation_id))
    def _receipt(self,claim):
        row=self.store.withdrawal(self.instance,claim.operation_id)
        self.store.verify_withdrawal_claim(row,claim,('SUBMISSION_PREPARED','SUBMITTED','CONFIRMED','RECONCILIATION_REQUIRED'))
        tip,height,client=self.accounting.monitor._accounting();recipient=row['mapping'][0]
        try:value=client.rpc.call('gettransaction',[row['txid']])
        except CoreRPCError as error:
            if error.core_rpc_code!=-5:raise
            value=None
        count=None
        if value is not None:
            actual=client._operations.decode(value['hex'])
            if actual.raw!=row['raw'] or actual.wtxid.value!=row['wtxid']:raise FinancialSafetyError(8008)
            count=value.get('confirmations')
            if type(count) is not int or count<0:raise FinancialSafetyError(8008)
            if count:
                block=hash_identifier(value.get('blockhash'));header=client.rpc.call('getblockheader',[block])
                if header.get('confirmations')!=count or height-header['height']+1!=count or client.rpc.call('getblockhash',[header['height']])!=block:raise FinancialSafetyError(8008)
        if not count:
            output=UTXOClient(client.rpc).lookup(OutPoint(row['txid'],recipient['vout']))
            if (output.state!=UTXOState.UNSPENT or output.best_block_hash!=tip or output.amount!=Amount(recipient['units'])
                    or output.script_pub_key.raw.hex()!=recipient['script']):raise FinancialSafetyError(8008)
            count=output.confirmations
        if client.rpc.call('getbestblockhash')!=tip:raise FinancialSafetyError(8016)
        self.store.record_treasury_receipt(self.instance,claim,dict(txid=row['txid'],tip=tip,units=recipient['units'],
            script=recipient['script'],vout=recipient['vout'],confirmations=count,status='CONFIRMED' if count else 'UNCONFIRMED'))
    def _receipt_or_hold(self,claim):
        try:self._receipt(claim)
        except Exception:
            try:self.store.hold_withdrawal(self.instance,claim)
            finally:raise FinancialSafetyError(8008,reconciliation_required=True,financially_sensitive=True) from None
    def broadcast(self,claim,*,authorize=False):
        result=super().broadcast(claim,authorize=authorize);self._receipt_or_hold(claim);return result
    def broadcast_replenishment(self,claim,*,authorize=False):
        self.store.require_execution_enabled(self.instance)
        if authorize is not True:raise FinancialSafetyError(8001)
        row=self._in_row(claim,('VALIDATED',));self.accounting.require_ready()
        _,client,_=self.registry._binding(self.accounting.alias);tx=client._operations
        transaction=tx.decode(row['raw'])
        if transaction.txid.value!=row['txid'] or transaction.wtxid.value!=row['wtxid']:raise FinancialSafetyError(8006)
        WithdrawalService._verify(self,row,transaction,row['change_position']);tx._limits(transaction,self._fees(row))
        submission=self._journal_id(claim.operation_id,'broadcast')
        self.store.transition_withdrawal(self.instance,claim,('VALIDATED',),'SUBMISSION_PREPARED',submission=submission)
        try:
            actual=tx.broadcast(row['raw'],limits=self._fees(row),operation_id=submission,authorize=True)
            if actual.value!=row['txid']:raise FinancialSafetyError(8006)
            result=self._view(self.store.transition_withdrawal(self.instance,claim,('SUBMISSION_PREPARED',),'SUBMITTED'))
        except Exception:self.store.hold_withdrawal(self.instance,claim);raise
        self._receipt_or_hold(claim);return result
    def reconcile(self,claim):
        row=self.store.withdrawal(self.instance,claim.operation_id)
        if row is not None and row['approved'].get('purpose')=='TREASURY_IN':
            self._in_row(claim,('SUBMISSION_PREPARED','SUBMITTED','CONFIRMED','RECONCILIATION_REQUIRED'))
            _,client,_=self.registry._binding(self.accounting.alias)
            evidence=self.registry.journal.evidence(row['submission']) if row['submission'] is not None else None
            if evidence is None or evidence['kind']!='broadcast' or evidence['evidence'].get('raw')!=row['raw']:
                self.store.hold_withdrawal(self.instance,claim);return self._view(self.store.withdrawal(self.instance,claim.operation_id))
            status=client._operations.reconcile(row['submission'])
            if status.value not in ('MEMPOOL_OBSERVED','CONFIRMED'):
                self.store.hold_withdrawal(self.instance,claim);return self._view(self.store.withdrawal(self.instance,claim.operation_id))
            if row['state']=='CONFIRMED' and status.value!='CONFIRMED':
                self.store.hold_withdrawal(self.instance,claim);return self._view(self.store.withdrawal(self.instance,claim.operation_id))
            self._receipt(claim);target='CONFIRMED' if status.value=='CONFIRMED' else 'SUBMITTED'
            if row['state']!=target:self.store.transition_withdrawal(self.instance,claim,(row['state'],),target)
            return self._view(self.store.withdrawal(self.instance,claim.operation_id))
        result=super().reconcile(claim)
        if result.state in ('SUBMITTED','CONFIRMED'):self._receipt_or_hold(claim)
        return result
    def recover_replenishment(self,operation_id,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        row=self.store.withdrawal(self.instance,identifier(operation_id))
        if row is None or row['approved'].get('purpose')!='TREASURY_IN':raise FinancialSafetyError(8009)
        if (row['approved']['node']!=self.exchange.node_id or row['approved']['scope']!=network_scope(self.exchange.identity.network)
                or row['approved']['wallet_alias']!=self.accounting.alias):raise CompatibilityError(5001)
        self.accounting.monitor._accounting()
        self._profile(row['approved']['custody_id'],row['approved']['manifest_digest'])
        return self.store.recover_submission_claim(self.instance,row)
