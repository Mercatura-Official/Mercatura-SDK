# SPDX-License-Identifier: MIT
"""Merchant-scoped metadata facade over the qualified SQLite exchange store."""
from dataclasses import dataclass
import hashlib
import json
import uuid
import time
from mercatura.addresses import Address
from mercatura.errors import ValidationError,FinancialSafetyError,CompatibilityError
from mercatura.exchange.models import ExchangeIdentity,canonical,identifier,network_scope
from mercatura.exchange.store import SQLiteExchangeStore
from mercatura.network import NetworkParameters
from mercatura.rpc.models import freeze


def _hash(value):return hashlib.sha256(canonical(value).encode()).hexdigest()


@dataclass(frozen=True)
class MerchantWalletBinding:
    wallet_id: str
    network: NetworkParameters
    mode: str
    source_identity: str
    capabilities: tuple[str,...]=('monitor',)

    def __post_init__(self):
        identifier(self.wallet_id);network_scope(self.network)
        if self.mode not in ('RPC_BACKED','PRIVATE','WATCH_ONLY','OFFLINE_SIGNER'):raise ValidationError(4005)
        if type(self.source_identity) is not str or not 1<=len(self.source_identity)<=4096:raise ValidationError(4005)
        if (type(self.capabilities) is not tuple or not 1<=len(self.capabilities)<=4
                or any(type(c) is not str for c in self.capabilities)
                or len(set(self.capabilities))!=len(self.capabilities)):raise ValidationError(4005)
        if any(c not in ('monitor','issue','spend','offline_sign') for c in self.capabilities):raise ValidationError(4005)
        if self.mode=='WATCH_ONLY' and any(c in self.capabilities for c in ('spend','offline_sign')):raise ValidationError(4005)
        object.__setattr__(self,'capabilities',tuple(c for c in ('monitor','issue','spend','offline_sign') if c in self.capabilities))
        canonical(self.to_dict())

    @property
    def source_key(self):return _hash([self.network.genesis_hash,self.source_identity])

    def to_dict(self):
        return dict(wallet_id=self.wallet_id,network=network_scope(self.network),mode=self.mode,
                    source_identity=self.source_identity,capabilities=list(self.capabilities))


@dataclass(frozen=True)
class MerchantAllocation:
    merchant_id: str
    invoice_id: str
    order_reference: str
    wallet_id: str
    operation_id: str
    state: str
    reserved_at: int
    address: Address|None
    request: object


class MerchantStore:
    """Caller-owned existing store. This facade never closes shared resources."""
    def __init__(self,store: SQLiteExchangeStore,identity: ExchangeIdentity):
        if type(store) is not SQLiteExchangeStore or type(identity) is not ExchangeIdentity:raise ValidationError(4005)
        self.store=store;self.identity=identity;self.instance=identity.instance_id
        store.bind_instance(identity)

    def _merchant(self,db,merchant,*,active=False):
        identifier(merchant)
        row=db.execute('SELECT identity,retired FROM m_merchants WHERE instance=? AND id=?',(self.instance,merchant)).fetchone()
        if row is None:raise ValidationError(4005)
        if active and row[1]:raise FinancialSafetyError(8011)
        return row

    def register(self,merchant: str,*,details: dict|None=None,authorize: bool=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(merchant);details={} if details is None else details
        if type(details) is not dict:raise ValidationError(4005)
        encoded=canonical(dict(merchant=merchant,network=network_scope(self.identity.network),details=details))
        with self.store._atomic() as db:
            prior=db.execute('SELECT identity FROM m_merchants WHERE instance=? AND id=?',(self.instance,merchant)).fetchone()
            if prior is not None:
                if prior[0]!=encoded:raise FinancialSafetyError(8002)
            else:db.execute('INSERT INTO m_merchants(instance,id,identity) VALUES (?,?,?)',(self.instance,merchant,encoded))
        return merchant

    def retire(self,merchant: str,*,authorize: bool=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        with self.store._atomic() as db:
            self._merchant(db,merchant);db.execute('UPDATE m_merchants SET retired=1 WHERE instance=? AND id=?',(self.instance,merchant))

    def bind_wallet(self,merchant: str,binding: MerchantWalletBinding,*,authorize: bool=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        if type(binding) is not MerchantWalletBinding or binding.network!=self.identity.network:raise CompatibilityError(5001)
        encoded=canonical(binding.to_dict())
        with self.store._atomic() as db:
            self._merchant(db,merchant,active=True)
            prior=db.execute('SELECT binding FROM m_wallets WHERE instance=? AND merchant=? AND id=?',(self.instance,merchant,binding.wallet_id)).fetchone()
            if prior is not None:
                if prior[0]!=encoded:raise FinancialSafetyError(8002)
                return
            if db.execute('SELECT 1 FROM m_wallets WHERE source=?',(binding.source_key,)).fetchone():raise FinancialSafetyError(8001)
            db.execute('INSERT INTO m_wallets VALUES (?,?,?,?,?,?)',(self.instance,merchant,binding.wallet_id,binding.network.genesis_hash,binding.source_key,encoded))

    def _binding(self,db,merchant,wallet,*,issuance=False):
        self._merchant(db,merchant,active=issuance);identifier(wallet)
        row=db.execute('SELECT binding FROM m_wallets WHERE instance=? AND merchant=? AND id=?',(self.instance,merchant,wallet)).fetchone()
        if row is None:raise FinancialSafetyError(8001)
        value=json.loads(row[0])
        if issuance and 'issue' not in value['capabilities']:raise FinancialSafetyError(8001)
        return value

    def wallet(self,merchant: str,wallet: str):
        with self.store._read() as db:return freeze(self._binding(db,merchant,wallet))

    def _allocation(self,db,merchant,invoice):
        row=db.execute('SELECT order_ref,wallet,operation,state,request,reserved_at FROM m_allocations WHERE instance=? AND merchant=? AND invoice=?',(self.instance,merchant,invoice)).fetchone()
        if row is None:return None
        address=db.execute('SELECT address FROM m_addresses WHERE instance=? AND merchant=? AND invoice=?',(self.instance,merchant,invoice)).fetchone()
        return MerchantAllocation(merchant,invoice,row[0],row[1],row[2],row[3],row[5],None if address is None else Address.parse(address[0],self.identity.network),freeze(json.loads(row[4])))

    def allocation(self,merchant: str,invoice: str) -> MerchantAllocation|None:
        identifier(invoice)
        with self.store._read() as db:
            self._merchant(db,merchant);return self._allocation(db,merchant,invoice)

    def reserve_allocation(self,merchant: str,invoice: str,order_reference: str,wallet: str,*,scheme: str='STANDARD_PQ',details: dict|None=None,authorize: bool=False):
        """Commit immutable intent/claim before calling any external issuer."""
        if authorize is not True:raise FinancialSafetyError(8001)
        for value in (invoice,order_reference,wallet):identifier(value)
        if scheme not in ('STANDARD_PQ','MERCAWEAVE') or (details is not None and type(details) is not dict):raise ValidationError(4005)
        request=canonical(dict(wallet=wallet,scheme=scheme,details={} if details is None else details))
        operation='merchant-issue-'+_hash([self.instance,merchant,invoice])
        with self.store._atomic() as db:
            self._binding(db,merchant,wallet,issuance=True)
            prior=db.execute('SELECT invoice,order_ref,wallet,request,token FROM m_allocations WHERE instance=? AND merchant=? AND (invoice=? OR order_ref=?)',(self.instance,merchant,invoice,order_reference)).fetchone()
            if prior is not None:
                if prior[:4]!=(invoice,order_reference,wallet,request):raise FinancialSafetyError(8002)
                return self._allocation(db,merchant,invoice),prior[4],False
            token=uuid.uuid4().hex
            db.execute("INSERT INTO m_allocations VALUES (?,?,?,?,?,?,?,?,?,'CLAIMED')",(self.instance,merchant,invoice,order_reference,wallet,request,operation,token,int(time.time())))
            return self._allocation(db,merchant,invoice),token,True

    def complete_allocation(self,merchant: str,invoice: str,token: str,address: Address,*,evidence: dict):
        """Trusted issuer boundary; evidence is not independent ownership proof."""
        identifier(invoice)
        if type(token) is not str or len(token)!=32 or type(address) is not Address or address.network!=self.identity.network or type(evidence) is not dict:raise ValidationError(4005)
        encoded=canonical(evidence)
        with self.store._atomic() as db:
            row=self._allocation(db,merchant,invoice)
            if row is None:raise FinancialSafetyError(8001)
            # Reconcile an already authorized original even after merchant
            # retirement. New claims still require active issuance authority.
            binding=self._binding(db,merchant,row.wallet_id)
            if 'issue' not in binding['capabilities']:raise FinancialSafetyError(8001)
            old=db.execute('SELECT token FROM m_allocations WHERE instance=? AND merchant=? AND invoice=?',(self.instance,merchant,invoice)).fetchone()
            if old!=(token,) or row.request['scheme']!=address.kind.value:raise FinancialSafetyError(8001)
            previous=db.execute('SELECT address,evidence FROM m_addresses WHERE instance=? AND merchant=? AND invoice=?',(self.instance,merchant,invoice)).fetchone()
            if previous is not None:
                if previous!=(address.text,encoded):raise FinancialSafetyError(8002)
            else:
                if db.execute('SELECT 1 FROM m_addresses WHERE genesis=? AND script=?',(address.network.genesis_hash,address.script_pub_key.hex())).fetchone():raise FinancialSafetyError(8001)
                db.execute('INSERT INTO m_addresses VALUES (?,?,?,?,?,?,?)',(self.instance,merchant,invoice,address.network.genesis_hash,address.script_pub_key.hex(),address.text,encoded))
            db.execute("UPDATE m_allocations SET state='READY' WHERE instance=? AND merchant=? AND invoice=?",(self.instance,merchant,invoice))
            return self._allocation(db,merchant,invoice)

    def allocations(self,merchant: str,*,after: str='',limit: int=128) -> tuple[MerchantAllocation,...]:
        if after!='':identifier(after)
        if type(limit) is not int or not 1<=limit<=self.store.policy.maximum_page_size:raise ValidationError(4005)
        with self.store._read() as db:
            self._merchant(db,merchant)
            ids=[r[0] for r in db.execute('SELECT invoice FROM m_allocations WHERE instance=? AND merchant=? AND invoice>? ORDER BY invoice LIMIT ?',(self.instance,merchant,after,limit))]
            return tuple(self._allocation(db,merchant,i) for i in ids)
