# SPDX-License-Identifier: MIT
"""Deployment and merchant scopes over existing ledgers, without a hosted server."""
from dataclasses import dataclass,field
from enum import Enum
import json
from mercatura.errors import ValidationError,FinancialSafetyError,CompatibilityError
from mercatura.exchange.models import canonical,identifier,network_scope
from mercatura.wallet.independent import WalletKind
from .storage import MerchantStore,_hash
from .invoices import InvoiceReader
from .payments import PaymentReader,MerchantPaymentMonitor
from .payment_sources import NativeReceiptSource,CoreReceiptSource
from .settlement import MerchantSettlementEngine
from .events import MerchantEventStream


class ProcessorMode(str,Enum):
    SINGLE_MERCHANT='SINGLE_MERCHANT'
    NONCUSTODIAL_PROCESSOR='NONCUSTODIAL_PROCESSOR'
    AUTHORIZED_CUSTODIAL_PROCESSOR='AUTHORIZED_CUSTODIAL_PROCESSOR'
    WATCH_ONLY_GATEWAY='WATCH_ONLY_GATEWAY'


@dataclass(frozen=True)
class ProcessorPolicy:
    mode: ProcessorMode
    spending_policy_id: str|None=None
    custody_authorization_id: str|None=None

    def __post_init__(self):
        if type(self.mode) is not ProcessorMode:raise ValidationError(4005)
        for value in (self.spending_policy_id,self.custody_authorization_id):
            if value is not None:identifier(value)
        if self.mode in (ProcessorMode.NONCUSTODIAL_PROCESSOR,ProcessorMode.WATCH_ONLY_GATEWAY):
            if self.spending_policy_id is not None or self.custody_authorization_id is not None:raise FinancialSafetyError(8011)
        if self.mode==ProcessorMode.AUTHORIZED_CUSTODIAL_PROCESSOR and (self.spending_policy_id is None or self.custody_authorization_id is None):raise FinancialSafetyError(8011)

    @property
    def financial_role_available(self):return self.mode in (ProcessorMode.SINGLE_MERCHANT,ProcessorMode.AUTHORIZED_CUSTODIAL_PROCESSOR) and self.spending_policy_id is not None

    def to_dict(self):return dict(mode=self.mode.value,spending_policy_id=self.spending_policy_id,custody_authorization_id=self.custody_authorization_id)


def _profile_name(deployment):return 'merchant-processor-'+_hash([identifier(deployment)])
def _role_name(deployment,wallet):return 'merchant-processor-wallet-'+_hash([identifier(deployment),identifier(wallet)])


class MerchantProcessor:
    """Explicit configuration only; a profile or role never authorizes a spend."""
    def __init__(self,merchants: MerchantStore,deployment_id: str):
        if type(merchants) is not MerchantStore:raise ValidationError(4005)
        self.merchants=merchants;self.store=merchants.store;self.instance=merchants.instance;self.deployment=identifier(deployment_id)

    def configure(self,merchant: str,policy: ProcessorPolicy,*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(merchant)
        if type(policy) is not ProcessorPolicy:raise ValidationError(4005)
        name=_profile_name(self.deployment)
        encoded=canonical(dict(schema_version=1,deployment=self.deployment,merchant=merchant,scope=network_scope(self.merchants.identity.network),policy=policy.to_dict()))
        with self.store._atomic() as db:
            self.merchants._merchant(db,merchant,active=True)
            # One indexed original establishes mode; SINGLE_MERCHANT admits one
            # permanent merchant identity, including under concurrent setup.
            first=db.execute('SELECT merchant,value FROM m_checkpoints WHERE instance=? AND name=? ORDER BY merchant LIMIT 1',(self.instance,name)).fetchone()
            if first is not None:
                prior=json.loads(first[1])
                if prior['policy']['mode']!=policy.mode.value:raise FinancialSafetyError(8018)
                if policy.mode==ProcessorMode.SINGLE_MERCHANT and first[0]!=merchant:raise FinancialSafetyError(8011)
            old=db.execute('SELECT value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,merchant,name)).fetchone()
            if old is not None:
                if old!=(encoded,):raise FinancialSafetyError(8018)
            else:db.execute('INSERT INTO m_checkpoints VALUES (?,?,?,0,?)',(self.instance,merchant,name,encoded))
        return self.scope(merchant)

    def scope(self,merchant: str):return MerchantScope(self.merchants,self.deployment,merchant)

    def assign_wallet(self,merchant: str,wallet: str,roles: tuple[str,...],*,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        scope=self.scope(merchant);binding=self.merchants.wallet(merchant,wallet)
        if (type(roles) is not tuple or not roles or len(roles)>4 or len(set(roles))!=len(roles)
                or any(type(r) is not str or r not in binding['capabilities'] for r in roles)):raise FinancialSafetyError(8011)
        roles=tuple(r for r in ('monitor','issue','spend','offline_sign') if r in roles)
        if any(r in roles for r in ('spend','offline_sign')) and not scope.policy.financial_role_available:raise FinancialSafetyError(8011)
        if scope.policy.mode==ProcessorMode.WATCH_ONLY_GATEWAY and roles!=('monitor',):raise FinancialSafetyError(8011)
        encoded=canonical(dict(schema_version=1,deployment=self.deployment,wallet=wallet,binding=binding['source_identity'],roles=roles,policy=scope.policy.to_dict()))
        with self.store._atomic() as db:
            self.merchants._merchant(db,merchant,active=True)
            name=_role_name(self.deployment,wallet)
            old=db.execute('SELECT value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,merchant,name)).fetchone()
            if old is not None:
                if old!=(encoded,):raise FinancialSafetyError(8018)
            else:db.execute('INSERT INTO m_checkpoints VALUES (?,?,?,0,?)',(self.instance,merchant,name,encoded))
        return roles


@dataclass(frozen=True,init=False)
class MerchantScope:
    """Recover an actual configured scope, never accept caller-supplied policy."""
    merchants: MerchantStore=field(repr=False)
    store: object=field(repr=False)
    instance: str
    deployment: str
    merchant: str
    policy: ProcessorPolicy

    def __init__(self,merchants: MerchantStore,deployment: str,merchant: str):
        if type(merchants) is not MerchantStore:raise ValidationError(4005)
        identifier(deployment);identifier(merchant)
        for key,value in dict(merchants=merchants,store=merchants.store,instance=merchants.instance,deployment=deployment,merchant=merchant).items():object.__setattr__(self,key,value)
        with self.store._read() as db:
            merchants._merchant(db,merchant)
            row=db.execute('SELECT value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,merchant,_profile_name(deployment))).fetchone()
        if row is None:raise FinancialSafetyError(8011)
        value=json.loads(row[0])
        if (value.get('schema_version')!=1 or value.get('deployment')!=deployment or value.get('merchant')!=merchant
                or value.get('scope')!=network_scope(merchants.identity.network)):raise CompatibilityError(5001)
        p=value['policy']
        object.__setattr__(self,'policy',ProcessorPolicy(ProcessorMode(p['mode']),p['spending_policy_id'],p['custody_authorization_id']))

    def wallet_roles(self,wallet: str) -> tuple[str,...]:
        identifier(wallet);binding=self.merchants.wallet(self.merchant,wallet)
        with self.store._read() as db:
            row=db.execute('SELECT value FROM m_checkpoints WHERE instance=? AND merchant=? AND name=?',(self.instance,self.merchant,_role_name(self.deployment,wallet))).fetchone()
        if row is None:raise FinancialSafetyError(8011)
        value=json.loads(row[0])
        if (value.get('schema_version')!=1 or value.get('deployment')!=self.deployment or value.get('wallet')!=wallet
                or value.get('binding')!=binding['source_identity'] or value.get('policy')!=self.policy.to_dict()
                or type(value.get('roles')) is not list or any(r not in binding['capabilities'] for r in value['roles'])):raise FinancialSafetyError(8011)
        return tuple(value['roles'])

    def require_wallet_role(self,wallet: str,role: str,*,active=False):
        if role not in ('monitor','issue','spend','offline_sign'):raise ValidationError(4005)
        with self.store._read() as db:self.merchants._merchant(db,self.merchant,active=active)
        if role not in self.wallet_roles(wallet):raise FinancialSafetyError(8011)
        if role in ('spend','offline_sign') and not self.policy.financial_role_available:raise FinancialSafetyError(8011)

    def invoices(self):return InvoiceReader(self.merchants,self.merchant)
    def payments(self):return PaymentReader(self.merchants,self.merchant)
    def events(self,event_store):return MerchantEventStream(self.merchants,self.merchant,event_store)

    def monitor(self,source: NativeReceiptSource|CoreReceiptSource) -> MerchantPaymentMonitor:
        if type(source) not in (NativeReceiptSource,CoreReceiptSource):raise ValidationError(4005)
        self.require_wallet_role(source.wallet_id,'monitor')
        if self.policy.mode in (ProcessorMode.NONCUSTODIAL_PROCESSOR,ProcessorMode.WATCH_ONLY_GATEWAY):
            if type(source) is NativeReceiptSource:
                if source.database.identity.kind!=WalletKind.WATCH_ONLY or source.database.vault() is not None:raise FinancialSafetyError(8011)
            else:
                binding,client,info=source.monitor.registry._binding(source.wallet_id)
                if binding['custody']!='watch_only' or client.rpc.call('getwalletinfo').get('private_keys_enabled') is not False:raise FinancialSafetyError(8011)
        return MerchantPaymentMonitor(self.merchants,self.merchant,source)

    def settlement(self,source: NativeReceiptSource|CoreReceiptSource):return MerchantSettlementEngine(self.monitor(source))
