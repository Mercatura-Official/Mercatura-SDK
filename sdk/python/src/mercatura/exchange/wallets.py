# SPDX-License-Identifier: MIT
"""Explicit wallet roles, public identity anchors and conservative operational health."""
from dataclasses import dataclass,field
import hashlib
import os
from pathlib import Path
import stat
from typing import Protocol
from mercatura.addresses import Address
from mercatura.amounts import Amount,checked_total
from mercatura.blockchain.utxo import UTXOClient,UTXOState
from mercatura.errors import CompatibilityError,FinancialSafetyError,ResourceError,ValidationError
from mercatura.rpc.models import field_value,hash_identifier
from mercatura.transactions import SubmissionJournal
from mercatura.wallet import WalletClient,_name
from .models import canonical,identifier

ROLES=('deposit','hot','cold','monitoring')


@dataclass(frozen=True)
class UnlockPolicy:
    allow_unlock: bool=False
    maximum_seconds: int=300
    def __post_init__(self):
        if type(self.allow_unlock) is not bool or type(self.maximum_seconds) is not int or not 1<=self.maximum_seconds<=86400:raise ValidationError(4005)


@dataclass(frozen=True)
class BackupEvidence:
    status: str
    digest: str | None=field(default=None,repr=False)
    bytes_verified: int=0
    def __post_init__(self):
        if self.status not in ('COPY_REPORTED','HASH_VERIFIED'):raise ValidationError(4005)
        if type(self.bytes_verified) is not int or self.bytes_verified<0:raise ValidationError(4005)
        if self.status=='HASH_VERIFIED':
            hash_identifier(self.digest)
            if self.bytes_verified==0:raise ValidationError(4005)


class BackupVerifier(Protocol):
    def preflight(self,node_path: str):...
    def verify(self,node_path: str) -> BackupEvidence:...


class LocalBackupVerifier:
    def __init__(self,*,assert_local_core=False,maximum_bytes=268435456):
        if assert_local_core is not True:raise FinancialSafetyError(8011)
        if type(maximum_bytes) is not int or not 4096<=maximum_bytes<=2**63-1:raise ValidationError(4005)
        self.maximum_bytes=maximum_bytes
    def preflight(self,node_path):
        try:
            path=Path(node_path);parent=path.parent.lstat()
            if (os.name!='posix' or not path.is_absolute() or not stat.S_ISDIR(parent.st_mode)
                    or parent.st_uid!=os.getuid() or parent.st_mode&0o077
                    or path.exists() or path.is_symlink()):raise ResourceError(9011)
        except OSError:raise ResourceError(9011) from None
    def verify(self,node_path):
        fd=None
        try:
            if os.name!='posix':raise ResourceError(9011)
            path=Path(node_path)
            parent=path.parent.lstat()
            if not path.is_absolute() or not stat.S_ISDIR(parent.st_mode) or parent.st_uid!=os.getuid() or parent.st_mode&0o077:raise ResourceError(9011)
            fd=os.open(path,os.O_RDONLY|os.O_NOFOLLOW|os.O_NONBLOCK)
            meta=os.fstat(fd)
            if not stat.S_ISREG(meta.st_mode) or meta.st_uid!=os.getuid() or meta.st_mode&0o077 or not 16<=meta.st_size<=self.maximum_bytes:raise ResourceError(9011)
            digest=hashlib.sha256();count=0;header=None
            while True:
                chunk=os.read(fd,min(1048576,self.maximum_bytes-count+1))
                if not chunk:break
                if header is None:header=chunk[:16]
                count+=len(chunk)
                if count>self.maximum_bytes:raise ResourceError(9011)
                digest.update(chunk)
            after=os.fstat(fd)
            if header!=b'SQLite format 3\x00' or count!=meta.st_size or (meta.st_size,meta.st_mtime_ns)!=(after.st_size,after.st_mtime_ns):raise ResourceError(9011)
            return BackupEvidence('HASH_VERIFIED',digest.hexdigest(),count)
        except OSError:raise ResourceError(9011) from None
        finally:
            if fd is not None:os.close(fd)


@dataclass(frozen=True)
class ExchangeBalances:
    confirmed: Amount | None
    trusted: Amount | None
    unconfirmed_pending: Amount | None
    unconfirmed_observed: Amount | None
    immature: Amount | None
    locked: Amount | None
    available: Amount | None


@dataclass(frozen=True)
class WalletHealth:
    alias: str
    monitoring_ready: bool
    core_signer_ready: bool
    withdrawal_ready: bool
    backup_status: str
    cold_isolation_proven: bool
    reasons: tuple[str,...]
    balances: ExchangeBalances
    capabilities: object=field(repr=False)
    utxo_view_complete: bool=True


class WalletRegistry:
    def __init__(self,exchange,journal: SubmissionJournal,*,unlock_policy=None):
        if type(journal) is not SubmissionJournal:raise ValidationError(4005)
        self.exchange=exchange;self.store=exchange.store;self.journal=journal
        self.unlock_policy=UnlockPolicy() if unlock_policy is None else unlock_policy
        if type(self.unlock_policy) is not UnlockPolicy:raise ValidationError(4005)
        self.root=WalletClient(exchange.rpc,journal)

    def _operation_id(self,value):
        identifier(value)
        return 'sdk4-'+hashlib.sha256(canonical([self.exchange.identity.instance_id,self.exchange.node_id,value]).encode()).hexdigest()

    def create(self,name,*,operation_id,authorize=False,passphrase=None):
        self.exchange.observe()
        return self.root.create(_name(name),operation_id=self._operation_id(operation_id),authorize=authorize,passphrase=passphrase)

    def load(self,name,*,operation_id,authorize=False):
        self.exchange.observe()
        return self.root.load(_name(name),operation_id=self._operation_id(operation_id),authorize=authorize)

    def register(self,alias,name,anchor: Address,*,roles,custody='online_signer',authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        identifier(alias);_name(name)
        if type(anchor) is not Address or anchor.network!=self.exchange.identity.network or anchor.witness_version!=2:raise ValidationError(4005)
        if type(roles) is not tuple or not roles or any(role not in ROLES for role in roles):raise ValidationError(4005)
        self.exchange.observe();client=self.root.for_wallet(name);info=client.info()
        if info.wallet_name!=name:raise CompatibilityError(5001)
        address=client.address_info(anchor)
        if address.get('ismine') is not True or address.get('scriptPubKey')!=anchor.script_pub_key.hex():raise CompatibilityError(5001)
        if custody=='watch_only' and info.additional_fields.get('private_keys_enabled') is not False:raise CompatibilityError(5009)
        self.store.bind_wallet(self.exchange.identity.instance_id,alias,self.exchange.node_id,name,anchor.text,roles,custody)

    def _binding(self,alias):
        identifier(alias);self.exchange.observe()
        rows=self.store.wallets(self.exchange.identity.instance_id,alias)
        if len(rows)!=1 or rows[0]['node_id']!=self.exchange.node_id:raise CompatibilityError(5001)
        binding=rows[0];client=self.root.for_wallet(binding['wallet']);info=client.info()
        anchor=Address.parse(binding['anchor'],self.exchange.identity.network);address=client.address_info(anchor)
        if info.wallet_name!=binding['wallet'] or address.get('ismine') is not True or address.get('scriptPubKey')!=anchor.script_pub_key.hex():raise CompatibilityError(5001)
        return binding,client,info

    def select(self,role,alias):
        if role not in ROLES:raise ValidationError(4005)
        binding,client,info=self._binding(alias)
        if role not in binding['roles']:raise FinancialSafetyError(8011)
        return binding

    def wallets_for_role(self,role):
        if role not in ROLES:raise ValidationError(4005)
        return tuple(row for row in self.store.wallets(self.exchange.identity.instance_id) if row['node_id']==self.exchange.node_id and role in row['roles'])

    def unlock(self,alias,passphrase,*,seconds,operation_id,authorize=False):
        binding,client,info=self._binding(alias)
        if (not self.unlock_policy.allow_unlock or type(seconds) is not int or not 1<=seconds<=self.unlock_policy.maximum_seconds
                or binding['custody']!='online_signer' or set(binding['roles'])=={'monitoring'}):raise FinancialSafetyError(8001)
        return client.unlock(passphrase,seconds=seconds,operation_id=self._operation_id(operation_id),authorize=authorize)

    def lock(self,alias,*,operation_id,authorize=False):
        binding,client,info=self._binding(alias)
        return client.lock(operation_id=self._operation_id(operation_id),authorize=authorize)

    def backup(self,alias,node_path,*,operation_id,authorize=False,verifier=None):
        binding,client,info=self._binding(alias)
        if authorize is not True:raise FinancialSafetyError(8001)
        if verifier is not None:verifier.preflight(node_path)
        client.backup(node_path,operation_id=self._operation_id(operation_id),authorize=authorize)
        evidence=BackupEvidence('COPY_REPORTED') if verifier is None else verifier.verify(node_path)
        if type(evidence) is not BackupEvidence:raise ValidationError(4005)
        self.store.record_backup(self.exchange.identity.instance_id,alias,dict(status=evidence.status,digest=evidence.digest,bytes_verified=evidence.bytes_verified,
            node_path=node_path,verifier='local' if type(verifier) is LocalBackupVerifier else 'external',
            maximum_bytes=verifier.maximum_bytes if type(verifier) is LocalBackupVerifier else None))
        return evidence

    def health(self,alias,*,mercaweave=False,maximum_outputs=1000,backup_verifier=None):
        binding,client,info=self._binding(alias);chain=self.exchange.rpc.call('getblockchaininfo')
        readiness=client.readiness(mercaweave=mercaweave);caps=client.capabilities();reasons=list(readiness.reasons)
        processed=info.additional_fields.get('lastprocessedblock',{})
        monitoring=(chain.get('initialblockdownload') is False and chain.get('blocks')==chain.get('headers')
            and processed.get('hash')==chain.get('bestblockhash') and processed.get('height')==chain.get('blocks')
            and info.scanning is False and info.additional_fields.get('accounting_complete') is True
            and not self.journal.recovery_required(client._operations._scope())
            and all(reason in ('signer_unavailable','pq_signer_unavailable') for reason in readiness.reasons))
        backup_status=(binding['backup'] or {}).get('status','MISSING')
        if backup_status=='HASH_VERIFIED':
            evidence=binding['backup']
            verifier=(LocalBackupVerifier(assert_local_core=True,maximum_bytes=evidence['maximum_bytes'])
                if evidence.get('verifier')=='local' else backup_verifier)
            if verifier is None:backup_status='REVERIFICATION_REQUIRED'
            else:
                try:current=verifier.verify(evidence['node_path'])
                except ResourceError:backup_status='UNAVAILABLE'
                else:
                    if type(current) is not BackupEvidence or current.status!='HASH_VERIFIED' or current.digest!=evidence['digest'] or current.bytes_verified!=evidence['bytes_verified']:backup_status='MISMATCH'
        unresolved=self.journal.has_unresolved()
        withdrawal=(readiness.ready and not unresolved and backup_status=='HASH_VERIFIED' and 'hot' in binding['roles'] and binding['custody']=='online_signer')
        if backup_status!='HASH_VERIFIED':reasons.append('backup_not_verified')
        if unresolved:reasons.append('journal_reconciliation_required')
        empty=ExchangeBalances(None,None,None,None,None,None,None)
        if not monitoring:return WalletHealth(alias,False,readiness.ready,False,backup_status,False,tuple(reasons),empty,caps,False)
        balances=client.balances()
        if not balances.available:return WalletHealth(alias,False,False,False,backup_status,False,('accounting_unavailable',),empty,caps,False)
        utxo=UTXOClient(client.rpc);page=utxo.wallet_candidates(minimum_confirmations=0,include_immature=True,maximum_outputs=maximum_outputs);values=page.outputs
        locks=utxo.wallet_locks();locked=[];extra_unconfirmed=[];points={v.outpoint for v in values}
        for point in locks:
            observed=utxo.lookup(point)
            if observed.state!=UTXOState.UNSPENT:raise FinancialSafetyError(8008)
            if client.address_info(observed.script_pub_key.address(self.exchange.identity.network)).get('ismine') is not True:raise FinancialSafetyError(8004)
            locked.append(observed.amount)
            if observed.confirmations==0 and point not in points:extra_unconfirmed.append(observed.amount)
        if utxo.wallet_locks()!=locks or self.exchange.rpc.call('getbestblockhash')!=chain.get('bestblockhash'):raise FinancialSafetyError(8016)
        result=ExchangeBalances(balances.confirmed,balances.trusted,balances.unconfirmed_pending,
            checked_total([v.amount for v in values if v.confirmations==0]+extra_unconfirmed) if page.complete else None,balances.immature,
            checked_total(locked),checked_total(v.amount for v in values if v.eligible) if withdrawal and page.complete else None)
        return WalletHealth(alias,True,readiness.ready,withdrawal,backup_status,False,tuple(reasons),result,caps,page.complete)
