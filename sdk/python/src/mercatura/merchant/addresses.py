# SPDX-License-Identifier: MIT
"""Original-operation merchant issuance through existing qualified wallet engines."""
from pathlib import Path
from mercatura.addresses import Address
from mercatura.errors import ValidationError,FinancialSafetyError,CompatibilityError
from mercatura.exchange.addresses import AddressAllocator,AddressPolicy
from mercatura.exchange.models import canonical
from mercatura.rpc.models import freeze
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.group_addresses import GroupAddressManager
from .storage import MerchantStore,MerchantWalletBinding,_hash


class IndependentMerchantIssuer:
    def __init__(self,manager: AddressManager|GroupAddressManager,*,group=None):
        if type(manager) not in (AddressManager,GroupAddressManager):raise ValidationError(4005)
        self.manager=manager;self.group=group
        self.database=manager._db if type(manager) is AddressManager else manager.database
        identity=self.database.identity
        if type(manager) is GroupAddressManager and group is None:raise ValidationError(4005)
        if type(manager) is AddressManager and group is not None:raise ValidationError(4005)
        capabilities=('monitor',) if type(manager) is AddressManager and identity.kind.value=='WATCH_ONLY' else ('monitor','issue')
        self.binding=MerchantWalletBinding(identity.wallet_id,identity.network,identity.kind.value,identity.wallet_id,capabilities)
        self.context=dict(source=self.binding.source_key,group=None if group is None else group.record_id)

    def check_binding(self):
        database=self.manager._db if type(self.manager) is AddressManager else self.manager.database
        if database is not self.database or database.identity.wallet_id!=self.binding.wallet_id or database.identity.network!=self.binding.network:
            raise CompatibilityError(5001)
        if (None if self.group is None else self.group.record_id)!=self.context['group']:
            raise CompatibilityError(5001)

    def issue(self,operation: str,scheme: str,*,authorize: bool=False):
        if authorize is not True:raise FinancialSafetyError(8011)
        self.check_binding()
        if type(self.manager) is AddressManager:
            if scheme!='STANDARD_PQ':raise CompatibilityError(5004)
            row=self.manager.allocate(operation);address=Address.parse(row.address,self.database.identity.network)
            evidence=dict(record_id=row.record_id,sequence=row.sequence,wallet=self.binding.wallet_id)
        else:
            if scheme!='MERCAWEAVE':raise CompatibilityError(5004)
            row=self.manager.allocate(operation,self.group,authorize=True);address=Address.parse(row.address,self.database.identity.network)
            evidence=dict(record_id=row.record.record_id,sequence=row.record.sequence,wallet=self.binding.wallet_id,group=row.group_id)
        return address,evidence

    def recover(self,operation: str,scheme: str,*,authorize: bool=False):
        if authorize is not True:raise FinancialSafetyError(8011)
        # No missing record can become a new issuance during reconciliation.
        with self.database._atomic(write=False) as db:
            table='wallet_addresses' if type(self.manager) is AddressManager else 'wallet_group_issuance'
            if db.execute('SELECT 1 FROM '+table+' WHERE operation=?',(operation,)).fetchone() is None:raise FinancialSafetyError(8008)
        return self.issue(operation,scheme,authorize=True)


class RPCMerchantIssuer:
    def __init__(self,allocator: AddressAllocator,alias: str,backup_path: Path):
        if type(allocator) is not AddressAllocator:raise ValidationError(4005)
        self.allocator=allocator;self.alias=alias;self.backup_path=Path(backup_path)
        row=allocator.registry.select('deposit',alias)
        network=allocator.exchange.identity.network
        source=canonical(dict(endpoint=allocator.exchange._endpoint,wallet=row['wallet'],anchor=row['anchor']))
        self.binding=MerchantWalletBinding(alias,network,'RPC_BACKED',source,('monitor','issue'))
        self.context=dict(source=self.binding.source_key,group=None)

    def check_binding(self):
        row=self.allocator.registry.select('deposit',self.alias)
        source=canonical(dict(endpoint=self.allocator.exchange._endpoint,wallet=row['wallet'],anchor=row['anchor']))
        if source!=self.binding.source_identity or self.allocator.exchange.identity.network!=self.binding.network:
            raise CompatibilityError(5001)

    def issue(self,operation: str,scheme: str,*,authorize: bool=False):
        if authorize is not True:raise FinancialSafetyError(8011)
        self.check_binding()
        result=self.allocator.allocate('merchant-'+_hash([operation]),self.alias,policy=AddressPolicy(scheme),operation_id=operation,backup_path=self.backup_path,authorize=True)
        return result.address,dict(allocation_id=result.allocation_id,wallet=self.binding.wallet_id)

    def recover(self,operation: str,scheme: str,*,authorize: bool=False):
        if authorize is not True:raise FinancialSafetyError(8011)
        self.check_binding()
        result=self.allocator.reconcile(operation,backup_path=self.backup_path,authorize=True)
        if result.address.kind.value!=scheme:raise CompatibilityError(5004)
        return result.address,dict(allocation_id=result.allocation_id,wallet=self.binding.wallet_id)


class WatchOnlyMerchantIssuer:
    """Owner-side issuance mirrored into a separate, key-free monitoring ledger.

    Keep this coordinator in the owner process. Gateways receive only the public
    database and immutable invoice records, never this issuer or its owner handle.
    """
    def __init__(self,owner: IndependentMerchantIssuer|RPCMerchantIssuer,public_manager: AddressManager|GroupAddressManager,*,group=None):
        if type(owner) not in (IndependentMerchantIssuer,RPCMerchantIssuer):raise ValidationError(4005)
        self.owner=owner;self.public=IndependentMerchantIssuer(public_manager,group=group)
        self.database=self.public.database
        identity=self.database.identity
        if identity.kind.value!='WATCH_ONLY' or self.database.vault() is not None:raise FinancialSafetyError(8011)
        if owner.binding.mode=='WATCH_ONLY' or 'issue' not in owner.binding.capabilities:raise FinancialSafetyError(8011)
        self.binding=MerchantWalletBinding(identity.wallet_id,identity.network,'WATCH_ONLY',identity.wallet_id,('monitor','issue'))
        self.context=dict(source=self.binding.source_key,owner=owner.context,group=self.public.context['group'],kind='OWNER_PUBLIC_MIRROR_V1')
        self.check_binding()

    def check_binding(self):
        self.owner.check_binding();self.public.check_binding()
        if self.database.identity.kind.value!='WATCH_ONLY' or self.database.vault() is not None or self.owner.binding.network!=self.binding.network:raise CompatibilityError(5001)
        if self.public.group is not None:
            if type(self.owner) is not IndependentMerchantIssuer or self.owner.group is None:raise CompatibilityError(5004)
            a=self.owner.manager.groups._current(self.owner.group);b=self.public.manager.groups._current(self.public.group)
            if (a.account,a.purpose,a.group_index,a.public_key)!=(b.account,b.purpose,b.group_index,b.public_key):raise CompatibilityError(5001)

    def _mirror(self,operation,scheme,address,owner_evidence):
        if type(self.public.manager) is AddressManager:
            if scheme!='STANDARD_PQ':raise CompatibilityError(5004)
            row=self.public.manager.watch(operation,address,authorize=True)
            evidence=dict(record_id=row.record_id,sequence=row.sequence,wallet=self.binding.wallet_id)
        else:
            mirrored,evidence=self.public.issue(operation,scheme,authorize=True)
            if mirrored!=address:raise FinancialSafetyError(8011)
        evidence['owner']=owner_evidence
        return address,evidence

    def issue(self,operation: str,scheme: str,*,authorize: bool=False):
        if authorize is not True:raise FinancialSafetyError(8011)
        self.check_binding()
        address,evidence=self.owner.issue(operation,scheme,authorize=True)
        return self._mirror(operation,scheme,address,evidence)

    def recover(self,operation: str,scheme: str,*,authorize: bool=False):
        if authorize is not True:raise FinancialSafetyError(8011)
        self.check_binding()
        # Missing private originals cannot become replacement private issuance.
        address,evidence=self.owner.recover(operation,scheme,authorize=True)
        return self._mirror(operation,scheme,address,evidence)


class MerchantAddressAllocator:
    def __init__(self,store: MerchantStore,merchant: str,issuer: IndependentMerchantIssuer|RPCMerchantIssuer|WatchOnlyMerchantIssuer):
        if type(store) is not MerchantStore or type(issuer) not in (IndependentMerchantIssuer,RPCMerchantIssuer,WatchOnlyMerchantIssuer):raise ValidationError(4005)
        self.store=store;self.merchant=merchant;self.issuer=issuer
        original=issuer.owner if type(issuer) is WatchOnlyMerchantIssuer else issuer
        if type(original) is RPCMerchantIssuer and (original.allocator.store is not store.store or original.allocator.instance!=store.instance):
            raise CompatibilityError(5001)
        self._verify_binding()

    def _verify_binding(self):
        self.issuer.check_binding()
        if type(self.issuer) is WatchOnlyMerchantIssuer:
            if self.store.wallet(self.merchant,self.issuer.owner.binding.wallet_id)!=freeze(self.issuer.owner.binding.to_dict()):raise CompatibilityError(5001)
        binding=self.issuer.binding
        if self.store.wallet(self.merchant,binding.wallet_id)!=freeze(binding.to_dict()):
            raise CompatibilityError(5001)

    def allocate(self,invoice: str,order_reference: str,*,scheme: str='STANDARD_PQ',details: dict|None=None,authorize: bool=False):
        self._verify_binding()
        if details is not None and type(details) is not dict:raise ValidationError(4005)
        details=dict(application={} if details is None else details,issuer=self.issuer.context)
        row,token,new=self.store.reserve_allocation(self.merchant,invoice,order_reference,self.issuer.binding.wallet_id,scheme=scheme,details=details,authorize=authorize)
        if row.state=='READY':return row
        if not new:raise FinancialSafetyError(8008)
        address,evidence=self.issuer.issue(row.operation_id,scheme,authorize=True)
        return self.store.complete_allocation(self.merchant,invoice,token,address,evidence=evidence)

    def reconcile(self,invoice: str,*,authorize: bool=False):
        if authorize is not True:raise FinancialSafetyError(8011)
        self._verify_binding();row=self.store.allocation(self.merchant,invoice)
        if row is None:raise FinancialSafetyError(8008)
        if row.request['details'].get('issuer')!=freeze(self.issuer.context):raise CompatibilityError(5001)
        address,evidence=self.issuer.recover(row.operation_id,row.request['scheme'],authorize=True)
        with self.store.store._read() as db:
            token=db.execute('SELECT token FROM m_allocations WHERE instance=? AND merchant=? AND invoice=?',(self.store.instance,self.merchant,invoice)).fetchone()[0]
        return self.store.complete_allocation(self.merchant,invoice,token,address,evidence=evidence)
