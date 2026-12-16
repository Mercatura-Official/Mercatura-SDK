# SPDX-License-Identifier: MIT
"""Durable address assignment before release, with Core-label issuance reconciliation."""
from dataclasses import dataclass,field
from enum import Enum
import hashlib
from pathlib import Path
from mercatura.addresses import Address
from mercatura.errors import FinancialSafetyError,CompatibilityError,ValidationError,CoreRPCError
from mercatura.rpc.models import hex_bytes
from .models import identifier,canonical
from .wallets import LocalBackupVerifier


class AddressPolicy(str,Enum):
    STANDARD_PQ='STANDARD_PQ'
    MERCAWEAVE='MERCAWEAVE'


@dataclass(frozen=True)
class AddressAllocation:
    allocation_id: str
    customer_id: str | None=field(repr=False)
    wallet_alias: str
    policy: AddressPolicy
    _address: Address=field(repr=False)
    group_info: object=field(repr=False)
    @property
    def address(self):
        if self.customer_id is None:raise FinancialSafetyError(8001)
        return self._address


class AddressAllocator:
    def __init__(self,registry):
        self.registry=registry;self.exchange=registry.exchange;self.store=registry.store
        self.instance=self.exchange.identity.instance_id
    def _digest(self,operation):return hashlib.sha256(canonical([self.instance,self.exchange.node_id,operation]).encode()).hexdigest()
    def _issue_id(self,operation):return self.registry._operation_id('issue-'+self._digest(operation))
    def _backup_id(self,operation):return self.registry._operation_id('backup-'+self._digest(operation))

    def _proof(self,client,address,policy):
        if type(address) is not Address or address.network!=self.exchange.identity.network or address.witness_version!=(3 if policy==AddressPolicy.MERCAWEAVE else 2):raise CompatibilityError(5001)
        info=client.address_info(address)
        if info.get('ismine') is not True or info.get('scriptPubKey')!=address.script_pub_key.hex():raise CompatibilityError(5001)
        if policy==AddressPolicy.STANDARD_PQ:return None
        if info.get('pq_group_authenticated') is not True or info.get('pq_group_authentication_pending') is not False or info.get('mercaweave_active') is not True:raise FinancialSafetyError(8011)
        values={}
        for name,bound in (('pq_group_account',2**32-1),('pq_group_purpose',2),('pq_group_index',2**32-1),('pq_address_index',63)):
            value=info.get(name)
            if type(value) is not int or not 0<=value<=bound:raise ValidationError(4005)
            values[name]=value
        for name,size in (('pq_group_public_key',1952),('pq_address_nonce',32)):
            value=hex_bytes(info.get(name),maximum_bytes=size)
            if len(value)!=size:raise ValidationError(4005)
            values[name]=value.hex()
        return values

    def _result(self,row):
        binding,client,info=self.registry._binding(row['alias'])
        if row['state']!='READY':raise FinancialSafetyError(8008)
        address=Address.parse(row['address'],self.exchange.identity.network)
        policy=AddressPolicy(row['policy']);groups=self._proof(client,address,policy)
        if groups!=row['groups']:raise CompatibilityError(5001)
        saved=row['backup'];verified=LocalBackupVerifier(assert_local_core=True).verify(saved['node_path'])
        if verified.digest!=saved['digest'] or verified.bytes_verified!=saved['bytes_verified']:raise FinancialSafetyError(8011)
        return AddressAllocation(row['id'],row['customer'],row['alias'],policy,address,groups)

    def _finish(self,row,backup_path,authorize):
        binding,client,info=self.registry._binding(row['alias'])
        issue=self.registry.journal.evidence(self._issue_id(row['id']))
        if issue is None or issue['state'] not in ('COMPLETED','RECONCILED'):raise FinancialSafetyError(8008)
        plan=dict(node_path=str(backup_path),journal_operation=self._backup_id(row['id']))
        self.store.plan_allocation_backup(self.instance,row['id'],plan)
        previous=self.registry.journal.evidence(plan['journal_operation'])
        if previous is None:
            self.registry.backup(row['alias'],str(backup_path),operation_id='backup-'+self._digest(row['id']),
                authorize=authorize,verifier=LocalBackupVerifier(assert_local_core=True))
            previous=self.registry.journal.evidence(plan['journal_operation'])
        if (previous is None or previous['kind']!='wallet_mutation' or previous['state']!='COMPLETED'
                or previous['evidence'].get('scope')!=client._operations._scope()
                or previous['evidence'].get('method')!='backupwallet'
                or previous['evidence'].get('node_path')!=str(backup_path)):raise FinancialSafetyError(8008)
        verified=LocalBackupVerifier(assert_local_core=True).verify(str(backup_path))
        backup=dict(status='HASH_VERIFIED',digest=verified.digest,bytes_verified=verified.bytes_verified,node_path=str(backup_path),
            verifier='local',maximum_bytes=268435456,journal_operation=plan['journal_operation'])
        self.store.record_backup(self.instance,row['alias'],{k:v for k,v in backup.items() if k!='journal_operation'})
        self.store.finish_allocation(self.instance,row['id'],backup)
        return self._result(self.store.allocation(self.instance,row['id']))

    def allocate(self,customer_id,alias,*,policy,operation_id,backup_path,authorize=False,rotate=False,use_preallocated=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(operation_id);identifier(alias)
        if customer_id is not None:identifier(customer_id)
        if type(policy) is not AddressPolicy or type(rotate) is not bool or type(use_preallocated) is not bool:raise ValidationError(4005)
        self.registry.select('deposit',alias)
        previous=self.store.allocation(self.instance,operation_id)
        current=None if customer_id is None else self.store.customer_allocation(self.instance,customer_id)
        if previous is None and not use_preallocated and not (current and not rotate):LocalBackupVerifier(assert_local_core=True).preflight(str(backup_path))
        details=dict(kind='allocation',alias=alias,customer=customer_id,policy=policy.value,rotate=rotate,use_preallocated=use_preallocated,node=self.exchange.node_id)
        row,new=self.store.reserve_allocation(self.instance,operation_id,details,'sdk4-address:'+self._digest(operation_id))
        if row['state']=='READY':return self._result(row)
        if not new:raise FinancialSafetyError(8008)  # Explicit reconciliation, never another issuance.
        binding,client,info=self.registry._binding(alias)
        if not client.readiness(mercaweave=policy==AddressPolicy.MERCAWEAVE).ready:raise FinancialSafetyError(8011)
        # Use the same operation identity namespace as all registry wallet mutations.
        address=client.receive(operation_id=self._issue_id(operation_id),label=row['label'],
            mercaweave=policy==AddressPolicy.MERCAWEAVE,authorize=True)
        groups=self._proof(client,address,policy)
        self.store.associate_allocation(self.instance,row['id'],address.text,address.script_pub_key.hex(),groups)
        return self._finish(self.store.allocation(self.instance,operation_id),backup_path,authorize)

    def reconcile(self,operation_id,*,backup_path,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(operation_id);row=self.store.allocation(self.instance,operation_id)
        if row is None:raise FinancialSafetyError(8008)
        if row['state']=='READY':return self._result(row)
        binding,client,info=self.registry._binding(row['alias'])
        try:addresses=client.rpc.call('getaddressesbylabel',[row['label']])
        except CoreRPCError as error:
            if error.core_rpc_code==-11:return None  # UNKNOWN; absence never permits recreation.
            raise
        if type(addresses) is not dict or len(addresses)!=1:raise FinancialSafetyError(8008)
        address=Address.parse(next(iter(addresses)),self.exchange.identity.network);policy=AddressPolicy(row['policy'])
        groups=self._proof(client,address,policy)
        self.store.associate_allocation(self.instance,row['id'],address.text,address.script_pub_key.hex(),groups)
        method='getnewmercaweaveaddress' if policy==AddressPolicy.MERCAWEAVE else 'getnewaddress'
        self.registry.journal._reconcile_address_issuance(self._issue_id(row['id']),client._operations._scope(),method)
        return self._finish(self.store.allocation(self.instance,operation_id),backup_path,authorize)

    def preallocate(self,alias,*,policy,operation_id,count,backup_directory,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(operation_id);identifier(alias)
        if type(count) is not int or not 1<=count<=100 or type(policy) is not AddressPolicy:raise ValidationError(4005)
        self.store.preallocation_request(self.instance,operation_id,dict(kind='preallocation',alias=alias,policy=policy.value,count=count))
        receipts=[]
        for index in range(count):
            child='pool-'+self._digest(operation_id+':'+str(index))
            receipt=self.allocate(None,alias,policy=policy,operation_id=child,backup_path=str(Path(backup_directory)/(child+'.dat')),authorize=True)
            receipts.append(receipt.allocation_id)
        return tuple(receipts)
